package money

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/postgres"
)

func unfrozenSubmissionControl(t *testing.T, s *Store) {
	t.Helper()
	original, err := s.SubmissionState(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if original.Frozen {
		setSubmissionControl(t, s, false)
	}
	t.Cleanup(func() {
		state, err := s.SubmissionState(context.Background())
		if err != nil {
			t.Error(err)
			return
		}
		if state.Frozen != original.Frozen {
			if _, err = s.ChangeSubmissionFreeze(context.Background(), original.Frozen, state.Version, identity.NewID("freeze"), "fixture-cleanup", "Restore synthetic control fixture"); err != nil {
				t.Error(err)
			}
		}
	})
}

func setSubmissionControl(t *testing.T, s *Store, frozen bool) SubmissionChange {
	t.Helper()
	state, err := s.SubmissionState(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	change, err := s.ChangeSubmissionFreeze(context.Background(), frozen, state.Version, identity.NewID("freeze"), "fixture-operator", "Synthetic freeze control command")
	if err != nil {
		t.Fatal(err)
	}
	return change
}

func TestSubmissionCommandValidationDoesNotAcquireDatabase(t *testing.T) {
	store := &Store{}
	if !validSubmissionCommand(0, "request-123", "اپراتور", "دلیل توقف آزمایشی") {
		t.Fatal("valid Persian operator/reason rejected")
	}
	for _, tc := range []struct {
		expected                  int64
		request, operator, reason string
	}{
		{-1, "request-123", "operator", "valid reason"},
		{0, "short", "operator", "valid reason"},
		{0, "request with space", "operator", "valid reason"},
		{0, strings.Repeat("r", 129), "operator", "valid reason"},
		{0, "request-123", "", "valid reason"},
		{0, "request-123", strings.Repeat("o", 129), "valid reason"},
		{0, "request-123", "operator\nforged", "valid reason"},
		{0, "request-123", "operator", "short"},
		{0, "request-123", "operator", strings.Repeat("r", 501)},
		{0, "request-123", "operator", "reason\nforged"},
		{0, "request-123", "operator", " trailing reason"},
	} {
		if _, err := store.ChangeSubmissionFreeze(context.Background(), true, tc.expected, tc.request, tc.operator, tc.reason); !errors.Is(err, ErrInvalid) {
			t.Fatalf("invalid command accessed DB or passed: %+v %v", tc, err)
		}
	}
}

func TestSubmissionCommandsReplayConflictAndImmutableAudit(t *testing.T) {
	s, _, _, _ := fixture(t)
	unfrozenSubmissionControl(t, s)
	ctx := context.Background()
	before, err := s.SubmissionState(ctx)
	if err != nil {
		t.Fatal(err)
	}
	request := identity.NewID("freeze")
	first, err := s.ChangeSubmissionFreeze(ctx, true, before.Version, request, "fixture-operator", "Synthetic emergency stop")
	if err != nil {
		t.Fatal(err)
	}
	if first.PriorFrozen || !first.NewFrozen || first.PriorVersion != before.Version || first.NewVersion != before.Version+1 {
		t.Fatalf("bad change: %+v", first)
	}
	resumed := setSubmissionControl(t, s, false)
	replay, err := s.ChangeSubmissionFreeze(ctx, true, before.Version, request, "fixture-operator", "Synthetic emergency stop")
	if err != nil || replay != first {
		t.Fatalf("retry did not return original snapshot: %+v %v", replay, err)
	}
	current, err := s.SubmissionState(ctx)
	if err != nil || current.Frozen || current.Version != resumed.NewVersion {
		t.Fatalf("historical retry reapplied freeze: %+v %v", current, err)
	}
	for _, args := range []struct {
		frozen           bool
		expected         int64
		operator, reason string
	}{
		{false, before.Version, "fixture-operator", "Synthetic emergency stop"},
		{true, before.Version + 1, "fixture-operator", "Synthetic emergency stop"},
		{true, before.Version, "another-operator", "Synthetic emergency stop"},
		{true, before.Version, "fixture-operator", "Different synthetic reason"},
	} {
		if _, err := s.ChangeSubmissionFreeze(ctx, args.frozen, args.expected, request, args.operator, args.reason); !errors.Is(err, postgres.ErrKeyReused) {
			t.Errorf("request payload conflict accepted: %v", err)
		}
	}
	if _, err := s.ChangeSubmissionFreeze(ctx, true, before.Version, identity.NewID("freeze"), "fixture-operator", "Stale synthetic stop command"); !errors.Is(err, ErrConflict) {
		t.Fatalf("stale version accepted: %v", err)
	}
	var count int
	if err := s.DB.QueryRow(ctx, `SELECT count(*) FROM money_submission_changes c JOIN audit_entries a ON a.id=c.audit_id WHERE c.request_id=$1 AND a.request_id=c.request_id AND a.actor_id=c.operator_label AND a.reason=c.reason AND a.action='money.submission.freeze' AND c.prior_version=$2 AND c.new_version=$3`, request, before.Version, first.NewVersion).Scan(&count); err != nil || count != 1 {
		t.Fatalf("exact retry audit not one consistent entry: %d %v", count, err)
	}
	for _, statement := range []string{`UPDATE money_submission_changes SET reason='altered audit reason' WHERE request_id=$1`, `DELETE FROM money_submission_changes WHERE request_id=$1`} {
		if _, err := s.DB.Exec(ctx, statement, request); err == nil {
			t.Fatal("submission audit mutable")
		}
	}
}

func TestSubmissionAuditFailureRollsBackControlAndHistory(t *testing.T) {
	s, _, _, _ := fixture(t)
	unfrozenSubmissionControl(t, s)
	ctx := context.Background()
	before, err := s.SubmissionState(ctx)
	if err != nil {
		t.Fatal(err)
	}
	request := identity.NewID("freeze")
	// A trigger failure models an unavailable audit sink inside the transaction.
	name := identity.NewID("freeze_fail")
	sql := fmt.Sprintf(`CREATE FUNCTION %s() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN IF NEW.request_id='%s' THEN RAISE EXCEPTION 'synthetic audit failure'; END IF; RETURN NEW; END $$`, name, request)
	if _, err = s.DB.Exec(ctx, sql); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := s.DB.Exec(ctx, fmt.Sprintf(`DROP TRIGGER IF EXISTS %s ON audit_entries; DROP FUNCTION %s()`, name, name)); err != nil {
			t.Error(err)
		}
	})
	if _, err = s.DB.Exec(ctx, fmt.Sprintf(`CREATE TRIGGER %s BEFORE INSERT ON audit_entries FOR EACH ROW EXECUTE FUNCTION %s()`, name, name)); err != nil {
		t.Fatal(err)
	}
	if _, err = s.ChangeSubmissionFreeze(ctx, true, before.Version, request, "fixture-operator", "Synthetic failing audit command"); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("audit failure accepted: %v", err)
	}
	after, err := s.SubmissionState(ctx)
	if err != nil || after != before {
		t.Fatalf("audit failure changed control: %+v -> %+v (%v)", before, after, err)
	}
	var count int
	if err = s.DB.QueryRow(ctx, `SELECT (SELECT count(*) FROM money_submission_changes WHERE request_id=$1)+(SELECT count(*) FROM audit_entries WHERE request_id=$1)`, request).Scan(&count); err != nil || count != 0 {
		t.Fatalf("partial history/audit: %d %v", count, err)
	}
}

func TestSubmissionStatusAndReportOnlyExposeSafeInFlightFields(t *testing.T) {
	s, out, _ := outgoingFixture(t, "payout")
	unfrozenSubmissionControl(t, s)
	ctx := context.Background()
	if err := s.Process(ctx, "outgoing", out.ID); err != nil {
		t.Fatal(err)
	}
	change := setSubmissionControl(t, s, true)
	var buffer bytes.Buffer
	if err := s.ReportSubmission(ctx, &buffer); err != nil {
		t.Fatal(err)
	}
	var status submissionReport
	if err := json.Unmarshal(buffer.Bytes(), &status); err != nil {
		t.Fatal(err)
	}
	if !status.Control.Frozen || status.Control.Version != change.NewVersion || status.PotentiallyInFlightCount < 1 {
		t.Fatalf("missing safe control/count: %s", buffer.String())
	}
	found := false
	for _, operation := range status.PotentiallyInFlight {
		if operation.ID == out.ID {
			found = true
			if operation.Kind != "payout" || operation.State != "pending" {
				t.Fatal(operation)
			}
		}
	}
	if !found && !status.Truncated {
		t.Fatal("in-flight ID missing without truncation flag")
	}
	for _, secret := range []string{"IR820540102680020817909002", "protected_destination", "fixture-operator", "Synthetic freeze control command", "access_token", "refresh_token"} {
		if strings.Contains(buffer.String(), secret) {
			t.Fatalf("sensitive/unneeded report field %q", secret)
		}
	}
	buffer.Reset()
	_ = s.Report(ctx, &buffer) // Unrelated global fixture attention can produce an error.
	var report map[string]json.RawMessage
	if err := json.Unmarshal(buffer.Bytes(), &report); err != nil || len(report["submission"]) == 0 {
		t.Fatalf("money report omitted control/in-flight status: %s %v", buffer.String(), err)
	}
}

func TestOutgoingInvalidDestinationRemainsUnsubmitted(t *testing.T) {
	s, out, _ := outgoingFixture(t, "payout")
	unfrozenSubmissionControl(t, s)
	ctx := context.Background()
	if _, err := s.DB.Exec(ctx, `UPDATE money_outgoing SET protected_destination=$2 WHERE id=$1`, out.ID, []byte("invalid synthetic ciphertext")); err != nil {
		t.Fatal(err)
	}
	if err := s.Process(ctx, "outgoing", out.ID); err == nil {
		t.Fatal("invalid destination accepted")
	}
	var state string
	if err := s.DB.QueryRow(ctx, `SELECT state FROM money_outgoing WHERE id=$1`, out.ID).Scan(&state); err != nil || state != "created" {
		t.Fatalf("local failure crossed authorization boundary: %s %v", state, err)
	}
	checkBalance(t, s, "outgoing:"+out.ID, 50000)
}

func TestSubmissionConcurrentCommandsUseOneExpectedVersion(t *testing.T) {
	s, _, _, _ := fixture(t)
	unfrozenSubmissionControl(t, s)
	state, err := s.SubmissionState(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	results := make(chan error, 2)
	for range 2 {
		go func() {
			_, err := s.ChangeSubmissionFreeze(context.Background(), true, state.Version, identity.NewID("freeze"), "fixture-operator", "Synthetic concurrent freeze")
			results <- err
		}()
	}
	success, conflict := 0, 0
	for range 2 {
		select {
		case err := <-results:
			if err == nil {
				success++
			} else if errors.Is(err, ErrConflict) {
				conflict++
			} else {
				t.Fatal(err)
			}
		case <-time.After(6 * time.Second):
			t.Fatal("concurrent control change exceeded deadline")
		}
	}
	if success != 1 || conflict != 1 {
		t.Fatalf("concurrent expected version not exclusive: success=%d conflict=%d", success, conflict)
	}
}
