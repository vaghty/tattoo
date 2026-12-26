package testfixture

import (
	"context"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/identity"
)

// ProviderQuoteSource is the fixed test-only source column/role policy list.
type ProviderQuoteSource struct{ Table, Columns, Predicate string }
type ProviderQuoteFixture struct {
	Pool                           *pgxpool.Pool
	Cap, Reader, Other             string
	CapRole, ReaderRole, OtherRole string
	Schema                         string
	Sources                        []ProviderQuoteSource
}

// ProviderQuoteReader provisions only generated roles in an already isolated
// synthetic loopback schema. It is not a production grant/provisioning API.
func ProviderQuoteReader(t testing.TB, core *pgxpool.Pool) ProviderQuoteFixture {
	t.Helper()
	ctx := t.Context()
	cfg := core.Config()
	if cfg.ConnConfig.Host != "127.0.0.1" || cfg.ConnConfig.Database != "barbers_test" {
		t.Fatal("disposable loopback provider quote test DB required")
	}
	var schema, owner string
	if e := core.QueryRow(ctx, `SELECT current_schema(),session_user`).Scan(&schema, &owner); e != nil || (!strings.HasPrefix(schema, "money_lifecycle_") && !strings.HasPrefix(schema, "provider_preview_http_")) {
		t.Fatal("isolated provider quote schema", e)
	}
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, e := core.Exec(ctx, sql, args...); e != nil {
			t.Fatal(e)
		}
	}
	capRole := "pq_" + strings.ToLower(identity.NewID("cap"))
	readerRole := "pq_" + strings.ToLower(identity.NewID("reader"))
	otherRole := "pq_" + strings.ToLower(identity.NewID("other"))
	cap, reader, other := pgx.Identifier{capRole}.Sanitize(), pgx.Identifier{readerRole}.Sanitize(), pgx.Identifier{otherRole}.Sanitize()
	ns := pgx.Identifier{schema}.Sanitize()
	password := identity.NewID("password") + identity.NewID("password")
	exec("CREATE ROLE " + cap + " NOLOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOINHERIT NOREPLICATION")
	exec("CREATE ROLE " + reader + " LOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOINHERIT NOREPLICATION PASSWORD '" + password + "'")
	exec("CREATE ROLE " + other + " NOLOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOINHERIT NOREPLICATION")
	sources := []ProviderQuoteSource{
		{"auth_sessions", "id,realm,provider_id,customer_id,access_hash,access_expires_at,expires_at,revoked_at", ""},
		{"providers", "id,account_kind", "account_kind='business'"},
		{"businesses", "id,owner_id", "true"},
		{"subscription_dynamic_public_catalogue", "singleton,visible", "singleton"},
		{"subscription_commercial_offers", "id,plan,state,current_revision,scheduled_revision,scheduled_starts_at", "state='active'"},
		{"subscription_commercial_revisions", "offer_id,revision,plan,paid_months,base_price_rial,starts_at,ends_at,name,description,recommended", "true"},
		{"subscription_commercial_publications", "offer_id,revision,variant_id,epoch", "true"},
		{"subscription_commercial_promotion_publications", "promotion_id,revision,offer_id,offer_revision,state,starts_at,ends_at,variant_id,payable_rial", "true"},
		{"subscription_commercial_promotion_revisions", "promotion_id,revision,kind,discount_value,eligibility,total_limit,per_account_limit,starts_at,ends_at,label", "true"},
		{"subscription_promotion_reservations", "order_id,promotion_id,provider_id", "true"},
		{"subscription_orders", "id,provider_id,state,payment_id,price_rial,catalogue_version", "state='paid' OR catalogue_version='dynamic-pro-v1'"},
		{"subscription_captures", "order_id,payment_id,captured_rial,source_reference", "true"},
		{"money_payments", "id,realm,actor_id,purpose,amount,external_id,state,error_code", "realm='provider' AND purpose='subscription'"},
	}
	t.Cleanup(func() {
		c := context.Background()
		for _, x := range sources {
			if x.Predicate != "" {
				if _, e := core.Exec(c, "DROP POLICY IF EXISTS commercial_provider_quote_read ON "+x.Table); e != nil {
					t.Error(e)
				}
			}
		}
		if _, e := core.Exec(c, "ALTER FUNCTION subscription_provider_quote_projection(text,bytea,text) SECURITY INVOKER; ALTER FUNCTION subscription_provider_quote_projection(text,bytea,text) OWNER TO "+pgx.Identifier{owner}.Sanitize()); e != nil {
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
			exec("CREATE POLICY commercial_provider_quote_read ON " + x.Table + " FOR SELECT TO " + cap + " USING(" + x.Predicate + ")")
		}
	}
	exec("ALTER FUNCTION subscription_provider_quote_projection(text,bytea,text) OWNER TO " + cap)
	exec("ALTER FUNCTION subscription_provider_quote_projection(text,bytea,text) SECURITY DEFINER")
	exec("GRANT EXECUTE ON FUNCTION subscription_provider_quote_projection(text,bytea,text) TO " + reader)
	cfg.ConnConfig.User, cfg.ConnConfig.Password = readerRole, password
	cfg.MaxConns = 1
	pool, e := pgxpool.NewWithConfig(ctx, cfg)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(pool.Close)
	return ProviderQuoteFixture{Pool: pool, Cap: cap, Reader: reader, Other: other, CapRole: capRole, ReaderRole: readerRole, OtherRole: otherRole, Schema: schema, Sources: sources}
}
