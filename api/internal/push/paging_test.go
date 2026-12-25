package push

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/postgres"
	"vaghty.com/barbers/internal/shop"
	"vaghty.com/barbers/internal/testfixture"
)

func TestBoundedResumablePushFanout(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	db := testfixture.IsolatedPushQueue(t, ctx)
	st := &Store{DB: db, NotBefore: time.Now().Add(-time.Hour), Sender: fakeSender(func(context.Context, Message) error { t.Error("fanout called vendor"); return nil })}
	registration := shop.Store{DB: db}
	for _, realm := range []string{"provider", "customer"} {
		t.Run(realm, func(t *testing.T) {
			makeAccount := func() int64 {
				t.Helper()
				key := identity.NewID("fixture-user")
				var id int64
				if e := db.QueryRow(ctx, "INSERT INTO "+realm+"s(public_id,phone_key,phone_cipher) VALUES($1,$2,$2) RETURNING id", key, []byte(key)).Scan(&id); e != nil {
					t.Fatal(e)
				}
				return id
			}
			makeSession := func(actor int64) identity.Session {
				t.Helper()
				sess := identity.NewID("fixture-session")
				if _, e := db.Exec(ctx, "INSERT INTO auth_sessions(id,realm,"+realm+"_id,access_hash) VALUES($1,$2,$3,$4)", sess, realm, actor, []byte(sess)); e != nil {
					t.Fatal(e)
				}
				return identity.Session{ID: sess, Realm: realm, Principal: actor}
			}
			makeDevice := func(session identity.Session) (string, int64) {
				t.Helper()
				install := identity.NewID("interested-device")
				var gen int64
				if e := registration.RegisterNotificationDevice(ctx, session, shop.NotificationDevice{InstallationID: install, Transport: "fcm", Token: "synthetic-only-" + install, Permission: "granted"}); e != nil {
					t.Fatal(e)
				}
				if e := db.QueryRow(ctx, `SELECT generation FROM notification_devices WHERE realm=$1 AND installation_id=$2 AND session_id=$3`, realm, install, session.ID).Scan(&gen); e != nil {
					t.Fatal(e)
				}
				return install, gen
			}
			insert := func(actor int64) int64 {
				t.Helper()
				var id int64
				if e := db.QueryRow(ctx, "INSERT INTO "+realm+"_notifications("+realm+"_id,kind,title,body,href,event_key) VALUES($1,'appointment.confirmed','test','test','/booking/', $2) RETURNING id", actor, identity.NewID("event")).Scan(&id); e != nil {
					t.Fatal(e)
				}
				// Only bring this exact root parent forward from the existing 20s delay.
				if _, e := db.Exec(ctx, `UPDATE jobs SET available_at=clock_timestamp() WHERE kind='notification.push' AND payload->>'realm'=$1 AND payload->>'notification_id'=$2`, realm, fmt.Sprint(id)); e != nil {
					t.Fatal(e)
				}
				return id
			}
			claim := func(id int64) *postgres.Job {
				t.Helper()
				j, e := postgres.Claim(ctx, db, []string{"notification.push"}, 30*time.Second)
				if e != nil || j == nil {
					t.Fatal(j, e)
				}
				var w work
				if json.Unmarshal(j.Payload, &w) != nil || w.ID != id || w.Realm != realm {
					t.Fatal("unexpected fanout claim")
				}
				return j
			}
			finish := func(j *postgres.Job) {
				t.Helper()
				if e := postgres.Finish(ctx, db, j, ""); e != nil {
					t.Fatal(e)
				}
			}
			count := func(id int64) (n, d int) {
				t.Helper()
				if e := db.QueryRow(ctx, `SELECT count(*) FROM notification_push_deliveries WHERE realm=$1 AND notification_id=$2`, realm, id).Scan(&n); e != nil {
					t.Fatal(e)
				}
				if e := db.QueryRow(ctx, `SELECT count(*) FROM jobs WHERE kind='notification.push.device' AND payload->>'realm'=$1 AND payload->>'notification_id'=$2`, realm, fmt.Sprint(id)).Scan(&d); e != nil {
					t.Fatal(e)
				}
				return
			}
			actor := makeAccount()
			var lastSess identity.Session
			var lastInstall string
			var high int64
			for i := 0; i < 121; i++ {
				if i%10 == 0 {
					lastSess = makeSession(actor)
				}
				lastInstall, high = makeDevice(lastSess)
			}
			id := insert(actor)
			root := claim(id)
			if e := st.Expand(ctx, root); e != nil {
				t.Fatal("first bounded page", e)
			}
			if n, d := count(id); n != 50 || d != 50 {
				t.Fatal("first page not bounded", n, d)
			}
			// Persisted high-water belongs to the event, not to an ephemeral worker.
			var raw json.RawMessage
			if e := db.QueryRow(ctx, `SELECT payload FROM jobs WHERE id=$1`, root.ID).Scan(&raw); e != nil {
				t.Fatal(e)
			}
			var saved work
			if json.Unmarshal(raw, &saved) != nil || saved.FanoutHighWater == nil || *saved.FanoutHighWater != high {
				t.Fatal("missing high-water")
			}
			// New registration and rotation beyond the bound cannot join future pages.
			late, _ := makeDevice(lastSess)
			var rotated int64
			if e := registration.RegisterNotificationDevice(ctx, lastSess, shop.NotificationDevice{InstallationID: lastInstall, Transport: "fcm", Token: "synthetic-rotated-" + lastInstall, Permission: "granted"}); e != nil {
				t.Fatal(e)
			}
			if e := db.QueryRow(ctx, `SELECT generation FROM notification_devices WHERE realm=$1 AND installation_id=$2`, realm, lastInstall).Scan(&rotated); e != nil || rotated <= high {
				t.Fatal(rotated, e)
			}
			// A member of the already committed first page disappears.
			// Replaying the root must NOT fill its vacated slot or fork a
			// second continuation; the historical child will revalidate.
			var removed, removedSession string
			if e := db.QueryRow(ctx, `SELECT installation_id,session_id FROM notification_push_deliveries WHERE realm=$1 AND notification_id=$2 ORDER BY binding_generation LIMIT 1`, realm, id).Scan(&removed, &removedSession); e != nil {
				t.Fatal(e)
			}
			if e := registration.DeleteNotificationDevice(ctx, identity.Session{ID: removedSession, Realm: realm, Principal: actor}, removed); e != nil {
				t.Fatal(e)
			}
			// Simulate lost parent acknowledgment with the old in-memory payload.
			if e := st.Expand(ctx, root); e != nil {
				t.Fatal("root replay", e)
			}
			if n, d := count(id); n != 50 || d != 50 {
				t.Fatal("replay expanded more devices", n, d)
			}
			finish(root)
			page2 := claim(id)
			if e := st.Expand(ctx, page2); e != nil {
				t.Fatal(e)
			}
			if n, d := count(id); n != 100 || d != 100 {
				t.Fatal("second page mismatch", n, d)
			}
			if e := st.Expand(ctx, page2); e != nil {
				t.Fatal(e)
			}
			if n, d := count(id); n != 100 || d != 100 {
				t.Fatal("continuation replay duplicated", n, d)
			}
			finish(page2)
			page3 := claim(id)
			if e := st.Expand(ctx, page3); e != nil {
				t.Fatal(e)
			}
			finish(page3)
			if n, d := count(id); n != 120 || d != 120 {
				t.Fatal("final page lost eligible or admitted later binding", n, d)
			}
			var skipped int
			if e := db.QueryRow(ctx, `SELECT count(*) FROM notification_push_deliveries WHERE realm=$1 AND notification_id=$2 AND installation_id=ANY($3)`, realm, id, []string{late, lastInstall}).Scan(&skipped); e != nil || skipped != 0 {
				t.Fatal("post-bound device expanded", skipped, e)
			}
			if j, e := postgres.Claim(ctx, db, []string{"notification.push"}, 30*time.Second); e != nil || j != nil {
				t.Fatal("unexpected continuation", j, e)
			}
			// Close only these synthetic children, without dispatching them.
			if _, e := db.Exec(ctx, `UPDATE jobs SET state='complete',completed_at=clock_timestamp() WHERE kind='notification.push.device' AND payload->>'realm'=$1 AND payload->>'notification_id'=$2`, realm, fmt.Sprint(id)); e != nil {
				t.Fatal(e)
			}
			emptyActor := makeAccount()
			empty := insert(emptyActor)
			emptyRoot := claim(empty)
			if e := st.Expand(ctx, emptyRoot); e != nil {
				t.Fatal(e)
			}
			_, _ = makeDevice(makeSession(emptyActor))
			if e := st.Expand(ctx, emptyRoot); e != nil {
				t.Fatal(e)
			}
			finish(emptyRoot)
			if n, d := count(empty); n != 0 || d != 0 {
				t.Fatal("empty snapshot resurrected", n, d)
			}
		})
	}
}
