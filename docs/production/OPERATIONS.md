# Vaghty Production — Canonical Operations & Emergency Runbook
**Audience:** human operator and AI coding CLI running at ~/projects/barbers.  
**Source baseline:** main@352f02e3e037fc2f7c6ef056d4963e5d8eea57d6 (2026-11-23).  
**Status:** target runbook; commands mentioning deploy/production/* are **not installed until the implementation agent creates and tests them**. Do not execute missing or unreviewed scripts.  
**Implementation spec:** [AI_AGENT_IMPLEMENTATION.md](AI_AGENT_IMPLEMENTATION.md). Other historical operations documents are evidence, not a competing source of truth.

## Golden rules

1. **Production data is immutable unless an approved application command changes it.** Never run docker compose down -v, docker volume prune, docker system prune --volumes, rm -rf on volumes, or reinitialize Postgres. No production test bookings, withdrawals, SMS or real vendor traffic.
2. **One writer for the same PostgreSQL data directory.** Never attach two Postgres containers. **One active worker owner and one finance-maintenance owner** until multi-worker external-effect safety is proven; APP_WORKERS_ENABLED=0 on every public Go API replica. Do not run PgBouncer transaction-mode for PostgreSQL session advisory locks.
3. **Always back up before migrations**, verify the restore in isolation, keep a valid previous image and proxy include, and never roll back database schema/data automatically after live writes.
4. **Host Nginx owns TLS/ingress**, every Docker service and monitoring endpoint is private except loopback-bound public application upstreams. Customer/public origins cannot route to /v1/admin/. Preserve active tenant and Cloudflare domains.
5. **A healthcheck labels a container healthy; it does not restart it.** Docker restart policy recovers from exit/reboot, while a tested watchdog handles prolonged unhealthy stateless replicas; never blindly restart money operations or loop through a failed DB.
6. Every incident and manual change must be recorded with UTC time, operator, reason, release/image SHA, validation and outcome in **private** .release/evidence (not Git; no credentials/PII).

## 1. Actual versus target service inventory

| Service | Production purpose | Replicas after migration | Persistence | Exposure |
|---|---|---:|---|---|
| api-a / api-b | Go /v1 and embedded static customer site | 2 | Stateless; Postgres-backed | 127.0.0.1:18080/18081 |
| admin-a / admin-b | Independent static admin UI | 2 | Stateless | 127.0.0.1:18180/18181 |
| worker | Money, campaign, notices, durable jobs | 1 | Postgres queues | Private |
| finance-maintenance | Statement refresh and finance reporting | 1 | Postgres state | Private |
| postgres | Authoritative booking, wallet, ledger, audit, media and migration data | 1 | **Preserve existing real volume** | Private |
| redis | Disposable read cache | 1 | Disposable by present contract | Private |
| alloy | OTLP + approved host/container log transport | 1 | Buffer as configured | Private |
| prometheus | RED/infra metrics and alert rule evaluation | 1 | Volume; default 7 days | Private |
| loki | Redacted structured logs | 1 | Volume; default 7 days | Private |
| tempo | Sampled traces | 1 | Volume; default 48h | Private |
| grafana | Operator deep diagnostics | 1 | Volume | 127.0.0.1:13000 / SSH |
| node/postgres/redis/container exporters | Host, DB, cache, per-instance metrics | 1 each | Stateless | Private |
| alertmanager | Alert routing/dedupe/recovery | 1 | Private persistent state | Private |
| migrate / backup | Controlled one-shot commands | 0 normally | External backup destination | Private |
| minio | **Only if confirmed as live authoritative service** | TBD | Preserve ALL buckets/volumes | Private |

**Historical host observations, NOT a guarantee today:** docs/launch-2026-11-21/evidence/P0-OPS.md observed 2 vCPU, ~8GiB RAM, single Go API/admin, Postgres 17, Redis 7, finance maintenance, and stopped observability containers on Nov 22. Current source media storage is PostgreSQL bytea (api/internal/media/store.go); a host MinIO instance is not confirmed by Git alone. Confirm live resources/ports/objects before changes. Target ports above are proposed and must be checked for conflicts.

**Production hostname routing:**
- https://vaghty.com and eligible *.vaghty.com (only when existing DNS/TLS verified) -> Go API HTTP pool and embedded customer pages.
- https://api.vaghty.com/v1/* -> Go API pool; deny /v1/admin/*.
- https://admin.vaghty.com/ -> static admin pool; /v1/admin/* -> Go API pool; deny other /v1/*.
- https://www.vaghty.com -> redirect to apex.
- No public PostgreSQL, Redis, Docker, Alloy, Prometheus, Loki, Tempo, exporters, Grafana or Alertmanager port.

## 2. Everyday read-only checks

From ~/projects/barbers; do not execute blindly if deploy/production/compose.yaml does not yet exist:
~~~bash
cd ~/projects/barbers
git rev-parse HEAD && git status --short
docker compose ls
docker ps --format 'table {{.Names}}\t{{.Image}}\t{{.Status}}\t{{.Ports}}'
docker stats --no-stream
free -h; df -hT; df -ih; uptime
systemctl is-active nginx docker
sudo nginx -t
curl -fSs --max-time 8 https://vaghty.com/v1/ready
curl -fSs --max-time 8 https://api.vaghty.com/v1/ready
curl -fSsI --max-time 8 https://admin.vaghty.com/
~~~
Once new Compose is installed, set COMPOSE_FILE=deploy/production/compose.yaml and use the exact verified project name from the deployment manifest:
~~~bash
docker compose -f deploy/production/compose.yaml ps
docker compose -f deploy/production/compose.yaml logs --since=15m --tail=200 api-a api-b worker
docker compose -f deploy/production/compose.yaml config --services
~~~
Never paste unredacted docker inspect, env, logs, DB URLs, private keys, webhook payloads or user information in tickets/chats. Check the service's **actual image revision labels**, not only the nominal tag. Use Grafana with SSH tunnel for deep diagnostics and admin.vaghty.com/monitoring/ for the audited, bounded super-admin-only overview.

**Status definitions:** READY means 2/2 API, 2/2 admin, 1/1 worker, 1/1 finance owner, DB schema/connection healthy and critical queues not stale. DEGRADED means e.g. Redis cache down, telemetry stale or 1/2 stateless replicas. UNAVAILABLE means critical HTTPS request/DB/finance state inconsistent. Logging/telemetry gaps must not be displayed as success.

## 3. Standard safe release

Only after implementation spec P0-P6 accepted and deploy/production scripts verified:
~~~bash
cd ~/projects/barbers
bash deploy/production/check.sh --read-only
bash deploy/production/backup.sh
bash deploy/production/restore-drill.sh
bash deploy/production/release.sh <FULL_REVIEWED_COMMIT_SHA>
~~~
**Required automated release behavior:** acquire exclusive flock, verify clean/pinned app+admin builds from same commit, run tests; record current images/config/migration checksums, tested off-host backup, Nginx revert file; verify resource/DB pool budget, start new stateless replicas on candidate loopback ports without disturbing old stack, execute only additive migrations once, smoke correct Host+HTTPS+Origin, flip Nginx atomically and nginx -t/reload, fence old single worker/finance and start new single owners, run external probes and monitoring/security smoke, then commit release manifest. Report failure and restore routing/compatible previous binaries **without reversing schema**.

Run new releases during an approved low-traffic window if a schema/index operation or capacity constraint could affect ongoing users. Do not advertise no-downtime unless observed.

## 4. Rollback

A rollback changes **stateless images and Nginx routing**, not customer/payment data:
~~~bash
bash deploy/production/rollback.sh --to-previous
~~~
Script must: lock; verify previous image and schema compatibility; stop new worker/finance before any old worker starts; load previous matching app/admin digests; restore previous validated Nginx include + test + reload; start exactly one compatible worker/finance; verify read-safe public and admin smoke, queues and merchant reconciliation; preserve current database, WAL, media and incident audit records.

**If previous code cannot read current schema, STOP and escalate**; forward-fix is safer than restoring stale DB over new bookings/wallet writes. Validate external payment ambiguity before retry. Never replay a payment/SMS just because its HTTP call timed out.

## 5. Manual safe service management

After deployment, use exact Compose project and listed service name:
~~~bash
docker compose -f deploy/production/compose.yaml ps
docker compose -f deploy/production/compose.yaml logs --since=30m --tail=200 api-a
docker compose -f deploy/production/compose.yaml up -d --no-deps api-a
docker compose -f deploy/production/compose.yaml exec -T api-a wget -qO- http://127.0.0.1:8080/v1/ready
~~~
Restart **only one stateless replica at a time** with a healthy peer and valid Nginx failover. Avoid relying on Docker healthcheck for self-healing. For Postgres, worker or finance: assess in-flight transactions, claimed jobs, leases, merchant state and backup before intervention; schedule fencing/ownership handoff. No unbounded restart loop, duplicated workers or generic "restart all".

**Nginx:** after every change, save previous include, run sudo nginx -t, then sudo systemctl reload nginx. Existing valid Nginx config remains active if test fails; use the stored revert command/procedure. Certbot/cloud TLS renewal must have an expiry alert and periodic verified dry-run (do not flood ACME).

## 6. Incident response and severity

| Priority | Trigger | Immediate response |
|---|---|---|
| SEV1 | All sites unavailable, DB corruption, financial double effect, exposed secret, full disk | Freeze deployments and finance retries; ensure out-of-band owner alerted; preserve evidence, restore verified compatible service path, isolate compromised credentials only with rotation plan; do not erase logs or restore stale DB onto live writes. |
| SEV2 | Single API down, rising 5xx, severe p95, failed backup, dead jobs, queue stall | Verify healthy alternative, record per-instance telemetry, roll back candidate or isolate failing stateless replica, inspect DB pool/locks and worker claims, reconcile delayed vendor states. |
| SEV3 | Redis cache degraded, tracing/logging partial, noncritical monitoring exporter missing | Keep app serving, annotate dashboard data freshness, repair collector/config privately; escalate if evidence delivery or disk retention becomes critical. |

**Important dashboards:** RED by route and replica, Nginx upstream failures and active requests, node CPU/memory/disk/inodes, PostgreSQL saturation and wait, Redis evictions, worker age/dead letters, money review count, SMS pending/undelivered, backup last success, TLS expiry, observability freshness and incident alert-delivery test.

Do not place arbitrary Docker or host shell actions in admin UI. Super-admin only sees redacted data and can acknowledge incidents with fresh MFA and audit. Direct operators use audited host commands.

## 7. Backup, recovery, data safety

Existing verified source entry is scripts/backup.sh (custom pg_dump, pg_restore --list); the agent must replace/extend with off-host encrypted scheduled backups and real restore drills. Restore tests MUST use isolated Docker network and separate temporary volume/host with **workers disabled**. Preserve PostgreSQL role grants, migration checksums, encryption keys, media (currently in DB), payment settlement evidence, incident and admin audit data. For any verified MinIO, independently back up bucket metadata/objects/versioning and test object read-back.

Document measured RPO/RTO; a daily pg_dump alone cannot provide low RPO. If implementing PITR: verify WAL archiving, restore_command/recovery target and consistent base backups on isolated storage. Run restore drills on an approved cadence and assert money ledger invariants and archived media hashes. Keep more than one off-host generation; limit access and rotate escrow according to a documented policy. Never publish object-storage URLs, secrets, test data or production user rows in repository.

## 8. Scaling, budgets and expected limits

Current historical host 2 vCPU / 8 GiB is a constrained single point of failure. Two HTTP replicas mitigate **process death**. Additional replicas primarily add scheduling and memory overhead; they do not increase CPU, IOPS or PostgreSQL throughput. Horizontal expansion across hosts requires host pool/load balancer, shared externally reachable durable database/storage, distributed workers and independent external monitoring; this runbook is **not** such an architecture.

Define and revisit:
- DB maximum connections >= sum of all actual configured Go/admin/worker/finance/exporter pools + superuser/maintenance margin, under memory limits.
- Nginx active connections/keepalive, per-process HTTP_MAX_REQUESTS (currently defaults 64), HTTP_MAX_STREAMS (128), DB_POOL_MAX_CONNS (16 by default), Go memory and stop-grace budgets.
- Resource quotas/actual measurements for PostgreSQL, observability and all app processes; reserve OS headroom and disk for DB/WAL. Avoid running 1k load generator on prod host.
- Track 1k **concurrent users** separately from 1k **active in-flight HTTP requests** and actual RPS; verify load profiles and p50/p95/p99/5xx with isolated write vendors. A passing metric must include server load, latency, requests completed and result correctness.
- 99.9% monthly uptime is a target measured by independent check; host/power/network/PostgreSQL failure cannot be automatically survived on this single node.

**No-go triggers for scaling:** high CPU steal, OOM/memory shortage, >80% sustained disk occupancy, high WAL growth, DB pool waiting, lock contention, 5xx or p95 regression. Prefer reducing contention, SQL/index optimization and resource upgrades before adding cloned containers.

## 9. Cleanup inventory and audit

First produce a targeted dry-run list from Docker labels, mounts, project names, and active Nginx owners; obtain classification production / our temporary / unknown. Only remove explicitly confirmed obsolete stateless/test containers after new stack/backup/rollback/soak passes; unknown/third-party workloads and all data volumes stay. Record exact old->new image and container mapping; keep previous rollback images, secret files, certs and at least one verified production restore point.

**Never** use mass prune, force-remove current database volumes, discard authoritative MinIO objects, or kill unidentified containers. If a command would delete data or expose personal/financial secrets, stop and require an explicit authorized recovery decision.

## 10. Handoff sheet (fill with observed values; no secrets)

~~~text
UTC date:
Operator/agent:
Repository SHA:
Production application image digest:
Production admin image digest:
Compose project and file:
Host Nginx config path + checksum:
API/admin loopback ports:
Postgres image major, exact volume and migration count/checksum:
Media backing store; any MinIO buckets:
Worker owner count / finance-maintenance owner count:
Current CPU/RAM/disk/IO and budgets:
Off-host backup ID / last restored timestamp / RPO / RTO:
External uptime observer/alerts tested:
Load test simulated users / completed RPS / p50/p95/p99 / errors:
Security/RLS/MFA proof:
Latest public and admin smoke:
Rollback tested? previous digests/command:
Old resources removed (names only):
Open blockers and incident escalation contact (private reference, not credentials):
~~~

**Implementation agent:** read [AI_AGENT_IMPLEMENTATION.md](AI_AGENT_IMPLEMENTATION.md), fully inventory current host, then implement all target files and fill this sheet with **observed evidence**, not guesses. This is a documented plan until real server cutover and final certification.
