# Barbers context

Fresh standalone Vaghty app requested by the founder. Keep this codebase extremely small and add only requested functionality. Do not copy the existing multi-module backend architecture or full MVP frontend into it.

This directory is a single Git monorepo for the whole app. `web/` and `api/`
are ordinary directories; the root `.gitignore` covers both. Root Make targets
wrap the existing Yarn and Go commands without changing their dependency roots.

- `web/`: Next.js App Router, TypeScript, Yarn, static export, Persian RTL, installable PWA shell.
- `api/`: Go standard-library HTTP server, pgx Postgres pool, go-redis client; serves exported frontend in production.
- `compose.yaml`: app, private Postgres with persistent volume, disposable Redis.
- Design: explicitly use `../ui/` palette and `../assets/` supplied logo.
- Product constants/invariants: `../docs/backend/00-CANON.md`.
- Current scope: foundation plus database/API/frontend phone OTP, realm sessions and account editing. Kavenegar adapter is implemented; real handset SMS and staging HTTPS acceptance are pending. Provider catalog, hours, manual appointments, clients and profile media are implemented; online customer booking and money rails remain unimplemented. See `.agent/MEMORY.md` and `docs/execution.md`.
- Development binds to `0.0.0.0:3000`; production Go binds to `0.0.0.0:8080`.
- PWA offline fallback caches only a static offline document. Never cache authenticated API data.

Validation: `web`: `yarn build`, `yarn typecheck`, `yarn verify`, `yarn test`, `yarn test:e2e`; `api`: `go test ./...`, `go vet ./...`. Real Postgres tests require TEST_DATABASE_URL; compose.test.yaml is isolated. Migrate explicitly before starting the app.
