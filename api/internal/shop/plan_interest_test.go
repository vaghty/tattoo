package shop

import (
	"context"
	"errors"
	"testing"

	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/postgres"
)

func TestPlanInterestRejectsUnknownPlansBeforeStorage(t *testing.T) {
	for _, plan := range []string{"", "free", "PRO", "enterprise/other"} {
		if _, err := (Store{}).SetPlanInterest(context.Background(), 1, "test-plan-key", plan, true); !errors.Is(err, ErrInvalid) {
			t.Fatalf("accepted %q: %v", plan, err)
		}
	}
}

func TestPlanInterestBeforeWorkspaceReplayWithdrawalAndOwnerIsolation(t *testing.T) {
	s, owner := fixture(t)
	_, other := fixture(t)
	ctx := context.Background()
	initial, err := s.PlanInterests(ctx, owner)
	if err != nil || len(initial.Items) != 2 || initial.Items[0].Interested || initial.Items[0].UpdatedAt != nil {
		t.Fatal(initial, err)
	}
	key := identity.NewID("key")
	r, err := s.SetPlanInterest(ctx, owner, key, "pro", true)
	first := decode[PlanInterest](t, r, err)
	if !first.Interested || first.UpdatedAt == nil {
		t.Fatal(first)
	}
	r, err = s.SetPlanInterest(ctx, owner, key, "pro", true)
	replay := decode[PlanInterest](t, r, err)
	if !replay.UpdatedAt.Equal(*first.UpdatedAt) {
		t.Fatal("replay changed interest timestamp")
	}
	for _, plan := range []string{"pro", "enterprise"} {
		if _, err = s.SetPlanInterest(ctx, owner, key, plan, false); !errors.Is(err, postgres.ErrKeyReused) {
			t.Fatal("changed intent reused key", err)
		}
	}
	r, err = s.SetPlanInterest(ctx, owner, identity.NewID("key"), "pro", true)
	same := decode[PlanInterest](t, r, err)
	if !same.UpdatedAt.Equal(*first.UpdatedAt) {
		t.Fatal("same choice rewrote timestamp")
	}
	r, err = s.SetPlanInterest(ctx, owner, identity.NewID("key"), "pro", false)
	withdrawn := decode[PlanInterest](t, r, err)
	if withdrawn.Interested {
		t.Fatal("withdrawal did not persist")
	}
	foreign, err := s.PlanInterests(ctx, other)
	if err != nil || foreign.Items[0].UpdatedAt != nil || foreign.Items[1].Interested {
		t.Fatal("cross-provider interest leak", foreign, err)
	}
	var count int
	var notice string
	if err = s.DB.QueryRow(ctx, `SELECT count(*),min(notice_version) FROM provider_plan_interest WHERE provider_id=$1`, owner).Scan(&count, &notice); err != nil || count != 1 || notice != PlanInterestNotice {
		t.Fatal(count, notice, err)
	}
	w, err := s.Get(ctx, owner)
	if err != nil || w.ID != "" {
		t.Fatal("plan interest created a business", w, err)
	}
}
