# Implementation and verification record

Recorded 2026-10-18, local patch on baseline `38cdb7e`. This record describes
implemented software and synthetic/local checks. No deployment, merchant
acceptance, customer recruitment or actual pilot outcome is asserted.

## Delivered surfaces

- Refined Persian landing, labelled poster and deferred interactive demonstration,
  shared marketing navigation, pricing, help and explicit draft policy pages.
- Published-page success/share kit: current canonical URL, customer preview,
  copy/native share/manual fallback, three starter captions, local QR and printable
  SVG. No automatic social publication or messaging.
- Free tenant-site support behind an explicit off-by-default deployment switch:
  exact configured hosts, retained username aliases, scoped customer operations,
  isolated cookies and saved payment-return host. See [tenant sites](../tenant-sites.md).
- Customer detail/history, private encrypted note, version/idempotency conflict
  recovery and rebooking. Notes are never persisted as plaintext command results.
- Tehran appointment-start-date business reports, completed-service recorded
  receipts, new/returning clients and aggregate daily CSV with integer Rial strings.
  Simulated payments are excluded from report totals and client visit summaries.
- Authenticated Professional/Enterprise interest with explicit choice and
  withdrawal; no workspace required, no billing or promotional permission created.
- Host-scoped robots/sitemaps, private/transactional/generic-page noindex, and
  removal of automatic legacy profile-view tracking.

Migrations 019,020,021 are additive. Central OpenAPI/generated TypeScript contracts
cover 84 operations; the private API security inventory covers 63 routes/36 mutations.
Existing user notes and marketing context were preserved; the approved extension
was appended to the latter. No applied historical migration was edited.

## Executed checks

| Check | Observed result |
|---|---|
| Full real-PostgreSQL race suite | PASS, all 13 Go packages, isolated 15432 |
| Go vet | PASS on final API source |
| Frontend Node tests | PASS, 11 test files including safe login return, site URL rules, exact aggregate CSV |
| Analytics contract validator | PASS, 10 tests; contract only, no collector installed |
| Production static builds | PASS, 27 static pages; final optimization/focus rebuild pending |
| Focused marketing/perf | PASS, 15 cases; [full evidence](marketing.md) |
| Focused tenant/booking/setup/identity | PASS, 37 cases before final footer refinement |
| Focused sharing/QR | PASS, 4 cases; actual browser-rasterized QR decoded for apex and tenant URLs, SVG download and clipboard fallback |
| Broad browser regression | Build3:138 passed,1 development-only skip,1 known dialog-focus failure; repaired build replay pending |
| Export size/contract verification | In progress; existing ceilings retained |

Full API command, from `api/`:

```sh
TEST_DATABASE_URL='postgres://barbers_test:local-test-only@127.0.0.1:15432/barbers_test?sslmode=disable' GOCACHE=/tmp/barbers-gtm-go-cache go test -p 1 -race ./... -count=1 -timeout=180s
```

This includes the new tenant/root sitemap, limited booking-money, private note,
history/owner/version/replay, report dates/late collections/archived snapshots/mock
exclusion, plan-interest boundaries and expanded route security tests. Providers,
customers, gateway/SMS adapters and bookings are synthetic fixtures. Export browser
tests intercept built assets/API responses; no frontend/backend server was started.

Independent second review found no critical issue within the tenant/CRM source
scope recorded in marketing.md. Another reviewer checked plan-interest and sitemap
ownership/Origin/CSRF, explicit choice, bounded queries and publication behavior.
A retained alias whose current username cannot be a subdomain was found in sitemap
review and corrected to use the apex sitemap. This is not a penetration test.

## Visual evidence

Captured from the labelled fixture marketing pages at the tested widths:
[mobile landing](landing-mobile.png), [desktop landing](landing-desktop.png),
[tablet pricing](pricing-tablet.png). Source screenshots are preserved unchanged.
They show synthetic product data and have no customer proof or testimonials.

## Remaining gates

This patch is not a production-release authorization. Final policies/controller,
verified support channel and retention decisions are still required. Optional
browser analytics collector (V1-29), governed operator/marketing scorecards (V1-30)
and remaining existing V1 operational tasks are not completed by the provider
report screen. Domain records remain authoritative; optional tracking is off.

Real wildcard DNS/TLS, cookie/proxy traces, mobile/SW journeys, merchant deposits,
original-source refunds and payouts, handset delivery, backup/key recovery,
rollback, capacity, alerts and named operators require the respective V1 evidence.
Recruitment, usability sessions and 5→20→100 pilot stages require consenting people
and actual elapsed observation. Never mark these passed from this fixture record.
