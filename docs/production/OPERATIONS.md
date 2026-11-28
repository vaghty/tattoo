# Vaghty Production — Canonical Operations & Emergency Runbook
**Audience:** human operator and AI coding CLI running at ~/projects/barbers.  
**Source baseline:** main@352f02e3e037fc2f7c6ef056d4963e5d8eea57d6 (2026-11-23).  
**Status:** existing single-app release in service. The operator-approved test refund passed the scoped finance gate at 21:37 UTC. The encrypted local backup and isolated restore drill passed on 2026-11-23 UTC. The production rebuild remains gated.

**Implementation spec:** [AI_AGENT_IMPLEMENTATION.md](AI_AGENT_IMPLEMENTATION.md). Other historical operations documents are evidence, not a competing source of truth.

## Golden rules

1. **Production data is immutable unless an approved application command changes it.** Never run docker compose down -v, docker volume prune, docker system prune --volumes, rm -rf on volumes, or reinitialize Postgres. No production test bookings, withdrawals, SMS or real vendor traffic.
2. **One writer for the same PostgreSQL data directory.** Never attach two Postgres containers. **One active worker owner and one finance-maintenance owner** until multi-worker external-effect safety is proven; APP_WORKERS_ENABLED=0 on every public Go API replica. Do not run PgBouncer transaction-mode for PostgreSQL session advisory locks.
3. **Always back up before migrations**, verify the restore in isolation, keep a valid previous image and proxy include, and never roll back database schema/data automatically after live writes.
4. **Host Nginx owns TLS/ingress**, every Docker service and monitoring endpoint is private except loopback-bound public application upstreams. Customer/public origins cannot route to /v1/admin/. Preserve active tenant and Cloudflare domains.
5. **A healthcheck labels a container healthy; it does not restart it.** Docker restart policy recovers from exit/reboot, while a tested watchdog handles prolonged unhealthy stateless replicas; never blindly restart money operations or loop through a failed DB.
6. Every incident and manual change must be recorded with UTC time, operator, reason, release/image SHA, validation and outcome in **private** .release/evidence (not Git; no credentials/PII).

## 1. Live deployment and rebuild inventory

### Live deployment observed 2026-11-23 UTC

The inventory started from clean checkout `d6f2666a2b3f81b30b4f87057d54d27e3856b7e1`. Remote `main`, the app, the admin frontend and finance-maintenance all matched release revision `352f02e3e037fc2f7c6ef056d4963e5d8eea57d6`. The active Compose project is `vaghty-barbers`, with runtime definitions in `compose.yaml` and `compose.server.yaml`.

| Live service | Verified endpoint or storage | Local image ID |
|---|---|---|
| App and embedded worker | `127.0.0.1:8080`, one worker-owning app | `sha256:ed534c352fe7ae5f67feff5dadbae43f1609dd71b32f866270250338e34b7880` |
| Admin frontend | `127.0.0.1:8081` | `sha256:221672e390abc972f21d6a0d5f576c0b2965d77e6780bcca8309725fe244080f` |
| Finance maintenance | One container, no published port, same image as app | `sha256:ed534c352fe7ae5f67feff5dadbae43f1609dd71b32f866270250338e34b7880` |
| PostgreSQL 17.11 | Private `:5432`, `vaghty-barbers_postgres` mounted at `/var/lib/postgresql/data` by one container | `sha256:3540c0362c809df084ffac0ae69fe794515f9de92692f02178bcdce0ef0302ac` |
| Redis 7 | Private `:6379`, disposable cache with persistence disabled in Compose | `sha256:c5d34a98396a4775e223c74e929162c35c5a2182901ba26b50ade939941ce14b` |

- **Ingress.** Nginx listens on ports 80 and 443. The active site links to `/etc/nginx/sites-available/vaghty` (SHA-256 `a1a442324292d34f985e94e7fbb89177bf0f0d5f6a0cba7f75e74743b061b799`). Normal public and origin-local HTTPS returned 200 for the apex and API readiness endpoints and the admin homepage, and 308 for www. Both public origins returned 404 for `/v1/admin/me`. The admin origin returned 404 for `/v1/ready`. The customer same-origin smoke passed all ten checks, including readiness, cache headers and the PWA shell. The origin certificate covers the four explicit names through 2027-02-05 UTC. Tenant sites were disabled in the live app and the inspected site had no wildcard route. Certbot's scheduled service last exited successfully on 2026-11-23.
- **State.** All 51 applied migrations through `051_admin_audit_change_summary.sql` matched reviewed SHA-256 checksums. The read-only snapshot found a zero ledger balance sum and zero journal-to-balance mismatches. The dedicated admin runtime role had neither superuser nor BYPASSRLS privileges, and inspected RLS tables had FORCE RLS. Media are in PostgreSQL `shop_media.data`. The Docker inventory showed no MinIO service.
- **Capacity snapshot.** 2 vCPU, 7.8 GiB RAM with 5.7 GiB available, no swap, 27 GiB free on a 74 GiB ext4 root filesystem, and 13% inode use. PostgreSQL had 6 sessions against a configured maximum of 100, with zero waiting locks at sampling. App and PostgreSQL container memory samples were 8.6 and 52.5 MiB respectively. Candidate ports 18080, 18081, 18180 and 18181 had no listeners at inspection. The two running nonproduction PostgreSQL containers published loopback ports 15432 and 25432. These samples do not certify capacity.
- **Monitoring.** Existing Alloy, Prometheus, Loki, Tempo, Grafana and node-exporter containers were stopped. Independent uptime, delivered alerts, 24-hour and 7-day latency baselines, and sustained load results were unverified.
- **Backups.** The 18:47 UTC legacy dump restored successfully through migration 046. The 19:20 UTC archive and the 19:36 UTC encrypted backup set both restored all 51 migrations. Encrypted set `backup-20261123T193653Z-KU3hgw` passed SHA-256 validation and restored the database and PostgreSQL roles in 7 seconds. The saved app and admin configuration decrypted successfully. Ledger balance and restricted admin role and grant checks passed. WAL archiving is off and full application recovery time remains unverified.

### Rebuild gate status

**2026-11-23 21:30 UTC — P0 decision: hold the existing release.** The read-only gate found one unresolved outgoing operation and zero payments in requesting or verifying state. PostgreSQL 17.11 used the expected production volume and all 51 migration checksums matched. The app, admin and finance containers matched the release and image IDs in the inventory above. Both origin readiness probes and the admin homepage passed. All ten public apex same-origin smoke checks passed. Host headroom at sampling was 5.6 GiB available RAM and 27 GiB available disk on two vCPUs with no swap.

The checkout was dirty at `d6f2666a2b3f81b30b4f87057d54d27e3856b7e1`. At 21:32 UTC a second read-only check found the same finance counts, verified all 51 migration checksums and passed the three origin probes. Direct Git access timed out. The authenticated GitHub commit lookup resolved remote main to the running release, `352f02e3e037fc2f7c6ef056d4963e5d8eea57d6`. Record terminal merchant evidence through the existing refund reconciliation procedure and rerun `bash deploy/production/check.sh --read-only` before advancing. The implementation spec requires off-host escrow, while the recorded operator authorization covers local storage only. The later operator decision in §7 accepts same-host storage for this release. The existing release continues to own traffic and workers. Private decision record: `.release/evidence/20261123T2130Z-gate/decision.txt`.

| Phase | Status |
|---|---|
| P0 discovery | Read-only checks passed with exactly one operator-approved test refund, zero other unresolved outgoing operations and zero payments in flight. The earlier NO-GO entries below are historical. |
| P1 backup and recovery | Same-server encrypted archive, decryption and isolated restore verified. Daily backup installed in the host user crontab. First scheduled execution, stale backup alerts, independent recovery and full application recovery remain pending. |
| P2 runtime topology | Candidate Compose profile, HTTP-only and worker-only modes, and finance-maintenance session lock implemented. Fixture config checks verified the port map, private networks, volumes and roles. Candidate containers have yet to be started for release acceptance. |
| P3 ingress | Proposed Nginx config passed isolated TLS/SNI, route isolation, read failover, write and callback no-retry, forwarded-header and private access log tests. Host ingress still uses the existing configuration. |
| P4 monitoring | Private LGTM and node-exporter definitions staged with stable instance and release metrics. Pinned Alloy, Prometheus, Loki and Tempo configuration checks and Prometheus rule tests passed. Exporter coverage, collector startup and end-to-end trace, log, incident and alert delivery are pending. |
| P5–P6 cutover, rollback and acceptance | Pending. No candidate release, rollback checkpoint, fault drill or load certification has been recorded. |
| P7 cleanup | No containers, images or volumes were removed. Retain existing resources through cutover and the rollback window. |

Use the read-only check to determine whether the finance gate clears before the worker handoff. Private observations are under `.release/evidence/20261123-single-host-p0/`.

A follow-up read-only check identified the outgoing operation as an existing refund linked to a paid original capture. It has a reconciliation scan record and lacks a stored vendor reference. Use the original refund reference to request terminal settlement evidence from the merchant dashboard or vendor support. Preserve the reservation while the outcome is unknown. The isolated tests passed for refund scan recovery, process death before and after vendor acceptance, and exactly-once release on a definitive decline. Run future refund, timeout and restart tests against the [isolated payment simulator](../vandar/local-and-release.md#local-simulator-on-your-device).

The candidate code expires queued refunds after 24 hours and returns their reservation through the ledger. Refunds already authorized for submission remain reserved and continue inquiry under their original reference. The candidate wallet labels overdue submissions as needing review. Both branches passed database-backed tests with simulated vendor behavior. The live refund and live release are unchanged.

### Operator decision and recovery checkpoint, 2026-11-23 21:37 UTC

The operator identified the existing 50,000-rial refund as a local test on their own account and authorized excluding it from promotion checks. The read-only preflight matches the SHA-256 digest of the original outgoing ID, refund kind, amount, submitting state and absent external ID. It reported one exact match and zero other unresolved operations. The reservation and journal were preserved. Vendor settlement and account ownership were operator attestations. Runtime inquiry behavior still applies to the row.

Fresh encrypted set `backup-20261123T213705Z-QIBlHa` passed the isolated restore drill. Database import took 7 seconds. All 51 migration checksums, the ledger and restricted admin role checks passed. The private report is `.release/evidence/20261123T2130Z-gate/new-restore.txt`. At 21:38 UTC the host cron daemon was active and the installed navid crontab entry was verified by readback. It runs the encrypted backup at 03:17 Asia/Tehran daily, appends output to private `.release/backups/daily.log` and sends a failure message to the host journal under `vaghty-backup`. The first scheduled run and external alert receipt are pending. The repository cron.d template is an alternative installation form. Install only one schedule.

### Target service inventory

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
| migrate / backup | Controlled one-shot commands | 0 normally | Private local backup destination | Private |
| minio | **Only if confirmed as live authoritative service** | TBD | Preserve ALL buckets/volumes | Private |

**Production hostname routing:**
- https://vaghty.com and eligible *.vaghty.com (only when existing DNS/TLS verified) -> Go API HTTP pool and embedded customer pages.
- https://api.vaghty.com/v1/* -> Go API pool; deny /v1/admin/*.
- https://admin.vaghty.com/ -> static admin pool; /v1/admin/* -> Go API pool; deny other /v1/*.
- https://www.vaghty.com -> redirect to apex.
- No public PostgreSQL, Redis, Docker, Alloy, Prometheus, Loki, Tempo, exporters, Grafana or Alertmanager port.

## 2. Everyday read-only checks

Run from `~/projects/barbers` with a Docker-authorized login. The current release has a read-only customer smoke command.
~~~bash
cd ~/projects/barbers
git rev-parse HEAD && git status --short
docker compose ls
docker compose -p vaghty-barbers -f compose.yaml -f compose.server.yaml ps app admin postgres redis finance-maintenance
docker ps --format 'table {{.Names}}\t{{.Image}}\t{{.Status}}\t{{.Ports}}'
docker stats --no-stream
free -h; df -hT; df -ih; uptime
systemctl is-active nginx docker
sudo nginx -t
curl -fSs --max-time 8 https://vaghty.com/v1/ready
curl -fSs --max-time 8 https://api.vaghty.com/v1/ready
curl -fSsI --max-time 8 https://admin.vaghty.com/
VAGHTY_SMOKE_IPV4=1 python3 scripts/smoke.py https://vaghty.com
bash deploy/production/check.sh --read-only
~~~
Once new Compose is installed, set COMPOSE_FILE=deploy/production/compose.yaml and use the exact verified project name from the deployment manifest:
~~~bash
docker compose -f deploy/production/compose.yaml ps
docker compose -f deploy/production/compose.yaml logs --since=15m --tail=200 api-a api-b worker
docker compose -f deploy/production/compose.yaml config --services
~~~
Never paste unredacted docker inspect, env, logs, DB URLs, private keys, webhook payloads or user information in tickets/chats. Check the service's **actual image revision labels**, not only the nominal tag. Use Grafana with SSH tunnel for deep diagnostics and admin.vaghty.com/monitoring/ for the audited, bounded super-admin-only overview.

The candidate Compose source uses the `candidate` profile for four stateless replicas. It reuses the existing external runtime network. The API command is `/app/server serve` with workers explicitly disabled. The `handoff` profile owns the private dedicated worker and guarded finance loop. The `stateful-recovery` profile declares the existing database and cache volumes for supervised recovery. Candidate startup uses the running database and cache. Validate the proposed Nginx configuration independently with `python3 deploy/production/nginx/verify-nginx.py`. The upstream renderer must see all four candidates ready before emitting the include for host installation.

**Status definitions:** READY means 2/2 API, 2/2 admin, 1/1 worker, 1/1 finance owner, DB schema/connection healthy and critical queues not stale. DEGRADED means e.g. Redis cache down, telemetry stale or 1/2 stateless replicas. UNAVAILABLE means critical HTTPS request/DB/finance state inconsistent. Logging/telemetry gaps must not be displayed as success.

## 3. Standard safe release

Only after implementation spec P0-P6 accepted and deploy/production scripts verified:
~~~bash
cd ~/projects/barbers
bash deploy/production/check.sh --read-only
bash deploy/production/backup.sh "$PWD/.release/backups"
bash deploy/production/restore-drill.sh "$VERIFIED_BACKUP_DIR"
bash deploy/production/release.sh <FULL_REVIEWED_COMMIT_SHA>
~~~
**Required automated release behavior:** acquire exclusive flock, verify clean/pinned app+admin builds from same commit, run tests; record current images/config/migration checksums, tested local backup, Nginx revert file; verify resource/DB pool budget, start new stateless replicas on candidate loopback ports without disturbing old stack, execute only additive migrations once, smoke correct Host+HTTPS+Origin, flip Nginx atomically and nginx -t/reload, fence old single worker/finance and start new single owners, run external probes and monitoring/security smoke, then commit release manifest. Report failure and restore routing/compatible previous binaries **without reversing schema**.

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

To update the active Nginx replica pool, run `sudo bash deploy/production/nginx/switch-pools.sh refresh` from the verified release checkout. The script checks all four upstreams, tests the new configuration, reloads Nginx and checks the hostnames over local HTTPS. It restores the previous pool configuration if the switch fails. Certbot/cloud TLS renewal must have an expiry alert and periodic verified dry-run (do not flood ACME).

## 6. Incident response and severity

| Priority | Trigger | Immediate response |
|---|---|---|
| SEV1 | All sites unavailable, DB corruption, financial double effect, exposed secret, full disk | Freeze deployments and finance retries; ensure out-of-band owner alerted; preserve evidence, restore verified compatible service path, isolate compromised credentials only with rotation plan; do not erase logs or restore stale DB onto live writes. |
| SEV2 | Single API down, rising 5xx, severe p95, failed backup, dead jobs, queue stall | Verify healthy alternative, record per-instance telemetry, roll back candidate or isolate failing stateless replica, inspect DB pool/locks and worker claims, reconcile delayed vendor states. |
| SEV3 | Redis cache degraded, tracing/logging partial, noncritical monitoring exporter missing | Keep app serving, annotate dashboard data freshness, repair collector/config privately; escalate if evidence delivery or disk retention becomes critical. |

**Important dashboards:** RED by route and replica, Nginx upstream failures and active requests, node CPU/memory/disk/inodes, PostgreSQL saturation and wait, Redis evictions, worker age/dead letters, money review count, SMS pending/undelivered, backup last success, TLS expiry, observability freshness and incident alert-delivery test.

Do not place arbitrary Docker or host shell actions in admin UI. Super-admin only sees redacted data and can acknowledge incidents with fresh MFA and audit. Direct operators use audited host commands.

## 7. Backup, recovery, data safety

The operator approved backup storage on this server only. After a verified cutover and rollback checkpoint, retain the **three latest verified encrypted local backup sets**. Keep existing archives until that checkpoint. The primary and backups share a failure domain, so loss of the host or disk can destroy both.

The operator accepted same-host storage for this release. The 21:41 UTC backup command produced `backup-20261123T214100Z-hAjVY6` and automatically restored it in isolation. Database import took six seconds. Restore evidence is under `.release/evidence/backup-drills/`. The production finance preflight passed again, and the disposable Nginx TLS/SNI, route isolation, no-retry and failover tests passed.

The daily backup command verifies the encrypted archive by restoration, records its manifest digest, and publishes a completion timestamp for node-exporter. The Prometheus rule for a missing or stale backup (30 hours) passed its firing and recovery fixture. Delivery to an owner remains unverified. After the verified cutover and rollback checkpoint, the operator records that checkpoint in the private file `.release/evidence/backup-retention-enabled`. Under the release lock the backup command then keeps the three newest encrypted sets with valid restore receipts, retiring older recognized archives. Missing receipts postpone removal. A checksum failure aborts rotation. Fixture tests exercised the checkpoint, corruption and three-set paths. Before the checkpoint all existing sets and legacy dumps stay available.

The following commands were exercised with a Docker-authorized login. Use the backup directory printed by the first command for subsequent drills.

~~~bash
cd ~/projects/barbers
bash deploy/production/backup.sh "$PWD/.release/backups"
bash deploy/production/restore-drill.sh .release/backups/backup-20261123T193653Z-KU3hgw
~~~

The backup command takes the release lock, checks the live PostgreSQL volume and admin secret mount, and encrypts the database dump, PostgreSQL roles, app environment and mounted admin secrets into separate files with GnuPG AES-256. It validates the database catalog, verifies the saved environment byte for byte, checks the admin archive entries and records SHA-256 checksums. Files are mode 0600 inside a mode-0700 backup directory.

The backup key is separate from the production keys and stored at `.release/recovery/backup.key` on this host. Preserve it when moving or rotating backup storage. The tested restore used this key to decrypt all four files. Protect older pre-encryption archives with their existing private permissions through the cutover and rollback checkpoint. The user cron schedule is installed. External alert delivery remains pending.

The restore drill uses PostgreSQL 17.11 in a network-disabled container with temporary storage and no application workers. Run the drill from a checkout that matches the archived migration ledger. It verifies migration checksums, the ledger and the restricted admin role. Compare the private table counts and media hash against the source evidence. Restore timing covers database import only. Daily snapshots alone allow loss of writes after the latest usable archive.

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
Local backup ID / last restored timestamp / measured database restore time / full recovery RPO and RTO:
External uptime observer/alerts tested:
Load test simulated users / completed RPS / p50/p95/p99 / errors:
Security/RLS/MFA proof:
Latest public and admin smoke:
Rollback tested? previous digests/command:
Old resources removed (names only):
Open blockers and incident escalation contact (private reference, not credentials):
~~~

**Implementation agent:** read [AI_AGENT_IMPLEMENTATION.md](AI_AGENT_IMPLEMENTATION.md), fully inventory current host, then implement all target files and fill this sheet with **observed evidence**, not guesses. This is a documented plan until real server cutover and final certification.
