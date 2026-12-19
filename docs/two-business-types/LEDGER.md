# Vaghty two-business-type implementation ledger
Base: `7792485d6b03faa7b358fd83ae707c341a421378`; feature branch `feature/vaghty-two-business-types`. No production writes, deployments, real charges or sending.

| Phase | State | Evidence / next action |
|---|---|---|
| 0 Inventory and baseline | PARTIAL | PHASE-0.md, base-inventory.tsv, VERIFICATION.md; current static and browser checks captured. Full normalized PostgreSQL race baseline is green except explicitly skipped MinIO tests; approved real-shaped cohort and live source provenance outstanding. |
| 1 Additive expansion and report-only policy | PARTIAL | Migration 074 and pure business policy tested, plus Services navigation regressions. Shared Services/shortcut links and a typed navigation model tested. Authenticated owner-only capability read now returns proposed state in observation mode. It is not consumed by the legacy UI; typed navigation activation, full readiness projection and cohort reconciliation are pending. No enforcement enabled. |
| 2 Subscription-only money | PARTIAL | See PHASE-2-HANDOFF.md for verified current path. Revised fake-gateway races, historical callbacks and global flags remain. |
| 3 Typed registration and lock | PARTIAL | Paid gate, stale sessions and private operations, expiry. |
| 4 Atomic payment-free booking | PARTIAL | Overlap, latest revisions and idempotent finalization. |
| 5 Salon | PARTIAL | Service visibility, duration, optional pricing, custom switch. |
| 6 Tattoo | PARTIAL | Versioned form and secure mandatory reference image. |
| 7 Notifications | PARTIAL | Outbox/reminders and dynamic SMS with no non-OTP Lookup. |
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

Profile change • Setup, service fields, username, studio and account editing use sessionStorage scoped by actor/resource and revision where available. Tab reload is supported. Closing the tab ends storage. No private customer files or questionnaire answers are stored. No automatic submit on field blur or schedule timer. Explicit Continue, Save, service submission and publish actions remain. e2e/profile-submit.spec.ts first failed with one POST on blur and now verifies zero writes, reload and one submit. Chromium 19 export cases passed before focus repair. Seven targeted cases passed afterward including rejection focus, service, draft reload, studio and receipt. Web yarn test (110), build, typecheck and verify passed. Full browser suite, cross-tab conflicts, logout cleanup and storage denial need further verification.

Phase 7 • A13 partial. Migration 078 adds due times and a supersession trigger. notify.Store expands 24h and 2h customer reminders, rechecks revision and time and sends dynamic transactional messages. Removed non-OTP lookup functions. TestBookingDynamicDeliveries first failed on verify/templatelist. TestReminderWindows first failed on missing due_at. PostgreSQL go test -count=1 ./internal/notify ./internal/sms passed with fake HTTP. Production sender untested. Campaign batch sendarray, older encrypted queued content, preferences, other event types, monitoring, retry and scheduling under outages remain open. Pause dispatch before rollback, keep new rows quarantined and preserve submitted IDs for inquiry. Never restart old finance or template workers.

## Continuation from dd696300e61e37123a6b450de2b96c8ca667c846

dev and both feature refs identical. main is 17 commits behind, unrelated work excluded. Reused an isolated copy of the prior source subset checked against inventory and GitHub deltas. PostgreSQL 17.12 loopback 15432 migration 078 baseline go test -p 2 -count=1 -json ./... 1543 passing test entries, two MinIO skips. Web 110 and admin 15 tests pass. A13 red on campaign mixed and lost-response tests requiring sms/send. TestSendRequiresCorrelatedRecipientAndPreservesCost also demonstrated acceptance of an unrelated receptor. Operator preflight checks OTP templates only.

A13 checkpoint. Campaigns claim, authorize, record and submit one recipient per dynamic send, keeping an uncertain local ID available for inquiry. Removed transport sendarray. Mismatched recipient responses fail closed. Fresh PostgreSQL go test -race -p 2 -count=1 ./internal/{campaign,sms,notify} passed. Web and admin production builds, typechecks and export checks passed (29 and 20 routes). Retired finance pages still exported. Pause dispatch and preserve submitted IDs on rollback.

A05/A09 regression. TestConcurrentSalonArchive passed on isolated PostgreSQL. TestStudioPublication failed because an unrelated address change invalidated a previously displayed brief.

A05/A09 checkpoint. Reuse an identical immutable published form by business, version and JSONB equality. Changed drafts receive server versions without modifying caller-owned pointers. Address-only save followed by submission against the prior form succeeds. Four fresh-fixture race repetitions passed for TestConcurrentSalonArchive, TestStudioPublication, TestStudioBrief, TestPaidSchedulingRace, TestBusinessEnrollment, TestConfirmLegacy, TestSubscriptionBoundary and TestBusinessTypesExpand. Rollback retains all published versions and must preserve subscription isolation.

A06/A16 red. Mobile custom fixture with explicit salon opt-in reproduced a live deposit input during an unpriced offer. Baseline export also found stale public opt-in and OTP copy assumptions.

A13 red. TestConfirmationLossUsesInquiryAndHonorsLateBlock saw two sends and zero inquiries, including one blocked destination. Lost confirmation response went directly to review.

A09 red. A 412 shop.version_conflict did not fetch revised questions. Mobile inspection showed an English native file control reporting no selection after the reference was attached.

A13 recovery checkpoint. Claim transaction locks one queued notice, checks block list, status, start and reminder validity before dispatch. Timeouts use the same local ID for status inquiry. The replay fixture used distinct synthetic vendor IDs across repeats to exercise accounting uniqueness. Go 1.26.11 PostgreSQL 17.12 loopback with repo Moto S3 fixture: go test -p 2 -count=1 -json ./... 1549 passed, zero skipped tests; go vet -p 2 ./... clean; go test -race -count=3 ./internal/notify passed. Real MinIO distribution unavailable (410). Keep dispatch paused on rollback and preserve all outstanding local IDs. Legacy queued body quarantine and non-appointment events remain open.

A13 red. TestLegacyBodyQuarantineAndRetryBudget failed on missing renderer_version (42703). New writers must explicitly mark current encrypted bodies. Unknown formats must never be resubmitted.

Migration 079 checkpoint. Added nullable renderer_version without default. New notices are tagged v2. Dispatch sends legacy unsubmitted bodies and exhausted attempts to review before decryption or I/O. Six submission attempts maximum and bounded jitter on known retries. No resubmission of uncertain sends. PostgreSQL go test -race -p 2 -count=2 ./internal/notify ./migrations passed. On rollback leave column in place, pause dispatch, do not restart a worker that ignores the renderer version. Recover already-submitted IDs by inquiry.

A14 red. Confirmed provider logout left five synthetic setup, service, username, studio and account draft keys. A15 fixture restart with new pgx pool, repeated migration runner and restricted money worker preserved payment, capture, term and journal digests with zero legacy outbound requests across three race-detector runs. This simulates restricted restart only, not a prior-binary rollback.

Web checkpoint. Removed deposit controls from negotiated offers, made positive price optional, hid payment CTAs, and prevented acceptance of old deposit terms. Studio 412 refresh retains compatible answers by ID, kind, label and available choice. Requires explicit resubmission. Reference remains in memory with Persian replacement control and indeterminate upload progress. Provider draft storage cleanup is realm scoped and studio keys now include the actor. A tab with blocked storage and two same-tick Continue clicks submitted once. Hours closure tests now require explicit Save. Both salon opt-in states and a 360px studio multipart flow exercised with synthetic fixtures.

The first 278-case Chromium run had 11 failures and one development-only skip. The rebuilt export passed 280 with one skip before logout cleanup. Focused session, setup, profile, studio and custom journey rerun 30 passed, including denial and logout cases. A temporary nested copy using symlinked dependencies exceeded setup JS budget; the ordinary web directory production build, typecheck, unit tests and verify passed original budgets unchanged (189 operations, 29 routes). Rollback must preserve explicit submit and disable custom intake if no compatible reader exists.

Migration 079 complete regression on isolated PostgreSQL with Moto fixture: go test -p 2 -count=1 -json ./... exit 0, 1550 test/subtest entries passed and zero test skips. go vet -p 2 ./... exit 0. No production or staging actions.

A12 red. TestRestrictedReturnCannotReopenLegacyCheckout reproduced two HTTP 303 redirects to an archived top-up despite worker restrictions.

## 19 December integration verification

Restricted callback now accepts only provider subscription hints without a booking or quantity. Legacy top-up and unknown IDs both return 404 without a checkout redirect. Provider middleware inventory exercised 105 documented non-auth operations, 97 denied and 8 passed on for downstream checks. Added denial after grant revocation and subsequent renewal before the mixed acceptance race. Four race-detector repetitions passed. A first parallel callback run encountered a PostgreSQL deadlock between two DROP SCHEMA cleanup statements. Three repetitions passed with packages serialized and concurrent callback goroutines retained.

PostgreSQL 17.12 loopback, migration 079 and Moto S3. Full go test -p 2 -count=1 -json ./... and go vet -p 2 ./... exited 0 with 1,551 passing test entries and no test skips. The additional grant-interruption assertions were exercised separately with -race -count=4. Web 110 tests, admin 15. Static production builds, typechecks, 189-operation contract, 29 web and 20 admin route checks passed. Chromium export 282 passed, 1 development-only skip. Synthetic RTL captures in screens/Salon-1219.png, Studio-1219.png and Brief-1219.png. The brief uses a one-pixel fixture and the provider response is mocked. No physical device or live API claim.

| ID | Isolated evidence and release gap |
|---|---|
| A01 | Pass for two registration types, rejected alternatives and SQL immutability. |
| A02 | Partial. Method matrix passed. Offline lapse and downstream file access still need full proof. |
| A03 | Partial. Closed sales and repeated enrollment covered. External timeout recovery open. |
| A04 | Pass in the synthetic eight-worker capture, grant and journal replay fixture. |
| A05 | Pass in concurrent archive, stale edit and final active service tests. |
| A06 | Partial. Blank, invalid and mixed price checks pass. Null wire format incomplete. |
| A07 | Pass in opt-in and opt-out browser fixtures and the existing-offer database flow. |
| A08 | Partial. Mandatory image, validation and isolation covered. Retention and access auditing open. |
| A09 | Partial. Unchanged form reuse, stale refresh and encryption tested. Full historical authorization matrix open. |
| A10 | Partial. Mixed race produced one appointment with zero non-subscription payments. Older revision coverage incomplete. |
| A11 | Partial. Revocation and renewal tested. Exact wall-clock expiry during acceptance remains open. |
| A12 | Partial. Callback, route and recording worker checks passed. Legacy UI, admin and CLI retirement open. |
| A13 | Partial. Local ID inquiry, dynamic sends, supersession, blocks and quarantine tested. Missing events and operational monitoring open. |
| A14 | Partial. Logout cleanup, blocked storage and mixed session tests passed. Full tenant and cache matrix open. |
| A15 | Partial. Upgrade twice and restricted worker restart preserved evidence. Full binary rollback and production-shaped cohort open. |
| A16 | Partial. Persian Chromium fixtures exercise both paths. Physical mobile, live integration and accessibility review open. |

Release remains held. Do not deploy. Keep financial shutdown and schema on rollback. Freeze writes and dispatch unless a compatible build is verified. No staging, production, real MinIO, vendor or sustained peak-load certification.

## 19 December — A12 wallet entry points

Parent 0445ed7. Red browser cases reproduced the settings link, four legacy deep links, customer payment form and balance display on a failed bookings read. Removed provider wallet navigation and replaced the old route with a static subscription link. Customer /wallet/ retains booking history, retry, offline aggregate and appointment links without wallet reads, forms or refund retries. Removed obsolete positive wallet purchase tests. The service catalogue loads on its step to keep startup within budget. The notice uses scoped CSS. No performance threshold changed.

Web yarn build, verify (189 operations, 29 routes), typecheck and 110 unit tests passed. Chromium export run before CSS scoping had 283 passes, one development-only skip and four layout failures expecting private chrome on the retired page. Updated those assertions to require no private shell, a visible subscription link and no overflow. All four passed on the final export at 320/768/1280/1920. Thirteen focused cases and one reconnect case also passed there. The complete suite was not repeated after CSS scoping.

A12 remains partial. Booking funds, legacy payment screens, SMS credit purchase, admin and CLI surfaces still require retirement. Keep the financial shutdown on rollback. No live operations.

## 19 December — service navigation follow-up

Full rerun on 3094bc4 exposed a scroll restoration regression after deferred catalogue loading. Chromium restored 628px instead of 500px. Four of five isolated repeats failed. The provider shell already restores the numeric offset, so disable browser scroll anchoring inside the setup scroll container and assert the position after the catalogue is visible.

Final web yarn build, yarn verify, yarn typecheck and yarn test passed (189 operations, 29 route budgets, 110 tests). Five isolated scroll repeats passed. Complete Chromium export suite with four workers passed 287 tests in 2 minutes, skipping only the development effect replay test. Synthetic fixtures include historical finance interactions and do not certify shutdown of all legacy surfaces. A12 and release hold remain open.
