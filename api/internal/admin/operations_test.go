package admin

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"vaghty.com/barbers/internal/identity"
)

func TestActivityFeedScopesCasesAndEvidenceWithoutPrivateNotes(t *testing.T) {
	s, sms := fixture(t)
	ctx := context.Background()
	support, _, _ := staffLogin(t, s, sms, "support")
	finance, _, _ := staffLogin(t, s, sms, "finance")
	boss, _, _ := staffLogin(t, s, sms, "super_admin")
	label := "activity-" + identity.NewID("test")
	for _, item := range []struct {
		p        Principal
		category string
	}{{support, "booking"}, {finance, "payment"}} {
		if _, e := s.CreateCase(ctx, item.p, identity.NewID("key"), "feed-case", CreateCase{Title: label + " " + item.category, Category: item.category, Priority: "normal", EntityType: "none", Reason: "PRIVATE_NOTE_MUST_NOT_APPEAR_IN_FEED"}); e != nil {
			t.Fatal(e)
		}
	}
	for _, item := range []struct {
		p       Principal
		visible string
		hidden  string
	}{{support, "booking", "payment"}, {finance, "payment", "booking"}} {
		list, e := s.UnsafeAllTenantsList(ctx, item.p, "activity", Query{Search: label}, "scoped-feed")
		if e != nil || len(list.Items) != 1 {
			t.Fatal("scoped activity", e, len(list.Items))
		}
		raw := string(list.Items[0])
		if !strings.Contains(raw, item.visible) || strings.Contains(raw, item.hidden) || strings.Contains(raw, "PRIVATE_NOTE") {
			t.Fatal("activity scope or note leakage")
		}
	}
	first, e := s.UnsafeAllTenantsList(ctx, boss, "activity", Query{Search: label, Limit: 1}, "feed-page-one")
	if e != nil || first.Next == "" {
		t.Fatal("activity cursor", e)
	}
	second, e := s.UnsafeAllTenantsList(ctx, boss, "activity", Query{Search: label, Limit: 1, Cursor: first.Next}, "feed-page-two")
	if e != nil || len(second.Items) != 1 || string(first.Items[0]) == string(second.Items[0]) {
		t.Fatal("activity pagination", e)
	}
	if _, e = s.IntegrationEvidence(ctx, support, "forbidden-system"); !errors.Is(e, ErrDenied) {
		t.Fatal("support system access", e)
	}
	data, e := s.IntegrationEvidence(ctx, boss, "system-evidence")
	if e != nil {
		t.Fatal(e)
	}
	var out map[string]any
	if json.Unmarshal(data, &out) != nil || out["as_of"] == nil || out["sms"] == nil {
		t.Fatal("evidence projection")
	}
	for _, forbidden := range []string{"phone", "body_cipher", "token", "destination", "amount"} {
		if strings.Contains(string(data), forbidden) {
			t.Fatal("private integration evidence")
		}
	}
}
