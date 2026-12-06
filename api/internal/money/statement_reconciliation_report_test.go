package money

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestReportStatementReconciliationNeverInfersCoverage(t *testing.T) {
	s, customer, provider, _ := paymentLifecycleFixture(t)
	ctx := context.Background()
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := s.DB.Exec(ctx, query, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`INSERT INTO money_payments(id,realm,actor_id,purpose,amount,external_id,state)
		VALUES('e04-paid-observed','customer',$1,'topup',1000,'e04-reference-a','paid'),
		      ('e04-paid-unobserved','customer',$1,'topup',1000,'e04-unobserved','paid')`, customer)
	exec(`INSERT INTO money_outgoing(id,realm,actor_id,kind,amount,settled_rial,returned_rial,external_id,state)
		VALUES('e04-payout','provider',$1,'payout',1000,700,300,'e04-unobserved-outgoing','partial')`, provider)

	// A DB-only Store is how the CLI runs. The read-only pool also fails any
	// hypothetical write, independently of assertions about the JSON output.
	cfg := s.DB.Config()
	cfg.ConnConfig.RuntimeParams["default_transaction_read_only"] = "on"
	db, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	var readOnly string
	if err := db.QueryRow(ctx, "SHOW transaction_read_only").Scan(&readOnly); err != nil || readOnly != "on" {
		t.Fatalf("read-only fixture was not enforced: %q, %v", readOnly, err)
	}
	report := &Store{DB: db}
	var wantObservation *time.Time
	wantBlockers := []string{
		"authoritative_complete_posting_window_not_persisted",
		"merchant_account_binding_not_persisted",
		"posting_time_and_transaction_direction_not_persisted",
		"comparable_currency_and_amount_basis_not_established",
	}

	check := func(stage string, legacyMismatches int64) {
		t.Helper()
		var output bytes.Buffer
		err := report.Report(ctx, &output)
		if (legacyMismatches > 0 && (err == nil || err.Error() != "financial operations require attention")) ||
			(legacyMismatches == 0 && err != nil) {
			t.Fatalf("%s: changed legacy report attention: %v", stage, err)
		}
		var payload struct {
			Legacy    *int64          `json:"statement_collection_mismatches"`
			Observed  *time.Time      `json:"statement_last_observed_at"`
			Reconcile json.RawMessage `json:"statement_reconciliation"`
		}
		if err := json.Unmarshal(output.Bytes(), &payload); err != nil {
			t.Fatalf("%s: invalid report: %v", stage, err)
		}
		if payload.Legacy == nil || *payload.Legacy != legacyMismatches {
			t.Fatalf("%s: changed legacy mismatch count: %v", stage, payload.Legacy)
		}
		if (wantObservation == nil) != (payload.Observed == nil) ||
			(wantObservation != nil && !wantObservation.Equal(*payload.Observed)) {
			t.Fatalf("%s: wrong legacy observation time: %v", stage, payload.Observed)
		}
		var comparison struct {
			Coverage string                     `json:"coverage"`
			Observed *bool                      `json:"observations_present"`
			Blockers []string                   `json:"coverage_blockers"`
			Collect  map[string]json.RawMessage `json:"collections"`
			Outgoing map[string]json.RawMessage `json:"outgoing"`
		}
		if err := json.Unmarshal(payload.Reconcile, &comparison); err != nil {
			t.Fatalf("%s: invalid statement diagnostics: %v", stage, err)
		}
		if comparison.Coverage != "not_established" || comparison.Observed == nil ||
			*comparison.Observed != (wantObservation != nil) || !slices.Equal(comparison.Blockers, wantBlockers) {
			t.Fatalf("%s: misleading coverage diagnostic: %s", stage, payload.Reconcile)
		}
		for _, kind := range []map[string]json.RawMessage{comparison.Collect, comparison.Outgoing} {
			if string(kind["status"]) != `"not_assessed"` {
				t.Fatalf("%s: comparison must not be assessed: %s", stage, payload.Reconcile)
			}
			for _, key := range []string{"missing_from_statement", "extra_on_statement", "duplicates", "mismatches"} {
				if string(kind[key]) != "null" {
					t.Fatalf("%s: %s must be explicitly unknown, not zero or absent: %s", stage, key, payload.Reconcile)
				}
			}
		}
		if bytes.Contains(payload.Reconcile, []byte("e04-")) || bytes.Contains(payload.Reconcile, []byte("1010")) ||
			bytes.Contains(payload.Reconcile, []byte("sensitive-fixture")) {
			t.Fatalf("%s: unredacted diagnostics: %s", stage, payload.Reconcile)
		}
	}

	check("no import with paid and outgoing obligations", 0)

	// All HTTP responses come from an in-process fake. No listeners, DNS or
	// vendor calls, and no payment or outgoing settlement workflow is exercised.
	const merchant = "e04-test-merchant"
	importPage := func(name, business, cursor, response string, wantErr error) {
		t.Helper()
		calls := 0
		v := Vandar{Business: business, Client: &http.Client{Transport: transport(func(req *http.Request) (*http.Response, error) {
			calls++
			if req.Method != http.MethodGet || req.URL.Query().Get("start_after") != cursor ||
				req.URL.Query().Get("per_page") != "100" || req.URL.Query().Get("order") != "ASC" {
				t.Fatalf("%s: unexpected statement page request", name)
			}
			return reply(response), nil
		})}}
		if err := s.ImportStatement(ctx, v, true); !errors.Is(err, wantErr) || calls != 1 {
			t.Fatalf("%s: import = %v, calls=%d; want %v", name, err, calls, wantErr)
		}
	}
	importPage("empty EOF", merchant, "", `{"status":1,"has_more":false,"data":[]}`, nil)
	check("cursor exists without observations", 0)
	importPage("first of several pages", merchant, "", `{"status":1,"has_more":true,"data":[
		{"id":"e04-reference-a","amount":"100","wage":"0","status":1,"factorNumber":"e04-paid-observed"}]}`, nil)
	var latest time.Time
	if err := s.DB.QueryRow(ctx, "SELECT max(observed_at) FROM money_statement_items").Scan(&latest); err != nil {
		t.Fatal(err)
	}
	wantObservation = &latest
	check("fresh observation still does not establish coverage", 0)

	asOf := time.Date(2020, time.January, 1, 0, 0, 0, 0, time.UTC)
	exec("UPDATE money_statement_items SET observed_at=$1", asOf)
	exec("UPDATE money_statement_cursor SET updated_at=$1", asOf)
	wantObservation = &asOf
	check("stale observation on a partially walked feed", 0)

	importPage("unavailable metadata", merchant, "e04-reference-a", `{"status":1,"data":[]}`, ErrUnavailable)
	check("missing has_more", 0)
	importPage("inconsistent empty page", merchant, "e04-reference-a", `{"status":1,"has_more":true,"data":[]}`, ErrConflict)
	check("incomplete page", 0)
	importPage("invalid amount after a valid row", merchant, "e04-reference-a", `{"status":1,"has_more":false,"data":[
		{"id":"e04-uncommitted","amount":"100","wage":"0","status":1},
		{"id":"e04-invalid","amount":"0.001","wage":"0","status":1}]}`, ErrConflict)
	check("invalid page rolled back before reaching its end", 0)

	importPage("terminal page after errors", merchant, "e04-reference-a", `{"status":1,"has_more":false,"data":[]}`, nil)
	check("EOF after the partial observation", 0)

	// Same vendor ID across businesses and revised observations within one
	// business do not prove duplicate transactions. Preserve the legacy
	// heuristic without promoting it into an authoritative mismatch.
	importPage("second merchant", "e04-test-other-merchant", "", `{"status":1,"has_more":false,"data":[
		{"id":"e04-reference-a","amount":"101","wage":"0","status":1,"payment_number":"sensitive-fixture"}]}`, nil)
	importPage("first merchant correction", merchant, "", `{"status":1,"has_more":false,"data":[
		{"id":"e04-reference-a","amount":"100","wage":"1","status":1,"factorNumber":"e04-paid-observed"}]}`, nil)
	exec("UPDATE money_statement_items SET observed_at=$1", asOf)
	check("reused external ID and corrected observation", 1)

	var digestCount int64
	if err := s.DB.QueryRow(ctx, "SELECT count(*) FROM money_statement_evidence WHERE business=$1", merchant).Scan(&digestCount); err != nil || digestCount != 2 {
		t.Fatalf("fixture did not retain both revisions: %d, %v", digestCount, err)
	}
	var transfers, simulator, audit int64
	if err := s.DB.QueryRow(ctx, `SELECT (SELECT count(*) FROM money_transfers),(SELECT count(*) FROM money_simulator),(SELECT count(*) FROM audit_entries)`).Scan(&transfers, &simulator, &audit); err != nil ||
		transfers != 0 || simulator != 0 || audit != 0 {
		t.Fatalf("unexpected financial effects: transfers=%d simulator=%d audit=%d err=%v", transfers, simulator, audit, err)
	}
}
