# Barbers implementation memory

- v1.0 planning handoff (2026-10-17, baseline `ef1de56`): start at
  `docs/v1.0/README.md`, then `handoff.md`, `tasks.md`, and `state.json`.
  Thirty-nine dependency-ordered cards cover cross-feature fixes, production,
  complete owner/customer journeys, live vendors, analytics/privacy and scale.
  This is a plan, not implemented v1.0. Source audits and a manual runbook are
  included; evidence distinguishes fixtures from real DB/device/vendor gates.
  Preserve current `free-wallet-v1`; historical parent fee/penalty policy is
  superseded for this standalone app. Do not copy old absent-feature claims.

- User preference: never start the backend or frontend app processes. The user
  runs them personally in foreground terminals to see streaming logs. Docker
  infrastructure can be managed separately when requested. Do not start apps
  automatically for verification; use non-server checks instead.

- User authorized the complete minimal MVP in three phases, feature by feature;
  database/API/frontend/recovery/tests belong together. HTTPS staging moves to
  Phase 1, production hardening remains Phase 3.
- Read `docs/v1.0/contract.md`, the selected task and `docs/free-wallet-sms.md`
  before changes. `proposal.md`, `plan.md` and the parent CANON are historical
  references; sibling workspace files are not required for this standalone app.
- Auth is implemented in `api/internal/identity`, `internal/httpapi/auth.go`,
  `internal/sms` and migration 002. Separate realm tables, encrypted phones,
  HMAC OTP, DB rate limits, opaque HttpOnly cookies and rotating refresh families.
- `/login/`, `/account/`, `/provider/account/` are fixed static shells. No login
  secrets/profile data in localStorage. Provider login defaults to the root dashboard.
- Kavenegar requires explicit approved template/API key and stable AUTH_KEY_B64.
  Production requires APP_ORIGIN HTTPS. Real SMS and staging acceptance are pending.
- `bash scripts/dev-auth.sh` serves an explicitly labelled local fixture at
  127.0.0.1:18080 with code 123456. Test mode fails outside loopback/barbers_test DB.
- `yarn build` uses webpack; Turbopack CSS socket creation failed in this runtime.
  Playwright 1.62.1 matches cached Chromium 1234. A newer browser download was
  geographically unavailable. `yarn test:e2e` launches the Go server itself.
- Foundation migration has already run in isolated Postgres; do not edit it.
  Migrations are checksummed. Add a new migration for subsequent changes.
- Catalog, manual operations and customer booking are implemented. Real gateway
  settlement and booking notifications remain pending. Never claim live payment success.

- Existing protected sibling Kavenegar key and approved template were found.
  Read-only vendor checks confirmed credit, template approval and debug disabled.
  Local real-SMS Compose runtime is 127.0.0.1:18081; ignored .env is mode 0600
  with stable auth key. Never print it or replace the key. No actual SMS was sent
  by automation; handset receipt and public staging HTTPS remain pending.

- Provider entry (2026-10-02): `/login/` is provider-only phone OTP, including
  legacy `realm=customer` links. Successful login defaults to `/`. Root resolves
  the provider session before showing the daily dashboard or signed-out landing.
  `/landing/` always serves marketing; `/provider/` remains a dashboard alias.
  Home uses Tehran today, real calendar/stats, social-style shortcut circles,
  appointment cards and mobile bottom navigation. Remaining means confirmed
  plus in-progress appointments; cancelled appointments are excluded from totals.
- `PLAYWRIGHT_EXPORT=1 yarn playwright test --config playwright.existing.config.ts`
  renders built `web/out` via browser interception with fixture API responses;
  it starts no app server and sends no SMS. Without the flag, it uses an already
  running frontend (`PLAYWRIGHT_BASE_URL`, default port 3000).

- Customer booking (2026-10-02): migrations 007/008 add editable unique usernames,
  retained redirect aliases, customer-owned holds and signed quotes. Public canonical
  URL is `/business/@username`; Next dev rewrites to the static shell and Go serves
  the exported shell with database-backed canonical/visibility checks. Username
  changes use workspace version/idempotency and a daily limit.
- `/booking/` guides services → availability → server-priced review → independent
  customer OTP → mock confirmation → receipt. Provider cookies never authorize
  checkout. Customer identity is revalidated on visibility/focus; public profile
  has no login CTA. Optional profile bio is editable in provider setup.
- Holds expire after five minutes through durable jobs and transactional cleanup;
  signed quotes expire after ten. Same quote retries reuse the appointment; shared
  occupancy constraints prevent customer/provider races. Mock payments leave real
  collected income at zero. `APP_ENV=test` enables mock; development needs
  `PAYMENT_PROVIDER=mock`; production refuses mock. Read docs/customer-booking.md.

- Provider home redesign (2026-10-02): new `home.tsx` replaces the calendar-based
  home on `/` and `/provider/`; calendar retains its design and supports
  `?date=&appointment=` and `?date=&book=1&start=` targeted links. Home reads one
  repeatable snapshot from `/v1/provider/home`. Completed-service outstanding
  amounts are distinct from scheduled value and recorded receipts.
- Notifications: migrations 009/010 add transactional appointment notices,
  persistent provider inbox/read state, session-family device registrations and
  read indexes. Authenticated SSE sends invalidations with 3-second DB polling;
  browser 30-second fetch fallback remains. Hidden/revalidating home unmounts private
  dialogs. No authenticated API or inbox data enters the PWA cache.
- Development notification test creates one persisted account inbox notice and
  mock fanout records for registered unrevoked/unexpired device sessions. No real
  FCM sends. `NEXT_PUBLIC_PUSH_MODE=mock` in managed frontend dev; production default
  off. Firebase SDK is lazy-loaded for opt-in registration only. See
  docs/provider-home-redesign.md and docs/pwa-notifications.md for limits/config.

- Landing footer includes the founder-supplied eNamad badge/verification link,
  origin referrer policy and noopener. Preserve its supplied ID/code.

- Provider setup refinement (2026-10-03): five sections now include username before
  publication; the profile page no longer embeds its editor. Unsaved username or
  uncertain rename blocks step navigation. Use the shared `DatePicker` and
  `TimePicker` instead of raw date/time inputs. Persian DayPicker is loaded on
  first interaction; convert selections with `dateKey` in Asia/Tehran and preserve
  Gregorian API date strings. Do not use Playwright's replacement Date constructor
  to test TZDate subclasses; select known grid dates across browser timezones.
- Common hours templates only replace selected weekdays; unselected days retain
  existing hours. Rest gaps are encoded as separate open intervals, preserving
  the current four-interval API. API amounts stay integer Rial; the October 14 refinement accepts Toman in the
  shared price input with exact conversion and preview; deposit previews match the server's half-up whole-Toman rounding.
  See `docs/provider-setup-refinement.md` for scope and verification.

- Shared calendar (2026-10-03): `components/calendar/` owns the reusable day/week/
  Persian-month grid and anonymous public-profile calendar. Range APIs read at most
  42 inclusive days in one snapshot. Public spans never include appointment/client
  fields; expired checkout holds are excluded without waiting for the worker.
  Provider range selection uses existing versioned workspace exceptions for closures;
  bookings accept atomic `new_client` name/phone and optional manual `end`.
  API calls omitting end retain the service duration. Unknown outcomes retain exact
  commands. See `docs/calendar.md` and the export-only `calendar.spec.ts` tests.
- Calendar follow-ups: precise hover preview, duration choice (default 30 minutes),
  reopening dated closures, and immediate versioned drag/drop appointment movement
  are supported. Provider calendar listens to SSE invalidations with polling fallback.
  The global TimePicker now uses a lazy 24-hour analog dial plus validated HH:mm
  entry, following the user's MUI reference. Calendar column CSS uses unique names
  to avoid collisions with the weekly-hours editor. See docs/calendar.md.

- Free-wallet/SMS release (2026-10-14): commission and guarantee fee removed; `free-wallet-v1` invalidates old quotes. Migrations 012–016 add immutable money transfers, source lots, booking cancellation/completion accounting, KYC/payouts, and consent-based SMS credits/campaigns. UI: `/wallet/`, `/payment/`, `/provider/money/`, `/provider/campaigns/`, `/unsubscribe/`. Real integrations default disabled. Separate FINANCE_KEY_B64 must remain stable. Read docs/free-wallet-sms.md for configuration and operator commands. Live merchant/refund/payout/KYC/SMS acceptance remains required; never describe fixture tests as live success.
- Migration repair (2026-10-14): persistent dev had already applied the original 012 (`a6492a5a…`). Restored those exact bytes and moved partial-payout columns/state into additive 016. Regression test pins 012's applied hash. The isolated test fixture had the later pre-release variant; after verifying equivalent columns/constraints, its 012 marker was normalized and 016 applied. Never edit applied migrations or bypass checksum enforcement in the runner.

- Frontend refinement (2026-10-14): provider primary nav is Today/Calendar/Clients/My
  page; services/hours/wallet/SMS are in My page and desktop management nav. The
  authenticated shell owns one live invalidation stream and a lazy global inbox.
  Notification reads use fresh requests even away from Today. Customer account
  recovery stays inline in the customer realm. Shared dialogs become bottom sheets
  at 640px; media is a distinct variant. `AmountInput` accepts Toman while exposing
  exact integer-Rial values to callers; do not relabel old Rial inputs.
- Landing copy describes free core tools and optional SMS credits; do not restore
  commission/percentage-fee marketing or unsupported chat promises. Booking and
  payment states must remain truthful. Public profile uses a dedicated `business.css` social profile layout and four
  accessible tabs (portfolio/services/calendar/about). Calendar is lazy and
  appears only in its own tab. Real posts/services provide the only counts. Wallet bookings failures and
  portfolio failures must remain distinct from successful empty results. See
  docs/frontend-refinement-implementation.md and export-only refinement.spec.ts.

- GTM implementation (2026-10-18): see docs/gtm-v1/README.md/state.json and evidence.
  Solo owner/resource/location first; teams/chat/subscriptions are roadmap. New
  landing/pricing/help, explicit future-plan interest, encrypted customer notes
  and history, service-cohort reports, publication share kit/QR and optional
  username subdomains. Migrations019–021 additive; do not edit applied bytes.
  Subdomains default off, configured APP_ORIGIN + TENANT_BASE_DOMAIN; retain
  aliases and existing booking obligations. Optional profile-view collection is
  disabled; no analytics identifiers are created. V1-29/30 remain separate work.
  Policies/support and live DNS/TLS/vendor/device/operational acceptance remain
  release gates. No app servers or live sends/deploys started by agents.
