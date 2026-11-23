# Admin v2 release decision

**Hold production deployment.** This working tree implements a subset of v2. Reference and working-tree base are a07a192cbefe454581fafc463978155640410a34. This work did not deploy an image. The production SHA has not been verified.

## Delivered behavior

* Business detail opens a focused profile editor. A single correction preserves unrelated JSON fields and avoids publication and scheduling transitions. Feature enablement, explicit super-admin permission, MFA, row version, idempotency and a redacted atomic audit protect the command. Existing management screens continue to call their original routes.
* The business directory filters by registration day in Tehran. Both directory and detail render unknown publication state distinctly.
* Grant history pages include source, effective dates, persisted state, current effectiveness and version. The existing manual Pro action rechecks authorization before replay. Scheduling, extension and cancellation are pending.
* Global search includes exact transaction references under finance.read. Results lead to the filtered transaction directory.
* /monitoring queries private Prometheus through the admin backend when enabled. It reports heartbeat freshness, throughput, errors and p50/p95/p99 duration. P95 warning and recovery fixtures are included.
* Migration 050 adds two query indexes. Migration 051 adds nullable redacted change metadata to audit_entries. Neither migration grants privileges.

## Environment and evidence

The inspected local runtime was at migration 046 with app revision label f810e10. Its admin image lacks a revision label. All candidate database tests used the isolated audit PostgreSQL instance. The checked-out admin was built with the locked dependencies and pinned Node image. Browser sessions use fixture responses and the static export.

The reference admin export passed its seven unit tests, lint, build and typecheck. Its 19 Chromium scenarios produced 17 passes and two mobile failures. In the isolated network the offline status banner intercepted taps on the menu trigger. The candidate reserves space for this banner and lets pointer events reach the toolbar.

The restricted-role database test verified one profile mutation and one audit after replay, stale-write rejection, exact JSON preservation and grant-history access. A separate test verified the corrected field through shop.Store.PublicUsername and shop.Store.Get and verified rejection of replay after MFA expiry. Exact external transaction lookup and amount text passed for the finance and super-admin principals. Agent isolation and private datasource parser tests are in the candidate suite.

The candidate Prometheus rules passed promtool test rules, including delayed p95 firing and recovery. Admin environment tests yielded four passes and one environment-dependent skip.

During development a check ran against a changing Go source mount and reported a missing method. An intermediate migration check caught a changed checksum for 050. The audit column was moved to 051, retaining the original applied 050 checksum.

## Performance

A PostgreSQL fixture of 100,000 grant IDs across 1,000 businesses exercised the (business_id, id DESC) keyset index. A 21-row page used an index-only scan with 21 heap fetches. Planning took 0.627 ms and execution took 0.219 ms for that single query. This isolates the cursor predicate. It excludes HTTP, session checks, audit, total count, RLS overhead and concurrent load. Representative API and navigation p95 remain unmeasured.

## Rollout and rollback

1. Record deployed application and admin image digests, revision labels, live migration checksums and a verified backup restore point. Use staging first. Run the repository migration task and restricted-role provisioning with the candidate images. Migration 050 takes ordinary PostgreSQL index-build locks. Measure table size and schedule an appropriate maintenance window; the lock acquisition timeout is three seconds.
2. Deploy the matched API and admin images with ADMIN_PROFILE_CORRECTIONS_ENABLED=false and ADMIN_MONITORING_ENABLED=false. Verify real staff MFA, CSRF, allowlist and the restricted database role. Confirm normal provider booking and agent login in staging. Enable the profile flag only after successful correction, audit drill-down and public readback. Enable monitoring only on the private Compose network after testing live samples and datasource loss.
3. To roll back the features, disable both flags and recreate the app. Restore the recorded previous admin/API image digests and monitoring rule file. Check the old build against the additive schema and run the normal smoke flows. Keep migration history and append-only correction evidence. A business correction can be reversed by submitting the previous verified value as a new correction with the current version and a new reason.
4. The prior binaries can run with the indexes and nullable column present. A separate reviewed forward migration may drop the optional indexes. Preserve change_summary data for the audit retention period. A database snapshot restore is a disaster-recovery operation requiring reconciliation of intervening bookings and money events.

## Remaining acceptance work

Full business workspace tabs and lifecycle workflows, richer directory filters, subscription conflict/renewal semantics, complete booking and finance timelines, period analytics and SQL fixture reconciliation are incomplete. Monitoring lacks separate admin/public RED, full infrastructure coverage, a service/alert feed, alert delivery and live outage proof. Enforcement, exceptional identity disclosure and financial execution require approved policy.

Staging E2E, representative load, comprehensive accessibility verification, live observability and production smoke evidence are outstanding. No production readiness certificate or deployment is issued.

## Final local checks

| Check | Result |
|---|---|
| Exact reference Go tests with PostgreSQL and go vet ./... | Passed |
| Candidate Go tests with PostgreSQL and go vet ./... | Passed |
| Admin unit tests | 8 passed |
| Admin ESLint, production webpack build, static export and TypeScript check | Passed |
| Final fixture Chromium suite | 21 passed in 1.9 minutes |
| Mobile/accessibility scenarios | Passed for RTL fit, dark mode, reduced motion, keyboard dialog access, drawer focus containment, Escape and focus restoration |
| Migration immutability and fresh/upgrade test suites | Passed in final Go run |
| Alert rules | promtool test rules passed |

The browser suite covers the corrected public-name form, its audit link, unavailable monitoring data, agent navigation and existing booking investigation. The separate database tests exercise domain persistence and public/provider projections. Joining these layers in staging with real authentication remains open.

Fixture screenshots are saved alongside this report. [Business profile correction](screenshots/business-workspace.png), [monitoring outage](screenshots/monitoring-unavailable.png), [mobile dark mode](screenshots/mobile-dark.png).

An isolated OTLP ingestion check also passed using the pinned Alloy and Prometheus containers and repository configs. After Alloy's receiver became ready, the fixture's runtime timestamp, traffic rate, zero-error percentage and 95 ms p95 were queryable in Prometheus. No test ports were published. This verifies the collector path with controlled inputs.

## Admin frontend deployment, 2026-11-23

The admin frontend and branded PWA were promoted independently of the shared API. The first frontend image used commit 95b68978e6f8a9a3f931211c9112d14e355e2f1a. Public HTTPS checks verified the manifest, SVG, ordinary and maskable PNGs, Apple touch icon and service worker against the release source. The admin session endpoint returned 401 without credentials and the public application readiness endpoint returned 200. The earlier hold applies to the full backend/database rollout. The shared production API and catalogue were outside this promotion.
