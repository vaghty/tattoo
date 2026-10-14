> Current policy (2026-10-14): fee-free appointments, real wallets and paid SMS are specified in [free-wallet-sms.md](free-wallet-sms.md). This supersedes older fee, commission and deferred-money/campaign statements below.

# Implementation record

Execution authorized 2026-09-27. `plan.md` remains the full acceptance contract;
its historical “planning only” wording is superseded by the implementation request.

1. **Publish and book, Steps 1–5:** foundation, separate realm login, provider
   setup, catalog, hours, discovery and exclusive zero-deposit booking. Staging
   HTTPS belongs here and is used for all subsequent external integration work.
2. **Pay and complete, Steps 6–9:** capture, refunds, rescheduling, daily
   operations, balance, disputes, KYC and reconciled payouts.
3. **Notify and launch, Steps 10–13:** durable inbox, live updates, reminders,
   push, operational hardening and controlled live rehearsal.

Each feature closes database → API → UI → recovery → acceptance tests before
the next feature. A local fixture is not real SMS, a PSP receipt or device proof.

## Baseline

The initial workspace had no usable Git metadata; `git init -b main` established
local tracking without staging or committing existing files. The starting app had
only health/readiness and a labelled landing demo. No domain schema existed.
The export verifier was missing, Go's build image and module versions differed,
and deployment scripts targeted a different static-only application.

## Decisions and dependencies

- Keep one Go binary, Postgres, Redis and Next static export. Parent code is
  reference only. Fixed page/query-ID routes follow plan §21.2.
- Preserve Fire tokens, local Vazirmatn/Lalezar, Persian RTL, 44px controls,
  readable 16px forms and native labelled inputs. No added theme/form framework.
- Contract success is a resource; errors use `code`, `message`, `request_id`
  and optional field `details`. Money is integer Rial strings. Updates require
  quoted version `If-Match`; commands retain one logical idempotency key.
- The staging hostname/host remains pending. Existing protected Kavenegar
  credentials were located and validated with read-only account/template checks.
  No production DNS, certificate or real handset delivery is assumed.
- PSP/refund/payout/KYC provider and approved tax/custody configuration remain
  required before dependent money work. No generic adapter can prove those rails.
- Admin, chat, social media, uploads and staffing stay outside early slices.

## Acceptance evidence

Updated with actual command results as gates run. Unchecked plan items are not
claims of implementation. Live integration and real-device gates remain distinct
from deterministic local tests.

## Phone OTP slice — 2026-09-27

Implemented together: migration 002, separate customer/provider principals,
protected phone/OTP storage, Kavenegar adapter, request/verify, rotating revocable
sessions, CSRF/origin checks, profile read/edit/logout, Persian fixed login/account
pages, shared typed contract and API client, and browser acceptance.

Canonical limits are enforced in Postgres: six digits, 120-second expiry, five
attempts, 60-second resend cooldown, five sends/phone/hour and twenty/IP/hour.
Access lasts 15 minutes; the refresh family has an absolute 30-day lifetime.
Repeated refresh use revokes its family; a concurrent duplicate within ten seconds
is rejected without revoking the successful tab's new session. Lost rotation
responses require reauthentication rather than replaying old credentials.

Validation: the initial real-Postgres suite and all ten browser cases passed.
Browser proof includes both realms, name persistence, OTP replay denial, automatic
refresh, cross-tab logout, 320px auth and 320/390/1280px landing layouts, real 404s,
and generic-only service-worker caching. Screenshots were inspected. Browser
runner is pinned to Playwright 1.62.1 with the installed Chromium 151.0.7922.34;
1.63's browser download was unavailable in this location. Aggregate exported assets
at the auth build: JS 422,374 bytes gzip; CSS 9,168 bytes gzip (not field performance).

**Still open:** real handset SMS receipt using approved Kavenegar credentials and
staging HTTPS. Local tests explicitly use a fixed code and simulated SMS; they
are not live SMS evidence. Step 3's external acceptance gate remains open.
Provider setup/services/hours/discovery/booking and Phases 2–3 remain unimplemented.
The next feature is resumable provider publication, after closing the auth gate.
No public deployment, real payment, refund, payout or push delivery is claimed.

Final auth checks: `go test -race ./... -count=1` passed with real Postgres,
including the SMS adapter's accepted/error/timeout-contract tests and hourly
limits. Frontend typecheck, static build, generated-contract/export verification
and API client tests passed. The landing header links to the implemented login;
no single-item bottom navigation is rendered before more product routes exist.

Local real-SMS runtime: Compose uses a private mode-0600, ignored `.env`, a new
persistent database and stable generated auth key. The existing Kavenegar account
has credit, the configured template is approved and debug mode is disabled.
These read-only checks sent no SMS. The local review URL is
http://127.0.0.1:18081/login/; the separate deterministic test fixture remains on
18080. Vendor cancelled/failed message responses are rejected by regression tests.

Runtime verification: image `vaghty-barbers:auth-20260927-2` built successfully;
both migrations applied to the persistent Compose database. App, Postgres and
Redis report healthy. The running image returns 200 for `/login/` and `/v1/ready`,
and 401 for an unauthenticated customer profile. No OTP was requested by this
smoke check. The app remains running on loopback port 18081.

## Provider workspace expansion — 2026-09-27

The owner explicitly advanced the provider dashboard and social profile into this
slice: Instagram-inspired navigation, today's appointment lifecycle, actual
statistics, calendar, clients, services/availability CRUD, avatar, posts and stories.
This overrides the earlier social-upload deferral for this bounded provider UI.
Online customer booking, PSP, refunds/payouts and push remain separate plan slices.

Design direction: preserve Fire `#ca2a02`, ink `#201b18`, white `#ffffff`, neutral
`#faf7f6`, border `#e7ded9`, success `#0b572f`; Vazirmatn for working screens,
Lalezar for the brand. The familiar pattern is a five-destination mobile bottom
bar, daily appointment rows, round profile image and a three-column portfolio.
Details/services/hours/publish are saved steps, with no financial KYC friction.

Provider manual appointments are operational records, not online bookings or PSP
receipts. Starting and completing are explicit versioned actions. A completed
appointment records the operator-entered amount actually collected outside the
app; dashboard income sums only those entries. Public profile views deduplicate a
random anonymous browser token per business/day. Recommendations derive from
publication state, actual calendar gaps and in-progress appointments.

Independent review iterations are recorded in `docs/provider-review.md`.
