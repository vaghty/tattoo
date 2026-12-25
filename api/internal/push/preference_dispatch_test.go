package push

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/postgres"
	"vaghty.com/barbers/internal/sms"
	"vaghty.com/barbers/internal/testfixture"
)

type preferenceDispatchFixture struct {
	t                    *testing.T
	ctx                  context.Context
	db                   *pgxpool.Pool
	svc                  *identity.Service
	store                *Store
	phone, lastChallenge string
	calls                int
}

func newPreferenceDispatchFixture(t *testing.T) *preferenceDispatchFixture {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	t.Cleanup(cancel)
	db := testfixture.IsolatedPushQueue(t, ctx)
	svc, err := identity.New(db, bytes.Repeat([]byte{27}, 32), sms.TestSender{})
	if err != nil {
		t.Fatal(err)
	}
	svc.UseTestCode("123456")
	f := &preferenceDispatchFixture{t: t, ctx: ctx, db: db, svc: svc, phone: fmt.Sprintf("+989%09d", time.Now().UnixNano()%1_000_000_000)}
	f.store = &Store{DB: db, NotBefore: time.Now().Add(-25 * time.Hour), Sender: fakeSender(func(context.Context, Message) error { f.calls++; return nil })}
	return f
}
func (f *preferenceDispatchFixture) signIn(realm string, bind bool) identity.Session {
	f.t.Helper()
	if f.lastChallenge != "" {
		if _, e := f.db.Exec(f.ctx, `UPDATE otp_challenges SET created_at=clock_timestamp()-interval '61 seconds' WHERE id=$1`, f.lastChallenge); e != nil {
			f.t.Fatal(e)
		}
	}
	otp, err := f.svc.Request(f.ctx, realm, f.phone, f.phone)
	if err != nil {
		f.t.Fatal(err)
	}
	f.lastChallenge = otp.ID
	s, err := f.svc.Verify(f.ctx, realm, otp.ID, "123456")
	if err != nil {
		f.t.Fatal(err)
	}
	if bind {
		if _, err = f.db.Exec(f.ctx, `INSERT INTO notification_devices(installation_id,realm,session_id,transport,token,binding_verified) VALUES($1,$2,$3,'fcm',$4,true)`, identity.NewID("install"), realm, s.ID, "synthetic-preference-"+realm); err != nil {
			f.t.Fatal(err)
		}
	}
	return s
}
func (f *preferenceDispatchFixture) patch(s identity.Session, raw string) identity.NotificationPreferences {
	f.t.Helper()
	p, e := f.svc.NotificationPreferences(f.ctx, s)
	if e != nil {
		f.t.Fatal(e)
	}
	var patch identity.NotificationPreferencesPatch
	if e = json.Unmarshal([]byte(raw), &patch); e != nil {
		f.t.Fatal(e)
	}
	p, e = f.svc.PatchNotificationPreferences(f.ctx, s, patch, p.Version)
	if e != nil || p.DispatchEnforced {
		f.t.Fatal("patch or full enforcement claim", p, e)
	}
	return p
}
func (f *preferenceDispatchFixture) insert(s identity.Session, kind string, created time.Time) int64 {
	f.t.Helper()
	table, owner, _ := table(s.Realm)
	var id int64
	if e := f.db.QueryRow(f.ctx, "INSERT INTO "+table+"("+owner+",kind,title,body,href,event_key,created_at) VALUES($1,$2,'test','test','/booking/', $3,$4) RETURNING id", s.Principal, kind, identity.NewID("event"), created).Scan(&id); e != nil {
		f.t.Fatal(e)
	}
	return id
}
func (f *preferenceDispatchFixture) claim(kind string, s identity.Session, id int64, makeDue bool) *postgres.Job {
	f.t.Helper()
	if makeDue {
		if _, e := f.db.Exec(f.ctx, `UPDATE jobs SET available_at=clock_timestamp() WHERE state='queued' AND kind=$1 AND payload->>'realm'=$2 AND payload->>'notification_id'=$3`, kind, s.Realm, fmt.Sprint(id)); e != nil {
			f.t.Fatal(e)
		}
	}
	j, e := postgres.Claim(f.ctx, f.db, []string{kind}, 30*time.Second)
	if e != nil || j == nil {
		f.t.Fatal("claim", j, e)
	}
	w, e := decodeWork(j)
	if e != nil || w.ID != id || w.Realm != s.Realm || w.Actor != s.Principal {
		f.t.Fatal("unexpected claim", w, e)
	}
	return j
}
func (f *preferenceDispatchFixture) finish(j *postgres.Job) {
	f.t.Helper()
	if e := postgres.Finish(f.ctx, f.db, j, ""); e != nil {
		f.t.Fatal(e)
	}
}
func (f *preferenceDispatchFixture) child(s identity.Session, kind string, created time.Time) (int64, *postgres.Job) {
	f.t.Helper()
	id := f.insert(s, kind, created)
	parent := f.claim("notification.push", s, id, true)
	if e := f.store.Expand(f.ctx, parent); e != nil {
		f.t.Fatal(e)
	}
	f.finish(parent)
	return id, f.claim("notification.push.device", s, id, true)
}
func (f *preferenceDispatchFixture) delivery(j *postgres.Job) (jobState, state, code string, due time.Time, jobAttempts, attempts int) {
	f.t.Helper()
	w, e := decodeWork(j)
	if e != nil {
		f.t.Fatal(e)
	}
	e = f.db.QueryRow(f.ctx, `SELECT j.state,p.state,COALESCE(p.last_error_code,''),j.available_at,j.attempts,p.attempts FROM jobs j CROSS JOIN notification_push_deliveries p WHERE j.id=$1 AND p.realm=$2 AND p.notification_id=$3 AND p.installation_id=$4 AND p.session_id=$5 AND p.binding_generation=$6`, j.ID, w.Realm, w.ID, w.Installation, w.Session, w.Generation).Scan(&jobState, &state, &code, &due, &jobAttempts, &attempts)
	if e != nil {
		f.t.Fatal(e)
	}
	return
}
func (f *preferenceDispatchFixture) counts() (counts [4]int) {
	f.t.Helper()
	if e := f.db.QueryRow(f.ctx, `SELECT (SELECT count(*) FROM provider_notifications),(SELECT count(*) FROM customer_notifications),(SELECT count(*) FROM sms_notification_events),(SELECT count(*) FROM sms_notices)`).Scan(&counts[0], &counts[1], &counts[2], &counts[3]); e != nil {
		f.t.Fatal(e)
	}
	return
}
func (f *preferenceDispatchFixture) expect(j *postgres.Job, state, code string, calls int) {
	f.t.Helper()
	before, callBefore := f.counts(), f.calls
	if e := f.store.Deliver(f.ctx, j); e != nil {
		f.t.Fatal("Deliver", e)
	}
	f.finish(j)
	js, ds, dc, _, _, da := f.delivery(j)
	if js != "complete" || ds != state || dc != code || da != calls || f.calls-callBefore != calls || f.counts() != before {
		f.t.Fatalf("delivery %s %s %s attempts=%d calls=%d; inbox/SMS before=%v after=%v", js, ds, dc, da, f.calls-callBefore, before, f.counts())
	}
}

func TestOptionalPushDispatchCurrentPreferenceAndRecipientScope(t *testing.T) {
	f := newPreferenceDispatchFixture(t)
	customer := f.signIn("customer", true)
	otherDevice := f.signIn("customer", false)
	provider := f.signIn("provider", true)
	if customer.Principal != otherDevice.Principal || customer.Principal != provider.Principal {
		t.Fatalf("fixture expected same numeric owner IDs across realms and same account devices")
	}
	_, j := f.child(customer, "appointment.in_progress", time.Now())
	f.expect(j, "sent", "", 1)
	_, j = f.child(customer, "appointment.completed", time.Now())
	suppressed := j
	// Change preferences after fanout and claim, on a separate active session.
	f.patch(otherDevice, `{"push":{"appointments":false}}`)
	f.expect(j, "suppressed", "policy.preference_disabled", 0)
	// Same numeric ID in provider realm has independent defaults.
	_, j = f.child(provider, "appointment.in_progress", time.Now())
	f.expect(j, "sent", "", 1)
	_, j = f.child(provider, "appointment.completed", time.Now())
	f.expect(j, "suppressed", "policy.optional_recipient", 0)
	f.patch(provider, `{"push":{"appointments":false,"reviews":false},"quiet_hours":{"enabled":true,"start":"00:00","end":"23:59"}}`)
	for _, kind := range []string{"review.comment", "review.reply", "appointment.in_progress"} {
		_, j = f.child(provider, kind, time.Now())
		f.expect(j, "suppressed", "policy.preference_disabled", 0)
	}
	// Existing commitment/unknown kinds are unaffected even on opt-out and
	// quiet-hour accounts. Scope does not extend to their channel defaults.
	for _, kind := range []string{"appointment.confirmed", "appointment.cancelled", "appointment.rescheduled", "booking_request.offered", "fixture.extension"} {
		_, j = f.child(provider, kind, time.Now())
		f.expect(j, "sent", "", 1)
	}
	_, j = f.child(customer, "review.reply", time.Now())
	f.expect(j, "sent", "", 1)
	_, j = f.child(customer, "review.comment", time.Now())
	f.expect(j, "suppressed", "policy.optional_recipient", 0)
	// An existing suppressed event is not replayed merely because the owner
	// later re-enables its optional category.
	f.patch(otherDevice, `{"push":{"appointments":true}}`)
	if js, ds, code, _, _, da := f.delivery(suppressed); js != "complete" || ds != "suppressed" || code != "policy.preference_disabled" || da != 0 {
		t.Fatal("terminal opt-out replayed after preference change", js, ds, code, da)
	}
	_, j = f.child(customer, "appointment.completed", time.Now())
	f.expect(j, "sent", "", 1)
}

func TestOptionalPushDispatchQuietDeferralCurrentRecheckAndExpiry(t *testing.T) {
	f := newPreferenceDispatchFixture(t)
	s := f.signIn("customer", true)
	loc, e := time.LoadLocation("Asia/Tehran")
	if e != nil {
		t.Fatal(e)
	}
	var dbNow time.Time
	if e = f.db.QueryRow(f.ctx, `SELECT clock_timestamp()`).Scan(&dbNow); e != nil {
		t.Fatal(e)
	}
	// Choose a stable, explicitly bounded local window relative to actual DB
	// time; no wall-clock injection in the production Store.
	local := dbNow.In(loc).Truncate(time.Minute)
	start, end := local.Add(-10*time.Minute), local.Add(10*time.Minute)
	f.patch(s, fmt.Sprintf(`{"quiet_hours":{"enabled":true,"start":%q,"end":%q}}`, start.Format("15:04"), end.Format("15:04")))
	id, j := f.child(s, "review.reply", dbNow)
	before, calls := f.counts(), f.calls
	if e = f.store.Deliver(f.ctx, j); !errors.Is(e, postgres.ErrPushHandled) {
		t.Fatalf("quiet should persist deferral, got %v", e)
	}
	js, ds, code, due, ja, da := f.delivery(j)
	if js != "queued" || ds != "pending" || code != "push.quiet_hours" || due.Before(end) || due.After(end.Add(2*time.Second)) || ja != 0 || da != 0 || f.calls != calls || f.counts() != before {
		t.Fatalf("quiet deferral %s %s %s %s %d %d; floor %s", js, ds, code, due, ja, da, end)
	}
	if next, err := postgres.Claim(f.ctx, f.db, []string{"notification.push.device"}, 30*time.Second); err != nil || next != nil {
		t.Fatalf("quiet re-claimed early: %v %v", next, err)
	}
	// Explicit test fixture makes this exact pending job due again without
	// waiting 10 minutes; current preferences must be read on the new lease.
	f.patch(s, `{"push":{"reviews":false}}`)
	f.expect(f.claim("notification.push.device", s, id, true), "suppressed", "policy.preference_disabled", 0)
	f.patch(s, `{"push":{"reviews":true}}`)
	id, j = f.child(s, "review.reply", dbNow)
	if e = f.store.Deliver(f.ctx, j); !errors.Is(e, postgres.ErrPushHandled) {
		t.Fatal("second quiet deferral", e)
	}
	// Turning quiet hours off does not enqueue a new event. The existing
	// still-valid pending event may pass upon normal next re-evaluation.
	f.patch(s, `{"quiet_hours":{"enabled":false}}`)
	f.expect(f.claim("notification.push.device", s, id, true), "sent", "", 1)
	f.patch(s, `{"quiet_hours":{"enabled":true}}`)
	_, j = f.child(s, "appointment.in_progress", dbNow.Add(-23*time.Hour-59*time.Minute))
	f.expect(j, "suppressed", "policy.preference_window_expired", 0)
	// Current active family expires before quiet hours end: do not leave a
	// queued send beyond either its session or event validity.
	if _, e = f.db.Exec(f.ctx, `UPDATE auth_sessions SET expires_at=clock_timestamp()+interval '2 minutes' WHERE id=$1`, s.ID); e != nil {
		t.Fatal(e)
	}
	_, j = f.child(s, "appointment.in_progress", dbNow)
	f.expect(j, "suppressed", "policy.preference_window_expired", 0)
}

func TestOptionalPushDispatchConcurrentPreferenceWriterDefersWithoutDeadlock(t *testing.T) {
	f := newPreferenceDispatchFixture(t)
	s := f.signIn("customer", true)
	// No saved preference row: default version 1 must not win while the
	// account's first write is waiting/holding the preference serialization key.
	id, j := f.child(s, "review.reply", time.Now())
	holder, e := f.db.Begin(f.ctx)
	if e != nil {
		t.Fatal(e)
	}
	defer holder.Rollback(context.Background())
	if _, e = holder.Exec(f.ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, fmt.Sprintf("notification-preferences:%s:%d", s.Realm, s.Principal)); e != nil {
		t.Fatal(e)
	}
	before := f.calls
	ctx, cancel := context.WithTimeout(f.ctx, 3*time.Second)
	defer cancel()
	if e = f.store.Deliver(ctx, j); !errors.Is(e, postgres.ErrPushHandled) {
		t.Fatalf("writer contention: %v", e)
	}
	js, ds, code, due, ja, da := f.delivery(j)
	if js != "queued" || ds != "pending" || code != "push.preference_busy" || !due.After(time.Now()) || ja != 0 || da != 0 || f.calls != before {
		t.Fatalf("busy deferral %s %s %s %s %d %d", js, ds, code, due, ja, da)
	}
	// Essential work with the same account key held still proceeds normally.
	_, essential := f.child(s, "appointment.confirmed", time.Now())
	f.expect(essential, "sent", "", 1)
	if e = holder.Commit(f.ctx); e != nil {
		t.Fatal(e)
	}
	f.patch(s, `{"push":{"reviews":false}}`)
	f.expect(f.claim("notification.push.device", s, id, true), "suppressed", "policy.preference_disabled", 0)
}
