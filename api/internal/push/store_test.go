package push

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/postgres"
	"vaghty.com/barbers/internal/shop"
	"vaghty.com/barbers/internal/sms"
	"vaghty.com/barbers/internal/testfixture"
)

type fakeSender func(context.Context, Message) error

func (f fakeSender) Send(ctx context.Context, m Message) error { return f(ctx, m) }
func TestPushLeaseAndPolicyAdmission(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	db := testfixture.IsolatedPushQueue(t, ctx)
	svc, err := identity.New(db, bytes.Repeat([]byte{27}, 32), sms.TestSender{})
	if err != nil {
		t.Fatal(err)
	}
	svc.UseTestCode("123456")
	for offset, realm := range []string{"provider", "customer"} {
		t.Run(realm, func(t *testing.T) {
			phone := fmt.Sprintf("+989%09d", (time.Now().UnixNano()+int64(offset))%1_000_000_000)
			c, e := svc.Request(ctx, realm, phone, phone)
			if e != nil {
				t.Fatal(e)
			}
			session, e := svc.Verify(ctx, realm, c.ID, "123456")
			if e != nil {
				t.Fatal(e)
			}
			install := identity.NewID("install")
			var gen int64
			e = db.QueryRow(ctx, `INSERT INTO notification_devices(installation_id,realm,session_id,transport,token,binding_verified) VALUES($1,$2,$3,'fcm',$4,true) RETURNING generation`, install, realm, session.ID, "synthetic-only-"+realm).Scan(&gen)
			if e != nil {
				t.Fatal(e)
			}
			tname, owner, _ := table(realm)
			insert := func(kind string) int64 {
				t.Helper()
				var id int64
				e := db.QueryRow(ctx, "INSERT INTO "+tname+"("+owner+",kind,title,body,href,event_key) VALUES($1,$2,'test','test','/booking/', $3) RETURNING id", session.Principal, kind, identity.NewID("event")).Scan(&id)
				if e != nil {
					t.Fatal(e)
				}
				return id
			}
			claim := func(kind string, id int64) *postgres.Job {
				t.Helper()
				_, e := db.Exec(ctx, `UPDATE jobs SET available_at=clock_timestamp() WHERE kind=$1 AND payload->>'realm'=$2 AND payload->>'notification_id'=$3`, kind, realm, fmt.Sprint(id))
				if e != nil {
					t.Fatal(e)
				}
				j, e := postgres.Claim(ctx, db, []string{kind}, 30*time.Second)
				if e != nil || j == nil {
					t.Fatalf("claim: %v", e)
				}
				var w work
				if json.Unmarshal(j.Payload, &w) != nil || w.ID != id || w.Realm != realm {
					t.Fatal("unexpected claim")
				}
				return j
			}
			finish := func(j *postgres.Job) {
				t.Helper()
				if e := postgres.Finish(ctx, db, j, ""); e != nil {
					t.Fatal(e)
				}
			}
			count := func(id int64) int {
				t.Helper()
				var n int
				e := db.QueryRow(ctx, `SELECT count(*) FROM notification_push_deliveries WHERE realm=$1 AND notification_id=$2`, realm, id).Scan(&n)
				if e != nil {
					t.Fatal(e)
				}
				return n
			}
			calls := 0
			st := &Store{DB: db, NotBefore: time.Now().Add(-time.Hour), Sender: fakeSender(func(context.Context, Message) error { calls++; return nil })}
			for _, kind := range []string{"appointment.payment", "appointment.settlement_requested", "booking_request.payment_failed_retryable", "custom_booking_request.payment_failed_retryable", "system.test", "subscription.activated", "subscription.renewed", "subscription.payment_failed", "subscription.future", "security.new_session"} {
				id := insert(kind)
				// Explicit historical queued fixture remains meaningful after additive
				// trigger policy suppresses new disabled jobs.
				parentPayload, _ := json.Marshal(work{Realm: realm, ID: id, Actor: session.Principal, SchemaVersion: 2})
				if e = postgres.InTx(ctx, db, func(tx pgx.Tx) error {
					return postgres.Enqueue(ctx, tx, "notification.push", fmt.Sprintf("notification:push:%s:%d", realm, id), parentPayload, time.Now())
				}); e != nil {
					t.Fatal(e)
				}
				j := claim("notification.push", id)
				if e = st.Expand(ctx, j); e != nil {
					t.Fatal(e)
				}
				finish(j)
				if count(id) != 0 {
					t.Errorf("%s expanded disabled kind", kind)
				}
				// Simulate old persisted jobs from before policy migration.
				_, e = db.Exec(ctx, `INSERT INTO notification_push_deliveries(realm,notification_id,installation_id,session_id,binding_generation) VALUES($1,$2,$3,$4,$5) ON CONFLICT DO NOTHING`, realm, id, install, session.ID, gen)
				if e != nil {
					t.Fatal(e)
				}
				payload, _ := json.Marshal(work{Realm: realm, ID: id, Actor: session.Principal, Installation: install, Session: session.ID, Generation: gen, SchemaVersion: 2})
				e = postgres.InTx(ctx, db, func(tx pgx.Tx) error {
					return postgres.Enqueue(ctx, tx, "notification.push.device", fmt.Sprintf("notification:push:device:%s:%d:%s", realm, id, install), payload, time.Now())
				})
				if e != nil {
					t.Fatal(e)
				}
				j = claim("notification.push.device", id)
				if e = st.Deliver(ctx, j); e != nil {
					t.Fatal(e)
				}
				finish(j)
				var state, code string
				e = db.QueryRow(ctx, `SELECT state,last_error_code FROM notification_push_deliveries WHERE realm=$1 AND notification_id=$2`, realm, id).Scan(&state, &code)
				if e != nil || state != "suppressed" || code != "policy.disabled" {
					t.Errorf("old disabled work: %s %s %v", state, code, e)
				}
			}
			if calls != 0 {
				t.Errorf("disabled work called sender %d times", calls)
			}
			id := insert("appointment.confirmed")
			j := claim("notification.push", id)
			bad := *j
			bad.Token = "stale-token"
			if !errors.Is(st.Expand(ctx, &bad), postgres.ErrLeaseLost) {
				t.Error("stale expansion not denied")
			}
			if e = st.Expand(ctx, j); e != nil {
				t.Fatal(e)
			}
			finish(j)
			if count(id) != 1 {
				t.Fatal("eligible device not expanded exactly once")
			}
			j = claim("notification.push.device", id)
			bad = *j
			bad.Token = "stale-token"
			if !errors.Is(st.Deliver(ctx, &bad), postgres.ErrLeaseLost) {
				t.Error("stale admission not denied")
			}
			if calls != 0 {
				t.Error("stale admission called sender")
			}
			var newJob *postgres.Job
			st.Sender = fakeSender(func(context.Context, Message) error {
				calls++
				_, e = db.Exec(ctx, `UPDATE jobs SET lease_until=clock_timestamp()-interval '1 second' WHERE id=$1`, j.ID)
				if e != nil {
					t.Fatal(e)
				}
				newJob, e = postgres.Claim(ctx, db, []string{"notification.push.device"}, 30*time.Second)
				if e != nil || newJob == nil || newJob.ID != j.ID || newJob.Token == j.Token {
					t.Fatalf("reclaim: %v", e)
				}
				return nil
			})
			if !errors.Is(st.Deliver(ctx, j), postgres.ErrLeaseLost) {
				t.Error("stale accepted completion not rejected")
			}
			var state string
			e = db.QueryRow(ctx, `SELECT state FROM notification_push_deliveries WHERE realm=$1 AND notification_id=$2`, realm, id).Scan(&state)
			if e != nil || state != "pending" {
				t.Errorf("stale completion mutated state: %s %v", state, e)
			}
			if newJob == nil {
				t.Fatal("expected reclaim")
			}
			st.Sender = fakeSender(func(context.Context, Message) error { calls++; return nil })
			if e = st.Deliver(ctx, newJob); e != nil {
				t.Fatal(e)
			}
			finish(newJob)
			e = db.QueryRow(ctx, `SELECT state FROM notification_push_deliveries WHERE realm=$1 AND notification_id=$2`, realm, id).Scan(&state)
			if e != nil || state != "sent" {
				t.Errorf("current completion: %s %v", state, e)
			}
			// Deterministically hold the session row until the current job
			// lease expires. The blocked worker must never start network I/O.
			blockedID := insert("appointment.confirmed")
			parentBlocked := claim("notification.push", blockedID)
			if e = st.Expand(ctx, parentBlocked); e != nil {
				t.Fatal(e)
			}
			finish(parentBlocked)
			blockedJob := claim("notification.push.device", blockedID)
			holder, err := db.Begin(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer holder.Rollback(context.Background())
			var holderPID int32
			if err = holder.QueryRow(ctx, `SELECT pg_backend_pid() FROM auth_sessions WHERE id=$1 FOR UPDATE`, session.ID).Scan(&holderPID); err != nil {
				t.Fatal(err)
			}
			_, err = db.Exec(ctx, `UPDATE jobs SET lease_until=clock_timestamp()+interval '2 seconds' WHERE id=$1`, blockedJob.ID)
			if err != nil {
				t.Fatal(err)
			}
			blockedCalls := 0
			st.Sender = fakeSender(func(context.Context, Message) error { blockedCalls++; return nil })
			result := make(chan error, 1)
			go func() { result <- st.Deliver(ctx, blockedJob) }()
			deadline := time.Now().Add(1500 * time.Millisecond)
			for {
				var waiting bool
				err = db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM pg_stat_activity WHERE $1=ANY(pg_blocking_pids(pid)))`, holderPID).Scan(&waiting)
				if err != nil {
					t.Fatal(err)
				}
				if waiting {
					break
				}
				if time.Now().After(deadline) {
					t.Fatal("worker never blocked on actual session row")
				}
				time.Sleep(10 * time.Millisecond)
			}
			for {
				var expired bool
				err = db.QueryRow(ctx, `SELECT lease_until<=clock_timestamp() FROM jobs WHERE id=$1`, blockedJob.ID).Scan(&expired)
				if err != nil {
					t.Fatal(err)
				}
				if expired {
					break
				}
				time.Sleep(10 * time.Millisecond)
			}
			if err = holder.Commit(ctx); err != nil {
				t.Fatal(err)
			}
			if err = <-result; !errors.Is(err, postgres.ErrLeaseLost) {
				t.Errorf("expired wait result: %v", err)
			}
			if blockedCalls != 0 {
				t.Error("expired blocked admission called sender")
			}
			var attempts int
			err = db.QueryRow(ctx, `SELECT attempts FROM notification_push_deliveries WHERE realm=$1 AND notification_id=$2`, realm, blockedID).Scan(&attempts)
			if err != nil || attempts != 0 {
				t.Errorf("expired admission wrote attempts: %d %v", attempts, err)
			}
			replacement, err := postgres.Claim(ctx, db, []string{"notification.push.device"}, 30*time.Second)
			if err != nil || replacement == nil || replacement.ID != blockedJob.ID {
				t.Fatalf("expired claim takeover: %v", err)
			}
			st.Sender = fakeSender(func(context.Context, Message) error { calls++; return nil })
			if e = st.Deliver(ctx, replacement); e != nil {
				t.Fatal(e)
			}
			finish(replacement)
			// New notification, then rotate the endpoint generation before delivery.
			rotatedID := insert("appointment.confirmed")
			parent := claim("notification.push", rotatedID)
			if e = st.Expand(ctx, parent); e != nil {
				t.Fatal(e)
			}
			finish(parent)
			oldDelivery := claim("notification.push.device", rotatedID)
			oldGen := gen
			e = db.QueryRow(ctx, `UPDATE notification_devices SET generation=nextval('notification_binding_generation'),binding_verified=true WHERE installation_id=$1 AND realm=$2 RETURNING generation`, install, realm).Scan(&gen)
			if e != nil || gen == oldGen {
				t.Fatalf("generation rotation: %v", e)
			}
			beforeCalls := calls
			if e = st.Deliver(ctx, oldDelivery); e != nil {
				t.Fatal(e)
			}
			finish(oldDelivery)
			if calls != beforeCalls {
				t.Error("stale generation called sender")
			}
			// A legacy parent job can never expand after enabling the new sender.
			oldParentID := insert("appointment.confirmed")
			_, e = db.Exec(ctx, `UPDATE jobs SET payload=payload-'schema_version' WHERE kind='notification.push' AND payload->>'realm'=$1 AND payload->>'notification_id'=$2`, realm, fmt.Sprint(oldParentID))
			if e != nil {
				t.Fatal(e)
			}
			oldParent := claim("notification.push", oldParentID)
			if e = st.Expand(ctx, oldParent); e != nil {
				t.Fatal(e)
			}
			finish(oldParent)
			if count(oldParentID) != 0 {
				t.Error("legacy parent backlog expanded")
			}
			// Worker gets unregistered response after token ABA/recreation. The
			// old generation cannot delete the replacement even with same token.
			abaID := insert("appointment.confirmed")
			parent = claim("notification.push", abaID)
			if e = st.Expand(ctx, parent); e != nil {
				t.Fatal(e)
			}
			finish(parent)
			abaJob := claim("notification.push.device", abaID)
			st.Sender = fakeSender(func(context.Context, Message) error {
				_, e = db.Exec(ctx, `UPDATE notification_devices SET generation=nextval('notification_binding_generation'),binding_verified=true WHERE installation_id=$1 AND realm=$2`, install, realm)
				if e != nil {
					t.Fatal(e)
				}
				return ErrInvalidToken
			})
			if e = st.Deliver(ctx, abaJob); e != nil {
				t.Fatal(e)
			}
			finish(abaJob)
			var found bool
			e = db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM notification_devices WHERE installation_id=$1 AND realm=$2 AND generation<>$3)`, install, realm, gen).Scan(&found)
			if e != nil || !found {
				t.Errorf("old invalid response deleted replacement: %v", e)
			}
			e = db.QueryRow(ctx, `SELECT generation FROM notification_devices WHERE installation_id=$1 AND realm=$2`, install, realm).Scan(&gen)
			if e != nil {
				t.Fatal(e)
			}
			inbox := shop.Store{DB: db}
			st.Sender = fakeSender(func(context.Context, Message) error { calls++; return nil })
			for _, ackCurrent := range []bool{false, true} {
				ackID := insert("appointment.confirmed")
				parent = claim("notification.push", ackID)
				if e = st.Expand(ctx, parent); e != nil {
					t.Fatal(e)
				}
				finish(parent)
				job := claim("notification.push.device", ackID)
				stale := gen - 1
				n, err := inbox.AcknowledgeBindingNotifications(ctx, session, install, []string{fmt.Sprint(ackID)}, &stale)
				if err != nil || n != 0 {
					t.Errorf("stale ack: %d %v", n, err)
				}
				n, err = inbox.AcknowledgeNotifications(ctx, session, install, []string{fmt.Sprint(ackID)})
				if err != nil || n != 1 {
					t.Errorf("legacy ack: %d %v", n, err)
				}
				if ackCurrent {
					n, err = inbox.AcknowledgeBindingNotifications(ctx, session, install, []string{fmt.Sprint(ackID)}, &gen)
					if err != nil || n != 1 {
						t.Errorf("verified ack: %d %v", n, err)
					}
					n, err = inbox.AcknowledgeBindingNotifications(ctx, session, install, []string{fmt.Sprint(ackID)}, &gen)
					if err != nil || n != 0 {
						t.Errorf("duplicate ack: %d %v", n, err)
					}
				}
				beforeCalls = calls
				if e = st.Deliver(ctx, job); e != nil {
					t.Fatal(e)
				}
				finish(job)
				if ackCurrent && calls != beforeCalls || !ackCurrent && calls != beforeCalls+1 {
					t.Error("wrong receipt suppressed transport")
				}
				var unread bool
				e = db.QueryRow(ctx, "SELECT read_at IS NULL FROM "+tname+" WHERE id=$1", ackID).Scan(&unread)
				if e != nil || !unread {
					t.Fatal("receipt changed read state")
				}
			}

		})
	}
}
