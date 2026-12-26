package admin

const RoleMarketingAgent = "marketing_agent"

// Agent reads use the authenticated staff identity. Management permissions are
// separate; an agent never inherits growth or cross-platform read permissions.
const (
	PermissionAgentOverviewRead    = "agent.overview.read"
	PermissionAgentLinksRead       = "agent.links.read"
	PermissionAgentReferralsRead   = "agent.referrals.read"
	PermissionAgentCommissionsRead = "agent.commissions.read"
	PermissionAgentPayoutsRead     = "agent.payouts.read"
)

// Commercial catalogue management is separate from historical grant management,
// campaign controls and payment execution. These permissions alone mount no
// endpoints and grant no database privileges.
const (
	PermissionSubscriptionCatalogueRead       = "subscription.catalogue.read"
	PermissionSubscriptionCatalogueManage     = "subscription.catalogue.manage"
	PermissionSubscriptionCataloguePublish    = "subscription.catalogue.publish"
	PermissionSubscriptionPromotionsManage    = "subscription.promotions.manage"
	PermissionSubscriptionCommerceMetricsRead = "subscription.commerce.metrics.read"
	PermissionSubscriptionSalesManage         = "subscription.sales.manage"
)

// Unlisted rights are denied, including for super_admin. No role has any
// ledger, financial execution, booking override, PII reveal or policy write.
// Management rights below authorize only their named domain controls; they do
// not authorize wallet transfers, financial settlement or staff role grants.
var roles = map[string][]string{
	"support":          {"overview.read", "businesses.read", "customers.read", "bookings.read", "cases.read", "cases.write", "notifications.read", "policies.read"},
	"operations":       {"overview.read", "businesses.read", "customers.read", "bookings.read", "cases.read", "cases.write", "cases.assign", "notifications.read", "policies.read"},
	"verification":     {"businesses.read", "cases.read", "cases.write", "policies.read"},
	"finance":          {"finance.read", "cases.read", "cases.write", "policies.read"},
	"trust":            {"cases.read", "cases.write", "policies.read"},
	"growth":           {"policies.read", "offers.read", "offers.manage"},
	"analyst":          {"overview.read", "policies.read"},
	"auditor":          {"audit.read", "staff.read", "policies.read"},
	RoleMarketingAgent: {PermissionAgentOverviewRead, PermissionAgentLinksRead, PermissionAgentReferralsRead, PermissionAgentCommissionsRead, PermissionAgentPayoutsRead},
	"super_admin": {
		"overview.read", "businesses.read", "customers.read", "bookings.read", "cases.read", "cases.write", "cases.assign", "notifications.read", "finance.read", "audit.read", "staff.read", "staff.revoke", "policies.read", "offers.read", "offers.manage", "businesses.manage", "customers.manage", "staff.manage",
		"subscription.read", "subscription.manage", "referral_campaigns.read", "referral_campaigns.manage", "agents.read", "agents.manage", "commissions.read", "commissions.manage", "agent_payouts.read", "agent_payouts.manage",
		PermissionSubscriptionCatalogueRead, PermissionSubscriptionCatalogueManage, PermissionSubscriptionCataloguePublish, PermissionSubscriptionPromotionsManage, PermissionSubscriptionCommerceMetricsRead, PermissionSubscriptionSalesManage,
	},
}

var operationalRights = map[string][]string{
	"support": {"activity.read"}, "operations": {"activity.read", "system.read"},
	"verification": {"activity.read"}, "finance": {"activity.read"}, "trust": {"activity.read"},
	"super_admin": {"activity.read", "system.read", "observability.read", "businesses.profile.write", ReviewPermission},
}

func Permissions(role string) []string {
	return append(append([]string{}, roles[role]...), operationalRights[role]...)
}
func Allowed(role, permission string) bool {
	for _, right := range Permissions(role) {
		if right == permission {
			return true
		}
	}
	return false
}
