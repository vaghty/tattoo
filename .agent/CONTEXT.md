# Barbers context

## Relaunch authority (14 November 2026)

The founder supplied a new product specification and implementation plan. See
`docs/relaunch-v2/decisions.md`, `contracts.md`, and `tasks.md` for the active
implementation record. Paid Basic publication and subscription-only first-sale
agent commission supersede earlier free-publication promises for the relaunch.
Preserve zero booking fees, wallet provenance, historical agreements, and separate
SMS pricing. Proposed policies remain gated; this is not a deployed-release claim.
The user requested Sol Ultra subagents with disjoint ownership. Existing dirty
work and applied migrations must be preserved. No incidental live actions.


Fresh standalone Vaghty app requested by the founder. Keep this codebase extremely small and add only requested functionality. Do not copy the existing multi-module backend architecture or full MVP frontend into it.

This directory is a single Git monorepo for the whole app. `web/` and `api/`
are ordinary directories; the root `.gitignore` covers both. Root Make targets
wrap the existing Yarn and Go commands without changing their dependency roots.

- `web/`: Next.js App Router, TypeScript, Yarn, static export, Persian RTL, installable PWA shell.
- `api/`: Go standard-library HTTP server, pgx Postgres pool, go-redis client; serves exported frontend in production.
- `compose.yaml`: app, private Postgres with persistent volume, disposable Redis.
- GTM extension: `docs/gtm-v1/README.md` and `state.json` cover tenant sites,
  marketing pages, private customer records, business reports and share tools.
  Tenant rollout defaults off. That ledger does not supersede V1 live release gates.
- Current product contract: `docs/v1.0/contract.md`; commercial authority:
  `docs/free-wallet-sms.md` (`free-wallet-v1`: no commission, booking fee or
  customer penalty). These local documents supersede historical parent policy.
- Scope: one owner, one scheduling resource and one location per business;
  providers, independent customers and restricted operators are supported personas.
- Design: use `web/app/globals.css`, existing components and `web/public/logo.svg`.
  Parent UI/assets are historical references; a fresh clone needs no sibling files.
- Current scope: foundation plus database/API/frontend phone OTP, realm sessions and account editing. Kavenegar adapter is implemented; real handset SMS and staging HTTPS acceptance are pending. Provider catalog, hours, manual appointments, clients and profile media are implemented; online customer booking with explicitly mocked payment is implemented; real money and campaign adapters are implemented behind deployment switches; live vendor acceptance remains required. See `.agent/MEMORY.md` and `docs/execution.md`.
- Development binds to `0.0.0.0:3000`; production Go binds to `0.0.0.0:8080`.
- Root `make backend dev` starts isolated persistent Docker dev services and the
  Go watcher on `0.0.0.0:18082`; `make frontend dev` proxies `/v1/` to it.
  Use `DEV_ORIGIN` for the exact browser origin when accessing via a LAN address.
  This explicitly enables network access to the test-SMS fixture (code 123456).
  `make backend kill`, `make frontend kill`, or `make kill` stop managed apps.
- `admin/` contains the separate Refine/shadcn staff console. `make admin dev`
  starts it on port 3001 with a development proxy to the shared Go backend.
  `make app` waits for backend → frontend → admin readiness and streams labeled,
  colored logs; Ctrl+C / `make app kill` stop its managed processes, leaving Docker
  services/data available. Staff authentication remains separately configured;
  see `admin/README.md`. Agents must still never start app processes to verify.
- Never cache authenticated API responses in the service worker or on disk. Offline UI may display bounded same-session RAM projections and the unfiltered public directory only, as specified in `docs/mobile-offline-read-model.md`.

Validation: `web`: `yarn build`, `yarn typecheck`, `yarn verify`, `yarn test`, `yarn test:e2e`; `api`: `go test ./...`, `go vet ./...`. Real Postgres tests require TEST_DATABASE_URL; compose.test.yaml is isolated. Migrate explicitly before starting the app.

Execution: read `docs/v1.0/handoff.md`, select a dependency-ready card in
`state.json`, inspect its source, reproduce the defect, implement one bounded
outcome, run its verification gate and record evidence. Agents never start app
servers; use non-server checks or export-only Playwright fixtures. Full browser
integration belongs in CI or an explicitly operator-started app. Record external
gates accurately and continue independent work. Never edit applied migrations.
