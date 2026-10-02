# Phone OTP authentication

The minimal auth feature is implemented end to end. The customer and provider
are separate accounts even when the same phone is used; there is no admin route,
password, SMS code in logs, credential in localStorage, or client assertion of
phone verification.

## Routes

For each of `/v1/customer` and `/v1/provider`:

- `POST /auth/otp/request` — `{ "phone": "09123456789" }`; 201 challenge ID,
  expiry and resend time. Persian and Arabic digits normalize to E.164.
- `POST /auth/otp/verify` — `{ "challenge_id": "otp_…", "code": "123456" }`;
  200 own profile and HttpOnly cookies. OTP is consumed atomically.
- `POST /auth/refresh` — rotates access and refresh, preserves absolute expiry.
- `POST /auth/logout` — revokes the entire current session family and clears cookies.
- `GET /profile` — principal, verified phone, name, version, CSRF and memberships.
- `PATCH /profile` — `{ "name": "…" }`, `If-Match: "1"` and CSRF. Verified phone
  cannot be changed through profile editing. Memberships remain empty until the
  provider catalog feature creates real business/location/practitioner records.

Every mutation validates exact Origin; private mutations also require the
session CSRF token. The readable CSRF cookie is not an authentication credential.
Access/refresh are opaque, hashed in Postgres, HttpOnly, SameSite=Lax, with distinct
realm names and narrow API paths. Secure is required outside local development.

The UI reads profiles afresh after reload. Cross-tab logout/account changes discard
private state; late requests are aborted/discarded. Refresh is single-flight and
uses a browser lock across tabs where supported. Replayed refreshes are denied;
those older than the ten-second concurrency window revoke the family. A lost
refresh response may require login again. No indefinite refresh grace is granted.

## Delivery adapter

The adapter follows [Kavenegar Verify Lookup](https://kavenegar.com/rest.html):
POST form data containing receptor, token and approved template. Requests have a
five-second timeout and no automatic resend or redirects. A successful vendor
response proves API acceptance only; cancelled, failed and unknown vendor statuses
are rejected. The existing account passed read-only checks for credit, approved
template and disabled debug mode. Its protected credentials are configured in the
local Compose runtime at http://127.0.0.1:18081/login/. No real OTP was sent during
automated validation; actual handset receipt remains an open acceptance gate. Outage returns `auth.sms_unavailable`; an unsent challenge cannot log in.

Required runtime variables: `APP_ENV`, `APP_ORIGIN`, `AUTH_KEY_B64`, `SMS_PROVIDER`,
`KAVENEGAR_API_KEY`, `KAVENEGAR_OTP_TEMPLATE`, `TRUSTED_PROXY_CIDR` and existing
DB/Redis settings. Key material must remain stable across restarts; back it up
securely with deployment secrets. Changing it without a key migration makes
protected phone values unreadable. Never print or commit it.

`APP_ENV=test` and `SMS_PROVIDER=test` are accepted only with a loopback listen
address/origin and the isolated `barbers_test` database. The fixed test code is
123456. The UI explicitly labels simulated SMS; this is not a public deployment.

## Acceptance

Real Postgres tests cover encryption, normalization, invalid/expired/consumed
codes, five-attempt lockout, cooldown/hourly limits, concurrent sends/verifies,
independent realms, version conflicts, restart survival, expiry, rotation/reuse,
CSRF, logout and SMS failure. HTTP tests check cookies, origins and protected DTOs.
Browser tests exercise provider-only UI login, customer API login, both account flows, reload, name saving,
wrong-code correction, denied OTP replay, safe redirects, refresh, cross-tab
logout and 320px accessibility. Live handset SMS and staging HTTPS are separate
pending gates. Provider onboarding is the next feature, not an existing screen.
