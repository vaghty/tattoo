package money

import (
	"context"
	"testing"
	"vaghty.com/barbers/internal/identity"
)

func TestSubscriptionCaptureActivatesAndCreditsAgentOnce(t *testing.T) {
	s, _, provider, business := paymentLifecycleFixture(t)
	ctx := context.Background()
	if _, e := s.DB.Exec(ctx, `INSERT INTO subscription_policy_versions(id,approved_gates,recorded_by) VALUES('commerce-test','{"month_activation":true,"campaign":false,"refund":true,"commission":true,"transition":false,"negotiated":false,"attachments":false,"visual_release":true}','test'); UPDATE subscription_controls SET sales_enabled=true,policy_version='commerce-test'`); e != nil {
		t.Fatal(e)
	}
	var agentWallet int64
	if e := s.DB.QueryRow(ctx, `INSERT INTO providers(phone_key,phone_cipher,name,public_id) VALUES($1,$1,'agent wallet',$2) RETURNING id`, []byte(identity.NewID("agent")), identity.NewID("pro")).Scan(&agentWallet); e != nil {
		t.Fatal(e)
	}
	agent := identity.NewID("adm")
	if _, e := s.DB.Exec(ctx, `INSERT INTO admin_staff(id,name,totp_cipher,role) VALUES($1,'Agent',$2,'marketing_agent')`, agent, []byte("test")); e != nil {
		t.Fatal(e)
	}
	if _, e := s.DB.Exec(ctx, `INSERT INTO marketing_agents(staff_id,wallet_provider_id) VALUES($1,$2);`, agent, agentWallet); e != nil {
		t.Fatal(e)
	}
	if _, e := s.DB.Exec(ctx, `INSERT INTO marketing_agent_businesses(business_id,staff_id) VALUES($1,$2)`, business, agent); e != nil {
		t.Fatal(e)
	}
	key := identity.NewID("cmd")
	r, e := s.PurchaseSubscription(ctx, provider, key, "basic-1m")
	out := decode[map[string]string](t, r, e)
	payment := out["payment_id"]
	r, e = s.PurchaseSubscription(ctx, provider, identity.NewID("cmd"), "basic-3m")
	reused := decode[map[string]string](t, r, e)
	if reused["payment_id"] != payment {
		t.Fatal("duplicate payable token")
	}
	for range 3 {
		if e = s.Process(ctx, "payment", payment); e != nil {
			t.Fatal(e)
		}
	}
	var paid, grants, credits int
	if e = s.DB.QueryRow(ctx, `SELECT (SELECT count(*) FROM subscription_orders WHERE business_id=$1 AND state='paid'),(SELECT count(*) FROM subscription_grants WHERE business_id=$1 AND state='active' AND ends_at>clock_timestamp()),(SELECT count(*) FROM marketing_commissions WHERE staff_id=$2)`, business, agent).Scan(&paid, &grants, &credits); e != nil || paid != 1 || grants != 1 || credits != 1 {
		t.Fatal(paid, grants, credits, e)
	}
	checkBalance(t, s, Account("provider", agentWallet), 2970000)
	checkBalance(t, s, SpendingAccount("provider", provider), 0)
	checkBalance(t, s, "system:subscriptions", 330000)
	r, e = s.PurchaseSubscription(ctx, provider, identity.NewID("cmd"), "basic-1m")
	renewal := decode[map[string]string](t, r, e)
	for range 2 {
		if e = s.Process(ctx, "payment", renewal["payment_id"]); e != nil {
			t.Fatal(e)
		}
	}
	checkBalance(t, s, Account("provider", agentWallet), 2970000)
	if e = s.DB.QueryRow(ctx, `SELECT count(*) FROM subscription_grants WHERE business_id=$1 AND state='active'`, business).Scan(&grants); e != nil || grants != 2 {
		t.Fatal(grants, e)
	}
}
