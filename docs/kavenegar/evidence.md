# SMS implementation evidence

Date: 2026-10-21. Baseline HEAD `4c57455` plus existing uncommitted finance/frontend work. Changes were made in the shared working tree; unrelated changes were preserved and no commit or deployment was created.

## Verified locally

- Complete backend `go test -race ./... -count=1` with the existing isolated PostgreSQL at port 15432 passed. Subsequent focused SMS/campaign/identity/migration race tests cover the final SMS changes. `go vet ./...` passed.
- New regressions cover reciprocal paid-booking contacts, encryption and cross-purpose/owner rejection, Persian leap-year/date rendering, same-transaction confirmation/payment combination, obsolete confirmation suppression after rescheduling, one batch for the resulting pair, uncertain batch acceptance with original-ID inquiry, duplicate/reordered vendor identity handling, exact-once credit consumption, earned-wallet vs payout reservation, all-client replay stability, 1,007-client pagination/snapshot completeness, queued campaign cancellation, unused credit obligations, atomic freeze, reserved OTP HTTP capacity, credential-independent accounting identity, installation-specific long SMS IDs, and retry authorization on a later day.
- Migrations 025–033 applied on the isolated integration database. `TestSMSFreshInstallAndUpgradeReplay` independently installs all migrations in a temporary empty schema, checks every checksum and repeats Apply; passed. The test creates/removes only its own temporary schema. Applied 012's pinned hash remains unchanged.
- TypeScript and the production Next.js static build passed. All 11 frontend unit-test files passed.
- `yarn verify` passed the 97-operation contract and all 25 route/export/asset budgets without raising the budget file. SMS history/account panels remain lazy. A small discovery-loader cleanup initializes its API client once and removes redundant pagination/check state to offset shared runtime growth.
- Final export-only SMS/finance/calendar/customer-booking browser suite passed 31 tests, including explicit earned-wallet purchase, complete-audience command selection and final price, delivery vs blocked display, stopped-admission recovery, consent/preview/send and explicit unsubscribe. These intercept the exported frontend with fixture responses and start no app server.
- Local documentation links, JSON task state and `git diff --check` were checked. No raw API key, contact payload or OTP was printed. No live SMS API, money transfer, production migration or deployment was executed.

Reproduction commands are in [verification](verification.md). Backend integration requires the isolated `barbers_test` database; a run without that variable skips database scenarios and is not equivalent evidence.

## Evidence limits and remaining gates

The tests prove local behavior using real PostgreSQL and controlled vendor fixtures. They do not prove actual handset delivery, sender/template permissions, account tariffs/tax/refund semantics, production capacity or merchant settlement.

The live test inputs (consenting provider/customer numbers, sender lines and allowed budget) have been requested. Actual callback encoding/authenticity, service/promotional reach, post-send prices and reversal evidence need account-specific certification. Business contact settings must be populated before reciprocal-contact acceptance. Production migration, backup/key restore, capacity measurement and the observed pilot remain release gates.

The implemented financial views deliberately label unobserved costs and provisional contribution. They do not convert unused credit sales into earned profit or label fixtures as settled vendor accounting. Optional reminders/voice/media/inbound reply campaigns remain outside the initial enabled scope.

[Task state](state.json) records local progress separately from these external gates. [Deployment and operator commands](local-and-release.md) describe the next steps and rollback requirements.
