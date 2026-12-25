package push

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"
	"time"

	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/postgres"
	"vaghty.com/barbers/internal/sms"
	"vaghty.com/barbers/internal/testfixture"
)

func TestDurablePushRetryCutoffAndLane(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	db := testfixture.IsolatedPushQueue(t, ctx)
	svc, e := identity.New(db, bytes.Repeat([]byte{27}, 32), sms.TestSender{})
	if e != nil {
		t.Fatal(e)
	}
	svc.UseTestCode("123456")
	phone := fmt.Sprintf("+989%09d", time.Now().UnixNano()%1_000_000_000)
	otp, e := svc.Request(ctx, "customer", phone, phone)
	if e != nil {
		t.Fatal(e)
	}
	session, e := svc.Verify(ctx, "customer", otp.ID, "123456")
	if e != nil {
		t.Fatal(e)
	}
	install := identity.NewID("install")
	var gen int64
	if e = db.QueryRow(ctx, `INSERT INTO notification_devices(installation_id,realm,session_id,transport,token,binding_verified) VALUES($1,'customer',$2,'fcm','synthetic-only-retry',true) RETURNING generation`, install, session.ID).Scan(&gen); e != nil {
		t.Fatal(e)
	}
	st := &Store{DB: db, NotBefore: time.Now().Add(-25 * time.Hour)}
	insert := func(created time.Time) int64 {
		t.Helper()
		var id int64
		e := db.QueryRow(ctx, `INSERT INTO customer_notifications(customer_id,kind,title,body,href,event_key,created_at) VALUES($1,'appointment.confirmed','test','test','/booking/', $2,$3) RETURNING id`, session.Principal, identity.NewID("event"), created).Scan(&id)
		if e != nil {
			t.Fatal(e)
		}
		return id
	}
	claim := func(kind string, id int64) *postgres.Job {
		t.Helper()
		_, e := db.Exec(ctx, `UPDATE jobs SET available_at=clock_timestamp() WHERE kind=$1 AND payload->>'realm'='customer' AND payload->>'notification_id'=$2`, kind, fmt.Sprint(id))
		if e != nil {
			t.Fatal(e)
		}
		j, e := postgres.Claim(ctx, db, []string{kind}, 30*time.Second)
		if e != nil || j == nil {
			t.Fatal(j, e)
		}
		var w work
		if json.Unmarshal(j.Payload, &w) != nil || w.ID != id || w.Realm != "customer" {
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
	makeChild := func(id int64) *postgres.Job {
		t.Helper()
		parent := claim("notification.push", id)
		if e := st.Expand(ctx, parent); e != nil {
			t.Fatal(e)
		}
		finish(parent)
		return claim("notification.push.device", id)
	}
	state := func(j *postgres.Job) (js, ds, code string, at time.Time, ja, da int) {
		t.Helper()
		var w work
		if e := json.Unmarshal(j.Payload, &w); e != nil {
			t.Fatal(e)
		}
		e := db.QueryRow(ctx, `SELECT j.state,p.state,p.last_error_code,j.available_at,j.attempts,p.attempts FROM jobs j CROSS JOIN notification_push_deliveries p WHERE j.id=$1 AND p.realm=$2 AND p.notification_id=$3 AND p.installation_id=$4`, j.ID, w.Realm, w.ID, w.Installation).Scan(&js, &ds, &code, &at, &ja, &da)
		if e != nil {
			t.Fatal(e)
		}
		return
	}
	laneState := func() (until time.Time, reason, probe string) {
		t.Helper()
		if e := db.QueryRow(ctx, `SELECT blocked_until,last_error_code,probe_token FROM notification_push_control WHERE lane='fcm'`).Scan(&until, &reason, &probe); e != nil {
			t.Fatal(e)
		}
		return
	}
	// No activation cutoff and subsequent pre-cutoff backlog both fail closed.
	for _, cutoff := range []time.Time{time.Time{}, time.Now().Add(time.Hour)} {
		st.NotBefore = cutoff
		id := insert(time.Now())
		parent := claim("notification.push", id)
		if e := st.Expand(ctx, parent); e != nil {
			t.Fatal(e)
		}
		finish(parent)
		var count int
		if e := db.QueryRow(ctx, `SELECT count(*) FROM notification_push_deliveries WHERE realm='customer' AND notification_id=$1`, id).Scan(&count); e != nil || count != 0 {
			t.Fatal("disabled/pre-cutoff parent expanded", count, e)
		}
	}
	st.NotBefore = time.Now().Add(-25 * time.Hour)
	cutoffID := insert(time.Now())
	cutoffChild := makeChild(cutoffID)
	st.NotBefore = time.Time{}
	st.Sender = fakeSender(func(context.Context, Message) error { t.Error("zero cutoff sent"); return nil })
	if e = st.Deliver(ctx, cutoffChild); e != nil {
		t.Fatal(e)
	}
	finish(cutoffChild)
	_, ds, code, _, _, da := state(cutoffChild)
	if ds != "suppressed" || code != "policy.disabled" || da != 0 {
		t.Fatal(ds, code, da)
	}
	st.NotBefore = time.Now().Add(-25 * time.Hour)
	expiredID := insert(time.Now())
	expiredChild := makeChild(expiredID)
	st.NotBefore = time.Now().Add(time.Hour)
	if e = st.Deliver(ctx, expiredChild); e != nil {
		t.Fatal(e)
	}
	finish(expiredChild)
	_, ds, code, _, _, da = state(expiredChild)
	if ds != "suppressed" || code != "policy.before_cutoff" || da != 0 {
		t.Fatal(ds, code, da)
	}
	st.NotBefore = time.Now().Add(-25 * time.Hour)
	// Provider floor is absolute. Event created an hour ago cannot receive a
	// fresh 24h TTL on retry. Terminal payload never removes the endpoint.
	id := insert(time.Now().Add(-time.Hour))
	j := makeChild(id)
	var created time.Time
	if e = db.QueryRow(ctx, `SELECT created_at FROM customer_notifications WHERE id=$1`, id).Scan(&created); e != nil {
		t.Fatal(e)
	}
	floor := time.Now().Add(2 * time.Minute)
	st.Sender = fakeSender(func(_ context.Context, m Message) error {
		if !m.ExpiresAt.Equal(created.Add(24 * time.Hour)) {
			t.Error("TTL renewed", m.ExpiresAt)
		}
		return &DeliveryError{Code: CodeRateLimited, RetryAt: floor}
	})
	if e = st.Deliver(ctx, j); !errors.Is(e, postgres.ErrPushHandled) {
		t.Fatal(e)
	}
	js, ds, code, at, ja, da := state(j)
	if js != "queued" || ds != "pending" || code != "push.rate_limited" || at.Before(floor) || ja != 1 || da != 1 {
		t.Fatal(js, ds, code, at, ja, da)
	}
	blocked, reason, _ := laneState()
	if blocked.Before(floor) || reason != "push.rate_limited" {
		t.Fatal(blocked, reason)
	}
	// Fresh store object observes the same DB lane, not local memory.
	next := &Store{DB: db, NotBefore: st.NotBefore, Sender: fakeSender(func(context.Context, Message) error { t.Error("cooldown sent"); return nil })}
	deferredID := insert(time.Now())
	dj := makeChild(deferredID)
	if e = next.Deliver(ctx, dj); !errors.Is(e, postgres.ErrPushHandled) {
		t.Fatal(e)
	}
	js, ds, code, at, ja, da = state(dj)
	if js != "queued" || ds != "pending" || code != "push.cooldown" || at.Before(blocked) || ja != 0 || da != 0 {
		t.Fatal(js, ds, code, at, ja, da)
	}
	// Model elapsed cooldown by moving the isolated fixture clock-bound row,
	// leaving all actual timestamps and policy calculations unchanged.
	if _, e = db.Exec(ctx, `UPDATE notification_push_control SET blocked_until=clock_timestamp()-interval '1 second' WHERE lane='fcm'`); e != nil {
		t.Fatal(e)
	}
	probeJ := claim("notification.push.device", deferredID)
	probeOtherID := insert(time.Now())
	probeOther := makeChild(probeOtherID)
	st.Sender = fakeSender(func(context.Context, Message) error {
		_, _, token := laneState()
		if token != probeJ.Token {
			t.Error("half-open probe not reserved")
		}
		// DB transaction and connection are released during external I/O.
		// Concurrent other admitted fixture must defer without calling sender.
		if er := next.Deliver(ctx, probeOther); !errors.Is(er, postgres.ErrPushHandled) {
			t.Error("second probe", er)
		}
		return nil
	})
	if e = st.Deliver(ctx, probeJ); e != nil {
		t.Fatal(e)
	}
	finish(probeJ)
	_, _, token := laneState()
	if token != "" {
		t.Fatal("probe token leaked")
	}
	_, reason, _ = laneState()
	if reason != "" {
		t.Fatal("successful probe did not close")
	}
	js, ds, code, _, ja, da = state(probeOther)
	if js != "queued" || ds != "pending" || code != "push.cooldown" || ja != 0 || da != 0 {
		t.Fatal(js, ds, code, ja, da)
	}
	// Permanent payload failure is atomic with a dead job and leaves token.
	j = claim("notification.push.device", id)
	st.Sender = fakeSender(func(context.Context, Message) error { return &DeliveryError{Code: CodeInvalidPayload} })
	if e = st.Deliver(ctx, j); !errors.Is(e, postgres.ErrPushHandled) {
		t.Fatal(e)
	}
	js, ds, code, _, _, _ = state(j)
	if js != "dead" || ds != "failed" || code != "push.invalid_payload" {
		t.Fatal(js, ds, code)
	}
	var exists bool
	if e = db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM notification_devices WHERE realm='customer' AND installation_id=$1 AND generation=$2 AND binding_verified)`, install, gen).Scan(&exists); e != nil || !exists {
		t.Fatal("payload error removed binding", e)
	}
	// Finish another deferred fixture with permanent config error; no blind
	// repeat, no raw error string, durable 15m circuit across later jobs.
	cfgJ := claim("notification.push.device", probeOtherID)
	st.Sender = fakeSender(func(context.Context, Message) error { return &DeliveryError{Code: CodeConfiguration} })
	before := time.Now()
	if e = st.Deliver(ctx, cfgJ); !errors.Is(e, postgres.ErrPushHandled) {
		t.Fatal(e)
	}
	js, ds, code, _, _, _ = state(cfgJ)
	if js != "dead" || ds != "failed" || code != "push.configuration" {
		t.Fatal(js, ds, code)
	}
	blocked, reason, _ = laneState()
	if blocked.Before(before.Add(15*time.Minute)) || reason != "push.configuration" {
		t.Fatal(blocked, reason)
	}
	// Reset the isolated lane to model time passing; a quota floor beyond the
	// absolute relevance deadline must produce a dead/expired outcome.
	if _, e = db.Exec(ctx, `UPDATE notification_push_control SET blocked_until='epoch' WHERE lane='fcm'`); e != nil {
		t.Fatal(e)
	}
	shortID := insert(time.Now().Add(-24*time.Hour + 30*time.Second))
	shortJ := makeChild(shortID)
	st.Sender = fakeSender(func(context.Context, Message) error {
		return &DeliveryError{Code: CodeRateLimited, RetryAt: time.Now().Add(time.Minute)}
	})
	if e = st.Deliver(ctx, shortJ); !errors.Is(e, postgres.ErrPushHandled) {
		t.Fatal(e)
	}
	js, ds, code, _, _, _ = state(shortJ)
	if js != "dead" || ds != "failed" || code != "push.expired" {
		t.Fatal(js, ds, code)
	}
	// Actual row-lock wait spans session expiry, but the job lease is still
	// valid. A projected pre-lock timestamp must not admit network I/O.
	if _, e = db.Exec(ctx, `UPDATE notification_push_control SET blocked_until='epoch',probe_until='epoch',probe_token='',last_error_code='' WHERE lane='fcm'`); e != nil {
		t.Fatal(e)
	}
	expiryID := insert(time.Now())
	expiryJ := makeChild(expiryID)
	if _, e = db.Exec(ctx, `UPDATE auth_sessions SET expires_at=clock_timestamp()+interval '2 seconds' WHERE id=$1`, session.ID); e != nil {
		t.Fatal(e)
	}
	holder, e := db.Begin(ctx)
	if e != nil {
		t.Fatal(e)
	}
	defer holder.Rollback(context.Background())
	var holderPID int32
	if e = holder.QueryRow(ctx, `SELECT pg_backend_pid() FROM notification_devices WHERE realm='customer' AND installation_id=$1 FOR UPDATE`, install).Scan(&holderPID); e != nil {
		t.Fatal(e)
	}
	st.Sender = fakeSender(func(context.Context, Message) error { t.Error("expired session after lock wait sent"); return nil })
	sendResult := make(chan error, 1)
	go func() { sendResult <- st.Deliver(ctx, expiryJ) }()
	deadline := time.Now().Add(1500 * time.Millisecond)
	for {
		var waiting bool
		if e = db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM pg_stat_activity WHERE $1=ANY(pg_blocking_pids(pid)))`, holderPID).Scan(&waiting); e != nil {
			t.Fatal(e)
		}
		if waiting {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("delivery did not block on device row")
		}
		time.Sleep(10 * time.Millisecond)
	}
	for {
		var expired bool
		if e = db.QueryRow(ctx, `SELECT expires_at<=clock_timestamp() FROM auth_sessions WHERE id=$1`, session.ID).Scan(&expired); e != nil {
			t.Fatal(e)
		}
		if expired {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if e = holder.Commit(ctx); e != nil {
		t.Fatal(e)
	}
	if e = <-sendResult; e != nil {
		t.Fatal(e)
	}
	finish(expiryJ)
	_, ds, _, _, _, da = state(expiryJ)
	if ds != "suppressed" || da != 0 {
		t.Fatal("expired lock wait admitted", ds, da)
	}
	// Synthetic cleanup concerns only the disposable lane shared by the
	// remaining package fixtures, no data change to other domain rows.
	if _, e = db.Exec(ctx, `UPDATE notification_push_control SET blocked_until='epoch',probe_until='epoch',probe_token='',last_error_code='' WHERE lane='fcm'`); e != nil {
		t.Fatal(e)
	}
}
