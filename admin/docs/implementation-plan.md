# Admin implementation plan

Handoff: 2026-10-21. The user requested finalizing the current implementation
and deferring further PRD work. The slices below are implemented to the scope
recorded in the feature matrix; remaining features and live acceptance stay
deferred. Root `make admin dev` and `make app` launch commands complete this
handoff. No application processes were started by the agent to test them.

Baseline: 2026-10-21. Read the complete admin PRD, local contract and source,
parent CANON and identity hardening. Existing dirty files belong to concurrent
work and must be preserved. No application servers, production operations,
vendor calls, or deployments are started by this implementation.

1. Add a dedicated, disabled-by-default Go admin realm. Invite-only host
   provisioning, actual phone OTP followed by mandatory enrolled TOTP, CIDR
   allowlist, strict origin, device binding, absolute/idle expiry, revocation,
   backend permissions, fresh second-factor assertions and immutable audit.
2. Add explicit platform read services with minimized DTOs: businesses,
   customers (independent accounts, never private provider CRM), booking
   snapshots, cross-links, filters and bounded cursor pagination. Audit reads.
3. Build an isolated Next App Router static export in `admin/`, Yarn 4,
   Refine providers and shadcn/Radix primitives. Local Vazirmatn/Lalezar,
   Fire/smoke tokens, RTL, light/dark, accessible responsive tables.
4. Complete overview, universal search, directories/details, audit and staff
   sessions. Implement persistent support/action cases with owner, rationale,
   version checks and idempotency; never execute money/booking/enforcement
   commands through generic CRUD.
5. Verify real PostgreSQL security/workflow tests, Go regression/vet,
   frontend type/lint/unit/build and export-only Playwright. Record exactly
   which checks ran, fixture versus database evidence and release gates.
6. Deferred for later: continue dependency-ready features in PRD order. Money mutations,
   verification badges, enforcement, privacy disclosure and experimental AI
   require their documented prerequisites and are never simulated.

Dependency order: staff security → authorized/audited reads → operational
investigation → persistent cases → policy-approved domain interventions.
The application and all frontend dependencies, tests, deployment and docs
stay inside `admin/`. Go changes stay in existing `api/` conventions.
The explicitly requested shared startup integration changes root `Makefile`,
`scripts/dev.py`, its existing tests, root README and shared agent context: one supervisor serves
all three apps without moving frontend configuration or dependencies outside
`admin/`.
