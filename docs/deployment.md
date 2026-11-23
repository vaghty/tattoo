# Phase 1 staging and local verification

One image serves Next static output and Go APIs. Postgres and Redis remain
private. Host Nginx terminates HTTPS and proxies to loopback port 8080. The
checked-in Nginx file is a template, not an installed certificate.

## Local dependencies and tests

```sh
docker compose -f compose.test.yaml up -d --wait
cd api
TEST_DATABASE_URL='postgres://barbers_test:local-test-only@127.0.0.1:15432/barbers_test?sslmode=disable' go test ./... -count=1
go vet ./...
cd ../web
yarn test
yarn typecheck
yarn build
yarn verify
```

The test database is disposable tmpfs on port 15432; Redis is on 16379. It has no
production credentials, customer data or persistent volume. Integration tests
skip explicitly when `TEST_DATABASE_URL` is absent; a skipped run is not evidence
of database acceptance. The module minimum is Go 1.24.0. Frontend dependencies
are locked with Yarn 4.18.0. Webpack avoids a demonstrated Turbopack CSS compiler
socket failure in this execution environment.

## Build and release

1. Copy `.env.example` to `.env`; set a random URL-safe `POSTGRES_PASSWORD`.
   The operator owns this file (mode 0600). Never commit or print it.
2. Build a uniquely tagged image:

   ```sh
   docker build --build-arg RELEASE_ID=staging-001 -t vaghty-barbers:staging-001 .
   bash scripts/release.sh vaghty-barbers:staging-001
   ```

3. The release script starts dependencies, applies embedded/checksummed SQL under
   a migration lock, starts the image, waits for schema/DB/Redis readiness and
   verifies the container uses the requested image. Failure returns nonzero;
   do not promote it. It never migrates implicitly on an HTTP request.
4. Configure `web/deploy/nginx.host.conf` with the actual staging hostname,
   publicly trusted certificate and app port. Run `nginx -t` before reloading.
   Verify DNS, renewal and HTTPS on real devices. This needs the hostname/host
   configuration requested from the owner; localhost HTTP does not pass it.
5. Check `/`, `/v1/health`, `/v1/ready`, `/sw.js`, a missing page and a missing
   `/v1` resource through HTTPS. Unknown routes must remain 404, APIs no-store.

Rollback accepts an existing compatible image:

```sh
bash scripts/release.sh vaghty-barbers:staging-previous --rollback
```

There is no destructive down-migration. Keep migrations expand-first; rollback
compatibility must be established before release. `.release/current` updates only
after readiness; `.release/previous` holds the prior successful tag.

## Environment ownership and remaining gates

| Variable | Owner | Purpose |
|---|---|---|
| `POSTGRES_PASSWORD` | host operator | Compose database secret |
| `APP_IMAGE` | release process | matching frontend/API version |
| `PORT` | host operator | loopback app port, default 8080 |
| `DATABASE_URL` | runtime/release | Postgres connection; do not log |
| `REDIS_URL` | runtime | disposable dependency connection |
| `ADDR` | runtime | container listen address |
| `STATIC_DIR` | image | exported frontend path |
| `TEST_DATABASE_URL` | test runner | isolated acceptance database only |

SMS settings are defined below. PSP, tax/custody and Firebase settings will be
defined against their selected vendor contracts before those features land. No placeholders enable real traffic.
The CSP permits inline Next static bootstrap/style output; this is not completed
production CSP hardening. WSS/Firebase/PSP allowlists are added only with their
verified integrations. No HSTS subdomain/preload commitment is made.

Backup/restore, off-host encryption, production monitoring and real-device push
remain Phase 3 gates. No production deployment has been performed.

## Auth runtime configuration

The application now fails startup without auth configuration, except the explicit
migration command. Compose supplies APP_ENV=production and SMS_PROVIDER=kavenegar.
Set APP_ORIGIN to the exact HTTPS origin (no trailing slash), AUTH_KEY_B64 to a
stable random 32-byte base64 value, KAVENEGAR_API_KEY, KAVENEGAR_OTP_TEMPLATE and
TRUSTED_PROXY_CIDR to the actual proxy network. Without trusted proxy configuration
OTP IP limits use the socket peer, not arbitrary client-supplied headers.
The host template overwrites X-Forwarded-For with one client IP.

For local review, `bash scripts/dev-auth.sh` starts isolated dependencies and the
Go server at http://127.0.0.1:18080/login/. Its visibly labelled fixed-code SMS
fixture is not a live deployment. Do not substitute its key or mode in production.

The configured local Compose runtime uses http://127.0.0.1:18081/login/ and the
real Kavenegar adapter with an existing approved template. It has its own
persistent Postgres volume, separate from the disposable tests. `APP_ENV=development`
allows this loopback HTTP origin only; public staging still requires HTTPS.
Preserve its ignored mode-0600 `.env`: replacing the auth key prevents decrypting
stored phones. No automated test sends real SMS. Handset receipt is pending.

For a production candidate, run `scripts/build-release-images.sh <reviewed-commit>` on the build host. It builds the app and admin from Git archives of that exact revision and checks both OCI revision labels. The resulting tags are `vaghty-barbers:<full-sha>` and `vaghty-barbers-admin:<full-sha>`. Record both immutable image IDs before promotion.

On a build host using the configured focker.ir mirror, prefix the candidate build command with `REGISTRY_PREFIX=focker.ir/`. Both Dockerfiles retain their pinned upstream base-image digests.

### HTTP/3 at the Cloudflare edge

In the vaghty.com zone, enable proxying for the web, admin and API DNS records and confirm that the edge certificate covers all three hostnames. Under **Speed → Settings → Protocol Optimization**, turn **HTTP/3 (with QUIC)** on. Cloudflare terminates QUIC at its edge and uses a separate HTTPS connection to the origin. The origin firewall can keep UDP 443 closed for this setup. [Cloudflare HTTP/3 documentation](https://developers.cloudflare.com/speed/optimization/protocol/http3/)

From a client with HTTP/3-enabled curl and outbound UDP 443, check the negotiated protocol:

```sh
for url in https://vaghty.com/ https://admin.vaghty.com/ https://api.vaghty.com/v1/ready; do
  curl --http3-only --fail --silent --show-error --max-time 10 --output /dev/null \
    --write-out '%{http_version} %{http_code} %{url_effective}\n' "$url"
done
```

Expect version 3 and status 200 on each endpoint. An Alt-Svc header advertises availability. A successful request forced to HTTP/3 verifies negotiation.
