package money

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestWorkerFailureClassificationSurvivesAttemptCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	for _, tc := range []struct {
		name, kind, table, diagnostic, guard string
		operationErr                         error
	}{
		{"payment pending", "payment", "money_payments", "verification.pending", "state NOT IN ('paid','failed','review')", context.DeadlineExceeded},
		{"outgoing pending", "outgoing", "money_outgoing", "settlement.pending", "state NOT IN ('settled','partial','failed','review')", context.DeadlineExceeded},
		{"kyc pending", "kyc", "money_kyc", "identity.pending", "state='pending'", context.DeadlineExceeded},
		{"payment review", "payment", "money_payments", "external.mismatch", "state NOT IN ('paid','failed','settled','partial','verified','rejected')", ErrConflict},
		{"outgoing review", "outgoing", "money_outgoing", "external.mismatch", "state NOT IN ('paid','failed','settled','partial','verified','rejected')", ErrConflict},
		{"kyc review", "kyc", "money_kyc", "external.mismatch", "state NOT IN ('paid','failed','settled','partial','verified','rejected')", ErrConflict},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			err := classifyWorkerFailure(ctx, tc.kind, "fixture", tc.operationErr, func(writeCtx context.Context, query, id string) error {
				calls++
				if err := writeCtx.Err(); err != nil {
					t.Fatalf("write inherited expired attempt: %v", err)
				}
				if deadline, ok := writeCtx.Deadline(); !ok || time.Until(deadline) <= 0 || time.Until(deadline) > workerClassificationTimeout {
					t.Fatal("classification write must have a fresh, bounded deadline")
				}
				if id != "fixture" || !strings.HasPrefix(query, "UPDATE "+tc.table+" ") || !strings.Contains(query, tc.diagnostic) || !strings.Contains(query, tc.guard) {
					t.Fatalf("unexpected classification: %q, id %q", query, id)
				}
				return nil
			})
			if calls != 1 || err != tc.operationErr {
				t.Fatalf("wanted one write and unchanged attempt error; got %d writes, %v", calls, err)
			}
		})
	}
}

func TestWorkerFailureClassificationSurfacesSafeWriteFailure(t *testing.T) {
	const private = "private driver detail"
	err := classifyWorkerFailure(t.Context(), "outgoing", "fixture", ErrConflict, func(context.Context, string, string) error {
		return errors.New(private)
	})
	if !errors.Is(err, ErrConflict) || !errors.Is(err, errWorkerClassification) || strings.Contains(err.Error(), private) {
		t.Fatalf("expected safe persistence sentinel preserving the attempt error: %v", err)
	}
}
