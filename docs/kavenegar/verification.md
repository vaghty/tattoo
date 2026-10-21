# Verification, acceptance and operations

## Evidence levels

Record separately: static/source review, unit/fake-vendor tests, real PostgreSQL integration, export-only browser fixtures, user-run end-to-end staging, real handset/vendor billing, and production pilot. A mock delivery or debug-mode result is never live delivery evidence. This planning task performed source/docs review only; it did not run implementation tests or send SMS.

## Required test matrix

| Area | Cases | Required assertion |
|---|---|---|
| Event atomicity | Commit/rollback, retry, concurrent version updates, trigger plus application producer | One semantic event and correct role deliveries; none from rollback |
| Appointment lifecycle | Manual/online create, both cancellation actors, move/drag conflict, in-progress, completion | Both parties see same authoritative facts; no stale reminders |
| Payment/contact | Wallet/deposit/full/split/balance payments, duplicate callback, mock, late payment, zero-deposit, cancellation race | Only real positive booking allocation releases contacts; no private provider phone leak |
| Unicode/pricing | 0/1/70/71/134/135 UTF-16 units, emoji/surrogate pairs, ZWNJ, long Persian names, footer/link expansion | Final rendered segment count exact; credits = sum of recipient segments |
| Purchase money | Direct payment, purchased wallet, earned wallet, failed/unknown capture, retry changed payload | One lot, exact price, immutable balanced transfer, original provenance retained |
| Concurrency | Purchase vs payout/refund, simultaneous campaigns, duplicate finalization | No negative balance, double consumption, double release or funding reuse |
| Batch transport | 200/201 boundaries, reordered/missing entries, partial success, duplicate receptor, malformed response | Each recipient independently mapped or quarantined; no batch-wide accidental refund |
| Process death | Before submission authorization, after authorization, after vendor acceptance, before result commit | Known unsent may resume; potentially sent only inquired with original identity |
| Delivery status | Every documented state, unknown state, 100 within/after window, conflicting terminals | Accepted ≠ delivered; unknown ≠ failed; immutable observation evidence |
| Cost | Lost response, cost null vs zero, refund 13/14, fees/taxes, manual send/top-up, truncated outbox | Accurate attributed or visibly incomplete cost; no fabricated profit |
| Consent/tenancy | All-client selection, dedup, opt-out race, archive, changed phone, line blocks, different provider/realm | No unauthorized audience or opt-out bypass; no cross-tenant history |
| Security | Key in HTTP URL errors/traces, OTP redaction, encrypted bodies, malicious callback, link preview, CSV formula content | No secret/PII leakage; callbacks cannot mint money; exports safe if added |
| Operations | Missing key, bad sender, debug mode, resend setting, insufficient funds, rate restriction, freeze/resume | Purpose stops safely; inquiry and paid obligations continue |
| Client recovery | Refresh/tab change/slow network, stale quote, failed purchase, ambiguous command, disabled sending | User sees truthful state; same command identity retained |
| Scale | 10,000 recipients, 200-item batches, simultaneous OTP/appointments, multiple workers | Bounded memory/connections, global quotas, no priority starvation; workload recorded |
| Restore/rollback | DB + encryption-key restore, old/new worker coexistence fencing, retained unknowns | Recovery resumes without resending previously authorized sends |

For load tests, inject a realistic fake-vendor latency distribution and failures; capture queue-age percentiles, throughput, memory, DB connection occupancy and lock waits. Candidate scenario: a 10,000-recipient campaign while processing 20 transactional events/minute and 10 OTP requests/minute. This is a test workload, not a production capacity claim. Repeat with two application replicas to test global rather than per-process limits.

## Local implementation checks

Run at the appropriate card, once code exists. Use the existing isolated test database and record skipped tests; no agent-started app servers. Examples follow repository commands and must be adjusted to actual added package names:

```sh
# From api/, configured isolated TEST_DATABASE_URL required for integration tests:
go test ./internal/sms ./internal/campaign ./internal/money ./internal/shop ./internal/httpapi ./migrations -count=1
go test -race ./... -count=1
go vet ./...

# From web/:
yarn typecheck
yarn test
yarn build
yarn verify
PLAYWRIGHT_EXPORT=1 yarn playwright test --config playwright.existing.config.ts campaign-recovery.spec.ts money.spec.ts
```

Add notification/campaign-specific browser specs and update the invocation when implemented. Contract generation/verification must match the repository's existing scripts. `git diff --check` and scoped review ensure applied migrations and unrelated changes were preserved. Use an already user-started app or CI for real browser/API integration; export fixtures alone do not test real backend authorization.

## Live acceptance record

For every live case, record environment/account alias, build/schema version, enabled flags, approved consenting phone aliases (not raw phone in shared docs), sender/template version, exact purpose and allowed budget, event/purchase/delivery IDs, vendor IDs, reported cost, receipt timestamps, outcome, panel reconciliation and operator. Keep sensitive evidence in restricted storage.

Required live cases:

1. OTP reaches an authorized handset; campaign saturation does not delay it beyond the measured budget.
2. New appointment, cancellation and reschedule reach provider and customer with matching facts; long Persian name renders correctly.
3. Positive booking deposit/wallet payment releases correct reciprocal contacts once; pending/failed/late-to-expired payment does not falsely confirm a booking.
4. Consented campaign batch reaches permitted recipients; blocked number remains blocked; opt-out prevents subsequent campaign delivery.
5. One multipart message's vendor cost matches observed account pricing; actual vs estimated totals and source attribution are correct.
6. Controlled ambiguous timeout is investigated with original identity; never deliberately create duplicate live sends to test “retry”.
7. Verified direct and wallet credit purchases reconcile with provider balances and platform ledger; actual fees are recorded.
8. Manual panel top-up reconciles bank receipt, vendor credited balance and reporting; vendor refunds are attributed without duplicate adjustments.
9. Submission freeze/resume preserves pending obligations and recovery; low-balance drill is simulated where exhausting live funds would disrupt users.
10. Backup restore demonstrates retained local IDs, unknown-state recovery and encryption keys; no historical send replay.

## Monitoring and proposed initial alerts

- Transactional queue age >120 seconds for 5 minutes: alert; missed-event reconciliation compares committed events against delivery fanout.
- Unknown submission >15 minutes: warning; approaching 10 hours: urgent recovery; 11 hours: review with named owner. Known-ID inquiries approaching 48 hours need escalation before evidence expires.
- Panel runway <24 hours: warning; <6 hours or insufficient reserved transactional budget: critical. Adjust thresholds to actual manual top-up lead time and observed consumption.
- Repeated 403/416/418/429/451 or invalid template: purpose/account alert with sanitized identifiers.
- Nonzero ledger imbalance, duplicated local IDs, unexplained panel delta, unallocated credit consumption or missing cost beyond reconciliation SLA: finance alert. Never patch balances automatically.
- Delivery failure/blocked rate spikes by route/operator/template; report denominator and minimum sample, not a raw percentage from one message.
- Worker lease conflicts, queue depth, batch utilization, request latency, callback duplicates, DB pool pressure and inquiry lag. Metrics labels contain purpose/status/route, not phone/customer IDs or high-cardinality message text.

## Operator runbooks to implement

| Incident | Action / recovery |
|---|---|
| Panel funds low | Pause bulk; verify balance timestamp, review queued estimate and reserve; manually top up, attach receipt, verify credited amount, resume gradually. |
| Timeout/unknown | Keep credits reserved; inquire original local ID/message ID; retain first submission deadline. At cutoff assign review, never “retry all”. |
| Sender/template/IP/key failure | Freeze affected submissions; correct configuration via approved operator process; inquiry remains available wherever credentials permit. No alternate promotional bypass. |
| Status/cost callback spoof | Ignore unverified assertions; rate-limit; use authenticated inquiry. No financial edits based on callback alone. |
| Unexplained panel spend | Compare per-message costs, OTP/transactional logs, manual panel activity and verified top-ups; quarantine discrepancy; obtain vendor export if necessary. |
| Recipient complaint/opt-out | Apply appropriate business/line suppression immediately, stop unsent authorized-as-not-yet-submitted work, preserve audit. Do not revoke an already accepted SMS claim. |
| Price increases above margin floor | Alert and pause new campaign submissions if reserve is inadequate; preserve purchased credit entitlement. Record a future-sale policy change rather than retroactively repricing credits. |
| Deployment rollback | Freeze/fence old submitting workers; deploy compatible reader/recovery code; retain additive schema, reservations and costs. Never roll back by deleting delivery history. |

Flags should independently control credit-sale admission, campaign submission, transactional submission, optional reminders and callbacks. Add a durable account/purpose submission freeze with versioned operator audit; environment flags alone do not instantaneously stop all replicas. The cutoff is committed send authorization: work authorized before freeze may still reach the vendor. Inquiry must not be coupled to new-send flags.

## Definition of done

All K01–K15 applicable gates have evidence; production policy and approved templates are versioned; every required lifecycle event reaches both intended parties in controlled live proof; contact-sharing rules are verified; both credit funding paths work; selected/all-eligible audiences are complete and bounded; remaining credits and per-recipient state are truthful; sold/consumed/remaining credits reconcile; actual vendor cost and unknown cost are distinguished; profit reports have provenance; security and crash-recovery invariants pass; operator ownership, budgets, reserve/top-up process and restore/rollback procedures are tested. Unresolved external gates are explicitly pending, never marked complete by a fixture.
