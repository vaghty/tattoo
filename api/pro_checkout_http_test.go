package main

import (
	"context"
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"vaghty.com/barbers/internal/campaign"
	"vaghty.com/barbers/internal/httpapi"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/money"
	"vaghty.com/barbers/internal/publicsite"
	"vaghty.com/barbers/internal/shop"
	"vaghty.com/barbers/internal/subscription"
)

func TestProCheckoutHTTPRecoversAfterSalesClose(t *testing.T) {
	ctx, db, identities := tenantQuoteFixture(t)
	owner := tenantQuoteLogin(t, ctx, identities, "provider")
	other := tenantQuoteLogin(t, ctx, identities, "provider")
	workspace := &shop.Store{DB: db, Identity: identities}
	fixtureDoc := shop.Document{
		Name: "Commerce test", OwnerName: "Provider", Address: "Example street", Neighborhood: "Example neighborhood",
		Services: []shop.Service{{Name: "Sample service", Price: "1000000", Duration: 30}},
	}
	for day := range 7 {
		fixtureDoc.Week = append(fixtureDoc.Week, shop.Day{Day: day, Intervals: []shop.Interval{{Start: "09:00", End: "17:00"}}})
	}
	if _, err := workspace.Save(ctx, owner.Principal, identity.NewID("workspace"), 1, shop.Save{Document: fixtureDoc, Published: true}); err != nil {
		t.Fatalf("save isolated workspace: %v", err)
	}
	const origin = "https://checkout.fixture.test"
	sites, err := publicsite.New(origin, "checkout.fixture.test")
	if err != nil {
		t.Fatal(err)
	}
	finance := &money.Store{DB: db, Origin: origin, ProSalesEnabled: true, Pro24MonthEnabled: true, PaymentsEnabled: true, Gateway: money.Simulator{DB: db}}
	handlers := routes(func(context.Context) error { return nil }, t.TempDir(), &httpapi.Auth{
		Origin: origin, Secure: true, Service: identities, Money: finance, Shop: workspace, Sites: sites,
		Campaign: &campaign.Store{Money: finance, Identity: identities},
	})
	call := func(method, path, body, key string, session identity.Session, status int) []byte {
		t.Helper()
		req := httptest.NewRequest(method, origin+path, strings.NewReader(body)).WithContext(ctx)
		req.Header.Set("Origin", origin)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", key)
		if session.Access != "" {
			req.AddCookie(&http.Cookie{Name: "provider_session", Value: session.Access})
			req.Header.Set("X-CSRF-Token", session.CSRF)
		}
		rec := httptest.NewRecorder()
		handlers.ServeHTTP(rec, req)
		if rec.Code != status {
			t.Fatalf("%s %s: got %d want %d: %s", method, path, rec.Code, status, rec.Body)
		}
		return rec.Body.Bytes()
	}
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := db.Exec(ctx, q, args...); err != nil {
			t.Fatal(err)
		}
	}
	staff := identity.NewID("staff")
	code := strings.ToLower(identity.NewID("ref"))
	exec("INSERT INTO admin_staff(id,name,totp_cipher,role) VALUES($1,'Synthetic marketer',$2,'marketing_agent')", staff, []byte{1})
	exec("INSERT INTO marketing_agents(staff_id) VALUES($1)", staff)
	exec("INSERT INTO marketing_referral_codes(code,staff_id) VALUES($1,$2)", code, staff)

	workspaceURL := func() shop.Workspace {
		t.Helper()
		var result shop.Workspace
		if err := json.Unmarshal(call(http.MethodGet, "/v1/provider/workspace", "", "", owner, 200), &result); err != nil {
			t.Fatal(err)
		}
		return result
	}
	before := workspaceURL()
	if want := origin + "/business/@" + before.Username; before.PublicURL != want {
		t.Fatalf("Basic workspace public URL: %q, want %q", before.PublicURL, want)
	}

	const purchase = "/v1/provider/subscription/purchase"
	key := identity.NewID("checkout")
	input := `{"offer_id":"pro-24m-v1","invite_code":"` + code + `","referral_code":"ignored-manual"}`
	call(http.MethodPost, purchase, input, key, identity.Session{}, http.StatusUnauthorized)
	call(http.MethodPost, purchase, input, identity.NewID("checkout"), owner, http.StatusServiceUnavailable)
	var oldCatalogue string
	var oldPolicy *string
	var oldEnabled bool
	if err := db.QueryRow(ctx, "SELECT active_catalogue_version,policy_version,sales_enabled FROM subscription_controls WHERE singleton").Scan(&oldCatalogue, &oldPolicy, &oldEnabled); err != nil {
		t.Fatal(err)
	}
	exec("UPDATE subscription_controls SET active_catalogue_version=$1,policy_version=$2,sales_enabled=true WHERE singleton", subscription.ProCatalogueVersion, subscription.ProPolicyVersion)
	t.Cleanup(func() {
		if _, err := db.Exec(context.WithoutCancel(ctx), "UPDATE subscription_controls SET active_catalogue_version=$1,policy_version=$2,sales_enabled=$3 WHERE singleton", oldCatalogue, oldPolicy, oldEnabled); err != nil {
			t.Error(err)
		}
	})
	if b := call(http.MethodGet, "/v1/public/plans/referral?code="+code, "", "", identity.Session{}, 200); string(b) != "{\"valid\":true}\n" {
		t.Fatalf("referral: %s", b)
	}
	var ready subscription.OwnerStatus
	if err := json.Unmarshal(call(http.MethodGet, "/v1/provider/subscription", "", "", owner, 200), &ready); err != nil ||
		!ready.CheckoutEnabled || ready.AdmissionReason != "ready" {
		t.Fatalf("checkout admission contract: %+v (%v)", ready, err)
	}
	initial := call(http.MethodPost, purchase, input, key, owner, 200)
	var receipt struct {
		OrderID   string `json:"order_id"`
		PaymentID string `json:"payment_id"`
	}
	if err := json.Unmarshal(initial, &receipt); err != nil || receipt.OrderID == "" || receipt.PaymentID == "" {
		t.Fatalf("checkout receipt: %s (%v)", initial, err)
	}
	path := "/v1/provider/payments/" + receipt.PaymentID
	call(http.MethodGet, path, "", "", other, http.StatusNotFound)
	if err := finance.Process(ctx, "payment", receipt.PaymentID); err != nil {
		t.Fatal(err)
	}
	exec("UPDATE subscription_controls SET sales_enabled=false WHERE singleton")
	if replay := call(http.MethodPost, purchase, input, key, owner, 200); !sameCheckoutReceipt(initial, replay) {
		t.Fatalf("idempotent replay drift: %s vs %s", initial, replay)
	}
	call(http.MethodPost, path+"/simulate", `{"state":"settled"}`, "", owner, 200)
	var verified money.Payment
	if err := json.Unmarshal(call(http.MethodGet, path, "", "", owner, 200), &verified); err != nil ||
		verified.State != "paid" || verified.Amount != "237600000" || verified.SubscriptionOrderID != receipt.OrderID {
		t.Fatalf("verified payment: %+v (%v)", verified, err)
	}
	var entitlement subscription.OwnerStatus
	if err := json.Unmarshal(call(http.MethodGet, "/v1/provider/subscription", "", "", owner, 200), &entitlement); err != nil ||
		entitlement.Plan != subscription.Pro || entitlement.ProUntil == nil || entitlement.CheckoutEnabled {
		t.Fatalf("status after capture with sales closed: %+v (%v)", entitlement, err)
	}
	after := workspaceURL()
	if want := "https://" + before.Username + ".checkout.fixture.test/"; after.PublicURL != want {
		t.Fatalf("captured Pro workspace public URL: %q, want %q", after.PublicURL, want)
	}
	var credits campaign.Summary
	if err := json.Unmarshal(call(http.MethodGet, "/v1/provider/campaigns", "", "", owner, 200), &credits); err != nil ||
		credits.MonthlyAllowance == nil || credits.MonthlyAllowance.Available != 100 || credits.PaidAvailable != 0 {
		t.Fatalf("expected exactly one current-month allocation: %+v (%v)", credits, err)
	}
	var amount int64
	if err := db.QueryRow(ctx, "SELECT amount_rial FROM marketing_pro_commission_accruals WHERE order_id=$1 AND staff_id=$2", receipt.OrderID, staff).Scan(&amount); err != nil || amount != 213840000 {
		t.Fatalf("snapshot marketer commission: %d (%v)", amount, err)
	}
}

func sameCheckoutReceipt(a, b []byte) bool {
	var x, y map[string]string
	return json.Unmarshal(a, &x) == nil && json.Unmarshal(b, &y) == nil && maps.Equal(x, y)
}
