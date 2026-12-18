package subscription

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/postgres"
	"vaghty.com/barbers/internal/testfixture"
	"vaghty.com/barbers/migrations"
)

type subscriptionFixture struct {
	admin    *pgxpool.Pool
	runtime  *pgxpool.Pool
	store    Store
	schema   string
	role     string
	owners   [2]int64
	business [2]string
}

// Every persistence test owns its schema and nonowner SQL role. It neither
// truncates shared tables nor starts a server, gateway, worker, or SMS sender.
func subscriptionDB(t *testing.T, upgrade, historical bool) *subscriptionFixture {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("isolated PostgreSQL requires TEST_DATABASE_URL")
	}
	ctx := context.Background()
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	if config.ConnConfig.Database != "barbers_test" && config.ConnConfig.Database != "barbers_test_adminfinal" && config.ConnConfig.Database != "barbers_test_commerce" {
		t.Fatal("subscription persistence tests require the isolated barbers_test database")
	}
	root, err := pgxpool.NewWithConfig(ctx, config.Copy())
	if err != nil {
		t.Fatal(err)
	}
	f := &subscriptionFixture{schema: fmt.Sprintf("subscription_%x", time.Now().UnixNano())}
	f.role = f.schema + "_runtime"
	quotedSchema, quotedRole := pgx.Identifier{f.schema}.Sanitize(), pgx.Identifier{f.role}.Sanitize()
	if _, err = root.Exec(ctx, `CREATE EXTENSION IF NOT EXISTS btree_gist`); err != nil {
		root.Close()
		t.Fatal(err)
	}
	if _, err = root.Exec(ctx, "CREATE SCHEMA "+quotedSchema); err != nil {
		root.Close()
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if f.runtime != nil {
			f.runtime.Close()
		}
		if f.admin != nil {
			f.admin.Close()
		}
		cleanup, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if _, err := root.Exec(cleanup, "DROP SCHEMA "+quotedSchema+" CASCADE"); err != nil {
			t.Error(err)
		}
		if _, err := root.Exec(cleanup, "DROP ROLE IF EXISTS "+quotedRole); err != nil {
			t.Error(err)
		}
		root.Close()
	})
	isolated := config.Copy()
	isolated.ConnConfig.RuntimeParams["search_path"] = f.schema + ",public"
	f.admin, err = pgxpool.NewWithConfig(ctx, isolated)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = f.admin.Exec(ctx, `CREATE TABLE schema_migrations(name text PRIMARY KEY,checksum text NOT NULL,applied_at timestamptz NOT NULL DEFAULT clock_timestamp())`); err != nil {
		t.Fatal(err)
	}
	var legacyID, legacyBefore string
	prior := map[string]string{}
	if upgrade {
		prior = testfixture.InstallBefore(t, f.admin, "044_")
		_, legacyID = insertSubscriptionBusiness(t, f.admin)
		if err = f.admin.QueryRow(ctx, `SELECT to_jsonb(b)::text FROM businesses b WHERE id=$1`, legacyID).Scan(&legacyBefore); err != nil {
			t.Fatal(err)
		}
	}
	if historical {
		testfixture.InstallBefore(t, f.admin, "047_")
	} else {
		if err = migrations.Apply(ctx, f.admin); err != nil {
			t.Fatal(err)
		}
		if err = migrations.Check(ctx, f.admin); err != nil {
			t.Fatal(err)
		}
	}
	if upgrade {
		var after string
		var initialGeoEpoch int64
		var initialType *string
		var initialCustom bool
		// Check the additive defaults from 066 and 074 independently. All
		// previously present columns must remain byte-identical.
		if err = f.admin.QueryRow(ctx, `SELECT (to_jsonb(b)-ARRAY['geo_publication_epoch','business_type','custom_requests_enabled'])::text, geo_publication_epoch, business_type, custom_requests_enabled FROM businesses b WHERE id=$1`, legacyID).Scan(&after, &initialGeoEpoch, &initialType, &initialCustom); err != nil {
			t.Fatal(err)
		}
		if after != legacyBefore || initialGeoEpoch != 1 || initialType != nil || initialCustom {
			t.Fatalf("upgrade changed an existing workspace: %q -> %q; initial geo epoch = %d", legacyBefore, after, initialGeoEpoch)
		}
		for name, want := range prior {
			var got string
			if err = f.admin.QueryRow(ctx, `SELECT checksum FROM schema_migrations WHERE name=$1`, name).Scan(&got); err != nil || got != want {
				t.Fatalf("044 changed prior checksum %s: %s, %v", name, got, err)
			}
		}
	}
	if !historical {
		if err = migrations.Apply(ctx, f.admin); err != nil {
			t.Fatal("migration replay failed", err)
		}
	}
	for i := range f.owners {
		f.owners[i], f.business[i] = insertSubscriptionBusiness(t, f.admin)
	}
	if _, err = root.Exec(ctx, "CREATE ROLE "+quotedRole+" NOLOGIN NOSUPERUSER NOBYPASSRLS"); err != nil {
		t.Fatal("RLS acceptance requires permission to create an isolated nonowner role", err)
	}
	grants := []string{
		"GRANT USAGE ON SCHEMA " + quotedSchema + " TO " + quotedRole,
		"GRANT SELECT ON " + quotedSchema + ".subscription_catalogue_versions," + quotedSchema + ".subscription_offers," + quotedSchema + ".subscription_policy_versions," + quotedSchema + ".subscription_controls," + quotedSchema + ".subscription_orders," + quotedSchema + ".subscription_captures," + quotedSchema + ".subscription_first_sales," + quotedSchema + ".subscription_grants TO " + quotedRole,
		"GRANT SELECT ON " + quotedSchema + ".businesses TO " + quotedRole,
		"GRANT UPDATE(id) ON " + quotedSchema + ".businesses TO " + quotedRole,
		"GRANT SELECT,INSERT,UPDATE ON " + quotedSchema + ".command_results TO " + quotedRole,
		"GRANT INSERT,UPDATE ON " + quotedSchema + ".subscription_orders TO " + quotedRole,
		"GRANT UPDATE ON " + quotedSchema + ".subscription_grants TO " + quotedRole,
		"GRANT INSERT ON " + quotedSchema + ".audit_entries TO " + quotedRole,
		"GRANT USAGE ON SEQUENCE " + quotedSchema + ".audit_entries_id_seq TO " + quotedRole,
	}
	for _, grant := range grants {
		if _, err = root.Exec(ctx, grant); err != nil {
			t.Fatal(err)
		}
	}
	runtime := isolated.Copy()
	runtime.AfterConnect = func(ctx context.Context, conn *pgx.Conn) error {
		_, err := conn.Exec(ctx, "SET ROLE "+quotedRole)
		return err
	}
	f.runtime, err = pgxpool.NewWithConfig(ctx, runtime)
	if err != nil {
		t.Fatal(err)
	}
	f.store = Store{DB: f.runtime}
	return f
}

func insertSubscriptionBusiness(t *testing.T, db *pgxpool.Pool) (int64, string) {
	t.Helper()
	ctx := context.Background()
	provider := insertSubscriptionProvider(t, db)
	business := identity.NewID("biz")
	if _, err := db.Exec(ctx, `INSERT INTO businesses(id,owner_id,document) VALUES($1,$2,'{}')`, business, provider); err != nil {
		t.Fatal(err)
	}
	return provider, business
}

func insertSubscriptionProvider(t *testing.T, db *pgxpool.Pool) int64 {
	t.Helper()
	key := identity.NewID("fixture")
	var provider int64
	if err := db.QueryRow(context.Background(), `INSERT INTO providers(public_id,phone_key,phone_cipher) VALUES($1,$2,$3) RETURNING id`, key, []byte(key), []byte("synthetic-encrypted-phone")).Scan(&provider); err != nil {
		t.Fatal(err)
	}
	return provider
}

func approveSubscriptionPolicy(t *testing.T, f *subscriptionFixture, gates PolicyGates, enable bool) string {
	t.Helper()
	body, err := json.Marshal(gates)
	if err != nil {
		t.Fatal(err)
	}
	id := identity.NewID("policy")
	ctx := context.Background()
	if _, err = f.admin.Exec(ctx, `INSERT INTO subscription_policy_versions(id,approved_gates,recorded_by) VALUES($1,$2,'fixture:operator')`, id, body); err != nil {
		t.Fatal(err)
	}
	if _, err = f.admin.Exec(ctx, `UPDATE subscription_controls SET policy_version=$1,sales_enabled=$2 WHERE singleton`, id, enable); err != nil {
		t.Fatal(err)
	}
	return id
}

func decodeSubscriptionOrder(t *testing.T, result postgres.Result, err error) OrderRecord {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
	var order OrderRecord
	if err = json.Unmarshal(result.Body, &order); err != nil {
		t.Fatal(err)
	}
	return order
}

func subscriptionPGCode(err error) string {
	var pg *pgconn.PgError
	if errors.As(err, &pg) {
		return pg.Code
	}
	return ""
}

func TestSubscriptionFreshAndUpgradeRemainDisabled(t *testing.T) {
	for _, upgrade := range []bool{false, true} {
		t.Run(fmt.Sprintf("upgrade=%t", upgrade), func(t *testing.T) {
			f := subscriptionDB(t, upgrade, false)
			ctx := context.Background()
			offers, err := f.store.Catalogue(ctx)
			if err != nil || len(offers) != 4 {
				t.Fatalf("fresh immutable catalogue: %+v, %v", offers, err)
			}
			for _, offer := range offers {
				if err := ValidateOfferSnapshot(offer); err != nil {
					t.Fatalf("DB seed disagrees with frozen catalogue: %+v, %v", offer, err)
				}
			}
			var enabled bool
			var policy *string
			var counts [3]int
			if err = f.admin.QueryRow(ctx, `SELECT sales_enabled,policy_version FROM subscription_controls WHERE singleton`).Scan(&enabled, &policy); err != nil || enabled || policy != nil {
				t.Fatalf("migration enabled sales or invented policy: %v %v %v", enabled, policy, err)
			}
			if err = f.admin.QueryRow(ctx, `SELECT (SELECT count(*) FROM subscription_orders),(SELECT count(*) FROM subscription_first_sales),(SELECT count(*) FROM subscription_grants)`).Scan(&counts[0], &counts[1], &counts[2]); err != nil || counts != [3]int{} {
				t.Fatalf("migration invented commercial/access facts: %v, %v", counts, err)
			}
			if _, err = f.store.prepareHistoricalOrder(ctx, f.owners[0], identity.NewID("key"), "basic-1m"); !errors.Is(err, ErrDisabled) {
				t.Fatalf("default-off admission succeeded: %v", err)
			}
			if _, err = f.admin.Exec(ctx, `UPDATE subscription_offers SET price_rial=10 WHERE offer_id='basic-1m'`); err == nil {
				t.Fatal("immutable price was rewritten")
			}
			if _, err = f.admin.Exec(ctx, `INSERT INTO money_payments(id,realm,actor_id,purpose,amount) VALUES($1,'provider',$2,'unknown_future_product',3300000)`, identity.NewID("pay"), f.owners[0]); subscriptionPGCode(err) != "23514" {
				t.Fatalf("unknown payment purpose admitted: %v", err)
			}
			var unprotected int
			if err = f.admin.QueryRow(ctx, `SELECT count(*) FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace WHERE n.nspname=$1 AND c.relname IN ('subscription_policy_versions','subscription_controls','subscription_orders','subscription_captures','subscription_first_sales','subscription_grants') AND (NOT c.relrowsecurity OR NOT c.relforcerowsecurity)`, f.schema).Scan(&unprotected); err != nil || unprotected != 0 {
				t.Fatalf("private table missing ENABLE/FORCE RLS: %d, %v", unprotected, err)
			}
		})
	}
}

func TestSubscriptionOrderAdmissionSnapshotsAndReplay(t *testing.T) {
	f := subscriptionDB(t, false, true)
	ctx := context.Background()
	approveSubscriptionPolicy(t, f, PolicyGates{MonthActivation: true}, true)
	if _, err := f.store.prepareHistoricalOrder(ctx, f.owners[0], identity.NewID("key"), "basic-3m"); !errors.Is(err, ErrPolicyPending) {
		t.Fatalf("unapproved refund terms admitted an order: %v", err)
	}
	policy := approveSubscriptionPolicy(t, f, PolicyGates{MonthActivation: true, Refund: true}, true)
	status, err := f.store.Owner(ctx, f.owners[0])
	if err != nil || status.SalesEnabled || status.CheckoutEnabled || status.AdmissionReason != "sales_disabled" {
		t.Fatalf("historical controls reopened sales: %+v, %v", status, err)
	}
	if _, err := f.admin.Exec(ctx, `UPDATE subscription_policy_versions SET approved_gates=jsonb_set(approved_gates,'{refund}','false') WHERE id=$1`, policy); err == nil {
		t.Fatal("an approved policy revision was rewritten")
	}
	invalidGates, err := json.Marshal(map[string]any{"month_activation": true, "campaign": false, "refund": true, "commission": false, "transition": false, "negotiated": false, "attachments": false, "visual_release": false, "unknown": true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.admin.Exec(ctx, `INSERT INTO subscription_policy_versions(id,approved_gates,recorded_by) VALUES($1,$2,'fixture:operator')`, identity.NewID("policy"), invalidGates); err == nil {
		t.Fatal("unknown policy gate was accepted as approval")
	}
	key := identity.NewID("key")
	result, err := f.store.prepareHistoricalOrder(ctx, f.owners[0], key, "basic-3m")
	first := decodeSubscriptionOrder(t, result, err)
	if first.ID == "" || first.BusinessID != f.business[0] || first.ProviderID != f.owners[0] || first.Offer.PriceRial != 9900000 || first.GrantedBonusMonths != 0 || first.Campaign != (CampaignSnapshot{}) || !first.FirstSaleCandidate || first.PolicyVersion != policy || first.State != AwaitingPayment {
		t.Fatalf("nonpayable ordinary order did not freeze authoritative facts: %+v", first)
	}
	result, err = f.store.prepareHistoricalOrder(ctx, f.owners[0], key, "basic-3m")
	replay := decodeSubscriptionOrder(t, result, err)
	if replay.ID != first.ID || replay.Version != first.Version || !replay.CreatedAt.Equal(first.CreatedAt) || replay.Offer != first.Offer {
		t.Fatalf("idempotent replay created or repriced an invoice: %+v -> %+v", first, replay)
	}
	if _, err := f.store.prepareHistoricalOrder(ctx, f.owners[0], key, "basic-6m"); !errors.Is(err, postgres.ErrKeyReused) {
		t.Fatalf("same command key accepted another offer: %v", err)
	}
	if _, err := f.store.prepareHistoricalOrder(ctx, f.owners[0], identity.NewID("key"), "basic-1m"); !errors.Is(err, ErrConflict) {
		t.Fatalf("parallel unresolved first order bypassed the business slot: %v", err)
	}
	snapshot, err := json.Marshal(first.Offer)
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.admin.Exec(ctx, `INSERT INTO subscription_orders(id,business_id,provider_id,catalogue_version,offer_id,offer_snapshot,price_rial,policy_version,first_sale_candidate,state) VALUES($1,$2,$3,$4,$5,$6,$7,$8,false,'awaiting_payment')`, identity.NewID("sub"), first.BusinessID, first.ProviderID, first.Offer.CatalogueVersion, first.Offer.ID, snapshot, int64(first.Offer.PriceRial), policy)
	if subscriptionPGCode(err) != "23505" {
		t.Fatalf("client-supplied false candidacy bypassed DB-derived first slot: %v", err)
	}
	if _, err = f.admin.Exec(ctx, `UPDATE subscription_orders SET price_rial=10 WHERE id=$1`, first.ID); err == nil {
		t.Fatal("order price snapshot changed after admission")
	}
	var payments, lots int
	if err = f.admin.QueryRow(ctx, `SELECT (SELECT count(*) FROM money_payments),(SELECT count(*) FROM money_lots)`).Scan(&payments, &lots); err != nil || payments != 0 || lots != 0 {
		t.Fatalf("foundation order created a payment or wallet funding: %d %d, %v", payments, lots, err)
	}
	tx, err := f.admin.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, err = tx.Exec(ctx, `UPDATE subscription_orders SET state='paid' WHERE id=$1`, first.ID)
	if err == nil {
		err = tx.Commit(ctx)
	} else {
		_ = tx.Rollback(ctx)
	}
	if err == nil {
		t.Fatal("order committed paid without immutable capture evidence")
	}
	if _, err = f.admin.Exec(ctx, `UPDATE subscription_orders SET state='review' WHERE id=$1`, first.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = f.store.prepareHistoricalOrder(ctx, f.owners[0], identity.NewID("key"), "basic-1m"); !errors.Is(err, ErrConflict) {
		t.Fatalf("unknown payment outcome released first eligibility: %v", err)
	}
	if _, err = f.admin.Exec(ctx, `UPDATE subscription_orders SET state='failed' WHERE id=$1`, first.ID); err != nil {
		t.Fatal(err)
	}
	result, err = f.store.prepareHistoricalOrder(ctx, f.owners[0], identity.NewID("key"), "basic-1m")
	next := decodeSubscriptionOrder(t, result, err)
	if next.ID == first.ID || !next.FirstSaleCandidate {
		t.Fatalf("definitive failure reused old identity or failed to release admission: %+v", next)
	}
	// Different command keys do not make simultaneous first-sale candidates
	// independent. The business lock and partial unique slot must pick one.
	outcomes := make(chan error, 2)
	for _, offerID := range []string{"basic-1m", "basic-3m"} {
		go func(offerID string) {
			_, err := f.store.prepareHistoricalOrder(ctx, f.owners[1], identity.NewID("key"), offerID)
			outcomes <- err
		}(offerID)
	}
	winners, conflicts := 0, 0
	completed := []error{<-outcomes, <-outcomes}
	for _, err := range completed {
		switch {
		case err == nil:
			winners++
		case errors.Is(err, ErrConflict):
			conflicts++
		default:
			t.Fatalf("concurrent first-order attempt failed unexpectedly: %v", err)
		}
	}
	if winners != 1 || conflicts != 1 {
		t.Fatalf("concurrent first-order attempts admitted %d winners and %d conflicts", winners, conflicts)
	}
}

func TestSubscriptionOwnerReadsAndRLSFailClosed(t *testing.T) {
	f := subscriptionDB(t, false, true)
	ctx := context.Background()
	approveSubscriptionPolicy(t, f, PolicyGates{MonthActivation: true, Refund: true}, true)
	var orders [2]OrderRecord
	for i := range f.owners {
		result, err := f.store.prepareHistoricalOrder(ctx, f.owners[i], identity.NewID("key"), "basic-1m")
		orders[i] = decodeSubscriptionOrder(t, result, err)
	}
	for i := range f.owners {
		status, err := f.store.Owner(ctx, f.owners[i])
		if err != nil || status.BusinessID != f.business[i] || len(status.Orders) != 1 || status.Orders[0].ID != orders[i].ID || status.CheckoutEnabled || status.Effective || status.ServerNow.IsZero() {
			t.Fatalf("owner projection leaked or enabled checkout: %+v, %v", status, err)
		}
		if _, err := f.store.Order(ctx, f.owners[i], orders[1-i].ID); !errors.Is(err, ErrMissing) {
			t.Fatalf("owner read another business's order: %v", err)
		}
	}
	var visible int
	if err := f.runtime.QueryRow(ctx, `SELECT count(*) FROM subscription_orders`).Scan(&visible); err != nil || visible != 0 {
		t.Fatalf("transaction-local provider context leaked through pool: %d, %v", visible, err)
	}
	for _, realm := range []string{"admin", "agent", "customer"} {
		tx, err := f.runtime.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = tx.Exec(ctx, `SELECT set_config('vaghty.realm',$1,true),set_config('vaghty.provider_id',$2,true),set_config('vaghty.admin_justified','on',true)`, realm, strconv.FormatInt(f.owners[0], 10)); err != nil {
			_ = tx.Rollback(ctx)
			t.Fatal(err)
		}
		err = tx.QueryRow(ctx, `SELECT count(*) FROM subscription_orders`).Scan(&visible)
		_ = tx.Rollback(ctx)
		if err != nil || visible != 0 {
			t.Fatalf("realm %q borrowed provider order access: %d, %v", realm, visible, err)
		}
	}
	provider := insertSubscriptionProvider(t, f.admin)
	status, err := f.store.Owner(ctx, provider)
	if err != nil || status.Status != "no_business" || status.BusinessID != "" || len(status.Orders) != 0 || len(status.Grants) != 0 || status.Effective || status.CheckoutEnabled {
		t.Fatalf("missing workspace implied active access: %+v, %v", status, err)
	}
}

func insertExplicitGrant(t *testing.T, f *subscriptionFixture, business, policy string, starts, ends time.Time) string {
	t.Helper()
	id := identity.NewID("grant")
	_, err := f.admin.Exec(context.Background(), `INSERT INTO subscription_grants(id,business_id,source_kind,source_reference,months,policy_version,state,starts_at,ends_at,anchor_at,reason,recorded_by) VALUES($1,$2,'manual',$3,NULL,$4,'active',$5,$6,$5,'Explicit isolated acceptance grant','fixture:operator')`, id, business, identity.NewID("reason"), policy, starts, ends)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func TestSubscriptionGrantProvenanceAndDatabaseTime(t *testing.T) {
	f := subscriptionDB(t, false, true)
	ctx := context.Background()
	policy := approveSubscriptionPolicy(t, f, PolicyGates{MonthActivation: true, Refund: true, Transition: true}, true)
	var now time.Time
	if err := f.admin.QueryRow(ctx, `SELECT statement_timestamp()`).Scan(&now); err != nil {
		t.Fatal(err)
	}
	firstEnd, nextEnd := now.Add(time.Hour), now.Add(2*time.Hour)
	id := insertExplicitGrant(t, f, f.business[0], policy, now.Add(-time.Minute), firstEnd)
	insertExplicitGrant(t, f, f.business[0], policy, firstEnd, nextEnd)
	insertExplicitGrant(t, f, f.business[0], policy, nextEnd.Add(time.Hour), nextEnd.Add(2*time.Hour))
	insertExplicitGrant(t, f, f.business[1], policy, now.Add(-time.Hour), now)
	status, err := f.store.Owner(ctx, f.owners[0])
	if err != nil || !status.Effective || status.Status != "active" || status.EffectiveUntil == nil || !status.EffectiveUntil.Equal(nextEnd) || status.ServerNow.Before(now) {
		t.Fatalf("effective entitlement ignored DB time or crossed a future gap: %+v, %v", status, err)
	}
	expired, err := f.store.Owner(ctx, f.owners[1])
	if err != nil || expired.Effective || expired.EffectiveUntil != nil {
		t.Fatalf("expired end remained effective: %+v, %v", expired, err)
	}
	tx, err := f.runtime.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, `SELECT set_config('vaghty.realm','provider',true),set_config('vaghty.provider_id',$1,true),set_config('TimeZone','Pacific/Honolulu',true)`, strconv.FormatInt(f.owners[0], 10)); err != nil {
		t.Fatal(err)
	}
	if effective, err := EffectiveAt(ctx, tx, f.business[0]); err != nil || !effective {
		t.Fatalf("DB timezone changed effective access: %v, %v", effective, err)
	}
	if effective, err := EffectiveAt(ctx, tx, f.business[1]); err != nil || effective {
		t.Fatalf("provider evaluated another business's private grants: %v, %v", effective, err)
	}
	tag, err := tx.Exec(ctx, `UPDATE subscription_grants SET state='revoked',reversal_reference='unauthorized',reversal_reason='Provider is not an operator' WHERE id=$1`, id)
	if err != nil || tag.RowsAffected() != 0 {
		t.Fatalf("SELECT permission also authorized grant mutation: %d, %v", tag.RowsAffected(), err)
	}
	if _, err := f.admin.Exec(ctx, `UPDATE subscription_grants SET ends_at=ends_at+interval '1 minute' WHERE id=$1`, id); err == nil {
		t.Fatal("active grant interval was rewritten")
	}
	if _, err := f.admin.Exec(ctx, `DELETE FROM subscription_grants WHERE id=$1`, id); err == nil {
		t.Fatal("grant provenance was deleted")
	}
	for _, invalid := range []struct {
		months any
		reason string
		actor  string
	}{{1, "Explicit manual reason", "fixture:operator"}, {nil, "", "fixture:operator"}, {nil, "Explicit manual reason", ""}} {
		_, err := f.admin.Exec(ctx, `INSERT INTO subscription_grants(id,business_id,source_kind,source_reference,months,policy_version,state,starts_at,ends_at,anchor_at,reason,recorded_by) VALUES($1,$2,'manual',$3,$4,$5,'active',$6,$7,$6,$8,$9)`, identity.NewID("grant"), f.business[0], identity.NewID("reason"), invalid.months, policy, now, firstEnd, invalid.reason, invalid.actor)
		if err == nil {
			t.Fatalf("manual grant lost explicit provenance or invented monthly units: %+v", invalid)
		}
	}
	result, err := f.store.prepareHistoricalOrder(ctx, f.owners[0], identity.NewID("key"), "basic-1m")
	order := decodeSubscriptionOrder(t, result, err)
	_, err = f.admin.Exec(ctx, `INSERT INTO subscription_grants(id,business_id,source_order_id,source_kind,source_reference,months,policy_version,state,starts_at,ends_at,anchor_at,reason,recorded_by) VALUES($1,$2,$3,'paid',$4,1,$5,'active',$6,$7,$6,'Uncaptured order must not grant','fixture:operator')`, identity.NewID("grant"), f.business[0], order.ID, identity.NewID("reason"), policy, now, firstEnd)
	if err == nil {
		t.Fatal("uncaptured order granted paid access")
	}
}

func TestSubscriptionOrderGuardIgnoresTemporaryPolicyShadows(t *testing.T) {
	f := subscriptionDB(t, false, true)
	ctx := context.Background()
	// The real recorded policy deliberately leaves refunds unapproved, even
	// though the control switch is on. Temporary relations must not replace it.
	policyID := approveSubscriptionPolicy(t, f, PolicyGates{MonthActivation: true}, true)
	fakeGates, err := json.Marshal(PolicyGates{MonthActivation: true, Refund: true})
	if err != nil {
		t.Fatal(err)
	}
	offer, err := OfferByID("basic-1m")
	if err != nil {
		t.Fatal(err)
	}
	snapshot, err := json.Marshal(offer)
	if err != nil {
		t.Fatal(err)
	}
	tx, err := f.runtime.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if err := providerContext(ctx, tx, f.owners[0]); err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"subscription_controls", "subscription_policy_versions"} {
		actual := pgx.Identifier{f.schema, table}.Sanitize()
		shadow := pgx.Identifier{table}.Sanitize()
		if _, err = tx.Exec(ctx, "CREATE TEMP TABLE "+shadow+" (LIKE "+actual+" INCLUDING DEFAULTS)"); err != nil {
			t.Fatal(err)
		}
	}
	if _, err = tx.Exec(ctx, `INSERT INTO pg_temp.subscription_policy_versions(id,approved_gates,recorded_by) VALUES($1,$2,'forged:temporary-policy')`, policyID, fakeGates); err != nil {
		t.Fatal(err)
	}
	if _, err = tx.Exec(ctx, `INSERT INTO pg_temp.subscription_controls(singleton,sales_enabled,active_catalogue_version,policy_version) VALUES(true,true,$1,$2)`, offer.CatalogueVersion, policyID); err != nil {
		t.Fatal(err)
	}
	actualOrders := pgx.Identifier{f.schema, "subscription_orders"}.Sanitize()
	_, err = tx.Exec(ctx, "INSERT INTO "+actualOrders+`(id,business_id,provider_id,catalogue_version,offer_id,offer_snapshot,price_rial,policy_version) VALUES($1,$2,$3,$4,$5,$6,$7,$8)`, identity.NewID("sub"), f.business[0], f.owners[0], offer.CatalogueVersion, offer.ID, snapshot, int64(offer.PriceRial), policyID)
	if subscriptionPGCode(err) != "23514" {
		t.Fatalf("temporary approved policy replaced the installation's unapproved refund terms: %v", err)
	}
	if err := tx.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	var orders int
	if err := f.admin.QueryRow(ctx, `SELECT count(*) FROM subscription_orders`).Scan(&orders); err != nil || orders != 0 {
		t.Fatalf("shadow policy admitted a real order: %d, %v", orders, err)
	}
}

func TestSubscriptionEvidenceRejectsInfinitePolicyAndGrantDates(t *testing.T) {
	f := subscriptionDB(t, false, true)
	ctx := context.Background()
	var now time.Time
	if err := f.admin.QueryRow(ctx, `SELECT statement_timestamp()`).Scan(&now); err != nil {
		t.Fatal(err)
	}
	gates, err := json.Marshal(PolicyGates{MonthActivation: true, Refund: true, Campaign: true})
	if err != nil {
		t.Fatal(err)
	}
	start, end := now.Add(-time.Hour).Format(time.RFC3339Nano), now.Add(time.Hour).Format(time.RFC3339Nano)
	for _, bounds := range [][2]string{{"-infinity", end}, {start, "infinity"}} {
		_, err := f.admin.Exec(ctx, `INSERT INTO subscription_policy_versions(id,approved_gates,campaign_id,campaign_starts_at,campaign_ends_at,campaign_cohort_key,recorded_by) VALUES($1,$2,'fixture-launch',$3::text::timestamptz,$4::text::timestamptz,'fixture-cohort','fixture:operator')`, identity.NewID("policy"), gates, bounds[0], bounds[1])
		if subscriptionPGCode(err) != "23514" {
			t.Fatalf("infinite campaign window accepted: %v, %v", bounds, err)
		}
	}
	policy := approveSubscriptionPolicy(t, f, PolicyGates{MonthActivation: true, Refund: true}, true)
	for field := 0; field < 3; field++ {
		for _, infinity := range []string{"-infinity", "infinity"} {
			bounds := [3]string{start, end, start}
			bounds[field] = infinity
			_, err := f.admin.Exec(ctx, `INSERT INTO subscription_grants(id,business_id,source_kind,source_reference,months,policy_version,state,starts_at,ends_at,anchor_at,reason,recorded_by) VALUES($1,$2,'manual',$3,NULL,$4,'active',$5::text::timestamptz,$6::text::timestamptz,$7::text::timestamptz,'Finite explicit acceptance interval required','fixture:operator')`, identity.NewID("grant"), f.business[0], identity.NewID("reason"), policy, bounds[0], bounds[1], bounds[2])
			if subscriptionPGCode(err) != "23514" {
				t.Fatalf("infinite grant date accepted at field %d: %v, %v", field, bounds, err)
			}
		}
	}
}

func TestSubscriptionCampaignAdmissionUsesActualDatabaseWindow(t *testing.T) {
	f := subscriptionDB(t, false, true)
	ctx := context.Background()
	var now time.Time
	if err := f.admin.QueryRow(ctx, `SELECT statement_timestamp()`).Scan(&now); err != nil {
		t.Fatal(err)
	}
	gates, err := json.Marshal(PolicyGates{MonthActivation: true, Refund: true, Campaign: true})
	if err != nil {
		t.Fatal(err)
	}
	offer, err := OfferByID("basic-1m")
	if err != nil {
		t.Fatal(err)
	}
	snapshot, err := json.Marshal(offer)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name              string
		start, end, quote time.Time
		wantRejected      bool
	}{
		{"expired window with old quote", now.Add(-2 * time.Hour), now.Add(-time.Hour), now.Add(-90 * time.Minute), true},
		{"future window with future quote", now.Add(time.Hour), now.Add(2 * time.Hour), now.Add(90 * time.Minute), true},
		{"open window with future quote", now.Add(-time.Hour), now.Add(time.Hour), now.Add(30 * time.Minute), true},
		{"open window with existing quote", now.Add(-time.Hour), now.Add(time.Hour), now.Add(-time.Minute), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			policyID := identity.NewID("policy")
			if _, err := f.admin.Exec(ctx, `INSERT INTO subscription_policy_versions(id,approved_gates,campaign_id,campaign_starts_at,campaign_ends_at,campaign_cohort_key,recorded_by) VALUES($1,$2,'fixture-launch',$3,$4,'fixture-cohort','fixture:operator')`, policyID, gates, tc.start, tc.end); err != nil {
				t.Fatal(err)
			}
			if _, err := f.admin.Exec(ctx, `UPDATE subscription_controls SET sales_enabled=true,policy_version=$1 WHERE singleton`, policyID); err != nil {
				t.Fatal(err)
			}
			campaign, err := json.Marshal(CampaignSnapshot{ID: "fixture-launch", TermsVersion: policyID, Cohort: "fixture-cohort", StartsAt: tc.start, EndsAt: tc.end, QuotedAt: tc.quote})
			if err != nil {
				t.Fatal(err)
			}
			tx, err := f.runtime.Begin(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer tx.Rollback(ctx)
			if err := providerContext(ctx, tx, f.owners[0]); err != nil {
				t.Fatal(err)
			}
			_, err = tx.Exec(ctx, `INSERT INTO subscription_orders(id,business_id,provider_id,catalogue_version,offer_id,offer_snapshot,price_rial,granted_bonus_months,campaign_snapshot,policy_version) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`, identity.NewID("sub"), f.business[0], f.owners[0], offer.CatalogueVersion, offer.ID, snapshot, int64(offer.PriceRial), offer.PotentialFirstPurchaseBonusMonths, campaign, policyID)
			if tc.wantRejected {
				if subscriptionPGCode(err) != "23514" {
					t.Fatalf("campaign bypassed database-clock admission: %v", err)
				}
			} else if err != nil {
				t.Fatalf("valid currently open campaign was blanket denied: %v", err)
			}
			if err := tx.Rollback(ctx); err != nil {
				t.Fatal(err)
			}
		})
	}
	var orders int
	if err := f.admin.QueryRow(ctx, `SELECT count(*) FROM subscription_orders`).Scan(&orders); err != nil || orders != 0 {
		t.Fatalf("campaign acceptance fixture persisted an order: %d, %v", orders, err)
	}
}

// Reconstruct historical nonpayable orders for schema and invoice tests.
func (s Store) prepareHistoricalOrder(ctx context.Context, providerID int64, key, offerID string) (postgres.Result, error) {
	if providerID < 1 {
		return postgres.Result{}, ErrPurchase
	}
	input, err := json.Marshal(struct {
		OfferID string `json:"offer_id"`
	}{offerID})
	if err != nil {
		return postgres.Result{}, err
	}
	result, err := postgres.Execute(ctx, s.DB, postgres.Command{Realm: "provider", ActorID: strconv.FormatInt(providerID, 10), Operation: "subscription.order.prepare", Key: key, Body: input}, func(tx pgx.Tx) (postgres.Result, error) {
		if err := providerContext(ctx, tx, providerID); err != nil {
			return postgres.Result{}, err
		}
		var businessID string
		if err := tx.QueryRow(ctx, `SELECT id FROM businesses WHERE owner_id=$1 FOR UPDATE`, providerID).Scan(&businessID); errors.Is(err, pgx.ErrNoRows) {
			return postgres.Result{}, ErrMissing
		} else if err != nil {
			return postgres.Result{}, err
		}
		enabled, catalogue, policyVersion, policy, err := readControls(ctx, tx)
		if err != nil {
			return postgres.Result{}, err
		}
		if !enabled {
			return postgres.Result{}, ErrDisabled
		}
		if policyVersion == "" || !policy.MonthActivation || !policy.Refund {
			return postgres.Result{}, ErrPolicyPending
		}
		purchase, err := NewPurchase(identity.NewID("sub"), businessID, providerID, offerID, enabled, policy)
		if err != nil {
			return postgres.Result{}, err
		}
		if catalogue != purchase.Offer.CatalogueVersion {
			return postgres.Result{}, ErrOffer
		}
		offer, err := json.Marshal(purchase.Offer)
		if err != nil {
			return postgres.Result{}, err
		}
		if _, err = tx.Exec(ctx, `INSERT INTO subscription_orders(id,business_id,provider_id,catalogue_version,offer_id,offer_snapshot,price_rial,policy_version) VALUES($1,$2,$3,$4,$5,$6,$7,$8)`, purchase.ID, businessID, providerID, purchase.Offer.CatalogueVersion, offerID, offer, int64(purchase.Offer.PriceRial), policyVersion); err != nil {
			return postgres.Result{}, err
		}
		order, err := readOrder(ctx, tx, providerID, purchase.ID)
		if err != nil {
			return postgres.Result{}, err
		}
		if _, err = tx.Exec(ctx, `INSERT INTO audit_entries(realm,actor_id,action,resource_id,reason,request_id) VALUES('provider',$1,'subscription.order.prepare',$2,'Prepared nonpayable subscription order',$3)`, strconv.FormatInt(providerID, 10), purchase.ID, key); err != nil {
			return postgres.Result{}, err
		}
		body, err := json.Marshal(order)
		return postgres.Result{Status: 200, Body: body}, err
	})
	var constraint *pgconn.PgError
	if errors.As(err, &constraint) && constraint.Code == "23505" {
		return result, ErrConflict
	}
	return result, err
}

func TestObserveCapabilitiesExcludesLegacyManualAccess(t *testing.T) {
	f := subscriptionDB(t, false, false)
	ctx := context.Background()
	policy := approveSubscriptionPolicy(t, f, PolicyGates{MonthActivation: true, Refund: true, Transition: true}, true)
	if _, err := f.admin.Exec(ctx, "UPDATE businesses SET business_type='salon' WHERE id=$1", f.business[0]); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	insertExplicitGrant(t, f, f.business[0], policy, now.Add(-time.Hour), now.Add(time.Hour))
	legacy, err := f.store.Owner(ctx, f.owners[0])
	if err != nil || !legacy.Effective {
		t.Fatalf("invalid legacy access control: %+v %v", legacy, err)
	}
	got, err := f.store.ObserveCapabilities(ctx, f.owners[0])
	if err != nil || got.ProviderState != "subscription_required" || got.BusinessType == nil || *got.BusinessType != "salon" {
		t.Fatalf("legacy grant counted as paid: %+v %v", got, err)
	}
	got, err = f.store.ObserveCapabilities(ctx, f.owners[1])
	if err != nil || got.ProviderState != "type_required" || got.BusinessType != nil {
		t.Fatalf("another business supplied facts: %+v %v", got, err)
	}
}
