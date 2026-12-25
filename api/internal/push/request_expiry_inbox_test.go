package push

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"vaghty.com/barbers/internal/postgres"
)

func TestProviderRequestExpiryInboxOnlyRemoteAdmission(t *testing.T) {
	f := newPreferenceDispatchFixture(t)
	provider := f.signIn("provider", true)
	customer := f.signIn("customer", true)
	for _, kind := range []string{"booking_request.expired", "custom_booking_request.expired"} {
		id := f.insert(provider, kind, time.Now())
		var queued int
		if e := f.db.QueryRow(f.ctx, `SELECT count(*) FROM jobs WHERE dedupe_key=$1`, fmt.Sprintf("notification:push:provider:%d", id)).Scan(&queued); e != nil || queued != 0 {
			t.Fatal("new provider expiry queued remote", kind, queued, e)
		}
		// A historical parent/child lease could have been created before this
		// policy. Both admission layers must suppress without calling sender.
		w := work{Realm: provider.Realm, ID: id, Actor: provider.Principal, SchemaVersion: 2}
		b, _ := json.Marshal(w)
		if e := postgres.InTx(f.ctx, f.db, func(tx pgx.Tx) error {
			return postgres.Enqueue(f.ctx, tx, "notification.push", fmt.Sprintf("notification:push:provider:%d", id), b, time.Now())
		}); e != nil {
			t.Fatal(e)
		}
		parent := f.claim("notification.push", provider, id, true)
		if e := f.store.Expand(f.ctx, parent); e != nil {
			t.Fatal(e)
		}
		f.finish(parent)
		if e := f.db.QueryRow(f.ctx, `SELECT count(*) FROM notification_push_deliveries WHERE realm='provider' AND notification_id=$1`, id).Scan(&queued); e != nil || queued != 0 {
			t.Fatal("old provider expiry parent expanded", queued, e)
		}
		if e := f.db.QueryRow(f.ctx, `SELECT installation_id,generation FROM notification_devices WHERE realm='provider' AND session_id=$1`, provider.ID).Scan(&w.Installation, &w.Generation); e != nil {
			t.Fatal(e)
		}
		w.Session = provider.ID
		if _, e := f.db.Exec(f.ctx, `INSERT INTO notification_push_deliveries(realm,notification_id,installation_id,session_id,binding_generation) VALUES('provider',$1,$2,$3,$4)`, id, w.Installation, w.Session, w.Generation); e != nil {
			t.Fatal(e)
		}
		b, _ = json.Marshal(w)
		if e := postgres.InTx(f.ctx, f.db, func(tx pgx.Tx) error {
			return postgres.Enqueue(f.ctx, tx, "notification.push.device", fmt.Sprintf("notification:push:device:provider:%d:%s", id, w.Installation), b, time.Now())
		}); e != nil {
			t.Fatal(e)
		}
		f.expect(f.claim("notification.push.device", provider, id, true), "suppressed", "policy.disabled", 0)
		// Existing customer expiry event remains eligible by the prior policy.
		_, child := f.child(customer, kind, time.Now())
		f.expect(child, "sent", "", 1)
	}
	// Ordinary provider request messaging remains eligible; unknown kinds and
	// actual transport permission are independent of this narrow recipient rule.
	_, child := f.child(provider, "booking_request.requested", time.Now())
	f.expect(child, "sent", "", 1)
}
