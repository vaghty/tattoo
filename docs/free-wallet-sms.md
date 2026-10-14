# Free appointments, wallets and SMS

This release supersedes older commission/guarantee-fee rules and deferred wallet/campaign scope in `plan.md`, `proposal.md`, and the parent CANON for this standalone application. Booking policy is `free-wallet-v1`: no commission, booking fee or customer penalty. Historical quote snapshots remain unchanged; old quotes cannot create new bookings. Historical manual/mock receipts never create wallet credits.

## Product behavior

- Customer `/wallet/`: independent login, balance, recent transaction/payment history, booking history, top-up, original-source refunds. Wallet credit works across businesses. Customer cancellation before service starts restores held funds. Provider cancellation before completion restores funds too.
- Booking: choose prepayment between provider's deposit and total. Explicit wallet contribution is reserved; gateway funding fills the remainder. Extra funding stays in the wallet. Expired holds are never revived by a late payment. Zero deposits need no gateway.
- Completion releases paid online funds only. Manual receipts never create wallet earnings. The provider can request the exact remaining balance; the customer explicitly approves payment. Offline settlement is serialized against online payment. Outstanding balances do not auto-debit a customer wallet.
- Provider `/provider/money/`: pending funds, earned balance, KYC, withdrawals and status history. KYC is independent of publishing. Bank changes invalidate eligibility. Withdrawals require OTP authentication within ten minutes and a verified identity/IBAN. Minimum withdrawal is 5,000 toman. Bank transfer timing is not promised as instant.
- `/provider/campaigns/`: credits at 1,000 toman per segment per recipient. Purchase credits directly through the gateway. No expiry or credit transfer/cash-out. Draft → eligible existing clients → exact final-message preview/cost → explicit send. The Persian footer and business name count toward UTF-16 segment length. Messages are limited to 500 selected clients per campaign and 1,000 body characters.
- Permission is recorded by client phone within a business; existing clients have no implicit consent. Unsubscribe cannot be overridden by a provider. Queued recipients are checked again before sending. Rejected-before-acceptance sends restore credits; accepted but undelivered sends remain charged. Delivery and acceptance are separate counters.
- Pinning, paid rankings, campaign scheduling, variable final service prices, instant payouts and customer bank withdrawals are not implemented.

## Money and security

Postgres is authoritative. Each immutable transfer records equal debit and credit sides; a database trigger updates locked account balances and prevents negative user balances. Wallet funds retain their original top-up allocations. Cancellation/completion triggers close every booking transition, including expiry and unpublication. Refunds and withdrawals reserve funds before external calls. Each logical command has scoped idempotency. External references are unique. Unknown outcomes do not become failed outcomes and are never blindly resubmitted.

Network I/O occurs outside transactions. Process-level work is coordinated across instances with PostgreSQL session advisory locks; persisted operation states survive crashes. Existing unresolved work continues to be queried when new-operation switches are off, provided credentials remain configured. Financial records and KYC are never cached in the PWA or localStorage. KYC uses a separate AES-GCM context and key; identifiers are masked on read. No raw vendor responses are returned to the app.

## Deployment prerequisites

Additive migrations 012–016 must be applied using the existing migrate command before deploying. Back up the database and both encryption keys. Never regenerate `AUTH_KEY_B64` or `FINANCE_KEY_B64` for an existing database.

Configuration is documented in `.env.example` and passed through production Compose. All feature switches default off. Set production `PAYMENT_PROVIDER=none` (not `mock`), exact HTTPS `APP_ORIGIN`, payment API key, business access token and business name, and finance encryption key. Customer top-up requires both `PAYMENTS_ENABLED=1` and `REFUNDS_ENABLED=1`. KYC and payouts have separate switches. Campaigns require an approved promotional sender and available upstream SMS funds; OTP remains a separate adapter/template.

Before enabling refunds, confirm the merchant API's refund denomination (`VANDAR_REFUND_AMOUNT_UNIT=rial|toman`) and verify partial refund, original-source return, and stable `payment_number` lookup through the settlement list. Current public refund documentation does not state the amount unit. Do not infer it from gateway/payout units. Live credentials and sandbox membership were not created by this implementation.

Configure the gateway to charge external fees to the merchant. The app credits the gross paid amount; gateway and bank fees are posted separately to platform expenses. Configure the public return URL `/v1/payments/return`. Payment truth is determined by authenticated inquiry/verification, not URL parameters. The gateway requires an origin referrer; the payment link deliberately uses `referrerPolicy=origin`.

The current gateway uses v4 collection/transaction/verification, v3 identity/IBAN matching and payout creation, and v4 settlement inquiry/list. Verification is one-shot: a successful remote verification followed by a local crash recovers via transaction code 2. A partial bank payout retains the reservation until all child transfers are terminal, then posts paid and returned portions separately.

## Operation and recovery

The application polls persisted pending financial operations and SMS recipients; no additional queue process is required. Unknown SMS sends are queried using the original local ID. After eleven hours without an external ID they move to review rather than being resent beyond the documented lookup window.

Run the built backend from a restricted operator environment:

```
./barbers money report
./barbers money reconcile payment PAY_ID OPERATOR 'Reason for checking this payment'
./barbers money reconcile outgoing OUT_ID OPERATOR 'Reason for checking this withdrawal'
./barbers money reconcile kyc PROVIDER_ID OPERATOR 'Reason for checking this identity'
```

The report emits only identifiers, counts and journal consistency, and exits nonzero for discrepancies/stale obligations. Reconciliation is audited and reuses the existing operation; it cannot invent a transfer or change a balance. Capture output in the existing monitoring system. Alert on nonzero report status, repeated financial worker warnings, stale SMS, low payment/SMS provider funds and credential expiry. Verify operator evidence against the upstream account before resolving any discrepancy. Do not repair financial history through raw SQL.

Unresolved outgoing operations keep funds reserved. A timeout after payout/refund submission never triggers another submission. Refund inquiry uses the original stable payment number; missing vendor evidence remains pending. A disabled new-sales switch must not be accompanied by removing credentials while obligations remain.

## Acceptance

Automated coverage includes Postgres concurrency, capture idempotency, allocation restoration, expiry/capture races, original-source refund reservation, payout timeout/partial returns, cross-realm reads, immutable journals, fee-free quotes, KYC mismatch, SMS segmentation/consent/recovery, UI and static-export checks.

Production acceptance still requires actual enabled merchant capabilities and controlled end-to-end collection, partial refund, KYC/IBAN match, bank payout, promotional delivery/unsubscribe, and reconciliation against real statements. Do not claim live success from fixtures or enable features before these checks pass. No app server is started by the export-only browser tests.

## Credential renewal

Business access tokens last five days and refresh tokens ten days in the current vendor contract. Supply both initial values in the protected environment. The backend rotates them before expiry and persists the replacement encrypted in Postgres under FINANCE_KEY_B64, coordinated across workers. Environment seed values never overwrite a newer stored token. A crash/timeout during rotation is uncertain and blocks further business API calls rather than overwriting credentials. Alert on `credentials_attention` in the report. Obtain a fresh pair through the merchant dashboard, update the protected environment, and run `./barbers money credentials-reset OPERATOR 'Reason for replacing credentials'`. This audited operation re-seeds credentials; it never changes money.
