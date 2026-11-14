# Verification

Current baseline differs materially from committed HEAD. Historical audit results are not current evidence.

- Cached isolated container reports Go 1.26.9. Native Go/Node/Yarn absent from PATH.
- No application servers started. No production mutation or vendor transaction performed.
- Unit, database, browser fixture and live acceptance results must be recorded separately here or in linked worker records.
- New migrations and full release checks remain pending.

## Foundation evidence

- Cached Go1.26.9, Node24.22.0, Yarn4.18.0 verified.
- First broad Go run was invalid as a baseline: concurrent creation of payment_purpose.go briefly caused an undefined-symbol compile failure. Existing route inventory mismatch (98/57 versus110/62) was independently mapped to twelve preexisting notification/detail additions; source-reviewed regression coverage updated, not assertions removed.
- Focused `go test -p 1 -race -count=1 ./internal/admin ./internal/money` and `go vet ./internal/admin ./internal/money` passed; database integration skipped in that invocation (no TEST_DATABASE_URL).
- Initial frontend/theme snapshot:52 unit tests passed, typecheck and static build passed. Later API-backed pricing edits need their own integrated build/browser run.
- Contract generator passed:137 implemented operations;45 historical planned feature groups. Added GET /v1/public/plans has no sale mutations; false sales and pending promotion are explicit.
- Independent source review corrected bonus units, commission rounding and cumulative refund arithmetic; domain package still requires integrated tests.
- Disposable `vaghty-relaunch-test-postgres-20261114` uses loopback25432, tmpfs and synthetic barbers_test credentials. Full serial race suite is running against this fresh isolated DB, not production.

## First fresh PostgreSQL run (not a passing gate)

`go test -p 1 -race -count=1 ./...` against loopback25432 applied migrations through043 and passed root/admin/httpapi/identity/jobs/media/offers/postgres/publicsite/readcache/sms/subscription/migrations packages. Money, notify and shop failed; vet after `&&` was not reached.

Findings: process-death helper pinned only15432; stale provider notification URL expectations; real provider-receipt UI gap; SMS mock assumed send rather than sendarray; lifecycle fixture altered pgx RuntimeParams but reconstructed the old ConnString, losing schema isolation. These are under repair with real behavior assertions retained. Unknown-purpose worker regression was added after this run and needs verification.

Integrated pricing TypeScript/static build passed. Browser run was prevented by artifact-directory ownership; workspace-user retry hit empty Corepack cache with networking disabled. No assertion pass is claimed for either harness attempt. Next run uses installed Next/Playwright binaries directly and persists its export under /tmp/barbers-relaunch-v2/experience/web.

## Focused corrections

- Money suite passed with real PostgreSQL/race after fixing lost search_path and per-test synthetic token isolation; unknown-purpose regression proves neither request nor verify executes and no wallet lot/transfer is created.
- Notify and shop full package race tests passed after wire-fixture and participant-receipt assertions were corrected.
- Latest pure subscription package race tests passed; follow-up campaign persisted-timestamp guard and Persian resolver remain subject to final source check.
- First executed pricing browser run:10 passed,4 failed (null JSON fixture content-type and offline synthetic sessions). Browser harness corrected; no production network/offline guard bypassed. Desktop/mobile light/dark screenshots were inspected. Final combined pricing/provider-receipt build and30 browser checks are running.

## Persistence and HTTP acceptance

Final reviewed migration044, subscription/calendar/store package, HTTP package and migrations package all passed serial Go race tests on isolated PostgreSQL25432. `go vet ./...` passed. Store tests include a real001–043 upgrade preserving existing workspace/checksums, fresh migration/replay, separate nonowner SQL role with FORCE RLS, cross-owner/realm denial, concurrent first-order constraints, immutable snapshot and source checks, finite timestamps, real campaign admission window and temporary-schema shadow denial. Positive subscription capture/refund execution remains unimplemented and unclaimed.

Latest frontend unit52 tests and static build passed with the subscription route. Export budget gate failed (pricing initialJS162788bytes versus160000+2048 ceiling); browser commands after that gate did not run. Other route CSS sizes are being diagnosed before any budget change. Previous combined browser run24/30passed: all14 pricing passed, six provider failures were strict-mode selector collisions with Next's route announcer; scoped selectors corrected.

## Integrated predeployment gate — 14 November

- Full `go test -p 1 -race -count=1 ./... && go vet ./...` passed on isolated PostgreSQL25432, including all new subscription, money-purpose, owner/realm and migration tests. No skipped-DB run is used as integration evidence.
- All46 export browser cases passed:14 pricing,16 provider receipt,16 subscription status. These use intercepted fixtures, not a live payment vendor.
- Latest frontend units54/54 and TypeScript passed after exact money-formatter extraction. Final production export/performance gate remains pending until recorded below.
- Deployment-script recovery tests pass, including app/maintenance rollback and paired admin image rollback.
- Production read-only schema inventory showed041 as its last applied migration.042 changes the device key, so a tested041/042-compatible fallback binary is required before promotion. Historical production image alone is not a safe backend rollback after042.
- User explicitly authorized committing/pushing and deploying completed changes. This does not turn pending V2 cards into completed features.

Production-image build (pinned dependencies, not symlinked audit toolchain) measured booking initial JS166427bytes. Provider-only validation was moved to its lazy module, reducing130bytes. The remaining327bytes above the previous budget+tolerance reflect the added realm dispatcher and existing booking history/leave protection. The booking-only JS budget increases512bytes (164052→164564); global tolerance and other existing route budgets are unchanged. This is an explicit accepted payload cost, not a performance pass claimed before measurement.
