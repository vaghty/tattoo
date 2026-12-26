package admin

import (
	"reflect"
	"testing"
)

func TestMarketingAgentHasOnlyOwnReadPermissions(t *testing.T) {
	want := []string{
		"agent.overview.read", "agent.links.read", "agent.referrals.read",
		"agent.commissions.read", "agent.payouts.read",
	}
	if got := Permissions(RoleMarketingAgent); !reflect.DeepEqual(got, want) {
		t.Fatalf("agent permissions = %v, want %v", got, want)
	}
	for _, permission := range want {
		if !Allowed(RoleMarketingAgent, permission) {
			t.Errorf("agent lacks own read %q", permission)
		}
		for role := range roles {
			if role != RoleMarketingAgent && Allowed(role, permission) {
				t.Errorf("%s inherited agent scope %q", role, permission)
			}
		}
	}
	for _, permission := range []string{
		"overview.read", "businesses.read", "customers.read", "bookings.read",
		"cases.read", "cases.write", "activity.read", "notifications.read",
		"offers.read", "offers.manage", "finance.read", "staff.read", "audit.read",
		"customers.reveal", "clients.read", "contacts.read", "images.read", "wallet.read",
		"agent.links.manage", "agent.referrals.manage", "agent.commissions.manage", "agent.payouts.manage", "*",
	} {
		if Allowed(RoleMarketingAgent, permission) {
			t.Errorf("agent gained %q", permission)
		}
	}
	if len(caseCategories(RoleMarketingAgent)) != 0 {
		t.Fatal("agent inherited operational case categories")
	}
}

func TestAgentManagementPermissionsRemainSeparate(t *testing.T) {
	for _, permission := range []string{
		"subscription.read", "subscription.manage", "referral_campaigns.read", "referral_campaigns.manage",
		"agents.read", "agents.manage", "commissions.read", "commissions.manage", "agent_payouts.read", "agent_payouts.manage",
	} {
		for role := range roles {
			if got, want := Allowed(role, permission), role == "super_admin"; got != want {
				t.Errorf("Allowed(%q, %q) = %v, want %v", role, permission, got, want)
			}
		}
		if Allowed("unknown", permission) {
			t.Errorf("unknown role gained %q", permission)
		}
	}
	for role := range roles {
		if Allowed(role, "agent.links.manage") || Allowed(role, "wallet.transfer") || Allowed(role, "staff.grant") {
			t.Errorf("%s gained a reserved or financial execution permission", role)
		}
	}
}

func TestPermissionsCannotMutateRoleGrants(t *testing.T) {
	permissions := Permissions(RoleMarketingAgent)
	permissions[0] = "finance.read"
	permissions = append(permissions, "agents.manage")
	if Allowed(RoleMarketingAgent, "finance.read") || Allowed(RoleMarketingAgent, "agents.manage") || !Allowed(RoleMarketingAgent, PermissionAgentOverviewRead) {
		t.Fatal("caller changed shared role permissions")
	}
}

func TestSubscriptionCommercePermissionsOnlyOwnerRole(t *testing.T) {
	rights := []string{"subscription.catalogue.read", "subscription.catalogue.manage", "subscription.catalogue.publish", "subscription.promotions.manage", "subscription.commerce.metrics.read", "subscription.sales.manage"}
	for _, permission := range rights {
		for role := range roles {
			if got, want := Allowed(role, permission), role == "super_admin"; got != want {
				t.Errorf("Allowed(%q, %q) = %v, want %v", role, permission, got, want)
			}
		}
		if Allowed("unknown", permission) {
			t.Errorf("unknown role gained %q", permission)
		}
	}
	for role := range roles {
		for _, permission := range []string{"wallet.transfer", "staff.grant", "admin.finance.execute"} {
			if Allowed(role, permission) {
				t.Errorf("%s gained reserved %q", role, permission)
			}
		}
	}
}
