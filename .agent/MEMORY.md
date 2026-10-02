# Barbers implementation memory

- User authorized the complete minimal MVP in three phases, feature by feature;
  database/API/frontend/recovery/tests belong together. HTTPS staging moves to
  Phase 1, production hardening remains Phase 3.
- Read `proposal.md`, `plan.md`, `docs/execution.md` and parent CANON before changes.
- Auth is implemented in `api/internal/identity`, `internal/httpapi/auth.go`,
  `internal/sms` and migration 002. Separate realm tables, encrypted phones,
  HMAC OTP, DB rate limits, opaque HttpOnly cookies and rotating refresh families.
- `/login/`, `/account/`, `/provider/account/` are fixed static shells. No login
  secrets/profile data in localStorage. The root CTA now links to login.
- Kavenegar requires explicit approved template/API key and stable AUTH_KEY_B64.
  Production requires APP_ORIGIN HTTPS. Real SMS and staging acceptance are pending.
- `bash scripts/dev-auth.sh` serves an explicitly labelled local fixture at
  127.0.0.1:18080 with code 123456. Test mode fails outside loopback/barbers_test DB.
- `yarn build` uses webpack; Turbopack CSS socket creation failed in this runtime.
  Playwright 1.62.1 matches cached Chromium 1234. A newer browser download was
  geographically unavailable. `yarn test:e2e` launches the Go server itself.
- Foundation migration has already run in isolated Postgres; do not edit it.
  Migrations are checksummed. Add a new migration for subsequent changes.
- Catalog, bookings and money/notifications are still pending; no dummy product
  records, fake payment success, or live launch claims should be introduced.

- Existing protected sibling Kavenegar key and approved template were found.
  Read-only vendor checks confirmed credit, template approval and debug disabled.
  Local real-SMS Compose runtime is 127.0.0.1:18081; ignored .env is mode 0600
  with stable auth key. Never print it or replace the key. No actual SMS was sent
  by automation; handset receipt and public staging HTTPS remain pending.
