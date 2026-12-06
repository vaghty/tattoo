package shop

import (
	"context"
	"fmt"

	"vaghty.com/barbers/internal/publicsite"
)

// Same distributed limiter table as booking previews, but isolated keys and
// budgets for the two authenticated subdomain operations.
func (s Store) SubdomainRate(ctx context.Context, actor int64, mutation bool) (bool, error) {
	kind, limit := "check", 30
	if mutation {
		kind, limit = "mutate", 12
	}
	return s.bookingRate(ctx, fmt.Sprintf("subdomain:%s:%d", kind, actor), limit)
}

func activeTenantAdmission(ctx context.Context, q query, businessID string) (bool, error) {
	site := publicsite.From(ctx)
	if !site.Tenant {
		// Internal callers and existing tests can still assert a tenant business
		// without transport context; retain the entitlement check in that case.
		return proSiteEligible(ctx, q, businessID)
	}
	if site.BusinessID != businessID || !site.ActiveTenantHost() {
		return false, nil
	}
	var current string
	err := q.QueryRow(ctx, `SELECT COALESCE(vaghty_public_subdomain($1),'')`, businessID).Scan(&current)
	return current != "" && current == site.Subdomain, err
}
