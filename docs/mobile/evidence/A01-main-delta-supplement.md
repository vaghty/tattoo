# Android A01: additional exact-main changed paths

Source `55fad60e5fd166213747be0413f266515a4f653a` Git tree `8f4fec55259b2fc574755b01fe7e8da3cbef42e9`. Local review of each changed main/dev hunk below and its nearest behavior; unchanged context compared by Git bytes, not a second every-line audit. No app, test, vendor, API request, release action or source change by this reviewer.

| Exact-main file and lines | Relevant delta and parity impact |
|---|---|
| `api/internal/shop/booking_requests.go:317–370,505–530` | Existing linked booking-intake phase checks current `proSiteEligible` in tenant context. Dev's changed `activeTenantAdmission` is not present on main. Provider approval is not new native workflow and still requires server conditions; use no local lease/capability substitution. |
| `api/internal/shop/custom_booking_requests.go:47–120,260–296` | Standalone custom creation, later route resolution and custom acceptance hold existing tenant admission checks. Main still uses `proSiteEligible`; no current independent/custom label mutation. Provider ownership, regular request vs custom proposal state, route and current server eligibility must be kept distinct. |
| `api/internal/shop/model.go:60–68` | Main `Workspace` includes existing `PublicURL` plus username, ID/version/publication; no `public_subdomain` field. Native share should use existing validated URL/route, no inferred future label support. |
| `api/tenant_quote_test.go:69–128` | Main existing tenant/quote fixture uses username-derived host. Dev variation changes host to independently assigned label, not evidence that main supports label assignment. Exact-main Go race parent log `main-go-race.log:599` records PASS of named fixture. No new request or test crafted here. |
| `api/tenant_sites_test.go:66–119,215–245` | Main known source fixture uses username host, tenant visibility, versioned rename and earlier apex receipt/offer fallback. Does not verify separate label setup, a physical browser/user payment session, wildcard DNS, or Android App Links. Exact-main Go race parent log `main-go-race.log:686` records PASS of named fixture. |
| `web/components/subscription/plan-comparison.tsx:17–31` | Main public Pro affordance explicitly describes `username.vaghty.com`; dev copy says selected `brand.vaghty.com` after activation. Do not copy future claim or silently rewrite subscription pricing/entitlement policy. |

See the independent source reviews for actor/endpoint inventory, auth, threat model, design and release. A path mentioned in an artifact does not imply a native, live or extended runtime pass.
