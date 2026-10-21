# Verification evidence

Local implementation evidence is distinct from live vendor, real-device and
production acceptance. No application server or live send/payment was started.

## Commands

Frontend (`admin/`): `yarn install --immutable`, `yarn test`, `yarn typecheck`,
`yarn lint`, `yarn build`, `yarn verify`, `yarn test:e2e`.

Backend (`api/`), using the already-running disposable database:

```sh
TEST_DATABASE_URL='postgres://barbers_test:local-test-only@127.0.0.1:15432/barbers_test?sslmode=disable' go test -race ./internal/admin ./internal/httpapi . -run 'TestAdmin|TestRFC|TestStaff|TestOTPUnknown|TestAudited|TestCasesPersistence' -count=1
go vet ./...
```

Full regression: same test database, `go test -race -p 1 ./... -count=1`.
It exercises concurrent independent work too; do not equate admin-specific
acceptance with that entire suite passing.

## Verified so far

- Yarn installed Refine 5.0.12 / router 7.0.5 with the repository's Next/React
  versions; lockfile exists only in `admin/`. One upstream Next ESLint package
  emits a peer warning; direct application peers resolve.
- Type checking, ESLint and production static build passed. The sandbox dropped
  Next/Node child-process stdout; outside-sandbox execution resolved that
  environmental failure without disabling type checking or editing dependencies.
- Real PostgreSQL admin tests passed for enrolled/random OTP → TOTP ordering,
  RFC vector, token audience isolation, device mismatch, TOTP replay, attempt/rate
  limits, idle/absolute expiry and account revocation.
- Real business/appointment fixtures created through domain services were read
  with permission/audit and excluded private CRM sentinels/full phones.
- Durable case create/replay/conflict/resolve/reopen and append-only history
  passed; fresh authentication blocked stale staff revocation.
- HTTP authorization/race tests passed: denied network/origin/opposite realms,
  protected cookies, CSRF, backend role denials, every-read audit and immediate
  revocation. A later rerun uses independent IP identities so repeated test runs
  do not exhaust a shared rate-limit bucket.
- Exact BigInt money and real Jalali/Tehran boundary unit tests passed after
  correcting the calendar conversion search window.

## Final handoff evidence (2026-10-21)

- Production static build passed, including TypeScript and CSP generation.
  `yarn verify` passed for 17 user routes, RTL, security headers, all PRD feature
  IDs and parent/no-nested Git boundaries.
- All five frontend unit tests passed: exact money/calendar, cookie/no-store/CSRF
  requests, stale-identity response rejection and ambiguous-write handling.
- All eight export-only Playwright tests passed (55.8s). They cover staged
  OTP/TOTP/purpose login, business → booking investigation, exact money, unknown
  case create/retry with identical key/body, immutable evidence, hidden-tab
  draft preservation/revalidation, permissions, API failures/session expiry,
  RTL/dark/reduced-motion/mobile, pagination/Jalali validation and keyboard
  dialogs at 320/768px. Browser API fixtures are isolated under `e2e/`;
  actual backend security is verified separately using PostgreSQL.
- Final focused `go test -race -p 1 ./internal/admin ./internal/httpapi . -count=1`
  passed against the already-running isolated test database. It includes the
  current provider/customer HTTP tests, audited fail-closed responses/cookies,
  trusted proxy host binding, scoped cases and background polling idle expiry.
- All 19 shared launcher tests passed with fake processes/HTTP. They verify
  readiness-ordered startup, prefixed streaming output, reverse cleanup on
  success/failure, Ctrl+C/SIGTERM handlers, safe locks/PIDs/occupied ports,
  bounded readiness timeouts and Make command routing. Run them with
  `python3 -m unittest discover -s scripts -p test_dev.py -v` from the root.
  Make dry runs confirm `make admin dev`, `make app`, `make app kill` and
  `make kill`. No app server or Docker service was started for launcher checks.

Browser fixtures prove rendering/client workflow behavior; real PostgreSQL tests
prove server authorization and state. Neither proves actual carrier delivery,
HTTPS production sessions, database-role deployment, privacy approval,
gateway/bank acceptance or capacity. The user deferred further PRD work.

## Dependency audit follow-up

The full dependency audit reports `braces@3.0.3` via `micromatch@4.0.8` and an
ESLint 9 end-of-support notice. [The braces advisory](https://github.com/advisories/GHSA-vfj7-8cjw-p6xm)
lists no patched release; the registry also still lists 3.0.3. Do not feed
untrusted brace/glob patterns to build tooling. The deployment serves only the
static export, not Node/build tools. Track the dependency fix before promotion;
this is not a clean full audit or production approval.

ESLint 10.13.0 was checked against the published Next dependency tree: Next's
direct peer accepts it, but its import/accessibility plugins do not. Keep the
compatible ESLint 9.39.5 instead of hiding peer failures with forced overrides;
follow the upstream plugin upgrade before moving to 10. Production dependency
audit and final regression results are recorded below after completion.

## Broad-run findings

The first focused Go invocation without TEST_DATABASE_URL exposed an existing
provider/customer OpenAPI inventory mismatch (77/46 expected vs 97/57 then
present), independent of admin paths. Concurrent code subsequently changed it.
The broad race run during concurrent offers edits had transient missing
`registerOfferControls` compilation and `TestPaidCancellationProviderHistory`
rebooking failures. Do not modify unrelated financial rules or migration
checksums to make these disappear. Record the final rerun separately.
