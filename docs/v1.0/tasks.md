# Ordered implementation cards

The ledger is [state.json](state.json). All cards start pending; audit findings are not fixes. `S/M/L` describe planning size, not guaranteed duration. Split L cards into reviewed subcards before coding. `H` means independent review of security, money, concurrency or production recovery; other cards use normal diff review. Test profiles `Q0–Q6` are defined in [verification.md](verification.md).

Every card must leave source, contract, recovery behavior, focused tests, documentation and evidence consistent. Paths below are starting points, not permission for a rewrite. New files/endpoints are marked **new**. Full gate Q5 is required for each release candidate, not after every CSS change. An external gate can block public activation while independent coding continues.

## Phase A — baseline and policy

### V1-01 — Consolidate the v1.0 contract [S]

- Depends: none. Read `docs/free-wallet-sms.md`, `.agent/*`, this package, `plan.md`, `proposal.md`, `docs/mvp-readiness.md`, `.claude/product-marketing-context.md`.
- Change: make the current free-wallet policy and supported personas discoverable from README/context; label historical claims and update the marketing context. Record decisions for rescheduling, attendance correction, retention, disputes and launch cohort. Preserve historical transaction snapshots.
- Accept: a fresh clone's agent can determine current scope without parent workspace files; no active document prescribes retired commission/penalties; external inputs have owners. Do not change commercial policy through cleanup.
- Verify: Q0; cross-check 78-operation baseline against current `api/openapi.json`; link review. Unlocks all other cards.

### V1-02 — Reproducible dependency and CI baseline [M, H review for risk exceptions]

- Depends: 01. Files: `web/package.json`, `web/yarn.lock`, `api/go.mod`, `api/go.sum`, `Dockerfile`, `.github/workflows/mvp.yml`, verifier scripts.
- Change: rerun registry/advisory checks, patch supported affected dependencies using official advisories, assess Go/container dependencies, pin toolchain/build inputs. The 2026-10-17 audit still reports 13 findings; static export narrows some runtime reachability but does not clear build/dev risk. Reproduce the current `/provider/profile/` gzip budget overrun (66 bytes beyond budget+tolerance), diagnose the built dependency/chunk contribution and restore the existing ceiling without a blind budget increase.
- Accept: immutable installs, Q1/Q2/Q3 and fresh full CI evidence; critical/high findings fixed or individually reviewed with reachability, owner, expiry and explicit release decision. No blanket audit suppression, loose overrides or weakened budgets. Record pinned versions and image digest; no assumed “latest is safe.”
- Verify: Q1–Q3; Q5 at integration. Browser install/registry failures remain environmental failures, not passes.

## Phase B — correctness and production foundation

### V1-03 — Preserve paid cancellations in provider history [S, H]

- Depends: 01. Files: `api/internal/shop/home.go`, `store.go`, `calendar.go`, notifications and tests; provider calendar/home UI as needed. Audit: migration 012 changes payment state to `refunded`, but Home/day queries exclude it.
- Change: correct lifecycle visibility, separate occupancy queries from history, provide an owner-scoped appointment detail read **if needed** for cancellation deep links. Never put cancelled appointments back in occupancy.
- Accept: wallet-funded cancel restores exactly the reserved funds, increases the correct cancelled count, leaves a readable notice/detail, frees the slot and remains absent from busy spans. Zero-deposit/manual/mock history unchanged; wrong owner gets no data.
- Verify: Q2 targeted shop/money/HTTP tests and Q3 cancellation notice UI; reproduce before patching.

### V1-04 — Separate campaign admission from recovery [M, H]

- Depends: 01. Files: `api/auth_config.go`, `internal/campaign/store.go`, `sender.go`, tests, money report and config docs.
- Change: disabling new campaigns must stop draft send/credit purchase as specified while already accepted/submitting operations can still inquire/reconcile with retained credentials. Define behavior for queued-but-unsent recipients; default pause them without automatic acceptance or blind resend.
- Accept: toggling off during send loses no reserved credits or vendor evidence; accepted/review states remain inspectable; unsubscribe rechecked before a permitted send; stale accepted SMS appears in monitoring. Unknown sends reuse original lookup identity, never a new send ID.
- Verify: Q2 flag transitions, timeout/crash/restart, consent revocation and late delivery; Q3 disabled-state UI.

### V1-05 — Bound financial/background work and graceful drain [L, H]

- Depends: 01. Files: `api/performance_config.go`, `main.go`, `internal/money/{worker,credentials,outgoing,payments}.go`, campaign/jobs workers.
- Change: first specify connection ownership and worker concurrency/fairness. Eliminate nested-pool starvation when session advisory locks hold connections; reject invalid small pools or use bounded dedicated pools. Preserve session lock lifetime. Drain/wait for worker shutdown with bounded deadlines and durable unknown outcomes. Add an audited financial **submission freeze** separate from admission switches; it blocks not-yet-submitted payouts/refunds while allowing inquiry of already submitted work.
- Accept: small-pool configuration fails clearly or runs without self-deadlock; two instances and token renewal cannot duplicate external work; kill during submission/verification leaves recoverable states; shutdown releases resources. Freeze vs queued submission is race-tested and its exact cutoff documented; already accepted transfers cannot be undone by a flag. No transaction-mode pooler under session locks.
- Verify: Q2 real PostgreSQL concurrent workers, saturation, process interruption; Q6 resource budget. Split pool design, implementation and crash tests into subcards.

#### V1-05 subcards — same parent acceptance gate

- **V1-05-a** (depends 01): reviewed [connection/drain/freeze contract](worker-safety.md).
  Verify source ownership/peak connection proof, cutoff and explicit failure tests by Q0/review.
- **V1-05-b** (depends 05-a): bounded shared work guard, small-pool validation,
  fair selection and bounded shutdown barrier; Q2 saturation/lifecycle tests.
  Split before production edits: **05-b1** (depends 05-a) owns guard/pool limits,
  deadlines and fair picks; **05-b2** (depends 05-b1) owns worker lifecycle/drain,
  listener-error cleanup and stop grace. Parent 05-b needs both verified.
- **V1-05-c** (depends 05-b): additive durable audited freeze, inquiry preserved,
  real PostgreSQL race and test-helper process interruption evidence. Operator
  identity/permission gates still join V1-22/26 before live use.
- **V1-05-d** (depends 05-b, 05-c, 35): measured two-instance resource/failure proof.

V1-35 consumes verified 05-b/c so it can produce the parent Q6 evidence without
requiring that same evidence first. Parent 05 stays unverified until all subcards
pass; all other cards requiring 05 still require its full acceptance.

#### V1-05-c further split — same freeze/interruption gate

- **V1-05-c1** (depends 05-b): additive018 durable singleton freeze/version,
  exact replayable audited CLI change, conditional outgoing authorization under
  the same row lock, and fair inquiry selection while frozen/unavailable. Real
  PostgreSQL race/missing-control/audit-failure/replay/conservation tests and
  independent finance review. Actor labels do not authenticate CLI access;
  production operator authorization remains26/22. No live submissions.
- **V1-05-c2** (depends 05-c1): test subprocess death before/after authorization,
  around remote acceptance/local persistence and during payment/credential
  verification/rotation. Restart inquires original identities, retains uncertain
  reservations, avoids blind re-submission/renewal and reclaims session locks.
  Real isolated PostgreSQL plus parent-controlled fake vendors; no app servers.

Parent05-c retains every worker-safety.md interruption gate and remains
unverified until both slices pass.05-d/35 still require the full05-c.

##### V1-05-c2 bounded process-death slices — full parent gate retained

- **05-c2a** (depends05-c1): actual SIGKILL of short-lived outgoing test workers
  before authorization, after authorization/before vendor HTTP, and after remote
  acceptance/before local persistence, for refund and payout. Parent-controlled
  fake vendor; pool2; reclaim original operation lock; frozen/resumed restart
  inquires original identity, preserves uncertain reservations, and settles/source
  returns exactly once. Owned new outgoing process-death test file only. Q2 and
  independent finance review; no normal app servers or live vendor calls.
- **05-c2b** (depends05-c2a): payment verification/capture process death around
  one-shot remote acceptance; original inquiry recovery, exactly-once capture,
  lot/fee and booking-expiry boundaries, operation-lock reclamation. Q2/review.
- **05-c2c** (depends05-c2a): credential renewal death after rotating=true and after
  remote acceptance/before encrypted persistence; credential-lock reclamation,
  no blind renewal/stale reseed, audited reset recovery. Q2/review.

Parent05-c2/05-c/05 remain unverified until all slices and original gates pass.

### V1-06 — Define readiness and expose capacity controls [S/M]

- Depends: 01. Files: `api/main.go`, `performance_config.go`, readcache, `compose.yaml`, `.env.example`, HTTP budget tests.
- Change: explicitly distinguish process health, PostgreSQL/schema readiness, disposable-cache degradation and worker health. Recommended policy: cache failure falls back to bounded DB reads and reports degraded health, without dropping all API instances. Preserve availability admission limits.
- Accept: Redis outage behavior matches documented policy and does not allow overload; DB/schema failure removes readiness; `DB_POOL_MAX_CONNS`, `HTTP_MAX_REQUESTS`, `HTTP_MAX_STREAMS` pass through deployment configuration with valid limits. No secrets in health output.
- Verify: Q2 dependency failure/admission tests; Q4 actual deployment config check; Q6 cache-loss load.

#### V1-06 subcards — same parent acceptance gate

- **V1-06-a** (depends 01): component readiness policy, worker lifecycle diagnostics,
  bounded cache fallback/admission checks and deployment capacity pass-through.
  Verify Q0/Q1 focused checks and Q2 actual PostgreSQL/schema failure tests.
- **V1-06-b** (depends 06-a, 07): operator runs actual staged dependency outages
  and inspects the deployed capacity configuration; record Q4 image/config/operator.
  Rendered Compose and injected dependency fakes do not close this gate.
- **V1-06-c** (depends 06-a, 35): execute Q6 cache-loss workload with topology,
  dataset and bounded-overload evidence. Defaults are not capacity proof.

V1-07, V1-08 and V1-35 consume verified **06-a**, so building staging, monitoring
and the workload does not require their own future acceptance evidence. Parent
06 stays unverified until all three subcards pass; release 37/39 still require it.

### V1-07 — Secure staging and production runtime [L, H]

- Depends: 02, 06-a. Files: Compose/Docker/env examples, `web/deploy/`, **new** host/DB provisioning assets under `deploy/`.
- Change: concrete host/domain/TLS configuration, precise trusted proxy, private data services, runtime/migration/read-only DB roles, pinned image user and minimal privileges, isolated staging credentials/data. Runtime must not use the bootstrap database superuser. Bound container logs/resources and secret file permissions.
- Accept: public origin serves the same Go/API/export deployment; cookies/CSRF/CSP/referrer/upload/SSE checked; spoofed forwarded IP cannot bypass rate limits; migrations work with the migration role and runtime cannot create/drop schema. TLS renewal and secret/key escrow documented. Preserve required btree_gist provisioning.
- Verify: Q2 authorization/config; Q4 HTTPS smoke and proxy tests. Human supplies domain/host/secrets; agent prepares all reviewable files first.

### V1-08 — Useful, private observability and alerts [M]

- Depends: 06-a. Files: HTTP middleware, worker/operator logging, proxy config; **new** `deploy/monitoring/` and alert rules.
- Change: structured route-template/status/latency/request-ID logs, bounded metrics, request/DB pool/worker/inquiry/SMS/backup dashboards, alert routing. Never log raw callback URL, tokens, phones, campaign message or request bodies; proxy logs use safe paths. Keep `/metrics` private if introduced.
- Accept: deliberately break a staging dependency/job/backup and receive one actionable alert with runbook link; request ID correlates UI and server without PII. Track failed auth/OTP abuse, unknown money age, stale accepted SMS, credential attention, dead work, certificate/disk/WAL age. No IDs as metric labels.
- Verify: Q1/Q2 redaction/metric tests, Q4 alert drill. Initial thresholds are in runbook and must be tuned from evidence.

#### V1-08 subcards — same parent acceptance gate

- **V1-08-a** (depends 06-a): structured request completion logs add the matched
  route template, bounded method and response status/code to existing server
  request-ID/latency correlation. Test actual multiplexed dynamic/unmatched,
  redirect, CSRF, panic and stream paths against query/header/body/PII leakage.
  Q1 focused race tests and independent review. No public metrics endpoint.
- **V1-08-b** (depends 08-a): private bounded metrics, DB pool/worker/inquiry/SMS/
  credential/backup dashboards and actionable alert configuration with runbook
  links. Include admission failures in correlation/metrics, bounded labels and
  safe proxy logging. Q1/Q2 redaction and failure tests; delivery remains 08-c.
- **V1-08-c** (depends 08-b, 07): deliberately fail actual staged dependency,
  job and backup and receive one actionable alert; prove private metrics access
  and safe proxy logs on the chosen topology. Q4 operator evidence, named alert
  destination and observed results. No fabricated notification receipt.

The original monitoring targets and privacy requirements still apply to the
parent. Downstream tasks keep parent08 as their prerequisite.

### V1-09 — Immutable release and compatible rollback [M, H]

- Depends: 02, 07. Files: `scripts/release.sh`, Dockerfile, CI, proxy, **new** release manifest/deployment assets.
- Change: build once in CI, publish/pin digest, record version/schema compatibility, preflight secrets/backup, migrate once under lock, check ready/public smoke, persist chosen image. Implement explicit previous-image rollback for compatible schema. Support required public build-time push settings without placing private secrets in the frontend.
- Accept: failed image does not silently become the next boot image; operator can restore previous compatible release; old clients/chunk requests survive an overlapping deploy or receive safe recovery without lost commands. Additive migrations remain forward; no automatic destructive DB rollback. Current script is single-instance replacement, not zero downtime.
- Verify: Q4 deploy/fail/rollback rehearsal, Q3 old-open-tab/new-release scenario, Q2 mixed-version contracts as needed.

### V1-10 — Scheduled recovery with both keys and PITR [L, H]

- Depends: 07, 08. Files: `scripts/backup.sh`, **new** backup scheduler/archive/restore drill assets, runbook.
- Change: encrypted off-host custom dumps plus WAL/PITR or a verified managed equivalent; retention, checksum/freshness monitoring, secure independent auth/finance key recovery. Document off-host destination, credentials access and recovery owner. Measure media impact.
- Accept: restore to isolated infrastructure, verify schema/checksums, decrypt synthetic phone/KYC, validate money report/booking read and bring up the matching image with external sends disabled. Demonstrate proposed RPO ≤5m/RTO ≤60m before broad real-money launch. Daily dumps alone cannot pass.
- Verify: Q4 timed restore, WAL-gap/failed-upload alert, recovery report; never run fixtures or destructive restore on production.

## Phase C — close user journeys

### V1-11 — Full-database client search [M]

- Depends: 01. Files: `internal/shop/store.go`, `httpapi/shop.go`, OpenAPI, `web/components/provider/clients.tsx`, `provider/calendar.tsx` client picker, tests.
- Change: bounded, tenant-scoped normalized name/phone search with stable cursor pagination and appropriate indexes. Inspect encrypted phone representation: use exact normalized keyed phone lookup; do not silently store plaintext/substring indexes to satisfy fuzzy search. Define supported phone search honestly.
- Accept: a client beyond the first pages is found; Persian/Arabic digits and normalized name forms work; archived filter is explicit; rapid query changes cannot show stale rows; duplicates/cursor stability tested; cross-business results impossible.
- Verify: Q2 populated-table/query-plan tests; Q3 client search, clear/error/loading/no-result states; regenerate contract.

### V1-12 — Complete booking and financial histories [M]

- Depends: 01. Files: `internal/money/{store,payments}.go`, `httpapi/money.go`, OpenAPI, wallet/provider-money/booking UI.
- Change: replace silent fixed limits (100 bookings/transfers, 50 payments, 100 outgoing) with bounded stable cursors and filters. Keep totals server-derived and separate from paged rows. Expose requested, settled and returned integer-Rial amounts plus stable reference in owned outgoing detail/partial-payout UI. Reuse this approach for campaign history in 24.
- Accept: older records remain reachable under concurrent inserts; terminal/refunded/partial states render accurately; no duplicate/missing cursor boundary rows; loading-more failure preserves existing rows. Include owned booking detail recovery.
- Verify: Q2 >page-size real DB fixtures, ownership and stable order; Q3 pagination/recovery and account switch.

### V1-13 — Consistent mutation and money-read recovery [L]

- Depends: 01. Files: `account-panel.tsx`, `provider/use-command.ts`, `money/{shared,booking-funds,payment,campaigns,wallet}.tsx`, `booking/journey.tsx`, API client, corresponding handlers if needed.
- Change: split into read coordination, poll lifecycle and retained mutation subcards. Fix BookingFunds failed reads without perpetual loading and refresh money when receipt data changes without a status change. Key/reset data by realm+actor+resource so changing payment/receipt ID cannot retain a prior amount/gateway CTA. Stop terminal/hidden/offline pollers; add bounded backoff and in-flight deduplication. Retain exact logical commands on ambiguous account, payment, KYC and campaign mutations; reconcile or retry same key, not changed payload.
- Accept: a new settlement request is visible after refresh while status stays `completed`; payment A→B with slow/error response never shows A's actionable data; reads cannot overlap indefinitely. Lost response does not duplicate effect; editing/retrying cannot silently create a new operation; auth expiry preserves safe context; no secrets/private drafts enter localStorage. Retry buttons work, failed reads never display success/empty. Completed/cancelled/in-progress receipts have accurate state-specific copy.
- Verify: Q1 command/client tests; Q2 if server semantics change; Q3 lost-response, offline, expiry and stale-version cases.

#### V1-13 subcards — same parent acceptance gate

- **V1-13-a** (depends 01): BookingFunds failed reads end loading and offer retry;
  same-status receipt refresh re-reads settlement requests. Own booking-funds.tsx
  and focused browser fixtures; journey only if needed. Q1 and focused Q3.
- **V1-13-b** (depends 13-a): realm/actor/resource-keyed read resets, payment A→B
  slow/error and account-switch negative cases; truthful receipt state copy. Q1/Q3.
- **V1-13-c** (depends 13-b): stop terminal/hidden/offline polls, bounded backoff,
  dedupe/in-flight coordination and fresh resumption. Q1/Q3 with controlled clocks.
- **V1-13-d** (depends 13-c): retain exact logical commands across timeout/offline/
  auth/conflict and edited retries; Q1/Q3, plus Q2 if server semantics change.

No private drafts enter browser persistence. The original parent acceptance and
all downstream dependencies remain in force until all four subcards are verified.

##### V1-13-c bounded poll slices — full parent coordination gate retained

- **13-c1** (depends13-b): payment detail polls stop at paid/failed, pause while
  hidden/offline, abort obsolete reads, allow at most one active read and use
  bounded error backoff. Same-account reconnect revalidates through the realm
  gate; explicit retry remains available. Controlled-clock export Q3 plus Q1 and
  independent review; preserve mutation state/keys and performance ceilings.
- **13-c2** (depends13-c1): wallet/history polling has bounded backoff, in-flight
  coordination and hidden/offline cleanup with fresh validated resumption.
- **13-c3** (depends13-c2): campaign summary/detail polls coordinate single reads,
  stop terminal detail polling, and resume after visibility/network validation;
  controlled-clock tests cover draft/unknown-send state preservation.

Parent13-c/13 remain unverified until all three slices and original acceptance
pass.13-d still depends on full13-c. This split does not authorize command replay.

### V1-14 — Native Back/Forward and draft safety [M]

- Depends: 13. Files: `provider/use-leave-guard.ts`, dialogs/shell, booking journey and account/campaign editors.
- Change: specify URL/history behavior for route, booking step and modal before animations. Browser Back returns to the preceding meaningful state; dirty forms and uncertain commands are guarded using supported browser behavior. Reload resumes server-owned booking by nonsecret identifier after ownership checks; no OTP, quote secret or private draft in URL/history storage.
- Accept: back/forward/deep link/reload on Android and Safari; dismiss-dialog focus restored; cancellation does not trap history or require double Back; leaving unknown financial action retains a recovery route. Explicit discard stays possible.
- Verify: Q3 history/dirty/unknown cases, Q4 installed-device checks; no custom edge-swipe gesture that conflicts with OS navigation.

### V1-15 — Fresh OTP step-up for finance [M, H]

- Depends: 13, 26. Files: identity/auth service and contract, `httpapi/money.go`, login/session provider and money UI.
- Change: an explicit same-account, same-realm step-up OTP flow for bank/KYC/withdraw actions; current authenticated login redirect must not force manual logout. Preserve intended command without executing automatically after authentication.
- Accept: fresh authentication is server-verifiable, expires correctly and cannot authenticate a different actor/realm; user reviews withdrawal again; rate limits/replay/refresh-family behavior intact; cancel returns safely.
- Verify: Q2 fresh/stale/wrong-realm/replayed-code tests; Q3 resumed action and multi-tab expiry; Q4 real OTP later.

### V1-16 — Atomic customer rescheduling [L, H]

- Depends: 03, 12, 13. Files: shop booking/calendar operations, money transition boundaries, OpenAPI, customer receipt/history UI.
- Change: define and implement same-business/same-service move before start, within allowed availability/horizon, preserving current price and held funding. If policy wants service/price changes, split a separately specified feature; do not fake reschedule as cancel plus new booking.
- Accept: atomic conflict leaves old slot and money intact; one customer/business overlap invariants still hold; stale quote/held expiry/race with start/cancel deterministic; emit one versioned lifecycle event for notification/reminder consumers. Actual stale-reminder suppression closes in V1-18/37, after those consumers exist; it is not a circular prerequisite here. No new fee or penalty.
- Verify: Q2 concurrent move/create/cancel/start and fund conservation; Q3 slots/back/recovery; Q5 real customer→provider sync.

### V1-17 — Attendance and auditable receipt corrections [L, H]

- Depends: 03, 13, 22. Files: appointments schema/operations/home/history, OpenAPI, calendar/detail UI.
- Change: first record an explicit policy for no-show and manual-receipt correction under fee-free rules. Add immutable actor/reason/time evidence; correction uses compensating records, not rewriting settled wallet history. Determine disposition of held prepaid funds before adding a no-show terminal state; keep dependent code blocked until decided.
- Accept: no-show cutoff and prepaid-fund disposition are explicit: no implicit provider penalty payment and no unbounded orphaned hold. No-show is measurable without charging a wallet automatically; corrections cannot mint provider earnings or claw back already withdrawn money; corrected reports retain original values/audit; customer dispute path exists; balances and occupancy coherent.
- Verify: Q2 transition matrix including concurrent completion/cancel/dispute, repeated correction/idempotency/authorization, before/after aggregate totals; Q3 provider explanation and customer visibility. Split policy, schema, API/UI and reports.

## Phase D — delivery and money obligations

### V1-18 — Transactional notice/reminder scheduling [M, H]

- Depends: 03, 05, 16. Files: shop notification producers, PostgreSQL jobs, **new** reminder records/migration, contracts where status is shown.
- Change: enqueue notices and scheduled reminders in the same transaction as booking lifecycle; keys include booking/version/purpose. Define reminder times in Tehran, e.g. 24h and 2h before start when still future, as a recorded configurable product choice.
- Accept: cancel/move/unpublish supersedes obsolete work; just-booked near-term appointments do not get duplicate stale reminders; late worker never sends misleading historical reminders; customer/provider recipients scoped; notices do not expose CRM private notes.
- Verify: Q2 fake-clock + DB state/concurrency tests; no external SMS yet.

### V1-19 — Real transactional SMS delivery and recovery [M, H]

- Depends: 04, 08, 18. Files: existing SMS adapter, jobs/notice delivery **new**, configuration, operator report.
- Change: approved transactional templates distinct from promotional credits; accepted/unknown/delivered/failed outcomes, retry policy and last-moment lifecycle check. Reuse durable provider identifiers and allowlisted diagnostics. Set delivery budgets/cost alerts.
- Accept: ambiguous sends are queried before any resend; reminder delivery failure never rolls back confirmed booking; transactional notices are not charged from marketing credits; app displays truthful status; dead work inspectable and replay safe.
- Verify: Q2 accepted/error/timeout/duplicate/revoked-recipient cases; Q4 consenting real handset proof on staging only after V1-27's pre-live privacy/consent subgate; Q5 lifecycle integration. Coding/fixture verification can finish independently of that external subgate, which is recorded under V1-23.

### V1-20 — Optional real push with correct fallback [M]

- Depends: 09, 18, 19. Files: device registration, PWA worker, Firebase client, **new** server push adapter/delivery handler and build config.
- Change: opt-in remote push, session ownership/token revocation, invalid-token cleanup, bounded retries, minimal payload/deep link. Private details must require authenticated fetch. Permission denial never blocks appointments; SMS/inbox remain usable.
- Accept: real supported devices receive one notice; logout/revocation stops private delivery; wrong account cannot receive another's content; service worker caches no private data. If deferred, keep feature disabled and remove remote-delivery claims; document release waiver in 39.
- Verify: Q1/Q2 fixtures, Q3 UI permission states, Q4 genuine background delivery on Android and supported installed iOS devices.

### V1-21 — External statement and custody reconciliation [L, H]

- Depends: 05, 08. Files: `internal/money/operator.go`, gateway, **new** statement import/comparison tooling and immutable reconciliation evidence.
- Change: extend internal journal checks with vendor/bank statement comparison for gross capture, fees, source refunds, partial payouts and unresolved liabilities. Import repeatably; use integer Rial and explicit units. Report discrepancy identifiers, not raw KYC data.
- Accept: duplicate imports produce no duplicate matches; amount/currency/reference/date mismatches alert; available/in-flight/held funds reconcile to liabilities and external assets with documented timing differences; fresh import and oldest unresolved age visible. No automatic journal patch or inferred payout success.
- Verify: Q2 synthetic balanced/missing/duplicated/partial statements; Q4 actual controlled merchant/bank sample; reviewer signs units and accounting mapping.

### V1-22 — Audited support and safe recovery tooling [L, H]

- Depends: 01, 26. Files: existing money CLI, `postgres.Replay`, **new** restricted operator commands and support procedure.
- Change: authenticated operator access via host/identity controls, bounded read by opaque IDs, audited reconciliation/dead-job replay, campaign-review investigation, account/session revocation and dispute/hold workflow. Bind actor to authenticated operator identity; authorize read, inquiry, submission freeze, replay and hold/release separately. A caller-provided actor string is only a label, not authentication. Separate investigation from permission to move funds. No public admin surface needed for v1.
- Accept: actor/reason/request IDs and action result required in immutable audit; dry-run/preview where useful; no tenant bypass or KYC eligibility override; no arbitrary transfer/edit SQL. Dispute freezes only eligible unreleased funds according to a written policy; terminal payouts are not magically reversible. Integrate the V1-05 submission freeze before live certification without making it a prerequisite for implementing unrelated support commands.
- Verify: Q2 authorization/replay/hold races; Q4 operator drill. Add supported subcommands only after design; current CLI does not already provide all of these.

### V1-23 — Certify live payment, refund, KYC, payout and SMS [External gate, H]

- Depends: 04, 05, 07, 09, 10, 15, 19, 21, 22, 24, 27. Files: runbook and **new** private evidence references; do not commit live PII/statements.
- Action: merchant-approved controlled collection; verify exact credited Rial; duplicate callback/reload; late payment after expiry; partial original-source refund; genuine identity/IBAN match; withdrawal, partial/returned payout if vendor supports a test path; credential renewal; promo acceptance/delivery/unsubscribe.
- Accept: match application ledger to actual vendor/bank records; confirm refund denomination and fees contractually; record tested capability and limitations. Feature stays off if its rail fails. Keep credentials for pending obligations when disabling new sales.
- Verify: Q4+Q5 with operator/vendor evidence. Fixtures do not close this card; live charges, SMS and payouts need explicit authorization and consenting test parties.

### V1-24 — Campaign history, consent and send UX [M]

- Depends: 04, 12, 13. Files: campaigns UI, campaign store/HTTP/OpenAPI, tests.
- Change: retain/reopen draft and paged sent campaign history, bounded/paged audience beyond the current 1,000 candidate cap, explicit consent evidence and immutable unsubscribe behavior, exact final preview/cost and acceptance/delivery/review counts. Guard dirty/uncertain drafts.
- Accept: selected clients and final segmented message are stable at confirmation; price/consent changes require fresh review; error cannot look like zero audience; disabled admission still explains pending recovery; no phone/message in analytics.
- Verify: Q2 multi-page audience/consent/segment/unsubscribe race; Q3 >500-recipient limit, insufficient credits, lost send response and history recovery.

### V1-25 — Bounded media lifecycle [M]

- Depends: 05, 08. Files: `internal/media/*`, jobs, provider/public profile UI, docs/media.md.
- Change: scheduled bounded orphan cleanup and expiry, storage/quota reporting, response/cache headers and upload failure recovery. Keep DB-backed storage for launch until size/restore evidence justifies migration. Verify upload decoding limits and metadata stripping.
- Accept: referenced avatar/post/story survives cleanup; unreferenced bytes eventually reclaimed; storage failures never publish missing media; backup restores portfolio; expired/unpublished media authorization/cache policy intentional. Any later object-store migration gets a separate dual-read/rollback design.
- Verify: Q2 cleanup vs upload/delete races and limits; Q3 poor-network upload/error; Q6 realistic DB/media size.

## Phase E — security, measurement and polish

### V1-26 — Auth, authorization and security evidence [M, H]

- Depends: 01. Files: identity, every HTTP registration/handler, migrations, API client/PWA cache, auth docs.
- Change: create route→realm→ownership→CSRF→idempotency matrix; fill missing negative tests and sensitive action audit records. Verify trusted proxy, rate limits, session rotation/revocation, encrypted identity, redirect safety and error redaction. Record an isolation ADR: implement reviewed RLS with explicit public/worker paths, or accept application-enforced isolation for bounded v1 with owner, evidence and review trigger. DB role separation alone is not row isolation; do not add RLS as an unreviewed substitute for explicit query scoping.
- Accept: customer/provider A cannot read or mutate B's clients/media/bookings/wallet/campaigns; logout/cache/tab switching leaks no prior session; public calendars expose no client data. Findings fixed or individually recorded; no broad claim of security from a lint pass.
- Verify: Q2 boundary tests and Q3 cross-tab/session cases; Q4 production cookie/proxy acceptance.

#### V1-26 subcards — same parent acceptance gate

- **V1-26-a** (depends 01): inventory every implemented route and its realm,
  ownership, CSRF and idempotency boundary, with exact source and test references.
  Draft the isolation ADR and record missing tests separately from confirmed
  defects. Q0 and independent security review. No proposed owner decision counts
  as acceptance of application-enforced isolation.
- **V1-26-b** (depends 26-a): real-session route negatives for valid opposite-realm
  tokens under the requested cookie name and cross-owner clients/media/bookings/
  wallet/campaign operations. Q2 on an isolated fixture, serialized with other DB
  suites; public calendars must expose no client data.
- **V1-26-c** (depends 26-b): close confirmed identity/proxy/redaction defects and
  add sensitive append-only audit records with reviewed transaction semantics.
  Retain the explicit isolation owner/review trigger decision as an open gate if
  unavailable. Q1/Q2 and independent review; no unsupported RLS retrofit.
- **V1-26-d** (depends 26-c, 13, 07, 33): browser account/tab/cache acceptance and
  actual HTTPS cookie/proxy/rate-limit checks. Q3/Q4, with real deployment evidence
  and recorded isolation disposition. Fixtures alone cannot verify this subcard.

The parent remains unverified until all four subcards and its original acceptance
conditions pass. V1-15/22 and release dependencies continue to require parent 26.

##### V1-26-b further split — full boundary gate retained

- **26-b1** (depends26-a): genuine sessions and positive controls, valid opposite
  realm token renamed to target cookie across57 private operations; missing/
  wrong session CSRF and Origin/cross-site negatives across34 mutations. Actual
  Auth.Register mux, real isolated PG, fake adapters, no domain/vendor effects.
- **26-b2** (depends26-b1): distinct real A/B accounts, foreign resource commands,
  clients/media/bookings/wallet/campaign privacy and ownership, public calendar/
  media publication DTO/cache boundaries. Successful owned-resource controls.
- **26-b3** (depends26-b2): scoped actor/realm/operation/key/body replay collisions
  and stale versions at HTTP boundaries. Keep no-key exceptions explicit.

Each slice needs focusedQ2 and independent review; parent26-b stays unverified
until all three pass. Runtime defects get reproduced before scoped fixes.

##### V1-26-b2 bounded ownership slices — full parent boundary gate retained

- **26-b2a** (depends26-b1): genuine provider A/B success controls and foreign
  clients/appointments/media commands/reads; public calendar and media DTO,
  publication and cache boundaries. New separate HTTP fixture/tests preserve the
  verified26-b1 file. Victim rows/events and external adapter counters unchanged.
- **26-b2b** (depends26-b2a): customer booking/receipt/payment/wallet and provider
  cash/settlement ownership, with real same-realm A/B sessions and positive controls.
- **26-b2c** (depends26-b2b): campaign draft/estimate/send/consent boundaries,
  mixed foreign-client exclusion, audience privacy and unchanged victim credits.

Each slice requires focused serial isolatedQ2 and independent security review.
Use actual route-specific status/code contracts (including409/412); no generic
4xx assertions. Parent26-b2/26-b/26 remain unverified until all slices and original
acceptance pass;26-b3 still requires the full26-b2.

### V1-27 — Privacy lifecycle and operational data controls [L, H]

- Depends: 07, 10, 22, 26. Files: **new** privacy/support pages, retention/deletion/export command and schema, identity crypto documentation.
- Change: begin with a small pre-live privacy/consent/policy subcard, then export/deletion and retention, then key-recovery/rotation design and implementation. Design may start after V1-01; parent verification needs all listed dependencies. Implement data inventory/purposes/retention, customer/provider access export, verified deletion/anonymization with ledger/legal retention exceptions; backward-compatible versioned key envelopes and audited migration tooling for auth and finance after strong review. Include phone blind-index compatibility, resumable re-encryption and old-key retirement proof. Do not rotate a live key until decrypt/migration/rollback proof exists. Set schedules for expired OTP/session/rate-limit, notices/jobs and media.
- Accept: tenant-safe export; account deletion cannot destroy unsettled obligations or another business's legal records; analytics identities unlink; consent withdrawal honored; retained fields/reason/access auditable. Founder/operator validates jurisdiction-specific policy; no invented statutory retention period.
- Verify: Q2 synthetic export/delete/hold/key-version cases; Q4 restore-and-decrypt proof; publish understandable Persian notices/support contact before real-data rollout.

### V1-28 — Event, consent and attribution contract [S/M]

- Depends: 01. Files: [tracking.md](tracking.md), **new** machine-readable event schemas/consent contract, OpenAPI draft. Coordinate the privacy-policy design with V1-27; completed deployment/PITR is not needed to design schemas.
- Change: choose the first-party measurement path, agree exact event names/fields/retention and allowlisted campaign values. Define optional browser analytics consent separately from operational records and promotional SMS consent. Define attribution windows/timezone/cohorts and owners.
- Accept: each KPI maps to a source, denominator, purpose and dedupe key; money truth remains domain DB; no phone hash, unrestricted URL/referrer, free text, OTP or KYC in analytics. Denied consent behavior is testable.
- Verify: Q0 schema/sample review with malicious/PII sample rejection; no third-party SDK required.

### V1-29 — Implement trustworthy event collection [M]

- Depends: 08, 28. Files: **new** first-party event endpoint/schema/outbox, allowlisted frontend event client; existing business mutations only at committed outcomes. Synthetic implementation can proceed; real-data collection activation requires V1-27.
- Change: bounded event ingestion, consent-aware navigation/funnel events, server authoritative conversion facts, stable dedupe, test/internal flags. Never trust client-reported identity, payment amount or success. Analytics failure must not block bookings.
- Accept: duplicate/late/replayed client events cannot inflate authoritative conversion; unknown fields rejected; logout switches identity; no raw query string or form capture; event volume abuse bounded; deletion/retention works.
- Verify: Q1/Q2 schema/size/rate/consent/dedupe; Q3 one session through provider/customer paths with network inspection and consent off.

### V1-30 — Operator and marketing scorecards [M]

- Depends: 12, 17, 21, 29. Files: **new** parameterized read-only SQL/views and report command, report definitions in tracking.md.
- Change: daily business health, activation, booking funnel, repeat use, no-show, SMS delivery, credits revenue and paid acquisition cohorts. A read-only scheduled CSV/HTML report is sufficient; no new BI platform is required. Restrict marketing users to aggregate data.
- Accept: totals reconcile to authoritative synthetic fixtures and money report; provisional vs completed cohorts labelled; zero denominator is N/A; manual receipts/GMV/top-ups are not platform revenue; report includes freshness/test exclusion and signed-off KPI definitions.
- Verify: Q2 query fixtures and timezone/cohort boundaries; Q4 daily report job/failure alert; compare one pilot cohort manually.

### V1-31 — Honest marketing, public metadata and discovery [M]

- Depends: 01, 28. Files: landing/discover/business pages, `api/main.go` public profile handler, **new** robots/sitemap/legal/contact routes as needed.
- Change: accurate free-core/optional-SMS copy, flags aligned with enabled capability, per-published-profile title/description/canonical/OG data served by Go or a bounded safe HTML mechanism, publication-aware sitemap. Private auth/wallet/payment/provider/unsubscribe pages noindex; escape user strings.
- Accept: direct profile fetch has correct social/canonical metadata without JS; renamed aliases preserve safe attribution without reflecting arbitrary query content; unpublished business absent/404; search no-result/error distinct; no fabricated ratings/scale/testimonials. Avoid full SSR migration.
- Verify: Q2 raw HTTP metadata/escape tests, Q3 UI, Q4 share crawler and Search Console/manual indexing setup where authorized.

#### V1-31 subcards — same public/marketing acceptance gate

- **31-a** (depends01,28): bounded server transformation of the trusted exported
  business shell with escaped published-only name/description/canonical/OG data,
  using validated configured origin rather than request Host/query. Correct
  renamed-alias redirects, no-store, GET/HEAD and compressed response semantics.
  Q2 raw HTTP/escaping/privacy/visibility tests; independent review.
- **31-b** (depends31-a): publication-aware bounded sitemap/robots, private/
  transactional/token noindex pages, real-flag-aligned free-core/optional-SMS
  copy and distinct discovery error/no-result recovery. Q1/Q2/Q3, no invented
  legal/support addresses or scale/testimonial claims. Privacy policy stays27.
- **31-c** (depends31-b,07): actual crawler/share preview and authorized Search
  Console/manual indexing acceptance on the staged/public origin. Q4; no domain
  ownership, indexing setup or external publication inferred from local tests.

Parent31 remains unverified until all original acceptance conditions and slices
pass; no full SSR migration or public-data cache is introduced by31-a.

### V1-32 — Full responsive and accessibility polish [L]

- Depends: 11–17, 24. Files: shared controls/dialogs/calendar/shell + route components/CSS; audit route inventory.
- Change: split shared-control, provider, customer and money/campaign acceptance into small subcards. Systematic 320/390/768/1280px pass, keyboard/screen reader labels, focus/dialog restoration, contrast/touch targets, Persian long text, RTL mixed numbers, virtual keyboard/safe areas, no misleading empty/loading states. Refactor a large component only around tested behavior touched by a fix.
- Accept: complete core tasks with keyboard and target mobile devices; no clipped primary action/overlap; modal Escape/dismiss works; timezone dates stable; display exact Toman/Rial distinction. No decorative redesign that changes behavior without tests.
- Verify: Q3 representative route matrix/screenshots plus automated a11y scan where useful; Q4 VoiceOver/TalkBack/manual device tasks. Record actual devices, not claimed WCAG certification.

### V1-33 — PWA lifecycle, updates and installation [M]

- Depends: 09, 14. Files: `web/app/pwa.tsx`, `public/sw.js`, manifest/offline page and build version endpoint **new**.
- Change: reliable optional install guidance, safe update prompt/reload only after command/draft resolution, old-tab compatibility and offline/reconnect identity check. Existing install UI is present; improve it instead of duplicating it.
- Accept: install/launch/deep link/update/offline/reconnect/logout on target devices; only generic fallback cached; upgrade does not lose unknown payment recovery; previous user's content never reappears. Service-worker tests actually enable service workers.
- Verify: Q1 SW policy, Q3 real-service-worker configuration **new**, Q4 installed devices. Existing export-only config blocks service workers and cannot prove this.

### V1-34 — Restrained native-feel motion [S/M]

- Depends: 14, 32, 33. Files: shared shell/dialog/tab transitions and existing Motion/CSS usage.
- Change: short purposeful page/tab/sheet transitions, consistent press/loading feedback, scroll/focus restoration; use existing dependencies and supported APIs verified against installed Next version. Progressive fallback and reduced-motion path mandatory. 3D/video assets stay optional experiments outside critical flows.
- Accept: Back/Forward works with and without animation, RTL direction correct, no delayed primary action or layout shift, no performance budget regression. No blanket global animation wrapper or new rendering engine.
- Verify: Q3 navigation/reduced-motion/interaction screenshots, Q6 performance comparison. This card may be deferred in 39 if it threatens core release.

## Phase F — prove and release

### V1-35 — Reproducible production-scale workload [M]

- Depends: 05-b, 05-c, 06-a, 08, 12, 25. Files: **new** `scripts/load/`, seeded synthetic dataset generator and result report.
- Change: route-weighted read/write/SSE workloads, hot-shop booking race, large tenant pagination/media, slow vendor and cache/DB-loss scenarios. Seed outside timed run; no real SMS/payment; use realistic indexes and record hardware/config/data size.
- Accept: execute README baseline/soak/expansion/burst envelopes, record p50/p95/p99/error/DB wait/memory/CPU/storage/worker lag; correctness checks remain zero duplicates/lost funds. Generate enough rows to test 1,000-shop history growth, not just empty-table throughput.
- Verify: Q6 repeatable report; saturation causes bounded rejection and recovery, not financial corruption. Measure cost per active shop/booking using actual hosting bills later.

### V1-36 — Apply measured scale changes and failover [L, H]

- Depends: 09, 10, 35. Files: query/index/worker/SSE paths implicated by profiles, **new** multi-instance deployment topology and runbook.
- Change: fix measured bottlenecks first; likely SSE polling/pool contention and paged queries. Scale app separately from DB; define jobs/worker leadership and rolling compatibility. Select managed PostgreSQL/standby only with supported region, budget and failover evidence. Do not add Kubernetes/microservices without a proven need.
- Accept: target envelope meets SLO with headroom; connection sum across HTTP/worker/migration pools fits DB reserve; instance loss/rolling deploy/Redis-loss behavior tested; DB failover reclaims work safely. Controlled pilot may stay single host with disclosed limits. Broad public v1.0 requires two application instances on separate failure domains and tested database failover/PITR; changing that gate requires an explicit founder/operator release decision, never a model's convenience waiver.
- Verify: Q2 concurrency after fixes, Q4 failover/restore/rollout, Q6 retest only affected scenarios then final envelope.

### V1-37 — Integrated release candidate verification [L, H]

- Depends: 02–19, 21–22, 24–33, 35–36. Optional 20/34 only if enabled/promised.
- Change: fill end-to-end coverage across provider setup → public discovery → customer OTP → hold/pay → provider notice → move/cancel/refund or complete/settle → KYC/payout → statement match. Include marketing consent→send→unsubscribe. Use full real API/Postgres with vendor contract fakes; retain a distinct manual live matrix.
- Accept: Q5 passes on release SHA, no unexplained skipped release tests; production flags exercised; upgrade from currently applied schema and old client compatibility; cross-tenant, lost response, time boundaries, duplicate callbacks and worker death proven. Critical/high review findings closed.
- Verify: Q0–Q6 evidence bundled; each failed criterion gets an owner and blocks the relevant release capability.

### V1-38 — Staged operational and user acceptance [External gate]

- Depends: 07–10, 23, 27, 30–33, 37; 20 if push enabled.
- Action: first an internal shop/consenting customer on staging, then 5 real owner shops, then 20, then 100. Manually walk cold onboarding and repeat daily work on real Android/iOS devices. Spend follows measured activation rather than raw signups.
- Accept: at least one full live money lifecycle with statements; verified recovery/alerts/support owner; seven consecutive pilot days with no unresolved money mismatch/privacy leak/duplicate booking, acceptable error/latency and no core task requiring a hidden operator repair. Review feedback and funnels before widening.
- Verify: Q4 live/device/cohort evidence and Q6 observed traffic versus capacity model. 7-day observation is a gate to observe, not something a model can simulate in one session.

### V1-39 — v1.0 signoff and ongoing operation [S, H]

- Depends: every required card verified, 38 complete; 20/34 verified or explicitly deferred with disabled claims.
- Action: produce release manifest: image digest/SHA/schema/flags, supported scope/devices/capacity, evidence links, incident and finance owners, backup recovery location, rollback command and known limitations. Tag/version 1.0 only after gates pass; update active docs and ledger.
- Accept: one operator can deploy, investigate, reconcile, roll back and restore using the runbook; marketing understands real enabled features and scorecard; no unchecked required gate. Schedule daily money/health review, weekly restore freshness/funnel/support review, monthly restore drill/access/cost/dependency review.
- Verify: independent reviewer signs [verification release checklist](verification.md). Deliver v1.x backlog separately (staffing, richer reports, object storage, optional motion/push); do not silently redefine v1.0 complete.
