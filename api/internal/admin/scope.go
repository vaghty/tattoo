package admin

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// authorizeAgentSelfRead returns the staff ID to bind to marketing_agents.staff_id
// in the same transaction as the read. It intentionally accepts no requested
// agent ID. Principal.Permissions is display data, never an authorization source.
// Result projections and audit must still complete before the transaction commits.
func (s *Service) authorizeAgentSelfRead(ctx context.Context, tx pgx.Tx, p Principal, permission string) (string, error) {
	if p.Role != RoleMarketingAgent {
		return "", ErrDenied
	}
	switch permission {
	case PermissionAgentOverviewRead, PermissionAgentLinksRead, PermissionAgentReferralsRead, PermissionAgentCommissionsRead, PermissionAgentPayoutsRead:
	default:
		return "", ErrDenied
	}
	if err := s.authorize(ctx, tx, p, permission); err != nil {
		return "", err
	}
	return p.ID, nil
}

// Case access is granted by operational function or explicit responsibility.
// Creating a finance referral doesn't grant general access to finance cases.
func caseCategories(role string) []string {
	switch role {
	case "super_admin", "operations":
		return []string{"booking", "payment", "refund", "payout", "verification", "login", "safety", "technical", "marketing", "privacy", "other"}
	case "support":
		return []string{"booking", "login", "technical", "privacy", "other"}
	case "verification":
		return []string{"verification"}
	case "finance":
		return []string{"payment", "refund", "payout"}
	case "trust":
		return []string{"safety"}
	default:
		return []string{}
	}
}
func caseVisible(p Principal, category, creator string, owner *string) bool {
	if creator == p.ID || owner != nil && *owner == p.ID {
		return true
	}
	for _, c := range caseCategories(p.Role) {
		if c == category {
			return true
		}
	}
	return false
}
