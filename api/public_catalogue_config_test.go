package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/httpapi"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/money"
	"vaghty.com/barbers/internal/subscription"
	"vaghty.com/barbers/migrations"
)

func TestPublicCatalogueConfigurationAbsentAndPrivateFile(t *testing.T) {
	t.Setenv("COMMERCIAL_PUBLIC_CATALOGUE_DATABASE_URL", "")
	t.Setenv("COMMERCIAL_PUBLIC_CATALOGUE_DATABASE_URL_FILE", "")
	if got, e := publicCatalogueConfig(t.Context(), nil, 10); e != nil || got != nil {
		t.Fatal(got, e)
	}
	t.Setenv("COMMERCIAL_PUBLIC_CATALOGUE_DATABASE_URL", "postgres://private.invalid")
	if got, e := publicCatalogueConfig(t.Context(), nil, 10); e == nil || got != nil || strings.Contains(e.Error(), "private.invalid") {
		t.Fatal("inline accepted or leaked")
	}
	t.Setenv("COMMERCIAL_PUBLIC_CATALOGUE_DATABASE_URL", "")
	p := filepath.Join(t.TempDir(), "restricted-url")
	if e := os.WriteFile(p, []byte(""), 0600); e != nil {
		t.Fatal(e)
	}
	t.Setenv("COMMERCIAL_PUBLIC_CATALOGUE_DATABASE_URL_FILE", p)
	if got, e := publicCatalogueConfig(t.Context(), nil, 10); e == nil || got != nil {
		t.Fatal("empty explicit file accepted")
	}
	if e := os.WriteFile(p, []byte("postgres://private.invalid"), 0644); e != nil {
		t.Fatal(e)
	}
	if e := os.Chmod(p, 0644); e != nil {
		t.Fatal(e)
	}
	if got, e := publicCatalogueConfig(t.Context(), nil, 10); e == nil || got != nil || strings.Contains(e.Error(), "private.invalid") {
		t.Fatal("insecure file accepted or leaked")
	}
}
func TestCommercialPublicCatalogueConfiguredRestrictedHTTP(t *testing.T) {
	ctx := t.Context()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("disposable PostgreSQL required")
	}
	cfg, e := pgxpool.ParseConfig(dsn)
	if e != nil || cfg.ConnConfig.Host != "127.0.0.1" || cfg.ConnConfig.Database != "barbers_test" {
		t.Fatal("isolated loopback test DB required")
	}
	root, e := pgxpool.NewWithConfig(ctx, cfg)
	if e != nil {
		t.Fatal(e)
	}
	defer root.Close()
	schema := "catalogue_runtime_" + strings.ToLower(identity.NewID("s"))
	var owner string
	if e = root.QueryRow(ctx, `SELECT session_user`).Scan(&owner); e != nil {
		t.Fatal(e)
	}
	nsName := pgx.Identifier{schema}.Sanitize()
	if _, e = root.Exec(ctx, "CREATE SCHEMA "+nsName); e != nil {
		t.Fatal(e)
	}
	defer func() {
		if _, e := root.Exec(context.Background(), "DROP SCHEMA "+nsName+" CASCADE"); e != nil {
			t.Error(e)
		}
	}()
	cfg.ConnConfig.RuntimeParams["search_path"] = nsName
	core, e := pgxpool.NewWithConfig(ctx, cfg)
	if e != nil {
		t.Fatal(e)
	}
	defer core.Close()
	if e = migrations.Apply(ctx, core); e != nil {
		t.Fatal(e)
	}
	capRole := "cp_" + strings.ToLower(identity.NewID("cap"))
	readerRole := "cp_" + strings.ToLower(identity.NewID("reader"))
	otherRole := "cp_" + strings.ToLower(identity.NewID("other"))
	cap, reader, other := pgx.Identifier{capRole}.Sanitize(), pgx.Identifier{readerRole}.Sanitize(), pgx.Identifier{otherRole}.Sanitize()
	ns := pgx.Identifier{schema}.Sanitize()
	password := identity.NewID("password") + identity.NewID("password")
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, e := core.Exec(ctx, sql, args...); e != nil {
			t.Fatal(e)
		}
	}
	exec("CREATE ROLE " + cap + " NOLOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOINHERIT NOREPLICATION")
	exec("CREATE ROLE " + reader + " LOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOINHERIT NOREPLICATION PASSWORD '" + password + "'")
	exec("CREATE ROLE " + other + " NOLOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOINHERIT NOREPLICATION")
	tables := []string{"subscription_dynamic_public_catalogue", "subscription_commercial_offers", "subscription_commercial_publications", "subscription_commercial_revisions", "subscription_commercial_promotion_publications", "subscription_commercial_promotion_revisions"}
	defer func() {
		c := context.Background()
		for _, table := range tables {
			if _, e := core.Exec(c, "DROP POLICY IF EXISTS commercial_public_projection_read ON "+table); e != nil {
				t.Error(e)
			}
		}
		if _, e := core.Exec(c, "ALTER FUNCTION subscription_public_catalogue_projection() SECURITY INVOKER; ALTER FUNCTION subscription_public_catalogue_projection() OWNER TO "+pgx.Identifier{owner}.Sanitize()); e != nil {
			t.Error(e)
		}
		for _, role := range []string{reader, other, cap} {
			if _, e := core.Exec(c, "DROP OWNED BY "+role+"; DROP ROLE "+role); e != nil {
				t.Error(e)
			}
		}
	}()
	exec("GRANT USAGE ON SCHEMA " + ns + " TO " + cap + "," + reader)
	grants := []string{
		"GRANT SELECT(singleton,visible) ON subscription_dynamic_public_catalogue TO " + cap,
		"GRANT SELECT(id,current_revision,state,scheduled_revision,scheduled_starts_at) ON subscription_commercial_offers TO " + cap,
		"GRANT SELECT(offer_id,revision,variant_id) ON subscription_commercial_publications TO " + cap,
		"GRANT SELECT(offer_id,revision,plan,paid_months,base_price_rial,name,description,recommended,display_priority,starts_at,ends_at) ON subscription_commercial_revisions TO " + cap,
		"GRANT SELECT(promotion_id,revision,offer_id,offer_revision,state,variant_id,payable_rial,starts_at,ends_at) ON subscription_commercial_promotion_publications TO " + cap,
		"GRANT SELECT(promotion_id,revision,label,ends_at,starts_at,eligibility,total_limit,per_account_limit) ON subscription_commercial_promotion_revisions TO " + cap,
	}
	for _, g := range grants {
		exec(g)
	}
	predicates := []string{
		"singleton",
		"state='active'",
		"EXISTS(SELECT 1 FROM subscription_commercial_offers o WHERE o.id=subscription_commercial_publications.offer_id AND (CASE WHEN o.scheduled_starts_at<=statement_timestamp() THEN o.scheduled_revision ELSE o.current_revision END)=subscription_commercial_publications.revision AND o.state='active')",
		"starts_at<=statement_timestamp() AND (ends_at IS NULL OR statement_timestamp()<ends_at) AND EXISTS(SELECT 1 FROM subscription_commercial_publications p WHERE p.offer_id=subscription_commercial_revisions.offer_id AND p.revision=subscription_commercial_revisions.revision)",
		"state='published' AND starts_at<=statement_timestamp() AND statement_timestamp()<ends_at AND EXISTS(SELECT 1 FROM subscription_commercial_offers o WHERE o.id=subscription_commercial_promotion_publications.offer_id AND (CASE WHEN o.scheduled_starts_at<=statement_timestamp() THEN o.scheduled_revision ELSE o.current_revision END)=subscription_commercial_promotion_publications.offer_revision AND o.state='active')",
		"eligibility='all' AND total_limit IS NULL AND per_account_limit IS NULL AND starts_at<=statement_timestamp() AND statement_timestamp()<ends_at AND EXISTS(SELECT 1 FROM subscription_commercial_promotion_publications p WHERE p.promotion_id=subscription_commercial_promotion_revisions.promotion_id AND p.revision=subscription_commercial_promotion_revisions.revision)",
	}
	for i, table := range tables {
		exec("CREATE POLICY commercial_public_projection_read ON " + table + " FOR SELECT TO " + cap + " USING(" + predicates[i] + ")")
	}
	// No CREATE grant to the capability. Fixture owner transfers only this fixed
	// function, which is not the owner of any table, and enables definer mode.
	exec("ALTER FUNCTION subscription_public_catalogue_projection() OWNER TO " + cap)
	exec("ALTER FUNCTION subscription_public_catalogue_projection() SECURITY DEFINER")
	exec("GRANT EXECUTE ON FUNCTION subscription_public_catalogue_projection() TO " + reader)

	// Actual separate LOGIN URL only in a private temporary file, not logs.
	u, e := url.Parse(dsn)
	if e != nil {
		t.Fatal("fixture URL")
	}
	u.User = url.UserPassword(readerRole, password)
	q := u.Query()
	q.Set("search_path", ns)
	u.RawQuery = q.Encode()
	file := filepath.Join(t.TempDir(), "catalogue-reader-url")
	if e = os.WriteFile(file, []byte(u.String()), 0600); e != nil {
		t.Fatal(e)
	}
	t.Setenv("COMMERCIAL_PUBLIC_CATALOGUE_DATABASE_URL", "")
	t.Setenv("COMMERCIAL_PUBLIC_CATALOGUE_DATABASE_URL_FILE", file)
	runtime, e := publicCatalogueConfig(ctx, core, 10)
	if e != nil || runtime == nil {
		t.Fatal("runtime capability", e)
	}
	defer runtime.pool.Close()
	var readOnly, login string
	if e = runtime.pool.QueryRow(ctx, `SELECT current_setting('default_transaction_read_only'),current_user`).Scan(&readOnly, &login); e != nil || readOnly != "on" || login != readerRole {
		t.Fatal("actual reader identity", readOnly, login, e)
	}
	finance := &money.Store{DB: core, CommercialPublicCatalogueReader: runtime}
	mux := http.NewServeMux()
	httpapi.RegisterPlans(mux, finance)
	request := func() *httptest.ResponseRecorder {
		t.Helper()
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/v1/public/plans", nil))
		if w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("cache header")
		}
		return w
	}
	checks := readinessChecks{database: core.Ping, schema: func(ctx context.Context) error { return migrations.Check(ctx, core) }, cache: func(context.Context) error { return nil }, catalogue: runtime.check}
	assertReady := func(want string) {
		t.Helper()
		got := checks.check(ctx)
		if got.Status != want || got.Catalogue != want {
			t.Fatal("readiness", got)
		}
	}
	assertReady("ready")
	w := request()
	if w.Code != 200 || !strings.Contains(w.Body.String(), subscription.ProCatalogueVersion) {
		t.Fatal("closed marker legacy", w.Code, w.Body.String())
	}
	exec(`UPDATE subscription_dynamic_public_catalogue SET visible=true; UPDATE subscription_commercial_offers SET state='active'`)
	w = request()
	var out subscription.CommercialPublicCatalogue
	if e = json.Unmarshal(w.Body.Bytes(), &out); e != nil || w.Code != 200 || out.CatalogueVersion != subscription.DynamicCatalogueVersion || out.SalesEnabled || len(out.Terms) != 3 || out.Terms[1].PriceRial != 9900000 || out.Terms[2].PriceRial != 60000000 || out.Terms[2].DiscountPercent != 49 {
		t.Fatal("actual restricted HTTP", w.Code, out, e)
	}
	assertReady("ready")
	// A change to role grants must be detected at readiness; a revoked function
	// cannot silently use the ordinary finance connection.
	exec("GRANT SELECT(name) ON subscription_commercial_revisions TO " + reader)
	assertReady("unavailable")
	if w = request(); w.Code != 503 {
		t.Fatal("grant drift HTTP", w.Code)
	}
	exec("REVOKE SELECT(name) ON subscription_commercial_revisions FROM " + reader)
	assertReady("ready")
	// Exact synthetic unrestricted promotion must be visible before testing
	// policy drift; no real checkout or admission change.
	exec(`INSERT INTO subscription_commercial_promotions(id,offer_id) VALUES('runtime-promo','pro-annual');
 INSERT INTO subscription_commercial_promotion_revisions(promotion_id,revision,offer_id,offer_revision,plan,paid_months,base_price_rial,base_variant_id,kind,discount_value,payable_rial,label,starts_at,ends_at) VALUES('runtime-promo',1,'pro-annual',1,'pro',12,60000000,'pro-annual-r1','fixed_price',3000000,3000000,'تخفیف آزمایش',clock_timestamp()-interval '10 minutes',clock_timestamp()+interval '10 minutes');
 INSERT INTO subscription_offers(catalogue_version,offer_id,plan,paid_months,price_rial,potential_first_purchase_bonus_months) VALUES('dynamic-pro-v1','promo-runtime-promo-r1','pro',12,3000000,0);
 INSERT INTO subscription_commercial_promotion_publications(promotion_id,revision,offer_id,offer_revision,plan,paid_months,base_price_rial,payable_rial,starts_at,ends_at,variant_id) SELECT promotion_id,revision,offer_id,offer_revision,plan,paid_months,base_price_rial,payable_rial,starts_at,ends_at,'promo-runtime-promo-r1' FROM subscription_commercial_promotion_revisions WHERE promotion_id='runtime-promo'`)
	w = request()
	if e = json.Unmarshal(w.Body.Bytes(), &out); e != nil || w.Code != 200 || out.Terms[2].PriceRial != 3000000 || out.Terms[2].PromotionLabel != "تخفیف آزمایش" {
		t.Fatal("actual unrestricted promo", w.Code, out, e)
	}
	// Losing a relevant RLS policy could otherwise silently hide a promotion
	// while returning a valid-looking base price. Both readiness and HTTP fail.
	exec("DROP POLICY commercial_public_projection_read ON subscription_commercial_promotion_revisions")
	assertReady("unavailable")
	if w = request(); w.Code != 503 || strings.Contains(w.Body.String(), subscription.ProCatalogueVersion) {
		t.Fatal("missing policy false ready", w.Code, w.Body.String())
	}
	exec("CREATE POLICY commercial_public_projection_read ON subscription_commercial_promotion_revisions FOR SELECT TO " + cap + " USING(" + predicates[5] + ")")
	assertReady("ready")
	w = request()
	if e = json.Unmarshal(w.Body.Bytes(), &out); e != nil || w.Code != 200 || out.Terms[2].PriceRial != 3000000 {
		t.Fatal("restored promo", w.Code, out, e)
	}
	exec("GRANT " + cap + " TO " + other)
	assertReady("unavailable")
	if w = request(); w.Code != 503 {
		t.Fatal("inbound capability member", w.Code)
	}
	exec("REVOKE " + cap + " FROM " + other)
	assertReady("ready")
	exec("CREATE POLICY fixture_restrictive_drift ON subscription_commercial_revisions AS RESTRICTIVE FOR SELECT TO " + cap + " USING(false)")
	assertReady("unavailable")
	if w = request(); w.Code != 503 {
		t.Fatal("restrictive policy drift", w.Code)
	}
	exec("DROP POLICY fixture_restrictive_drift ON subscription_commercial_revisions")
	assertReady("ready")
	exec("REVOKE EXECUTE ON FUNCTION subscription_public_catalogue_projection() FROM " + reader)
	assertReady("unavailable")
	w = request()
	if w.Code != 503 || strings.Contains(w.Body.String(), subscription.ProCatalogueVersion) {
		t.Fatal("revocation fallback", w.Code, w.Body.String())
	}
	exec("GRANT EXECUTE ON FUNCTION subscription_public_catalogue_projection() TO " + reader)
	assertReady("ready")
	if w = request(); w.Code != 200 {
		t.Fatal("recovery", w.Code)
	}
	// Workerless successor: exact restricted HTTP result before and after the
	// DB boundary, and no predecessor resurrected after the successor expires.
	exec(`UPDATE subscription_commercial_promotion_publications SET state='terminated' WHERE promotion_id='runtime-promo';
 INSERT INTO subscription_commercial_revisions(offer_id,revision,plan,paid_months,base_price_rial,name,starts_at,ends_at) VALUES('pro-annual',2,'pro',12,65000000,'نسخه آینده',statement_timestamp()+interval '3 seconds',statement_timestamp()+interval '5 seconds');
 INSERT INTO subscription_offers(catalogue_version,offer_id,plan,paid_months,price_rial,potential_first_purchase_bonus_months) VALUES('dynamic-pro-v1','pro-annual-r2','pro',12,65000000,0);
 INSERT INTO subscription_commercial_publications(offer_id,revision,plan,paid_months,base_price_rial,variant_id) VALUES('pro-annual',2,'pro',12,65000000,'pro-annual-r2');
 UPDATE subscription_commercial_offers SET scheduled_revision=2,scheduled_starts_at=(SELECT starts_at FROM subscription_commercial_revisions WHERE offer_id='pro-annual' AND revision=2) WHERE id='pro-annual'`)
	var before bool
	if e = core.QueryRow(ctx, `SELECT statement_timestamp()<scheduled_starts_at FROM subscription_commercial_offers WHERE id='pro-annual'`).Scan(&before); e != nil || !before {
		t.Fatal("synthetic schedule fixture missed before window")
	}
	var startBoundary, endBoundary time.Time
	if e = core.QueryRow(ctx, `SELECT starts_at,ends_at FROM subscription_commercial_revisions WHERE offer_id='pro-annual' AND revision=2`).Scan(&startBoundary, &endBoundary); e != nil {
		t.Fatal(e)
	}

	w = request()
	out = subscription.CommercialPublicCatalogue{}
	if e = json.Unmarshal(w.Body.Bytes(), &out); e != nil || w.Code != 200 || len(out.Terms) != 3 || !hasScheduledPrice(out, "pro-annual", "pro-annual-r1", 60000000) || strings.Contains(w.Body.String(), "نسخه آینده") || out.AsOf == nil || out.NextKnownChangeAt == nil || !out.NextKnownChangeAt.Equal(startBoundary) || !out.AsOf.Before(startBoundary) {
		t.Fatal("future publication leaked", w.Code, out, e)
	}
	exec(`SELECT pg_sleep(GREATEST(0,extract(epoch FROM (SELECT scheduled_starts_at FROM subscription_commercial_offers WHERE id='pro-annual')-clock_timestamp())+0.03))`)
	w = request()
	out = subscription.CommercialPublicCatalogue{}
	if e = json.Unmarshal(w.Body.Bytes(), &out); e != nil || w.Code != 200 || len(out.Terms) != 3 || !hasScheduledPrice(out, "pro-annual", "pro-annual-r2", 65000000) || out.AsOf == nil || out.AsOf.Before(startBoundary) || out.NextKnownChangeAt == nil || !out.NextKnownChangeAt.Equal(endBoundary) {
		t.Fatal("successor not effective", w.Code, out, e)
	}
	exec(`SELECT pg_sleep(GREATEST(0,extract(epoch FROM (SELECT ends_at FROM subscription_commercial_revisions WHERE offer_id='pro-annual' AND revision=2)-clock_timestamp())+0.03))`)
	w = request()
	out = subscription.CommercialPublicCatalogue{}
	if e = json.Unmarshal(w.Body.Bytes(), &out); e != nil || w.Code != 200 || len(out.Terms) != 2 || strings.Contains(w.Body.String(), "pro-annual") {
		t.Fatal("expired successor resurrected predecessor", w.Code, out, e)
	}

	exec(`DELETE FROM subscription_dynamic_public_catalogue`)
	assertReady("unavailable")
	if w = request(); w.Code != 503 {
		t.Fatal("missing marker", w.Code)
	}
	var gate bool
	if e = core.QueryRow(ctx, `SELECT enabled FROM subscription_dynamic_admission`).Scan(&gate); e != nil || gate {
		t.Fatal("admission changed", gate, e)
	}
	// Same core owner URL is never accepted as a dedicated reader.
	if e = os.WriteFile(file, []byte(dsn), 0600); e != nil {
		t.Fatal(e)
	}
	if got, e := publicCatalogueConfig(ctx, core, 10); !errors.Is(e, subscription.ErrCommercialPublicCapability) || got != nil {
		t.Fatal("same core owner accepted", e)
	}
}

func hasScheduledPrice(out subscription.CommercialPublicCatalogue, id, variant string, price subscription.Rial) bool {
	for _, term := range out.Terms {
		if term.ID == id {
			return term.PriceRial == price && term.OfferRevision == variant && term.PromotionLabel == ""
		}
	}
	return false
}
