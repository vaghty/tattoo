package admin

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/identity"
)

// A real non-owner LOGIN separately checks the new catalogue RLS policies.
// This is a local metadata role fixture, not connection-pool or command-ledger
// production authorization certification. Owner fixture authenticates users;
// the constrained connection receives only its explicitly verified session scope.
func TestCommercialCatalogueRolePolicies(t *testing.T) {
	s, sms := fixture(t)
	ctx := t.Context()
	owner, _, _ := staffLogin(t, s, sms, "super_admin")
	growth, _, _ := staffLogin(t, s, sms, "growth")
	cfg, err := pgxpool.ParseConfig(os.Getenv("TEST_DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ConnConfig.Host != "127.0.0.1" || cfg.ConnConfig.Database != "barbers_test" {
		t.Fatal("isolated loopback database required")
	}
	role := "commercial_fixture_" + strings.ToLower(identity.NewID("r"))
	quoted := pgx.Identifier{role}.Sanitize()
	password := Token()
	if _, err = s.DB.Exec(ctx, "CREATE ROLE "+quoted+" LOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOINHERIT PASSWORD '"+password+"'"); err != nil {
		t.Fatal(err)
	}
	defer func() {
		c := context.Background()
		if _, e := s.DB.Exec(c, "DROP OWNED BY "+quoted); e != nil {
			t.Error(e)
		}
		if _, e := s.DB.Exec(c, "DROP ROLE "+quoted); e != nil {
			t.Error(e)
		}
	}()
	grants := []string{"GRANT USAGE ON SCHEMA public TO " + quoted, "GRANT SELECT(id,role,active) ON admin_staff TO " + quoted, "GRANT SELECT(id,staff_id,revoked_at,expires_at,last_seen_at) ON admin_sessions TO " + quoted,
		"GRANT SELECT,INSERT,UPDATE ON subscription_commercial_offers TO " + quoted, "GRANT SELECT,INSERT ON subscription_commercial_revisions,subscription_commercial_publications,subscription_offers TO " + quoted}
	for _, sql := range grants {
		if _, err = s.DB.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	cfg.ConnConfig.User, cfg.ConnConfig.Password = role, password
	cfg.MaxConns = 1
	limited, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer limited.Close()
	var login string
	var super, bypass, ownerMembership bool
	if err = limited.QueryRow(ctx, `SELECT session_user,rolsuper,rolbypassrls,pg_has_role(current_user,(SELECT relowner FROM pg_class WHERE oid='subscription_commercial_offers'::regclass),'USAGE') FROM pg_roles WHERE rolname=current_user`).Scan(&login, &super, &bypass, &ownerMembership); err != nil || login != role || super || bypass || ownerMembership {
		t.Fatalf("invalid role identity %s %v %v %v %v", login, super, bypass, ownerMembership, err)
	}
	scope := func(tx pgx.Tx, p Principal) {
		t.Helper()
		if _, e := tx.Exec(ctx, `SELECT set_config('vaghty.realm','admin',true),set_config('vaghty.admin_justified','on',true),set_config('vaghty.admin_id',$1,true),set_config('vaghty.admin_session',$2,true)`, p.ID, p.SessionID); e != nil {
			t.Fatal(e)
		}
	}
	t.Run("anonymous and growth denied", func(t *testing.T) {
		var count int
		if e := limited.QueryRow(ctx, `SELECT count(*) FROM subscription_commercial_offers`).Scan(&count); e != nil || count != 0 {
			t.Fatalf("anonymous raw metadata %d %v", count, e)
		}
		tx, e := limited.Begin(ctx)
		if e != nil {
			t.Fatal(e)
		}
		defer tx.Rollback(ctx)
		scope(tx, growth)
		if e = tx.QueryRow(ctx, `SELECT count(*) FROM subscription_commercial_offers`).Scan(&count); e != nil || count != 0 {
			t.Fatalf("growth raw metadata %d %v", count, e)
		}
		_, e = tx.Exec(ctx, `INSERT INTO subscription_commercial_offers(id,plan) VALUES('forbidden-growth','pro')`)
		var pe *pgconn.PgError
		if !errors.As(e, &pe) || pe.Code != "42501" {
			t.Fatalf("growth insert %v", e)
		}
	})
	t.Run("verified super admin new scope only", func(t *testing.T) {
		tx, e := limited.Begin(ctx)
		if e != nil {
			t.Fatal(e)
		}
		defer tx.Rollback(ctx)
		scope(tx, owner)
		id := "pro-" + strings.ToLower(identity.NewID("rls"))
		if _, e = tx.Exec(ctx, `INSERT INTO subscription_commercial_offers(id,plan) VALUES($1,'pro')`, id); e != nil {
			t.Fatal(e)
		}
		if _, e = tx.Exec(ctx, `INSERT INTO subscription_commercial_revisions(offer_id,revision,plan,paid_months,base_price_rial,name,starts_at) VALUES($1,1,'pro',3,22000000,'fixture',clock_timestamp())`, id); e != nil {
			t.Fatal(e)
		}
		variant := id + "-r1"
		if _, e = tx.Exec(ctx, `INSERT INTO subscription_offers(catalogue_version,offer_id,plan,paid_months,price_rial,potential_first_purchase_bonus_months) VALUES('dynamic-pro-v1',$1,'pro',3,22000000,0)`, variant); e != nil {
			t.Fatal(e)
		}
		if _, e = tx.Exec(ctx, `INSERT INTO subscription_commercial_publications(offer_id,revision,plan,paid_months,base_price_rial,variant_id) VALUES($1,1,'pro',3,22000000,$2)`, id, variant); e != nil {
			t.Fatal(e)
		}
		if tag, e := tx.Exec(ctx, `UPDATE subscription_commercial_offers SET current_revision=1,state='active' WHERE id=$1`, id); e != nil || tag.RowsAffected() != 1 {
			t.Fatalf("publish scoped %v %v", tag, e)
		}
		if tag, e := tx.Exec(ctx, `UPDATE subscription_commercial_offers SET state='active' WHERE id='basic-free'`); e != nil || tag.RowsAffected() != 0 {
			t.Fatalf("Basic mutable %v %v", tag, e)
		}
		if e = tx.Commit(ctx); e != nil {
			t.Fatal(e)
		}
		var count int
		if e = limited.QueryRow(ctx, `SELECT count(*) FROM subscription_commercial_offers`).Scan(&count); e != nil || count != 0 {
			t.Fatalf("context leaked %d %v", count, e)
		}
	})
	t.Run("historical and payment data remain outside scope", func(t *testing.T) {
		tx, e := limited.Begin(ctx)
		if e != nil {
			t.Fatal(e)
		}
		defer tx.Rollback(ctx)
		scope(tx, owner)
		_, e = tx.Exec(ctx, `INSERT INTO subscription_offers(catalogue_version,offer_id,plan,paid_months,price_rial,potential_first_purchase_bonus_months) VALUES('basic-2026-11-14-v1','denied-old','basic',1,3300000,1)`)
		var pe *pgconn.PgError
		if !errors.As(e, &pe) || pe.Code != "42501" {
			t.Fatalf("historical variant insert %v", e)
		}
		if e = tx.Rollback(ctx); e != nil {
			t.Fatal(e)
		}
		if _, e = limited.Exec(ctx, `SELECT count(*) FROM money_payments`); !errors.As(e, &pe) || pe.Code != "42501" {
			t.Fatalf("raw money visible %v", e)
		}
	})
}
