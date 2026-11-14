# OpenTelemetry, LGTM, deployment and business-subdomain implementation plan

Status: proposed changes following the 9 November 2026 audit. No monitoring service, DNS record, certificate, production role or feature flag was changed by this audit.

## Observed starting point

Production is a single Ubuntu host with 2 vCPU / approximately 8 GiB RAM, host Nginx, Go/static web, separate static admin, PostgreSQL17, Redis7 and finance-maintenance. The app is non-root, read-only, capability-dropped, resource-limited and log-rotated. Main app pool 16; maintenance pool 2; HTTP 64 requests and 128 streams. The root filesystem had49GiB free. This is one failure domain.

The repo already has `compose.monitoring.yaml`, `deploy/monitoring/*`, OTel SDK/log bridge in `api/internal/telemetry/telemetry.go`, HTTP route/status/duration spans/metrics, heap/goroutine gauges and provisioned Grafana data sources/dashboard. Configured trace sampling is 5%; collector failures have bounded exports and local-log fallback. This is useful existing work, not a new greenfield design.

All monitoring containers were stopped. Tempo's pinned image reports v3.0.0; its actual log says `field compactor not found in type app.Config` at config line 16. The checked-in configuration uses the removed Tempo 2.x `compactor` block. Grafana showed SQLite lock/timeouts and plugin-download TLS timeouts; exit 137 had `OOMKilled=false`, so OOM is not established. Node-exporter previously reached its listener, reported missing udev metadata and later exited 2; the captured logs do not establish that exit's root cause. Alloy exited 0. Diagnose these independently; starting Compose is not proof of an operational stack.

## Target pilot architecture

```mermaid
flowchart LR
  U[Customers and providers] --> N[Nginx TLS: apex and business hosts]
  N --> A[Go HTTP API + static web + SSE]
  A --> P[(PostgreSQL: durable records)]
  A --> R[(Redis: disposable cache)]
  A --> V[Approved vendors]
  A --> C[Alloy: private OTLP receiver]
  C --> M[Prometheus metrics]
  C --> L[Loki logs]
  C --> T[Tempo traces]
  M --> G[Private Grafana]
  L --> G
  T --> G
  X[External uptime probe] --> N
  M --> AL[Alert routing + approved responder]
  P --> B[Encrypted off-host backup + WAL]
```

Use Grafana/Loki/Tempo with Prometheus for pilot metrics; Mimir is a later metrics-storage option if retention/HA/scale justify its operations cost. Alloy supports both OTel and Prometheus pipelines ([official documentation](https://grafana.com/docs/alloy/latest/)). Keep the application a modular monolith and Postgres-backed durable work. No WebSocket/GraphQL, Kafka or Kubernetes migration is required by the current journeys. The existing SSE transport is adequate if its measured DB/pool budget passes.

A separate inexpensive observability/recovery host is preferable when budget permits: monitoring on the app host disappears during host loss. A single-host pilot can start with tight limits plus an external blackbox monitor and independent backup; document the failure-domain compromise. Do not claim HA from multiple containers.

## Implementation cards, in order

| Card | Implementation | Acceptance |
|---|---|---|
| D01 Inventory and pin | Record versions AND digests of all images; replace postgres/redis/node-exporter mutable tags with reviewed digests. Inventory volume owners, mounted configs, ports, memory, restart policy and secrets. | Reproducible image/config manifest; scanners run from network with advisory access; no secret in logs or generated Compose output. |
| D02 Repair Tempo | Migrate config to the pinned3.0 schema, set retention through supported overrides/backend maintenance, test local storage/restart and validate with the exact binary. Do not add Kafka to monolithic mode merely for migration. | Config parses; ready endpoint succeeds; ingest/read a synthetic trace; trace survives restart and retention works. |
| D03 Repair Grafana | Preserve volume; inspect SQLite health and lock contention without deleting data. Review CPU/memory from measurements; disable unneeded background plugin installation or prepackage approved versions. Set correct root URL, secure sessions and operator authentication. | Clean restart, data sources provisioned, dashboard query succeeds, restricted login/backup works. |
| D04 Validate Alloy/Loki/metrics | Validate Alloy syntax and OTLP endpoints against pinned versions; verify Loki schema/storage ownership/retention; confirm Prometheus OTLP translation produces the actual names/labels used in rules. | Send one synthetic log/trace/metric; navigate log→trace; query real duration histogram; test collector outage and restart. |
| D05 Infrastructure signals | Add tested host/filesystem, container resource and PostgreSQL/Redis monitoring via scoped exporters or Alloy components. Use least-privilege monitoring DB role; avoid exposing Docker socket broadly. | Host/DB/pool/disk/queue panels match independent readings; exporters private; node-exporter host mounts and labels verified. |
| D06 Application instrumentation | Add low-cardinality counters/histograms for booking outcomes, hold expiry, conflict, offer redemption, payment/refund state transitions, worker attempt/age/lease, OTP throttling, SSE active/reconnect and pool wait. Add safe child spans for DB operation class and vendor call type. | A failed booking/unknown refund can be traced to a safe operation and queue; no query payload, phone, name, token, bank reference or raw URL appears. |
| D07 Actionable alerts | Configure Alertmanager or Grafana Alerting contact points/policies, authenticated delivery secret and escalation. Current Prometheus rules have no configured receiver route. Add external readiness/TLS check. | Trigger synthetic incident; approved responder receives and acknowledges it; resolve signal works; alert path survives app failure. |
| D08 Backup/PITR | Schedule encrypted off-host base backup and WAL archive, retention, separate key escrow, and age/failure alerts. Restore on isolated host with workers fenced. | Independent restore + decrypt + migration/journal/obligation reconciliation, measured RPO/RTO and recovery owner. |
| D09 Staging and CI | Separate databases/keys/vendors/volumes and hostname; build immutable app/admin artifacts off production; require all app checks, image/advisory/SBOM gates, migration review and protected release approval. | Exact digest promoted from staging; no dev port public; agent workspace cannot silently deploy or read production secrets. |
| D10 Transactional release | Validate candidate on temporary internal port, migration compatibility, flags/roles and health. Persist `.env`/release record only after all public/authenticated acceptance; provide bounded rollback for app AND maintenance. Fence incompatible old workers. | Failed health/smoke does not leave successful marker or orphan old finance worker; previous compatible image restores safely. |
| D11 Wildcard rollout | Apply the tenant plan below after code isolation fixes and acceptance. | Two real business hosts plus apex/API/admin work; unknown hosts fail closed; renewals proven. |

Tempo3 removes the legacy compactor and changes configuration; use the official [migration guide](https://grafana.com/docs/tempo/latest/set-up-for-tracing/setup-tempo/migrate-to-3/) for the pinned binary. Do not simply remove retention settings and silently lose retention protection.

## Tenant-safe observability

Application tenancy and Loki's own multi-tenancy are different trust boundaries. Business owners should see scoped product reports, not the operator's raw Grafana/Loki/Tempo. Never expose unauthenticated Loki (`auth_enabled:false` is currently safe only on a genuinely private network) or OTLP ingestion to public customers.

Metric dimensions: service, environment, release cohort if bounded, normalized route, method, response class, operation kind and bounded outcome. Do not use customer IDs, request IDs, arbitrary subdomains, payment IDs or raw paths as Prometheus labels. If tenant investigation is necessary, use approved opaque business IDs in restricted structured metadata with retention and access controls; keep them out of indexed labels by default. Loki recommends low-cardinality labels and structured metadata for high-cardinality fields ([official guidance](https://grafana.com/docs/loki/latest/get-started/labels/)). Never accept a browser-provided tenant label as authorization.

Preserve current HTTP privacy behavior. No OTP, cookie, Authorization, CSRF, phone, email, KYC, IBAN, vendor token or request body in telemetry. Financial audit evidence belongs in the durable access-controlled audit store; sampled tracing must not replace it. Browser error reporting, if added, needs redaction and consent/purpose review before deployment. Instrument background workers independently of incoming HTTP, including deadlines and rejected submissions. Avoid cardinality blow-up from dynamically generated span names.

Start with existing5% head sampling and measured volumes. It cannot promise every error is captured. Consider bounded tail sampling on the collector only after memory/load testing; retain actionable error counters and durable incident records regardless of sampling. Proposed pilot retention: logs 7 days, traces 48 hours, metrics 7–15 days; founder approves policy and storage budget. Measure ingest bytes/day before setting hard quotas, and alert before disk exhaustion.

## Dashboards and starting alert rules

| View | Signals | Proposed page/alert condition |
|---|---|---|
| Service health | External readiness, traffic,5xx, route p95/p99, request rejection, deployment/version | Three30s readiness failures;5xx>1% for5min with sensible low-traffic handling; latency target breach10min. |
| Booking/live calendars | Confirmed/failed/unknown booking, holds, conflicts, SSE active/reconnect, fallback traffic | Any invariant violation; stuck holds beyond cleanup bound; sustained SSE budget exhaustion. |
| Finance | Journal sum/mismatch, unresolved KYC/payment/refund/payout, oldest age, statement freshness/coverage, credential status | Any nonzero mismatch; unexplained review; missed statement watermark/rotation; money health independent of HTTP readiness. |
| SMS/offers | Consent rejection, queue age, accepted vs delivered, vendor-vs-local cost, cap contention | Unknown sends beyond inquiry budget; cost discrepancy; stale unexpanded event; no automatic resend. |
| Infrastructure | CPU/RSS, disk/IO, pool wait/usage, DB locks, backup age, cert expiry | Disk75%warning/85%urgent; pool sustained70%; backup outside RPO; certificate<14days. |
| Telemetry itself | Dropped/export-failed spans/logs, collector queue, scrape success, ingestion health | Lost signal must alert; absent traffic alone must not create misleading outage pages. |

The actual Prometheus metric names and labels must be sampled and tested; expressions copied from old dashboards do not establish working alerts. Use approved email/other delivery channel only after founder selects it; this audit sends no messages.

## Business subdomains: implementation and security gates

1. **DNS/TLS:** configure wildcard DNS for `*.vaghty.com`, keep explicit apex/www/api/admin and reserve monitoring/internal names. Certificate must cover apex AND wildcard. Automate DNS-01 with narrowly scoped DNS credentials or delegated ACME zone; HTTP-01 cannot issue wildcard certificates ([Let’s Encrypt](https://letsencrypt.org/docs/challenge-types/)). Verify renewal and rollback before enabling tenants.
2. **Ingress:** preserve dedicated admin/API rules; reject unknown host/SNI/default vhosts. Overwrite forwarding headers from the exact trusted proxy. Merge the tenant template deliberately with installed Nginx; do not replace the live configuration blindly. Check public profile, assets, SSE, image size, caching and gzip over real HTTPS.
3. **Host mapping:** lookup normalized reserved/active/alias names to stable business ID; an unclaimed wildcard name must not display a different business or route to admin. Renaming preserves existing booking obligations and clearly handles aliases/canonical SEO.
4. **Authorization:** fix the demonstrated mixed-quote/username defect; validate host business equals quote business and authorized resource business inside the command boundary. Continue tenant/actor/realm checks regardless of URL. Add RLS/grants without breaking jobs/foreign-key operations.
5. **Sessions:** retain host-only Secure/HttpOnly cookies and exact host-aware Origin/CSRF. Do not widen cookie Domain to `.vaghty.com` for convenience. If central login is needed, separately design short-lived single-use handoff with state/PKCE-like binding and exact redirect allowlist; founder decides the cross-host UX.
6. **Payments/media:** verify callback return host and safe redirects; no cross-business receipt/client/wallet data. Private media stays private; public visibility revocation and aliases remain correct. Test business A/B resources with the same and different users.
7. **Rollout:** enable only after two controlled tenant journeys and certificate/telemetry checks; retain apex `/business/@username` fallback. Printed QR links must survive rename and load from actual devices before a paid print job.

Tenant URL is product context; identity and authorization remain server-side. Current production `TENANT_SITES_ENABLED=0` means branded subdomains are not a verified marketed capability yet.

## Server operations and growth

Keep SSH key-based access, approved network restriction/VPN for operational tools, prompt security updates with reboot planning, private data/telemetry ports and reviewed outbound vendor/DNS/registry access. Firewall policy could not be inspected without sudo; close that evidence gap rather than assume it is configured. Keep secrets outside repo/build context; separate runtime/migration/DNS/vendor credentials; never rotate data-encryption keys casually.

Running coding agents on this production host is operationally expensive and broad Docker access is privileged. Prefer a separate development/build host or a constrained dev user/workspace with synthetic data, resource budgets and no production secrets. A reviewed release pipeline should deploy immutable artifacts. This preserves remote coding from anywhere while preventing an agent test/build or dependency install from exhausting production.

For 100 active businesses, first measure active tabs and requests.100 streams already approach the128 stream cap, and every stream authenticates/reads revision repeatedly. Budget all pools across app replicas, workers, maintenance, monitoring, backup and operator reserve below DB max_connections100. Session advisory locks require session-compatible pooling. When measurement justifies it, separate worker concurrency by operation, use bounded batching/fairness and retry budgets, then add app replicas across failure domains with tested job deduplication. Move media to object storage when backup/IO pressure justifies it. Managed PostgreSQL/replica/PITR and a second app failure domain are appropriate before promising public HA;100 businesses alone is not proof they are immediately required.
