# Pre-080 integrated source compatibility — 2026-12-24 UTC

This is a release-blocking compatibility finding, not a rollback approval. The previous **integrated source** tree was `9016f50823f48af8a96d95f3da88f184b50852d2` (commit `1e02f0fefd8a6332fd81f0e02ff5fb13d22b0a2b`), not proven prior deployed artifact/main. Candidate tested source `77bb758665e70acb6e668ce3d967339ae606fe49` / `769e0b1c0904bac3bd97b8e563e0b48b0a0c8c4a` includes additive migration 080. The exact old/current API source copies were hash-verified (435/446 tracked API files, exactly one test-only fixture file added to each, no drift or missing source). Both compiled with Go1.26.12 and `go test -race -p 1 -count=1 -v` on the same freshly initialized isolated loopback PostgreSQL17.12 SCRAM fixture. This is intentionally a source-level forward-schema compatibility test, not a signed previous-container, production role, paired restore, or real vendor test. No production data, secrets, real SMS or transactions; only the repo's owned synthetic simulation.

| Observation | Actual result |
|---|---|
| New source fixture | Migration 080 applied; two typed studio appointments and two legacy fixture rows created |
| Old embedded readiness | Passes expanded schema (tolerates extra migration) |
| Old calendar read | Reads typed row, empty service ID, Persian label, 45-minute duration, payment mode none; lacks new type discriminator |
| Old typed Move and Progress | Both rejected by deferred P0TAT at commit; versions, outbox event rows, and command_results unchanged |
| Old owner typed cancellation | Succeeds, as intended cancellation exemption |
| Old legacy Move | Succeeds |
| Old scheduling-only Progress against synthetic historical in-progress receipt | **Incompatible: erases prior offline/collected 125000 to 0** (reproduced), contrary to required historical amount preservation |

Both explicit test cases pass because they assert observed compatibility **and failure conditions**, not because old binary is suitable for rollback. Log SHA256 `97e5c7c7e0ebfcb6eabc6092fe3e6c5f7ec6c084bb8ed5da87e0d3deefed7e53`. Fixture source and source inventory receipts accompany this report. Actual PG clean shutdown verified. Previous binary not approved; retain 080 checksum and require a compatible finance-safe rollback artifact or owner-approved forward-only recovery plan plus isolated rehearsal before release. Never remove triggers or weaken privileges to make an older binary work. Readiness alone is insufficient. Production-role matrix is a distinct unresolved gate.

## Production role source audit (no live access)

Exact current `deploy/production/compose.yaml` configures `DATABASE_URL` user `vaghty` for both app and migrations, and calls the existing stateful-recovery image with preserved PostgreSQL17 PGDATA. Its `POSTGRES_USER: vaghty` is a bootstrap/recovery configuration, not proof of actual current role attributes on the already-existing database. The admin service is separately configured through `ADMIN_DATABASE_URL_FILE`; no contents accessed. Migration 045 enables and forces RLS on appointments and shop_events and has admin-qualified policies, with provider-specific business read/update and payment read policies but no general provider insert for appointments. Prior actual constrained fixture already rejected both legacy and typed appointment inserts with 42501. This confirms the role admission blocker, not proof of live insecurity; actual staging role/ownership/grants and service separation must be documented and tested by the authorized hosting operator. No production role changes, privilege elevation or policy widening.

## Hosted CI fresh readback

At continuation start, exact docs head `e034f225f4bdd95d1ca6a62709320404bfdd0190`, source head `77bb758665e70acb6e668ce3d967339ae606fe49`, and main/dev compared identical with prior pins. Runs `51675088626` and `51674891712` both failed; all eight jobs reported zero steps and representative verify logs returned BlobNotFound 404. No evidence of actual runner start or source failure. Do not retry repeatedly or claim CI passed. Trusted runner remains external blocked.
