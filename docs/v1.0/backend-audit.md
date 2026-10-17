# Backend v1.0 audit and implementation handoff

Reviewed 2026-10-17 against `main` at `ef1de56`. This is a source-backed planning audit, not a production certification. No app process, database mutation, real SMS, payment, refund, payout, or KYC request was started for this audit. The coordinating agent owns baseline test execution; database-dependent test results must be recorded separately from a run that skips them.

The backend has a useful, coherent foundation. Preserve it: a small Go service, PostgreSQL as the authority, explicit customer/provider realms, integer-Rial accounting, durable commands, and database booking constraints. The most valuable next work is to close cross-feature behavior and operating gaps, then prove the complete journey with the same configuration that will be deployed. A wholesale rewrite or a distributed service split is unnecessary for v1.0.

## Authority and scope

- Read `.agent/CONTEXT.md`, `.agent/MEMORY.md`, `proposal.md`, `plan.md`, `docs/contracts.md`, `docs/auth.md`, `docs/customer-booking.md`, `docs/free-wallet-sms.md`, `docs/media.md`, and the relevant parent CANON/security/workflow context.
- `docs/free-wallet-sms.md:3` explicitly supersedes older commission, guarantee-fee, cancellation-penalty and deferred-wallet rules for this standalone app. Preserve `free-wallet-v1`, zero commission/booking fee/penalty, and historical snapshots. Do not restore parent fee or four-tier cancellation rules.
- Parent security principles inform the assessment, but descriptions of the larger parent application's architecture are not evidence that this repository implements those controls.
- In this document, **verified** means the behavior or absence is visible in current source. **Needs reproduction** means a focused executable regression is still required. **Live gate** means tests against fixtures cannot settle the question.
- Ticket IDs `B01`–`B16` below are local handoff IDs. The master execution plan may map them to its canonical task IDs.

| Audit handoff | Related master tasks |
|---|---|
| B01 cancellation visibility | V1-03 |
| B02 campaign suspension/recovery | V1-04, V1-24 |
| B03 transactional notifications | V1-18, V1-19, optional V1-20 |
| B04/B05 isolation and runtime roles | V1-07, V1-26 |
| B06/B12 encryption and lifecycle | V1-27, V1-25 |
| B07 external reconciliation | V1-21 |
| B08 safe operator recovery | V1-10, V1-22 |
| B09/B10 worker capacity and readiness | V1-05, V1-06 |
| B11 audit/telemetry | V1-08 |
| B13 history and payout detail | V1-12, V1-24 |
| B14 public traffic/media capacity | V1-25, V1-35, V1-36 |
| B15 integrated acceptance | V1-37 |
| B16 live vendor certification | V1-23 |

The master task's approved scope governs execution. This audit supplies evidence and acceptance detail; it does not silently expand a narrowly scoped task into all related work.

## Existing capabilities to preserve

| Area | Evidence | Existing behavior |
|---|---|---|
| Realm authentication | `api/internal/httpapi/auth.go:37`, `:157`; `api/internal/identity/service.go:151`, `:224`; `api/migrations/002_identity.sql:28` | Separate customer/provider cookies and principals; OTP consumed atomically; hashed access/refresh tokens; absolute session expiry; rotating refresh families and reuse revocation. |
| Browser request protection | `api/internal/httpapi/http.go:40`, `:84`; `api/internal/httpapi/money.go:54` | Strict bounded JSON, unknown-field rejection, exact Origin checks, private mutation CSRF, structured errors, no raw request bodies/tokens in request logs. |
| OTP abuse protection | `api/internal/identity/service.go:111` | PostgreSQL-backed phone/IP serialization, 60-second cooldown, five phone requests/hour, twenty IP requests/hour; limits survive Redis loss. Ambiguous SMS sends are not blindly retried. |
| Protected private values | `api/internal/identity/crypto.go:60`, `:66`, `:133`; `api/internal/money/store.go:129` | HMAC phone/contact lookup keys; AES-GCM phone encryption; separate finance encryption key/context for KYC and gateway credentials. |
| Scoped business operations | `api/internal/shop/store.go:29`, `:49`, `:178`; `api/internal/money/payments.go:72`, `:86` | Ownership derived from authenticated principal; scoped SQL for private business, payment and booking operations; cross-realm and selected cross-owner denial tests exist. |
| Atomic retry behavior | `api/internal/postgres/command.go:41` | Realm/actor/operation/key scope, payload hash, transaction lock, durable saved response and business write committed together. Reusing a key with different input fails. |
| Booking concurrency | `api/migrations/008_customer_booking.sql:13`; `api/internal/shop/booking.go:322` | Half-open GiST exclusions across business and customer; advisory lock ordering; service and price snapshots; signed/versioned quotes; bounded holds; duplicate-quote recovery. |
| Hold expiry | `api/internal/shop/booking.go:149`, `:447`; `api/internal/postgres/jobs.go:35` | Transactional expiry enqueue, request-time cleanup and leased durable worker; stale lease fencing and dead state. Public range reads omit expired holds without waiting for the worker. |
| Money and external uncertainty | `api/migrations/012_money.sql:16`, `:94`; `api/internal/money/payments.go:238`; `api/internal/money/outgoing.go:223` | Immutable balanced transfers; locked nonnegative user balances; source lots; reserve before external calls; authenticated capture inquiry; outgoing uncertain submissions use inquiry instead of resubmission. |
| Late capture and cancellation | `api/internal/money/payments.go:311`, `:323`, `:366`; `api/internal/money/store_test.go:207` | Late payment credits the customer's wallet without reviving an expired booking. Cancellation releases held funds. This is intentional current product policy, not the superseded automatic-bank-refund plan. |
| Provider settlement | `api/internal/money/payments.go:401`, `:435`; `api/internal/money/outgoing.go:96`, `:305` | Customer explicitly pays requested remainder; cash recording does not mint wallet funds; KYC and recent OTP gate withdrawals; partial bank returns reserve funds until terminal inquiry results. |
| Campaign controls | `api/internal/campaign/store.go:102`, `:155`, `:205`, `:249`, `:289`; `api/internal/campaign/sender.go:16` | Explicit consent, irreversible provider-side opt-out, final-message segment estimate, version/proof check, credit reservation, eligibility recheck, original local-ID inquiry after ambiguity. |
| Public media boundary | `api/internal/media/image.go:12`; `api/internal/media/store.go:92`, `:237`; `api/internal/httpapi/media.go:40` | JPEG/PNG decode/re-encode, size/pixel limits, two concurrent decodes, tenant quota, publication/reference checks, expired-story protection, `no-store` responses. |
| Operational primitives | `api/migrations/migrate.go`; `api/money_operator.go:13`; `api/internal/readcache/cache.go:23`; `api/internal/httpapi/budget_test.go:9` | Checksummed additive migrations, finance report/reconcile CLI, cache fallback and request coalescing, separate HTTP/stream capacity budgets. |

## Verified findings and open evidence

### F01 — Refunded cancellations disappear from provider daily reads

**Priority:** P1 correctness, release gate for real-money bookings. **Evidence:** verified source path; runtime regression still needed.

The cancellation trigger writes `payment_status='refunded'` when held wallet funds are returned (`api/migrations/012_money.sql:107`–`:111`). Provider daily calendar and Home accept customer records only when held or `payment_status IN ('none','simulated_succeeded','paid')` (`api/internal/shop/store.go:264`, `api/internal/shop/home.go:67`). Home's cancellation count repeats the same exclusion (`api/internal/shop/home.go:97`). Consequently a funded booking can be cancelled, correctly return its funds, and then vanish from these provider reads and the cancellation count.

Capacity should remain free after cancellation; historical visibility and notification recovery are separate concerns. The range calendar intentionally excludes all cancelled rows (`api/internal/shop/calendar.go:63`). Cancellation notifications link to a calendar appointment (`api/migrations/009_notifications.sql:39`), so the frontend must also verify that this link can retrieve a cancelled record independently of the active-capacity range. Current Home tests cancel manual fixtures (`api/internal/shop/home_test.go:31`), so they do not cover the refunded state. See B01.

### F02 — Turning campaigns off also stops existing delivery recovery

**Priority:** P1 money/marketing operations, release gate before selling SMS. **Evidence:** verified control/document mismatch.

`CAMPAIGNS_ENABLED=0` prevents sender construction (`api/auth_config.go:105`–`:110`), makes `Process` reject work (`api/internal/campaign/store.go:263`), and skips the entire polling loop (`:354`). Existing `submitting` and `accepted` recipients are therefore no longer queried, and reserved credits may remain unresolved. This contradicts the broad claim that unresolved work continues when new-operation switches are off in `docs/free-wallet-sms.md:19`.

Separate acceptance of new campaigns, dispatch of already queued messages, and inquiry/reconciliation of already submitted messages. A marketing emergency stop must prevent new sends while allowing accepted/unknown outcomes to be reconciled. Keep credentials available until obligations are terminal. See B02.

### F03 — No production delivery path for booking confirmations/reminders

**Priority:** P1 complete-user-journey release gate. **Evidence:** verified missing capability, not a failed live integration.

Only `booking.hold_expire` is registered with the generic worker (`api/main.go:92`). Notifications are provider inbox records and authenticated SSE. Device registration accepts FCM tokens (`api/internal/shop/notifications.go:112`), but the only fanout implementation inserts mock delivery rows (`:154`–`:181`); no production FCM dispatch or customer notification worker exists in `api/`. Appointment confirmation, provider time changes, cancellation, settlement requests and reminders do not have a durable customer delivery path.

Marketing SMS consent cannot be repurposed as booking-message consent, and customer data must not enter third-party analytics through notification URLs. Build a minimal transactional delivery slice before promising background notifications. See B03.

### F04 — Tenant isolation is application-enforced; database backstop is absent

**Priority:** P1 production security gate. **Evidence:** verified control gap; no cross-tenant exploit was demonstrated.

The current service passes numeric actors into SQL and checks owner/customer predicates. `postgres.InTx` is an ordinary transaction with no transaction-local principal/realm setup (`api/internal/postgres/command.go:29`). Searching migrations finds no `CREATE POLICY`, `ENABLE ROW LEVEL SECURITY`, or `FORCE ROW LEVEL SECURITY`. Database roles/grants are not provisioned by these migrations. Existing isolation tests are valuable but not exhaustive across every store method and successful authenticated HTTP path.

Decide and record the standalone isolation design before implementation. Add a small scoped transaction/repository boundary and least-privileged runtime role; introduce RLS with explicit public and background-worker paths. Do not copy the parent multi-module architecture. Because current workers use session advisory locks, their database access must remain session-affine even after role separation. See B04 and B05.

### F05 — Encryption works, but safe key rotation is not implemented

**Priority:** P1 production recovery/security gate. **Evidence:** verified control gap.

Phone ciphertext is nonce plus ciphertext under one configured key (`api/internal/identity/crypto.go:66`–`:94`). Finance values use the same unversioned envelope shape with their separate key (`api/internal/money/store.go:129`–`:161`). No key-version column/envelope or dual-read key ring is present. Authentication HMAC indexes, OTP material, CSRF and booking signatures also depend on `AUTH_KEY_B64` (`api/internal/identity/crypto.go:60`, `:144`). Replacing that variable is not a rotation and can make phones unreadable and lookups inconsistent.

Retain current keys and encrypted backups. Implement a versioned envelope and staged migration, including blind-index compatibility and rollback, before retiring any key. Gateway access/refresh-token renewal already exists (`api/internal/money/credentials.go:17`); that is distinct from rotating the key encrypting those tokens. See B06.

### F06 — Internal ledger reporting does not establish external custody reconciliation

**Priority:** P1 financial operations gate before production money. **Evidence:** verified scope limit plus live gate.

`money report` checks account totals, derived balance mismatch, stale pending operations, credential attention and stale SMS (`api/internal/money/operator.go:15`). It does not import a merchant/bank statement, compare external settlement cash with internal liabilities, or persist a reconciliation run/difference lifecycle. A zero journal sum proves an internal accounting invariant; it does not prove the gateway/bank actually holds the expected funds.

The report also excludes long-lived `accepted` SMS recipients from `stale_sms` (`:30`), has no stale-KYC/dead-job signal, and has a capped unpaginated operations list (`:44`). Add explicit coverage instead of labelling the existing report a complete reconciliation system. Controlled live merchant tests remain mandatory. See B07 and B08.

### F07 — Workers share API lifecycle and database pool; scale is unproven

**Priority:** P1 production operability; throughput tuning follows measured demand. **Evidence:** verified topology; starvation severity requires load/failure tests.

API startup launches money, campaign and hold workers as goroutines (`api/main.go:86`–`:92`); there is no worker-only command. Shutdown waits for HTTP but does not explicitly join/drain workers before pool close (`:114`–`:117`). Money and SMS workers process batches sequentially (`api/internal/money/worker.go:74`–`:94`, `api/internal/campaign/store.go:357`–`:375`). The money selection has `UNION ALL ... LIMIT 20` without ordering or per-kind quotas, so sustained payment load needs a fairness test against outgoing/KYC work.

Money and campaign `Process` reserve a connection for a session advisory lock while their inner operations use the same pool (`api/internal/money/worker.go:16`–`:35`, `api/internal/campaign/store.go:266`–`:289`). Credential lookup reserves another (`api/internal/money/credentials.go:19`). The pool configuration accepts a maximum of one (`api/performance_config.go:27`), which can make the money worker wait for the only connection it already holds. Validate a safe capacity/configuration and reserve worker connections. Do not use PgBouncer transaction pooling for these session-lock paths. See B09.

### F08 — Redis readiness can remove a functional degraded application

**Priority:** P1 availability design gate. **Evidence:** verified behavior; load-balancer outcome depends on deployment.

Cache failure falls back to PostgreSQL (`api/internal/readcache/cache.go:35`–`:51`), while readiness fails when Redis ping fails (`api/main.go:72`–`:79`). A load balancer that routes only to ready instances can therefore remove all application replicas during a Redis outage. Decide explicitly whether Redis is mandatory for serving; the current readcache is not a correctness authority. Test the chosen degraded mode and alert separately. See B10.

### F09 — Audit and data-lifecycle coverage is incomplete

**Priority:** P1 security/support gate; retention values require a product/operations decision. **Evidence:** verified missing controls.

Append-only `audit_entries` exists, but current production inserts are money reconciliation/credential reset and job replay (`api/internal/money/operator.go:78`, `api/internal/money/credentials.go:101`, `api/internal/postgres/jobs.go:104`). Authentication success/failure categories, refresh reuse/revocation, KYC actions and sensitive support reads lack durable event coverage. Ordinary request logs omit route templates and error codes, leaving incident diagnosis weak (`api/internal/httpapi/http.go:134`–`:140`). The default slog handler is not replaced with a JSON handler in `api/main.go`.

No bounded retention job is present for expired OTP challenges, refresh tokens/sessions, completed jobs, idempotency responses, notifications or profile views. Unattached media cleanup only runs on the next upload (`api/internal/media/store.go:107`); expired stories remain referenced. There is no customer export/deletion support workflow. Financial evidence, opt-out suppression and legal holds need explicit preservation rules; never apply a blanket delete to ledger/audit history or idempotency records that still protect unresolved operations. See B11 and B12.

### F10 — Financial history truncates and partial payout detail is hidden

**Priority:** P1 operational usability for v1.0. **Evidence:** verified contract limit.

Wallet responses return only the latest 100 transfers, 50 payments and 100 outgoing operations with no cursors (`api/internal/money/store.go:186`, `:202`, `:218`). Customer booking history is limited to 100 (`api/internal/money/payments.go:417`), campaign history to 100 and audience to 1,000 (`api/internal/campaign/store.go:68`, `:87`). These limits are bounded, but older records become inaccessible through the current list APIs.

Outgoing records persist `settled_rial`/`returned_rial` in migration 016 and `outgoing.go:300`, while the wallet query/DTO exposes only requested amount/state (`api/internal/money/store.go:218`). A `partial` payout should show requested, paid and returned portions plus a stable reference; otherwise users cannot reconcile it with their bank. See B13.

### F11 — Public reads and media need measured abuse/capacity limits

**Priority:** P1 scale/abuse gate for a public marketing launch. **Evidence:** verified uneven controls; no demonstrated denial of service.

Username availability/quote endpoints apply the database-backed public rate limiter (`api/internal/httpapi/booking.go:32`), but legacy public business/discovery, view writes and public media/content routes do not use that limiter (`api/internal/httpapi/shop.go:174`, `:187`; `api/internal/httpapi/media.go:120`). The global in-flight budget limits concurrency, not sustained per-client traffic. View cookies are caller-controlled and disposable, so profile-view counts are approximate and can be inflated; they are not reliable conversion or unique-person counts.

Media is stored and served from PostgreSQL as up to 5 MiB normalized bytes with no reusable public-image caching (`api/internal/media/image.go:10`; `api/internal/httpapi/media.go:48`). This is a valid capped pilot design, not evidence of unlimited media scale. Size a deployment using measured concurrent uploads/public reads and backup growth. Keep object-store migration conditional on evidence. See B14.

### F12 — Tests are broad at domain level but do not prove every integrated production flow

**Priority:** P1 release evidence gate. **Evidence:** verified test scope.

Real-PostgreSQL fixtures skip when `TEST_DATABASE_URL` is absent (`api/internal/money/store_test.go:83`, `api/internal/shop/store_test.go:22`, `api/internal/identity/service_test.go:28`). Money HTTP tests check denied realm/Origin boundaries with a nil DB and wrong-realm cookie, not successful real-wallet journeys (`api/money_http_test.go:17`). Fixture gateway tests cannot establish the live merchant's enabled capabilities, refund units, actual receipt, fee behavior, KYC/payout settlement, or token renewal after long inactivity.

Missing integrated acceptance should include funded cancellation visible in provider history, payment recovery after API restart, paid-SMS emergency stop, partial payout detail, customer notification delivery, auth expiry during payment return, and privacy across reload/reconnect. See B15 and B16.

## Ordered implementation tickets

Use one reviewable ticket per model session. Every ticket begins by rereading its evidence and current files; line numbers may move. Keep application changes, contract updates and focused tests in the same change. Do not edit applied migrations 001–016. Schema changes use new numbered migrations and the existing checksum runner.

### B01 — Restore funded cancellation visibility and recovery

**Depends on:** approved v1.0 booking-state/display contract. **Skill/effort:** backend + frontend integration, medium; independent review.

1. Add a PostgreSQL regression that creates a real wallet-funded appointment, cancels it, then reads provider Home and daily calendar. Include customer and provider cancellations, zero-deposit cancellation, and expired unconfirmed holds.
2. Specify historical visibility separately from capacity. Confirmed-then-cancelled bookings remain inspectable; expired never-confirmed holds do not inflate cancellation counts.
3. Repair the daily read/count predicates or introduce the minimal durable state needed to distinguish those cases. Add an owned appointment-detail read if the cancellation notification cannot resolve through the active grid. Do not expose private details in public range responses.
4. Verify wallet/lot restoration is unchanged and the cancelled slot is bookable again. Verify the notification link opens the cancelled record.

**Acceptance:** one visible cancellation and one financial release; no ghost occupancy; own-record access only; regression fails before and passes after the repair.

**Checks:** `go test -p 1 ./internal/shop ./internal/money -count=1`; focused exported-browser cancellation/deep-link scenario.

### B02 — Separate campaign send suspension from delivery recovery

**Depends on:** existing campaign semantics; B08 for monitoring integration. **Skill/effort:** backend state-machine work, high review.

1. Add tests for queued, submitting, accepted and review rows when new campaign sales/sends are disabled.
2. Introduce explicit controls for new purchases/commands, new message dispatch, and recovery of already submitted messages. Construct the sender when recovery needs credentials, even when new sends are prohibited.
3. Decide queued-message policy: pause until explicitly resumed, or audited cancellation that restores reserved credits exactly once. Do not silently send while paused.
4. Continue status inquiry without resend for submitted/accepted recipients. Add a safe audited operator path for evidence-based review; do not invent delivered/paid outcomes or restore charged accepted messages automatically.

**Acceptance:** emergency stop prevents a new SMS send; accepted/unknown sends settle; credits remain consistent; restart and duplicate reconciliation cannot double charge/restore.

**Checks:** `go test -p 1 ./internal/campaign ./internal/money -count=1`; adapter contract tests with all terminal/unknown outcomes; controlled live gate in B16.

### B03 — Complete transactional booking notifications

**Depends on:** B01, approved channel/template/retention policy, B09 durable worker lifecycle. **Skill/effort:** vertical slice split into inbox, delivery, reminders; high review of external sends.

1. Add customer inbox records and durable delivery jobs in the same transaction as confirmation/change/cancel/settlement events. Preserve provider inbox behavior.
2. Add one production transport at a time. Start with required transactional SMS templates; FCM is optional until its payload/data-location and device delivery acceptance are approved. Registration alone must not imply delivery support.
3. Schedule reminders with stable dedupe keys. At dispatch, re-read current appointment state/time and recipient eligibility so cancelled or moved bookings do not receive stale reminders.
4. Persist attempts, external correlation and terminal/unknown state; add inquiry/recovery where supported. Explicitly separate promotional consent and service notifications.
5. Provide user-visible delivery-independent booking receipts and safe links; notification failure does not roll back a confirmed booking.

**Acceptance:** confirmation once, reschedule/cancel reflected correctly, reminder suppressed/rescheduled correctly, logout-revoked device not used, no private data in push preview or analytics, no duplicate send after crash.

**Checks:** new notification domain/worker tests plus `go test -p 1 ./internal/shop ./internal/jobs ./internal/httpapi -count=1`; manual handset/background acceptance in B16.

### B04 — Complete the tenant/realm endpoint test matrix

**Depends on:** current implemented route inventory. **Skill/effort:** test implementation, medium; security review.

1. Enumerate every private read/write endpoint and store operation with actor, owner, expected denial and mutation risk.
2. Create two providers/businesses and two customers with real fixture sessions. Exercise valid-own, other-owner, other-realm, anonymous, revoked session, stale CSRF and guessed resource ID cases.
3. Cover business/media/calendar/client/notifications/payment/refund/KYC/payout/campaign/read-cache operations and all new B01/B13 detail endpoints. Verify denied requests make no writes and reveal no private values.
4. Add a CI guard so a new endpoint cannot silently omit an authorization test entry.

**Acceptance:** all implemented private paths accounted for; no false assurance from only a wrong-cookie-name test.

**Checks:** PostgreSQL-enabled `go test -p 1 ./... -count=1`; repeat concurrency tests with `-race` on an isolated database.

### B05 — Add least-privileged roles and a database tenant backstop

RLS implementation below is conditional on the V1-26 isolation ADR. The master task may instead record a bounded, reviewed application-isolation decision with explicit controls and a review trigger; role separation alone is never row isolation. Do not silently expand this evidence grouping into an approved RLS migration.

**Depends on:** B04, concise isolation ADR covering public reads/background work/money. **Skill/effort:** security/database expert review; split migrations from store conversion.

1. Separate migration-owner, HTTP runtime, worker and read-only reporting access with least necessary privileges. Verify HTTP connections are neither owner/superuser nor `BYPASSRLS`.
2. Add transaction-local realm/principal/tenant setup, then convert scoped repositories in bounded slices. Explicitly name the small number of authorized platform/public operations.
3. Add additive RLS policies and `FORCE ROW LEVEL SECURITY` where appropriate. Account for triggers, customer bookings spanning businesses, finance and worker operations; do not turn on incomplete policies over production traffic.
4. Test raw SQL denial, public visibility, transaction rollback, and pooled connection reuse across two principals. Test worker locks with the production connection mode.

**Acceptance:** both handler checks and database-role tests deny cross-owner access; scoped context cannot persist into the next pooled transaction; no disabled isolation flag.

**Checks:** isolated PostgreSQL role/RLS suite and the complete B04 suite, then migration rehearsal against a representative restored database.

### B06 — Version protected data and rehearse key rotation

**Depends on:** B05 role boundaries, approved key storage/backup design. **Skill/effort:** security expert review; no unattended low-reasoning implementation.

1. Specify a versioned ciphertext envelope and separate purpose-derived keys/key IDs; preserve backward reads of existing ciphertext.
2. Add active-write/old-read key-ring support for auth contacts and finance values. Define dual-index lookup/reindexing for phone/contact HMAC changes and expiry of old OTP/signature/session material.
3. Implement a resumable, audited bounded re-encryption/reindexing command with progress checks, interruption safety and integrity verification.
4. Rehearse backup restore with old and new versions, interrupted migration, rolling deployment and rollback. Retire an old key only after no dependent rows/material remain.

**Acceptance:** every existing protected value remains readable through rolling migration/restart; no duplicate principal/contact; no key or raw PII in logs/output.

**Checks:** crypto/version migration tests, authentication/booking/finance suites, isolated rotation-and-restore drill.

### B07 — Persist daily external reconciliation and custody evidence

**Depends on:** documented merchant statement schema/capabilities and B05 operator role for implementation; B16 supplies the live sample for certification only. Use fixture statements to implement first; do not make B07/B16 a circular coding dependency. **Skill/effort:** accounting/security expert review.

1. Define gross capture, gateway/bank fee, merchant settlement, customer available/held funds, provider earnings and outgoing reservations precisely under `free-wallet-v1`.
2. Add immutable import evidence/checksum, reconciliation runs and differences keyed by stable vendor references. Imports must be idempotent and reject unit/amount/reference ambiguities.
3. Compare internal transfers/source lots/outgoing allocations with merchant/bank evidence. Detect missing, duplicate, amount-mismatched and stale items; assign an owner and resolution evidence.
4. Keep existing `money report` as an internal invariant report. Add separate reconciliation status and freeze-new-payout action for a custody discrepancy; queries/recovery continue.

**Acceptance:** a clean sample reconciles; seeded mismatches fail the gate; a resolved difference retains prior evidence; no operator command marks a payment paid or edits a balance.

**Checks:** deterministic statement fixture tests, ledger/source-lot invariant suite, manual comparison with controlled real statements.

### B08 — Extend safe operator commands and actionable health signals

**Depends on:** B02/B03 job states, B07 reconciliation model. **Skill/effort:** backend/operations, medium; review any recovery command.

1. Add bounded list/detail commands for pending/review money, stale KYC, pending/accepted SMS, expired leases/dead jobs and reconciliation differences.
2. Expose the existing audited `postgres.Replay` use case through a restricted CLI with actor/reason/request ID; never expose a generic SQL editor or public repair route.
3. Emit non-PII counts/oldest-age/last-success for every worker class and vendor adapter. Include accepted SMS without terminal receipts and review rows.
4. Write one runbook per alert, distinguishing inquiry, credential reset, audited replay and vendor escalation. Long-pending outcomes stay unknown; they do not become failed merely to clear an alert.

**Acceptance:** dead/stale fixtures produce the expected nonzero check and usable identifiers; successful recovery changes only the existing operation; repeated replay remains idempotent.

**Checks:** CLI/report tests and `go test -p 1 ./internal/postgres ./internal/money ./internal/campaign -count=1`.

### B09 — Give workers bounded capacity, fairness and graceful shutdown

**Depends on:** B02 state controls, deployment capacity envelope. **Skill/effort:** backend concurrency, high review.

1. Add explicit `serve`/`worker` role selection while preserving current default command compatibility, or retain one process with independently bounded pools/concurrency if measured pilot demand justifies it. Prefer one binary/repository.
2. Reserve HTTP and worker database capacity; reject impossible pool sizes. Keep session-lock connections direct/session-affine. Bound vendor calls, retries, poll backoff and per-kind concurrency.
3. Select pending finance work by next-attempt/age with fairness across payment, outgoing and KYC. Add jitter and per-adapter budgets without starving time-sensitive expiry.
4. Stop claiming on shutdown, cancel/drain bounded in-flight work, release locks, then close pools. Persist unresolved outcomes before external calls as required by each adapter.

**Acceptance:** DB pool limits cannot self-deadlock a worker; repeated process death does not duplicate external effects; sustained payments do not starve outgoing/KYC; queue age stays within the measured capacity target.

**Checks:** concurrency/shutdown/fairness tests, two-worker crash/restart test, mixed-load test with slow/erroring vendor fixtures.

### B10 — Define readiness and degraded-cache behavior

**Depends on:** deployment load-balancer policy and B09 budgets. **Skill/effort:** backend/operations, small.

1. Separate liveness, required Postgres/schema readiness and optional Redis/vendor degradation according to the deployment contract.
2. Keep new money operations fail-closed when their required adapter is unavailable; allow safe zero-deposit/manual workflows when their dependencies work.
3. Alert on cache failure without creating a full traffic blackout if fallback has been load-tested. Bound fallback traffic so PostgreSQL is not overwhelmed.

**Acceptance:** Redis loss produces the approved degraded behavior, Postgres loss blocks correctness-critical work, and readiness does not claim healthy schema before migrations pass.

**Checks:** readiness tests plus dependency-loss staging drill with traffic and queue monitoring.

### B11 — Add privacy-safe security audit and useful structured telemetry

**Depends on:** approved event schema; B05 reporting role. **Skill/effort:** backend/observability, medium.

1. Add append-only events for auth outcome category, session revocation/reuse, KYC submission/result, sensitive operator reads/recovery and money state transitions. Use opaque IDs; never raw phone/OTP/token/IBAN/national code.
2. Initialize production JSON logging and record normalized route template, fixed error code, status, duration and request ID. Never use raw URL/query/resource IDs as metrics labels.
3. Propagate request/operation correlation into durable work and audits; emit non-sampled money/error signals and bounded-cardinality metrics.
4. Add redaction tests including vendor URL/API-key errors, panic paths, malformed payloads and callback query strings.

**Acceptance:** an incident can be traced from request to persisted operation to worker result without exposing customer secrets; log/metric volume remains bounded.

**Checks:** handler/audit/redaction tests and structured-log sample validation.

### B12 — Implement data retention and customer support lifecycle

**Depends on:** approved retention matrix and financial/legal-hold policy; B05/B06. **Skill/effort:** backend/privacy review.

1. Inventory each table's purpose, owner, sensitivity, retention and exception. Define measured retention periods; do not copy arbitrary legal durations from a different jurisdiction.
2. Add bounded purge/anonymization jobs for expired auth material, old completed jobs, unnecessary notification/view data and orphan media. Preserve unresolved commands/operations, opt-out suppression and required financial/audit evidence.
3. Add restricted export/deletion-request commands with identity verification, audit and a dry-run summary. Clarify what cannot yet be deleted and why in customer-facing support copy.
4. Test that maintenance cannot remove a live hold, refresh family, queued send, unresolved refund/payout, or original-source refund allocation.

**Acceptance:** repeatable lifecycle reports, no unbounded accidental retention, no broken recovery/idempotency after cleanup, and no raw PII in dry-run output.

**Checks:** lifecycle boundary tests, maintenance interruption/restart tests, backup-retention and restore drill review.

### B13 — Make history complete and payouts explainable

**Depends on:** stable API schemas and frontend integration. **Skill/effort:** backend/frontend, medium.

1. Add keyset cursors to money entries/payments/outgoing, customer bookings, campaign history and audience. Preserve current bounded page defaults.
2. Add owned detail reads where users need receipts/recovery beyond the first page. Cursor filters must stay actor/realm scoped.
3. Expose requested, settled and returned amounts plus stable public references for partial outgoing operations, using integer-Rial strings.
4. Make frontend history load older pages and render partial/unknown/pending/failed distinctly; provide receipt/support navigation.

**Acceptance:** records beyond all existing caps remain accessible to their owner; concurrent inserts do not duplicate/skip a cursor page; a partial payout exactly explains money paid and returned.

**Checks:** cursor/isolation/partial-payout contract tests, generated contract check, focused browser history/receipt tests.

### B14 — Bound public acquisition traffic and media costs

**Depends on:** marketing traffic forecast, B11 metrics, B09/B10 budgets. **Skill/effort:** backend/performance, medium.

1. Inventory every anonymous read/write path, normalize proxy-derived client identity and apply appropriate rate/concurrency/body limits. Prioritize booking/payment work over profile-view writes and media.
2. Define profile views as approximate visits, then keep conversion tracking separate with a minimal privacy-safe server event schema. Add dedupe/abuse controls and retention for view writes.
3. Benchmark public media with realistic images and concurrent uploads. Add thumbnails/variants and an approved cache strategy that preserves unpublish/archive expiry behavior if measurements justify them.
4. Set storage/backup cost and latency thresholds that trigger object-store migration; do not add another authority or public bucket prematurely.

**Acceptance:** public traffic cannot exhaust worker/booking budgets; private media remains inaccessible; large uploads stay within memory limits; analytics is not presented as identified-user truth.

**Checks:** rate-limit/proxy/media tests, mixed browsing/upload/booking load, publication-revocation cache checks.

### B15 — Require integrated database and contract acceptance in CI

**Depends on:** B01–B14 owning slices as they land. **Skill/effort:** QA/backend, medium.

1. Run tests against disposable, isolated PostgreSQL with all migrations; fail the database job if required tests skip. Preserve a separate fast unit-test job.
2. Add successful HTTP-level journeys with real sessions and fixture vendor adapters: publish → quote → hold → fund → confirm → cancel/rebook; completion → cash or explicit online remainder → withdrawal; SMS buy → send → unsubscribe.
3. Exercise duplicate requests, process interruption, late callback, unknown timeout, expired/reused auth, two tenants, and exactly-once journal/credit effects.
4. Capture command, source SHA, fixture versions, pass/fail/skipped counts and evidence paths in each ticket. Keep production/vendor validation a separate gate.

**Acceptance:** source-level findings have executable regressions; no claimed full backend pass when DB suites skipped; migration hashes unchanged; API types/spec match handlers.

### B16 — Complete live vendor and end-to-end release acceptance

**Depends on:** approved restricted staging deployment, B01–B15 gates relevant to enabled features, named operator and spend limits. **Skill/effort:** human-operated live verification with engineering support.

1. Reconfirm the current vendor APIs/capabilities from official documentation and the actual merchant account; record versions and confirmation date. Existing fixtures are not evidence of current merchant enablement.
2. Receive OTP on controlled real phones, exercise expiry/cooldown/error behavior, and verify public HTTPS/cookies/proxy IP attribution.
3. Execute a small approved capture, partial original-source refund, KYC/IBAN match, payout including terminal inquiry, and statement reconciliation. Confirm refund denomination, merchant-paid fees, stable reference lookup and credential expiry/renewal behavior.
4. Execute an opted-in promotional send, actual handset delivery, recipient unsubscribe and subsequent suppression; test emergency stop and recovery. Verify booking messages and reminders separately.
5. Rehearse callback/session loss, provider/worker restart, vendor timeout, Redis outage, database restore and exact-artifact rollback. Keep evidence redacted.

**Acceptance:** every enabled production feature has dated live evidence and an operator runbook. Unverified adapters remain disabled with truthful UI; enabling them is a deliberate release step, not a side effect of a code deployment.

## Verification commands and evidence rules

Run from `api/`, using a disposable database provisioned by the deployment/test owner. Do not point `TEST_DATABASE_URL` at development or production data; migration tests mutate their target. Do not start frontend/backend app processes automatically: the user owns foreground app processes in this workspace.

```sh
# Fast checks; explicitly exclude inherited database config. Not full acceptance.
TEST_DATABASE_URL= go test -p 1 ./...
go vet ./...

# Full isolated database acceptance after TEST_DATABASE_URL is set securely.
# Fail the CI job if expected database tests are absent/skipped in JSON output.
go test -p 1 ./... -count=1 -json
go test -p 1 -race ./... -count=1

# Useful focused gates as the corresponding ticket changes land.
go test -p 1 ./internal/identity ./internal/postgres -count=1
go test -p 1 ./internal/shop ./internal/money -count=1
go test -p 1 ./internal/campaign ./internal/media ./internal/httpapi -count=1
```

HTTP tests use `httptest` and do not require starting the user-facing app. Browser tests that use production export interception can also run without app startup; use the repository's documented export-only configuration. Full real-browser-to-live-API staging acceptance is still required separately and is performed with operator-started services.

Each ticket handoff must record: source SHA; input files read; exact files changed; schema/contract delta; command and result; skipped checks; outstanding vendor/human gate; recovery/rollback implications; next ticket. Never mark a live gate passed from a mocked response, a generated screenshot, an internally balanced journal, or a successful compile.
