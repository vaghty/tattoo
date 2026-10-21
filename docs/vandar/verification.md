# Finance v1 verification — 2026-10-21

Environment: local isolated PostgreSQL 17 / Redis 7 test containers. No app
server was started by the agent. Browser tests intercepted static export/API
fixtures; backend integration tests used real PostgreSQL. No Vandar requests,
real paid KYC checks, live transfers or production deployment were performed.

## Completed checks

| Check | Result |
|---|---|
| `go test -race ./... -count=1` with isolated `TEST_DATABASE_URL` | Passed all packages, including migration upgrade/checksum and process-death suites |
| Subsequent finance race suite and focused simulator-configuration checks | Passed |
| `go vet ./...` | Passed |
| `yarn typecheck` and production `yarn build` | Passed; 27 static pages generated |
| `yarn test` | 11 test files passed |
| `yarn verify` | Generated API contracts and static per-route budgets passed; 90 operations |
| Export-only money, payment-polling, booking-funds-recovery, read-identity and session specs | 49 browser cases passed |
| Simulator infrastructure, migrations and local `preflight` | Passed; own 35432/36379 services |
| Empty simulator `money report` | Zero journal sum, balance mismatches and stale operations; no external statements imported |
| Finance key validation | Exactly one 32-byte Base64 key; `.env` permissions 0600; value never displayed |
| `git diff --check` | Passed |

The full race run covers existing duplicate capture/callback, cancellation,
freeze, minimum DB-pool, credential rotation and worker process-death cases.
Added finance cases cover:

- Provider purchased funds cannot become earned income; SMS spending and
  source-refund returns stay in the purchased bucket.
- A lost token response never creates another request; an audited recovered
  token credits once through normal verification.
- Journal replay rejects different content for an existing transfer ID.
- Jalali leap-day, invalid month/day and future-birthday boundaries.
- Strict scalar syntax, integral Rial conversion and duplicate payout children.
- Explicit Shahkar mismatch versus missing identity evidence.
- Paid identity-check success survives a later safe-to-retry IBAN outage.
- Statement replay/cursor/refresh is idempotent, discards sensitive fields and
  does not create money.
- Multi-page refunds resume after a fresh Store instance and conserve principal.
- Cancel-before-submission restores exactly once; submitted transfers cannot
  be locally canceled/released.
- A 24-command concurrent refund burst has exactly 10 successes against ten
  requests' worth of funds, with no overspend.
- Request spacing is shared by independent Store instances for one merchant.
- Audited review recovery inquires under the original outgoing ID without a
  second submit.

## Test-environment findings

Two restricted-sandbox production builds produced empty output from Next's
TypeScript `--showConfig` child process. Direct TypeScript configuration output
was valid JSON; the unchanged production build passed when run outside that
process sandbox. No compiler checks were disabled and no dependency patched.

A new inline OTP regression exposed duplicate local/broadcast session events
canceling profile revalidation. Session activity now includes an in-flight
profile check; explicit renewal revalidates identity while preserving same-actor
drafts. Changed identities/memberships still clear private state.

The previous 40 ms timeout test could expire before reaching the gateway under
the race detector. It now waits at a gateway-entry barrier before canceling the
attempt. Vendor fixture responses now include documented child transaction IDs
and IBANs so stricter validation is exercised rather than bypassed.

## Scope of this evidence

These results establish local code invariants and browser behavior. They do not
certify current credentials, merchant entitlements, refund currency, callback
registration, real Iranian bank/identity behavior, production capacity, a real
backup restore, or absence of all bugs. Complete the live gates in
[the runbook](local-and-release.md) before production admission. The broader
[implementation plan](implementation.md) intentionally retains deferred cards.
