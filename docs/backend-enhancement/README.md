# Vaghty backend production roadmap

مبنای بررسی شاخهٔ dev در 5110532870034f7644e7f7e1c5aae7bbf60476bd است. در بازبینی 9a2ca04799da767c5b76369107ab69d3f379daeb تغییرات فقط در وب و مستندات فرانت‌اند بود. اولویت اول، تثبیت قراردادها، ایمنی داده و اندازه‌گیری رفتار فعلی است. سپس کانال فعلی اعلان را برای تقویم، نوبت و درخواست توسعه دهید. در تمام مراحل، صحت رزرو و دسترسی خصوصی از سرعت به‌روزرسانی مهم‌تر است.

## Evidence and limits

Static source inventory and targeted review. All 431 api/ blobs retrieved and byte lengths checked, including 348 Go files with 160 test files, 79 numbered SQL migrations, one SQL fixture, module files and OpenAPI. Automated lexical analysis across files plus focused inspection of selected code paths. This is not a manual line-by-line certification. Selected web clients, admin contract and deployment settings were examined. No live database, production configuration, traffic measurements, executed test results or security certification. All implementation tasks start OPEN.

- [Sources](Sources.md) lists file-level evidence.
- [Schema](Schema.md) maps historical DDL and package references.
- [Routes](Routes.md) expands 239 method and route candidates. 189 match the API spec, 43 additional pairs match the admin spec and seven require reconciliation. These are registration candidates across configurations.
- [Architecture](Architecture.md) covers boundaries, access review and product journeys.
- [Data](Data.md) covers consistency, performance and recovery.
- [Realtime](Realtime.md) specifies WebSocket evolution, SSE and frontend recovery.
- [Operations](Operations.md) covers Grafana, Prometheus, logs, traces and incident handling.
- [Release](Release.md) defines tests and rollout gates.

## Execution order

|ID and priority|Requires|Deliverable and completion evidence|Rollback or stop|
|---|---|---|---|
|A00 P0|None|Rebase evidence on current dev, run Q1 and save baseline by feature mode|Keep baseline immutable, record missing dependencies|
|A01 P0|A00|Generate runtime route manifest for launch, test, subscription and admin modes. Reconcile Routes GAP rows including activity, monitoring, system, password verify, profile, subscriptions and pro-grants. Add contract drift CI test and assign spec owner.|Keep intentional internal surfaces private, revert spec generation on drift|
|A02 P0|A01|Complete S1 policies, role and tenant fixtures for every route, review private data and mode gates|Block affected feature on isolation failure|
|A03 P0|A00|Run DB1 catalog diff and paired restore, record ownership and recovery times|Stop schema rollout on unexplained differences|
|A04 P0|A02 A03|Prove DB2 booking, retry and vendor invariants under concurrency|Keep old command path until parity|
|A05 P0|A00|O1–O2 correlation, redaction and synthetic trace with privacy review|Disable new exporters or fields on leak|
|A06 P0|A02 A05|RT1 baseline through proxy including 30 s proxy read timeout versus 15 s heartbeat and browser watchdog|Retain current transports|
|A07 P0|A04 A05|DB3 measurements and O3–O4 tested dashboards and alerts|Revert expensive panels and index candidates individually|
|A08 P1|A04 A06 A07|RT2 shared reads, then conditional outbox using DB4. Compare shadow delivery on two replicas.|Disable new publisher and retain polling|
|A09 P1|A08|RT3–RT4 client integration, leases, reconnect and fallback. Prove Q21–Q27.|Disable v2 negotiation|
|A10 P1|A04 A06|Deliver P1 journeys one vertical slice at a time with old/new client evidence|Disable each slice independently|
|A11 P1|A01 A04|Apply Architecture table incrementally, starting with registration ownership. Measure and document each change.|Revert individual refactor on parity failure|
|A12 P0 release gate|All shipped slices|Run Q2–Q4, record alert delivery, capacity, rollback rehearsal and unresolved risks|Hold rollout on failed gate|

P0 applies to the launch baseline. P1 additions require the same release gates before activation. Do not block unrelated safe fixes on optional infrastructure.

## Agent handoff

Start with the first OPEN task whose dependencies are VERIFIED. Compare current SHA and changed contracts with this snapshot. Read the relevant source, tests and linked plan. Write a failing characterization or acceptance test where appropriate, make one bounded change, then run focused and regression suites. Preserve existing behavior beyond the approved slice. Do not enable customer payments, send real messages, use production identities or deploy from this plan alone.

For each task append a record to the implementation ledger when execution begins. Include ID, owner, baseline and result SHA, status, files, command, environment, passed/failed/skipped counts, evidence links, measured before/after, rollback rehearsal and next action. Use OPEN, ACTIVE, IMPLEMENTED, VERIFIED or BLOCKED. Only mark VERIFIED when evidence covers every acceptance condition. Preserve unrelated work and report missing infrastructure explicitly.
