package geodiscovery

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/postgres"
	"vaghty.com/barbers/migrations"
)

func pinFixture(t *testing.T) (PinStore, *pgxpool.Pool, int64, int64, string) {
	t.Helper()
	ctx := context.Background()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL required")
	}
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	if err = migrations.Apply(ctx, db); err != nil {
		t.Fatal(err)
	}
	makeOwner := func() (int64, string) {
		uid := identity.NewID("owner")
		biz := identity.NewID("biz")
		var n int64
		if err := db.QueryRow(ctx, `INSERT INTO providers(public_id,phone_key,phone_cipher,name)
			VALUES($1,$2,$2,'test fixture') RETURNING id`, uid, []byte(uid)).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(ctx, `INSERT INTO businesses(id,owner_id,document) VALUES($1,$2,'{}')`, biz, n); err != nil {
			t.Fatal(err)
		}
		return n, biz
	}
	owner, biz := makeOwner()
	other, _ := makeOwner()
	role := pgx.Identifier{identity.NewID("pin_app")}.Sanitize()
	for _, stmt := range []string{
		"CREATE ROLE " + role + " NOLOGIN NOBYPASSRLS",
		"GRANT USAGE ON SCHEMA public TO " + role,
		"GRANT SELECT,UPDATE ON businesses TO " + role,
		"GRANT SELECT,INSERT,UPDATE ON business_location_pins,command_results TO " + role,
	} {
		if _, err := db.Exec(ctx, stmt); err != nil {
			t.Fatal(err)
		}
	}
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	cfg.AfterConnect = func(ctx context.Context, conn *pgx.Conn) error {
		_, err := conn.Exec(ctx, "SET ROLE "+role)
		return err
	}
	app, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Close)
	return PinStore{DB: app}, db, owner, other, biz
}

func TestOwnerPinConsentLifecycleWithRowPolicy(t *testing.T) {
	s, db, owner, other, biz := pinFixture(t)
	ctx := context.Background()
	write := func(action string, version int64, point *Point) (postgres.Result, error) {
		return s.Mutate(ctx, owner, biz, identity.NewID("key"), func() PinChange {
			active := PinChange{Action: action, Expected: version, Point: point}
			if action == "approve" {
				current, err := s.Read(ctx, owner, biz)
				if err != nil {
					t.Fatal(err)
				}
				active.ExpectedPublication = current.PublicationEpoch
			}
			return active
		}())
	}
	check := func(action string, expected int64, point *Point, revision int64, approved bool) {
		t.Helper()
		r, err := write(action, expected, point)
		var out PinMutation
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(r.Body, &out); err != nil || out != (PinMutation{Revision: revision, Approved: approved}) {
			t.Fatalf("mutation %s = %+v, %v", action, out, err)
		}
		if bytes.Contains(r.Body, []byte("latitude")) || bytes.Contains(r.Body, []byte("longitude")) {
			t.Fatalf("cached response contains private coordinates: %s", r.Body)
		}
	}
	p := &Point{Latitude: 0, Longitude: 0}
	if out, err := s.Read(ctx, owner, biz); err != nil || out != (OwnerPin{PublicationEpoch: 1}) {
		t.Fatalf("no draft: %+v %v", out, err)
	}
	check("save", 0, p, 1, false)
	if out, err := s.Read(ctx, owner, biz); err != nil || out.Point == nil || *out.Point != *p || out.Approved {
		t.Fatalf("saved draft: %+v %v", out, err)
	}
	if _, err := s.Read(ctx, other, biz); !errors.Is(err, ErrPinNotFound) {
		t.Fatalf("foreign owner read: %v", err)
	}
	if _, err := s.Mutate(ctx, other, biz, identity.NewID("key"), PinChange{Action: "revoke", Expected: 1}); !errors.Is(err, ErrPinNotFound) {
		t.Fatalf("foreign owner mutate: %v", err)
	}

	// The app role without a scoped owner cannot see the row, independently
	// of the store's explicit ownership predicates.
	var n int
	if err := s.DB.QueryRow(ctx, `SELECT COUNT(*) FROM business_location_pins WHERE business_id=$1`, biz).Scan(&n); err != nil || n != 0 {
		t.Fatalf("ambient query: %d %v", n, err)
	}
	if _, err := write("approve", 1, nil); !errors.Is(err, ErrPinConflict) {
		t.Fatalf("unpublished business: %v", err)
	}
	if _, err := db.Exec(ctx, `UPDATE businesses SET published=true WHERE id=$1`, biz); err != nil {
		t.Fatal(err)
	}
	check("approve", 1, nil, 2, true)
	check("revoke", 2, nil, 3, false)
	if _, err := write("approve", 2, nil); !errors.Is(err, ErrPinConflict) {
		t.Fatalf("stale consent after revoke: %v", err)
	}
	check("approve", 3, nil, 4, true)
	p = &Point{Latitude: 35.72, Longitude: 51.36}
	check("save", 4, p, 5, false)
	if out, err := s.Read(ctx, owner, biz); err != nil || out.Point == nil || *out.Point != *p || out.Approved {
		t.Fatalf("edit kept approval: %+v %v", out, err)
	}
	check("remove", 5, nil, 6, false)
	if out, err := s.Read(ctx, owner, biz); err != nil || out.Point != nil || out.Approved || out.Revision != 6 {
		t.Fatalf("removed draft: %+v %v", out, err)
	}
	if _, err := write("approve", 6, nil); !errors.Is(err, ErrPinConflict) {
		t.Fatalf("empty pin approval: %v", err)
	}
}

func TestOwnerPinConcurrentStaleAndReplay(t *testing.T) {
	s, _, owner, _, biz := pinFixture(t)
	ctx := context.Background()
	change := PinChange{Action: "save", Point: &Point{Latitude: 35.7, Longitude: 51.4}}
	key := identity.NewID("key")
	r, err := s.Mutate(ctx, owner, biz, key, change)
	if err != nil {
		t.Fatal(err)
	}
	again, err := s.Mutate(ctx, owner, biz, key, change)
	var first, second PinMutation
	if err != nil || r.Status != again.Status || json.Unmarshal(r.Body, &first) != nil ||
		json.Unmarshal(again.Body, &second) != nil || first != second {
		t.Fatalf("replayed JSON result: %s/%s %v", r.Body, again.Body, err)
	}
	if _, err := s.Mutate(ctx, owner, biz, key, PinChange{Action: "revoke", Expected: 1}); !errors.Is(err, postgres.ErrKeyReused) {
		t.Fatalf("changed command on replay: %v", err)
	}
	ch := make(chan error, 2)
	start := make(chan struct{})
	var group sync.WaitGroup
	for i := range 2 {
		group.Go(func() {
			<-start
			_, err := s.Mutate(ctx, owner, biz, identity.NewID("key"), PinChange{
				Action: "save", Expected: 1, Point: &Point{Latitude: 35.7 + float64(i)/10, Longitude: 51.4},
			})
			ch <- err
		})
	}
	close(start)
	group.Wait()
	close(ch)
	var ok, conflicts int
	for err := range ch {
		switch {
		case err == nil:
			ok++
		case errors.Is(err, ErrPinConflict):
			conflicts++
		default:
			t.Fatal(err)
		}
	}
	if ok != 1 || conflicts != 1 {
		t.Fatalf("ok=%d conflict=%d", ok, conflicts)
	}
	out, err := s.Read(ctx, owner, biz)
	if err != nil || out.Revision != 2 || out.Approved {
		t.Fatalf("versioned edit: %+v %v", out, err)
	}
}
