package admin

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/money"
	"vaghty.com/barbers/internal/postgres"
	"vaghty.com/barbers/internal/subscription"
)

func TestCommercialSalesPauseLifecycle(t *testing.T) {
	s := credentialsFixture(t)
	ctx := t.Context()
	sms := s.Sender.(*captureSMS)
	boss, _, _ := staffLogin(t, s, sms, "super_admin")
	growth, _, _ := staffLogin(t, s, sms, "growth")
	exec := func(q string, args ...any) {
		t.Helper()
		if _, e := s.DB.Exec(ctx, q, args...); e != nil {
			t.Fatal(e)
		}
	}
	exec(`UPDATE subscription_dynamic_admission SET enabled=true;UPDATE subscription_controls SET sales_enabled=true,active_catalogue_version='dynamic-pro-v1',policy_version='pro-commerce-2026-12-03-v1';UPDATE subscription_commercial_offers SET state='active' WHERE state='inactive'`)
	// Synthetic owner-only checkout uses local simulator. No gateway invocation.
	var buyer int64
	if e := s.DB.QueryRow(ctx, `INSERT INTO providers(public_id,phone_key,phone_cipher,name) VALUES($1,$2,$2,'fixture') RETURNING id`, identity.NewID("buyer"), []byte(identity.NewID("phone"))).Scan(&buyer); e != nil {
		t.Fatal(e)
	}
	exec(`INSERT INTO businesses(id,owner_id,document,published) VALUES($1,$2,'{}',true)`, identity.NewID("biz"), buyer)
	store := &money.Store{DB: s.DB, Origin: "https://fixture.test", ProSalesEnabled: true, PaymentsEnabled: true, Gateway: money.Simulator{DB: s.DB}}
	store.RestrictToSubscriptions()
	purchase := money.SubscriptionCheckout{OfferID: "pro-monthly", OfferRevision: "pro-monthly-r1", ExpectedPriceRial: "9900000"}
	beforeOrder, e := store.CheckoutSubscription(ctx, buyer, identity.NewID("cmd"), purchase)
	if e != nil {
		t.Fatal(e)
	}
	var receipt struct {
		OrderID   string `json:"order_id"`
		PaymentID string `json:"payment_id"`
	}
	if e = json.Unmarshal(beforeOrder.Body, &receipt); e != nil {
		t.Fatal(e)
	}
	snap := func() string {
		t.Helper()
		var x string
		if e := s.DB.QueryRow(ctx, `SELECT jsonb_build_array((SELECT to_jsonb(c) FROM subscription_controls c WHERE singleton),(SELECT jsonb_agg(to_jsonb(o) ORDER BY id) FROM subscription_orders o),(SELECT jsonb_agg(to_jsonb(p) ORDER BY id) FROM money_payments p),(SELECT jsonb_agg(to_jsonb(r) ORDER BY order_id) FROM subscription_commercial_orders r),(SELECT jsonb_agg(to_jsonb(j) ORDER BY id) FROM jobs j))::text`).Scan(&x); e != nil {
			t.Fatal(e)
		}
		return x
	}
	original := snap()
	in := CommercialSalesPauseInput{Action: "pause", Version: 2, Confirmed: true, Reason: "Verified synthetic emergency stop"}
	if _, e := s.PauseCommercialSales(ctx, growth, identity.NewID("cmd"), "deny", in); !errors.Is(e, ErrDenied) {
		t.Fatal(e)
	}
	invalid := in
	invalid.Action = "enable"
	if _, e := s.PauseCommercialSales(ctx, boss, identity.NewID("cmd"), "deny-enable", invalid); !errors.Is(e, ErrInvalid) {
		t.Fatal(e)
	}
	invalid = in
	invalid.Confirmed = false
	if _, e := s.PauseCommercialSales(ctx, boss, identity.NewID("cmd"), "deny-confirm", invalid); !errors.Is(e, ErrInvalid) {
		t.Fatal(e)
	}
	tx, e := s.DB.Begin(ctx)
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback(context.Background())
	if open, e := subscription.DynamicSalesOpenTx(ctx, tx); e != nil || !open {
		t.Fatal(open, e)
	}
	key := identity.NewID("cmd")
	type answer struct {
		result postgres.Result
		err    error
	}
	done := make(chan answer, 1)
	go func() { r, e := s.PauseCommercialSales(ctx, boss, key, "stop", in); done <- answer{r, e} }()
	deadline := time.Now().Add(2 * time.Second)
	for {
		var waiting bool
		if e := s.DB.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM pg_stat_activity WHERE wait_event_type='Lock' AND query LIKE 'SELECT enabled,version FROM subscription_dynamic_admission%FOR UPDATE%')`).Scan(&waiting); e != nil {
			t.Fatal(e)
		}
		if waiting {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("stop did not wait for admission gate")
		}
		time.Sleep(10 * time.Millisecond)
	}
	select {
	case <-done:
		t.Fatal("stop before admission transaction released")
	default:
	}
	if e = tx.Commit(ctx); e != nil {
		t.Fatal(e)
	}
	got := <-done
	if got.err != nil {
		t.Fatal(got.err)
	}
	var state CommercialSalesState
	if e = json.Unmarshal(got.result.Body, &state); e != nil || state.DynamicAdmission || state.Version != 3 {
		t.Fatal(state, e)
	}
	if snap() != original {
		t.Fatal("pause changed existing order, payment, job or legacy switch")
	}
	replay, e := s.PauseCommercialSales(ctx, boss, key, "replay", in)
	var replayState CommercialSalesState
	if e != nil || json.Unmarshal(replay.Body, &replayState) != nil || replayState != state {
		t.Fatal("replay", e)
	}
	invalid = in
	invalid.Reason = "Different reason"
	if _, e := s.PauseCommercialSales(ctx, boss, key, "change", invalid); !errors.Is(e, postgres.ErrKeyReused) {
		t.Fatal(e)
	}
	if _, e := s.PauseCommercialSales(ctx, boss, identity.NewID("cmd"), "stale", in); !errors.Is(e, ErrConflict) {
		t.Fatal(e)
	}
	in.Version = 3
	if _, e := s.PauseCommercialSales(ctx, boss, identity.NewID("cmd"), "closed", in); e != nil {
		t.Fatal(e)
	}
	if _, e := store.CheckoutSubscription(ctx, buyer, identity.NewID("cmd"), purchase); !errors.Is(e, money.ErrUnavailable) {
		t.Fatal("post stop admitted", e)
	}
	if snap() != original {
		t.Fatal("post stop changed pending order")
	}
	checked, e := s.CommercialCommandReceipt(ctx, boss, CommercialCommandStatusInput{Operation: "sales", Key: key}, "receipt")
	if e != nil || checked.State != "committed" {
		t.Fatal(checked, e)
	}
	var n int
	if e = s.DB.QueryRow(ctx, `SELECT count(*) FROM audit_entries WHERE actor_id=$1 AND action='subscription.sales.pause' AND change_summary ? 'before' AND change_summary ? 'after'`, boss.ID).Scan(&n); e != nil || n != 2 {
		t.Fatal(n, e)
	}
	// Existing synthetic pending order can still settle at its original price.
	if e := store.Process(ctx, "payment", receipt.PaymentID); e != nil {
		t.Fatal(e)
	}
	if e := store.Gateway.(money.Simulator).Control(ctx, receipt.PaymentID, "settled"); e != nil {
		t.Fatal(e)
	}
	if e := store.Process(ctx, "payment", receipt.PaymentID); e != nil {
		t.Fatal(e)
	}
	var captured int64
	if e := s.DB.QueryRow(ctx, `SELECT captured_rial FROM subscription_captures WHERE order_id=$1`, receipt.OrderID).Scan(&captured); e != nil || captured != 9900000 {
		t.Fatal("old capture", captured, e)
	}

	exec(`UPDATE admin_sessions SET fresh_at=clock_timestamp()-interval '10 minutes' WHERE id=$1`, boss.SessionID)
	in.Version = 2
	if _, e := s.PauseCommercialSales(ctx, boss, key, "stale-replay", in); !errors.Is(e, ErrFresh) {
		t.Fatal(e)
	}
}
func TestCommercialSalesPauseRestrictedRowPolicy(t *testing.T) {
	s := credentialsFixture(t)
	ctx := t.Context()
	sms := s.Sender.(*captureSMS)
	boss, _, _ := staffLogin(t, s, sms, "super_admin")
	growth, _, _ := staffLogin(t, s, sms, "growth")
	var schema string
	if e := s.DB.QueryRow(ctx, `SELECT current_schema()`).Scan(&schema); e != nil || !strings.HasPrefix(schema, "admin_test_") {
		t.Fatal("isolated schema", e)
	}
	cfg := s.DB.Config()
	if cfg.ConnConfig.Host != "127.0.0.1" || cfg.ConnConfig.Database != "barbers_test" {
		t.Fatal("isolated loopback required")
	}
	roleName := "pause_" + strings.ToLower(identity.NewID("role"))
	role := pgx.Identifier{roleName}.Sanitize()
	password := identity.NewID("password") + identity.NewID("password")
	exec := func(q string) {
		t.Helper()
		if _, e := s.DB.Exec(ctx, q); e != nil {
			t.Fatal(e)
		}
	}
	exec("CREATE ROLE " + role + " LOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOINHERIT NOREPLICATION PASSWORD '" + password + "'")
	t.Cleanup(func() {
		if _, e := s.DB.Exec(context.Background(), "DROP OWNED BY "+role+";DROP ROLE "+role); e != nil {
			t.Error(e)
		}
	})
	exec("GRANT USAGE ON SCHEMA " + pgx.Identifier{schema}.Sanitize() + " TO " + role)
	exec("GRANT SELECT(id,active,role) ON admin_staff TO " + role)
	exec("GRANT SELECT(id,staff_id,revoked_at,expires_at,last_seen_at) ON admin_sessions TO " + role)
	exec("GRANT SELECT(singleton,enabled,version),UPDATE(enabled) ON subscription_dynamic_admission TO " + role)
	exec(`UPDATE subscription_dynamic_admission SET enabled=true`)
	cfg.ConnConfig.User = roleName
	cfg.ConnConfig.Password = password
	pool, e := pgxpool.NewWithConfig(ctx, cfg)
	if e != nil {
		t.Fatal(e)
	}
	defer pool.Close()
	// This proves the narrow row policy only, not full admin command-ledger role.
	run := func(p Principal, q string, wantRows int64, wantError bool) {
		t.Helper()
		tx, e := pool.Begin(ctx)
		if e != nil {
			t.Fatal(e)
		}
		defer tx.Rollback(context.Background())
		if _, e = tx.Exec(ctx, `SELECT set_config('vaghty.realm','admin',true),set_config('vaghty.admin_justified','on',true),set_config('vaghty.admin_id',$1,true),set_config('vaghty.admin_session',$2,true)`, p.ID, p.SessionID); e != nil {
			t.Fatal(e)
		}
		tag, e := tx.Exec(ctx, q)
		if (e != nil) != wantError || (!wantError && tag.RowsAffected() != wantRows) {
			t.Fatal(q, tag.RowsAffected(), e)
		}
		if !wantError {
			if e = tx.Commit(ctx); e != nil {
				t.Fatal(e)
			}
		}
	}
	run(growth, `UPDATE subscription_dynamic_admission SET enabled=false WHERE singleton`, 0, false)
	run(boss, `UPDATE subscription_dynamic_admission SET enabled=false WHERE singleton`, 1, false)
	run(boss, `UPDATE subscription_dynamic_admission SET enabled=true WHERE singleton`, 0, true)
	run(boss, `UPDATE subscription_dynamic_admission SET version=99 WHERE singleton`, 0, true)
	run(boss, `UPDATE subscription_controls SET sales_enabled=true WHERE singleton`, 0, true)
}

func TestCommercialSalesPauseRechecksFreshnessAfterGateWait(t *testing.T) {
	s := credentialsFixture(t)
	ctx := t.Context()
	boss, _, _ := staffLogin(t, s, s.Sender.(*captureSMS), "super_admin")
	s.Settings.Fresh = time.Second
	if _, e := s.DB.Exec(ctx, `UPDATE subscription_dynamic_admission SET enabled=true;UPDATE admin_sessions SET fresh_at=clock_timestamp()`); e != nil {
		t.Fatal(e)
	}
	tx, e := s.DB.Begin(ctx)
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback(context.Background())
	var enabled bool
	if e = tx.QueryRow(ctx, `SELECT enabled FROM subscription_dynamic_admission WHERE singleton FOR SHARE`).Scan(&enabled); e != nil || !enabled {
		t.Fatal(enabled, e)
	}
	done := make(chan error, 1)
	key := identity.NewID("cmd")
	go func() {
		_, e := s.PauseCommercialSales(ctx, boss, key, "late", CommercialSalesPauseInput{Action: "pause", Version: 2, Confirmed: true, Reason: "Synthetic freshness after wait"})
		done <- e
	}()
	deadline := time.Now().Add(700 * time.Millisecond)
	for {
		var waiting bool
		if e = s.DB.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM pg_stat_activity WHERE wait_event_type='Lock' AND query LIKE 'SELECT enabled,version FROM subscription_dynamic_admission%FOR UPDATE%')`).Scan(&waiting); e != nil {
			t.Fatal(e)
		}
		if waiting {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("did not reach lock before expiry")
		}
		time.Sleep(10 * time.Millisecond)
	}
	time.Sleep(1100 * time.Millisecond)
	if e = tx.Commit(ctx); e != nil {
		t.Fatal(e)
	}
	if e = <-done; !errors.Is(e, ErrFresh) {
		t.Fatal("fresh recheck", e)
	}
	var version int64
	var ledger int
	if e = s.DB.QueryRow(ctx, `SELECT enabled,version,(SELECT count(*) FROM command_results WHERE actor_id=$1 AND operation='subscription.sales.pause' AND logical_key=$2) FROM subscription_dynamic_admission WHERE singleton`, boss.ID, key).Scan(&enabled, &version, &ledger); e != nil || !enabled || version != 2 || ledger != 0 {
		t.Fatal(enabled, version, ledger, e)
	}
}
