# Vaghty Admin

Persian RTL operator console using Next.js App Router, Refine 5 and
shadcn/Radix components. The standalone frontend, lockfile, tests, assets,
configuration and deployment files live entirely here. No starter was cloned.

Implemented: dedicated staff security; business/customer/booking investigation;
real overview counts; searchable immutable audit; persistent support cases and
Action Inbox; staff revocation; notification and financial **read** visibility.
These are progressive slices, not completion of the entire PRD or live acceptance.

```sh
cd admin
yarn install --immutable
yarn test
yarn typecheck
yarn lint
yarn build
yarn verify
yarn test:e2e
```

Browser tests intercept the production export using isolated fixtures and launch
no application server. Real database security and domain tests live in
`../api/internal/admin` and `../api/internal/httpapi/admin_test.go`.

For operator-started development, from the repository root:

```sh
make admin dev  # admin on http://localhost:3001; existing backend on port 18082
make app        # backend ready → frontend (3000) ready → admin (3001)
```

`make app` streams timestamped logs with colored source labels. Ctrl+C stops its
three apps and leaves Docker services/data available. From another terminal use
`make app kill` / `make kill`, or `make admin kill` for an independent admin
process. Plain redirected logs have no ANSI codes; `NO_COLOR=1` disables color.
`DEV_START_TIMEOUT` sets the per-app readiness timeout in seconds (default 240).
The shared launcher refuses occupied ports and never kills unrelated processes.

Configure the dedicated backend realm using [the security runbook](docs/architecture.md)
before staff login. Launch commands do not create staff, enable the realm or
relax its authentication/database/network requirements. The default backend dev
fixture keeps admin disabled; the admin UI shows an unavailable state in that
configuration. Port 3001 proxies only `/v1/admin/` to the existing Go app;
override `ADMIN_API_ORIGIN` if needed. The launcher sets `ADMIN_DEV=1` for Next.
You can also run `ADMIN_DEV=1 yarn dev` directly in this directory.
There is no fixed admin code, demo login or production data fixture. An ordinary
provider/customer session cannot enter this console.

The current implementation is finalized for this handoff at the user's request.
Remaining PRD features and production gates stay recorded for later; this does
not mark the complete PRD or production acceptance finished.

Start with [implementation plan](docs/implementation-plan.md),
[feature matrix](docs/feature-matrix.md), [integrations](docs/integration-status.md),
[decisions](docs/decisions-and-blockers.md), [tests](docs/testing.md) and
[architecture and operations](docs/architecture.md).
