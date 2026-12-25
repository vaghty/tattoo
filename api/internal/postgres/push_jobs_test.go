package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"vaghty.com/barbers/internal/testfixture"
)

func TestPushRetryDecisionBounds(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	maxJitter := func(span time.Duration) time.Duration { return span }
	cases := []struct {
		name, code        string
		retryIn, expiryIn time.Duration
		attempts, max     int
		state, wantCode   string
		lower             time.Duration
		refund            bool
	}{
		{"quota floor", "push.rate_limited", 0, time.Hour, 1, 5, "queued", "push.rate_limited", time.Minute, false},
		{"provider floor above cap", "push.rate_limited", 30 * time.Minute, time.Hour, 2, 5, "queued", "push.rate_limited", 30 * time.Minute, false},
		{"transient cap", "push.transient", 0, time.Hour, 5, 20, "queued", "push.transient", 10 * time.Second, false},
		{"max attempts", "push.ambiguous", 0, time.Hour, 5, 5, "dead", "push.ambiguous", 0, false},
		{"lifetime cap", "push.transient", 0, time.Hour, 6, 20, "dead", "push.transient", 0, false},
		{"cooldown refund", "push.cooldown", time.Minute, time.Hour, 5, 5, "queued", "push.cooldown", time.Minute, true},
		{"quiet hours floor/refund", "push.quiet_hours", 10 * time.Hour, 20 * time.Hour, 5, 5, "queued", "push.quiet_hours", 10 * time.Hour, true},
		{"preference writer contention", "push.preference_busy", 15 * time.Second, time.Hour, 5, 5, "queued", "push.preference_busy", 15 * time.Second, true},
		{"quiet hours at expiry", "push.quiet_hours", time.Hour, time.Hour, 1, 5, "dead", "push.expired", 0, false},
		{"preference contention at expiry", "push.preference_busy", 15 * time.Second, 15 * time.Second, 1, 5, "dead", "push.expired", 0, false},
		{"floor beyond expiry", "push.rate_limited", time.Minute, time.Minute, 1, 5, "dead", "push.expired", 0, false},
		{"already expired", "push.ambiguous", 0, -time.Second, 1, 5, "dead", "push.expired", 0, false},
		{"config terminal", "push.configuration", time.Minute, time.Hour, 1, 5, "dead", "push.configuration", 0, false},
		{"payload terminal", "push.invalid_payload", time.Minute, time.Hour, 1, 5, "dead", "push.invalid_payload", 0, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r, refund, e := pushCompletion(now, c.attempts, c.max, PushOutcome{Code: c.code, RetryAt: now.Add(c.retryIn), ExpiresAt: now.Add(c.expiryIn)}, maxJitter)
			if e != nil || r.State != c.state || r.Code != c.wantCode || refund != c.refund {
				t.Fatalf("decision %+v %t %v", r, refund, e)
			}
			if r.AvailableAt.Before(now.Add(c.lower)) {
				t.Fatal("floor shortened")
			}
			if r.State == "queued" && !r.AvailableAt.Before(now.Add(c.expiryIn)) {
				t.Fatal("retry past expiry")
			}
			if r.State == "queued" && c.retryIn <= 15*time.Minute && r.AvailableAt.After(now.Add(15*time.Minute)) {
				t.Fatal("cap exceeded")
			}
		})
	}
	floor := now.Add(time.Minute + time.Nanosecond)
	r, _, e := pushCompletion(now, 1, 5, PushOutcome{Code: "push.rate_limited", RetryAt: floor, ExpiresAt: now.Add(time.Hour)}, func(time.Duration) time.Duration { return 0 })
	if e != nil || r.AvailableAt.Before(floor) || r.AvailableAt.Nanosecond()%1000 != 0 {
		t.Fatal("database microsecond floor lost", r, e)
	}
	if _, _, e = pushCompletion(now, 1, 5, PushOutcome{Code: "vendor secret raw response", ExpiresAt: now.Add(time.Hour)}, maxJitter); e == nil {
		t.Fatal("unapproved diagnostic stored")
	}
}

func TestPushFinishFencesAndPreservesLegacyJobs(t *testing.T) {
	ctx := context.Background()
	db := testfixture.IsolatedPushQueue(t, ctx)
	key := fmt.Sprint("push-finish-fixture-", time.Now().UnixNano())
	enqueue := func(kind, key string) {
		t.Helper()
		if e := InTx(ctx, db, func(tx pgx.Tx) error {
			return Enqueue(ctx, tx, kind, key, json.RawMessage(`{}`), time.Now().Add(-time.Second))
		}); e != nil {
			t.Fatal(e)
		}
	}
	enqueue("notification.push.device", key)
	j, e := Claim(ctx, db, []string{"notification.push.device"}, 30*time.Second)
	if e != nil || j == nil {
		t.Fatal(e)
	}
	finish := func(job *Job, out PushOutcome) (r PushCompletion, err error) {
		err = InTx(ctx, db, func(tx pgx.Tx) error { var e error; r, e = FinishPushTx(ctx, tx, job, out); return e })
		return
	}
	stale := *j
	stale.Token = "stale"
	floor := time.Now().Add(2 * time.Minute)
	out := PushOutcome{Code: "push.rate_limited", RetryAt: floor, ExpiresAt: floor.Add(time.Hour)}
	if _, e := finish(&stale, out); !errors.Is(e, ErrLeaseLost) {
		t.Fatal("stale completion", e)
	}
	r, e := finish(j, out)
	if e != nil || r.State != "queued" || r.AvailableAt.Before(floor) {
		t.Fatal(r, e)
	}
	var state, code string
	var at time.Time
	var attempts int
	if e = db.QueryRow(ctx, `SELECT state,last_error_code,available_at,attempts FROM jobs WHERE id=$1`, j.ID).Scan(&state, &code, &at, &attempts); e != nil || state != "queued" || code != "push.rate_limited" || at.Before(floor) || attempts != 1 {
		t.Fatal(state, code, at, attempts, e)
	}
	if next, e := Claim(ctx, db, []string{"notification.push.device"}, 30*time.Second); e != nil || next != nil {
		t.Fatal("claimed before floor", next, e)
	}
	kind := key + "-legacy"
	enqueue(kind, kind)
	old, e := Claim(ctx, db, []string{kind}, 30*time.Second)
	if e != nil || old == nil {
		t.Fatal(e)
	}
	if _, e = finish(old, out); !errors.Is(e, ErrLeaseLost) {
		t.Fatal("nonpush outcome admitted", e)
	}
	if e = Finish(ctx, db, old, "job.delivery_failed"); e != nil {
		t.Fatal(e)
	}
	if e = db.QueryRow(ctx, `SELECT state,last_error_code FROM jobs WHERE id=$1`, old.ID).Scan(&state, &code); e != nil || state != "queued" || code != "job.delivery_failed" {
		t.Fatal(state, code, e)
	}
	// Resolve fixture push work without transport so later tests remain isolated.
	if _, e = db.Exec(ctx, `UPDATE jobs SET available_at=clock_timestamp() WHERE id=$1`, j.ID); e != nil {
		t.Fatal(e)
	}
	replacement, e := Claim(ctx, db, []string{"notification.push.device"}, 30*time.Second)
	if e != nil || replacement == nil || replacement.ID != j.ID {
		t.Fatal(e)
	}
	r, e = finish(replacement, PushOutcome{Code: "push.invalid_payload", ExpiresAt: floor.Add(time.Hour)})
	if e != nil || r.State != "dead" {
		t.Fatal(r, e)
	}
}

func TestPushExhaustedRecoveryAndGenericReplayDenied(t *testing.T) {
	ctx := context.Background()
	db := testfixture.IsolatedPushQueue(t, ctx)
	suffix := fmt.Sprint(time.Now().UnixNano())
	type expected struct {
		id, nid                      int64
		realm, installation          string
		jobState, deliveryState, key string
	}
	var cases []expected
	for _, realm := range []string{"customer", "provider"} {
		var actor int64
		accountTable := realm + "s"
		key := realm + "-retry-account-" + suffix
		if e := db.QueryRow(ctx, "INSERT INTO "+accountTable+"(public_id,phone_key,phone_cipher) VALUES($1,$2,$2) RETURNING id", key, []byte(key)).Scan(&actor); e != nil {
			t.Fatal(e)
		}
		session := realm + "-retry-session-" + suffix
		if _, e := db.Exec(ctx, "INSERT INTO auth_sessions(id,realm,"+realm+"_id,access_hash) VALUES($1,$2,$3,$4)", session, realm, actor, []byte(session)); e != nil {
			t.Fatal(e)
		}
		for _, c := range []struct {
			name, initial, jobState, deliveryState string
			mismatch                               bool
		}{
			{"ambiguous-crash", "pending", "dead", "failed", false},
			{"accepted-before-crash", "sent", "complete", "sent", false},
			{"suppressed-before-crash", "suppressed", "complete", "suppressed", false},
			{"invalid-before-crash", "invalid", "complete", "invalid", false},
			{"foreign-actor", "pending", "dead", "pending", true},
		} {
			key := realm + "-" + c.name + "-" + suffix
			var nid int64
			if e := db.QueryRow(ctx, "INSERT INTO "+realm+"_notifications("+realm+"_id,kind,title,body,href,event_key) VALUES($1,'appointment.confirmed','test','test','/booking/',$2) RETURNING id", actor, key).Scan(&nid); e != nil {
				t.Fatal(e)
			}
			// Parent fanout is not involved in this isolated child recovery
			// fixture. Close only this exact synthetic parent to avoid interference.
			if _, e := db.Exec(ctx, `UPDATE jobs SET state='complete',completed_at=clock_timestamp() WHERE kind='notification.push' AND payload->>'realm'=$1 AND payload->>'notification_id'=$2`, realm, fmt.Sprint(nid)); e != nil {
				t.Fatal(e)
			}
			installation := "retry-install-" + key
			if _, e := db.Exec(ctx, `INSERT INTO notification_push_deliveries(realm,notification_id,installation_id,session_id,binding_generation,state) VALUES($1,$2,$3,$4,17,$5)`, realm, nid, installation, session, c.initial); e != nil {
				t.Fatal(e)
			}
			payloadActor := actor
			if c.mismatch {
				payloadActor++
			}
			payload, _ := json.Marshal(map[string]any{"realm": realm, "notification_id": nid, "installation_id": installation, "session_id": session, "actor_id": payloadActor, "binding_generation": 17, "schema_version": 2})
			var id int64
			if e := db.QueryRow(ctx, `INSERT INTO jobs(kind,dedupe_key,payload,state,attempts,max_attempts,lease_until,lease_token) VALUES('notification.push.device',$1,$2,'running',1,1,clock_timestamp()-interval '1 second',$3) RETURNING id`, key, json.RawMessage(payload), "closed-"+key).Scan(&id); e != nil {
				t.Fatal(e)
			}
			cases = append(cases, expected{id, nid, realm, installation, c.jobState, c.deliveryState, key})
		}
	}
	if j, e := Claim(ctx, db, []string{"notification.push.device"}, 30*time.Second); e != nil || j != nil {
		t.Fatal("unexpected claim", j, e)
	}
	for _, c := range cases {
		t.Run(c.key, func(t *testing.T) {
			var js, ds string
			var code *string
			var deliveryCode string
			e := db.QueryRow(ctx, `SELECT j.state,p.state,j.last_error_code,p.last_error_code FROM jobs j CROSS JOIN notification_push_deliveries p WHERE j.id=$1 AND p.realm=$2 AND p.notification_id=$3 AND p.installation_id=$4`, c.id, c.realm, c.nid, c.installation).Scan(&js, &ds, &code, &deliveryCode)
			if e != nil || js != c.jobState || ds != c.deliveryState {
				t.Fatal(js, ds, e)
			}
			if js == "dead" && (code == nil || *code != "push.lease_expired_ambiguous") {
				t.Fatal("missing ambiguity diagnostic")
			}
			if ds == "failed" && deliveryCode != "push.lease_expired_ambiguous" {
				t.Fatal("missing terminal delivery diagnostic")
			}
			if js == "complete" && code != nil {
				t.Fatal("handled delivery got a false failure")
			}
			if e = Replay(ctx, db, c.id, "admin-fixture", "review fixture", "request-"+c.key); !errors.Is(e, ErrPushReplayBlocked) {
				t.Fatal("generic push replay allowed", e)
			}
			if e = db.QueryRow(ctx, `SELECT state FROM jobs WHERE id=$1`, c.id).Scan(&js); e != nil || js != c.jobState {
				t.Fatal("denied replay changed job", js, e)
			}
			var n int
			if e = db.QueryRow(ctx, `SELECT count(*) FROM audit_entries WHERE action='job.replay' AND resource_id=$1`, fmtID(c.id)).Scan(&n); e != nil || n != 0 {
				t.Fatal("denied replay audit incorrectly claimed success", n, e)
			}
		})
	}
	// Parent generic replay is also deliberately held until a reviewed workflow.
	var parent int64
	if e := db.QueryRow(ctx, `INSERT INTO jobs(kind,dedupe_key,payload,state) VALUES('notification.push',$1,'{}','dead') RETURNING id`, "parent-replay-"+suffix).Scan(&parent); e != nil {
		t.Fatal(e)
	}
	if e := Replay(ctx, db, parent, "admin-fixture", "review fixture", "request-parent-"+suffix); !errors.Is(e, ErrPushReplayBlocked) {
		t.Fatal("parent generic replay admitted", e)
	}
}
