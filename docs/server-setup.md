# Vaghty server deployment

Host: Ubuntu 24.04, 2 vCPUs, 8 GiB RAM. Repository: `/home/navid/projects/barbers`.
The production deployment uses `compose.yaml` plus `compose.server.yaml`.
Host Nginx handles HTTPS; application services run in Docker.

```text
Internet :443 -> Nginx
  vaghty.com         -> Go + static frontend (127.0.0.1:8080)
  www.vaghty.com     -> redirect to vaghty.com
  api.vaghty.com/v1/ -> same Go process
  admin.vaghty.com   -> static admin (127.0.0.1:8081)
  admin /v1/admin/   -> Go, independent staff authentication and scoped permissions
Go -> private PostgreSQL (durable data) + private Redis (disposable cache)
```

The browser application uses same-origin `/v1/` requests; no cross-domain
cookies/CORS arrangement is required. The dedicated API hostname exposes only
API routes; its `/` returns 404 intentionally. Main-domain admin routes are denied.

## Operate

Run as a Docker-authorized user; in an old session use `sg docker` to refresh
existing Docker group membership, or reconnect SSH.

```sh
export COMPOSE_FILE=compose.yaml:compose.server.yaml
docker compose ps
docker compose logs --tail 100 -f app admin
bash scripts/deploy-server.sh <immutable-app-image> [immutable-admin-image]
```

The deployment script archives PostgreSQL, runs explicit checksummed migrations,
starts the app, waits for readiness, and verifies all four HTTPS names. It persists
the successful image in `.env` and `.release/current`. Frontend and API ship in
one image. An optional admin image is promoted and rolled back with the app; its accepted tag is persisted as ADMIN_IMAGE. For a schema change requiring a compatible fallback binary, set ROLLBACK_APP_IMAGE to the verified compatible image before deployment. Never change an applied migration or use `down -v` against production.

Builds use `--build-arg REGISTRY_PREFIX=focker.ir/` and preserve the repository's
pinned image digests. The admin build requires the repository root as its context:
`docker build -f admin/Dockerfile --build-arg REGISTRY_PREFIX=focker.ir/ -t <admin-image> .`.
The main build includes unit tests, static export/contract/performance checks,
Go tests and vet. DB-dependent tests require a separate test database and are
not established by a default image build.

The Go runtime caps ordinary requests at 64, streams at 128, and its PostgreSQL
pool at 16. Runtime/migration keys stay stable. Resource limits and rotated local
Docker logs are in `compose.server.yaml`. This is a single-host pilot topology,
not high availability or evidence of a particular production traffic capacity.

## TLS and configuration

All four names point to 185.141.107.40. Certificates are managed by Certbot.
`deploy/setup-https.sh` installs Nginx configuration and renewal hooks. This host's
IPv6 egress to ACME times out; `/usr/local/sbin/vaghty-certbot` forces IPv4 only
for certificate commands. The certbot systemd service override applies it on
renewals too. No global IPv6 setting is changed.

`.env` is private (0600), ignored by Git and excluded from image contexts. Never
print it. Auth and finance encryption keys were preserved from the operator's
provided configuration; production database credentials are independent.
Kavenegar OTP is configured. No automated verification sends real SMS.
Vandar payments and original-source refunds are enabled. Payouts, KYC and campaigns remain off. Live card capture/refund acceptance is tracked in [payment activation evidence](vandar/production-activation-2026-11-07.md).
Local development admin bootstrap credentials were not promoted.

## Remaining boundaries

Production admin login is enabled as of 14 November 2026. Migration 045 supplies
source-table FORCE RLS, and a dedicated non-owning staff database role, private
key and private one-time enrollment configuration are mounted read-only. Public
network access is explicit; exact host/origin, CSRF, bounded password attempts,
audit and mandatory authenticator verification remain enforced. First password
login supports authenticator enrollment. Marketing agents have their own scoped
dashboard. See [activation evidence](admin-production-2026-11-14.md).

Backups under `.release/backups` are local archives, not off-host recovery or PITR.
Back up both encryption keys separately. External backup destination and restore
proof remain outstanding. Monitoring files are prepared in `compose.monitoring.yaml`
and `deploy/monitoring`; that stack is paused while app deployment is prioritized.
Do not describe it or full production load/soak testing as complete.

Public read-only smoke verification:

```sh
python3 scripts/smoke.py https://vaghty.com
curl --fail https://api.vaghty.com/v1/ready
```

Private build/release logs live under `.release/`.

## Live release — 2026-11-07

Running image: `vaghty-barbers:server-20261107-6`; admin image:
`vaghty-admin:cc72208`. All four domains verify with TLS 1.3 and a publicly
trusted certificate expiring 2027-02-05. Public same-origin smoke checks passed.
The final app image passed frontend unit/build/contract/per-route budgets and
Go test/vet gates; admin unit/lint/build/TypeScript passed. A read-only HTTPS
smoke of 100 requests at concurrency 20 returned no unexpected results.
This is not a sustained load, write-concurrency, handset or vendor acceptance.
Private evidence: `.release/verified-release.log`, `.release/build-app.log`,
`.release/build-admin.log`, `.release/concurrency-smoke.json`.

## Payment operations

The production merchant rejected gateway amounts below17,000 Rial.
`PAYMENT_MIN_AMOUNT_RIAL=17000` is enforced and exposed to wallet/booking UI by
the payment-minimum release. The generic default remains1,000 Rial for other
merchant/test configurations. Never infer a merchant limit from generic docs.

`finance-maintenance` runs the same app image with a two-connection DB pool.
Every15minutes it reads one merchant statement page and uses the existing
locked/encrypted credential path; eligible credentials renew before expiry.
Fresh seed tokens are private `.env` values, while the current rotated pair is
encrypted in PostgreSQL and must survive backup/restore with the finance key.
Never overwrite a healthy rotated pair from a stale environment file.

Useful operator checks (no token values or card data):

```sh
docker compose exec -T app /app/server money preflight
docker compose exec -T app /app/server money report
docker compose logs --tail 20 finance-maintenance
```

Earlier1,000-Toman test intents with no confirmed gateway token remain in review;
they were not retried, credited, or refunded. Live acceptance still requires a
cardholder-completed checkout and original-source refund receipt.

## Live release — 2026-11-14

App/finance-maintenance: `vaghty-barbers:admin-69225a4`; admin:
`vaghty-admin:admin-69225a4`. Public HTTPS acceptance and initial owner password
challenge passed. Source/activation commit 69225a4 and release-probe correction
3ebf38c are on main. Host nginx retains the existing explicit domain routes;
`../deploy/Caddyfile` is not the active TLS proxy. The certificate covers the four
existing names only; wildcard business-host HTTPS still needs DNS validation
and wildcard certificate deployment before tenant routing is enabled.
