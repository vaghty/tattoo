> Current policy (2026-10-14): fee-free appointments, real wallets and paid SMS are specified in [free-wallet-sms.md](free-wallet-sms.md). This supersedes older fee, commission and deferred-money/campaign statements below.

# Customer profile and booking MVP

Implemented 2026-10-02. The delivery plan is in
[customer-booking-mvp-plan.md](customer-booking-mvp-plan.md).

## Provider setup and public profile

Each saved workspace receives a unique default `barber_…` username. Providers
can edit it from their profile; validation, uniqueness, version conflicts and
idempotency are enforced by the API. Changes are limited to once per day and old
usernames remain reserved aliases. Go redirects aliases to the current URL.

The canonical public address is `/business/@username`, including in Next development
at `http://localhost:3000/business/@username`. The static production build relies
on the Go route handler to resolve the username and serve the business shell.
Unpublished and missing profiles do not expose their content.

The mobile Persian RTL profile includes an avatar, optional editable bio, existing
posts and stories, services, hours/address, sharing, and a prominent booking action.
There is no customer login action in the profile header. Empty content is presented
honestly. Providers manage their existing media and services using the provider UI.

## Booking journey

1. Select one or more active services.
2. Choose a day and a start time that fits the full service duration. Availability
   accounts for working hours, exceptions and existing occupancy, in Tehran time.
3. Review service snapshots, total duration, prices, minimum deposit, optional
   prepayment, amount due now and remaining service balance. The current policy
   charges no guarantee fee, commission or cancellation penalty.
4. Verify a customer phone through the independent customer OTP realm. A provider
   session cannot authorize checkout. An existing valid customer can explicitly
   continue with that identity. Complete the customer name if missing.
5. Hold the selected appointment for five minutes, then confirm using zero
   deposit, wallet funding or the configured gateway. Mock payment is a labelled
   local/test mode; live gateway acceptance remains pending.
6. Receive a reloadable customer-owned receipt with tracking ID and calendar export.

Prices are calculated by the backend using integer Rial amounts and displayed in
Toman. Signed quotes expire after ten minutes; modified services/prices invalidate
old quotes. `free-wallet-v1` supersedes the original October 2 fee calculation;
historical snapshots remain intact, but old-policy quotes cannot create bookings.

The same quote reuses the same appointment. Idempotent confirmation and database
exclusion constraints prevent duplicate bookings and overlapping appointments,
including races with provider manual scheduling. Expiry is handled by a durable
job plus transactional cleanup. A failed or expired hold releases capacity.

Protected receipt/payment content is hidden while the customer session is being
revalidated on return to the page. Draft storage contains selection IDs, date and
time only, not customer contact data. Public availability contains no client details.

## Local configuration and migrations

- Apply new migrations 007 and 008 through the existing migration command before
  using these routes. Never edit previously applied migrations.
- `APP_ENV=test` automatically enables mock payments.
- For local development with `APP_ENV=development`, set `PAYMENT_PROVIDER=mock`
  in the backend environment. Compose forwards this optional setting.
- Production refuses mock payments. No real gateway was added in this slice.
- Mock success creates a real appointment but records **zero collected money**.
  The receipt labels the payment as simulated and states that nothing was charged.
- Keep the existing stable authentication key. Changing it invalidates signed quotes
  as well as affecting existing identity encryption.

Application processes were not started or restarted during this implementation.
Migrations were exercised against the isolated test database, not a live database.

## Verification

- Full Go suite against isolated PostgreSQL with `go test -race ./... -count=1`.
- Database tests cover username aliases, competing slot claims, idempotency,
  expired/failed holds, customer ownership and zero real mock income.
- HTTP tests verify that provider-only cookies cannot authorize customer checkout.
- Next production build, generated contract verification and static export checks.
- Frontend API client tests.
- Eleven Playwright export tests: booking at 320/390/1280px, late customer OTP,
  receipt reload, no-availability state, and provider entry/home regressions.
  Browser API responses are fixtures; database correctness is tested separately.
- Mobile review screenshot inspected for RTL layout and price hierarchy.

## Deliberate MVP limits

The original October 2 slice excluded real payment capture, wallets, refunds,
settlement and customer cancellation. The October 14 implementation added those
adapters and fee-free cancellation; see [current scope](v1.0/contract.md).
Live vendor certification, booking SMS, atomic customer rescheduling, social
follows/comments/likes and conversion analytics remain follow-up work.
Mock confirmation is one transactional booking operation, without a separate
payment-intent resource. Public profile metadata is a shared static shell; dynamic
social-card rendering and public staging acceptance remain follow-up work.
