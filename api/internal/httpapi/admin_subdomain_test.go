package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestAdminBusinessSubdomainStatus(t *testing.T) {
	for _, tc := range []struct {
		name, canonical, want                   string
		enabled, platformEnabled, lookupFailure bool
	}{
		{name: "disabled by provider", platformEnabled: true, want: "disabled_by_owner"},
		{name: "platform gate off", enabled: true, want: "platform_disabled"},
		{name: "configured", enabled: true, platformEnabled: true, canonical: "studio", want: "configured"},
		{name: "lapsed", enabled: true, platformEnabled: true, want: "inactive"},
		{name: "different canonical", enabled: true, platformEnabled: true, canonical: "other", want: "inactive"},
		{name: "lookup failure", enabled: true, platformEnabled: true, lookupFailure: true, want: "unverified"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			a := new(Admin)
			if tc.platformEnabled {
				a.PublicSubdomainLabel = func(_ context.Context, id string) (string, error) {
					if id != "business-selected" || !tc.enabled {
						t.Fatalf("unexpected stored record: %q", id)
					}
					if tc.lookupFailure {
						return "", errors.New("private error detail")
					}
					return tc.canonical, nil
				}
			}
			raw, _ := json.Marshal(map[string]any{
				"id": "business-selected", "profile": map[string]string{"address": "existing profile"},
				"custom_subdomain": businessSubdomain{Label: "studio", Enabled: tc.enabled},
			})
			out := a.businessSubdomainStatus(ctx, "business-selected", raw)
			var decoded struct {
				Profile   map[string]string `json:"profile"`
				Subdomain businessSubdomain `json:"custom_subdomain"`
			}
			if err := json.Unmarshal(out, &decoded); err != nil || decoded.Subdomain.RoutingStatus != tc.want ||
				decoded.Subdomain.Label != "studio" || decoded.Subdomain.Enabled != tc.enabled ||
				decoded.Profile["address"] != "existing profile" || strings.Contains(string(out), "private error detail") {
				t.Fatalf("incorrect safe projection: %s (%v)", out, err)
			}
		})
	}
}
