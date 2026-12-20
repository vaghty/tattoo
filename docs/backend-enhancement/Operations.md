# Production observability and support

## O1 • Prove the existing pipeline

api/main.go starts telemetry. api/internal/telemetry/telemetry.go uses a parent-based sampler with initial ratio 0.05, HTTP duration histogram and log fanout. Verify deployed overrides. deploy/monitoring/config.alloy receives OTLP. Inspect compose.monitoring.yaml, deploy/production/monitoring-stage.yaml, prometheus.yaml, loki.yaml, tempo.yaml and Grafana provisioning. Existing dashboard.json has seven panels covering HTTP, host and API logs. alerts.yaml already covers telemetry, error rate, latency, disk, memory, targets, backup and queue signals. Extend existing resources and validate the actual routed alert receiver.

Send one synthetic booking across proxy, API, database, worker and fake notification sink. Locate request ID in access and application logs, follow trace to database and worker link, find the metrics increment and verify the link back from Grafana. Inspect exported metric names and buckets before finalizing queries. Distinguish upgrade latency, stream lifetime and ordinary HTTP duration. Confirm both WS 101 and SSE closure accounting with a real proxy.

## O2 • Per-actor support without surveillance

Generate server request ID and propagate trusted trace context. On authenticated requests derive rotating keyed pseudonyms for actor and business, separated by environment and realm. Restrict key access and record key version. Never trust a client-supplied actor for correlation. Assign separate command and event IDs across retries. Link worker spans to initiating spans. Create short spans for dispatch and recovery instead of an unbounded span per event chain. No raw SQL parameters.

Record every critical state change and privileged read in a durable, access-controlled audit trail with time, reason, actor reference, action, resource reference, outcome and request ID. Keep sampled diagnostics separate. A 5% sampler cannot reconstruct every session. For an authorized support case use time-limited targeted capture with approval, expiry, access audit and deletion checks. Preserve minimal failure correlation even when a span is missing. Test the support query with two users sharing one device and one provider across devices.

Allowlist structured fields at source. Exclude phone, OTP, cookies, tokens, national ID, coordinates, request bodies, message content, private links, attachment names and payment credentials. Include safe error class, route template, build, duration and retry count. Keep identifiers out of Prometheus labels and Loki indexed labels. Restrict dashboards to operational roles. Proposed starting retention is 7 days traces and 14 days diagnostic logs subject to policy and capacity. Define separate audit retention with owner before enabling. Verify expiry, export controls and synthetic redaction canaries at every sink.

## O3 • Dashboard and alert backlog

Proposed new metrics below. Confirm names after exporter translation. Bound realm, transport, result, topic, job kind and reason with enumerations and an other bucket.

|Grafana view|Signals and panels|Initial response|
|---|---|---|
|API release|Throughput, 4xx classes, 5xx ratio, p95/p99 by template, pool wait, deploy marker|Compare last release, isolate failing route and inspect exemplar|
|Live delivery|vaghty_stream_active, vaghty_stream_disconnects_total, fallback rate, handshake latency, outbox oldest age, sampled render lag|Compare WS/SSE by replica, check proxy and broker, revert v2|
|Bookings|vaghty_booking_commands_total by outcome, conflict vs timeout, holds overdue, queue-to-confirm time|Check locks, expiry jobs, capability gate and stale client retries|
|Workers|Attempts, oldest ready age, lease recovery, terminal failures, vendor latency and reconciliation backlog|Pause unsafe sends, reconcile unknown outcomes, replay deduplicated IDs|
|Storage|Pool saturation, deadlocks, slow fingerprints, WAL, backup age, missing media objects|Bound concurrency, inspect hot plan, verify paired restore|
|Product|Aggregate quote to confirmation, request to proposal and acceptance, time to first provider action|Segment by business type, separate user cancellation from technical errors|

Example once histogram buckets are verified

    histogram_quantile(0.95, sum by (le, realm) (rate(vaghty_hint_to_render_seconds_bucket[5m])))

Measure client durations with monotonic timers. Separate commit-to-dispatch from hint-to-render and use synchronized synthetic probes for true end-to-end delay. Track sampled denominators, missing acknowledgments and export drops. No success inference from absent telemetry.

## O4 • Operational tests

Add promtool cases to alerts.test.yaml for prolonged failure, recovery, empty series, low traffic and replica loss. Proposed warning for backlog over 60 s for 5 minutes, page for confirmed lost transitions or cross-account data. Route to on-call with dashboard, build, owner and mitigation. Test delivery and resolution in a sandbox. Disconnect Alloy and fill bounded queues. Confirm ordinary requests continue and independent monitoring detects telemetry loss. Exercise disk pressure, clock skew and backup alarm. Record incident timeline and corrective test.

References [Prometheus naming and labels](https://prometheus.io/docs/practices/naming/) and [OWASP WebSocket security](https://cheatsheetseries.owasp.org/cheatsheets/WebSocket_Security_Cheat_Sheet.html).
