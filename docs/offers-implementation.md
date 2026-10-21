# Offers, promotions and loyalty

Implementation in progress. This document records the integration contract and
will be updated with verification evidence before handoff.

- Existing single business/practitioner/location model, PostgreSQL and realm
  sessions remain authoritative. Amounts are integer Rial; the UI accepts Toman.
- Public visibility never implies eligibility. Personalized discovery uses
  customer routes because customer cookies are scoped to `/v1/customer/`.
- One best discount, then priority, then stable offer ID. No implicit stacking.
- Booking/confirmation validity is checked at confirmation. Appointment schedule
  restrictions apply to the entire appointment interval in Asia/Tehran.
- Reservations consume limits and budget; expiry/failure releases them.
  Cancellation restores eligibility by default, preserving history.
- Loyalty uses real completed appointments, excluding simulated payments.
  Monthly challenges use Jalali calendar months in Asia/Tehran.
- Changes never rewrite historical pricing or redemption snapshots. Confirmed
  promotional appointments may only move within their snapshotted schedule.
- Birthdays are customer supplied and optional, separate from provider financial
  identity and provider-owned private contact notes.
- No app servers, real SMS, live payments or deployments are started by this work.
