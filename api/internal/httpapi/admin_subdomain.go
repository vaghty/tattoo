package httpapi

import (
	"context"
	"encoding/json"
)

type businessSubdomain struct {
	Label         string `json:"label"`
	Enabled       bool   `json:"enabled"`
	RoutingStatus string `json:"routing_status"`
}

// The source record has already passed the dedicated admin permission,
// row scope and audit checks. Resolve only the publicly visible label using
// the public store, never order or payment details with the staff role.
func (a *Admin) businessSubdomainStatus(ctx context.Context, businessID string, detail json.RawMessage) json.RawMessage {
	var fields map[string]json.RawMessage
	if json.Unmarshal(detail, &fields) != nil {
		return detail
	}
	var subdomain *businessSubdomain
	if json.Unmarshal(fields["custom_subdomain"], &subdomain) != nil || subdomain == nil || subdomain.Label == "" {
		return detail
	}
	switch {
	case !subdomain.Enabled:
		subdomain.RoutingStatus = "disabled_by_owner"
	case a.PublicSubdomainLabel == nil:
		subdomain.RoutingStatus = "platform_disabled"
	default:
		label, err := a.PublicSubdomainLabel(ctx, businessID)
		switch {
		case err != nil:
			subdomain.RoutingStatus = "unverified"
		case label == subdomain.Label:
			subdomain.RoutingStatus = "configured"
		default:
			subdomain.RoutingStatus = "inactive"
		}
	}
	fields["custom_subdomain"], _ = json.Marshal(subdomain)
	out, err := json.Marshal(fields)
	if err != nil {
		return detail
	}
	return out
}
