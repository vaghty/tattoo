# Vaghty two-business-type implementation ledger
Base: `7792485d6b03faa7b358fd83ae707c341a421378`; feature branch `feature/vaghty-two-business-types`. No production writes, deployments, real charges or sending.

| Phase | State | Evidence / next action |
|---|---|---|
| 0 Inventory and baseline | PARTIAL | PHASE-0.md, base-inventory.tsv, VERIFICATION.md; current static and browser checks captured. Full normalized PostgreSQL race baseline is green except explicitly skipped MinIO tests; approved real-shaped cohort and live source provenance outstanding. |
| 1 Additive expansion and report-only policy | PARTIAL | Migration 074 and pure business policy tested, plus Services navigation regressions. Shared Services/shortcut links and a typed navigation model tested. Authenticated owner-only capability read now returns proposed state in observation mode. It is not consumed by the legacy UI; typed navigation activation, full readiness projection and cohort reconciliation are pending. No enforcement enabled. |
| 2 Subscription-only money | PENDING | See PHASE-2-HANDOFF.md for verified current path. Revised fake-gateway races, historical callbacks and global flags remain. |
| 3 Typed registration and lock | PENDING | Paid gate, stale sessions and private operations, expiry. |
| 4 Atomic payment-free booking | PENDING | Overlap, latest revisions and idempotent finalization. |
| 5 Salon | PENDING | Service visibility, duration, optional pricing, custom switch. |
| 6 Tattoo | PENDING | Versioned form and secure mandatory reference image. |
| 7 Notifications | PENDING | Outbox/reminders and dynamic SMS with no non-OTP Lookup. |
| 8 Legacy commerce retirement | PENDING | Finance cutover rehearsal, unresolved obligations, zero forbidden calls. |
| 9 Release hardening | PENDING | Security, legacy fixture rollback, performance, mobile, deployment readiness. |

## Acceptance by fixture, not launch status

| ID | Status | Evidence / still needed |
|---|---|---|
| A01 | PARTIAL | PostgreSQL accepts only salon/tattoo for typed rows and pure policy rejects missing/unsupported propositions. Minimal registration endpoint and immutability tests pending. |
| A02 | PARTIAL | Pure access matrix rejects unpaid provider operations and separates recovery/customer rights. Owner-only observation reports the proposed lock and does not change legacy behavior. No operational, file, stream or offline gate is connected. |
| A03 | PENDING | Sales-disabled enrollment, timeout and supervised verified recovery. |
| A04 | PENDING | Concurrent verified callback replay for revised checkout. Baseline workspace owner/capture lock has a green race check only. |
| A05 | PARTIAL | Pure policy rejects salon publication without an active service; last-service concurrent archive/public booking still needs real DB testing on new flow. |
| A06 | PENDING | Optional price contract, old-format compatibility and duration validation for new clients. |
| A07 | PARTIAL | Schema and pure policy constrain salon-only custom admission; toggle UI, stale external requests and real acceptance still untested. |
| A08 | PARTIAL | Proposed studio capability depends on published-form readiness; no versioned form/image upload authorization implemented. |
| A09 | PENDING | Stale questionnaire submission, refresh and previous encrypted answers are untested. |
| A10 | PENDING | Baseline slot/approval/custom conflict races pass; no-payment finalizer and repeated acceptance matrix are not implemented. |
| A11 | PARTIAL | Pure policy denies at exact expiry and preserves customer receipt/cancel. Transaction-boundary expiry, renewal and resumption still need evidence. |
| A12 | PENDING | Isolated legacy process-death regression is a baseline comparator only, not a proof of zero forbidden gateway calls. |
| A13 | PENDING | Current source still has non-OTP Lookup; reminders/reconciliation/cancel tests not implemented. |
| A14 | PARTIAL | Existing realm/subdomain comparator and static navigation/OFFLINE tests pass; New observation ignores supplied tenant identifiers and rejects customer sessions. No proof for full typed UI, stale credentials or media isolation. |
| A15 | PARTIAL | Synthetic old-shaped workspace survives migration twice with existing checksums; no legacy cohort or payment-safe rollback rehearsal. |
| A16 | PENDING | Synthetic Persian RTL Services click/upgrade evidence only; fresh complete salon and studio booking journeys not implemented. |


Local: isolated branch and synthetic-only tests. Staging: not deployed or exercised. Production: unchanged; release SHA not verified. Rollback must preserve committed scheduling/financial history and use a payment-safe compatible artifact, not restore an older database over newer work.

## Continuation from 21d73603befbc4b738249c89d2969f1369294511

Integration heads unchanged at 7792485d6b03faa7b358fd83ae707c341a421378. Preserved seven prior feature commits, separate work/production-zero-cost still three commits ahead of dev. Isolated branch feature/typed-scheduling-continuation. Git transport required unavailable authentication. Materialized sources through GitHub and reconstructed the feature tree 2c7729b851d17c5347329a345049b761fdc953c5 from the 1,506-entry baseline inventory and 24 changed or added paths. No edits to existing branches.

Phase 0 refresh, A14/A16 partial. Go 1.26.11 go test -p 2 -count=1 ./... passed without integration dependencies after clearing inherited OTEL_TRACES_SAMPLER, OTEL_TRACES_SAMPLER_ARG and OTEL_RESOURCE_ATTRIBUTES. Before that adjustment the tracing test observed zero spans. Yarn 4.18 immutable installs, tests (110 web, 15 admin), builds, typechecks and export checks (29 web, 20 admin) passed. Admin verify required fetching the PRD and feature matrix. Static Playwright export with synthetic premiumFixture, Chromium fallback, provider-navigation and offline-read passed 14/14 in 28.2 seconds. Temporary harness added only screenshot capture and browser selection. See screens/Services-{320,390,1280}.png. Editor accessible by home and settings. Deposit copy remains. No new production browser check or authenticated upgrade from the deployed build. No live data or traffic measurements.

Phase 1 • A01/A15 partial. api/migrations/075_business_type_guard.sql prevents replacement or clearing of a selected type. The upgrade fixture reproduced an accepted tattoo-to-salon rewrite before this change. With the new trigger, go test ./migrations -run TestBusinessTypesExpand -count=1 passed on PostgreSQL 17.12 including two migration passes and legacy snapshot comparisons. Keep the additive guard installed on rollback. Do not backfill unknown businesses or silently convert approval-only service policies.

Phase 2 • A03/A04/A12 partial. api/auth_config.go selects subscription-only mode for the configured runtime. The money worker filters scheduling, command creation, direct Process, operator reconcile and token attachment. Archived purposes remain readable internally. Restricted HTTP registration drops wallet, credit, funding, settlement, KYC, referral and customer checkout routes while retaining booking history and cancellation. Payment reads require a linked provider subscription. Existing attributed Pro captures retain earned accruals without wallet posting. Agent wallet access is disabled. See CUTOVER.md for limitations and rollback.

TestSubscriptionOnlyRoutes initially matched retired paths and now passes. TestSubscriptionBoundaryPreservesLegacyEvidence uses a migrated PostgreSQL schema, recording fake and two stored top-ups. No request or verification for legacy rows, no attempt counters changed. Eight concurrent subscription return hints and worker calls yielded one capture, one grant and one accounting entry. go test -race -p 2 ./internal/money -run 'TestSubscriptionBoundary|TestProDirect|TestProCheckout|TestObserveCapabilities' -count=1 passed. go test -p 2 ./... without external dependencies and go vet -p 2 ./... passed after route changes. The simulator config assertion now requires legacy switches off while the subscription gateway remains available. Existing unrestricted store fixtures exercise historical behavior. Stale UI, alternate tools, historical callback quarantine and vendor sandbox remain unverified.

Phase 3 • A01, A02, A03, A11, A14 and A16 partial. POST /v1/provider/enrollment uses provider auth, origin, CSRF, actor-scoped idempotency and the shop transaction lock. New drafts require configured and open sales and create no grant or invoice. An explicit confirm_existing request classifies a legacy row once without rewriting its document. ProviderBoundary wraps the configured server before provider operations. It checks the current verified paid period, with method-scoped billing and identity exceptions. The notification stream checks again on its polling loop. The subscription projection endpoint itself still reports observe mode. This is not a complete internal command or private URL audit.

Go 1.26.11 with loopback barbers_test on 15432, PostgreSQL 17.12. go test -p 2 -count=1 -json ./... passed 1,538 test/subtest entries and skipped two MinIO tests. go vet -p 2 ./... passed. Earlier runs with the wrong fixture name or port were rejected by existing isolation guards. No guard was bypassed.

The web ProviderGate loads enrollment after a typed access denial. web/e2e/provider-enrollment.spec.ts failed to find the heading before implementation. Both type cards now submit synthetic drafts and navigate to subscription in the export fixture. See screens/Register-salon.png and Register-tattoo.png. Client tests stop at the checkout route. They do not prove OTP-to-gateway activation. Unresolved risks include old approval policies, existing owner access terms, stale client caches, type-specific dashboard content, and locked-out users when sales are closed. Do not enable production enrollment.

Phase 4 • A07/A10/A11/A12/A16 partial. Configured shop stores issue schedule-v1 quotes with no deposit. New direct bookings and accepted negotiated offers use confirmSchedule in the transaction holding the shop guard. The temporary row is confirmed before commit without scheduling a checkout expiry. The shared check reads verified current access using a savepoint for RLS context. Existing payment-bearing quotes cannot be newly accepted. Studio admission fails closed until an immutable form is available. The salon custom intake switch is checked on entry, independently of existing offers. The runtime still contains historical readers and legacy paths requiring retirement.

PostgreSQL 17.12 test TestPaidSchedulingRace starts with an unpaid salon, activates via a simulator, toggles custom intake and races two instant bookings and two acceptances for the same slot. One confirmation and zero non-subscription payments. go test -race ./internal/shop -run 'TestPaidSchedulingRace|TestBusinessEnrollment|TestConfirmLegacy' -count=4 passed. Export-only Chromium test schedule-v1 confirms directly without finance passed at 360px. It checks the rendered receipt and request paths. See screens/Booked.png. The prior 17 navigation, enrollment and offline cases passed before these booking changes. No real gateway or messaging service contacted.

Phase 5 • A04–A07 partial. Migration 076 allows unknown appointment amounts only in non-collecting modes. Keep the expanded column nullable on rollback and stop incompatible readers before resuming. Never backfill zero. Service and offer parsing, mixed totals, schedule snapshots, appointment readers, salon setup switch, public projection and booking copy changed. Blank string is still the wire representation in some projections. No claim of complete null-contract, approval or last-service race coverage.

TestSchedulingOptionalPrice and web/tests/setup-fields.test.mjs cover unknown and invalid input. TestPaidSchedulingRace now exercises the provider switch and public projection. The first combined run exposed search_path folding to public in the temporary test harness. Quoted schema names and current_schema assertions now enforce isolation. Four race-detector repetitions passed. Fresh PostgreSQL full go test -p 2 -count=1 -json ./... passed 1540 test/subtest entries with two MinIO skips. go vet -p 2 ./... passed. Web yarn test (110), build, typecheck and verify passed with 189 operations checked and 29 export routes. See screens/Salon-390.png for the updated export.
Chromium rerun passed 17 enrollment, navigation and offline cases plus the schedule-v1 receipt case. Synthetic static export only.

Phase 6 • A08/A09 partial. Migration 077 and internal/shop/studio.go bind published forms to immutable versions. TestStudioPublication exercises a simulated subscription, a PNG submission, customer isolation, encrypted answer storage and a provider offer. TestStudioBrief covers malformed images, stale versions, unknown answers and invalid choices. PG 17 full suite 1542 passing entries, two MinIO skips. Vet passed. Web export, 110 tests and route budgets passed. studio-form.spec.ts first failed without the editor and passed at 360px with the editor. See screens/Studio.png. Customer multipart browser journey, upload failure recovery, metadata, offline and deep link coverage remain open. Keep forms and encrypted snapshots intact during rollback. Disable new submissions before reverting readers.
