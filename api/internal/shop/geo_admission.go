package shop

import (
	"context"
	"errors"
	"net/netip"
)

const nearbyPerMinute = 12

var errNearbyAdmission = errors.New("nearby search admission unavailable")

// nearbyRateScope contains only trusted peer-derived material, never a search
// location. The existing PostgreSQL limiter persists its keyed digest only.
func nearbyRateScope(address string) string {
	ip, err := netip.ParseAddr(address)
	if err != nil || ip.Zone() != "" {
		return ""
	}
	ip = ip.Unmap()
	if ip.IsUnspecified() || ip.IsMulticast() {
		return ""
	}
	if ip.Is4() {
		return "geo-nearby/v1:" + ip.String()
	}
	prefix := netip.PrefixFrom(ip, 64).Masked()
	return "geo-nearby/v1:" + prefix.String()
}

// NearbyDiscoveryRate provides one shared limit per IPv4 address or IPv6
// network. The route is not mounted. Edge/global budgets are separate release
// gates; this is neither a vendor quota nor a replacement for them.
func (s Store) NearbyDiscoveryRate(ctx context.Context, address string) (bool, error) {
	if s.DB == nil || s.Identity == nil {
		return false, errNearbyAdmission
	}
	scope := nearbyRateScope(address)
	if scope == "" {
		return false, nil
	}
	allowed, err := s.bookingRate(ctx, scope, nearbyPerMinute)
	return err == nil && allowed, err
}
