package push

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/postgres"
	"vaghty.com/barbers/internal/shop"
	"vaghty.com/barbers/internal/sms"
	"vaghty.com/barbers/internal/testfixture"
)

// Observe PostgreSQL's actual blocking relation, not a sleep as proof of
// ordering. A completion before the expected lock wait is recorded separately
// (including when this regression is run against the rejected candidate).
func waitRegistrationOrder(t *testing.T, ctx context.Context, db *pgxpool.Pool, blocker, exclude int32, done <-chan error) (pid int32, finished bool, err error) {
	t.Helper()
	deadline := time.Now().Add(4 * time.Second)
	for {
		select {
		case e := <-done:
			return 0, true, e
		default:
		}
		e := db.QueryRow(ctx, `SELECT COALESCE(min(pid),0)::int FROM pg_stat_activity WHERE pid<>$2 AND ($1=ANY(pg_blocking_pids(pid)) OR ($2<>0 AND $2=ANY(pg_blocking_pids(pid))))`, blocker, exclude).Scan(&pid)
		if e != nil {
			t.Fatal(e)
		}
		if pid != 0 {
			return pid, false, nil
		}
		if time.Now().After(deadline) {
			t.Fatal("no real blocking relation or completion observed")
		}
		select {
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		case <-time.After(10 * time.Millisecond):
		}
	}
}
func makePagingAccount(t *testing.T, ctx context.Context, db *pgxpool.Pool, realm string) int64 {
	t.Helper()
	var id int64
	key := identity.NewID("order-account")
	if e := db.QueryRow(ctx, "INSERT INTO "+realm+"s(public_id,phone_key,phone_cipher) VALUES($1,$2,$2) RETURNING id", key, []byte(key)).Scan(&id); e != nil {
		t.Fatal(e)
	}
	return id
}
func makePagingSession(t *testing.T, ctx context.Context, db *pgxpool.Pool, realm string, actor int64) identity.Session {
	t.Helper()
	id := identity.NewID("ses")
	if _, e := db.Exec(ctx, "INSERT INTO auth_sessions(id,realm,"+realm+"_id,access_hash) VALUES($1,$2,$3,$4)", id, realm, actor, []byte(id)); e != nil {
		t.Fatal(e)
	}
	return identity.Session{ID: id, Realm: realm, Principal: actor}
}
func registerPagingDevice(ctx context.Context, s shop.Store, session identity.Session, installation string) error {
	return s.RegisterNotificationDevice(ctx, session, shop.NotificationDevice{InstallationID: installation, Transport: "fcm", Token: "synthetic-order-" + installation, Permission: "granted"})
}
func pagingGeneration(t *testing.T, ctx context.Context, db *pgxpool.Pool, realm, install string) int64 {
	t.Helper()
	var g int64
	if e := db.QueryRow(ctx, `SELECT generation FROM notification_devices WHERE realm=$1 AND installation_id=$2`, realm, install).Scan(&g); e != nil {
		t.Fatal(e)
	}
	return g
}
func TestRealRegistrationOrdersFanoutHighWater(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	base := testfixture.IsolatedPushQueue(t, ctx)
	cfg := base.Config()
	cfg.MaxConns = max(cfg.MaxConns, 8)
	db, e := pgxpool.NewWithConfig(ctx, cfg)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(db.Close)
	reg := shop.Store{DB: db}
	st := &Store{DB: db, NotBefore: time.Now().Add(-time.Hour), Sender: fakeSender(func(context.Context, Message) error { t.Error("fanout called vendor"); return nil })}
	// Test-only trigger blocks a real registration AFTER default nextval has
	// allocated a generation, without changing production migration bytes.
	// It exists exclusively in the generated disposable test namespace.
	if _, e = db.Exec(ctx, `CREATE TABLE registration_barrier_fixture(installation_id text PRIMARY KEY,lock_id bigint NOT NULL);
 CREATE FUNCTION registration_barrier_fixture() RETURNS trigger LANGUAGE plpgsql AS $$
 DECLARE barrier bigint; BEGIN
 SELECT lock_id INTO barrier FROM registration_barrier_fixture WHERE installation_id=NEW.installation_id;
 IF FOUND THEN PERFORM pg_advisory_xact_lock(barrier); END IF;
 RETURN NEW; END $$;
 CREATE TRIGGER registration_barrier_fixture AFTER INSERT ON notification_devices FOR EACH ROW EXECUTE FUNCTION registration_barrier_fixture()`); e != nil {
		t.Fatal(e)
	}
	for _, realm := range []string{"provider", "customer"} {
		t.Run(realm, func(t *testing.T) {
			actor := makePagingAccount(t, ctx, db, realm)
			a := makePagingSession(t, ctx, db, realm, actor)
			b := makePagingSession(t, ctx, db, realm, actor)
			// Session B already owns one old eligible installation; page inserts
			// take implicit FK key-share locks on it, exposing any owner/session
			// lock-order cycle if snapshot kept its owner lock during fanout.
			if e := registerPagingDevice(ctx, reg, b, identity.NewID("b-existing")); e != nil {
				t.Fatal(e)
			}
			var session identity.Session
			for i := 1; i < 50; i++ {
				if (i-1)%10 == 0 {
					session = makePagingSession(t, ctx, db, realm, actor)
				}
				if e := registerPagingDevice(ctx, reg, session, identity.NewID("existing")); e != nil {
					t.Fatal(e)
				}
			}
			aInst, bInst := identity.NewID("delayed-a"), identity.NewID("later-b")
			barrier := time.Now().UnixNano()
			if _, e := db.Exec(ctx, `INSERT INTO registration_barrier_fixture(installation_id,lock_id) VALUES($1,$2)`, aInst, barrier); e != nil {
				t.Fatal(e)
			}
			holder, e := db.Begin(ctx)
			if e != nil {
				t.Fatal(e)
			}
			defer holder.Rollback(context.Background())
			if _, e = holder.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, barrier); e != nil {
				t.Fatal(e)
			}
			var holderPID int32
			if e = holder.QueryRow(ctx, `SELECT pg_backend_pid()`).Scan(&holderPID); e != nil {
				t.Fatal(e)
			}
			aDone := make(chan error, 1)
			go func() { aDone <- registerPagingDevice(ctx, reg, a, aInst) }()
			aPID, aFinished, aErr := waitRegistrationOrder(t, ctx, db, holderPID, 0, aDone)
			if aFinished {
				t.Fatal("first registration did not block after allocation", aErr)
			}
			var reserved int64
			if e = db.QueryRow(ctx, `SELECT last_value FROM notification_binding_generation`).Scan(&reserved); e != nil {
				t.Fatal(e)
			}
			bDone := make(chan error, 1)
			go func() { bDone <- registerPagingDevice(ctx, reg, b, bInst) }()
			bPID, bFinished, bErr := waitRegistrationOrder(t, ctx, db, aPID, 0, bDone)
			if bFinished {
				t.Error("same-owner later registration committed before blocked generation", bErr)
			} else {
				var last int64
				if e = db.QueryRow(ctx, `SELECT last_value FROM notification_binding_generation`).Scan(&last); e != nil || last != reserved {
					t.Error("later registration allocated before earlier commit", last, reserved, e)
				}
			}
			var nid int64
			if e = db.QueryRow(ctx, "INSERT INTO "+realm+"_notifications("+realm+"_id,kind,title,body,href,event_key) VALUES($1,'appointment.confirmed','test','test','/booking/', $2) RETURNING id", actor, identity.NewID("order-notification")).Scan(&nid); e != nil {
				t.Fatal(e)
			}
			if _, e = db.Exec(ctx, `UPDATE jobs SET available_at=clock_timestamp() WHERE kind='notification.push' AND payload->>'realm'=$1 AND payload->>'notification_id'=$2`, realm, fmt.Sprint(nid)); e != nil {
				t.Fatal(e)
			}
			root, e := postgres.Claim(ctx, db, []string{"notification.push"}, 30*time.Second)
			if e != nil || root == nil {
				t.Fatal(root, e)
			}
			rootDone := make(chan error, 1)
			go func() { rootDone <- st.Expand(ctx, root) }()
			_, rootFinished, rootErr := waitRegistrationOrder(t, ctx, db, aPID, bPID, rootDone)
			if rootFinished {
				t.Error("snapshot completed before blocked same-owner generation committed", rootErr)
			}
			// Release the exact blocked registration. The second registration and
			// snapshot are now ordered by owner lock; no allocation below a persisted
			// cap can remain invisible. Both real registration calls must finish.
			if e = holder.Commit(ctx); e != nil {
				t.Fatal(e)
			}
			if e = <-aDone; e != nil {
				t.Fatal(e)
			}
			if !bFinished {
				if e = <-bDone; e != nil {
					t.Fatal(e)
				}
			} else if bErr != nil {
				t.Fatal(bErr)
			}
			if !rootFinished {
				if e = <-rootDone; e != nil {
					t.Fatal(e)
				}
			} else if rootErr != nil {
				t.Fatal(rootErr)
			}
			aGen, bGen := pagingGeneration(t, ctx, db, realm, aInst), pagingGeneration(t, ctx, db, realm, bInst)
			if aGen != reserved || bGen <= aGen {
				t.Fatal("unexpected real generation ordering", aGen, bGen, reserved)
			}
			var payload json.RawMessage
			var bound struct {
				HighWater *int64 `json:"fanout_high_water"`
			}
			if e = db.QueryRow(ctx, `SELECT payload FROM jobs WHERE id=$1`, root.ID).Scan(&payload); e != nil {
				t.Fatal(e)
			}
			if e = json.Unmarshal(payload, &bound); e != nil || bound.HighWater == nil {
				t.Fatal("missing durable high-water", e)
			}
			if !rootFinished && *bound.HighWater < aGen {
				t.Fatal("snapshot omitted earlier committed generation", *bound.HighWater, aGen)
			}
			if e = postgres.Finish(ctx, db, root, ""); e != nil {
				t.Fatal(e)
			}
			continuations := 0
			for {
				page, e := postgres.Claim(ctx, db, []string{"notification.push"}, 30*time.Second)
				if e != nil {
					t.Fatal(e)
				}
				if page == nil {
					break
				}
				continuations++
				if continuations > 2 {
					t.Fatal("unexpected continuation fork")
				}
				if e = st.Expand(ctx, page); e != nil {
					t.Fatal(e)
				}
				if e = postgres.Finish(ctx, db, page, ""); e != nil {
					t.Fatal(e)
				}
			}
			var total, aCount, bCount int
			if e = db.QueryRow(ctx, `SELECT count(*),count(*) FILTER(WHERE installation_id=$3),count(*) FILTER(WHERE installation_id=$4) FROM notification_push_deliveries WHERE realm=$1 AND notification_id=$2`, realm, nid, aInst, bInst).Scan(&total, &aCount, &bCount); e != nil {
				t.Fatal(e)
			}
			// If old code captured while A was invisible, including A on later
			// pages is the exact historical failure. Corrected capture waits A;
			// B inclusion is determined by whether B committed before that bound.
			wantA := 1
			if rootFinished {
				wantA = 0
			}
			wantB := 0
			if bGen <= *bound.HighWater {
				wantB = 1
			}
			if total != 50+wantA+wantB || aCount != wantA || bCount != wantB {
				t.Error("initial committed membership grew/lost", total, aCount, bCount, "want", 50+wantA+wantB, wantA, wantB)
			}
			if _, e = db.Exec(ctx, `UPDATE jobs SET state='complete',completed_at=clock_timestamp() WHERE kind='notification.push.device' AND payload->>'realm'=$1 AND payload->>'notification_id'=$2`, realm, fmt.Sprint(nid)); e != nil {
				t.Fatal(e)
			}
		})
	}
}

func TestOwnerGenerationWaitDoesNotBreakRevocationOrExpiry(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	base := testfixture.IsolatedPushQueue(t, ctx)
	cfg := base.Config()
	cfg.MaxConns = max(cfg.MaxConns, 8)
	db, e := pgxpool.NewWithConfig(ctx, cfg)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(db.Close)
	reg := shop.Store{DB: db}
	svc, e := identity.New(db, bytes.Repeat([]byte{27}, 32), sms.TestSender{})
	if e != nil {
		t.Fatal(e)
	}
	for _, realm := range []string{"provider", "customer"} {
		t.Run(realm, func(t *testing.T) {
			actor := makePagingAccount(t, ctx, db, realm)
			current := makePagingSession(t, ctx, db, realm, actor)
			target := makePagingSession(t, ctx, db, realm, actor)
			holder, e := db.Begin(ctx)
			if e != nil {
				t.Fatal(e)
			}
			defer holder.Rollback(context.Background())
			if e = postgres.LockNotificationOwnerGeneration(ctx, holder, realm, actor); e != nil {
				t.Fatal(e)
			}
			var holderPID int32
			if e = holder.QueryRow(ctx, `SELECT pg_backend_pid()`).Scan(&holderPID); e != nil {
				t.Fatal(e)
			}
			inst := identity.NewID("revoke-target")
			regDone := make(chan error, 1)
			go func() { regDone <- registerPagingDevice(ctx, reg, target, inst) }()
			regPID, finished, err := waitRegistrationOrder(t, ctx, db, holderPID, 0, regDone)
			if finished {
				t.Fatal("registration did not wait on owner before allocation", err)
			}
			revokeDone := make(chan error, 1)
			go func() { revokeDone <- svc.RevokeSession(ctx, current, target.ID, identity.NewID("request")) }()
			_, finished, err = waitRegistrationOrder(t, ctx, db, regPID, 0, revokeDone)
			if finished {
				t.Fatal("revocation did not wait on registration family lock", err)
			}
			if e = holder.Commit(ctx); e != nil {
				t.Fatal(e)
			}
			if e = <-regDone; e != nil {
				t.Fatal(e)
			}
			if e = <-revokeDone; e != nil {
				t.Fatal(e)
			}
			var revoked, exists bool
			if e = db.QueryRow(ctx, `SELECT revoked_at IS NOT NULL,EXISTS(SELECT 1 FROM notification_devices WHERE session_id=$1) FROM auth_sessions WHERE id=$1`, target.ID).Scan(&revoked, &exists); e != nil || !revoked || exists {
				t.Fatal("revocation lost to owner waiter", revoked, exists, e)
			}
			// A session that expires while waiting on owner must not allocate or
			// persist a device afterwards, even though its session row is still held.
			expired := makePagingSession(t, ctx, db, realm, actor)
			holder2, e := db.Begin(ctx)
			if e != nil {
				t.Fatal(e)
			}
			defer holder2.Rollback(context.Background())
			if e = postgres.LockNotificationOwnerGeneration(ctx, holder2, realm, actor); e != nil {
				t.Fatal(e)
			}
			if e = holder2.QueryRow(ctx, `SELECT pg_backend_pid()`).Scan(&holderPID); e != nil {
				t.Fatal(e)
			}
			if _, e = db.Exec(ctx, `UPDATE auth_sessions SET expires_at=clock_timestamp()+interval '2 seconds' WHERE id=$1`, expired.ID); e != nil {
				t.Fatal(e)
			}
			expiredDone := make(chan error, 1)
			go func() { expiredDone <- registerPagingDevice(ctx, reg, expired, identity.NewID("expires-owner")) }()
			_, finished, err = waitRegistrationOrder(t, ctx, db, holderPID, 0, expiredDone)
			if finished {
				t.Fatal("expired fixture did not wait", err)
			}
			for {
				var passed bool
				if e = db.QueryRow(ctx, `SELECT expires_at<=clock_timestamp() FROM auth_sessions WHERE id=$1`, expired.ID).Scan(&passed); e != nil {
					t.Fatal(e)
				}
				if passed {
					break
				}
				select {
				case <-ctx.Done():
					t.Fatal(ctx.Err())
				case <-time.After(10 * time.Millisecond):
				}
			}
			if e = holder2.Commit(ctx); e != nil {
				t.Fatal(e)
			}
			if e = <-expiredDone; e != identity.ErrSession {
				t.Fatal("expired owner waiter accepted", e)
			}
			if e = db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM notification_devices WHERE session_id=$1)`, expired.ID).Scan(&exists); e != nil || exists {
				t.Fatal("expired waiter wrote binding", e)
			}
		})
	}
}

// A registration holds FOR UPDATE on its session while waiting for the owner
// generation lock. Delivery INSERT has an implicit FK key-share session lock.
// Capture must release owner before any such insert, not merely avoid explicit
// session locks in the selection query.
func TestFanoutSnapshotReleasesOwnerBeforeDeliveryFK(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	base := testfixture.IsolatedPushQueue(t, ctx)
	cfg := base.Config()
	cfg.MaxConns = max(cfg.MaxConns, 8)
	db, e := pgxpool.NewWithConfig(ctx, cfg)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(db.Close)
	reg := shop.Store{DB: db}
	st := &Store{DB: db, NotBefore: time.Now().Add(-time.Hour), Sender: fakeSender(func(context.Context, Message) error { t.Error("fanout called vendor"); return nil })}
	if _, e = db.Exec(ctx, `CREATE TABLE snapshot_barrier_fixture(job_id bigint PRIMARY KEY,lock_id bigint NOT NULL);
 CREATE FUNCTION snapshot_barrier_fixture() RETURNS trigger LANGUAGE plpgsql AS $$
 DECLARE barrier bigint; BEGIN
 IF NEW.payload ? 'fanout_high_water' AND NOT NEW.payload ? 'fanout_done' THEN
   SELECT lock_id INTO barrier FROM snapshot_barrier_fixture WHERE job_id=NEW.id;
   IF FOUND THEN PERFORM pg_advisory_xact_lock(barrier); END IF;
 END IF;
 RETURN NEW; END $$;
 CREATE TRIGGER snapshot_barrier_fixture AFTER UPDATE OF payload ON jobs FOR EACH ROW EXECUTE FUNCTION snapshot_barrier_fixture()`); e != nil {
		t.Fatal(e)
	}
	for _, realm := range []string{"provider", "customer"} {
		t.Run(realm, func(t *testing.T) {
			actor := makePagingAccount(t, ctx, db, realm)
			session := makePagingSession(t, ctx, db, realm, actor)
			oldInst, newInst := identity.NewID("existing-fk"), identity.NewID("waiter-fk")
			if e := registerPagingDevice(ctx, reg, session, oldInst); e != nil {
				t.Fatal(e)
			}
			oldGen := pagingGeneration(t, ctx, db, realm, oldInst)
			var nid int64
			if e := db.QueryRow(ctx, "INSERT INTO "+realm+"_notifications("+realm+"_id,kind,title,body,href,event_key) VALUES($1,'appointment.confirmed','test','test','/booking/', $2) RETURNING id", actor, identity.NewID("fk-notification")).Scan(&nid); e != nil {
				t.Fatal(e)
			}
			if _, e := db.Exec(ctx, `UPDATE jobs SET available_at=clock_timestamp() WHERE kind='notification.push' AND payload->>'realm'=$1 AND payload->>'notification_id'=$2`, realm, fmt.Sprint(nid)); e != nil {
				t.Fatal(e)
			}
			job, e := postgres.Claim(ctx, db, []string{"notification.push"}, 30*time.Second)
			if e != nil || job == nil {
				t.Fatal(job, e)
			}
			barrier := time.Now().UnixNano()
			if _, e = db.Exec(ctx, `INSERT INTO snapshot_barrier_fixture(job_id,lock_id) VALUES($1,$2)`, job.ID, barrier); e != nil {
				t.Fatal(e)
			}
			holder, e := db.Begin(ctx)
			if e != nil {
				t.Fatal(e)
			}
			defer holder.Rollback(context.Background())
			if _, e = holder.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, barrier); e != nil {
				t.Fatal(e)
			}
			var holderPID int32
			if e = holder.QueryRow(ctx, `SELECT pg_backend_pid()`).Scan(&holderPID); e != nil {
				t.Fatal(e)
			}
			rootDone := make(chan error, 1)
			go func() { rootDone <- st.Expand(ctx, job) }()
			rootPID, finished, err := waitRegistrationOrder(t, ctx, db, holderPID, 0, rootDone)
			if finished {
				t.Fatal("snapshot did not stop at durable bound update", err)
			}
			regDone := make(chan error, 1)
			go func() { regDone <- registerPagingDevice(ctx, reg, session, newInst) }()
			_, finished, err = waitRegistrationOrder(t, ctx, db, rootPID, 0, regDone)
			if finished {
				t.Fatal("registration did not wait on snapshot owner lock", err)
			}
			// At this point the actual root owns generation lock, and the actual
			// register owns its session row. Release snapshot barrier; both must
			// complete, proving no held-owner/child-FK cycle.
			if e = holder.Commit(ctx); e != nil {
				t.Fatal(e)
			}
			if e = <-rootDone; e != nil {
				t.Fatal("fanout FK deadlock", e)
			}
			if e = <-regDone; e != nil {
				t.Fatal("registration deadlock", e)
			}
			if e = postgres.Finish(ctx, db, job, ""); e != nil {
				t.Fatal(e)
			}
			var total, oldCount, newCount int
			if e = db.QueryRow(ctx, `SELECT count(*),count(*) FILTER(WHERE installation_id=$3),count(*) FILTER(WHERE installation_id=$4) FROM notification_push_deliveries WHERE realm=$1 AND notification_id=$2`, realm, nid, oldInst, newInst).Scan(&total, &oldCount, &newCount); e != nil || total != 1 || oldCount != 1 || newCount != 0 {
				t.Fatal("bounded membership changed", total, oldCount, newCount, e)
			}
			var raw json.RawMessage
			var bound struct {
				HighWater *int64 `json:"fanout_high_water"`
			}
			if e = db.QueryRow(ctx, `SELECT payload FROM jobs WHERE id=$1`, job.ID).Scan(&raw); e != nil || json.Unmarshal(raw, &bound) != nil || bound.HighWater == nil || *bound.HighWater != oldGen {
				t.Fatal("snapshot cap changed", bound, e)
			}
			if pagingGeneration(t, ctx, db, realm, newInst) <= oldGen {
				t.Fatal("new binding not above committed bound")
			}
		})
	}
}
