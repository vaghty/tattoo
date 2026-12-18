# Vaghty two-business-type implementation ledger
Base: `7792485d6b03faa7b358fd83ae707c341a421378`; feature branch `feature/vaghty-two-business-types`. No production writes, deployments, real charges or sending.

| Phase | State | Evidence / next action |
|---|---|---|
| 0 Inventory and baseline | PARTIAL | PHASE-0.md, base-inventory.tsv, VERIFICATION.md; current static and browser checks captured. Full PG baseline and approved real-shaped cohort still outstanding. |
| 1 Additive expansion and report-only policy | PARTIAL | Migration 074 and pure business policy tested, plus Services navigation regressions. Runtime report-only observation, new contract projection and shared typed navigation not wired. No enforcement enabled. |
| 2 Subscription-only money | PENDING | Real PG fake gateway race, historical callbacks, global flags. |
| 3 Typed registration and lock | PENDING | Paid gate, stale sessions and private operations, expiry. |
| 4 Atomic payment-free booking | PENDING | Overlap, latest revisions and idempotent finalization. |
| 5 Salon | PENDING | Service visibility, duration, optional pricing, custom switch. |
| 6 Tattoo | PENDING | Versioned form and secure mandatory reference image. |
| 7 Notifications | PENDING | Outbox/reminders and dynamic SMS with no non-OTP Lookup. |
| 8 Legacy commerce retirement | PENDING | Finance cutover rehearsal, unresolved obligations, zero forbidden calls. |
| 9 Release hardening | PENDING | Security, legacy fixture rollback, performance, mobile, deployment readiness. |

A01–A16 are not passed. A01/A02/A03/A04/A05/A06/A07/A08/A09/A10/A11/A12/A13/A14/A15/A16 each needs its roadmap test and recorded output; this ledger cannot mark a whole acceptance criterion based on a subset or an upstream baseline test.

Local: isolated branch and synthetic-only tests. Staging: not deployed or exercised. Production: unchanged; release SHA not verified. Rollback must preserve committed scheduling/financial history and use a payment-safe compatible artifact, not restore an older database over newer work.
