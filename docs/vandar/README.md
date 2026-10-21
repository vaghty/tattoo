# Vandar integration: wallets, checkout, identity and settlement

> Implementation update: see [Finance v1 local setup and release gates](local-and-release.md).
> The original audit below describes the pre-implementation baseline; use that
> runbook for current behavior, tested evidence and deliberately deferred scope.


Planning baseline: **2026-10-21**, repository **`4c57455`**. This is an implementation specification and acceptance plan, not evidence that live payments have passed. Application code, credentials, feature switches and applied migrations were not changed during this research.

Read in this order:

1. This document: decisions, current gaps, accounting and service contracts.
2. [Implementation backlog](implementation.md): dependency-ordered delivery cards and completion gates.
3. [Testing and operations](testing.md): scenario matrix, local device setup, certification and release procedure.
4. [Service catalogue](services.md): all public documentation sections, endpoint references and integration priorities.
5. [Source manifest](sources.json): retrieval coverage and content hashes.

The existing [commercial policy](../free-wallet-sms.md) and [standalone contract](../v1.0/contract.md) remain authoritative: integer Rial, no commission, booking fee or customer penalty; merchant/bank fees are platform expenses. This plan extends personal-wallet coverage without changing those rules. “IPG” is the gateway service name used by Vandar; it is the service assumed by the request's “isp”.

## 1. Recommended outcome

Keep PostgreSQL as the authority for the platform's balances, holds, source allocations and earnings. Use Vandar to collect bank payments, verify identity and bank ownership, refund original payments, send provider earnings to verified IBANs, and reconcile external statements. A Vandar customer-wallet adjustment is not proof that money arrived from a bank.

Every authenticated customer and provider identity gets a personal money account with explicit funding provenance. Customers can top up, pay all or part of a booking from available funds, pay the remainder through IPG, and request return of refundable funds. Providers can top up their personal spending balance and withdraw eligible earned income after verification. Pending appointment funds and pending withdrawals are separate from available funds. Administrative authorization does not confer ownership of someone else's wallet.

Deliver the core first: gateway, wallet, source refunds, KYC/Shahkar/IBAN, payouts, reconciliation and recovery. Then add optional rails behind separate capabilities: direct debit, customer registration and bank-transfer funding, batch/queued payouts. Avand and Ravand require separate account/product activation and are not prerequisites for appointment wallets.

Production readiness means demonstrated financial invariants, bounded resource usage, recoverability and observed service targets. No documentation review or test suite can promise zero future errors; upstream banks, networks and processes will fail. The required behavior is that failures never silently duplicate, lose or misattribute money.

## 2. What exists and what remains

Source inspection covered `api/internal/money`, money HTTP handlers/configuration, booking funding, migrations 012/014/016/018, the money UI, local startup scripts, existing tests and V1 release documentation. Findings below are source-review observations; they are not claims of newly reproduced live defects.

| Area | Existing implementation | Remaining work |
| --- | --- | --- |
| Ledger | Immutable two-sided transfers, account balances, nonnegative user balances, source lots, transactional reservations | Generalize provenance to every personal identity; reconcile custody externally; verify allocation invariants during migration |
| Customer top-up | Persisted payment, v4 token/inquiry/verify, gross wallet credit and fee entry | Contract certification, typed error handling, merchant ceilings, better token-request ambiguity recovery |
| Split checkout | Explicit wallet amount plus gateway funding, booking hold, exact server prices | Small remainder UX, complete race/retry acceptance, clearer paid-versus-booked receipts |
| Lifecycle | Cancellation restores held funding; completion moves online funds to provider; cash receipts do not mint funds | Explicit no-show/dispute policies, compensating post-completion adjustments, proof for every transition |
| Provider wallet | Earned balance, pending appointment funds, withdrawals | Provider top-up is absent: `Purchase(provider, ...)` currently buys SMS credits; do not overload it silently |
| Identity | Encrypted name/national code/birth date/IBAN, KYC similarity and national-code/IBAN match | Shahkar, true calendar validation, durable per-check results, identity/bank version binding, mismatch/error distinctions |
| Payouts | Reservation, stable ID, submitting-before-I/O, unknown inquiry, partial paid/returned totals | Child transfer identity/destination validation, lifecycle of later corrections, cancellation, merchant liquidity and bank health |
| Refunds | Original-payment lots, reserved amount, stable `payment_number`, inquiry | Confirm amount unit and correlation contract; incremental external statement ingestion; avoid whole-history scans |
| Credential rotation | Encrypted DB pair, session lock, renewal, uncertain-rotation attention, audited reset | Expiry monitoring without traffic, recovery exercise, replica contention/invalid-token classification |
| Worker | Durable states, session advisory locks, fair selection by kind, bounded slots and drain | Shared merchant rate budget, scheduled retry/backoff, larger bounded batches, queue age/throughput evidence |
| UI | Customer/provider wallets, gateway redirect, status polling, KYC form | Provider spending/earnings distinction, step-up in place, paginated history, partial payout breakdown, bounded wallet polling |
| Operations | Internal consistency report, reconcile CLI, versioned outgoing submission freeze | External custody/fee reconciliation, restricted audited operator workflow, alert ownership, restore/canary/load gates |

Important source-level details:

- `gateway.go:CheckIdentity` accepts similarity **strictly greater than 80**, then requires `MATCH` for IBAN ownership. That matches the public recommendation but is a similarity assessment, not exact-name equality. Record the policy explicitly.
- `gateway.go:call` collapses most non-2xx responses into unavailable. An inquiry mismatch returned as HTTP 400 can therefore stay pending and be called again. Persist mismatch separately from infrastructure failure; cap paid retries.
- `outgoing.go:birthPattern` validates shape, not a real Jalali calendar date, age or future date. The UI also has a fixed birth-date range. Replace with tested calendar-aware validation and a documented eligibility policy.
- `gateway.go:Inquiry` rescans up to 100 pages of 100 settlements for each refund. Its 25-second worker deadline can prevent reaching older records. The documented list filters do not establish a direct `payment_number` filter. Use persisted cursors/indexes and obtain a supported exact correlation contract.
- `settlementRow` currently keeps status/amount/fee but not each child's ID and destination. Validate the complete expected set before posting totals; reject duplicates or a wrong destination even when the sum matches.
- `processPayment` requests a token whenever none is persisted. A crash between token issuance and persistence can issue another token. Do not call `factorNumber` a vendor idempotency guarantee. Design attempt identities and inquiry recovery explicitly.
- `worker.go` selects one item per kind and processes the small batch sequentially; `worker_budget.go` limits shared money/SMS work to at most two slots. This is a safe bound, not proof of high throughput.
- Every transfer touching `system:clearing` locks the shared account row. Measure this contention before promising throughput or introducing ledger partitioning.
- Completed outgoing rows leave routine pending selection. Confirm whether regular payouts/refunds can later be corrected and import such changes through reconciliation. Ravand separately documents later PAYA/SATNA changes; do not automatically generalize that contract to regular settlement.
- `money report` compares ledger/accounts and stale work, but does not reconcile Vandar statements, provider liquidity, all lot allocations or every unresolved KYC obligation.

### Configuration observed, without secret values

The repository `.env` contains nonempty Vandar API key, business name, access token, refresh token and refund-unit setting. At the audit baseline, `FINANCE_KEY_B64` was absent/empty; it has since been
provisioned as described in [the delivery runbook](local-and-release.md). The file selects development and enables payments, refunds, payouts and KYC. This proves configuration presence only, not validity, expiry, service entitlement or the effective environment of an already-running process.

`auth_config.go` requires a separate 32-byte finance key whenever real finance initializes. Recover the correct key if encrypted financial records already exist; generate a new stable key only for a new finance database, and back it up. Never replace the auth key to solve this issue. A configured refund unit still needs merchant-specific evidence.

`scripts/dev.py` does not load root `.env` and sets `APP_ENV=test`, a fixture auth key, simulated SMS, and localhost origin. Test mode cannot run the real-finance configuration. Add a separate operator-invoked finance development profile; do not repurpose the existing safe test profile. No live API calls or token refreshes were performed for this plan.

## 3. Vandar contracts that affect the design

The public documentation is not entirely internally consistent. Use the endpoint detail pages, then merchant-specific contract fixtures and written support answers. Never infer success or money units from HTTP status alone.

| Contract | Verified documentation fact | Implementation consequence |
| --- | --- | --- |
| Authentication | IPG uses an API key; business APIs use bearer tokens. Refresh uses `/v3/refreshtoken`; access/refresh lifetimes are documented as 5/10 days | Separate credential types, encrypt rotated pairs, single-flight renewal, alert well before expiry. [Introduction/refresh](https://docs.vandar.io/refresh_token) |
| Request limits | General limits: 30 POST requests per 3 seconds; 100 requests per 3 seconds for other methods | Shared limiter across replicas and workers, reserve quota for verification; confirm scope and endpoint exceptions with Vandar. [Introduction](https://docs.vandar.io/introduction) |
| Collection | v4 `send` accepts integer Rial, minimum 1,000 Rial. Business-tier per-payment/daily-count/daily-total limits can return HTTP 422 | Preserve whole-Rial transport; merchant-specific maximum below the app hard ceiling; classify limit errors. [Create payment](https://docs.vandar.io/ipg_service/ipg/send) |
| Browser return | Callback domain and nonempty Referer must match the registered terminal domain | Real browser must originate on approved HTTPS domain/subdomain; keep `referrerPolicy="origin"`. [IPG](https://docs.vandar.io/ipg_service/ipg) |
| Inquiry | Code 1 awaits verification; 2 already verified; 3 expired; 4 failed. Documented window from gateway redirect to verification is 20 minutes | Query before verify; prioritize expiring payments; code 2 recovers local commit loss. [Inquiry](https://docs.vandar.io/ipg_service/ipg/transaction) |
| Verification | Successful verification response is one-shot; amount can include payer-borne fees; net amount and fees are separate | Never trust callback `OK`. Match persisted token/invoice/amount/reference. Require merchant-borne fees under current product policy. [Verify](https://docs.vandar.io/ipg_service/ipg/verify) |
| Refund | Original successful IPG transaction, optional partial amount, unique payment number; refund tool and sufficient funds required. Amount denomination is not stated on the detail page | Explicit unit configuration with evidence; source allocation and correlation certification are release gates. [Refund](https://docs.vandar.io/ipg_service/refund/store) |
| Settlement | Create amount in **Toman**, minimum 5,000; stable case-sensitive track ID; optional recipient national code/birth date; one request may split | Exact Rial/10 conversion; immutable verified beneficiary snapshot; account for each child. [Create settlement](https://docs.vandar.io/payout_service/settlement/store) |
| Settlement inquiry | v4 returns child amounts/fees in **Rial** and states PENDING/DONE/CANCELED/RETURNED | A creation success is only accepted work. Post paid and returned portions once on authoritative evidence. [Inquiry](https://docs.vandar.io/payout_service/settlement/inquiry) |
| Business statements | Balance and transaction statement APIs have Toman fields; balance distinguishes deductible and nondeductible funds | Use endpoint-specific parsers; local provider entitlement does not imply immediately available merchant cash. [Balance](https://docs.vandar.io/invoice_service/invoice/wallet), [transactions](https://docs.vandar.io/invoice_service/invoice/transactions) |
| Identity checks | KYC accepts names/national code/Jalali birthday and recommends similarity above 80. IBAN matching uses explicit MATCH/NOT_MATCH, including HTTP 200 for mismatch | Keep check-specific semantics. No name-only IBAN approval. [KYC](https://docs.vandar.io/inquiry_service/inquiry/kyc_not_registered), [IBAN match](https://docs.vandar.io/inquiry_service/inquiry/match_national_code_iban) |
| Inquiry costs | General inquiry docs describe charged 200/400 outcomes, uncharged 502, and a separate fee wallet | Budget each check; do not repeatedly charge a user-input mismatch; alert on fee-wallet exhaustion. [Inquiries](https://docs.vandar.io/inquiry_service/inquiry) |
| Shahkar | Mobile/national-code ownership check is separate from OTP login and returns MATCHED/UNMATCHED | Add it to provider payout eligibility; obtain phone from the authenticated identity. [Shahkar](https://docs.vandar.io/inquiry_service/inquiry/shahkar_not_registered) |

### Amount and date boundary rules

- Internally use checked `int64` Rial. Public JSON uses decimal strings; no JavaScript `Number` arithmetic for generalized balances. UI accepts Toman and converts exactly. Validate overflow before summing/multiplying.
- Existing customer inputs require multiples of 10 Rial; fee ledger entries may include individual Rials. Preserve that distinction.
- Use separate conversion functions for IPG, settlement-create, settlement-inquiry, business-statements, and merchant-confirmed refunds. No global Vandar currency conversion.
- Parse documented numeric/string forms deliberately. Reject fractional Rial, negative values, unexpected nulls, invalid enums and out-of-range amounts. Do not silently coerce an unknown state to success.
- Store instants in UTC. Display booking/payment times in Asia/Tehran. Store birth date as a date, with explicit Jalali conversion at each vendor boundary: KYC example uses compact `YYYYMMDD`; payout example uses `YYYY/MM/DD`. National codes and IBANs are strings, preserving leading zeros.

## 4. Identity and wallet ownership

### Initial implementation decision

Preserve existing independent customer/provider authentication realms. Initially a wallet owner is `(realm, principal_id)`, never phone, national code, CRM record or business slug. “Every identity” means every authenticated personal identity in those realms; accounts may be created lazily with a zero balance. Do not create a wallet for every imported CRM contact.

Extend provider wallets with **spending funds** and **earned funds**, with different source eligibility. A provider can charge spending funds and buy permitted platform products. Booking remains customer-authorized: a person booking a service authenticates in the customer realm. If a single balance across personas is desired, deliver explicit account linking after both realms are freshly authenticated; do not merge on matching phone numbers. This plan includes that linkage as a separate card with a canonical money-owner mapping and a reversible migration, rather than treating a provider cookie as customer authorization.

Any eventual operator/staff persona gets its own personal wallet only through its authenticated customer/provider binding. Operator powers never become a way to top up or withdraw another identity's balance.

### Balance model

| Bucket | May fund bookings/purchases? | May go to provider IBAN? | Return path |
| --- | --- | --- | --- |
| Available bank-funded spending | Yes, with explicit consent | No automatic earnings cash-out | Original payment source, up to remaining refundable amount |
| Booking held | No second spend | No | Release on permitted cancellation/expiry; earnings on completion |
| Provider earned/available | Only after explicitly supported spend/link workflow | Yes, verified provider and fresh authorization | Compensating correction under dispute policy |
| Outgoing reserved | No | Submission already reserved or pending | Restore only on authoritative failure/return |
| Disputed/restricted | No | No | Audited case resolution |
| SMS credits | Only SMS segments | No | Existing SMS credit policy, not a cash wallet |

The UI may show a total, but must separately show spendable, held, earned-withdrawable, refundable and outgoing-reserved amounts. Never let a provider card top-up become “earned income”; this would bypass original-source refunds.

### Ledger and provenance

Extend existing `money_accounts`, `money_transfers`, `money_payments`, `money_lots`, `money_booking_lots`, `money_outgoing` and `money_kyc`; do not replace the ledger with an untracked `balance` update.

Proposed additions, using additive migrations:

- Wallet ownership/bucket metadata, initially realm/principal; optional verified persona bindings later.
- Funding lot owner, rail, original transaction, refundable remainder, allocation purpose and restriction status. Existing customer lots retain their identity and ancestry.
- Provider earning lots linked to completed booking allocations, with available/reserved/spent/refunded amounts. A returned booking payment can be traced through the provider liability without inventing a new top-up.
- Payment attempts with distinct invoice IDs, immutable expected amount, terminal/merchant, token, safe request digest, request/verify timestamps, next attempt and outcome class.
- KYC cases/checks and bank destination versions; each payout stores the verified case/destination version used at authorization.
- Outgoing child transfers, external events, external statement rows/cursors, reconciliation exceptions and immutable operator evidence.
- Durable scheduled work fields: `next_attempt_at`, attempt count, first submission, last observation, last safe error class and attention deadline.

For existing historical transfers, either attach ownership metadata without moving money or use explicit balanced migration transfers if account IDs must change. Never rewrite journal history or create unexplained opening balances. Backfill source lots in bounded batches and reconcile before enabling new writes. Inspect the highest migration number at implementation time.

### Accounting example

All example amounts below are Rial; UI would display one tenth as Toman.

| Event | Transfer | Result |
| --- | --- | --- |
| Verified top-up 1,000,000 | Clearing → personal available 1,000,000 | One funding lot; fee posted separately |
| Booking price 3,000,000; customer chooses 1,000,000 wallet | Personal available → booking held 1,000,000 | Wallet contribution cannot be spent twice |
| Gateway verifies remaining 2,000,000 | Clearing → personal available; then personal available → booking held | Both transfers and lot allocation commit atomically |
| Service completes | Booking held → provider earned 3,000,000 | Provider owns an earned liability, not cash already at their bank |
| Provider withdraws 2,000,000 | Provider earned → outgoing reserved | Available earnings fall immediately |
| Bank pays 1,500,000 and returns 500,000 | Reserved → clearing 1,500,000; reserved → provider earned 500,000 | Partial outcome, one fee booking, remaining earnings 1,500,000 |

For full cancellation before service, reverse the booking allocation into the same funding sources. A later refund reserves eligible source lots and returns them through the appropriate original rail. Each row has an immutable business reference and a unique posting key. An existing key with different posting content must raise a conflict, not silently pass.

Required invariants:

1. Every posting balances; account balance equals journal-derived balance; user buckets never go negative.
2. Sum of active allocations and remaining source amounts equals source funding, adjusted for authoritative refunds and completed consumption.
3. Booking online paid plus valid offline receipts never exceeds the agreed price; failed/late attempts do not silently increase booking payment.
4. A local operation and external transaction can produce each economic effect only once.
5. Total paid + returned + still reserved equals the outgoing principal. Fees are separate platform expenses.
6. A verified KYC version authorizes only its associated beneficiary/version and identity. A newer rejected version cannot be bypassed with a stale successful response.
7. Aggregate platform liabilities have a reconciled explanation against external funds, funds in transit and platform-funded fees. An internal zero journal sum alone is insufficient.

## 5. Collection and split checkout

Let `T` be the immutable quoted total; `P` the chosen prepayment between provider minimum and `T`; `D` the unpaid amount currently authorized; `W` the explicit wallet contribution. Require `0 ≤ W ≤ min(available, D)`. For normal checkout, gateway remainder `G = D − W`. For a later balance request, recompute `D = T − online_paid − offline_paid` under the booking lock and obtain fresh customer consent.

1. Validate current customer session/CSRF, quote, business publication rules, hold ownership, expiry and amount. Use the existing shop → booking → wallet lock order.
2. Persist the funding command and reserve/allocate `W` atomically. An idempotency key is scoped to actor, operation and exact body. A changed amount is a new deliberate action after the old outcome is known.
3. If `G=0`, confirm atomically; do not call IPG. Zero-deposit checkout also does not need a gateway.
4. If `0<G<1,000` Rial, explain the gateway minimum. Offer a smaller wallet contribution so `G=1,000`, or an explicitly approved extra top-up whose excess remains in the wallet. Never silently overcharge, round up a booking, or leave an invalid request looping.
5. Persist a payment attempt, commit, then call IPG outside the DB transaction. Keep a stable invoice per attempt. Return an operation status, not a success promise.
6. Render the server-constructed gateway URL only after a stored token is ready. No arbitrary return URL from client input; root/tenant destinations remain allowlisted and bound to the booking business.
7. Treat browser callback fields as hints. Enqueue or advance bounded inquiry without using a callback as authority for balance mutation. Authenticate private status reads independently.
8. Inquire and verify using server credentials. Validate amount, invoice, external reference and stored token context; record gross, net and each fee without double counting separate fee statement rows.
9. In one transaction, credit the funding lot once and apply only still-authorized due. If the hold expired, was cancelled or is no longer eligible, retain the credit in the payer's wallet and offer refund/new booking. Never resurrect occupancy.
10. Persist receipt/state/outbox notifications together. UI shows bank-payment status and appointment status separately.

Suggested attempt states: `created → requesting → ready → verification_pending → paid`; definite rejection/expiry → `failed`; indeterminate contract/amount/identity → `review`. Keep attempt state distinct from an appointment hold. Do not convert an arbitrary timeout, absent callback, malformed response, 429 or 5xx into a terminal failure.

Token issuance ambiguity needs a dedicated protocol. Persist intent before send; on an unknown response, search the business statement using supported invoice correlation where applicable, and obtain Vandar's contract for unpaid/lost tokens. A new attempt gets its own reference and remains linked to the original logical purchase. If two genuine payments eventually succeed, credit both exactly once to their payer, but consume only authorized booking due; never hide the second payment. Do not retry an unknown outgoing transfer by this rule—payout/refund submission remains inquiry-only.

## 6. Cancellation, balances and refunds

Current cancellation restores wallet credit; a bank refund is a separate asynchronous action. Show that distinction before cancellation. Preserve original-source allocations even across several bookings and businesses.

- Customer cancellation follows the current before-service cutoff; provider cancellation follows the existing lifecycle. Serialize with start/completion and settlement capture.
- Partial prepayment remains held until allowed cancellation or completion. At completion, release only collected online funds. Do not automatically debit the unpaid balance.
- Offline cash/card-terminal receipts reduce outstanding due but never increase digital wallet or provider withdrawable earnings. Serialize cash recording against an active online balance-payment attempt.
- Reserve refund amounts atomically against unspent/unreserved source lots. One user request may produce several child refunds to different original transactions; expose a parent request and per-child progress.
- Never refund more than remaining eligible principal for a source across concurrent requests. Preserve closed/expired-card failure evidence and support resolution; do not substitute a user-entered IBAN automatically.
- An accepted refund is pending, not completed. Keep the reservation during a timeout or incomplete inquiry. Restore only the returned/failed portion proved by authoritative evidence.
- If a refund is requested while funds are held in a booking, require permitted cancellation/release first; the available balance is the refundable limit, not original top-up total.
- Post-completion disputes, no-shows, accidental completion and already-withdrawn earnings need explicit policy. Track a case and preserve funds; do not impose a customer penalty, invent a negative balance, silently claw back a bank payout or edit historical receipts. Implement compensating entries and platform-loss/recovery handling only under that policy.
- Merchant fees remain expenses, including fees on subsequently refunded collections unless the external statement proves a fee return. Customer refundable principal is not reduced by an invented fee.

## 7. Provider verification and withdrawal

“Authorization” has three meanings here: platform authentication/permission, Vandar API credentials, and optional direct-debit bank mandates. Provider KYC is a fourth, separate eligibility process. None substitutes for the others.

### Verification workflow

1. Require a fresh authentication step for finance identity changes. Build an inline OTP step-up flow tied to the existing session and intended action; preserve a pending form safely in memory, not localStorage.
2. Normalize Persian/Arabic digits, spaces and letter variants carefully. Check national-code checksum, IBAN country/length/mod-97, valid calendar birth date, nonempty names and safe lengths before any billable inquiry. Do not infer nationality from a checksum.
3. Create an encrypted, versioned KYC case. Use separate stable check IDs for legal identity, Shahkar and IBAN match. Store consent, identity version, checked timestamps, safe result codes and a minimal evidence digest.
4. Check legal name/national code/birth date through the current unregistered KYC endpoint. Keep `similarity >80` as the documented baseline; borderline/missing data becomes rejected/review under a written policy, never automatic approval.
5. Check the authenticated phone against national code through Shahkar. OTP establishes control of a number; it does not prove legal subscription ownership. A phone change invalidates the relevant payout checks.
6. Check national-code/IBAN ownership explicitly; optionally inspect IBAN account status and owner data where needed. Name resemblance is not an ownership check. Handle joint accounts under a defined merchant-supported policy.
7. Mark verified only after every required check for the same version succeeds. API unavailable/fee-wallet empty/permission denied is distinct from identity mismatch. Persist successes so retrying an unavailable second check does not rebill the first.
8. Bank/name/national-code/birth-date changes create a new version and block new payout authorization. Already-submitted payouts retain their immutable destination. Define whether unsent authorized payouts are cancelled/reviewed after a change; recheck the selected eligibility policy at authorization cutoff.
9. Record review/reverification deadlines and bank-change events. Keep user-facing errors actionable and masked. Support cannot mark KYC successful without authorized evidence.

Foreign nationals use FIDA and legal entities use company/signatory inquiry paths, but the current app's individual Iranian national-code flow does not implement them. Document unsupported eligibility honestly until Vandar confirms the corresponding bank-ownership and settlement contract. These are separate extension cards, not a workaround around KYC. [FIDA](https://docs.vandar.io/inquiry_service/inquiry/foreigner_fida), [company checks](https://docs.vandar.io/inquiry_service/inquiry/company_information_signature).

### Withdrawal workflow

1. Require owner scope, fresh authentication, currently verified destination version, positive amount ≥50,000 Rial, exact Toman convertibility, available earned funds, configured limits and no restriction.
2. Lock the owner wallet, reserve principal, snapshot beneficiary, persist idempotent withdrawal and audit. Merchant liquidity is a separate budget; reserve/queue locally when it is unavailable rather than promising bank submission.
3. Check durable submission freeze at the existing authorization transaction cutoff. Persist `submitting` before remote I/O. Keep the same case-sensitive tracking ID for its entire lifetime.
4. Submit settlement with merchant credentials and verified recipient details. `is_instant` controls dispatch behavior; it is not a guaranteed immediate bank credit.
5. Query by original track ID after acceptance or an unknown outcome. Process every child ID exactly once, validate destination/amount/correlation, reject missing/duplicate children, and retain unknown states for review.
6. Once the complete set is authoritative, post settled, returned and fee amounts atomically. Show partial success with paid/returned/still-pending amounts and safe references. Poll/ingest later corrections for the vendor-confirmed correction window.
7. For cancellation, distinguish unsent local cancellation from remote cancellation. Vandar exposes `PENDING` versus `ALL` cancellation semantics for split settlements; query final results after a cancellation race before releasing principal. [Cancel settlement](https://docs.vandar.io/payout_service/settlement/cancel).

Do not change bank destination on a pending payout, retry it with a new ID after a timeout, or release the full reservation merely because one child returned.

## 8. Reliability, scale and reconciliation

### Durable work and rate budgets

Retain network I/O outside transactions and the existing session-lock design until a tested replacement is warranted. Session advisory locks require direct/session-pooled PostgreSQL, not transaction-pooling semantics. A worker holds a session connection and needs another for progress; budget HTTP, jobs, money, campaigns, credential renewal, operators and replicas together.

Add a DB-backed shared request budget keyed by merchant and method class, or an equivalently durable coordinated limiter with a safe failure mode. Begin below published limits, leaving room for dashboard/operator and other-service traffic. A per-process limiter is insufficient. Classify 429/Retry-After, timeouts, transient 5xx, permanent validation, merchant permission and explicit mismatch. Use bounded exponential backoff with jitter, an overall deadline and persistent next-attempt time; polling GET is not permission to flood inquiry POSTs.

Prioritize collection verification near its window, then unresolved outgoing work, then new issuance and billable KYC. Isolate degraded services so an inquiry outage does not stop local wallet reads or unrelated booking activity. Stop admission when backlog threatens the verification window. Autoscaling cannot increase a merchant's vendor quota.

Illustrative budgeting, not a measured capacity claim: a simple successful collection needs at least send + inquiry + verify = 3 POSTs. The published 10 POST/s average therefore permits at most roughly 3.3 such collections/s before retries, KYC and other POSTs. Prefer a lower operating budget, verify scope with Vandar, and request higher capacity before a larger launch. Local wallet-only operations need no gateway request and should be load-tested separately.

Use keyset pagination for histories and bounded statement imports. Do not fan out Vandar inquiries for every client status poll; clients read local persisted state. Measure lock wait, pool wait, queue age, shared clearing contention and settlement-list cost before changing architecture.

### External reconciliation

Build a recurring importer for business transactions and settlements. Persist cursor/high-water mark and overlap windows, deduplicate external IDs, and retain correction history. Follow the documented pagination model for each endpoint; do not assume page-number and cursor APIs are interchangeable. Build a local index for payment invoice, transaction ID, track ID, original refund transaction and payment number.

Reconcile:

1. Each collected principal and fee against Vandar transaction evidence.
2. Each outgoing parent and child against bank/settlement state, including returns and separately recorded fees.
3. Local user/booking/provider/outgoing liabilities against Vandar/bank custody, deductibility restrictions, pending settlement and platform expense funding.
4. Funding-lot remainder/allocation history against ledger balances.
5. Orphan external payments, unknown local references, old missing tokens, missing fees, external manual transfers and later corrections.

Unmatched incoming cash belongs in a suspense/review bucket until ownership is proven. Never guess the owner from amount/name. A reconciler creates exceptions and safe idempotent transitions; it cannot rewrite balances to force equality. Dashboard/manual Vandar actions must be imported and explained too.

Proposed alerts: oldest unverified collection approaching 20 minutes, stale request without token, stale outgoing by bank window, KYC retry/cost spike, insufficient merchant/fee balance, credential rotation uncertainty, ledger/lot mismatch, reconciliation drift, queue/pool saturation and repeated signature failures. Separate `last_attempt_at` from `last_state_change_at`: repeated polling must not make stuck work look healthy.

### Webhooks

Webhooks accelerate recovery; durable polling remains the fallback. Persist a deduplicated inbox before acknowledging. Bounded body, strict method/content type, constant-time signature comparison, replay controls and endpoint-specific keys are required. Never log raw KYC/payment payloads.

- Direct debit documents `X-Vandar-Signature` with timestamp and v1 HMAC over timestamp + comma + JSON payload. v0 uses a public test secret and must be rejected in production. Docs suggest a 5-second replay window; test clock skew and actual retry signing behavior before fixing production tolerance. [Mandate creation](https://docs.vandar.io/direct_debit_service/mandate/create).
- Cash-in documents `X-Signature`, base64 HMAC-SHA256 and a support-provided token. The example signs PHP JSON encoding; obtain exact byte/canonicalization fixtures rather than assuming Go re-serialization is identical. It does not establish the direct-debit timestamp format. [Cash-in webhook](https://docs.vandar.io/avand_service/cash_in_by_code/webhook).
- Ravand uses its own webhook configuration and X-Signature scheme. Inquiry can suppress a corresponding later webhook, so an integration must converge from either source. [Ravand settings](https://docs.vandar.io/ravand_service/setting/set_config).
- Regular settlement/refund pages expose `notify_url`; do not assume another service's signature protocol applies. Confirm signing/retries with Vandar. Until authenticated semantics are established, any callback can only schedule a rate-limited server inquiry, never authorize a posting.

## 9. Optional services, with explicit boundaries

### Vandar customer directory and customer wallet

Use remote customer records when customer-linked bank accounts, cash-in codes or registered-customer KYC are needed. Persist the Vandar customer ID against the local owner, not phone-derived lookup on every request. Creation/update detail examples use v3 while parts of the overview still show v2; verify the exact contract before implementing. Avoid creating duplicate remote customers across personas. [Create individual](https://docs.vandar.io/customers_service/customers/create_individual).

The customer wallet exposes balance/deposit/withdraw and tracking IDs. Its documentation does not establish a bank-funded custodial subaccount, escrow reservations, or atomic distributed booking debit. Keep it unused by default; if required commercially, implement an outbox-driven mirror with reconciliation and a clear authority boundary. Never credit the platform simply because a remote administrative wallet deposit returned success. [Customer wallet](https://docs.vandar.io/customers_service/wallet).

### Direct debit

Treat bank mandates as explicit, revocable user consent with amount/count/date limits. Fetch eligible banks and capabilities. Persist the mandate intent; redirect to the bank; verify once and recover through search. Documentation limits one active/pending mandate per user/bank/business, and the creation/confirmation windows are 20 minutes. [Mandates](https://docs.vandar.io/direct_debit_service/mandate/create), [verify](https://docs.vandar.io/direct_debit_service/mandate/verify).

Use direct debit initially only for user-initiated top-ups. An automatic top-up schedule requires separate consent and user controls; an appointment balance request does not create a standing debit authorization. Persist a withdrawal track ID before submission; serialize per mandate, observe bank limits and upstream retry behavior, and query by track ID on unknown outcomes. DONE credits a rail-specific lot; FAILED/CANCELED/REVERSED must follow explicit no-credit/compensation rules. Bank account details can arrive late. [Withdrawal](https://docs.vandar.io/direct_debit_service/withdrawal/create), [inquiry](https://docs.vandar.io/direct_debit_service/withdrawal/show_with_track_id).

Direct-debit refunds are a separate enabled service tied to `withdrawal_id`. The documented create request has no partial `amount` parameter; do not promise arbitrary partial original-source refunds for spent direct-debit lots. Either obtain a supported partial-return contract or constrain the feature until a truthful return policy exists. [Direct-debit refund](https://docs.vandar.io/direct_debit_service/refund/create).

### Avand and identified bank deposits

Avand manages business bank account balance/statements and account-funded settlements. Cash-in codes can map incoming transfers to registered customers, with suspicious-payment review and unknown source IBANs. Current overview says identified deposits require embedded banking for a legal business, while older descriptions/webhooks discuss Vandar-account destinations too. Obtain merchant-specific entitlement and destination confirmation. [Avand](https://docs.vandar.io/avand_service/avand), [identified deposits](https://docs.vandar.io/avand_service/cash_in_by_code).

Credit only confirmed, uniquely identified deposits after authenticating and reconciling evidence. Handle duplicated events, unknown codes, deleted mappings, suspicious transfers, absent source IBAN and returns. Bank-deposit funding requires its own refund rail/policy, not an IPG transaction ID. Business-to-bank sweeps are custody movements, not user wallet credits.

### Batch, queued and instant settlement

Batch settlement reduces submission overhead but does not change per-beneficiary liability. It uses a SHA-512 hash of serialized batch entries; fix serialization, order and exact accepted values and test against Vandar fixtures. Persist the exact batch membership and each track ID. A batch accepted count is not bank payment confirmation. [Batch creation](https://docs.vandar.io/payout_service/settlement_batch/store).

Queued settlement may wait for upstream liquidity; its DONE describes dispatch and must not be displayed as beneficiary paid without downstream settlement proof. Local reservations remain while queued; cancellation requires authoritative convergence. Confirm its amount units independently. [Queued settlement](https://docs.vandar.io/payout_service/settlement_queued/store).

Instant service eligibility, health, bank/time/amount limits are dynamic. Prefer bank-provided estimates over an instant promise. Keep ordinary settlement fallback explicit and avoid duplicate alternate-rail submission after an unknown result. [Bank health](https://docs.vandar.io/payout_service/settlement/banks_list).

### Ravand banking, cards and credit

Ravand is a separate bank-account/card product: business configuration; static reference lists; applicant registration and updates; identity documents/video; finalize/inquiry/postal tracking; activation/PIN/block; hosted-bank issuance; reissue/OTP; card operations; account balance/statements/transfers; credit allocation; bank-account debit grants. These are inventoried, but not necessary to launch this appointment platform's payment requirements. [Ravand](https://docs.vandar.io/ravand_service/ravand).

If later adopted, keep bank/card lifecycle, private document storage, OTP and revocable grants separate from app wallet accounting. Prefer bank-hosted flows where appropriate. Never store PIN/CVV/OTP. Card blocking is documented as irreversible; PAYA/SATNA inquiry warns of possible status changes for three days. Card-to-card currently lacks a final transaction-status API and relies on statements, so it is unsuitable as an assumed instant automated provider-payout replacement. [Block](https://docs.vandar.io/ravand_service/card_block), [transfer inquiry](https://docs.vandar.io/ravand_service/bank_operation/paya_satna_inquiry), [card transfer return](https://docs.vandar.io/ravand_service/card_operation/redirect).

Ravand credit is a bank credit facility, not free wallet money. Credit spending/repayment and pledged assets require their own ledger, collateral/credit policy, consistency checks and independent product approval. Never mix credit-limit adjustments with cash top-ups. [Credit payments](https://docs.vandar.io/ravand_service/credit/all_payments_inquiry).

## 10. Product polish and support

Provide one clear money home per persona with available/held/reserved/earned figures, accessible Toman inputs and exact Rial API values. Show how much will come from wallet and gateway before confirmation, including any extra top-up. Empty history, failed load and stale data are different states.

For payment receipts show purpose, amount, wallet contribution, bank contribution, booking application, leftover credit, safe tracking reference and current next action. “Bank payment verified” must not imply “appointment confirmed.” Provide resumable pending-payment navigation and a manual refresh; stop terminal/offline/hidden polling and deduplicate reads.

For KYC show which information needs correction without exposing full national code/IBAN. For payouts show bank destination masked, request date, status/estimate, paid/returned/pending breakdown and a support reference. Retain the exact idempotent command after ambiguous responses; changing inputs must not mutate that command.

Add cursor pagination, receipt downloads with authorization, finance notifications from committed outbox events, and accessible Persian RTL error/focus states. Exports must be private, expiring and audited; sanitize CSV formula injection. Do not leak private money/identity data into analytics, session replay, public tenant metadata, localStorage or the service-worker cache.

Support needs safe exception queues, restricted inquiry and evidence-based compensating actions. Use explicit operator permissions and audit actor identity independently of a freely supplied CLI label. A kill switch stops new admission or new submissions; it must not stop reconciliation of already accepted obligations.

## 11. Open external inputs and release gates

Engineering can implement simulators, schemas, invariants and UI before these answers arrive. Real activation remains gated by the relevant answer and evidence:

| Input | Why needed | Owner |
| --- | --- | --- |
| Merchant's enabled IPG/refund/KYC/Shahkar/settlement products and limits | Credentials alone do not grant service capability | Merchant operator + Vandar |
| Refund denomination, reference format, partial limits, lookup and retention | Prevent wrong-amount returns and permanent unknown refunds | Finance + Vandar |
| Exact fee/net behavior and merchant fee payer | Gross user credit must reconcile with custody and expenses | Finance + Vandar |
| Gateway lost-token lookup/retry contract and invoice behavior | Avoid unsafe assumptions about duplicate issuance | Engineering + Vandar |
| Regular settlement/refund signing, eventual consistency and correction window | Authenticate callbacks and converge after late bank changes | Engineering + Vandar |
| Approved local testing domain/subdomain, callback, referrer and egress restrictions | Device tests must exercise the same browser/network contract as production | Infrastructure + Vandar |
| Which services have sandbox accounts, fixture identities/cards/IBANs and error simulation | Public test signature examples do not establish a full service sandbox | Test operator + Vandar |
| Merchant custody/marketplace-wallet arrangement, service terms, retention and eligibility | Launch the intended funds flow under the actual merchant agreement | Founder + finance operator |
| No-show, post-completion disputes, joint/foreign/legal ownership and account-linking policy | Avoid invented penalties, eligibility or balance merges | Founder/product |
| Load envelope, hardware, bank windows, on-call and support owner | Convert “lots of requests” into measurable acceptance | Founder + engineering |

The first implementation work is **VD-01 configuration/capability preflight**, followed by **VD-02 contract/error adapters** and **VD-03 deterministic finance simulator**. See the backlog for the complete dependency graph. Do not mark existing V1-23 vendor acceptance complete from this plan or from mocked tests.
