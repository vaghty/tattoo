# Vaghty — Single-Host Production Rebuild: AI Agent Execution Specification
**Status:** IMPLEMENTATION PLAN, NOT A DEPLOYMENT CERTIFICATE  
**Baseline source:** private repository vaghty/barbers, main commit 352f02e3e037fc2f7c6ef056d4963e5d8eea57d6 (2026-11-23). Recheck HEAD on execution.  
**Execution directory:** ~/projects/barbers  
**Companion:** docs/production/OPERATIONS.md (the one permanent manual maintenance guide).

## 0. Agent contract and release goals

Implement, test, migrate and cut over a **single-server** production stack with bare-metal Nginx and Docker-only application/dependency services. Keep vaghty.com, api.vaghty.com, admin.vaghty.com, www redirect, and any **already active** tenant subdomains functioning. Preserve every production booking, profile, media byte, account, ledger entry, payment/settlement state, notification, staff session where compatible, and audit record. Do not create test customer/provider/payment records in production. Preserve vendor keys and all encryption key material byte-for-byte.

**Hard stops:** Do not stop the existing production app, prune containers, remove a volume, replace Postgres storage, change active DNS/TLS, apply a breaking migration, or switch Nginx until an actual verified production backup, restore rehearsal, capacity gate, and reversible cutover exist. Record evidence locally without leaking secrets. If these gates cannot pass, leave the old production stack running, report the blocker, and do not improvise destructive recovery.

**SLO semantics:** Aim for 99.9% measured application availability (roughly 43.8 minutes/month of allowed unavailability in a 30.44-day month). One physical/virtual host, one Postgres primary and one host Nginx are **single points of failure**. Multiple application containers provide process-level resilience, **not** multi-host HA, automatic failover from host loss, or a guarantee of 99.9%. A second failure domain is required for host-loss availability. The throughput target is **1,000 concurrent clients**, not an invented 1,000 requests/s; certify actual latency on this machine using load tests.

## 1. Repo-grounded inventory; preserve existing architecture

| Current component | Verified source | What it actually does |
|---|---|---|
| Go API + customer web | Dockerfile, api/main.go, web/ | Next static export is embedded under /app/public in the Go image; API serves /v1/* and static/tenant/SSR-like public routes. There is **no separate Next web server** to scale. |
| Admin web | admin/Dockerfile, admin/deploy/nginx.conf, admin/ | Independent Next static export served by Nginx **inside** a Docker container, distinct from host Nginx. Browser calls Go /v1/admin/* on the admin origin. |
| PostgreSQL | compose.yaml, api/migrations/001-050, api/internal/postgres | PostgreSQL 17, authoritative state, durable job outbox, transactional locks, RLS-protected admin controls. Migration history/checksums are immutable. |
| Redis | compose.yaml, api/internal/readcache | Redis 7 disposable read cache; currently configured without snapshots/AOF. Cache outage is degraded, not data loss. |
| Worker families | api/main.go, api/internal/{jobs,money,campaign,notify} | Go HTTP process currently starts money/campaign/notice/durable-job loops by default; APP_WORKERS_ENABLED=0 disables them for HTTP-only replicas. Durable jobs use Postgres leases/fencing. Money uses session advisory locks; **do not use PgBouncer transaction pooling**. |
| Finance maintenance | compose.server.yaml | Separate repeating statement-refresh and reporting every 900s, with its own small DB pool; must have only one owner. |
| Metrics/logs/traces | compose.monitoring.yaml, deploy/monitoring/*, api/internal/telemetry | OTLP via Alloy -> Prometheus/Loki/Tempo; private Grafana; 5% trace sampling. Existing alerts have **no verified delivery path**. |
| Admin monitoring | admin/app/monitoring/page.tsx, api/internal/admin/monitoring.go | Existing super-admin-only observability.read endpoint/page: aggregated RED (RPS, 5xx %, p50/p95/p99) from private Prometheus. Currently gated by ADMIN_MONITORING_ENABLED. Extend, do not duplicate. |
| Operations security | api/admin_config.go, api/internal/admin/roles.go, api/internal/httpapi/admin.go | Admin session/MFA, network gate, audited reads, dedicated non-BYPASSRLS DB role, FORCE RLS verification, explicit permission. Keep marketing_agent scope unchanged. |
| Media | api/internal/media/store.go | **Today media are stored as PostgreSQL bytea** in shop_media, not proven to use MinIO. Never discard DB-backed images. |
| Existing release | scripts/{build-release-images,release,deploy-server,backup}.sh | SHA-tagged matching app/admin image builds, forward-only migration, backup, single-app rollout/rollback; refactor for multi-replica cutover. |

A previous host evidence file (docs/launch-2026-11-21/evidence/P0-OPS.md) reported **2 vCPU / ~8 GiB RAM**, ~74 GiB root disk, working host Nginx, app/postgres/redis/finance/admin, and **stopped observability containers** on 2026-11-22. This is historical, **not** a current host inspection. Live migration count then was 046; repo now has scripts through 050. Re-observe live state.

**MinIO decision gate:** No MinIO compose service, S3 endpoint or MinIO-backed media implementation was confirmed in the latest source. If a MinIO container/bucket exists on the host, inventory its ownership, callers, credentials, disks and objects; snapshot/backup it and **retain it untouched** unless verified unused by production. Add it to new Compose **only if a production dependency is proven**. A future migration from Postgres media to S3/MinIO is a separate verified, dual-read/dual-write project—not part of this cleanup.

## 2. Required target topology

~~~
Internet / Cloudflare (if enabled)
        |
 Host Nginx :80/:443, existing TLS + exact origin and forwarding rules
        |-- vaghty.com / api.vaghty.com / active tenant hosts
        |      -> upstream api-a:127.0.0.1:18080
        |      -> upstream api-b:127.0.0.1:18081
        |      -> optional api-c/d :18082/:18083 only after capacity tests
        |-- admin.vaghty.com /v1/admin/* -> SAME healthy API upstream
        |-- admin.vaghty.com /* -> admin-a:18180, admin-b:18181
        |
Private Compose networks (NO publicly exposed DB, cache, exporters or telemetry)
   api replicas -> PostgreSQL 17 (one writer, preserved volume)
                -> Redis 7 (disposable cache)
                -> verified payment/SMS/push integrations
   worker (one owner) -> PostgreSQL durable outbox, campaign, money, notices
   finance-maintenance (one owner) -> statement refresh / reconciliation
   API/worker OTLP -> Alloy -> Prometheus, Loki, Tempo -> Grafana (loopback/SSH only)
   Node/containers/Postgres/Redis exporters -> Prometheus -> Alertmanager
   Alertmanager -> authenticated incident ingestion -> admin read-only alert feed
   Verified encrypted OFF-HOST DB/object backups + independent external uptime probe
~~~

**Named Compose services:** postgres, redis, api-a, api-b, admin-a, admin-b, worker, finance-maintenance, alloy, prometheus, loki, tempo, grafana, node-exporter, postgres-exporter, redis-exporter, cadvisor (or a safer equivalent with verified per-container metrics), alertmanager, one-shot migrate and backup. Keep names/revision metadata stable; optional api-c/api-d and minio only after gates.

**Capacity-aware initial deployment:** On the previously observed 2-vCPU/8-GiB server start with **two** Go HTTP replicas (no embedded workers), **one** dedicated worker, **one** finance-maintenance loop, **two** lightweight admin static replicas; constrain observability RAM/disk and reserve OS/page-cache headroom. Add a third/fourth API replica **only when** observed CPU, memory, DB wait and latency permit. Additional replicas cannot overcome 2-vCPU saturation. Test real API memory before setting limits; avoid OOM-driven restart loops.

**Ports:** Bind every frontend port to **127.0.0.1 only**, not 0.0.0.0. Keep candidate ports separate from old :8080/:8081 until cutover. No Postgres 5432, Redis 6379, OTLP, 9090, Loki, Tempo, exporters, or Docker API on host public interfaces. Grafana may retain 127.0.0.1:13000 with SSH-tunnel-only access. Two isolated Docker networks where useful; declare explicit paths between APIs and monitoring.

**Images:** Build API/customer-web and admin images from the **same exact full Git SHA**, pinned digests, repeatable immutable tags; publish or locally cache them before touching production. Include revision labels. Don't use latest/local or floating registry tags. No bind-mounted source in production. Keep separate non-root users, read-only rootfs, minimal tmpfs, cap_drop ALL, no-new-privileges, pids/memory/CPU constraints; no privileged app containers.

## 3. Step-by-step implementation sequence (execute in order)

### P0 — Read-only server and repository discovery; gate before mutation

1. Run in ~/projects/barbers; fetch reviewed main and record Git SHA, dirty files, diffs, deployed source/image IDs. Never overwrite uncommitted host changes. Run inventory of Docker Compose projects, ALL containers/images/labels/networks/ports/volumes/mounts, systemd services/timers, crontabs, Nginx sites/includes, TLS renewal and wildcard configuration, firewall, DNS/Cloudflare, RAM/vCPU/disk/inodes/swap/IO, journald, disk throughput, and other workloads/owners. Record findings in private .release/evidence (mode 0700), **not Git**.
2. Identify real stateful dependencies: which container owns postgres volume (including exact Compose project name), Redis, object storage if present, media location, /run secret bind mounts, certs, credentials, WAL/archive paths, logs and external backups. Classify every running container as production / temporary-ours / external-unknown. Treat unknown as **retain**.
3. Record current database version, migration/checksum ledger, row counts and aggregate checks of critical tables, extensions, roles/RLS policy, database size and bloat, active connections/locks, and job queue counts. Never print PII, connection strings or secret contents.
4. Verify payment/SMS/finance environment without contacting live vendors; preserve all existing behavior/flags/callback URLs. Inspect existing active production routing and tenant-host TLS. Probe real public and origin-local HTTPS. Capture 24h/7d latency/error baseline if available.
5. Run config inventory/diff for compose.yaml, compose.server.yaml, compose.monitoring.yaml, scripts/deploy-server.sh, Dockerfiles, host nginx snippets, admin configuration. Verify branch/main commit freshness before implementation. If build is on production, schedule low-impact build or build elsewhere; do not starve a 2-vCPU live host.
6. **No-go:** unknown volume, unverified password/key escrow, inaccessible private images, failed DB integrity check, insufficient free disk, Nginx conflict, existing finance write pending with unknown state, or insufficient headroom. Document blocker; preserve old stack.

Helpful read-only probes (adjust real service names only after inventory):
~~~bash
cd ~/projects/barbers
git status --short && git rev-parse HEAD
docker compose ls
docker ps -a --format 'table {{.Names}}\t{{.Image}}\t{{.Status}}\t{{.Ports}}'
docker volume ls && docker network ls
docker system df -v
docker stats --no-stream
ss -ltnp && free -h && df -hT && df -ih
systemctl is-active nginx docker && sudo nginx -t
docker compose -f compose.yaml -f compose.server.yaml config --services
~~~
Do **not** print docker inspect environment variables (often contain secrets), publish docker compose config with substitutions, or run docker system prune.

### P1 — Immutable backup and verified restore (before cutover)

1. Preserve old Postgres volume and actual pg_dump source. Run a consistent custom-format production pg_dump using existing scripts/backup.sh or an updated read-only equivalent; verify pg_restore --list, size/hash and destination permissions. Back up role/global grants and admin secret files separately under encrypted escrow. Identify Postgres-version-compatible restore procedures.
2. If live MinIO/S3 stores any authoritative objects, create a separately verified object inventory/snapshot with keys/versioning and consistency policy; never assume pg_dump includes it. Today Postgres bytea **is** included in DB dumps.
3. Encrypt and copy DB and required object/key backups **off the server**. Add automated daily backups and tested alerting for stale/failed backups; for RPO below daily snapshots configure verified PostgreSQL WAL archiving/PITR to remote storage, ensure retention and test recovery. Do not store the only backup beside the only primary.
4. Restore a real recent sanitized/controlled backup on **isolated nonproduction** PostgreSQL without payment/SMS workers or public routing. Verify schema_migrations checksums, critical count/hash aggregates, media bytes, wallet/escrow/ledger balance invariants, audit data, dedicated admin role and representative read journeys. Record restore duration and rollback RTO/RPO in private evidence.
5. Only after success record backup ID, checksum, restore proof and immutable release manifests. Retain old data volume through cutover and a defined rollback window; never use down -v.

### P2 — Implement new production Compose without breaking old stack

1. Add a single authoritative **deploy/production/compose.yaml** and env template; keep dev/finance/test Compose files for local use but **never start them on prod**. Explicit Compose project identity must **match the verified existing project** or use external named volumes with the exact verified production volume names. Do not allow Compose to initialize an empty replacement Postgres or run two postgres processes on one data directory.
2. Reuse the original PostgreSQL 17 data volume with the existing server/container only during candidate prep; one writable instance always. Keep its exact major version and verified data-directory/volume layout. Pin its image. Keep pgx **direct session-affine** connections for money advisory locks; no PgBouncer transaction-mode proxy. Configure max_connections and service pool budgets after measurement, not by blindly multiplying defaults. Candidate HTTP pools ~8–12 connections each; admin dedicated restricted pool currently max 4 per Go process; worker and finance pools small. Add explicit connection-headroom gate.
3. Redis is disposable cache, but preserve its endpoint semantics and memory policy. Keep private; fail open only for cache reads as existing code specifies. Do not change authentication assumptions without changing callers safely.
4. Create **api-a/api-b** with identical SHA image and env, APP_WORKERS_ENABLED=0 **explicitly**, ADMIN_ENABLED and ADMIN_MONITORING_ENABLED according to verified staging gates, correct APP_ORIGIN/ADMIN_ORIGIN/trusted proxy, individual 127.0.0.1 bindings, readiness GET /v1/ready, liveness GET /v1/health, restart: unless-stopped, stop_grace_period >= Go drain budget, bounded CPU/memory and Docker/journald log retention. Ensure admin secrets are mounted identically to every API and readable by its non-root UID without making them world-readable. Keep auth/finance keys unchanged.
5. Prefer a proper **./server worker** mode, with **no public HTTP listener**, reusing current runtime worker lifecycle: money, campaign, notices and jobs. Refactor api/main.go in a backward-compatible, well-tested way; startup role defaults MUST fail closed (HTTP never accidentally starts workers). Run exactly **one** worker service initially; add safe HA worker replication only after proving all vendor operations idempotent, PostgreSQL leases/fencing, reconciliation and no duplicate paid/SMS effects. Expose worker heartbeat/attempt age/dead queue via bounded internal metrics. Retain 30s worker drain and original idempotency keys. If isolated-worker refactor is unsafe, keep a **single private worker-owning API container not included in Nginx upstream** as an explicit transitional exception, documented in runbook. Never scale default worker-owning app service.
6. Keep **finance-maintenance** singleton using existing /app/server money statement-refresh and money report commands. Make process lifecycle supervised and prevent duplicate executions by lock/leader guard. Preserve transaction-state reconciliation, merchant configuration, retry and payment safety. Do not restart it aggressively while an external operation may be ambiguous.
7. Create **admin-a/admin-b** with static admin image, separate local ports, no access to app DB or Docker daemon. Test content routes and cache headers; correct static MIME/PWA/manifest and 404 behavior. Admin browser API remains same-origin /v1/admin.
8. Add one-shot **migrate** with exclusive migration lock and checksum verification, and one-shot **backup**. Production runtime containers must **not** auto-run migrations or automatically repair production schema.
9. Keep existing production app/finance running while building candidates. Additive backwards-compatible schema changes only. If new operational tables/indices are required, add next unused immutable migration, perform concurrency-safe index work and confirm old binary remains compatible. Do not rewrite 001-050 or change old table semantics.
10. Resource budget must fit measured host. Reserve sufficient for Postgres, Nginx, kernel cache and monitoring; leave no swap death spiral. On current likely 2-vCPU host use two replicas first and tune; fail acceptance rather than enabling 4 CPU-starved clones.

### P3 — Host Nginx: safe fanout and isolation

1. Keep **host** Nginx on bare metal with the currently verified certificates and ACME renewal. Generate a reviewed include for API upstream of 127.0.0.1:18080/18081 and admin static upstream :18180/18181. Optional api-c/d ports only if enabled. Use keepalive, passive upstream failure detection (max_fails/fail_timeout), connect timeout, bounded upstream read/write timeouts and tuned worker_connections/ulimits.
2. Preserve exact host routing: only admin origin may proxy /v1/admin/*; public web and api.vaghty.com must **deny** /v1/admin/*; admin origin must **deny** non-admin /v1/*; active tenant domains/wildcard map to customer APIs only; www redirects. Preserve cookies, origin checks, request-body limit for 5-MiB media, SSE endpoints with proxy_buffering off and long enough read timeouts; don't disable buffering globally for ordinary API/static responses.
3. Forward Host, X-Forwarded-Host, X-Forwarded-Proto=https and **overwrite** X-Forwarded-For using actual trusted client/verified Cloudflare real IP, never untrusted client input. Update TRUSTED_PROXY_CIDR only after verifying Docker bridge/local peer; do not break existing origin/network anti-CSRF rules. Preserve proper TLS/Cloudflare Full (strict), HSTS and tenant certificates; stage any wildcard DNS/TLS change separately.
4. Configure passive failover between **healthy** replicas; nginx OSS passive checks are not active readiness polling. Provide a generated list that the deploy script updates only after each candidate GET /v1/ready succeeds. Never auto-retry non-idempotent POST/PUT/PATCH or payment callbacks on another upstream unless existing contract/idempotency explicitly proves safety.
5. Create a PII-free structured host access log: UTC timestamp, normalized route category (not raw path/query), method, status, request time, upstream address/time, trusted request ID and server name from allowlist. Do **not** log cookies, authorization, OTP, names, phone, body, raw URL, query string or personal IP. Route host Nginx errors into observability; verify log rotation.
6. Install candidate include in a separate file, run nginx -t; back up the full old active site configs and atomically swap the included upstream only when candidate and smoke pass. nginx reload must retain old workers and existing valid config on error. Keep a one-command **host Nginx revert** to prior configuration.

### P4 — Production observability, logs, incidents and alert delivery

**Extend the already checked-in LGTM+Alloy stack**; do not introduce Kubernetes, Kafka, Mimir, Elastic or a second monitoring product. Reconcile historic observed stopped services and prove actual versions start. Preserve old Grafana/Loki/Tempo/Prometheus volumes until verified migration.

1. Keep Alloy OTLP HTTP private. API and dedicated worker emit W3C trace IDs, bounded low-cardinality HTTP metrics and structured slog JSON using the existing telemetry package. Add service.instance.id and release SHA as trusted attributes, never labels with provider/customer IDs. Verify histogram names/labels match **actual** OTLP -> Prometheus translation and existing admin query templates.
2. Add private host/container/PG/Redis exporters: CPU/memory/network/fs/IO per container, restart counts/container desired vs actual, host Nginx upstream status, Postgres connections/locks/slow query aggregates/replication=not-configured, Redis cache availability/evictions/memory. cAdvisor must have only necessary read-only host/container mounts and no unrestricted Docker socket in app/admin. If safe per-container data cannot be collected, mark it unavailable instead of forging it.
3. Fix config/runtime mismatches in existing Tempo/Loki/Grafana/Alloy (historically some services exited). Validate with pinned binary/config checker. Bound memory, ingest rate and disk use; example starting retention: Prometheus 7d with size cap, Loki 7d, Tempo 48h, incident records 90d; adjust to available disk and privacy policy. Keep a reserved disk threshold for DB/WAL/backups. Keep Grafana on loopback or private VPN only and authenticated; do not expose Prometheus/Tempo/Loki to browsers.
4. Capture **all relevant application/infra container stdout/stderr**, not only Go OTLP logs. Use bounded journald integration (or equivalently tested Docker log transport) plus Alloy journal/file ingestion with strict container allowlist and labels service, instance, environment, release; **never mount Docker socket into Go/admin**. Validate actual Docker logging driver support and docker logs readback before switch. Host Nginx privacy-safe JSON access/error logs feed the same pipeline. On collector failure, local logs remain accessible with bounded rotation. Exclude DB statement text, request bodies, vendor payloads, raw headers and secrets.
5. Add structured operational events: service_up/down, readiness_failed, crash/restart, memory/disk pressure, high 5xx, p95/p99, queue_age, dead_jobs, finance_review, vendor_failure_class, backup_age, TLS_expiry, auth_attack_rate, MFA failures aggregated, unexpected permission denials, admin audit failures, Prometheus/Loki/Alloy stale. Every record has UTC time, severity, service, instance, release, normalized event_code, request/trace ID if safe, count, state and **redacted** human summary. Avoid arbitrary upstream error strings/PII.
6. Add **Alertmanager** with persistent local state and tested routes; Prometheus current rule expressions are merely evaluations, **not** notifications. Configure durable dedup/group/recovery. Deliver critical alerts to an approved **out-of-band** owner channel (no new vendor/account without operator-supplied secrets); independently hosted uptime/TLS probe is needed to detect whole-host failure. Alerts must still be delivered if Go/admin is down.
7. Implement an **internal authenticated incident-ingest** endpoint/service for Alertmanager webhook (HMAC or pinned shared secret; private network+allowlist; JSON schema, size, timestamp/replay checks, fingerprint/status dedupe, rate limits). Persist redacted normalized incident/firing/resolved state in additive PostgreSQL tables with bounded retention, indexes and immutable audit for acknowledge actions. Never accept arbitrary raw webhook labels/URLs to frontend; ingress failure must not block Alertmanager's out-of-band delivery.
8. Extend existing **/v1/admin/monitoring/** server and admin/app/monitoring/page.tsx; retain same auth and observability.read (currently super_admin only), fresh MFA/session-purpose/audit boundaries, and **fixed typed server-side queries**. New read endpoints (exact names may adapt to existing router) cover:
   - overview: API/admin uptime checks, RED per service, 1m/5m/1h, data freshness, p50/p95/p99, error budget
   - instances: name, desired/running/healthy, last restart/exit, uptime, release SHA, CPU %, RSS/limit, network I/O, disk I/O, per-replica request rate/errors/latency
   - infrastructure: host CPU/RAM/disk/inodes, PostgreSQL status/connections/locks/size/backup freshness, Redis status/memory, Nginx upstream healthy counts, collector ingestion
   - background: jobs queued/running/dead/oldest age, money/campaign/notices heartbeat, finance-maintenance last success/failure, merchant reconciliation stale
   - logs: allowlisted service/level/code/time range, bounded cursor/time pagination (default 1h, max 24h and max 200 rows), redacted structured fields, safe trace correlation
   - incidents: firing/resolved/acknowledged, severity, start/end, source, normalized impact, links to matching safe log/traces; acknowledge **only** after fresh MFA + explicit audit, never remote shell/restart/SQL/log deletion.
9. Make **backend authorization authoritative**, not merely hidden nav. Non-super-admin (including marketing agents) gets 403 and cannot retrieve monitoring, instance stats, logs or incidents. The Go API must not expose PromQL/LogQL or Docker API as user-supplied query URLs. Set no-store, response size/time limits, ETags disabled for sensitive responses, bounded reads/SQL index checks and audit all monitoring access. Never leak process env, database URLs, keys, auth tokens or full error payloads.
10. Add Alertmanager and rule fixtures: one synthetic firing/recovery proves webhook persistence, super-admin visibility, notification delivery and dedup; one deliberate collector outage yields **stale/unavailable** rather than healthy. If alerts cannot be delivered, show prominent telemetry/alert-delivery degradation.

### P5 — Release automation and safe live handover

Refactor existing scripts/build-release-images.sh, scripts/release.sh and scripts/deploy-server.sh into a **single reliable production promotion command** backed by flock; preserve tested useful behavior. Add deploy/production/check.sh, release.sh, rollback.sh, cleanup.sh, backup.sh, restore-drill.sh, load-test.sh (file names can be adjusted; document exact commands in OPERATIONS.md). All scripts set -Eeuo pipefail, timeouts, explicit environment, secret-safe output, dry-run for cleanup, and a release manifest of source SHA, image IDs, schema version, config SHA, backup ref, operator, UTC timestamp.

1. Build app/admin images from one clean committed tree; tests first. Tag by full SHA. Capture OCI digests, image labels and SBOM/advisory scan as available. Never build latest from dirty production sources.
2. Start/repair telemetry on private network and bring up **candidate API HTTP-only replicas** and **admin static replicas** on candidate loopback ports while **old app/worker still serves traffic**. Validate health, source revision, admin auth/network/RLS, public and admin route isolation, content hashes, SSE, callback mapping and no old-vs-new schema incompatibility. Migrate **once**, only after backup/compatibility gate; continue only on success.
3. Run smoke against loopback via correct Host/SNI and a temporary host Nginx candidate vhost, not direct HTTP with an incorrect Origin. Test public static, booking reads, auth/OTP path without sending a real OTP, provider view, admin login using an authorized test staff account in a safe environment, super-admin monitoring, agent access denial, missing-route 404, no-store, images and active tenants. Never trigger live payment/withdrawal/SMS or mutate production fixtures.
4. Atomically repoint host Nginx to the candidate healthy pools and reload. Monitor 5xx, p95, queue/pool wait, admin sessions and vendor callbacks. **Only then** gracefully stop/fence the old worker-owning app and old finance maintenance, and start the **one** new worker and finance maintenance instance. Confirm no concurrent old/new owner and no duplicate vendor sends; queue lease recovery and merchant reconciliation remain correct.
5. Keep the old images, config, database volume, encrypted backup and switch-back include for a defined rollback window. If canary fails: stop **new** worker/maintenance first, revert host Nginx include, restart compatible old app/finance (single worker owner), reload, validate old endpoints and reconciliation. Schema is forward-only; **never** automatically restore a DB dump over new production writes. An incompatible migration is **NO-GO**, not a rollback feature.
6. Promote .release/current and secret-safe release manifest **only after** all public HTTPS and monitoring acceptance. Old project containers become cleanup candidates only after successful sustained soak and explicit ownership verification. Update systemd Docker/Nginx enablement, boot order and auto-start checks.
7. Automate restart: Docker restart: unless-stopped for long-lived containers plus healthchecks and a constrained systemd timer/watchdog that can **only** recreate approved stateless unhealthy api/admin containers after repeated failed probes and lock/cooldown. Docker healthcheck alone **does not restart unhealthy containers**. Stateful DB/Redis/worker/finance recovery requires careful supervised policy; do not loop restarts amid ambiguous transactions. Docker daemon and host Nginx restart after reboot; verify real reboot recovery.
8. Ensure deployment/release scripts target ONLY the new production Compose file; never accidentally start compose.dev.yaml, compose.test.yaml, compose.finance.yaml or abandoned test runners.

### P6 — Load, failure and security acceptance (hard gates)

**Functional gates:** Go unit/integration/vet; web/admin unit/lint/typecheck/build/export; migration clean + upgrade; RLS/admin/marketing isolation; E2E booking and admin monitoring (real browser, read-safe production smoke only); payment/refund state safety; recoverable queues; TLS/callback/SSE; proof matching image SHAs.

**Measured capacity:** Use k6/Vegeta or equivalent from a **separate load generator**, isolated test accounts/DB/vendor stubs for writes and approved limited public-GET load on prod only. Define scenario: 1,000 simultaneous simulated users with 70% public listing/profile GET, 15% availability read, 10% booking-related reads, 5% authenticated write flow against **staging isolated vendors**; a separate SSE hold test. Ramp 100 -> 250 -> 500 -> 1,000 over 10–15 min; 30–60-min steady soak and 10-min burst. Report actual completed RPS, simultaneous in-flight requests, Nginx upstream queue, p50/p95/p99, throughput, 429/503/5xx, CPU/RSS, DB pool wait/locks, queue age and I/O. Provisional desired targets: public-read p95 <= 400ms, critical API p95 <= 750ms, p99 <= 1.5s, unplanned 5xx < 0.1%, no double booking/payment, no OOM, no unbounded queue; revise to measured business SLOs. If hardware cannot sustain it, **report fail and exact capacity upgrade**, do not mislabel test as passed.
**Failure drills:** kill one HTTP instance -> remaining origin serves; kill one admin instance -> admin available; restart worker -> lease recovery/only-once external effect; Redis unavailable -> app degraded; collector absent -> app still serves and dashboard states stale; DB unavailable -> controlled 503 not corruption; full server reboot -> Docker/Nginx recover; expired TLS simulated safely; disk/ram pressure thresholds alert. Verify no silently repeated payment/SMS side effects; no secret in logs.
**Alert proof:** trigger/recover critical fake alert, verify out-of-band delivery AND super-admin incident list; 401/403 for non-super-admin, SSRF/LogQL injection blocked, rate limits/cursor limits and audit trail.
**Uptime:** independent HTTPS checks every 30–60s from a separate network, monthly SLI by hostname and critical journey. No single-host guarantee.

### P7 — Clean old production implementation (LAST)

1. Compare current running service labels, Compose projects, bind mounts, and live network listeners against approved desired service inventory. Produce dry-run table: owner, name, image/digest, volume mounts, why unused, proposed action. **Never delete** unknown, unrelated, MinIO, PostgreSQL, DB/Redis data, wallets, historical evidence, secrets/certs, active backups or any volume referenced by another container.
2. Stop/remove **only** enumerated obsolete nonproduction/test/audit containers and superseded stateless Vaghty release containers once production has passed smoke/soak and rollback images are retained. Explicitly ensure no orphan worker, finance loop, public bind port or stale Nginx server block.
3. Cleanup dangling unused images/build caches with targeted commands only after keeping current/previous digests, approved recovery images and disk reserve. **Forbidden:** docker system prune --volumes; docker compose down -v; docker volume prune; rm -rf of data/secrets/unknown services; blind docker kill/rm of every container.
4. Check final containers, ports, env-secret references, auth/session, migrations, Redis, media, reconciliation, TLS renewals, scheduled backups and telemetry. Capture redacted final manifest, test reports, thresholds, blockers, rollback drill and final current git/image SHAs in private evidence.

## 4. Required repository deliverables

- **deploy/production/compose.yaml**, vetted env template, private networks, pinned image digests, one-shot migration and backup tasks, correct persistent volumes.
- **deploy/production/nginx/**: tested host includes/upstreams with active tenant coverage, safe JSON logging, rollback template.
- **deploy/production/** scripts: preflight, backup/restore drill, release/cutover, rollback, watchdog, safe targeted cleanup, load and smoke; idempotent lock-protected execution.
- Go: worker-only mode and heartbeat, resource/queue metrics, instance/revision identity, authorized monitoring APIs, internal signed alert receiver and additive incident persistence; exact existing auth/security must remain.
- Admin: expand existing super-admin monitoring page with Overview, Instances, Infrastructure, Workers, Logs, Incidents; desktop/mobile, RTL, loading/stale/unavailable, no sensitive output, no controls to manage host from browser.
- Observability: repaired Alloy/Grafana/Prometheus/Loki/Tempo, exporter configs, Alertmanager rules/routes with tested redaction/retention.
- CI/E2E: functional, migration, isolation, alert and load evidence; no synthetic production transactions.
- **docs/production/OPERATIONS.md**: the **single** canonical manual management guide, completed with actual tested commands, server-specific validated facts, port/volume/service map, normal release, rollback, restart, incident response, backup/restore, credential rotation, monitoring, growth and recovery. Update it in the same PR as deployment changes; obsolete documents may link to this guide but should not compete with it.

## 5. Final agent response and sign-off format

Return a truthful table of each component **planned / implemented / verified / blocked**, actual Git SHA and image digests, exact port map and resource usage, live public URLs/status, last backup/restore evidence, migration count, worker/finance owner counts, DB/storage checks, load-test RPS/p95/p99/5xx and concurrency, running uptime probes, alerts delivered, monitoring screenshots/results, old-container cleanup diff, and rollback command. Do not claim **100% no crashes**, **99.9% guaranteed**, **high availability across server failure**, or **1,000 fast simultaneous requests** without corresponding measured evidence. If any hard gate fails, **keep old production** or revert compatible components, state blockers and actionable remedy.

**Execution shortcut for server agent:** Read this entire file and docs/production/OPERATIONS.md first. Audit live state read-only, then implement P0->P7 under the hard gates. Do not ask for routine confirmation; do pause at unresolvable secret/data-loss/vendor/payment-risk gates. Never erase production data.
