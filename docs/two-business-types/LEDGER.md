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
