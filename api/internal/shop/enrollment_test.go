package shop

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5"
	"net/url"
	"os"
	"strconv"
	"testing"
	"vaghty.com/barbers/internal/businesspolicy"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/postgres"
	"vaghty.com/barbers/internal/subscription"
)

func isolateEnrollment(t *testing.T) {
	ctx := context.Background()
	// Isolate mutable sales controls from other packages sharing barbers_test.
	root, _ := fixture(t)
	schema := identity.NewID("enrollment")
	quoted := pgx.Identifier{schema}.Sanitize()
	if _, err := root.DB.Exec(ctx, "CREATE SCHEMA "+quoted); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := root.DB.Exec(ctx, "DROP SCHEMA "+quoted+" CASCADE"); err != nil {
			t.Error(err)
		}
	})
	dsn, err := url.Parse(os.Getenv("TEST_DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	q := dsn.Query()
	q.Set("search_path", quoted+",public")
	dsn.RawQuery = q.Encode()
	t.Setenv("TEST_DATABASE_URL", dsn.String())
	t.Setenv("EXPECTED_ENROLLMENT_SCHEMA", schema)
	if _, err = root.DB.Exec(ctx, "CREATE TABLE "+quoted+".schema_migrations (LIKE public.schema_migrations INCLUDING ALL)"); err != nil {
		t.Fatal(err)
	}
}
func TestBusinessEnrollment(t *testing.T) {
	isolateEnrollment(t)
	ctx := context.Background()
	for _, kind := range []businesspolicy.BusinessType{"salon", "tattoo"} {
		s, actor := fixture(t)
		assertEnrollmentSchema(t, s)
		for _, bad := range []businesspolicy.BusinessType{"", "spa", "barber", "Tattoo"} {
			if _, e := s.Enroll(ctx, actor, "invalid-kind", Enrollment{Name: "نمونه", Type: bad}); !errors.Is(e, ErrInvalid) {
				t.Fatalf("invalid type %q: %v", bad, e)
			}
		}
		in := Enrollment{Name: "نمونه", Type: kind}
		if _, e := s.DB.Exec(ctx, "UPDATE subscription_controls SET sales_enabled=false WHERE singleton"); e != nil {
			t.Fatal(e)
		}
		if _, e := s.Enroll(ctx, actor, "start-here", in); !errors.Is(e, ErrEnrollmentClosed) {
			t.Fatalf("sales closed: %v", e)
		}
		if _, e := s.DB.Exec(ctx, "UPDATE subscription_controls SET sales_enabled=true,active_catalogue_version=$1,policy_version=$2 WHERE singleton", subscription.ProCatalogueVersion, subscription.ProPolicyVersion); e != nil {
			t.Fatal(e)
		}
		t.Cleanup(func() { _, _ = s.DB.Exec(ctx, "UPDATE subscription_controls SET sales_enabled=false WHERE singleton") })
		r, e := s.Enroll(ctx, actor, "start-here", in)
		got := decode[EnrollmentResult](t, r, e)
		if got.ID == "" || got.Next != "payment_required" {
			t.Fatal(got)
		}
		for _, key := range []string{"start-here", "second-tab"} {
			r, e = s.Enroll(ctx, actor, key, in)
			if decode[EnrollmentResult](t, r, e) != got {
				t.Fatal("duplicate draft")
			}
		}
		in.Name = "تغییر"
		if _, e = s.Enroll(ctx, actor, "start-here", in); !errors.Is(e, postgres.ErrKeyReused) {
			t.Fatal(e)
		}
		var published bool
		var grants int
		var stored string
		if e = s.DB.QueryRow(ctx, "SELECT published,business_type,(SELECT count(*) FROM subscription_grants WHERE business_id=$1) FROM businesses WHERE id=$1 AND owner_id=$2", got.ID, actor).Scan(&published, &stored, &grants); e != nil || published || grants != 0 || stored != string(kind) {
			t.Fatalf("unexpected draft %v %s %d %v", published, stored, grants, e)
		}
	}
}

func TestConfirmLegacyBusinessType(t *testing.T) {
	s, actor := fixture(t)
	ctx := context.Background()
	id := "biz_" + strconv.FormatInt(actor, 10)
	if _, err := s.DB.Exec(ctx, `INSERT INTO businesses(id,owner_id,document) VALUES($1,$2,'{"name":"نمونه"}')`, id, actor); err != nil {
		t.Fatal(err)
	}
	in := Enrollment{Type: businesspolicy.Salon, ConfirmExisting: true}
	r, e := s.Enroll(ctx, actor, "confirm-legacy", in)
	if got := decode[EnrollmentResult](t, r, e); got.ID != id || got.Next != "refresh" {
		t.Fatal(got)
	}
	in.Type = businesspolicy.Tattoo
	if _, e = s.Enroll(ctx, actor, "confirm-again", in); !errors.Is(e, ErrStale) {
		t.Fatal(e)
	}
	var ok bool
	if e = s.DB.QueryRow(ctx, `SELECT document='{"name":"نمونه"}'::jsonb AND business_type='salon' AND NOT published FROM businesses WHERE id=$1`, id).Scan(&ok); e != nil || !ok {
		t.Fatalf("legacy data: %v", e)
	}
}
func assertEnrollmentSchema(t *testing.T, s Store) {
	t.Helper()
	var schema string
	if err := s.DB.QueryRow(t.Context(), "SELECT current_schema()").Scan(&schema); err != nil || schema != os.Getenv("EXPECTED_ENROLLMENT_SCHEMA") {
		t.Fatalf("fixture is not isolated: %s %v", schema, err)
	}
}
