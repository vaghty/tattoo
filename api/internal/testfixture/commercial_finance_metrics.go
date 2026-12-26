package testfixture

import (
	"context"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/identity"
)

// FinanceMetricsSource is the fixed test-only source column/role policy list.
type FinanceMetricsSource struct{ Table, Columns, Predicate string }
type FinanceMetricsFixture struct {
	Pool                           *pgxpool.Pool
	Cap, Reader, Other             string
	CapRole, ReaderRole, OtherRole string
	Schema                         string
	Sources                        []FinanceMetricsSource
}

// FinanceMetricsReader provisions only generated roles in an already isolated
// synthetic loopback schema. It is not a production grant/provisioning API.
func FinanceMetricsReader(t testing.TB, core *pgxpool.Pool) FinanceMetricsFixture {
	t.Helper()
	ctx := t.Context()
	cfg := core.Config()
	if cfg.ConnConfig.Host != "127.0.0.1" || cfg.ConnConfig.Database != "barbers_test" {
		t.Fatal("disposable loopback finance metrics test DB required")
	}
	var schema, owner string
	if e := core.QueryRow(ctx, `SELECT current_schema(),session_user`).Scan(&schema, &owner); e != nil || (!strings.HasPrefix(schema, "money_lifecycle_") && !strings.HasPrefix(schema, "finance_metrics_http_")) {
		t.Fatal("isolated finance metrics schema", e)
	}
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, e := core.Exec(ctx, sql, args...); e != nil {
			t.Fatal(e)
		}
	}
	capRole := "fm_" + strings.ToLower(identity.NewID("cap"))
	readerRole := "fm_" + strings.ToLower(identity.NewID("reader"))
	otherRole := "fm_" + strings.ToLower(identity.NewID("other"))
	cap, reader, other := pgx.Identifier{capRole}.Sanitize(), pgx.Identifier{readerRole}.Sanitize(), pgx.Identifier{otherRole}.Sanitize()
	ns := pgx.Identifier{schema}.Sanitize()
	password := identity.NewID("password") + identity.NewID("password")
	exec("CREATE ROLE " + cap + " NOLOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOINHERIT NOREPLICATION")
	exec("CREATE ROLE " + reader + " LOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOINHERIT NOREPLICATION PASSWORD '" + password + "'")
	exec("CREATE ROLE " + other + " NOLOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOINHERIT NOREPLICATION")
	sources := []FinanceMetricsSource{
		{"admin_sessions", "id,staff_id,token_hash,device_key,last_seen_at,expires_at,revoked_at", ""},
		{"admin_staff", "id,active,role", ""},
		{"subscription_capture_journal_source", "id,reference,amount", ""},
		{"subscription_orders", "id,provider_id,business_id,payment_id,catalogue_version,offer_id,offer_snapshot,price_rial,policy_version,granted_bonus_months,campaign_snapshot,state", "true"},
		{"money_payments", "id,realm,actor_id,purpose,booking_id,quantity,amount,state,external_id", "realm='provider' AND purpose='subscription'"},
		{"subscription_offers", "catalogue_version,offer_id,plan,paid_months,price_rial,potential_first_purchase_bonus_months", "true"},
		{"subscription_commercial_orders", "order_id,epoch,offer_id,offer_revision,variant_id,base_price_rial,payable_rial,paid_months,policy_version,commission_basis_points,promotion_id,promotion_revision", "true"},
		{"subscription_promotion_reservations", "order_id,provider_id,promotion_id,promotion_revision", "true"},
		{"subscription_captures", "order_id,payment_id,captured_rial,source_reference,paid_at", "true"},
		{"subscription_grants", "business_id,source_order_id,source_kind,state,starts_at,ends_at,months,policy_version", "true"},
	}

	t.Cleanup(func() {
		c := context.Background()
		for _, x := range sources {
			if x.Predicate != "" {
				if _, e := core.Exec(c, "DROP POLICY IF EXISTS commercial_finance_metrics_read ON "+x.Table); e != nil {
					t.Error(e)
				}
			}
		}
		if _, e := core.Exec(c, "ALTER FUNCTION subscription_finance_metrics_projection(text,bytea,bytea,bigint) SECURITY INVOKER; ALTER FUNCTION subscription_finance_metrics_projection(text,bytea,bytea,bigint) OWNER TO "+pgx.Identifier{owner}.Sanitize()); e != nil {
			t.Error(e)
		}
		for _, role := range []string{reader, other, cap} {
			if _, e := core.Exec(c, "DROP OWNED BY "+role+"; DROP ROLE "+role); e != nil {
				t.Error(e)
			}
		}
	})
	exec("GRANT USAGE ON SCHEMA " + ns + " TO " + cap + "," + reader)
	for _, x := range sources {
		exec("GRANT SELECT(" + x.Columns + ") ON " + x.Table + " TO " + cap)
		if x.Predicate != "" {
			exec("CREATE POLICY commercial_finance_metrics_read ON " + x.Table + " FOR SELECT TO " + cap + " USING(" + x.Predicate + ")")
		}
	}
	exec("ALTER FUNCTION subscription_finance_metrics_projection(text,bytea,bytea,bigint) OWNER TO " + cap)
	exec("ALTER FUNCTION subscription_finance_metrics_projection(text,bytea,bytea,bigint) SECURITY DEFINER")
	exec("GRANT EXECUTE ON FUNCTION subscription_finance_metrics_projection(text,bytea,bytea,bigint) TO " + reader)
	cfg.ConnConfig.User, cfg.ConnConfig.Password = readerRole, password
	cfg.MaxConns = 1
	pool, e := pgxpool.NewWithConfig(ctx, cfg)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(pool.Close)
	return FinanceMetricsFixture{Pool: pool, Cap: cap, Reader: reader, Other: other, CapRole: capRole, ReaderRole: readerRole, OtherRole: otherRole, Schema: schema, Sources: sources}
}
