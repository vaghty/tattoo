package push

import (
	"strings"
	"testing"
)

func TestNotificationDestinationAllowlist(t *testing.T) {
	for _, c := range []struct{ realm, in, out string }{
		{"provider", "/booking/?realm=provider&id=apt_test", "/booking/?realm=provider&id=apt_test"},
		{"customer", "/booking/?id=apt_a-b_1&realm=customer", "/booking/?realm=customer&id=apt_a-b_1"},
		{"provider", "/provider/calendar/?date=2026-12-25&appointment=apt_test", "/booking/?realm=provider&id=apt_test"},
		{"provider", "/provider/calendar/?request=breq_test", "/provider/calendar/?request=breq_test"},
		{"customer", "/booking/?request=breq_test", "/booking/?request=breq_test"},
		{"provider", "/provider/profile/?review=cmt_x", "/provider/profile/?review=cmt_x"},
		{"customer", "/business/@public_vendor?review=cmt_test", "/account/"},
		{"customer", "/business/@public-vendor/?review=cmt_test", "/account/"},
		{"customer", "/account/", "/account/"},
		{"provider", "/", "/"},
		{"provider", "/provider/account/", "/provider/account/"},
		{"provider", "/provider/subscription/", "/provider/subscription/"},
	} {
		t.Run(c.realm+c.in, func(t *testing.T) {
			got, ok := destination(c.realm, c.in)
			if !ok || got != c.out {
				t.Fatalf("valid source route: got %q", got)
			}
			again, againOK := destination(c.realm, got)
			if !againOK || again != got {
				t.Fatal("wire destination not canonical")
			}
		})
	}
}
func TestNotificationDestinationRejectsUnsafeVariants(t *testing.T) {
	cases := []string{
		"", "https://wrong.invalid/", "//wrong.invalid", "///booking/", "/\\wrong.invalid",
		"/%2fwrong.invalid", "/booking/?realm=provider&id=apt_test#fragment",
		"/booking/?realm=provider&id=apt_test&redirect=https://wrong.invalid/",
		"/booking/?realm=provider&id=apt_test&id=apt_other",
		"/booking/?realm=provider&realm=customer&id=apt_test",
		"/booking/?realm=customer&id=apt_test", "/booking/?realm=provider&id=breq_test",
		"/booking/?realm=provider&id=apt_", "/booking/?realm=provider&id=apt_a/b",
		"/booking/?realm=provider&id=apt_bad%2F", "/booking/?realm=provider&id=apt_bad+test",
		"/booking/?realm=provider&id=apt_bad\u0000", "/booking/?realm=provider&id=apt_🙃",
		"/booking/?realm=provider&id=apt_" + strings.Repeat("x", 97), "/booking/?id=apt_test",
		"/booking/?realm=provider&id=apt_test&", "/booking/?realm=provider&id=apt_test;",
		"/booking/?", "/booking", "/booking/../provider/profile/",
		"/provider/profile/?review=cmt_test&review=cmt_other",
		"/provider/calendar/?date=2026-02-31&appointment=apt_test",
		"/provider/calendar/?date=2026-12-25&appointment=customer_test",
		"/provider/calendar/?date=2026-12-25&appointment=apt_test&request=breq_other",
		"/provider/calendar/?request=list", "/booking/?request=breq_test",
		"/provider/account/?token=secret", "/provider/subscription/?", "/payment/?realm=provider&id=pay_test",
		"/account/", "/business/@business?review=cmt_test",
	}
	for _, value := range cases {
		if got, ok := destination("provider", value); ok || got != "" {
			t.Errorf("unsafe provider route admitted: %q", value)
		}
	}
	for _, value := range []string{"/", "/provider/profile/?review=cmt_test", "/provider/calendar/?request=breq_test", "/booking/?realm=provider&id=apt_test", "/booking/?request=list", "/account/?extra=x", "/business/@UPPERCASE?review=cmt_test", "/business/@valid?review=cmt_test&unknown=x", "/business/@valid?review=cmt_test&review=cmt_two", "/payment/?realm=customer&id=pay_test"} {
		if got, ok := destination("customer", value); ok || got != "" {
			t.Errorf("unsafe customer route admitted: %q", value)
		}
	}
	if _, ok := destination("admin", "/account/"); ok {
		t.Fatal("unknown realm admitted")
	}
}
func FuzzNotificationDestination(f *testing.F) {
	for _, c := range []string{"/booking/?realm=provider&id=apt_test", "/booking/?realm=customer&id=apt_test", "/business/@private_vendor?review=cmt_test", "/provider/calendar/?date=2026-12-25&appointment=apt_x", "//wrong.invalid/", "/account/?unknown=x", "/booking/?realm=provider&id=apt_x&id=apt_y", "/provider/profile/?review=cmt_one"} {
		f.Add(c)
	}
	f.Fuzz(func(t *testing.T, value string) {
		for _, realm := range []string{"provider", "customer", "unknown"} {
			if got, ok := destination(realm, value); ok {
				if realm == "unknown" || !printableASCII(got) || len(got) > 512 || strings.ContainsAny(got, "%#\\") || strings.Contains(got, "/business/@") || strings.Contains(got, "date=") {
					t.Fatal("non-opaque or invalid route admitted")
				}
				again, ok2 := destination(realm, got)
				if !ok2 || again != got {
					t.Fatal("canonicalization not idempotent")
				}
			}
		}
	})
}
