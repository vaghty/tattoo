# Integration status

## Implemented connections

- Staff: independent Go realm. Host enrollment, random OTP, mandatory TOTP,
  device binding, allowlist, absolute/idle sessions, CSRF, step-up and revocation.
- Businesses: authorized global search (including exact verified-account phone
  lookup), cursor list, status, profile/services/hours/exceptions detail. Publication
  is explicitly separate from verification and actual available capacity.
- Customers: independent customer accounts only; no provider private CRM fields.
  Booking links preserve separate customer/provider principals.
- Bookings: persisted service/price snapshot, policy version when present, exact
  Rial strings, current payment/hold state and recorded shop-event chronology.
  No administrative booking mutation or new cancellation calculation exists.
- Overview: actual registered/published business counts and Tehran-day booking
  counts. Metrics link to filtered source lists. Missing measures are explained.
- Inbox/support: persistent cases, business/customer/booking links, category,
  priority, optional explicit due date, owner, claim/assign/comment/pause/escalate/
  resolve/reopen. Versioned/idempotent commands and immutable transition evidence.
  Queue ordering prioritizes urgent, then high, then normal, with stable cursors.
- Audit: admin request outcomes plus scoped read/command evidence; searchable
  actor/action/resource/request/date. Protected history cannot be edited/deleted.
- Finance: permission-restricted read projections for payment/outgoing status;
  no tokens, bank destinations, ledger writes or success simulations.
- Notifications: persisted transactional SMS state/attempts, linked booking,
  minimized data. No send/retry button or campaign body disclosure.
- Policies: read-only current `free-wallet-v1`, preserving original booking terms.
- Staff: minimized directory, valid session counts and audited fresh-auth revoke.

The contract is documented separately in `openapi.json` in this directory to keep
admin-only types/docs out of `web/` and preserve its in-flight generated contract.
The main Go OpenAPI and provider/customer files have concurrent independent edits;
do not regenerate or overwrite those as part of this admin frontend.

## Absent or intentionally gated

No invented reviews, verification badges, staff lists per business, branches,
no-show transitions/scores, customer suspension, message search, SLA, refunds,
payout execution, financial approval thresholds, commission edits, paid rankings,
subscriptions, private-data export, AI or fabricated statistics. Existing money
adapters are not live merchant acceptance. Provider direct-link/catalog source
attribution is not inferred from a customer booking. Current customers lack a
general restriction state; the UI explicitly reports it unavailable.

The Action Inbox contains real persisted staff cases. Automatic exception
ingestion/deduplication, notifications to subjects, attachments, SLA escalation
and external conversation delivery are not yet integrated. Resolving a case
does not claim that money moved, a message delivered or a restriction applied.

Release 0's restricted investigation workflow is integrated. Every PRD feature
has broader acceptance requirements: partial slices remain `In Progress` in
the feature matrix. Staging/live acceptance and later releases remain open.
