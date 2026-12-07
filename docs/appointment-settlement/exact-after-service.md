# Exact payment after an appointment: isolated policy checkpoint

The branch now contains an isolated preview and wallet command. Neither is
wired to an HTTP route, app UI, gateway, notification or deployment. Base dev
b7e59107. Existing funding, wallet, receipts, referral, subscription and
manual-cash behavior remain unchanged. No real money, sessions, customer data
or bulk outreach used.

## Product rule

The owner already has an in-app payment request. Continue reusing it for an
owned, linked customer appointment after the service is completed. Don't
convert unauthenticated phone/CRM contacts into authorized payers. No direct
debit or automatic retry and no new gateway. For this future explicit route,
a customer sees the immutable appointment total, **applied online amount**,
recorded cash and exact balance. The configured deposit isn't itself a
payment. A zero-deposit unpaid booking can pay the whole service in one
operation. If the booking isn't completed, there is no request, or an active
payment remains pending/uncertain, do not start a parallel collection.

One method per consent: exactly available-wallet payment or exactly one
eligible gateway amount. Do not mix wallet and card, pad to a gateway
minimum, round Rial, or implicitly buy wallet credit. Current funding
transport only accepts whole-Toman multiples (10 Rial), so the isolated
offer can expose exact odd balances but will not charge them. If both
methods are unavailable, display that clearly; any new transport or
nonstandard collection policy needs independent finance verification.

## Next implementation dependency sequence

1. Reconcile already-reviewed Wave 1 settlement/cash corrections and
   transaction ordering. Keep the existing request and older clients
   working; don't silently change legacy semantics.
2. Start with an additive consent path using a transaction-revalidated
   appointment version and displayed integer Rial balance. Authorization
   comes from current customer realm and linked appointment ownership,
   plus tenant scope and existing session/CSRF. Don't accept an actor ID,
   amount source, arbitrary URL or merchant selector from the client.
   Use ownership and verified state broader than this pure helper.
3. Recompute under the existing owner/appointment transaction order,
   including request status, durable active intent and current source-ledger
   totals. Revalidate under stable wallet locks if using wallet. Consent
   must be refreshed if the amount or version changed; no new write on a
   stale client preview. Preserve exact same-key and original result
   recovery, unique external reference, no new charge on uncertain response. The original command may already
   have committed and must be reconciled.
4. Reuse the canonical gateway job, server inquiry/settlement and source
   lot handling; a return URL is not receipt proof. A later receipt can be
   recovered independently from the host or booking reachability. Preserve
   old outstanding receipts and reviewed refund controls. Any paid result
   should post once and serialize with cash recording. Separate actual
   disputes and post-completion refunds from the new user intent.
5. Verify in an isolated DB + fake PSP: full/no payment, partial deposit,
   cash mixed before consent, cancelled/pending/disputed business states,
   exact vs odd/minimum, stale customer confirmation, semantic retries,
   two simultaneous normal requests, uncertain return/late valid payment,
   realm/tenant scope and correct customer/provider journal receipts.
   Then run independent browser and full approval gates before any use.

## Executed on this cut

The candidate only calculates an offer/consent selection in memory. The
focused Go race run passed two top-level tests and 16 subtests with no
skips; Go vet for money passed. Scope: honest integer calculation, stale
consent and "one exact method or unavailable". It is not evidence that
an appointment, payment or gateway transaction was executed.

## Database-backed read-only boundary

`money.Store.PreviewExactSettlement` now reads the authenticated customer's
completed appointment and its version, applied online funds, recorded cash,
active payment, and spendable wallet amount in a single PostgreSQL snapshot.
A resolved tenant further constrains the appointment. Wallet availability
requires both balance and available source lots; unsupported balances are
displayable without promising collection. This store method has no caller in
the product. No customer route, provider request, wallet debit, gateway call,
receipt, or cash behavior changed.

The local suite combines the pure rule cases with a fresh PostgreSQL 17
database and a fake gateway used only to seed a wallet fixture. The store read
covers full and partial balances, inaccessible other customer and tenant,
missing tenant context, unchanged counters and balances on repeated preview,
uncertain payment, terminal failure, and unbacked wallet balance. An existing
tenant booking/funding test is a regression check, not a new payment test.
Before exposing the read, measure the pending-payment predicate and source-lot
aggregate on realistic history, then prove consent revalidation and the late
gateway/cash race. A preview is never permission to submit a payment.

## Wallet transaction candidate (internal only)

The owned wallet command now checks session-derived customer and resolved
tenant before any cached response, then rechecks the owner and appointment
under existing shop → appointment → wallet locking. The submitted version and
exact Rial amount must still match. Source allocation, journal transfer,
receipt counters and durable command result commit together. Same-key recovery
replays the original success; a different key cannot spend a stale preview
again. No transport, UI, migration, legacy money method or vendor operation
invokes this code.

PostgreSQL race fixtures cover stale version or amount after the cash
projection changes, owned replay (including after completion), same-key
semantic conflicts, the wrong business and another customer, concurrent
valid consents settling once, and rollback when the wallet balance lacks
source lots. An issued token with a failed-looking state still blocks the
new path pending external reconciliation. The worker serializes attempts
for a single payment ID; this rule does not imply concurrent submission.
A no-token terminal fixture does not have the same ambiguity. Do not remove
vendor identifiers to resolve a payment. Next gates: finish capture/late
reconciliation and publish a reviewed, no-store, customer-only transport,
including the provider command corrections staged separately in Wave 1.

The combined committed Go race suite passed 9 top-level tests and 21
subtests, zero skips; scoped Go vet passed. PostgreSQL was disposable.

## Delayed gateway verification checkpoint

The disposable PostgreSQL fixture uses the existing real worker/locks with a
fake synchronous gateway. Pending verification refused a second wallet consent;
two calls to process the same payment did not concurrently verify, and one
receipt and journal posting resulted after the fake gateway released its
response. This is a local compatibility test, not a live payment or complete
new gateway operation. The fixture also records why the legacy `Fund` flow
cannot be reused unchanged for exact card-only consent: legacy FIFO can
allocate older wallet lots while leaving their equivalent newly captured
gateway lot available. The aggregate customer balance can look the same
even when the source differs.

The separate pure exact capture decision sends a verified exact receipt whose
consent is no longer current to review; it cannot apply part of it, credit a
wallet, mark a booking paid, or initiate a refund. The original source ID and
reference have to remain under one existing payment lock. No browser return
was used as payment proof. Before implementation, agree on the ledger
suspense/reconciliation and original-source refund contract and ensure old
workers cannot treat a new exact purpose as a wallet top-up. Any future
posting must bind the actual card source directly and commit its evidence
atomically. The current checkpoint changes no runtime worker or payment route.

## Exact card source candidate (no worker or transport caller)

The isolated transactional candidate requires a distinct card-only purpose
and immutable terms for the original booking, business, customer, provider,
amount and appointment version. Existing workers do not handle that purpose.
The tests seed only local synthetic intents; no code creates a real attempt.
Approved server proof posts clearing directly to the provider, links the
same payment ID to the appointment as a zero-available provenance lot,
leaves earlier wallet credit unchanged, and commits the receipt/reference
and original fee journal together. Duplicate posting replays, and a
reference already recorded for another payment rolls back atomically.
A stale consent goes back to the caller as review without partial posting.

The candidate does not send charges, mount endpoints, implement refunds,
or book a review/suspense liability. Finance-approved recovery,
original-source refund and worker/transport gates remain.
Do not create any production intent whose worker or recovery is absent.

## Durable review checkpoint

An exact valid server-verified card result that cannot be applied now
records one immutable observation in the same transaction that reserves the
external reference and marks the payment for review. It does not collect
again, post a wallet credit, change a booking receipt, or send a refund.
Review replay checks the original reference, amount and fee and remains
held even if a different blocked attempt later clears. This is diagnostic
evidence, not a settled liability or finance approval. A finance-approved
suspense/liability and original-source recovery path is required before any
real attempt can be enabled. Unmatched/invalid proof is not recorded as an
exact verified receipt by this candidate. No runtime worker, HTTP route,
provider cash operation, or vendor call is added.
