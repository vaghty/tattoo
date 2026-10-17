# Historical barber CRM MVP readiness — 8 October 2026

This report preserves the October 8 implementation snapshot and its recorded
checks. It is not the current capability inventory, release gate or recommendation
to defer already-implemented features. Results below were not rerun by this
documentation update; the closing statement about running services describes that
session only. Agents must not start backend/frontend servers for verification.

Current scope is a single-owner, single-scheduling-resource business application
with separate provider and customer identities. [The v1.0 contract](v1.0/README.md)
defines the complete supported journeys; [state.json](v1.0/state.json) tracks
remaining work and [verification.md](v1.0/verification.md) defines its evidence.
The October 14 [free-wallet/SMS release](free-wallet-sms.md) supersedes the old
financial and deferred-feature claims here: `free-wallet-v1` has no commission,
booking fee or customer penalty; wallet, cancellation accounting, KYC/payout and
consent-based paid SMS implementations exist. Live vendor acceptance remains
required, and historical quote/transaction snapshots must remain unchanged.

In particular, the capability table's customer cancellation/history absence,
inconsistent money input, old fee marketing and the deferred payment/SMS list
below are historical findings. Later implementation is documented in
[free-wallet-sms.md](free-wallet-sms.md) and
[frontend-refinement-implementation.md](frontend-refinement-implementation.md).
Use the current task ledger for unresolved gaps such as rescheduling, full history,
attendance correction and production acceptance.

## Historical recommendation

Run a small, owner-operated barber CRM pilot first: one owner and one scheduling
resource per shop; clients, services, working hours, manual appointments, daily
operations, manual receipts, and the public shop page. Invite 3–5 barbers after
HTTPS, real OTP, backups and device acceptance are closed. The current local test
fixture is not an externally deployed or production-ready service.

Keep online payments, settlement, staff scheduling and remote push outside this
pilot. Customer zero-prepayment booking exists in code, but must receive its own
production-mode acceptance before advertising online booking to real customers.
A simulated payment is never revenue. Do not turn on test mode on the public host.

## What this refinement changes

- Removes the Thinking Orbs component, dependency, lockfile entry and canvas CSS.
- Adds one configurable CSS loading family, lazy-panel fallbacks, retained-content
  refresh layer, button busy state, customizable skeletons and reduced-motion styles.
- Adds route error recovery and a shared offline indicator; reconnect revalidates
  identity/workspace. Known-offline commands fail before sending, without a false
  unknown-outcome lock or an automatic write queue.
- Fixes first-click profile-menu behavior and keeps the client-restore checkbox editable until save.
- Keeps the time-picker trigger mounted while the dial loads, preserving the nested popover focus anchor.
- Fixes calendar worker-message naming and adds the advertised 30-second refresh,
  including reconnect/tab-return recovery. Existing SSE stays in use.
- Cancels stale customer-list reads, deduplicates pagination, normalizes Persian
  phone searches, distinguishes filtered-empty from no records, guards unsaved
  customer edits, and avoids false empty states on list/media/discovery errors.
- Makes request IDs available in error UI and honors rate-limit delay on shared retry.
- Fixes Nginx's 64 KiB upload ceiling to permit the API's existing 5 MiB image limit.
- Adds a PostgreSQL archive script, same-origin deployment smoke check and CI workflow.
- Updates obsolete browser tests to the current dashboard/lifecycle UI and isolates
  mocked public business documents from the real database lookup.

See [loading and state conventions](loading-and-state.md) for component APIs.

## Capability map as inspected on 8 October 2026

| Area | Implementation on 8 October | Limitations / next actions reported then |
| --- | --- | --- |
| Authentication | Separate provider/customer OTP realms, encrypted identity fields, HttpOnly rotating sessions, CSRF/origin checks, cross-tab invalidation, expiry recovery | Real handset receipt and HTTPS cookie/proxy checks required on the chosen host; no credentials supplied by this task |
| Shop setup | Details, service create/edit/archive, weekly hours/breaks/exceptions, publish/unpublish, unique username and aliases, version conflicts | Single-owner scheduling; no staff/role/branch management |
| Clients | Create/read/update/archive/restore, pagination, private contact list and phone link | Search covers loaded pages only; no full-database search, import/export, client notes or customer history view |
| Appointments | Create with existing/new client, day/week/month, move/drag, cancel, start/complete, manual collected amount | Cancellation preserves history rather than deleting rows; no completed-receipt adjustment ledger, no-show workflow or staff capacity |
| Daily home | Next appointment, today's counts, actual manually collected receipts, free slots, week summary, stale-data indication | Not accounting, bank reconciliation or profit reporting; cash corrections need a separate auditable design |
| Profile/media | Avatar, JPEG/PNG upload, post/story create/read/edit/archive/delete, public display | Media lives in PostgreSQL; size/quota limits help MVP, but backup growth and orphan cleanup require monitoring |
| Customer booking | Public profile/discovery, availability, quote, OTP, exclusive hold, confirmation, owned receipt, calendar export | Positive prepayments need a real gateway; customer cancellation/rescheduling/history and transactional reminders absent |
| Notifications | Durable provider inbox, read/unread, SSE invalidations, polling, device-registration UI | FCM server delivery, retries, invalid-token cleanup and real-device push remain absent; local/mock display is not remote delivery |
| PWA | Manifest/icons, standalone mode, service worker, generic offline navigation fallback; no private/API cache | Online CRM, not offline-capable CRUD. No offline data store/write queue, install guidance or installed-device acceptance yet |
| API/database | Go 1.24, PostgreSQL migrations/checksums, exclusion constraints, optimistic versions, idempotent commands, Redis read cache, bounded requests/streams, hold-expiry jobs | No measured production load capacity, operational dashboard, alerting, scheduled backup or disaster-recovery SLO |
| Delivery | Next static export served by Go, Compose, Nginx template, versioned release/rollback, asset budgets, CI checks | No public hostname/host/certificate deployed here; CI configuration added but not run on GitHub |

## Historical weaknesses, ordered by launch impact

### P0 — close before inviting real-data testers

1. **Deployment and secrets:** select a host/domain, install trusted HTTPS, set exact
   `APP_ORIGIN`, stable 32-byte `AUTH_KEY_B64`, database password, approved Kavenegar
   template/key and precise trusted-proxy CIDR. Do not rotate the auth key casually:
   existing encrypted phones and signed data depend on it. Preserve a secure copy.
2. **Recovery:** schedule the new backup command, encrypt copies off host, set
   retention and alerts, and rehearse restore on that infrastructure. Local dump and
   restore validation is evidence for the script, not evidence of an operational backup.
3. **Real-device acceptance:** Android Chrome and installed iPhone Safari/PWA;
   login/SMS, keyboard over forms, date/time controls, safe areas, photo upload,
   slow/lost connection, tab resume, logout, and duplicate-submit recovery.
4. **Pilot scope:** explicitly offer owner-only manual CRM. Do not promise staffing,
   online collection, reminders or remote push. If public booking is enabled, use
   zero deposits and separately verify production-mode hold/confirmation/receipt.
5. **Operations/support:** assign the person who watches readiness, disk/DB growth,
   backup failures, 5xx and OTP failure rates. Provide testers a support contact and
   a privacy/data-retention/deletion policy before storing their real client lists.

6. **Dependency review:** registry audit returned 13 advisories (3 critical, 4 high,
   4 moderate, 2 low). See [exact advisories and reachability](dependency-audit-2026-10-08.md).
   The Go/static production image does not run the affected Next.js server features;
   this is not proof the whole dependency graph is safe. Patch/triage the findings
   before a broad launch and keep Next development private.

### P1 — next small reliability/product slices

- **Customer search:** add backend search across all pages with a bounded query and
  normalize phone/name input consistently. Current UI explicitly says loaded clients.
- **Draft handling:** customer edits and existing setup/command guards are protected;
  browser Back, custom calendar forms, account-name edits and service-editor dialog
  dismissal still need consistent draft/dirty behavior. Do not add private localStorage
  drafts without a separate privacy and session-isolation design.
- **Account mutation recovery:** account-name PATCH uses optimistic versions but not
  the shared retained-command hook. Refresh safely after an ambiguous outcome; bring
  its UX into the shared command state machine with dedicated tests.
- **Money entry:** home uses Toman, API and completion input use Rial. Labels exist,
  but a consistent Toman input with explicit conversion would reduce operator errors.
- **Activity history:** appointment completion is terminal. Add explicit audited
  corrections/no-show actions if pilots require them, not silent historical edits.
- **PWA updates/install:** worker caches only a generic offline document, so it avoids
  mixing cached private versions. Add a non-disruptive app-version/update prompt and
  install guidance later; never force a reload over a dirty form.
- **Media lifecycle:** orphan reclamation currently runs during uploads. Schedule
  bounded cleanup when storage growth warrants it; do not assume deleting a post
  immediately reclaims all bytes.
- **Frontend maintainability:** large compressed TSX components and duplicate fetch
  state machines remain, especially booking/setup/profile. Extract by behavior with
  tests rather than replacing the whole UI or introducing a broad state framework.
- **Marketing scope:** landing-page copy still mixes roadmap commissions/deposits and historical booking availability. Align it with the manual-CRM pilot before promotion.
- **Documentation drift:** historical README/execution notes contradict later booking,
  media and notification work and mention old local credentials/runtimes. Treat source
  and this report's current validation as evidence, not those historical claims.

### Deferred in the October 8 pilot proposal — superseded

Multi-barber staffing, branches, online PSP/refunds/payouts/KYC, inventory, payroll,
loyalty, marketing automation, chat/social engagement, advanced analytics, offline
mutations, and full Firebase delivery. None is needed to test a single-owner manual
CRM. Do not describe the app as managing an entire multi-staff business yet.

## Minimal infrastructure

One small Linux host (start with 2 vCPU / 4 GB RAM as a planning assumption, then
measure) with Docker Compose and a host TLS reverse proxy is sufficient for the
pilot. Keep one matching frontend/API image, PostgreSQL 17 with its named volume,
and disposable Redis 7. Only HTTPS is public; app binds loopback and data services
stay private. No Kubernetes, separate frontend server, message broker or object
store is necessary initially. Build images in CI or on a separate build machine
if a small host has insufficient memory.

1. Provision DNS/TLS and replace the hostname/certificate paths in
   `web/deploy/nginx.host.conf`; run `nginx -t` before reloading.
2. Create the private deployment `.env` from `.env.example`. Use production mode,
   real SMS and `PAYMENT_PROVIDER=none`. Keep public push mode off for the pilot.
3. Build a unique version-tagged image; use `scripts/release.sh IMAGE` to migrate,
   start and verify that exact image. Preserve prior compatible images. Database
   migrations are not reversed by image rollback.
4. Run `python3 scripts/smoke.py https://HOST` through the public origin. It checks
   app/login, manifest/worker/offline document, API readiness, no-store, and 404s.
5. Run `bash scripts/backup.sh /absolute/private/backup-directory` on a schedule.
   The script uses `pg_dump` custom archives, atomic publication, private permissions
   and archive-header validation. Media is included because it is DB-backed. Copy
   encrypted archives off host; escrow the auth key separately; test restoration.
6. Set an external readiness monitor and disk/backup alerts. Use existing request
   IDs and structured logs; never log OTPs, credentials or customer contact payloads.
7. Enable `.github/workflows/mvp.yml`: immutable dependencies, Go race/integration
   tests, frontend build/types/export budgets and browser acceptance, followed by the dependency audit. The advisory gate is
   expected to fail on the current 13 findings until they are remediated. It does not
   deploy or publish automatically. Failure artifacts may contain test data only.

## Tester rollout and acceptance

Start with a fresh shop: configure profile, two services and split working hours;
create two clients; book, move, cancel, start and complete appointments; confirm
receipts; archive/restore a client; change hours; upload/edit/archive/delete media.
Repeat essential flows at 320/390px and through a slow/offline/reconnected session.
Use a second tab to check version conflicts and logout. Request a real OTP to a
consenting test handset only after production SMS settings are configured.

Invite 3–5 barbers for one week. Track whether each can finish setup, add a client,
book and complete the first appointment without help, plus blocked saves, duplicate
appointments, lost edits and support requests. Fix those before expanding scope.
Acceptance requires no unexplained failed core CRUD checks, a verified restore,
working HTTPS/OTP on target devices, and a named operator for incidents.

## Validation recorded for the October 8 change

Validation uses Node 24, Go 1.24.0, Yarn 4.18.0 and installed Chromium 151.0.7922.173. Final command results are recorded below.
Mocked browser scenarios validate UI/recovery; real provider browser journeys and
Postgres Go tests validate persistence. Neither proves public hosting or SMS delivery.

| Check | Final outcome |
| --- | --- |
| Immutable Yarn install | Passed; existing Firebase peer-dependency warnings remain |
| Frontend unit tests | 33 passed, 0 failed/skipped |
| Production build and TypeScript | Passed |
| Contract/static-export verifier | Passed: 54 implemented contract operations, 15 budgeted routes; no widened CSS/HTML tolerance |
| Browser acceptance | 68 passed, 0 failed/skipped in 2.1 minutes on fresh disposable Postgres/Redis |
| Go integration/race suite | 65 passed, 0 failed/skipped using real PostgreSQL, `go test -p 1 -race -count=1 -json ./...` |
| Go vet / development-supervisor tests | Passed / 3 passed |
| Production-style local smoke | All 10 same-origin app/PWA/API/404 checks passed |
| Nginx template | `nginx -t` passed in nginx:stable-alpine with a temporary local certificate; no public TLS claim |
| Backup/restore rehearsal | Custom archive validated and restored into a separate temporary database; all 11 migrations present; rehearsal DB removed |
| Dependency audit | **Failed:** 13 advisories; remediation/reachability review remains required |
| CI | Workflow YAML parsed; equivalent local checks executed. No GitHub Actions run or deployment performed. Advisory step is expected to fail until findings are resolved. |
| Visual review | Inspected 320px calendar, 390px home and neutral loading screenshots; browser suite also covers 1280px and reduced motion |

The browser suite includes real provider setup/publication, client create/update/
archive/restore, appointment create/move/cancel/start/complete, media/avatar/story/
post operations, persisted receipts, lost-response same-key recovery, and session
isolation. Mocked scenarios additionally cover customer booking UI, notifications,
clock/date interactions, errors and stale-state recovery. It is a representative
acceptance suite, not proof that every possible role, device and failure is covered.

No source/test assertions were disabled to obtain these results. The formerly
skipped lazy-demo check is active for an actually offscreen mobile viewport;
a desktop-visible hero demo is expected to load immediately. Repeated local
runs initially hit the real OTP IP limit; recreating only the disposable test
containers provided fresh fixtures. Production rate limits were left unchanged.

The frontend and backend development services are running in the cloud workspace.
There is no public deployment address. The chosen MVP is a single-owner online
CRM; public launch remains conditional on the P0 items above.
