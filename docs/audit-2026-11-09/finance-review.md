# Vaghty finance, SMS and architecture review — 2026-11-09

Scope: read-only source/requirements review at HEAD `0cb6eab` plus the existing working tree, focused on Go money, campaigns, transactional SMS, durable jobs, promotions and migrations. No production database, secret value, live vendor, real SMS or money movement was used. A synthetic adapter regression was compiled in an ephemeral network-disabled container; project files were mounted read-only. Integrator owns the full-suite, deployment, backup and load evidence.

## Assessment

The financial core has meaningful safeguards: scoped durable commands, exact integer-Rial transfers, source lots, nonnegative user buckets, immutable journals, correct purchased-versus-earned provider separation, booking transition triggers, original-identity inquiry, session advisory locks, shared worker admission and audited outgoing freezes. Preserve these foundations. This is a reasonable monolith for the current founder target of 100 active businesses / 1,000 active users in three months; that target is an enrollment objective, not a load result.

Readiness is incomplete where genuine bank/vendor evidence, treasury reconciliation and human recovery matter. The November production activation note records payment/refund admission ON, KYC/payout/campaign OFF, a known merchant minimum of 17,000 Rial, an externally scheduled finance-maintenance path, and completed cardholder top-up/source-refund receipts still pending. A healthy website, token, statement import or zero journal sum does not close those remaining bank acceptance gates.

## Confirmed defects and gaps

### F1 — P1: definite refund rejection loses its classification and can strand the local reservation

Sources: `api/internal/money/gateway.go:104`, `:109`, `:325`, `:342`, `:461`; `api/internal/money/outgoing.go:313`, `:332`, `:419`; `api/internal/money/operator.go:109`.

`Vandar.call` explicitly classifies whitelisted pre-acceptance rejection codes as `GatewayError{Cause: ErrDeclined}`. `Vandar.Payout` preserves that error. `Vandar.Refund` collapses every call error to `ErrUnavailable`. The worker has already durably changed the outgoing row to `submitting`; it releases reserved principal on a definite initial decline only if `errors.Is(err, ErrDeclined)`. After this classification is lost, subsequent attempts only inquire by the original identity. If no remote refund was accepted, inquiry may never find a transfer. Local cancellation accepts only `created`, and the reconcile CLI only reopens inquiry, so there is no bounded normal-user/operator recovery for this case.

Synthetic reproduction: POST refund, amount 50,000 Rial, `RefundAmountUnit="rial"`, fake HTTP422 body `{"code":"not_enough_resource"}`. The same fake error preserves ErrDeclined for payout. For refund the temporary regression failed with `err=money.unavailable declined=false unavailable=true`; payout comparison passed. The test is saved as `audit_refund_classification_test.go`. No vendor was contacted. This demonstrates a source-confirmed classification/liveness defect, not loss of bank funds or proof that this merchant emits that exact refund response. Only certified rejection semantics should release a reservation.

Fix: preserve typed adapter errors; represent certainty separately from safe user-facing messages. Add adapter and full reserved-lot regressions for certified rejection, unknown timeout, malformed response and duplicate recovery. Do not make generic 4xx/5xx safe to release.

### F2 — P1 release/operations gap: reconciliation can be green without complete external reconciliation

Sources: `api/internal/money/operator.go:69`–`:84`; `api/internal/money/statements.go:121`–`:145`; `api/migrations/023_finance_reconciliation.sql:4`; `docs/vandar/local-and-release.md:167`–`:174`.

The report checks imported statement rows with `status=1` against local payments and amount. It does not check the reverse direction (a locally paid payment absent from statements), does not compare imported `fee_rial` with fee postings, does not reject absent/stale imports, and has no payout/refund-child/custody or funding-allocation reconciliation. It emits the latest observed time but does not use it in its failure condition. No statement rows therefore means zero statement mismatches. Internal journal equality can remain correct while external assets, fees or completeness disagree.

This is explicitly acknowledged as a deliberate v1 limit, not an undisclosed ledger corruption. It remains material because payment/refund admission is live and finance policy requires external evidence. Fix: bidirectional matching, principal/fee/date/reference checks, freshness and completion watermark, persisted owned exceptions, outgoing-child comparison and a liability-to-custody roll-forward. Preserve import immutability and avoid automatic balance repair.

### F3 — P1/P2 promotion identity defect: editing CRM phone can transfer historical eligibility

Sources: `api/internal/shop/client_contact.go:94`–`:109`; `api/internal/offers/eligibility.go:34`, `:78`, `:139`, `:240`–`:342`; `api/internal/offers/store.go:336`; `api/migrations/039_offer_contact_binding.sql:1`.

The newer migration correctly binds old private assignments/redemptions to the contact key at issuance. However, promotion Facts still aggregates completed visits, spend and service counts by mutable CRM `client_id` OR authenticated `customer_id`, with no historical contact binding. Change a CRM record from phone A to phone B: B's verified account resolves the same client row and inherits A's completed/spend/last-visit facts. B may receive a new loyalty reward or be denied a first-visit offer. Fresh assignments are then bound to B, so the old-assignment binding does not protect newly derived entitlement.

This is source-confirmed eligibility inheritance; no live-account or UI reproduction was performed here. Use P1 where private reward/customer history promises are already enabled, P2 while the feature remains explicitly in-progress. Fix: immutable contact/subject lineage for historical facts and an explicit audited contact-change policy; test A→B, B first-visit, automatic reward issuance and A's historical receipts. Do not erase legitimate customer-owned history.

### F4 — P2: reviewed KYC is absent from the money attention report and has no implemented resolution queue

Sources: `api/internal/money/outgoing.go:217`, `:241`–`:243`; `api/internal/money/operator.go:25`–`:83`, `:107`–`:118`.

Ambiguous paid KYC checks intentionally enter `review`. The report never queries `money_kyc`; its operation list contains only payments and outgoing transfers. An otherwise clean database can report success while providers are stuck in reviewed KYC. `reconcile kyc` writes audit then calls Process; ProcessKYC returns immediately for non-pending state, so review cases are not resolved by that command. This is conservative about billing but operationally incomplete.

Fix: include KYC pending/review age, check stage, attempts, deadline and safe case IDs. Provide a restricted evidence-backed resolution workflow; never turn review into verified from a supplied operator label. The same attention omission exists for `sms_notification_events.state='review'`: SMS counters inspect notices/recipients, not unexpanded reviewed events.

### F5 — P2: SMS cost discrepancy is displayed but does not make reconciliation fail

Sources: `api/internal/sms/control.go:305`–`:324`, `:400`–`:404`; `api/internal/sms/sender.go:20`–`:26`; `api/internal/sms/maintenance.go:158`–`:188`.

The report emits hourly vendor-cost versus attributed-cost totals but never derives a mismatch/count/segment exception from them. Its error condition checks missing known costs, unknown sends, stale notices, reviewed costs and pending adjustments only. A manual panel send, or OTP accepted before its local Observe commit, can have vendor expense with no local row. Existing-row missing-cost counters remain zero and the report can exit successfully. OTP Lookup has no persisted local delivery identity before external I/O, making that missing-record crash window real.

Fix: reconcile message, segment and cost totals with supported vendor semantics, classify unattributed spend, enforce window/freshness coverage and make unexplained discrepancies attention failures. Missing cost is not zero; preserve gross versus reversed cost evidence.

### F6 — P2 accepted limitation: money and campaign histories silently end

Sources: `api/internal/money/store.go:221`, `:237`, `:253`; `api/internal/money/payments.go:521`; `api/internal/campaign/store.go:75`; `api/internal/offers/customer.go:318`, `:335`, `:366`.

Wallet exposes only 100 journal rows, 50 payments and 100 outgoing requests, without cursor access. Booking list ends at 100. Campaign summary ends at 100, even though audience and recipient pagination now exist. A campaign beyond that list has no summary/detail read path to reopen it. Customer promotion history/notifications similarly stop at 50 independently of business pagination. An older reviewed obligation may disappear from the user's reachable history.

Fix: stable scoped keyset pagination plus owned detail endpoints and totals independent of paged rows; expose truncation until migration. Test concurrent inserts and partial/refunded/review rows at page boundaries. The finance limit is explicitly documented at `docs/vandar/local-and-release.md:204`–`:210`; it still does not satisfy V1-12.

## Concurrency and recovery risks requiring focused reproduction

### R1 — P2: opt-out eligibility read and committed send authorization lack a common fence

Sources: `api/internal/campaign/batch.go:71`–`:74`, `:109`–`:135`; `api/internal/campaign/store.go:324`; `api/internal/sms/control.go:411`–`:427`.

Batch dispatch reads consent/archive/current phone/cancelled flags while locking only recipient rows. Unsubscribe updates the permission row independently. If opt-out commits after the eligibility SELECT but before committed authorization, the dispatcher can still authorize the stale eligible snapshot. The contract defines eligibility recheck at authorization, and says changes after authorization cannot recall a send; current code does not serialize this cutoff for permission changes.

Fix and test with a two-connection barrier: either lock the relevant permission/contact state for authorization, or use a shared version/fence. Define one commit cutoff and preserve recovery for already authorized work.

### R2 — P2: previously persisted KYC mismatch can be billed again after interruption

Sources: `api/internal/money/outgoing.go:237`–`:265`, `:278`–`:284`.

Check results and final KYC state are separate writes. A mismatch persisted in `checks` followed by a crash/failure before final `state='rejected'` leaves pending+mismatch. On restart only `matched` and `requesting` are special; a recorded mismatch falls through to another remote paid check. Stable track IDs are not a certified rebilling guarantee. Reject from existing mismatch evidence before any new request. Add a persisted pending+mismatch fixture and actual process interruption around both writes.

### R3 — P2: batch recovery failure can monopolize oldest inquiry rows

Sources: `api/internal/campaign/store.go:476`, `:523`–`:534`; `api/internal/campaign/batch.go:228`–`:235`.

On batch status-call error RecoverBatch returns without advancing attempt timestamps/backoff for submitting/accepted rows. The outer loop only advances queued rows after dispatch failure. A permanently failing oldest cohort can repeatedly occupy the 200-row selector and prevent newer inquiry work reaching the vendor before its 11/47-hour evidence window. Unknown individual results do get next_at advancement; the gap is whole-call failure. Add durable scheduling progress before inquiry and isolate a malformed/poison subset, without changing external identity or inventing failure.

### R4 — P2 future finance gate: terminal outgoing corrections and per-child evidence remain incomplete

Sources: `api/internal/money/outgoing.go:295`, `:339`–`:388`; `api/internal/money/gateway.go:349`–`:410`; `api/migrations/016_partial_payouts.sql:1`; `docs/vandar/local-and-release.md:208`.

Child IDs/IBANs are validated transiently and principal totals settle atomically, which is good. Persistent outgoing rows retain aggregates, not a child-state/evidence journal; terminal rows return before re-inquiry. Later corrections cannot be posted through a supported compensating path. Whether a regular settlement permits such a correction is merchant-contract evidence to obtain; do not infer it from Ravand's separate contract. Keep payout capability gated until that operational contract and reconciliation path are explicit.

## Architecture and capacity

- The monolith and PostgreSQL outbox are appropriate at the current target; no evidence calls for Kafka, microservices, Kubernetes or ledger sharding.
- `money/worker.go:124`–`:136`, `:162`–`:180` selects at most one payment/outgoing/KYC item per batch and processes sequentially on a three-second ticker. Even with zero vendor latency the runtime handles no more than 20 payment processing attempts/minute/replica. A new successful payment needs at least issuance and a later verification attempt; unpaid polling consumes attempts too. Slow vendor calls reduce this further. This is a source-derived upper bound, not a measured throughput claim.
- The shared worker guard and minimum two-connection tests are valuable. New money/campaign/notice work shares at most two slots per process; session locks retain physical connections over I/O. Replica+operator+maintenance+migration maxima must fit PostgreSQL with administrative reserve. Transaction-mode pooling is incompatible.
- `money_post` locks both accounts in deterministic order (`012_money.sql:28`–`:35`). Every clearing capture/refund/payout touches a shared clearing account; SMS purchases share system:sms, and SMS Authorize locks singleton controls. Measure hot-row/transaction lock waits before changing this.
- Existing due indexes and bounded imports are good foundations. Offer Tick pages 50 clients but performs per-client history queries/entitlement writes while holding the business scheduling lock (`offers/jobs.go:31`, `:74`–`:80`). Large history/200-offer tenants need a representative fixture; a 20-second handler failure rolls back the next-page enqueue.
- The shared durable-jobs loop claims at most one job per one-second tick (`jobs/worker.go:30`–`:55`). Hold-expiry bursts compete with offer ticks. Lazy request expiry mitigates active booking paths but is not measured background-expiry latency.
- No dedicated `scripts/load/` harness or finance/SMS production-shaped soak report is present. Existing refund concurrency (24 contenders), pool-contention, mutex/lease/freeze and real subprocess-death fixtures establish useful invariants, not the 100-business/1,000-user latency envelope.
- Recommended evidence: seed 100 businesses/1,000 customers with three months of realistic history outside timing; measure ordinary reads, hot-shop booking/wallet races, a simultaneous hold-expiry burst, 10,000-recipient campaign alongside OTP/transactionals, 429/slow-vendor outage, replay/drain, two replicas and post-run bank-simulator/ledger/source reconciliation. Use founder-approved target peaks, p95/p99, rejection, oldest queue age and drain time, not raw concurrent-user counts.

## Requirements-to-implementation matrix

| Requirement | Current source status | Remaining acceptance |
| --- | --- | --- |
| Free core, no commission/booking fee/customer penalty | Implemented current free-wallet-v1 policy | Retired proposal/admin fee text must not create new charges |
| Customer wallet/top-up/source lots | Implemented exact Rial/owner commands | Genuine bank capture/refund receipt and external reconciliation |
| Wallet-only/split/surplus/late capture | Implemented; expired hold is not revived | Full production artifact/device journey and peak verification age |
| Provider spending vs earnings | Implemented separate buckets and refund provenance | Full earning/source/custody reconciliation and exceptions |
| Explicit balance request, cash serialization | Implemented | Full UI/API race evidence, immutable correction policy |
| KYC/name/birthday/IBAN/Shahkar | Implemented checks; version guard and masking | Review queue, check cost/history, known mismatch interruption, genuine certification |
| Fresh OTP for finance | Existing same-account login renewal and ten-minute check | Action-specific one-use proof deliberately deferred |
| Refund/payout reservation and freeze | Implemented durable cutoff/unknown inquiry | F1; child evidence/corrections, merchant liquidity and real rail proof |
| Statement import/refresh | Implemented bounded redacted immutable evidence | F2 bidirectional/principal/fees/custody/freshness |
| SMS retail credits and wallet sources | Implemented fixed price, purchase lots and consumption | Vendor cost/cash reconciliation, financial policy signoff and live delivery |
| Campaign selected/all eligible audience | Implemented up to explicit 10,000, exact signed preview | Authorization race, whole-call recovery failure, paged campaign history |
| Promo consent and unsubscribe | Explicit business consent; provider cannot overwrite opt-out | Concurrent-cutoff proof and approved retention/complaint workflow |
| Both-party appointment SMS/contact release | Implemented committed trigger events and encrypted fanout | Genuine handset/template/billing proof; completed bank-refund/payout notices absent |
| Reminders, voice/media/inbound reply campaigns | Deliberately outside initial SMS scope | Separate product choice; do not count as broken implemented capability |
| Offers and loyalty | Rich engine, one best price, budgets/limits, binding guard, calendar and snapshot history | F3; in-progress handoff/evidence, custom-rule edge cases, production integration |
| Operator tools | Audited CLI labels and constrained commands | Authenticated host identity/role/approval/case ownership; no label-as-authentication |
| Restore, multi-instance, load, pilot | Existing safe patterns and test fixtures | Root integrator's current drills plus sustained deployment/pilot evidence |

## Operator action limitations

`money report` / submission-status are local reads. Statement import/refresh and cost/status reconciliation make authenticated vendor inquiries and may rotate credentials. `money reconcile` is not universally read-only: on a created authorized operation Process can make its first submission. It cannot arbitrarily mark received money, bypass KYC, release an unknown payout/refund, or resolve reviewed billed KYC. Tokenless payment recovery requires a merchant-recovered token via audited attach-token followed by normal amount/invoice verification. SMS has report, freeze/resume, tariff, funding/cost-refund evidence and redaction tools, but no general reviewed-recipient evidence-resolution CLI. Preserve these restrictions while building genuine case management.

## Commercial authority and roadmap

Founder direction and current free-wallet-sms contract supersede historical commission/guarantee/penalty material in plan.md, proposal.md and the older admin finance PRD. Current SMS price is 1,000 Toman per segment/recipient; core scheduling is free; bank/gateway fees are platform expense. Provider/customer realms stay separate. The new target is provider-channel onboarding and gateway-first completion for 100 active businesses/1,000 active users; a general marketplace is later.

Before further live finance expansion: fix F1, make reconciliation/attention truthful, close controlled top-up/refund proof, assign daily finance owner and explicit vendor limits, and keep incompatible/uncertified rails gated. Next: fix contact-history eligibility and paging, run artifact-level integrated journeys and measured failure/queue tests, close restore and operator drills, then expand through consenting small cohorts within measured capacity.

Founder decisions still needed before implementing policy-dependent behavior: no-show/prepaid disposition, post-completion correction/dispute and maximum hold/review times, payout timing and beneficiary-change behavior for unsent requests, eligibility of legal/foreign/joint beneficiaries, retention and customer appeal/support rules, SMS transactional payer/contact-release and failed-delivery terms where not yet signed off. This review proposes no monetary penalties, automatic wallet debit, clawback or new commission.

Direct debit, Avand/cash-in, Ravand/cards/credit, bank batch/queued/instant treasury, persona linking, general P2P, paid ranking and broad marketplace acquisition are optional later slices. Their documentation catalogue is not a promise they must be built for this target.

## Verification record

- Source review: packages money, campaign, sms, notify, jobs, postgres commands/jobs and offer engine/eligibility/lifecycle/control/jobs; related migrations and HTTP/configuration boundaries.
- New adapter-only synthetic regression: executed once in ephemeral Docker `vaghty-payment-checks:20261107`, Go source copy under /tmp, network none, project mount read-only. Payout typed rejection PASS; refund typed rejection FAIL. Package duration 0.027s. Expected failing audit proof, not a test added to the repository.
- No unrequested source changes, migration runs on production, messages, real SMS, external money, credentials display or vendor browsing.
- Full audit's fresh Go, load and backup/restore results belong to the root integrator; historic docs' passing test counts are not substituted for those results.
