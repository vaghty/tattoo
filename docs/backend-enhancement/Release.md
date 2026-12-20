# Acceptance, performance and release

## Q1 • Evidence before implementation

Use a clean checkout and documented test configuration. Record SHA, Go and Node versions, PostgreSQL and Redis versions, proxy topology, feature flags, fixture seed, host capacity and script versions. Review Makefile, compose.test.yaml and web/package.json before selecting scripts. Inside api run go test ./..., go vet ./... and go test -race ./... with required isolated dependencies. Report skipped integration suites separately. Run upgrade tests under api/migrations. Never enable production vendors in CI.

## Q2 • End-to-end matrix

Use independent browser contexts, two API replicas and a test worker. Extend web/e2e/realtime-notification-backend.spec.ts with its existing local-only safety checks and VAGHTY_REAL_NOTIFICATION_CHAIN opt-in. Include web/e2e/in-app-notifications.spec.ts and web/tests/notification-stream.test.mjs. A mocked pass cannot replace a real backend chain.

|Case|Action|Observe|
|---|---|---|
|Q21|Customer books salon on A, provider on B moves it, customer cancels|DB state, both calendars, no duplicate event after reconnect|
|Q22|Tattoo customer replaces private file, provider proposes, customer accepts twice|Correct file access, one appointment, both queues converge|
|Q23|Same browser switches role and account with a pending read and open stream|No stale toast, data, lease or pending write crosses scopes|
|Q24|Two tabs, network sleep, WS unavailable, SSE interrupted, both restored|Single effective refresh, no toast storm, last sync visible|
|Q25|Hold expires with no writes, then Tehran midnight|Provider and customer refresh without manual reload|
|Q26|Provider loses access while connected and later renews in sandbox|Old connection closes, recovery paths work, new capabilities authoritative|
|Q27|Worker exits after publish before marking, broker restarts, replica drains|Replay converges, no duplicates in business state, budgets released|
|Q28|Admin changes profile or grants access, staff session revoked|Scope and audit match, stale session denied, support trace redacted|
|Q29|Vendor times out after acceptance, callback repeats|One reconciled effect, no real SMS or charge|
|Q30|Monitoring sink offline and paired backup restored|Service continues, alarm received, restored private files retain policy|

Run critical paths in Chromium, Firefox and WebKit with mobile viewport, RTL, reduced motion and keyboard. Record redacted traces, failed assertions and test duration. Check every declared response class in Routes or explicitly document why it cannot be induced safely.

## Q3 • Proposed initial budgets

Measure baseline first. Define peak from observed traffic or an explicitly recorded capacity assumption. Ramp 10%, 50%, 100%, 150% with 10 minute plateaus and a 2 hour soak at peak. Include idle sockets, hot provider, bulk calendar reads, simultaneous reconnects and ordinary writes. Repeat three times with identical fixtures. Report throughput, error denominator, p50/p95/p99, CPU, RSS, goroutines, open FDs, pool waits, locks and queue lag. Compare a control with realtime disabled.

Provisional gates at expected peak are p95 under 400 ms for ordinary reads and 800 ms for booking writes excluding external waits, 5xx under 0.5%, p95 committed change to visible update under 2 s for healthy v2 and convergence within 15 s after connectivity returns. Never average percentiles. Require zero unauthorized disclosures, duplicate transitions, lost committed appointments or customer charges. Check recovery to baseline after disconnect. Revisit budgets with measured infrastructure and product owner.

## Q4 • Rollout and incident response

Ship compatible schema first. Verify previous binary reads new rows. Enable observability and shadow comparison before UI negotiation. For each Realtime cohort hold through representative peak traffic and at least one forced reconnect. Halt on integrity or isolation failure immediately, or two consecutive five-minute budget breaches with adequate samples. For low volume run synthetic probes. Disable affected feature, restore compatible binary, keep evidence restricted and reconcile committed work before retry. Never undo confirmed appointments by rolling back storage. Document owner, time, change ID, detection signal, mitigation and regression test. Release requires evidence for restore, alert receipt, policy matrix, performance, fallback and old-client compatibility.
