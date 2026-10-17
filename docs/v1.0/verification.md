# Verification contracts and release evidence

Use only the checks required by the changed behavior, then the full gate at integration. Build before export-only browser checks; otherwise they can test stale `web/out`. Preserve `.agent/MEMORY.md`: agents do not start application services. DB fixtures are disposable and must never point at production; many tests truncate tables. Never run two suites/agents against the same fixture concurrently.

## Q0 — source/documentation/contract review

```sh
git status --short --branch
git diff --check
node scripts/contracts.mjs --check
```

When changing API schemas, edit `api/openapi.json`, then run `node scripts/contracts.mjs` to regenerate `web/lib/api/contract.ts`. Do not edit generated types directly. Compare API registrations and client usage as well as schema generation; this verifier is not a proof of implementation completeness. Check every relative documentation link, task dependency and future-vs-existing command label. Record local unrelated edits.

## Q1 — non-server unit/build checks

```sh
cd web
yarn test
yarn build
yarn typecheck
yarn verify
cd ../api
TEST_DATABASE_URL= go test ./...
go vet ./...
cd ..
python3 scripts/test_dev.py
```

With no `TEST_DATABASE_URL`, Go's database tests **skip**. This is useful compilation/unit evidence, not booking/money persistence acceptance. Tests can create ephemeral test listeners; these commands do not start the normal app services. Record toolchain version, exit status and skips. Fresh dependency gate: `(cd web && yarn npm audit --all --recursive)` plus Go/image advisory checks selected in V1-02.

## Q2 — real PostgreSQL domain/API tests

On an isolated local/CI fixture, with explicit knowledge of which services own ports:

```sh
docker compose -f compose.test.yaml up -d --wait
cd api
TEST_DATABASE_URL='postgres://barbers_test:local-test-only@127.0.0.1:15432/barbers_test?sslmode=disable' \
  go test -p 1 -race -count=1 ./...
go vet ./...
```

The checked-in fixture credentials above are not secrets. Do not substitute a development, staging or production database URL. `-p 1` prevents packages with destructive fixture cleanup from racing. For a card, replace `./...` with relevant existing packages/tests, then run the broad suite for integration. Inspect the current test harness first; never parallelize a shared-DB test run across agents.

Required invariant cases, where applicable: exact same idempotency command, same key/different payload rejection, stale version, wrong realm/tenant, customer/provider overlap, hold expiry/late payment, cancel/move/start race, duplicate external result, worker crash before and after remote acceptance, integer rounding and conservation, partial outgoing settlement and original-source refund. Migration tests must upgrade a copy of the prior schema and preserve historical checksums/data.

## Q3 — browser UI with explicit evidence boundary

No-server fixture mode, after successful build:

```sh
cd web
PLAYWRIGHT_EXPORT=1 yarn playwright test --config playwright.existing.config.ts
```

Use file/grep filters for focused work, e.g. `money.spec.ts customer-booking.spec.ts`. This config currently selects refinement, money, calendar, setup, home, customer-booking, dashboard, perf and session specs. It does not select every test file in `web/e2e`. Fixtures intercept API responses and cannot prove real persistence, cookies across a proxy, live OTP/payment, or server-worker behavior. Service workers are blocked by this config: real SW acceptance requires a separate config in V1-33.

For an already-running user-owned app, omit `PLAYWRIGHT_EXPORT` and set `PLAYWRIGHT_BASE_URL` to the actual origin. Inspect each spec: some still use mocked APIs. Record which cases use a real backend. Do not infer real integration from a browser URL alone.

Required UI variants: initial/loading/empty/error/retry/partial/refresh, known offline, unknown mutation outcome, stale version, auth refresh/logout/account switch, narrow viewport, long Persian text, focus/dialog/keyboard, browser Back/Forward, reduced motion and Tehran date boundaries. Screenshot the changed task state at relevant widths, not every unchanged page.

## Q4 — operator, live vendor and device acceptance

Follow [production-runbook.md](production-runbook.md) on the actual staged topology. Evidence contains date, operator, image/config/schema versions, exact action and redacted reference, expected vs observed outcome and rollback. Store private handset/statement evidence outside Git; commit a reference and result only.

Required scenarios:

| Area | Proof |
| --- | --- |
| Hosting | DNS/TLS/certificate renewal, same-origin smoke, proxy trust/rate limits, secure cookies, CSRF, uploads/SSE, no public DB |
| SMS | Approved real OTP to a consenting handset; transactional notices/reminders; promo accepted vs delivered, unsubscribe and unknown-send recovery |
| Money | Collection/gross-credit units, expired hold late payment, duplicate callback, original-source partial refund, identity/bank match and mismatch, payout/partial return where testable, real statement comparison |
| Credentials | Scheduled token renewal and uncertain-renewal recovery with stable finance key; no new credentials leaked in evidence |
| Operations | Alert received, failed deploy rollback, DB/cache outage, worker interruption, restore both data/keys, PITR RPO/RTO measured |
| Mobile | Actual Android Chrome + installed PWA; iPhone Safari + installed PWA; SMS entry, keyboard, photo, safe areas, Back, payment return, install/update/offline/reconnect |

Record unsupported live scenarios explicitly; vendor confirmation plus deterministic simulation may document a limitation but cannot be relabelled a successful bank test. Operators authorize real messaging/payment actions and select consenting parties. No current session can fabricate a seven-day pilot observation.

## Q5 — integrated release candidate

Run the current CI full suite against the exact release SHA and preserve the URL/artifacts. `.github/workflows/mvp.yml` runs unit/build/contracts, real PostgreSQL race tests, browser acceptance and dependency advisory checks. The full `yarn test:e2e` invokes a test server; run it in CI or let the user run it explicitly, rather than violating the local no-autostart preference. Ensure integration tests do not silently fall back to fixtures for the crucial path.

```sh
# Operator/CI only, isolated test environment; starts its test app:
cd web
yarn test:e2e
```

Five closed journeys must be demonstrated through real API/Postgres, with external vendors stubbed and separately certified in Q4:

1. Provider setup/publication → public visible profile → customer zero-deposit booking → provider lifecycle → receipt/history.
2. Customer funding/hold → verified payment → confirmation → reschedule or cancel → exact wallet/source accounting → readable provider cancellation.
3. Complete appointment → request remaining amount → customer refresh without status change → explicit payment → provider earnings → step-up/KYC → withdrawal → reconciliation.
4. Consent → SMS credit purchase → draft/estimate/send → timeout/recovery/delivery → unsubscribe before a queued send.
5. Two accounts/tabs/instances, stale versions, lost responses, service restart and schema upgrade; no cross-tenant data or duplicate effects.

Release CI additionally needs Go/container advisory review, deployment/rollback/restore checks, full current contract inventory, current partial-payout field visibility, real-service-worker tests and load evidence. The existing workflow is a base, not proof those additions already exist.

## Q6 — capacity and performance

V1-35 creates the harness; no load script currently exists. Use README workload envelopes and synthetic data with realistic history/media sizes. Record hardware, topology, DB settings/indexes, pool budgets, replicas, vendor-stub latency, dataset seed, warm/cold state, concurrent tabs/streams and exact SHA. Separate server latency from third-party waits and end-user timing.

Pass criteria: no duplicated bookings/funds/sends or lost acknowledged writes; bounded 429/503 overload; p95/p99 and unexpected-error targets; worker and inquiry backlog drains after burst; memory/connection/storage headroom; two-hour soak without accumulating poll overlap or leases. Test one hot business as well as many distributed tenants. The current SSE/pool defaults cannot be waved away by registered-user count.

Frontend: preserve `web/perf-budgets.json`; stop terminal/hidden/offline pollers, prevent overlapping campaign reads, measure long tasks and navigation latency on representative devices. Field p75 LCP ≤2.5s, INP ≤200ms, CLS ≤0.1 are proposed objectives, distinct from lab tests; see the linked Web Vitals source in the frontend audit. Never raise ceilings just to make a cosmetic change pass.

## Release checklist

- [ ] Required task cards and subcards verified; optional push/motion explicitly verified or deferred with product claims disabled.
- [ ] No unresolved P0, exploitable authorization/isolation, fund-integrity or critical/high exploitable production vulnerability. These are nonwaivable. Explicit disposition can cover bounded noncritical risks or a disabled unverified new capability, never an outstanding customer obligation.
- [ ] Actual current CI run and real PostgreSQL tests; skipped required tests resolved.
- [ ] All five closed journeys above; real handset/vendor/device evidence linked separately.
- [ ] Database migration manifest and prior-version compatibility; no changed applied migration.
- [ ] Immutable image/config/release ID; staging promotion and compatible rollback tested.
- [ ] Recovery drills, both keys, off-host WAL/PITR and measured RPO/RTO; vendor effects after restore reconciled.
- [ ] Alerts and primary/backup operators; support and finance daily close procedure.
- [ ] Load/performance evidence matches promised topology and cohort limits.
- [ ] Privacy/support terms, consent/retention/export/deletion and approved aggregate marketing access.
- [ ] Seven observed pilot days, user task success and honest marketing copy; founder/operator release signoff.

Each unchecked requirement remains visible in `state.json` and release evidence. A feature flag can limit launch scope, but cannot turn an outstanding customer obligation into a completed one.
