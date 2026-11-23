# Launch ledger

Baseline d2beb887ca11ba4f7dc83db7e06c47b71a3d13e3. All implementation rows are open. Root owns migrations, shared API contracts, integration and release decisions. Acceptance applies to the integrated version. Evidence belongs in evidence/<ID>.md with tested revision and exit codes.

| ID | Depends on | Owner and files | Acceptance and principal risk |
|---|---|---|---|
| P0 | — | Root, operations, verification · 00-audit.md | Compare live images, schema, route inventory and source. Count historical Basic obligations using a consistent read-only snapshot. Record unknowns and approve recovery plan before rollout. |
| P0-INV | P0 schema inspection | Verification · scripts/subscription-inventory.sql | Read-only aggregate inventory of legacy offers/orders/captures/grants, including pending and unexpired rights. Exercise query against disposable PostgreSQL. |
| P1 | P0 and transition decision | Billing · api/internal/subscription, api/internal/httpapi/plans.go | Exactly two plans, 9900000 rial monthly Pro, stale Basic sales denied. Verify legacy receipt and obligation preservation, price snapshots, negative authorization, expiry and concurrent renewals in real PostgreSQL. |
| P2 | P1 | Media · api/internal/media, api/internal/httpapi/media.go | Versioned gallery with one cover, cross-tenant rejection, private MinIO variants, checksum dual-read/backfill and rollback. Restore objects and database together. |
| P3 | P1 | Booking · api/internal/shop/booking.go, web/components/booking | Both actors confirm latest revision, concurrent acceptance takes one short hold, expired offer cannot capture. Exercise manual booking conflict and mid-flow lapse. |
| P4 | P1, P3 | Money · api/internal/money, web/components/subscription | Verified capture grants one term, separates platform revenue, preserves owed payouts and refunds. Reconcile duplicates and unknown outcomes. Live merchant approval required. |
| P5a | P1,P2,P4 | Admin · api/internal/admin, admin/components | Audited provisioning, OTP claim, scoped agent Pro QR and verified attribution. Test concurrent claims, wrong roles and revoked codes. |
| P5b | P0 CRM and URL audit | CRM · web/components/provider/contact-import.tsx and share UI | Select eligible rows, 100-row batches, resume and dedupe through 10k. Verify file fallback, canonical QR, PDF shaping and printed scan. |
| P6 | P3,P4,P5a,P5b | Notifications · api/internal/notify, api/internal/sms, api/internal/push | Durable per-recipient dedupe, recovery from unknown delivery and real consenting handset receipts. Complete reachable-action audit. |
| P7 | P1–P6 | Verification · web/e2e, admin, deploy/monitoring | Pass unit, race, tenancy, browser, device, security, representative load/burst/soak and restore/rollback gates in isolation. Measure latency and errors at stated load. |
| P8 | P7 and owner approvals | Root · deploy, scripts/release.sh | Promote verified immutable digests, check readiness, MFA and critical journeys. Record receipts and observation window. Only approved cleanup. |

## Decisions for the Phase 0 exit

- Adopt the PRD v3 commercial contract for future development. The earlier four paid Basic offers in api/internal/subscription/catalogue.go remain valid historical snapshots. Keep activation off until enforcement and financial acceptance pass.
- Reuse the Asia/Tehran Persian-month resolver in api/internal/subscription/calendar.go for the proposed Pro term. Confirm clamping, tax presentation and reversal terms with the founder before accepting purchases.
- Recheck legacy orders, captures and grants at cutover. If any exist, preserve their terms and stop promotion pending explicit transition approval. Independently preserve booking holds, captured deposits, statement access, refunds and payout obligations regardless of subscription count.
- Root requires a rehearsed restore and compatible image rollback before production changes. Monitor the deployment by image digest. Request vendor secrets through restricted mounts at activation.

## Current disposition

P0-INV implemented and reviewed against migration 044. Two isolated PostgreSQL fixture scenarios passed, zero skipped. See [inventory verification](evidence/P0-INV.md). P0 remains open for full action-level verification, admin build provenance, host inventory, operational baseline and approval of the migration/rollout plan. [Live baseline](evidence/P0-OPS.md) and [release test baseline](evidence/P0-CI.md) record the scope of completed checks. P1–P8 await their listed dependencies.

Release tooling now builds both images from a single commit archive and validates running admin image identity during paired promotion. See [test evidence](evidence/P0-CI.md). The inactive Phase 1 price contract has a [focused test record](evidence/P1-catalogue.md). Database enforcement, migration approval and release rehearsal remain open.

The isolated PostgreSQL 17 restore rehearsal now covers an actual synthetic booking, deposit escrow, balanced journal and source allocation in addition to catalogue, media references and audit data. [Reproduction procedure and checked amounts](evidence/P0-RESTORE.md). Encrypted off-host recovery remains open.

Migration 047 rejects a stale binary inserting an order under the November 14 paid Basic catalogue. Its pre/post migration regression preserves a historical invoice and capture ([evidence](evidence/P1-retired-sales.md)). The paired baseline image rehearsal uses commit 85d287d; a newer integrated pricing/entitlement candidate must be built and verified before promotion.

Paired Phase 0 images built and passed startup/readiness on the isolated staging network ([image evidence](evidence/P0-images.md)). Both were derived from 85d287d. Public/provider pricing changes remain in the working tree pending complete integrated verification. The focused public pricing suite passed 13 browser cases with intercepted responses.
