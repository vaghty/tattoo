# Production payment activation — 2026-11-07

Founder explicitly authorized payment activation, verification and deployment.
Production uses the existing Vandar adapter and ledger; no migration or monetary
journal repair was introduced. Auth and finance encryption keys were preserved.

## Verified

- Private payment candidate: production Vandar configuration and encrypted-data
  preflight passed. Payments/refunds enabled, KYC/payouts/campaigns off.
- Supplied historical access token expired 2026-10-23. Its refresh attempt failed
  and the application fenced credential rotation. The founder supplied a fresh
  token pair; the audited `money credentials-reset` command reseeded it.
- Credential renewal and authenticated merchant statement import succeeded.
  No card charge, payout or source refund was submitted by that verification.
- Focused real-PostgreSQL race suite passed for `./internal/money`,
  `./internal/httpapi` and the main package; vet passed. The first process-death
  run refused Docker-internal DB host/port, as intended. Corrected verification
  uses isolated `barbers_test` on `127.0.0.1:15432`, never production data.
- Production payment/refund configuration activated; finance worker running,
  configuration/encryption preflight valid and HTTPS smoke checks passed.
- A small maintenance container periodically imports one statement page and
  invokes the existing credential path so quiet traffic cannot let tokens lapse.
  It uses two DB connections and does not submit payments, refunds or payouts.

## Live amount finding and repair

The operator's 1,000-Toman test intent `pay_01M6V5B6DB016N75ZXFVYEHWPP`
entered review without a gateway token or ledger credit. Other larger intents
received tokens. A separate unpaid diagnostic request under a fresh ID returned
HTTP422 with the explicit gateway error that amount must be at least17000 Rial.
The diagnostic was rejected; no payable token or money movement was created.

The published generic minimum of1000 Rial is insufficient for this merchant.
`PAYMENT_MIN_AMOUNT_RIAL=17000` is the observed production setting. The patch
rejects undersized gateway amounts before intent creation, publishes the same
minimum in wallet/booking-money reads, and uses it for the explicitly displayed
booking top-up/surplus calculation. Wallet-only movements and zero-deposit
bookings retain their behavior. Existing quotes, prices and journals are unchanged.

Regression verification checks rejection without a persisted intent, exact
minimum capture/duplicate processing, wallet balance conservation, exposure of
the configured minimum, and rejection before calling the external adapter.
The patched race suite passed all three scoped packages. Static export,
contract freshness and per-route budgets passed during the patched image build.

## Acceptance still requiring cardholder evidence

The founder was asked to complete a fresh2,000-Toman wallet top-up and provide
its payment ID. Confirm live inquiry/capture, exactly-once ledger credit,
callback return and original-source refund against merchant/bank receipts before
calling end-to-end bank settlement certified. Earlier tokenless review intents
were not resubmitted or arbitrarily changed to success/failure. No funds were
refunded without a captured source payment.

## Private evidence

`.release/payment-tests-corrected.log`, `.release/payment-activation.log`,
`.release/payment-minimum-tests.log`, `.release/payment-minimum-build.log`,
`.release/payment-minimum-release.log`, and the rejected diagnostic record under
`.release/`. Secrets are in ignored mode0600 files and encrypted credentials are
in PostgreSQL. Never copy token values into this document or logs.

## Deployed minimum fix

`vaghty-barbers:payment-minimum-20261107` deployed successfully. Both the app
and finance-maintenance use this image. The production minimum is17,000 Rial;
configuration/encryption preflight, finance-worker readiness and all public
HTTPS smoke checks passed. All production-image checks and the scoped real-DB
race suite passed. A completed2,000-Toman checkout and source-refund receipt
are still pending from the cardholder; do not mark bank acceptance complete.
