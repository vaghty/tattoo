# Automatic collection recovery and authenticator enrollment

The production collection incident was caused by comparing Vandar's surcharge-inclusive `amount` directly with the stored invoice principal. The transaction inquiry returned the matching invoice, gross 118,500 Rial, net 102,000 Rial, and gateway fee 16,500 Rial for a 100,000 Rial invoice. By the time it was investigated, Vandar reported code 3 (expired). An audited reconciliation resolved the local payment to failed; this does not prove the bank debit has been reversed, and no replacement charge or fabricated paid entry was made.

The fix keeps token, invoice, reference, amount and fee checks. It accepts payer-funded fees when the validated net proceeds cover the principal, charges only merchant-funded fees to platform expenses, and posts any excess net proceeds to `system:gateway_suspense` with an idempotent transfer. This avoids treating the unexplained excess as business revenue or customer credit. Gross/net/fee inconsistencies and underpayments remain uncredited.

Payments with a stored gateway token continue scheduled inquiry even after a mismatch, with the existing bounded backoff and worker lock. Customer payment and booking reads present these as verifying, allowing polling to continue instead of demanding staff approval. Missing-token request ambiguity still cannot safely issue another payable token automatically. Confirmed captures and booking allocation remain atomic and idempotent; expired bookings retain the existing wallet recovery behavior.

Authenticator enrollment now has a distinct first-use step with a locally generated QR and the manual key. The code entry appears after the user adds the account to their authenticator. No enrollment secret is sent to a QR service. Existing enrolled accounts continue directly to the code step.

Validation: payment package race tests against isolated PostgreSQL and `go vet` passed, including recovery from review with payer fees, booking confirmation, suspense accounting and repeated-processing protection. Admin export validation and browser QR decoding are part of release acceptance.

Vendor contract: https://docs.vandar.io/ipg_service/ipg/transaction and https://docs.vandar.io/ipg_service/ipg/verify (read 2026-11-14). The transaction endpoint documents expiry after 20 minutes without confirmation; `amount` may include payer-funded fees and `realAmount` represents merchant proceeds.
