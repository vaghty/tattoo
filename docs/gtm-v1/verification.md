# Verification and release gates

Use current source and existing V1 evidence. Never start frontend/backend servers.
Export-only browser fixtures are allowed; actual services are operator-started.
Serialize PostgreSQL suites on isolated test 15432; leave user dev 25432 alone.

## Local gates

- `cd api; go test ./...` and `go vet ./...` (DB tests skip without explicit DSN).
- Isolated real DB: `TEST_DATABASE_URL='postgres://barbers_test:local-test-only@127.0.0.1:15432/barbers_test?sslmode=disable' go test -p 1 -race ./...`.
- `cd web; yarn test`, `yarn typecheck`, `yarn build`, `yarn verify`.
- `PLAYWRIGHT_EXPORT=1 yarn playwright test --config playwright.existing.config.ts`.
- Keep existing route budgets; document any new route budget, never silently raise
  existing ceilings to accommodate visual work. Inspect 320/390/768/1280 screenshots.

## Scenarios

Tenant hosts: valid/unknown/reserved/legacy/renamed/unpublished; host-vs-business
mismatch; sibling Origin rejection; provider route denial; host-only cookies;
existing-obligation access after unpublish/rename; payment return and no arbitrary
redirect. Test publication-aware canonical metadata, sitemap and non-public noindex.

CRM: ownership, encrypted notes, absent plaintext in events/command results,
exact retries, note version conflict, archived history, stable 50 row paging, rebook.
Reports: independent expected arithmetic, inclusive Tehran dates, zero days,
late collections, paid cancellation, mock exclusion, mixed/archived services,
new/returning clients, aggregate CSV and foreign-owner denial.

Interest: both defaults, explicit post-login action, duplicate/reused key,
withdrawal, missing boolean, unknown plan, wrong realm/Origin/owner. No SMS consent,
billing or notification side effect. Share kit: decode QR back to actual current URL,
safe escaping, no external QR service, usable clipboard fallback.

UX: keyboard/focus,200%zoom, long Persian text, reduced motion, mobile overflow,
Back/Forward/refresh, pending outcomes, slow/offline recovery. Content: working
CTA/help links, labelled demos, current limits/charges, no fake proof.

## External gates retained

Real DNS/TLS and host acceptance; real Android/iPhone PWA journeys; approved
handset OTP and transactional notices; live merchant collection/refund/payout
statement reconciliation; named support/on-call and privacy/policy owners;
backup restore and key recovery, rollback, production alerts and capacity;
exact-release CI/security checks. Use corresponding existing V1 cards.

Founder-approved no-show/dispute and retention policies remain required before
dependent live operations. Do not invent approval in public policy copy.
Five barbers and five customers perform independent usability sessions; at least
four in each group complete core tasks. Five-second landing comprehension should
identify audience, purpose and primary action. Actual pilot evidence is collected
over real elapsed days; fixtures cannot satisfy it.
