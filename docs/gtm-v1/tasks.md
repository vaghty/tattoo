# Bounded implementation cards

Each card records source scope, outcome, dependencies, exact tests, evidence and
next action in state.json. Existing V1 cards remain authoritative for operational
release work. Never mark an external gate passed from a fixture.

| ID | Outcome / steps | Dependencies | Gate |
|---|---|---|---|
| GTM-01 | Capture founder decisions, claims, source authority and pilot scope | Current source/V1 ledger | No retired fees, unsupported launch claims or overwritten user edits |
| GTM-02 | Freeze Persian copy, shared tokens and route/async states | 01 | Brand/copy contract and mobile layout review |
| GTM-03 | Compatible usernames, retained aliases, configured host context, public URL helper, Go metadata | 01; V1-31-a reused | Host/config/legacy/migration tests; real DNS/TLS remains external |
| GTM-04 | Exact-origin tenant APIs, scoped booking money, safe PSP continuation | 03; V1-26 | Two-host authorization/ownership/rename/unpublish recovery tests |
| GTM-05 | Publication success, current URL, copy/share/QR and growth kit | 03 | Setup draft safety and decoded QR/current canonical link |
| GTM-06 | Owner-only client detail, paged history, encrypted note, rebook | V1-11 reused; V1-12 conventions | Real-PG ownership, note privacy/version/replay, history and UI |
| GTM-07 | Tehran service-cohort report, exact receipts, aggregate CSV | 06; V1-03 reused | Independent fixture arithmetic, empty/date/foreign-owner cases |
| GTM-08 | Landing, pricing, static demo poster, help and policy navigation | 02 | Honest claims/links, mobile/screenshots/accessibility, export budgets |
| GTM-09 | Consistent profile/booking/provider/money/campaign/account states | 02; V1-13/14/16/24/32 | Relevant recovery and real-device journeys |
| GTM-10 | Future tier preview, authenticated interest/withdrawal | 08 | Explicit post-login action, exact retry, wrong realm/owner denial |
| GTM-11 | Privacy, first-party measurement, reporting, sitemap/share previews | V1-27/28/29/30/31 | Actual consent-off inspection and governed reporting; policy gate |
| GTM-12 | Full release acceptance | Applicable V1-02 through 39; 03–11 | Live vendors, HTTPS/devices, recovery/rollback/capacity, named operators |
| GTM-13 | Five→20→100 cohort playbook and evidence | 12 | Actual observed pilot days and retained usage; no invented results |

## Public-site interface

Keep static export and same-origin Go APIs. A shared public-site context exposes
safe business identity and canonical profile/booking/apex URLs. Tenant root is
canonical once enabled; apex /business/@username still works. Legacy underscore
paths remain valid; new names are DNS-compatible 3–30 ASCII chars beginning with
a letter, internal hyphens allowed, ending in letter/digit. Retain aliases forever.
Provider management stays apex-only; host-only realm cookies and exact Origin
remain required. Known unpublished sites retain existing-obligation recovery.

Tenant booking-money reads include only booking-local payments and global
available balance; unrelated global wallet/history stays on apex. PSP return
uses persisted validated host/business context and fixed paths, never return_url.

## CRM/report contracts

GET /v1/provider/clients/{id}; GET .../{id}/appointments?cursor= (50 rows,
newest starts_at/id); PATCH .../{id}/note with exact idempotency and note version.
One encrypted private plain-text note, max 2000 Unicode chars. Separate note_version
avoids unrelated contact edits invalidating notes. No plaintext in command results,
logs, optional events, public/customer DTOs. History includes archived clients and
cancelled appointments, excludes abandoned holds as visits.

GET /v1/provider/reports?from=YYYY-MM-DD&to=YYYY-MM-DD; default last 30 days,
7/30/90 presets, max 366 inclusive Tehran dates. One repeatable snapshot by service
start cohort; current recorded collections against completed appointments, not
cashflow in the interval. Money strings are integer Rial. New/returning completed
clients partition clients by first completed visit. Empty denominators are N/A.
No profit, historical occupancy, no-show or attributed ROI without source evidence.

## Future plan interest

GET /v1/provider/plan-interest => {items:[{plan,interested,updated_at}]} for both
pro/enterprise. PUT .../{plan}, {interested:boolean}, Idempotency-Key and CSRF.
Works before workspace publication; false withdraws interest. Notice version is
recorded server-side. This creates no subscription, message permission or send.
Provider OTP returns to /pricing/?plan=pro|enterprise but never auto-registers.
