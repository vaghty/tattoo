# Vaghty / barbers

Minimal foundation for vaghty.com: Next.js + TypeScript + Yarn, one Go HTTP server, Postgres, and Redis. The Go server serves the exported frontend and `/v1/*` API on the same origin in production.

Current pilot scope, verified checks and launch gaps: [MVP readiness](docs/mvp-readiness.md).
Shared frontend conventions: [loading and state](docs/loading-and-state.md).

## Monorepo layout and commands

This directory is one Git repository containing the complete application:

- `web/`: Next.js frontend, with its Yarn lockfile and configuration.
- `api/`: Go backend, migrations and API contract, with its Go module and checksums.
- `scripts/`: shared contract, development, test and release tooling.
- `docs/`: application documentation.
- Root Docker and Compose files: full-stack builds and local services.

The root `.gitignore` applies to every directory. Keep environment examples and
dependency lockfiles in Git; secrets, dependencies, builds and reports stay local.
Run Git commands from this root; subdirectories are ordinary folders, not submodules.

With Make, Yarn and Go installed, run `make install`, `make dev` (frontend only),
`make build`, `make typecheck`, `make test`, or `make vet` from the root.
Run `make verify` after building; `make test-e2e` also requires Docker.
The full-stack and per-directory commands below remain available.

## Frontend development

### Watch mode for the full app (Linux / WSL)

Requires Python 3, Make, Go, Yarn dependencies and Docker Compose. In WSL,
enable Docker Desktop's integration for this distro first.

Run each app in its own terminal from this directory:

```sh
make backend dev   # starts Docker Postgres/Redis, migrates, watches Go/SQL files
make frontend dev  # Next.js hot reload; proxies /v1/* to the backend
```

Both bind to `0.0.0.0`: frontend port **3000**, backend port **18082**.
Open `http://localhost:3000` from Windows. For a LAN/WSL IP or hostname, use
that exact browser origin for both commands (no trailing slash):

```sh
DEV_ORIGIN=http://192.168.1.20:3000 make backend dev
DEV_ORIGIN=http://192.168.1.20:3000 make frontend dev
```

Replace the example IP with your reachable host address. WSL networking and
Windows firewall must permit access. `0.0.0.0` is a bind address, not a browser URL.
The fixture uses simulated SMS code **123456** and a separate persistent dev
database; use it only on a trusted development network. Deployment `.env` is
not loaded into either app by these commands. Production static export is unchanged.

Ctrl+C stops the app and its child processes. From another terminal:

```sh
make backend kill
make frontend kill
make kill           # both apps; leaves Docker services running
make infra-up
make infra-status
make infra-down     # stops dev containers; keeps database volume
```

From any directory, select this Makefile by its absolute path, for example:

```sh
make -f /home/user/dev/vaghty/prime/barbers/Makefile backend kill
```

Equivalent single-target commands are `backend-dev`, `frontend-dev`,
`backend-kill` and `frontend-kill`. PID records and the Go binary live in ignored
`.dev/`. Duplicate starts and occupied ports fail without killing other apps.
Go build failures remain visible and retry on the next source change.
The dev Docker project uses loopback ports **25432** (Postgres) and **26379**
(Redis), separately from production and disposable end-to-end test services.

```sh
cd web
yarn install --immutable
yarn dev
```

Open `http://localhost:3000`. The server binds to `0.0.0.0`, so it is also reachable using the WSL machine's IP when Windows networking/firewall permits. `0.0.0.0` is the bind address, not a browser destination.

## Full stack

Requires Docker with Compose (enable WSL integration in Docker Desktop).

```sh
cp .env.example .env
# Set POSTGRES_PASSWORD plus the auth/SMS/HTTPS variables documented below.
docker compose build
docker compose up -d --wait postgres redis
docker compose run --rm --no-deps app /app/server migrate
docker compose up -d --wait app
```

Open `http://localhost:8080`. The app port is loopback-only; Postgres and Redis remain internal. Postgres data is persisted in a named volume; Redis is disposable cache storage. Put HTTPS in front of port 8080 for public deployment and configure database backups before storing real customer data.

## API

- `GET /v1/health`: process liveness, independent of dependencies.
- `GET /v1/ready`: checks Postgres, migration checksums and Redis; returns 503 when unavailable.

For a configured real Go process, export the auth/SMS variables plus `DATABASE_URL` and `REDIS_URL`, run `go run . migrate` once, then `go run .` inside `api/`. `ADDR` defaults to `0.0.0.0:8080`; `STATIC_DIR` defaults to `../web/out` (create with `yarn build` in `web/`). No secrets are included in the repository.

## PWA

The production build includes an install manifest, supplied-logo PNG icons, and a service worker with an offline fallback. It never caches API responses or customer information. Installation/service workers require HTTPS, except on localhost. Plain HTTP over a WSL/LAN IP can display the site but cannot enable PWA features. Service workers are deliberately disabled in development; test them using the production build.

## Validation

```sh
cd web
yarn build
yarn typecheck
cd ../api
go test ./...
go vet ./...
```

## Scope

This is a working application foundation and an honest prelaunch homepage, not a completed booking product. Phone OTP authentication and realm-specific account screens are implemented. Provider setup, published catalogs, working hours, manual appointments, clients, daily operations and profile media are implemented. Customer availability, quotes, holds, confirmation and receipts are implemented; production payment rails are not. Start with the owner-operated manual CRM pilot described in the readiness report. Identity data persists in Postgres; no fake catalog listings are added. Postgres and Redis clients are connected through readiness checks; cache behavior will be added with the first feature needing it.

The logo comes from `../assets/da7xU-removebg-preview.svg`; colors and typography follow `../ui/vaghty-design-system.html` and the provider prototype. Fonts are local with licenses in `web/public/fonts/`. Product invariants remain defined in `../docs/backend/00-CANON.md`.

## Open the local app

A real-SMS runtime requires your approved Kavenegar template, private `.env`,
and the deployment settings below. Configure `PORT` for the intended loopback
port before running `docker compose up -d --wait`. No live credentials or public
deployment are supplied by this checkout. Actual handset receipt and public
HTTPS remain acceptance gates.

For deterministic development without sending SMS:

```sh
bash scripts/dev-auth.sh
```

Open [local login](http://127.0.0.1:18080/login/). This explicitly labelled local
fixture uses code **123456** and does not send SMS. Both account types use the real
Go API and Postgres. Do not expose this test environment publicly.

For real OTP, configure the variables in `.env.example`: HTTPS `APP_ORIGIN`, a
stable random 32-byte `AUTH_KEY_B64`, `KAVENEGAR_API_KEY`, an approved
`KAVENEGAR_OTP_TEMPLATE`, and the exact `TRUSTED_PROXY_CIDR` for host Nginx.
Production rejects the test SMS adapter. No live credentials are bundled.
See [deployment](docs/deployment.md), [auth](docs/auth.md), and
[implementation status](docs/execution.md).

Run `yarn test`, `yarn typecheck`, `yarn build`, `yarn verify` in `web/`.
`yarn test:e2e` runs the exported app against isolated Docker Postgres/Redis.
Use the TEST_DATABASE_URL in `docs/deployment.md` for real Go integration tests.

The provider workspace starts at [dashboard](http://127.0.0.1:18081/)
after login. See [provider features and recovery](docs/provider.md) and
[independent review rounds](docs/provider-review.md). Local Docker is separate
from public staging; real-device HTTPS and handset acceptance remain open.

Customer profile and booking implementation: [setup, behavior and validation](docs/customer-booking.md).

Provider home redesign: [research, metrics and implementation](docs/provider-home-redesign.md).
PWA notifications: [mock testing and Firebase registration setup](docs/pwa-notifications.md).
