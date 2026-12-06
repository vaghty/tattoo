# Wave 1 implementation checkpoint — local verification only

Reviewed baseline: `b7e59107a5308ea25e8ea3ec4e5bdfac1f4fa3e1`. Changes are on
[hardening/wave-1-booking-integrity](https://github.com/vaghty/barbers/tree/hardening/wave-1-booking-integrity),
not on `dev` or in production. No hosted Actions, deployment, live service or
vendor acceptance is represented for this candidate. This is a partial wave
checkpoint; the original task and acceptance ledger are unchanged.

| Package slice | Implemented or verified | Checkpoint outcome and remainder |
|---|---|---|
| D05 provider move | Source appointment must still be confirmed and not started when the transaction holds its row lock; original start is rechecked at the guarded update. Duration, terms and funds remain unchanged. No migration or transition rewrite. | Targeted race run passed both regressions five times each. Pinned old code accepted the started move; the paid control passed. Funded occupied-destination rollback, one winner across concurrent edits, and idempotent replay after start were assessed. Broad shop/offers/money race suite: 212 passing test/subtest results, no failures or skips. A second test observed an actual PostgreSQL row lock held past the original start: the old code returned 200, while the fix denied the moved row in all three fresh runs; each pre-start control passed. Physical drag UX not tested. |
| FSEC04/D06 routing | Keep the generic no-store booking shell on the validated historical host for appointment/request receipts. Existing APIs still authorize the read. Preserve one explicit `custom=1` on public canonical redirects, and distinguish one empty request selector from a receipt. | Seven new behavior assertions failed on unmodified baseline routing. Final tests: 22 top-level plus 63 subtests passed under Go race and isolated PostgreSQL, no failures or skips, and Go vet passed for the routed packages. Covered retained aliases, revoked/disabled branding, unpublished business and custom booking. Full host/edge/client matrix and physical browser/device acceptance stay open. |
| C01 historical upgrade | Test-only exercise of migrations 001–062 plus seeded legacy records, then official migration runner, checksum check and reapply. Existing applied SQL was not modified. | Three race-enabled fixture runs passed. Historical claim timestamp and original owner survived, path-only names remained intact, and a conflicting ordinary claim had no effect. This is not a realistic-size staging migration, release rollback, or proof of blanket SQL authority. |
| J01 photo normalization | Test-only JPEG comment and PNG text metadata fixtures verified through the normal decoder/encoder. | Both formats preserved decoded size and stripped the embedded synthetic note; each passed three times under the race detector. The object-backed lifecycle test separately proved that a still-linked photo becomes unavailable to public GET, HEAD and normal byte-range requests immediately after unpublish; its owner retains access and republish restores the same bytes. PostgreSQL and an isolated S3-compatible Moto fake only; no physical object-service or staging acceptance. |

## Background work and customer messaging

- **I01/D03:** Booked a normal synthetic unpaid hold and simulated loss of
  worker ownership after its expiration committed but before acknowledgment.
  After a deterministic fixture lease expiry, the new worker reclaimed the
  same durable job; old acknowledgment was rejected, and replay did not
  produce a second domain version/effect. Five repeated race cases and
  seven relevant compatibility tests passed. No literal crash of an app
  worker, vendor delivery, or operator redrive is inferred from this test.
- **I05:** An unclassified SMS vendor outcome no longer aborts processing
  of other recipients in the same batch or attempts to persist a state the
  database rejects. The original submit ID and reserve stay intact for
  inquiry; the ordinary single-recipient path defers without resubmitting
  unknown work. Two new baseline regressions failed with SQLSTATE 23514.
  The fixed campaign, SMS and notification race run passed 44 top-level
  tests and 29 subtests, no skips. Fake paid-credit recovery was covered;
  live vendor, consent race and the mixed-unknown Pro allowance case
  were not executed.

- **I05 single-recipient cancellation race:** A worker must win the queued
  row claim before authorizing budget or invoking its sender. PostgreSQL
  forced two ordinary commands through the same fixture row: old code
  attempted one fake send and one budget authorization after cancellation
  won, fixed code did neither. The submit-wins control recovered by
  inquiry exactly once. Targeted Go race for campaign/SMS/notifications:
  46 top-level tests and 29 subtests passed, no skips. This compatibility
  path test does not show real traffic or change the current batch policy.

## Financial evidence readiness

E04 adds an explicit operator JSON diagnostic only. Collections and outgoing
are reported as `not_assessed`, with null discrepancy counts when coverage
is not established. The existing one-way legacy indicator and exit behavior
remain unchanged. The importer persists merchant-keyed observations, but
does not persist an authoritative complete posting window, transaction
direction/timestamp or internal merchant binding; a successful import or
an EOF does not supply these facts. Nine read-only-report scenarios against
new, incomplete, stale and revised synthetic observations passed. The full
money package passed 75 top-level tests and 63 subtests with Go race and no
skips. This did not deliver an authoritative two-way feed, change alerts
or schedule, or move any funds. Full E04 remains open until the approved
provider contract and complete statement evidence exist.

## Integrated race verification

[Candidate d9f0b75](https://github.com/vaghty/barbers/commit/d9f0b75a25d3eeb51530af04574e888516054fd8)
was verified byte-for-byte against Git tree
`f8a41e9990f62d2b6739a671c72a191dd75a2491`. The expanded isolated run used
Go 1.26.11, PostgreSQL 17.12 and a disposable loopback S3-compatible Moto
5.2.6 fixture. `go test -race -p 1 -count=1 -json -coverprofile=coverage.out ./...`
passed: **376 top-level tests, 946 subtests, 21 packages; zero failures or
skips**. `go vet ./...` also passed. [Package counts and coverage](go-race-d9f0b75.csv)
report **55.7% aggregate statement coverage**, below the proposed 80% target.
The earlier code cut `4205baf` passed 1,306 test/subtest events at 55.3%
coverage and skipped the object test with no S3 fixture. The named
`TestMinIOMediaMigrationAndVideo` ran on Moto in the expanded run; this is
**not** a real MinIO, storage topology, browser, or production verdict.

Examples of existing defensive checks executed in the expanded suite:
`TestSecurityBoundaryPrivateRouteInventory`, provider ownership and private
attachment checks, `TestProtectedOTPExpiryAttemptsAndReplay`, per-IP and
per-phone OTP limit checks, `TestAdminHTTPRealmNetworkMFAAndAuditBoundaries`,
and `TestAgentReadScopeUsesRevalidatedStaffIdentity`. These synthetic
tests do not establish exhaustive single-endpoint authorization, deployed
role grants or approved staging scan results. New commits do not inherit
this verification automatically.

See the [FSEC07 credential rotation preflight](credential-readiness.md) for
source-verified boundaries and the outstanding operator drill.

## Rollback and unmet gates

The posted source slices are independently revertible; database schemas and
historic SQL files are unchanged. Reverting the move or receipt commit restores
the previously observed regression, so treat reversion as a rollback, not a
permanent remedy. Do not edit historical data or reset the database.

C02 lock-order/concurrent stress, D02 across actual replicas, the remainder of
D01/D03/E01–E05/FSEC01–FSEC05/FSEC07/I01/I05/J01, and the broader live and
release gates remain governed by the master specification and detailed ledger.
A successful fixture or an unchanged accessor does not close an entire work
package. No DNS, flags, PSP/SMS, billing, production records or credentials
were changed.
