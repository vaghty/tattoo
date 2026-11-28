# Finance v1: local use and release gates

Implemented 2026-10-21 on the existing Go/PostgreSQL ledger. This is a minimal
wallet, booking-payment and provider-settlement release. The broader research
cards in `implementation.md` remain a roadmap, not a claim that every Vandar
banking product or every proposed refinement has shipped.

## What is implemented

- Customer wallet top-up, wallet-only and split booking funding, surplus top-up,
  late capture to wallet, full cancellation release, post-service settlement,
  source-lot refunds, provider income reservation and payouts.
- Provider top-ups credit `provider_spending:<id>`. This purchased balance buys
  SMS credits or returns to its original source; it cannot be withdrawn as
  service income. `provider:<id>` contains earned service income. The two login
  realms remain separate even if they use the same mobile number.
- A durable `requesting` boundary before IPG token creation. Lost responses are
  reviewed, never blindly resent. Merchant-recovered tokens require an audited
  attach command followed by ordinary amount/invoice/reference verification.
- National-code checksum, IBAN checksum, real Jalali birthday validation,
  name/birthday identity match, IBAN ownership and Shahkar against the login
  phone. Checks persist per input version. Successful checks survive retries;
  ambiguous paid-check responses require review instead of repeated billing.
- Fresh OTP for KYC changes and withdrawals, with an inline renewal form.
  Renewal uses the existing login flow and 10-minute server freshness window;
  it is not a new action-specific, single-use authorization protocol.
- Stable outgoing IDs, immutable destination snapshots, freeze controls,
  principal conservation, duplicate-child and beneficiary validation, partial
  payout display, and local cancellation before submission authorization.
- Scheduled capped retries with jitter, merchant/method request spacing shared
  through PostgreSQL, bounded worker connections, and existing shutdown drain.
- Refund scans persist page, fixed upper time boundary and matching children.
  Each worker attempt reads one page, without the former 100-page ceiling.
  Missing results stay uncertain. Scans discard destination PII before storage.
- Statement import and rolling refresh, exact Toman-to-Rial conversion,
  immutable redacted evidence, collection mismatch reporting, encrypted-data
  preflight and an independent durable local simulator.

No new runtime services or third-party packages were introduced. Migrations
022–024 are additive. Existing ledger rows and migration checksums are retained.

## Key and credentials

`FINANCE_KEY_B64` was generated as 32 cryptographically random bytes after
checking that the development database had no existing encrypted finance
records. It is stored only in the ignored `.env`, mode 0600. Its value is never
part of documentation, test output or Git. Preserve it in the deployment secret
store and an independently secured backup alongside the matching database
backup. Changing it makes existing KYC, payout destinations and rotating Vandar
credentials unreadable. The auth and finance keys must differ.

`VANDAR_REFUND_AMOUNT_UNIT` remains an explicit merchant-confirmed setting.
Having `rial` or `toman` in `.env` validates configuration, not the vendor's
contract. Do not infer the unit from examples or treat local tests as proof.

## Local simulator on your device

The simulator uses the actual API, migrations, ledger, locks and workers. Its
external payment state lives in a separate table so application transactions
cannot roll it back. It performs no Vandar or bank requests. It must use isolated
test authentication and cannot be selected in production.

Run from the repository root:

```sh
python3 scripts/finance.py simulator infra
python3 scripts/finance.py simulator migrate
python3 scripts/finance.py simulator preflight
python3 scripts/finance.py simulator dev
```

In another terminal:

```sh
make frontend dev
```

Use `http://localhost:3000`, OTP `123456`. If the usual backend already occupies
18082, stop it with `make backend kill` before starting the finance profile.
`make backend dev` remains the ordinary mock-booking environment and does not
load finance credentials. The supervisor cannot run both backends on one port.
Agents did not start either application server for this delivery.

Simulator infrastructure is initialized and migrated on this device. It uses
PostgreSQL 35432 and Redis 36379; the ordinary development and automated-test
volumes are separate. To use a LAN browser, set the same exact `DEV_ORIGIN` for
both frontend and simulator commands. Restart after environment changes.

1. Sign in as a customer, open `/wallet/`, and top up. On the payment screen use
   **شبیه‌سازی پرداخت موفق** or **شبیه‌سازی پرداخت ناموفق**. The page polls the
   resulting authoritative ledger status. No real-money gateway link appears.
2. Book a published provider service with a prepayment. Try full wallet,
   gateway-only and split payment. A remainder below 100 تومان is rounded up
   to the IPG minimum with the surplus explicitly retained in the wallet.
3. Cancel before service and confirm held funds return. Pay after hold expiry
   and confirm money remains in the customer wallet without rebooking a slot.
4. As provider, complete a funded service. Earned income becomes withdrawable;
   top-ups appear separately as purchased credit. Buy SMS credits from that
   purchased balance. Campaign sending stays disabled in this profile.
5. Submit syntactically valid identity details. The simulator supplies synthetic
   matches; this does not certify those details against real identity records.
6. Request a source refund or provider payout. Copy its outgoing ID from the
   report; choose the external result and reconcile:

```sh
python3 scripts/finance.py simulator report
python3 scripts/finance.py simulator simulator-control OUTGOING_ID settled
python3 scripts/finance.py simulator reconcile outgoing OUTGOING_ID local-operator 'local successful payout test'
```

Other simulator outcomes are `pending`, `failed`, `returned`, `partial`, and
`timeout_after_accept`. The latter changes the fault on an existing synthetic
record; automated tests seed it before submission to test lost responses.
`partial` settles half (rounded to whole Toman) and returns the rest. A new
unsent outgoing request can be canceled in the wallet UI; once authorized it
must resolve by inquiry. `report` intentionally exits nonzero when attention is
needed, including unknown requests. Never reset the journal to make it green.

## Live Vandar locally

This profile uses a different volume and ports: PostgreSQL 45432, Redis 46379.
It loads `.env` as data, without shell execution; explicitly inherited process
variables override file values, while profile safety settings remain fixed.
It uses real Kavenegar OTP, real Vandar credentials and real money.

```sh
python3 scripts/finance.py live infra
python3 scripts/finance.py live migrate
python3 scripts/finance.py live preflight
# Operator starts this only after reviewing the live acceptance checklist:
python3 scripts/finance.py live dev
```

Set `FINANCE_ORIGIN` to the exact Vandar-approved HTTPS origin that forwards
both the frontend and `/v1/` to this device. The callback is
`<origin>/v1/payments/return`; retain the origin Referer on the gateway link.
Arrange HTTPS/domain registration and routing yourself; localhost simulation
cannot prove these merchant restrictions. Use consenting test identities and
small real amounts for live acceptance. The preflight is local/read-only and
never refreshes tokens or makes a paid identity inquiry. Production refuses a
database containing simulated vendor records.

## Operator recovery

The production binary accepts the same `money` commands after explicit migrate.
Commands operate through the host authorization boundary; operator labels are
an audit trail, not an authentication mechanism.

```text
money preflight
money report
money submission-status
money submission-freeze EXPECTED_VERSION REQUEST_ID OPERATOR REASON
money submission-resume EXPECTED_VERSION REQUEST_ID OPERATOR REASON
money reconcile payment|outgoing|kyc ID OPERATOR REASON
money credentials-reset OPERATOR REASON
money attach-token PAYMENT_ID OPERATOR REASON
money statement-import
money statement-refresh
```

For `attach-token`, supply `FINANCE_RECOVERED_TOKEN` through a protected process
environment, never a command-line token argument or documentation. The command
only attaches to a tokenless requesting/review payment, keeps the same payment
ID and records the operator/reason. It does not mark the payment paid.

`statement-import` advances one 100-row ascending page per invocation.
`statement-refresh` independently walks old pages and starts over after reaching
the end, allowing older status changes to be observed. Schedule these commands
externally at a conservative interval, then run `money report`. Imported records
never automatically change the ledger. A zero ledger sum is not evidence of
external cash reconciliation. Collection mismatches are surfaced; payout-child
correction accounting and full merchant cash/fee reconciliation remain release
operations requiring review, not automatic balance repair.

When an outgoing operation is `submitting` or `pending`, retain its original ID
and reserved principal. Never retry its create request because of a timeout.
The queued refund expires after 24 hours if it has yet to be authorized for submission.
The wallet returns its reservation and shows that the submission deadline expired.
After authorization, an overdue refund appears as needing review and keeps its
reservation and original inquiry reference.
An audited `reconcile` reopens only inquiry for a reviewed outgoing request or
a payment that already has a token. It never resends a payout/refund or a paid
KYC check. If a KYC or tokenless payment is `review`, investigate the original request; do not
replace unknown evidence with success. Do not set database balances manually.

## Production launch gates

Use the same Go binary, migration set, stable secrets, static frontend and
PostgreSQL schema. Keep DB pooling in session mode because financial workers
hold session advisory locks across network calls. The existing pool budget
reserves a connection for progress; the minimum supported pool is two.

Before enabling live admission, retain evidence for:

- Merchant feature entitlements, exact refund units, permitted IPG origin and
  callback, amounts/fees and KYC/Shahkar behavior for your actual account.
- A real top-up, split booking, cancellation/refund and provider payout with
  matching merchant/bank receipts and source-principal conservation.
- Duplicate callbacks, expiry, offline/reconnect, unknown acceptance and a
  process restart in the deployed network topology.
- Database-plus-key backup restoration, credential rotation and recovery from
  an uncertain rotating token, and the outgoing freeze runbook.
- Measured throughput/queue age on production-equivalent hardware, including
  vendor latency and quota. Local concurrency tests establish invariants, not
  an unlimited-request guarantee or a production SLA. Start with a small canary.

## Deliberate v1 limits

The application uses the existing short bounded wallet histories (100 journal
rows, 50 payments, 100 outgoing requests). Full cursor history/export, full
merchant cash reconciliation, automatic compensation for later bank corrections,
remote cancellation, action-specific one-use OTP proofs, KYC cost dashboards,
and additional notification delivery are not claimed as implemented here.
Large multi-page refund histories remain eventually reconciled; alert on age.

Persona linking, organization/legal/foreign identity onboarding, Direct Debit,
Avand, Ravand, batch treasury and other optional catalogue services remain
separate product work. Admin/operator identities do not receive spendable
wallets. Do not auto-link provider and customer balances by phone number.
