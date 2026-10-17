# Barbers v1.0 production runbook

Planning baseline: `main` at `ef1de56`, inspected 2026-10-17. This document is an operator procedure and implementation contract. No deployment, real transaction, SMS send, backup, or recovery exercise was performed while writing it. Historical acceptance notes are not current production evidence.

Use [the v1.0 plan](README.md) to sequence implementation. This runbook distinguishes **EXISTS** (commands supported by the current checkout), **MANUAL SETUP** (host configuration an operator must supply), and **REQUIRED** (code/infrastructure that must be implemented and tested before its gate passes). A command containing a placeholder requires an actual recorded value; it is not an invitation to guess a hostname, credential, merchant contract, or backup destination.

## 1. Operating model and launch gates

Keep one Go application and static Next export, PostgreSQL as the source of truth, and disposable Redis. One owner and one scheduling resource per business remain the supported product model. PostgreSQL currently also stores media. Separate staging and production hosts, databases, encryption keys, vendor accounts where supported, DNS names, and backup destinations. Never run test SMS or mock payment mode on a public production host.

```mermaid
flowchart LR
    U[Browser / installed PWA] --> TLS[HTTPS proxy]
    TLS --> APP[Go API + static frontend + durable workers]
    APP --> PG[(Private PostgreSQL)]
    APP --> R[(Disposable Redis)]
    APP --> V[Approved SMS / payment vendors]
    PG --> B[Encrypted off-host backups + WAL archive]
    TLS --> O[Restricted logs / metrics / alerts]
    APP --> O
```

The backup/WAL and monitoring parts of this diagram are **REQUIRED**, not existing deployed services.

| Stage | Architecture | Entry/exit evidence |
|---|---|---|
| Staging | Separate Linux host; current Compose topology; real HTTPS; allowlisted testers | Production-mode login, proxy IP attribution, all smoke checks, vendor fixtures followed by controlled real acceptance, restore and rollback rehearsal |
| Controlled pilot | One host, one app container, persistent private PostgreSQL; protected backups and monitoring | All critical defects closed; named operator/support contact; tested recovery; 3–5 consenting businesses; honest feature switches |
| Public v1.0 | Single region; two app instances on separate failure domains behind health-aware proxy; managed/private PostgreSQL with tested failover and PITR, or equivalently operated PostgreSQL; private Redis | Implement OPS-07, measure capacity, rehearse app/DB failure and rollout, verify no duplicated jobs/payment/SMS effects; financial and privacy gates passed |
| Growth | Scale app instances from measured load; dedicated database capacity; move media to object storage when backup/IO growth requires it | Connection budget, SSE polling load, vendor quotas and restore time remain within limits; prove every migration and storage change before expanding traffic |

The current fixed Compose host port cannot run `--scale app=2`. A second API replica is a separate deployment task. A single host is a single failure domain; container restarts do not provide high availability. Do not promise a user capacity from CPU count alone.

Planning envelope pending founder confirmation: initially 100 active businesses and 10,000 customer accounts; the next capacity exercise models 1,000 businesses. Account counts are dataset dimensions, not simultaneous sessions or requests per second. Record the actual active-shop fraction, peak read/write rate, SSE population, media volume and vendor throughput in V1-35 before selecting hardware or claiming either milestone.

Canonical proposed service objectives are in the master README: 99.9% monthly application availability; API p95 at most 300 ms for ordinary reads and 700 ms for internal writes, excluding explicitly measured vendor waits; recovery point at most 5 minutes and service restoration within 60 minutes for the public money-enabled service. Pilot-only alternatives may accept 24-hour backup loss and 4-hour restoration explicitly; they are unsuitable as silent defaults for customer balances. Run the README baseline/soak/expansion/burst workloads with realistic data, active SSE, jobs, payment inquiries and image traffic. These are targets, not measured results or vendor guarantees. A single-host pilot is not broad public v1.0; any change to that release gate requires an explicit founder/operator decision.

## 2. Required implementation assets

These `OPS-*` identifiers are prerequisites local to this runbook; the main plan may group them into its delivery tasks. Completion requires the listed evidence, not just creating the file.

| ID | Required change | Evidence / stop condition |
|---|---|---|
| OPS-01 | Production Compose/config: explicit external DB/Redis configuration, separate runtime/migration/reporting roles, pool/request/stream pass-through, resource and log limits, read-only app filesystem where compatible, `no-new-privileges`, adequate stop grace, documented image pinning | Runtime role cannot change schema, bypass ledger/audit protections or read unrelated privileged data; migrations still succeed through their role; actual container settings match reviewed config |
| OPS-02 | Reproducible host/TLS configuration, restricted network, safe proxy logging, exact proxy trust, certificate renewal and public smoke | External 80/443 only for app; database/Redis unreachable publicly; real HTTPS/cookies/SSE/uploads work; spoofed forwarding headers fail; renewal dry run passes |
| OPS-03 | CI release artifact + registry + staged promotion: immutable digest, dependency/image scan and SBOM, integration gates, migration review, persistent release selection, deploy lock, candidate health and automatic or documented bounded rollback | Same digest promoted from staging; failed migration/readiness never marks success; restart cannot select stale `:local`; previous compatible image retained; rollback drill recorded |
| OPS-04 | Encrypted off-host backup scheduler with retention/alerts; PITR for public money use; isolated restore automation and evidence | Fresh independent copy, tested decryption and restore, matching key escrow, measured RPO/RTO; injected backup failure pages operator; a local dump alone fails this gate |
| OPS-05 | Operational metrics, private dashboard/alerts, privacy-filtered logs, external uptime/TLS checks, verified alert routing | Request route/status/duration without identifiers; DB pool/lock/IO, stream counts, worker ages, vendor outcomes, backup age and release ID visible; synthetic alert received |
| OPS-06 | Audited support and recovery tools: inspect/replay eligible dead jobs; review SMS ambiguity; separate campaign admission/sending from delivery reconciliation; report accepted-but-stale SMS; drain-safe shutdown | Disabled new campaigns still reconcile accepted/submitting recipients without resending; all operator mutations have actor/reason; no raw SQL money repair; crash/retry regression tests pass |
| OPS-07 | Measured capacity and two-instance deployment; health-aware balancing/draining, DB failover, consistent secrets and image, durable worker coordination, asset compatibility across releases | Load and failure report; no duplicate external effects; DB connection envelope fits; SSE fallback/reconnect proven; old HTML still finds its assets during rollout |
| OPS-08 | Data lifecycle and product analytics operations: scoped aggregate reporting, bounded retention cleanup, privacy export/deletion workflow, consent and attribution controls | No identity/KYC/session/OTP data reaches analytics; production data exports are authorized and audited; retention preserves ledger/audit obligations and idempotency recovery |

Canonical execution IDs from the v1.0 plan take precedence over these local groupings:

| Runbook prerequisite | Canonical tasks |
|---|---|
| OPS-01 | V1-06 readiness/configuration budgets; V1-07 runtime roles/secrets |
| OPS-02 | V1-07 TLS/runtime hardening; V1-26 authentication/security audit |
| OPS-03 | V1-09 immutable delivery/rollback/public build arguments |
| OPS-04 | V1-10 backup/PITR/restore; V1-27 privacy/key recovery |
| OPS-05 | V1-08 logs/metrics/alerts; V1-21 statement reconciliation |
| OPS-06 | V1-04 campaign admission/recovery; V1-05 worker locks/pools/drain; V1-22 audited operator CLI |
| OPS-07 | V1-35 load harness; V1-36 scale topology |
| OPS-08 | V1-27 retention/privacy; main plan's analytics/attribution tasks |
| External integrations and launch | V1-18 transactional outbox; V1-19 reminders; V1-20 optional push; V1-23 live vendor certification; V1-37 regression gates; V1-38 cohort rollout; V1-39 final sign-off |

Future command contracts should be implemented as small, reviewable artifacts. Suggested locations below are **REQUIRED, NOT PRESENT**; future agents must implement and test them, then replace this table with their actual usage and expected output. Do not run speculative commands for them now.

| Owner task | Planned artifact | Contract to implement |
|---|---|---|
| V1-07 | `compose.production.yaml`, `deploy/README.md` | Explicit stage/project/secret selection, remote TLS DB/Redis settings, runtime/maintenance roles, bounded resources and safe logs; no embedded credential values |
| V1-09 | Extend `scripts/release.sh`; release CI workflow | Target environment and approved digest; process lock; preflight compatibility/backup evidence; candidate health; bounded traffic switch; rollback; persistent release manifest |
| V1-10 | `scripts/backup-offsite.sh`, `scripts/restore-check.sh`, `deploy/systemd/` | Fail closed on upload/encryption errors, stable metadata/checksum, scheduler/alert integration; restore only into a newly named isolated destination; emit RPO/RTO evidence |
| V1-08 | `deploy/monitoring/`, private metrics configuration | Versioned dashboards/alerts and an alert test; metrics inaccessible from the public proxy; sensitive labels forbidden |
| V1-22 | Extend existing `/app/server` operator subcommands | Read-only inspection by default; explicit actor/reason for writes; no public admin credential; supported dead-job/SMS review workflows |
| V1-35/36 | `scripts/load/`, deployment topology manifests | Synthetic isolated tenant data and vendor stubs; no real sends; reproducible load/chaos report; connection/stream/worker budgets |

There is currently no `/metrics`, public admin dashboard, `jobs replay` CLI, `sms reconcile` CLI, backup scheduler, object-storage backup configuration, PITR setup, blue/green script, or release-registry workflow. OpenAPI extension notes mentioning admin operations do not mean those routes exist. Add exact new commands here only after implementation and verification.

## 3. Existing assets and their limits

| Asset | Current behavior | Operational limit |
|---|---|---|
| `Dockerfile` | Node24.22.0/Yarn4.18.0 static build, Go1.26.9 binary, digest-pinned Node/Go/Alpine inputs, non-root UID10001; unused npm/npx removed from the Yarn-only builder | Reviewed local V1-02 patch, no deployed-image proof yet; build has no database integration environment, Firebase public build arguments, registry/signing or SBOM promotion |
| `compose.yaml` | One loopback app port, persistent PostgreSQL 17 volume, Redis 7 with 64 MB eviction and no persistence | No HA, off-host backup, explicit resource limits/log rotation, separate DB roles, or managed-DB override |
| `scripts/release.sh IMAGE [--rollback]` | Requires local image; starts dependencies; migrates on release; waits for readiness; checks running image; writes `.release/current`/`previous` | Replaces one app; may interrupt requests; does not pull/build, acquire a deploy lock, restore old image automatically, check public HTTPS, or persist image in `.env` |
| `scripts/backup.sh DIRECTORY` | Custom PostgreSQL archive; validates archive list; atomic local file publication; includes DB-backed media | Archive-list validation is not a data restore; no encryption/off-host copy, scheduler, retention, PITR, or key escrow |
| `/v1/health` | HTTP 200, `{"status":"ok"}` if process answers | Does not test dependencies |
| `/v1/ready` | DB ping + expected migration checksums decide 200/503; Redis failure reports `cache:degraded` with status ready | Worker lifecycle fields report running/disabled/stopped; progress freshness still requires V1-08 monitoring |
| `money report` | Non-PII JSON reconciliation summary; nonzero on configured discrepancy/staleness conditions | No scheduler/alert integration; accepted SMS awaiting delivery is not included in `stale_sms`; no vendor bank-statement comparison |
| `.github/workflows/mvp.yml` | Go DB/race/vet, dev-script tests, web tests/build/typecheck/export, browser tests, Yarn audit | No image publish/deploy or Go/image vulnerability gate; historical advisory count must be refreshed |

The application emits `slog` text logs with request IDs, HTTP method/status/duration. It deliberately omits query/body/cookie/phone/IP values, but currently also omits normalized route names. Nginx defaults can still log full callback queries; configure proxy logs before real payment traffic.

## 4. Configuration and secret custody

Use a password manager or secret manager with operator access logging. Keep `/srv/barbers/.env` mode `0600` and its parent directory restricted. This path is a proposed host layout, not an existing installed path. Do not print `docker compose config`, environment dumps, or unrestricted `docker inspect` into support tickets; they can expose secrets. `docker compose config --quiet` validates without displaying the resolved configuration.

| Variable | Requirement / custody |
|---|---|
| `APP_ENV` | `production` for staging acceptance and production |
| `APP_ORIGIN` | Exact `https://hostname`, no slash/path/query; identical to the browser origin |
| `POSTGRES_PASSWORD` | Strong URL-safe secret; current Compose interpolates it into a URL; changing `.env` does not change an already initialized DB role password |
| `APP_IMAGE`, `PORT` | Reviewed unique image/digest; app host port defaults to loopback 8080 |
| `AUTH_KEY_B64` | Stable 32-byte base64 encryption/HMAC key; secure escrow separate from backups; loss breaks stored identity data |
| `FINANCE_KEY_B64` | Separate stable 32-byte base64 key; escrow separately; protects finance identity and stored rotating vendor credentials |
| `KAVENEGAR_API_KEY`, `KAVENEGAR_OTP_TEMPLATE` | Approved actual OTP account/template; spending limits and alerts owned by operator |
| `TRUSTED_PROXY_CIDR` | Only the actual trusted peer/address range as seen by Go; never a wildcard; verify after network changes |
| `PAYMENT_PROVIDER` | `none`; production refuses `mock` |
| `PAYMENTS_ENABLED`, `REFUNDS_ENABLED`, `PAYOUTS_ENABLED`, `KYC_ENABLED`, `CAMPAIGNS_ENABLED` | Start all at `0`; only `1` enables a switch; enable individually after signed acceptance |
| `VANDAR_API_KEY`, `VANDAR_ACCESS_TOKEN`, `VANDAR_REFRESH_TOKEN`, `VANDAR_BUSINESS` | Merchant-owned credentials; required when finance initializes, including when campaign sales enable it; preserve while obligations remain |
| `VANDAR_REFUND_AMOUNT_UNIT` | Explicitly vendor-confirmed `rial` or `toman`; do not infer from other endpoints |
| `KAVENEGAR_CAMPAIGN_SENDER` | Approved promotional sender, separate from OTP template; requires available vendor funds |
| `DATABASE_URL`, `REDIS_URL` | Hard-coded internal service URLs in current Compose; remote/TLS DB support needs OPS-01 config changes |
| `DB_POOL_MAX_CONNS`, `HTTP_MAX_REQUESTS`, `HTTP_MAX_STREAMS` | Compose passes them through; defaults 16/64/128. Work-capable pools require 2..128 connections; migration-only may use 1. HTTP 1..1024; SSE 1..2048. Include all replicas/operator pools; actual capacity remains a measured gate |

Generate keys only for a new empty environment, into protected files rather than terminal output:

```sh
umask 077
openssl rand -base64 32 > /secure/new-barbers-auth-key.b64
openssl rand -base64 32 > /secure/new-barbers-finance-key.b64
openssl rand -hex 32 > /secure/new-barbers-postgres-password.txt
```

`/secure` must already be a restricted operator-owned directory. Transfer values into the secret manager and protected environment using the operator's secure editor. Never run this as “rotation” for an existing database. Proper encryption-key rotation needs versioned key support and a rehearsed re-encryption migration; none exists now. Verify recovery access to both keys using two authorized custodians. Back up TLS/proxy configuration and the release manifest as well as the database; encrypted DB values do not make an unencrypted dump safe.

`NEXT_PUBLIC_*` values are compiled into the frontend. Current production defaults push to off; inbox/SSE still work. Firebase setup requires the server sender implementation, public build-variable wiring and a rebuild. Runtime environment changes alone do not enable it. Private Firebase service-account credentials must never become public build arguments.

## 5. Prepare staging and production hosts

**MANUAL SETUP**, on each selected dedicated Linux host:

1. Record hostname, region, provider account, operator SSH identity, support/on-call contact, budget, disk/CPU/RAM, DNS, backup destination and vendor outbound reachability. Start pilot sizing around 2–4 vCPU and 4–8 GB RAM only as a test hypothesis; record load results before increasing enrollment.
2. Patch the host; install Docker Engine with Compose v2 from the [official installation guide](https://docs.docker.com/engine/install/ubuntu/). Install Nginx, the approved ACME client, Python 3, OpenSSL and Git using the host's maintained packages. Use UTC host time with synchronization; the app's business dates remain `Asia/Tehran`.
3. Restrict SSH to operator/VPN addresses. Permit public 80/443 for HTTPS/ACME. PostgreSQL and Redis must have no host port publication. Check both provider firewall and actual listening ports; Docker port publishing requires explicit attention, rather than assuming a host firewall covers it.
4. Use a dedicated deployment user. Docker access is privileged host access; do not give it to marketing/reporting users. Restrict `/srv/barbers`, private backups, logs and secrets. Install log rotation and disk alerts under OPS-01/05 before leaving unattended services running.
5. Clone the approved repository into `/srv/barbers`, select the reviewed release commit, and create `.env` only if absent. Preserve an existing environment and its keys.

Provision `/srv/barbers` and `/var/backups/barbers/private` for that deployment user before the commands below; use mode `0750` for the checkout and `0700` for private backups. The unprivileged release/backup commands cannot create arbitrary directories under `/srv` or `/var/backups` on a fresh host.

```sh
git clone https://github.com/vaghty/barbers.git /srv/barbers
cd /srv/barbers
git fetch --tags origin
git status --short
git checkout --detach REVIEWED_COMMIT
umask 077
test -e .env || cp .env.example .env
chmod 600 .env
```

Set protected values with an editor/secret provisioning tool. Then check:

```sh
docker version
docker compose version
docker compose config --quiet
ss -lnt
df -h
timedatectl status
```

**Gate:** expected tool versions recorded, no unreviewed Git changes, no live/test credential mixing, exact origin populated, key escrow confirmed, public database/Redis ports absent. Production and staging must not share the current hard-coded Compose project on the same host. Separate hosts avoid both the project/volume collision and fixed app-port collision; same-host isolation requires explicit project, port and volume review.

## 6. Build and qualify the immutable candidate

**EXISTS**, on an approved build machine/CI, not by running development servers on production:

```sh
make install
docker compose -f compose.test.yaml up -d --wait
cd api
TEST_DATABASE_URL='postgres://barbers_test:local-test-only@127.0.0.1:15432/barbers_test?sslmode=disable' go test -p 1 -race -count=1 ./...
go vet ./...
cd ../web
yarn test
yarn build
yarn typecheck
yarn verify
yarn npm audit --all --recursive
PLAYWRIGHT_EXPORT=1 yarn playwright test --config playwright.existing.config.ts
cd ..
python3 scripts/test_dev.py
```

The database credentials above are the checked-in disposable test fixture. Confirm ports 15432/16379 belong to that fixture. Database test skips fail the acceptance gate. Export-only browser tests do not start an app; they verify browser behavior with fixtures, not real API integration. The full `yarn test:e2e` command starts a test server and must be run in CI or by the operator in an explicitly authorized test environment, respecting the workspace preference against automatic app startup. The CI full browser gate is still required before release.

After CI and review pass:

```sh
RELEASE_COMMIT=$(git rev-parse HEAD)
RELEASE_IMAGE="vaghty-barbers:v1.0.0-rc.1-${RELEASE_COMMIT}"
docker build --build-arg RELEASE_ID="$RELEASE_COMMIT" -t "$RELEASE_IMAGE" .
docker image inspect --format '{{.Id}}' "$RELEASE_IMAGE"
```

Record image ID, commit, migration files/checksums, configuration version, test links and scan results in release evidence. Docker-build `go test` has no `TEST_DATABASE_URL`, so image build success alone is insufficient.

**REQUIRED OPS-03:** build once in CI, publish to the chosen registry, record its digest, and promote that exact artifact. Registry host/namespace/login and deployment service credentials are not yet provisioned. `docker pull REGISTRY/IMAGE@sha256:APPROVED_DIGEST` is only usable after that provisioning. Do not rebuild “the same tag” separately for production. Pin and refresh base images through reviewed updates; never assume floating major tags preserve bytes.

## 7. First deployment and TLS

**EXISTS**, from `/srv/barbers` after the image is present locally and `.env` is ready:

```sh
export APP_IMAGE="$RELEASE_IMAGE"
bash scripts/release.sh "$RELEASE_IMAGE"
docker compose ps
curl --fail --silent --show-error http://127.0.0.1:8080/v1/ready
```

Use the actual configured host port if `PORT` differs. Expected release output includes `Healthy image: ...`; readiness returns `{"status":"ready"}`. The script's migration step is explicit, serialized with a PostgreSQL advisory lock, and checksums every embedded SQL file. Never modify applied SQL or normalize checksum rows to bypass a failure. Existing migration 012 has a pinned historical checksum; later changes belong in additive files.

**MANUAL SETUP** TLS bootstrap, before installing the supplied HTTPS template:

1. Point the selected DNS A/AAAA records to this host; verify IPv6 routing before publishing AAAA. Set `APP_HOST` to that exact public hostname and keep `.env` `APP_ORIGIN` identical.
2. Configure an HTTP-only Nginx server for that hostname serving `/.well-known/acme-challenge/` from `/var/www/certbot`. Do not load a TLS configuration referencing nonexistent certificates. Test and reload Nginx.
3. Obtain the certificate through the installed ACME client. For Certbot's webroot method:

The bootstrap configuration can be created with `sudoedit /etc/nginx/conf.d/barbers.conf`; substitute the literal real hostname for `HOSTNAME_HERE`:

```nginx
server {
    listen 80;
    server_name HOSTNAME_HERE;
    location ^~ /.well-known/acme-challenge/ { root /var/www/certbot; }
    location / { return 503; }
}
```

```sh
sudo install -d -m 755 /var/www/certbot
sudo nginx -t
sudo systemctl reload nginx
sudo certbot certonly --webroot -w /var/www/certbot -d "$APP_HOST"
```

4. Replace that bootstrap file with `web/deploy/nginx.host.conf`, replacing **every** `staging.example.test` with the selected hostname and adjusting the app port. Do not leave duplicate app server blocks enabled. The existing template preserves the ACME path, sets a 6 MB proxy body ceiling for the API's 5 MiB image limit, disables proxy buffering for SSE and overwrites forwarding headers.
5. Configure a safe access-log format in the Nginx `http` context. The snippet is **MANUAL SETUP**, not already in the template:

```nginx
log_format barbers_safe '$time_iso8601 method=$request_method status=$status '
    'request_id=$upstream_http_x_request_id seconds=$request_time '
    'upstream_seconds=$upstream_response_time';
```

Set `access_log /var/log/nginx/barbers-access.log barbers_safe;` in both app servers. This excludes URLs, callback tokens, IPs, referrers and user agents. Restrict error logs too; native proxy error lines can include request details, so scrub before forwarding them to external logging. Add safe normalized route labels through OPS-05 rather than logging arbitrary paths.
6. Test and activate:

```sh
sudo nginx -t
sudo systemctl reload nginx
sudo certbot renew --dry-run
python3 scripts/smoke.py "https://$APP_HOST"
curl --silent --show-error --head "https://$APP_HOST/v1/ready"
```

Configure/verify the actual renewal timer and a successful-renewal Nginx reload hook; do not assume issuing a certificate schedules renewal. Certbot documents [renewal tests and hooks](https://eff-certbot.readthedocs.io/en/stable/using.html#renewing-certificates). Follow the CA's [integration guidance](https://letsencrypt.org/docs/integration-guide/) as certificate policies evolve.

**Gate:** all 10 smoke checks pass, certificates are trusted on real Android/iPhone devices, `/v1/*` is `no-store`, HTTPS cookies authenticate both isolated realms, nonallowed origin mutations fail, missing routes remain 404, upload succeeds, SSE stays live and reconnects. Verify exact proxy peer trust and resistance to forged `X-Forwarded-For`; real OTP rate limits must not collapse all users into the proxy IP. Test eNamad and payment navigation under the deployed CSP. Add only verified integration origins; Firebase is not enabled by widening CSP alone. The supplied HSTS value is short; extend only after renewal and all relevant origins are proven.

## 8. Subsequent release, rollback and configuration changes

Before every release: review compatibility, ensure a recent recoverable backup, record current image and schema, confirm another release is not running, and choose a low-traffic window while the one-container deployment remains in use.

```sh
cd /srv/barbers
cat .release/current
bash scripts/backup.sh /var/backups/barbers/private
export APP_IMAGE="$RELEASE_IMAGE"
bash scripts/release.sh "$RELEASE_IMAGE"
python3 scripts/smoke.py "https://$APP_HOST"
docker compose exec -T app /app/server money report
docker compose logs --since 10m --tail 200 app
```

The image must already exist locally. A nonzero money report needs investigation; compare with recorded pre-existing pending vendor obligations, not an automatic assumption of deployment corruption. Verify an authenticated business workflow and controlled booking after public smoke, then observe alerts/latency/worker age for at least 30 minutes. Do not call public smoke a payment or SMS acceptance test.

After success, persist the exact image reference in the protected deployment environment so a later `docker compose up` cannot fall back to `vaghty-barbers:local`. `.release/current` is metadata, not a Compose input. Until OPS-03 fixes this, export the reviewed image explicitly for every one-off `docker compose run` or `up` command and maintain `.env` consistently. `docker compose restart app` does **not** reload environment variables; a validated configuration change requires recreation.

For rollback, select the known compatible prior image explicitly:

```sh
PREVIOUS_IMAGE=$(cat .release/previous)
docker image inspect --format '{{.Id}}' "$PREVIOUS_IMAGE"
export APP_IMAGE="$PREVIOUS_IMAGE"
bash scripts/release.sh "$PREVIOUS_IMAGE" --rollback
python3 scripts/smoke.py "https://$APP_HOST"
docker compose exec -T app /app/server money report
```

Stop if the image is missing or schema compatibility was not proven. Rollback skips migration; it does not reverse data. A readiness failure leaves the candidate deployment needing operator action and `.release/current` may still describe the older successful release. Inspect the running image instead of assuming metadata equals reality. Do not restore a database just to roll back code: that can erase acknowledged bookings or money. Preserve vendor references, reconcile ambiguous operations and use a forward repair if schema/data cannot safely go backward. Keep old static assets reachable during rolling releases; a new static export alone can break tabs holding old chunk URLs (OPS-07).

## 9. Backups, isolated restore and disaster recovery

**EXISTS**, local consistent database dump:

```sh
bash scripts/backup.sh /var/backups/barbers/private
```

Expected: `Local database archive verified: /.../barbers-...dump`. The output path is not proof of off-host durability. The archive contains client names, financial metadata, media and other private records. Encrypt before upload; maintain backup keys in independently recoverable custody. The script's final reminder mentions only `AUTH_KEY_B64`; operators must escrow **both** auth and finance keys.

**REQUIRED OPS-04:** implement a timer that runs this script, encrypts and copies its exact resulting archive to a restricted independent destination, verifies the remote object/checksum, and records completion time only after success. Proposed retention: 7 daily + 4 weekly + 3 monthly logical copies, adjusted to approved data-retention policy and budget; immutable storage where available. Alert on failed jobs immediately and overdue success after the promised interval. Do not delete old valid copies merely because a new local file exists. Add daily base backups plus continuous WAL archiving or equivalent managed PITR before money-enabled public launch.

A logical `pg_dump` cannot be combined with WAL replay for PITR; continuous recovery requires a base backup and complete WAL chain. Rehearse the chosen system rather than inventing vendor-neutral recovery commands. See [PostgreSQL 17 PITR](https://www.postgresql.org/docs/17/continuous-archiving.html) and [pg_dump behavior](https://www.postgresql.org/docs/17/app-pgdump.html).

**MANUAL SETUP**, safe logical-restore drill on a dedicated recovery machine:

1. Retrieve and decrypt an off-host copy into a mode-0600 file; record backup timestamp, checksum, matching release and escrow references. Do not use production DB connection configuration.
2. Create a protected restore environment file containing `POSTGRES_USER=restore_operator`, `POSTGRES_DB=barbers_restore`, and a fresh random `POSTGRES_PASSWORD`. Name the file `/secure/barbers-restore.env`; never paste its contents into incident chat.
3. Choose unused container/volume names and a trusted PostgreSQL 17 image matching the production major version. The following starts **only an isolated recovery database**, with no host ports or external network:

```sh
RESTORE_CONTAINER=barbers-restore-20261017
RESTORE_VOLUME=barbers-restore-20261017
ARCHIVE_PATH=/secure/restored-offhost-archive.dump
docker volume create "$RESTORE_VOLUME"
docker run -d --name "$RESTORE_CONTAINER" --network none \
  --env-file /secure/barbers-restore.env \
  -v "$RESTORE_VOLUME:/var/lib/postgresql/data" postgres:17-alpine
docker exec "$RESTORE_CONTAINER" pg_isready -U restore_operator -d barbers_restore
docker exec -i "$RESTORE_CONTAINER" pg_restore --exit-on-error \
  --single-transaction --no-owner --no-acl \
  -U restore_operator -d barbers_restore < "$ARCHIVE_PATH"
docker exec "$RESTORE_CONTAINER" psql -X -v ON_ERROR_STOP=1 \
  -U restore_operator -d barbers_restore \
  -c 'SELECT name,checksum FROM schema_migrations ORDER BY name;'
docker exec "$RESTORE_CONTAINER" psql -X -v ON_ERROR_STOP=1 \
  -U restore_operator -d barbers_restore \
  -c 'SELECT count(*) AS businesses FROM businesses; SELECT count(*) AS appointments FROM appointments; SELECT COALESCE(sum(balance),0) AS journal_sum_rial FROM money_accounts;'
```

Wait for `pg_isready` success before restoring. `docker volume create` accepts an already existing volume, so confirm the chosen name is absent before starting; this procedure requires an empty destination. If any step fails, preserve the isolated destination and diagnose; do not retry by wiping a production resource. Archive integrity means restore succeeds and schema/checksums, counts, journal invariants, sample authorized decryption and media retrieval match the snapshot expectations. The planning baseline had 16 migration records; migration 017 adds the campaign submission timestamp. Use the exact release manifest count as later versions add migrations.

The application binary can run a report without starting workers. On the recovery machine, create a second protected file with **only** `DATABASE_URL` pointing at the isolated database on `127.0.0.1:5432`, using that restore user's credentials. Then:

```sh
docker run --rm --network "container:$RESTORE_CONTAINER" \
  --env-file /secure/barbers-restore-report.env \
  "$RELEASE_IMAGE" /app/server money report
```

`money report` needs no vendor credentials and performs no remote sends. Stale pending operations can be expected in an old snapshot; journal sum must be zero and balances consistent. Do not start the full restored application with production vendor credentials: workers could contact vendors or process obligations twice. OPS-04 must supply an isolated, outbound-blocked verification mode for decrypt/media tests. Destroy only the documented drill resources after sign-off; never use `docker compose down -v` on production.

For an actual loss/corruption incident: stop admission of new writes, preserve original disks/logs, choose an agreed recovery timestamp, restore into new infrastructure, verify keys/schema/journals and external-operation references, reconcile all vendor events after that timestamp, then switch traffic under incident command. A database restore cannot undo a bank transfer or SMS already accepted upstream. Reconcile before enabling workers; advance recovery evidence and notify affected users where required by the applicable policy. Record measured loss window and total restoration time.

## 10. Daily operational commands and alerts

**EXISTS**, run from the production deployment directory by an authorized operator:

```sh
docker compose ps
docker compose logs --since 15m --tail 200 app
docker compose logs --since 15m --tail 100 postgres
docker stats --no-stream
df -h
curl --fail --silent --show-error "https://$APP_HOST/v1/ready"
docker compose exec -T app /app/server money report
docker compose exec -T postgres psql -X -v ON_ERROR_STOP=1 -U vaghty -d vaghty \
  -c "BEGIN READ ONLY; SELECT pg_size_pretty(pg_database_size(current_database())) AS database_size; SELECT state,count(*) FROM pg_stat_activity WHERE datname=current_database() GROUP BY state; SELECT state,count(*),min(available_at) AS oldest_due FROM jobs GROUP BY state; COMMIT;"
```

These SQL commands use the current deployment role. OPS-01 must replace routine reporting with a scoped read-only role; do not share this superuser credential with marketing. Check backup/remote-copy age and the last restore drill through the implemented OPS-04 monitor; no current command does that automatically.

| Signal | Proposed alert | First response |
|---|---|---|
| Public readiness | 3 consecutive failures at 30-second interval | Compare public vs loopback health/ready; inspect proxy, DB and Redis; escalate if sustained |
| API errors | 5xx >1% for 5 min with a minimum 100 requests; separately watch low-traffic critical failures | Correlate request ID/release; distinguish vendor and DB issues; pause rollout |
| Latency/capacity | SLO breach 10 min; sustained CPU/memory/pool >70% | Check slow queries/locks/SSE polling and demand; reduce admitted work before blindly raising limits |
| Disk | >75% warning, >85% urgent or projected exhaustion within 24 h | Check logs/backups/media/WAL; extend disk; never manually delete PostgreSQL/WAL files |
| DB connections | >70% allowed allocation; blocked transactions or pool waits increasing | Check worker lock-held connections, slow queries and replica budgets |
| Backup/PITR | Job failed, latest durable copy/WAL age outside RPO, restore drill overdue | Repair copy/archive path; verify actual remote recovery; pause high-risk release |
| TLS | Renewal failure or certificate expires within 14 days | Repair ACME/DNS/routing; retry renewal test; page owner |
| Dead jobs | Any `state='dead'`; overdue queued work beyond established handler latency | Inspect kind/age and affected bookings; audited replay only after OPS-06 exists |
| Money | Nonzero report, balance mismatch, nonzero journal sum, review state | Restrict new financial work, preserve evidence, reconcile original operation; never edit balances |
| SMS | Queued/submitting/review >30 min; accepted delivery stale beyond vendor SLA; unexplained credit changes | Check upstream balance/sender and original recipient IDs; do not send replacement campaign blindly |
| Credentials/vendor | `credentials_attention>0`, expiring secrets, vendor outage/quota | Preserve keys, renew through audited flow, keep unresolved operation references |

Calibrate thresholds against production traffic; these starting values are not existing alerts. Add availability and finance alerts independently so a healthy HTTP server cannot hide broken settlements. Assign primary and backup responders and test alert delivery before launch.

PostgreSQL session advisory locks are used across external calls. Do not put the app behind a transaction-mode pooler without redesigning/testing those locks. Connection planning must include all app replicas, lock-held worker connections, migrations, monitoring and emergency access; reserve headroom below DB `max_connections`. SSE currently polls DB every 3 seconds per stream and has a six-stream per-provider per-process cap; 128 streams is the default global per-process ceiling. Measure active streams and DB work before changing either.

## 11. Money operations and credential recovery

The executable in the image is `/app/server`. The following commands exist and require the current compatible schema:

```sh
docker compose exec -T app /app/server money report
docker compose exec -T app /app/server money reconcile payment PAYMENT_ID OPERATOR_ID 'Incident reference and reason for inquiry'
docker compose exec -T app /app/server money reconcile outgoing OUTGOING_ID OPERATOR_ID 'Incident reference and reason for inquiry'
docker compose exec -T app /app/server money reconcile kyc PROVIDER_ID OPERATOR_ID 'Incident reference and reason for inquiry'
```

Replace IDs with existing reported resources. Reconcile records an audit entry and processes that existing operation, potentially contacting the vendor; it is not a read-only command and may advance money movement. Use an authenticated individual operator ID and a meaningful reason (8–500 characters). No arbitrary credit/debit, bank-detail disclosure, refund fabrication or raw SQL repair is supported.

Expected report fields: `journal_sum_rial=0`, `balance_mismatches=0`, `credentials_attention=0`; no unexplained `stale_payments`, `stale_outgoing`, `review_outgoing`, or `stale_sms`. The report treats pending payments older than 30 minutes and outgoing work older than 24 hours as attention conditions. Inspect legitimate bank delays against the agreed merchant SLA; never “clear” an alert by rewriting state. Amounts are integer Rial; UI inputs generally show Toman (1 Toman = 10 Rial). Match denomination and merchant fees on the vendor statement. Gross gateway collections, wallet liability, provider earnings and actual company revenue are different quantities.

The current `operations` array is capped at 100 and is not an exhaustive list of obligations; summary counts cover the corresponding full queries. The journal check can become expensive as transfers grow, and operator mode has no configured statement timeout. V1-21/35 must bound and measure report execution before scheduling frequent checks; report timeouts themselves must alert rather than being treated as a clean ledger. The current CLI trusts its operator-label argument after host access; that string alone is not authentication. V1-22 must bind identity to an authenticated operator and authorize each command class.

Daily finance close: run report; compare collections/refunds/payouts against upstream statements and unique external references; investigate fees/partial returns; record explained pending items; verify merchant and SMS funds. Before any positive-prepayment public launch, complete controlled collection, late callback, duplicate callback, partial original-source refund, KYC/IBAN mismatch, withdrawal, partial payout and uncertain-response recovery. Keep evidence restricted; no names, phone numbers, bank identifiers or tokens in general release notes.

For a vendor outage, set new-operation switches to `0` through protected configuration and recreate the app with the same image. Keep API credentials and both encryption keys available for existing money obligations. Code supports continuing financial reconciliation while admission switches are off. Do not assume that disabling sales refunds or cancels existing commitments.

**Financial emergency-stop gap:** current admission flags do not prevent an already-created outgoing operation from being submitted by a worker. On a suspected custody mismatch, these flags are not a full transfer freeze. V1-05/22 must add a separate audited submission freeze that stops not-yet-submitted outgoing work while permitting inquiry of accepted/unknown operations, with a tested atomic cutoff. Until it exists, the incident commander must fence the affected worker/app and coordinate investigation; stopping the app also affects availability and automatic recovery. Do not invent a freeze CLI or assume already accepted bank transfers can be cancelled. Record and reconcile all in-flight references before resuming.

Vendor access/refresh tokens are rotated and stored encrypted in PostgreSQL. The current documented merchant contract is five-day access and ten-day refresh lifetimes; verify the actual account contract during acceptance. If rotation becomes uncertain, the app blocks further business API use. Obtain a fresh pair from the approved merchant workflow, securely update the deployment environment, and re-seed using a one-off operator process with that new environment:

```sh
export APP_IMAGE="$RELEASE_IMAGE"
docker compose run --rm --no-deps app /app/server money credentials-reset \
  OPERATOR_ID 'Incident reference: replace uncertain vendor credential pair'
docker compose up -d --no-build --wait --wait-timeout 90 app
docker compose exec -T app /app/server money report
```

Updating `.env` then using `exec` in the old container would still read old environment values. The one-off `run` above reads the updated protected config without starting the HTTP server or workers; recreate the long-running app afterward. Preserve the same current image; the script does not select it for you. Reconcile blocked operations with original IDs after credentials recover. Never regenerate `FINANCE_KEY_B64` to fix a token error.

## 12. Campaign operation, user support and marketing measurement

Campaign operations occur in `/provider/campaigns/` under the owning provider. Complete approved promotional sender, credit-purchase, opt-in, delivery, rejection and unsubscribe acceptance before enabling `CAMPAIGNS_ENABLED=1`. Current limits are 500 selected existing clients, 1,000 message-body characters, and 1,000 Toman per segment per recipient; the final business name/footer/unsubscribe link affects segmentation. Check the displayed exact final message/cost before sending.

1. Record how each recipient consented; existing CRM clients are not implicitly opted in. Never override unsubscribe.
2. Purchase a bounded credit amount, verify payment truth and available upstream vendor credit.
3. Create a draft, select eligible recipients, inspect final preview and segment count, then explicitly send once.
4. Track accepted and delivered separately. Accepted-but-undelivered messages remain charged under current policy; rejected-before-acceptance messages restore credits.
5. For uncertainty, keep the original campaign/recipient IDs and vendor IDs. Lookup proceeds with the original local ID; after eleven hours from durable first submission without an external ID, the code moves the recipient to review (migration017 conservatively backfills older work). There is no safe current public/manual retry command for those review recipients.

**Campaign admission and recovery:** the reviewed V1-04 patch makes
`CAMPAIGNS_ENABLED=0` pause queued new sends and block new drafts/credit purchase,
while retaining a configured sender/API credential for submitting/accepted status
inquiry. Do not remove those credentials while obligations remain. Queued
recipients keep reserved credits; inspect accepted, submitting and review states.
The money report now includes accepted-but-stale SMS. Recovery uses original
local/vendor identifiers; it never blindly resends uncertain messages. Local
PostgreSQL/browser evidence is in [V1-04](evidence/V1-04.md); actual handset/vendor
certification remains pending. Disabled admission is not cancellation of existing
obligations.

Marketing staff must not receive production shell, raw database or finance-console access. Supply a scoped aggregate dashboard/export after OPS-08. Existing `profile_views` counts deduplicated anonymous visitor keys by business/day; it does not establish cross-device people, attribution, unique monthly reach or campaign conversion. Existing tables can support narrowly named operational aggregates, for example:

```sh
docker compose exec -T postgres psql -X -v ON_ERROR_STOP=1 -U vaghty -d vaghty \
  -c "BEGIN READ ONLY; SELECT count(*) AS registered_providers FROM providers; SELECT count(*) FILTER (WHERE published) AS published_businesses FROM businesses; SELECT status,count(*) FROM appointments WHERE created_at>=clock_timestamp()-interval '7 days' GROUP BY status; SELECT day,count(*) AS deduplicated_business_daily_views FROM profile_views WHERE day>=(clock_timestamp() AT TIME ZONE 'Asia/Tehran')::date-6 GROUP BY day ORDER BY day; COMMIT;"
```

This is an operator-owned diagnostic, not a marketing reporting product. Appointment counts use creation time and current status, so they are not completed-service revenue or a historical funnel. No UTM attribution, consent-aware analytics pipeline, identity-safe campaign conversion dashboard, or defined activation/retention cohorts is currently established. Implement bounded server-validated events, opaque IDs, bot/test exclusion, Tehran reporting boundaries and metric definitions before spending against conversion reports. Track signup → published profile → first completed appointment and weekly active businesses; distinguish wallet/PSP volume from SMS-credit sales and recognized revenue. Never send phone/name/KYC/IBAN, OTP, session/CSRF, callback or unsubscribe tokens to analytics; avoid replay tools on authenticated/finance pages.

Support intake needs incident time, realm, request ID, safe resource IDs, browser/app version and a description. Do not ask for OTPs, full card/bank identifiers, cookies or screenshots containing private client lists. No user impersonation tool exists. Data export/deletion and retention need audited workflows under OPS-08; do not execute ad-hoc cascading deletes or remove immutable journals/audits. Treat backup retention and deletion handling as explicit product/policy decisions, not a promise of immediate erasure from every historical backup.

## 13. Incident checklist

| Incident | Immediate safe action | Recovery / proof |
|---|---|---|
| New release breaks UI/API | Stop rollout, capture request IDs and image/schema versions | Compatible image rollback or forward repair; public and authenticated smoke, no lost acknowledged writes |
| DB unavailable | Stop risky admissions; inspect DB health/volume/network and provider outage | Recover service/fail over through tested procedure; reconcile durable jobs and vendor operations |
| Redis unavailable | Confirm DB remains healthy; readiness stays available and reports cache degraded; bounded database fallback remains subject to HTTP admission limits | Restore cache service; no persistence restore required; verify fresh auth/private reads and load rebound |
| Disk filling | Reduce optional workload; inspect rotated logs/backup/media/WAL growth | Add storage or remove only classified disposable data; retain DB/WAL and verified backups |
| Money mismatch or duplicate concern | Disable new affected finance flows; preserve all IDs/evidence | Vendor inquiry and audited reconciliation; no raw balance updates; finance owner signs off |
| SMS runaway/uncertain send | Disable campaign admission flag, retain recovery credentials and record pending queue | Confirm actual vendor acceptances before any resume; do not create duplicate campaign |
| Suspected key/token exposure | Restrict affected ingress/operator access, preserve audit trail | Revoke vendor/operator credentials using tested procedure; preserve ability to decrypt existing data; encryption-key rotation requires migration |
| Host loss | Fence old host to prevent concurrent writes/sends | Restore new infrastructure with keys and latest recovery point; reconcile external effects before reopening |

Record UTC timeline, impact, incident owner, current mitigations, next update time and authoritative operation IDs. Public/support messaging must state observed impact without promising uncertain refunds or delivery. After recovery, retain a short incident review with root cause, prevention task and regression evidence. At least monthly, rehearse an alert and restore; before each significant release, rehearse rollback on staging. Before scale changes, rehearse app termination, worker interruption, DB outage, credential expiry and lost upstream responses.

## 14. Production sign-off packet

Release only when the packet contains:

- Commit/image digest, configuration version, migration manifest, actual CI run and vulnerability disposition.
- DNS/TLS/renewal and same-origin smoke evidence; real OTP and both realm/session tests.
- Approved enabled features, live vendor acceptance evidence and financial report/statement reconciliation.
- Restore/PITR evidence with measured RPO/RTO and separately recoverable auth/finance keys.
- Named on-call/support/finance owners, routed alert test, log privacy check and retention/export/deletion policy.
- Real Android and installed iPhone/PWA acceptance; slow/offline/reconnect, duplicate-submit, timezone, media and accessibility checks.
- Load/capacity report and rollback/failure rehearsal matching the actual topology; known limits disclosed in product copy.

Docker's [production Compose guidance](https://docs.docker.com/compose/how-tos/production/) supports environment-specific configuration, but does not make a single server HA. Its [logging guidance](https://docs.docker.com/engine/logging/configure/) explicitly calls out the unrotated `json-file` default. Verify actual limits with the [Compose service reference](https://docs.docker.com/reference/compose-file/services/) and observed container settings. Complete these operational gates before calling this checkout production-ready.
