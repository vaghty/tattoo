# D01: booking and settlement transition evidence

Pinned baseline: `b7e59107a5308ea25e8ea3ec4e5bdfac1f4fa3e1`. The accompanying [compressed JSONL](d01-transition-matrix.jsonl.gz) contains **46 rows**: 20 directly asserted scoped cases, 19 partial cases, 5 source-only cases, and 2 with exact discriminating Wave 1 candidate evidence. Lane rows can group several allowed source states; they are not exactly 46 distinct lifecycle events. **D01 remains partial.**

Every matrix row names the producer and actor/route layer, before/after state, transaction and version/CAS guards, durable capacity/fund/history/notification effects, and precise tracked source lines. `checked_in_tests` lists 27 distinct test names with actual successful test events in both parent real-PG ordinary and race/coverage runs (two per named test). `candidate_fixture_tests` records additional candidate-worktree scope, not baseline code/test coverage. RLS/actor boundaries are code observations, not proof of privileges or a complete transport-level assertion. This documentation pass executed no additional application, vendor, or database test.

## Reading the evidence

- **fixture:** at least the scoped positive/identity/ledger behavior was directly asserted. Count does not imply combinations, e.g. every actor, wallet mix, source state or timing branch.
- **partial:** the linked fixture exercised only some source states, mocked instead of production-like effects, invoked a direct SQL trigger rather than the ordinary command, or is a related/control test.
- **source-only:** no matching positive test event establishes the transition; role/CSRF denial and UI rendering do not count as a successful state change.
- **candidate:** tested in an explicitly separate Wave 1 worktree. Before/after logs stay distinct from pinned baseline. D05 baseline started move was fixture-reproduced as wrongly accepted; new real-PG tests validate strict original start cutoff after a lock wait. I01 simulates losing the worker after commit before ack, not a literal process kill. D03 deliberately replays original payment after a replacement committed, not simultaneous capture-vs-expiry or generic queue failure.

## Cross-lane model

| Model | Important contract |
|---|---|
| Calendar / capacity | A signed quote, requested service or offer is not an appointment. Only DB-constrained rows in active capacity states can claim the slot. Visible expiry is a projection; a row can still be physically held until authorized cleanup or job. |
| Requests | Requested → offered with immutable proposal revision → payment_pending or transactional accepted/confirmed. Provider and customer actions differ. Timed expiry/retry and old links have independent history. Old attempt reconciliation does not change the current linked request. |
| Appointment | Held controls capacity, pending is nonoccupying historical failure (not a confirmed booking), and confirmed → in_progress → completed is explicit. Owner versus customer cancellation windows differ as actually implemented. No no-show penalty, new commercial policy, recovery of cancelled appointment, or cancel/rebook workaround inferred. |
| Funds / notice | Appointment cancellation can first release wallet allocation to the original owner's wallet and source lots; that is not a bank refund. Closing service can settle held funds to provider; manual verified cash remains cash accounting. Request history and transactional notification rows do not prove device/SMS delivery. Browser callback is a scheduling hint, not settlement authority. |

## Next single missing benign acceptance

Use an isolated PostgreSQL fixture with an owned, completed, customer-linked nonmock appointment, a genuine outstanding balance, and an owned synthetic wallet credit. Exercise provider `RequestSettlement` followed by customer `Fund(Settlement:true)` (wallet only), then retry the original funding command/key. Assert request true→false, one provider credit and one corresponding source-lot allocation, settled outstanding amount, unchanged appointment ID/status/times/price/services, no PSP intent, and no duplicate transition. References: `api/internal/money/payments.go:195–282,565–579`; nearby manual Progress and refund fixtures do not test this. This was proposed only, not run or written in this documentation slice.

Other open acceptance: table-driven legal and invalid state matrix per role, external fresh/CSRF handled separately by route tests, simultaneous cancel-vs-accept/expiry and payment/settlement interleavings beyond existing two-customer tests, full owner/customer/request-linked expiry with nonzero funds, positive postcompletion cash and PSP settlement paths, production provider evidence. No claim follows about live PSP, pushes, staging, remote Iran access, deployment or application release.
