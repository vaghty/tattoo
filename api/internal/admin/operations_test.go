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

func TestGlobalSearchScopesTransactions(t *testing.T) {
	s, sms := fixture(t)
	paymentID := identity.NewID("pay")
	reference := identity.NewID("external")
	if _, err := s.DB.Exec(context.Background(), `INSERT INTO money_payments (id,realm,actor_id,purpose,amount,external_id) VALUES ($1,'customer',1,'topup',10000,$2)`, paymentID, reference); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		role string
		want bool
	}{{"finance", true}, {"super_admin", true}, {"support", false}} {
		p, _, _ := staffLogin(t, s, sms, tc.role)
		found, err := s.Search(context.Background(), p, reference, "search-test")
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := found["transactions"]; ok != tc.want {
			t.Errorf("%s transaction result present = %v", tc.role, ok)
		}
		if tc.want {
			items := found["transactions"].Items
			var item struct {
				ID     string `json:"id"`
				Amount string `json:"amount_rial"`
			}
			if len(items) != 1 || json.Unmarshal(items[0], &item) != nil || item.ID != paymentID || item.Amount != "10000" {
				t.Fatal("missing exact transaction reference or amount")
			}
		}
	}
	found, err := s.Search(context.Background(), Principal{Role: RoleMarketingAgent}, "reference-search", "agent-search")
	if !errors.Is(err, ErrDenied) || found != nil {
		t.Fatal("agent global search should be denied")
	}
}
