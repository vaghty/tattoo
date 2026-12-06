# Vaghty — Engineering Master Specification

**Version:** 1.1 (Phase A checkpoint) · **Date:** 2026-12-06 · **Audience:** implementation agents, engineering lead, release operator  
**Repository:** `vaghty/barbers` · **Baseline branch:** `dev`  
**Pinned commit:** [`b7e59107a5308ea25e8ea3ec4e5bdfac1f4fa3e1`](https://github.com/vaghty/barbers/commit/b7e59107a5308ea25e8ea3ec4e5bdfac1f4fa3e1)  
**Tree:** `610cec0294d5f928ab8ea0386bea5d3b4494930c`  
**Commit description:** Merge PR #3, Pro custom subdomains and Vaghty marketing studio.  
**Status:** Phase A discovery accounted for, with explicit limitations and external gates. The original source review below is retained as historical context. See §12 for verified discovery, open evidence and wave gates. No production certification.

---

## 0. Agent mission, rules and completion contract

You are the principal engineer responsible for raising Vaghty to production-grade quality. Work on the actual latest `dev` checkout; preserve existing product behavior and financial integrity. Implement the work packages in this document, verify with reproducible evidence, and deliver small reviewable commits and a final release candidate. Do not treat any suggested implementation as a confirmed defect until reproduced against the pinned/current source. Do not rewrite the product, introduce infrastructure for prestige, or make unrelated feature changes.

**First action:** perform the complete missing audit in §2 and reconcile findings into this same document. No new parallel master PRD. Existing repository documents remain supporting evidence and domain contracts; link them, do not overwrite policy history. Every task must end as `verified-existing`, `fixed-and-verified`, `blocked-external`, `policy-decision-required`, or `not-applicable-with-evidence`; never mark a task complete because code was generated. For every change record exact path/symbol, observed behavior, reproduction, proposed change, before/after test or metric, migrations, rollback, and residual risk. Keep this document current at `docs/engineering-master-spec.md` on a dedicated branch if the repository owner authorizes writing it there.

**Non-negotiables**

- Preserve the Go modular monolith, static Next.js web export, same-origin API, PostgreSQL transaction authority and Redis disposable cache unless measured evidence and an approved ADR require changing them. Do not adopt Kubernetes, Kafka, microservices, event sourcing, or a new ORM by default.
- Never weaken tenant/realm authorization, row/range constraints, finance journal balancing, payment verification, SMS consent, or auditability to gain speed.
- No production credentials, real customer data or external payment/SMS activity in fixtures. Never print secrets. Do not deploy, migrate a live DB, enable paid features, execute real transfers or change DNS without explicit operator authorization and a reviewed rollout.
- Do not amend old migrations. New migrations are additive and checksummed. Verify mixed-version compatibility and lock durations before any deployment.
- Maintain Persian RTL, Tehran time, Jalali dates, exact integer Rial API values / Toman display, public links and existing receipts. No silent price, cancellation or subscription changes.
- Use supported agent tooling only. If parallel workers are available, isolate worktrees by ownership; otherwise execute serially. Avoid overlapping schema edits and central contracts. Use bounded review cycles, not autonomous production changes.
- No software can promise zero bugs, zero latency or permanent uptime. Set measurable budgets and prove invariants; treat unknown outcomes explicitly.

## 1. Evidence, baseline and authority

### 1.1 What was actually reviewed

GitHub's branch endpoint and complete recursive tree were retrieved for the commit above. The tree is not truncated. Inventory: **1,224 tracked blobs**, 12,506,557 bytes; 291 Go files (124 `_test.go`), 66 SQL files (including non-migration fixtures), 340 TS/TSX files. Major areas: `api/` 356, `web/` 442, `admin/` 106, `docs/` 227, `deploy/` 50, `scripts/` 20; the rest are root files and other metadata. Numbered migrations run from 001 through 063. Counts are inventory, not coverage metrics. The latest commit's [MVP checks run](https://github.com/vaghty/barbers/actions/runs/47678494618) was **in progress** when queried; neither its success nor the live deployment SHA is established.

Full text or targeted source excerpts were retrieved for the following paths. Some large source files were inspected via extracted functions/SQL/configuration lines rather than a complete line-by-line human-equivalent review. The runtime cannot clone the repo (GitHub DNS inaccessible in the execution container); the GitHub connector can read files, but it is not a build environment. No source was modified, no tests executed and no production environment inspected. Treat the remainder of the inventory as unreviewed content; Phase A makes coverage auditable. This is intentionally not an exhaustive audit certification.

| Area | Inspected source paths (relative to pinned commit) |
|---|---|
| Core | `README.md`, `api/main.go`, `api/runtime_lifecycle.go`, `api/internal/httpapi/http.go`, `api/internal/httpapi/budget.go` |
| Database / correctness | `api/internal/postgres/command.go`, `api/internal/postgres/jobs.go`, `api/internal/jobs/worker.go`, `api/migrations/migrate.go`, `api/migrations/003_provider_workspace.sql`, `api/migrations/008_customer_booking.sql` |
| Booking / business | `api/internal/shop/booking.go`, `api/internal/shop/store.go`, `api/internal/shop/subdomain.go`, `api/internal/shop/subdomain_admission.go`, `api/internal/publicsite/context.go` |
| Finance | `api/internal/money/payments.go`, `api/internal/money/outgoing.go` |
| Cache / realtime / web | `api/internal/readcache/cache.go`, `api/internal/httpapi/notification_stream.go`, `web/lib/api/client.ts`, `web/lib/api/offline-views.ts`, `web/public/sw.js`, `web/lib/marketing-kit.ts`, `web/perf-budgets.json` |
| Operations | `compose.yaml`, `compose.server.yaml`, `deploy/production/compose.yaml`, `deploy/production/nginx/proxy.inc`, `deploy/production/nginx/tenant-site.conf`, `deploy/production/roll-replicas.sh`, `deploy/production/backup.sh`, `scripts/deploy-server.sh`, `web/deploy/nginx.host.conf`, `web/deploy/nginx.tenant-sites.conf`, `.github/workflows/mvp.yml` |
| Domain / historical evidence | `docs/v1.0/contract.md`, `docs/gtm-v1/README.md`, `docs/pro-commerce/README.md`, `docs/free-wallet-sms.md`, `docs/gtm-v1/pro-custom-subdomains.md`, `docs/audit-2026-11-09/README.md` |

Use the canonical URL prefix `https://github.com/vaghty/barbers/blob/b7e59107a5308ea25e8ea3ec4e5bdfac1f4fa3e1/` for the path citations throughout. Line references refer to this baseline, not a subsequent working branch.

### 1.2 Current architecture map

The Go server serves the Next.js exported frontend and `/v1/*` API on the same origin. Admin is a separate Refine/shadcn frontend. Runtime roles `serve`, `worker`, `migrate` and operator commands already exist. The production overlay defines two API and two admin static replicas, dedicated durable worker and finance-maintenance roles, plus monitoring wiring. Do not assume that overlay is active on Server3; verify live topology read-only. PostgreSQL owns bookings, money, identity and durable jobs; Redis is read-model caching. MinIO/media overlay, Prometheus/Grafana/Loki/Tempo/Alloy, Vandar, Kavenegar and FCM are present in the tree. Live adapter configuration is not established.

```mermaid
flowchart TD
  U[Customer / provider browser / PWA] --> E[DNS / CDN / Nginx ingress]
  O[Staff browser] --> A[Separate admin static pool]
  O --> E
  E --> R1[Go API A / static web]
  E --> R2[Go API B / static web]
  R1 --> P[(PostgreSQL authority)]
  R2 --> P
  R1 --> C[(Redis disposable cache)]
  R2 --> C
  R1 --> M[(Media / MinIO where enabled)]
  R2 --> M
  P --> W[Durable worker roles]
  W --> V[Vandar / Kavenegar / FCM adapters]
  P --> F[Finance reconciliation]
  P --> B[Encrypted backup / restore]
  M --> B
  R1 --> T[Metrics / logs / traces]
  R2 --> T
  W --> T
```

This is the **repository-defined target topology**, not a verified production infrastructure map. A single physical host, single database and single storage service remain separate failure domains to investigate.

### 1.3 Product scope and policy precedence

The README and current contracts explicitly support one owner, one scheduling resource, one location. `003_provider_workspace.sql` enforces unique business ownership/location/practitioner; migration 008 prevents business/customer overlaps. Do not turn the app into multi-staff/multi-branch scheduling implicitly. Existing older design artifacts depict multi-staff, deposits, marketing and assistant features; those are not proof of implementation. The current repo documents the `free-wallet-v1` policy (no booking commission, booking fee or customer penalty), manual vs paid booking, real funds only from verified online payments, and a free Basic plus Pro catalogue (990,000 Toman/month, term-specific price and partner commission policy). There are older documents describing different commission/deposit/free-plan assumptions; do not reconcile them by inventing pricing. Current specific product contracts and actual current feature flags take precedence; founder approves genuine policy conflicts. Keep admission flags closed unless explicitly released; recovery must continue when sales stop.

Relevant source contracts: `docs/v1.0/contract.md`, `docs/free-wallet-sms.md`, `docs/pro-commerce/README.md`, `docs/gtm-v1/pro-custom-subdomains.md`, `Vaghty_Production_Completion_PRD_2026-11-21.md` (inventory only in this review), and newer domain-specific docs. Read the latter fully in Phase A. Audit packet dated 2026-11-09 explicitly did not approve public readiness; historical evidence cannot certify today's SHA.

### 1.4 What is already good and must survive

- Transactional command execution with body hash and composite idempotency key, scoped realm/actor/operation; durable command result and outbox transaction (`postgres/command.go`).
- PostgreSQL exclusion constraints, customer and owner advisory locks, hold expiry and server-issued quote validation (`shop/booking.go`, migration 008). Do not replace these with Redis locks.
- Durable jobs using `FOR UPDATE SKIP LOCKED`, lease fencing and bounded attempts; unknown job kinds left untouched across releases (`postgres/jobs.go`, `jobs/worker.go`).
- Finance workflow preserves uncertain external outcomes instead of issuing duplicate payable tokens; outgoing reconciliation holds submitted/unknown funds (`money/payments.go`, `money/outgoing.go`).
- Runtime already supports graceful drainage and disposable cache degradation, separate stream/request budget and static export, PWA shell hash checks and session-fenced offline projections.
- Pro subdomain hostname registry, reserved names, unique ownership and historical label resolution; branded QR/story artwork using server-derived destination, self-hosted assets and vector QR over a printable PDF.
- CI already has race tests, vet, govulncheck, dependency audits, real isolated Postgres E2E and browser checks. Extend rather than duplicate. Deployment already has newer replica switching, immutable image checks, encrypted backup, restore drills and monitoring assets.

## 2. Phase A — exhaustive source audit (mandatory first gate)

**A01 / P0 — Pin and inventory.** In a real local checkout, `git fetch origin dev`, `git rev-parse origin/dev`, record full SHA, compare with baseline (`git diff --stat BASE..origin/dev`); never reset uncommitted changes. Create branch/worktree from verified tip. Enumerate `git ls-files -z`; use a script to hash each tracked file, count text lines and classify binary/generated/vendor/lockfile, runtime/test/config/docs/assets. Record every file in a machine-readable audit ledger (path, blob SHA, line count, category, reviewer, status, findings, linked tasks, evidence). Every text source/config/test/doc must be inspected; generated and binary files get appropriate structural/license/hash validation, not fictitious line review. No silent skips. Exclude secrets from audit output. Include gitignored *deployment settings templates*, never actual secrets. Audit history and CI separately; don't confuse them with tracked tree.

**A02 / P0 — Read and map all domain boundaries.** Enumerate routes, DTOs and OpenAPI parity, all SQL call sites, mutations and their transaction/tenant/locking paths, table/constraint/FK/trigger/index graph and cardinalities, job producers/consumers, external I/O, secret handling, all web/admin pages and every customer/provider/staff journey. Inspect `.agent/`, root docs, `docs/v1.0/`, `docs/pro-commerce/`, `docs/gtm-v1/`, `docs/booking-portfolio-reviews/`, `docs/audit-2026-11-09/`, `docs/vandar/`, `docs/kavenegar/`, `admin/docs/`. Resolve stale claims against current code; mark policy questions rather than unilaterally changing decisions. Map who owns every resource and every identity realm.

**A03 / P0 — Reproducible baseline.** Inspect Makefile, module/lock versions and workflow first. Run in isolated staging/test services with fake PSP/SMS: `make install`, `make build`, `make typecheck`, `make test`, `make vet`, `make verify`, `make test-e2e` as supported. Also run CI-equivalent Go race suite against disposable `TEST_DATABASE_URL`, web/admin test/lint/export verification and browser matrix. Follow repository rules around dev servers; use existing test harness, no live or ad hoc public server. Record skipped tests, environment details, exit status, runtime and coverage, not just output screenshots. Build image SBOM and capture advisories. Use pinned toolchain from repo. Measure baseline before optimization.

**A04 / P0 — Read-only deployment discovery.** With approved access, record actual server topology, image digests, commit labels, active Compose files/profile, Nginx effective config, DNS records/TTLs/DNSSEC and TLS certificate SAN/expiry, ingress/CDN policy, disk/CPU/RAM pressure, DB size/connections/slow queries, queue age, monitoring and backup metadata. Collect redacted data only. Compare repo and actual config. If unavailable, mark all live claims blocked. Never ask an agent to fabricate deployment evidence.

**A05 / P0 — Risk register.** Record confirmed defects separately from hypotheses and missing evidence. Rank critical data/security or lost-money risk P0; core correctness/reliability P1; measurable experience/performance P2; feature evolution P3. Severity is separate from task sequence. Every finding needs exact commit/path/line or runtime evidence, impact, reachability, reproduction and owner. Close audit only when all 1,224 baseline paths (plus changed current paths) are accounted for. Reviewers independently check finance, booking, auth, migrations, ingress, offline identity and security boundaries.

## 3. Source-backed findings and immediate actions

The following are observations from inspected code. A risk is not a claim that a customer-facing incident has occurred. The agent must reproduce, measure and close each item or record why no change is necessary.

| ID | Priority | Evidence at baseline | Risk / action |
|---|---|---|---|
| F01 | P0 gate | `scripts/deploy-server.sh:88–95` backs up and explicitly stops finance-maintenance/app before release. | This legacy path necessarily interrupts the app while stopped. Determine active runbook; forbid it for routine zero-interruption releases where the newer replica topology is applicable. Test rollback and deployment under load. |
| F02 | P0 gate | `deploy/production/compose.yaml:125–164` defines A/B pools, worker and maintenance; root Compose has single Postgres/Redis. | Replica availability is not host/DB availability. Confirm topology and establish recovery/HA boundaries; do not claim true HA from container count. |
| F03 | P1 | `api/internal/httpapi/notification_stream.go:83–106` polls every 3 s, heartbeats 15 s, reconnect horizon 10 min. | At 1,000 active streams, ~333 poll cycles/sec before other requests; actual DB queries per cycle must be measured. Shared/coalesced fanout, bounded fallback and revocation tests. |
| F04 | P1 | `api/internal/readcache/cache.go` shared `DoChan` closure uses initiating caller `ctx` for second lookup, load and set. | First caller cancellation may fail unrelated waiters. Reproduce with two callers and a cancellation; use bounded independent shared load context if needed. No unbounded detached work. |
| F05 | P1/P2 | `shop/booking.go:187–233`: loads public workspace, reads DB clock and occupied rows, iterates 5-minute slots. | Repeated availability reads can be expensive under traffic. Measure query plans, allocations and latency. Preserve database-authoritative conflict checks and time semantics. |
| F06 | P1/P2 | `shop/store.go:51–65`, `shop/booking.go:392–401`, `money/payments.go:129–141`: advisory lock at owner granularity. | Serializes per-shop writes; valuable correctness mechanism but hot-tenant contention risk. Measure lock wait/deadlocks, document acquisition order; narrow only if invariant proof permits. |
| F07 | P1 | `migrations/migrate.go:77–88` checks each embedded migration checksum by query; `main.go:135,238–254` wires schema and DB checks into readiness. | Potential repeated DB roundtrips from frequent health probes; quantify. Cache/refresh compatible schema readiness or batch lookup with fail-closed deployment gate, not false-ready behavior. |
| F08 | P1 | `compose.yaml` health checks; `main.go:175–177` 5/10/15/60s HTTP deadlines; `httpapi/budget.go:34` 12s budget; tenant Nginx 75s read vs production generic proxy 30s. | Align timeout budget by route, stream/upload/payment paths. Test delayed bodies, slow clients and keepalive; no broad increases to mask upstream failure. |
| F09 | P0 gate | `deploy/production/backup.sh:93–166` encrypted database/env/admin/media set, verification and restore drill; script labels saved set local. | Off-host copy and independent keys/storage not proven. Implement or verify off-host encrypted immutable backup and measured restore, including media and finance reconciliation. |
| F10 | P0 gate | GitHub branch metadata reports `dev` protected false; CI latest run in progress. | Confirm effective repo rulesets; require checks/review where applicable, do not assume merge is certified. |
| F11 | P1 | `web/lib/api/client.ts:61–66,86–144` read deduplication, deadlines, unknown mutation outcome; `web/public/sw.js` hash-verified shell; `offline-views.ts` 15/30-min TTLs. | Preserve safeguards. Prove cancellation isolation, account switching, old/new bundle skew, network recovery and no private data cross-tenant. |
| F12 | P1 | `shop/subdomain.go:120–239`, `publicsite/context.go:47–120`, `subdomain_admission.go:20–27`, `docs/gtm-v1/pro-custom-subdomains.md`. | New Pro entitlement + historical hostname paths demand race, expiry, reserved-name, wildcard TLS and cross-host receipt tests. No evidence that this is broken; high regression risk. |
| F13 | P2 | `web/lib/marketing-kit.ts:89–187`: client canvas render + JPEG/PDF generation, local templates and QR. | Low-end device memory, font readiness, long Persian strings, actual print/scanning robustness need test; lazy import, bounded canvas and worker/off-main-thread only when measured. |
| F14 | P2 | `shop/store.go:446–448` discovery queries published business documents with JSON neighborhood filter, ordered ID and limit 20. | Query/normalization/ranking may be sufficient at launch; assess high-cardinality and Persian search. No dedicated search engine until measurements justify it. |
| F15 | P0 gate | `docs/pro-commerce/README.md:42–45` calls for real PSP, DNS, SMS and operator acceptance; historical audit not approved. | Tests alone cannot enable commerce or certify production. Require actual release evidence and flag ownership. |
| F16 | P1 | `postgres/command.go` stores durable response; retention/pruning and privacy not established by reviewed excerpt. | Audit command-result size, retention, sensitive payloads and idempotency replay window. Never prematurely prune financial or booking recovery keys. |

## 4. Architecture direction and patterns

**Target:** evolutionary modular monolith with stateless serving, durable side effects and explicit domain boundaries. Keep packages and tests compatible; split only hotspots and proven coupling. Domain concepts: Identity/Access, Business & Catalogue, Scheduling/Bookings, Payments/Ledger, Subscription/Entitlement, Reviews, CRM/Offers, Notifications/SMS, Media, Public Site/Marketing, Staff Operations, Platform Runtime.

| Pattern | Apply where useful | Rule |
|---|---|---|
| Ports and adapters | PSP, SMS, push, object storage, clock, telemetry | Existing vendor adapters first; narrow interfaces at external/test boundaries; no interface per struct. |
| Transaction script / application service | Booking commands and finance transitions | Preserve `postgres.Execute` and transaction-scoped work, move duplicated invariants into cohesive functions; no vendor network call inside DB tx. |
| State machine | Booking, request/handshake, payment, refund, payout, subscription, campaign | One transition table and typed validation; reject invalid transition before side effects; distinguish admission and recovery. |
| Transactional outbox + idempotent consumer | Domain events and jobs | Existing durable Postgres queue; lease fencing; at-least-once delivery with deduplication. Never claim exactly-once external delivery. |
| Strategy / policy | Entitlement, deposit, cancellation, prices, notification channel | Versioned approved policy; immutable quote/contract snapshot. No hardcoded contradictory business model. |
| Optimistic concurrency | Business edits and drag/reschedule | Version checks plus authoritative overlap constraints; return typed conflict/reload UX. |
| Cache-aside + singleflight | Public catalogue and revision-keyed safe reads | Cache is not authority; strict tenant/principal/revision keys, bounded stale usage. |
| CQRS-lite | Expensive dashboard/report reads | Separate query shapes from command model only where measured; no event-sourcing rewrite. |
| Bulkhead / backpressure / circuit breaker | OTP, PSP, media, SMS, streams | Per-class budgets; classify errors; retry only safe operations with jitter. Avoid cascading outages and ambiguous duplicates. |
| Strangler / expand-contract | Incremental migrations, frontend changes | Feature flags, additive API/schema, backward compatibility, rollback drills. |

Required ADRs: domain ownership and lock ordering; money state machine/ledger; identity and tenant resolution; read cache/stream fanout; DB migration compatibility; ingress and Iran route; disaster recovery/topology; offline privacy; performance budgets. Each ADR includes rejected alternatives, measurable tradeoffs, rollback and owner. No service extraction before profiler/operational evidence demonstrates benefit.

## 5. Work packages — implementation requirements and acceptance

The following tasks cover every major subsystem in the tree. Paths are anchors; Phase A must expand them to every relevant file. `P0` = release-blocking risk/gate; `P1` = reliability and core quality; `P2` = measurable improvement; `P3` = explicit product evolution. Baseline observations above are distinct from these requirements. Reuse existing functionality when already correct, add missing tests/evidence, and avoid redundant implementations.

### B — Core Go API and maintainability

| Task | Requirements | Acceptance / evidence |
|---|---|---|
| B01 P1 | Inspect `api/main.go`, configs, `internal/httpapi/*`: composition root, explicit dependency injection, typed validated config, separate server/worker lifecycle, safe defaults. Fail fast for inconsistent enabled features; no secrets in errors. | Config matrix tests for invalid/missing values, dev/prod isolation; process startup and graceful shutdown under traffic. |
| B02 P1 | Audit routes against `api/openapi.json`, `admin/docs/openapi.json`, `web/lib/api/contract.ts`; shared stable error envelope, status and `Retry-After`, request ID, body/query validation, pagination. | Contract drift CI; all handlers have positive/negative authorization and input cases; no breaking shape without compatibility plan. |
| B03 P1 | Analyze large `shop`, `money`, `offers`, `admin` files. Separate use-case orchestration, policy, SQL reads and transport where real coupling occurs. Document allowed package dependency graph; avoid generic repositories. | Architecture lint or dependency check; no new cycle; behavior unchanged; complexity and duplication reduce for touched hotspots. |
| B04 P1 | Thread request contexts through I/O; bounded DB/vendor requests; safe rollback context; consistent lock order; typed error classification and safe cancellation. | Timeout, connection-loss, panic, cancellation, partial write and race tests. Resource/goroutine count returns to baseline. |
| B05 P1 | Extend HTTP budget into per-class bulkheads (public browsing, auth, booking, money, admin, streams, upload); rate limiting by validated identity/IP as appropriate. | 429/503 bounded and documented; heavy media/report/stream load does not starve booking/OTP; no spoofed proxy bypass. |
| B06 P2 | Profile Go CPU, heap, allocation, goroutines, block/mutex and DB pool; avoid premature pooling. Protect debug endpoints, no production pprof exposure. | Before/after profile and p95/p99 gains, identical correctness tests. |

### C — PostgreSQL, data integrity and caching

| Task | Requirements | Acceptance / evidence |
|---|---|---|
| C01 P0 | Read all 63 numbered migrations and migration tests. ERD, invariants, FK/cardinality, check constraints, unique/exclusion, indexes, triggers, roles/RLS or explicit scope. Find orphan/cross-tenant and missing bounds using synthetic data. | Fresh install + historical upgrade + checksums; negative integrity tests; no edits to applied migrations. |
| C02 P0 | Inventory SQL queries and prove tenant scope for each. Establish deterministic lock ordering covering business/customer/wallet/payment/offer/subscription/subdomain. Add retry for transient serialization/deadlock only at safe idempotent boundary. | Concurrent cross-flow stress; no deadlocks left unclassified, no cross-tenant data; business lock wait measured. |
| C03 P1 | Use `EXPLAIN (ANALYZE, BUFFERS)` on staging synthetic datasets for hot reads: public catalogue, availability, agenda, history, CRM, reviews, reports, finance/jobs. Add minimal composite/partial/expression indexes based on plans. Avoid unbounded scans/N+1; stable cursors and maximum page size. | Query plan + rows/IO/latency comparison at 100/1,000/10,000-business envelopes; write overhead accounted for. |
| C04 P1 | Connection budget: API replica pool (default 8 each in production overlay), worker pool 6 plus admin/operator/maintenance, migration and headroom. Tune acquisition timeout, statement/lock limits, pool pressure; evaluate PgBouncer only if warranted. | Saturation test, DB remains responsive to operators, no connection exhaustion or leak. |
| C05 P1 | Address F07: checksum validation should fail closed for bad schema, but repeated readiness must not be a migration-sized query workload. Batch lookup or bounded refresh; explicit startup verification and observable recheck. | Bad/missing checksum 503, valid startup, mixed-version and health-probe load test; cache outage does not block correctness. |
| C06 P1 | Address F04: shared cache work uses bounded context independent of first caller cancellation if repro confirms. Include tenant/actor/realm/revision in keys; cache only safe projection; jitter TTL and protect DB on cache failure. | Two callers/cancel first; Redis outage/eviction/recovery; stale revision not used for authority; no privacy leak. |
| C07 P1 | Document retention for commands/jobs/audit/events/session/OTP/media/analytics; purge only expired eligible records in bounded batches; legal/finance retention separately approved. Add vacuum/bloat and disk monitoring. | Retention tests, recovery horizon proof, no unbounded cleanup transaction, protected records survive. |
| C08 P1 | Migration delivery: lock timeout, staging migration on realistic size, expand/backfill/validate, rollback compatibility. Concurrent indexes if needed require explicit non-transactional migration mechanism compatible with existing migrator. | Old/new binaries both serve during rollout; no long blocking migration; restore rehearsal. |

### D — Scheduling, booking and calendar

| Task | Requirements | Acceptance / evidence |
|---|---|---|
| D01 P0 | Map every transition in `shop/booking.go`, `booking_requests.go`, `custom_booking_requests.go`, `operations.go`, `calendar.go`, `money/payments.go` and corresponding HTTP routes. State matrix with actor, prior state, guard, version, effects and legal next state. No unsupported no-show/debit policy. | Table-driven tests all valid/invalid transitions, concurrent approvals/cancels/expiry, no duplicated booking. |
| D02 P0 | Preserve exclusion constraints for business and customer, `[start,end)` boundaries, server clock, atomic quote/hold creation, signed immutable quote and idempotency. Validate service duration, price, publication, working hours, closures, offer eligibility and tenant on commit. | At least 100 concurrent same-slot attempts across replicas: exactly one capacity winner; adjacent intervals allowed, overlapping blocked, no leaked customer data. |
| D03 P0 | Hold expiry: durable scheduled job + scoped cleanup; check payment-vs-expiry ordering, late PSP success, customer wallet credit/recovery, expired quote and repeat create. Never resurrect expired slot. | Crash/retry/late callback, two customers racing expired hold, Redis down, worker down/up, duplicate requests. |
| D04 P1 | Improve availability F05: use canonical capacity projection, DB clock snapshot and bounded day horizon, merge busy intervals, avoid redundant reads; safe caching keyed by revision/time bucket, short TTL around holds. UI refresh on conflict. | Exact slot parity with reference algorithm, property tests for arbitrary intervals, Tehran midnight, closed days, duration and back-to-back. Measured p95 and DB work. |
| D05 P0 | Rescheduling must follow approved policy (same services/business, before start, original price/funds). Verify existing behavior or implement atomic move with optimistic version + overlap guard. Never cancel and rebook as workaround. | Move to occupied slot retains original appointment/funds, simultaneous drag edits conflict correctly, lost response recoverable. |
| D06 P1 | Provider manual appointments, booking requests and custom attachments: one shared eligibility model, approval expiry, safe review/audit and customer-visible status; archived clients not accidentally reintroduced. | Cross-role integration with rejected/approved/expired requests, image unavailable, unpublish and booking-request overlap; no orphan reservation. |
| D07 P1 | Time/date consistency: UTC instants, `Asia/Tehran` for business civil day, Jalali formatting shared, explicit parse bounds and deterministic clock fixture; no browser-zone dependence. | Round-trip tests: Nowruz, leap years, midnight, past date, timezone differences, DST historical cases; reports align with booking times. |
| D08 P2 | Booking UX: preserve selected service and form input when slot conflicts/network fails; progressive disclosure; sticky action, precise price/deposit, recoverable OTP and verified receipt; avoid fake success. | 320–430px phones, weak networks, back/refresh/payment return, keyboard access, screen reader and no horizontal overflow. |
| D09 P3 | Multi-staff, shared equipment, locations, buffer durations, recurring shifts, calendar sync, waitlists are conditional product expansions, not a reliability prerequisite. Design capacity resource model and compatibility migration only after founder approval. | Separate ADR and product acceptance; resource-specific exclusion/atomic multi-resource proof before rollout; no scope creep into current solo-owner model. |

### E — Money, wallet, PSP, subscription and partner commerce

| Task | Requirements | Acceptance / evidence |
|---|---|---|
| E01 P0 | Read `internal/money/*`, finance migrations, Vandar docs and operator flows. Inventory all ledger postings, account balances, source lots, holds, refunds, payouts, cash/offline records, statements and commissions. Exact int64 Rial with bounds and string JSON; no float or mixed units. | Property tests journal sum zero, no negative available balance, source-lot conservation, manual receipt creates no funds, amount conversion and overflow. |
| E02 P0 | PSP payment lifecycle: unique order/invoice/ref, server-side inquiry/amount and purpose verification, callbacks are hints, duplicate/out-of-order and late success. Persist durable unknown-outcome marker before external side effect; never blindly retry a payable-token request. | Stub crash before/after vendor accepts, wrong amount/ref/currency, replay, missing callback, network partition, disabled sales while recovery runs. |
| E03 P0 | Refund/payout lifecycle: verified KYC/IBAN, fresh auth, source-specific refunds, partial payout accounting, cancellation race, operator review for unknown vendor state, immutable reversal entries not deletes. | Process-death tests at each boundary, double click, duplicate vendor result, cancel-vs-submit, reconciliation proves exactly one internal financial effect. |
| E04 P0 | Reconcile merchant statements vs internal obligations on schedule; classify missing/extra/duplicate/mismatch, vendor credential rotation, aging SLA, safe review queue. Never restore an old DB over already-completed external transfers. | Test fake statements, discrepancy alert and drill, complete audit trace, no automated arbitrary adjustment or duplicate payout. |
| E05 P0 | Preserve payment admission/recovery separation across feature flags. Test Basic/Pro entitlements, sales closed/open, retired catalogue compatibility, term boundaries, captures after switch-off, historical grants, referral first-sale and commission eligibility. | Exhaustive catalogue version and term cases; concurrent purchase; no reopening retired Basic; historical receipt remains available. |
| E06 P1 | Audit quota and credits: monthly Jalali allowance, paid SMS balance non-expiry per contract, segmentation, rollover, retries and refunds. Atomic entitlement snapshot and allowance grant/debit. | 99/100/101 segment boundaries, month end/renewal, duplicate event, concurrent send, no double mint. |
| E07 P1 | Improve provider/customer wallet UX, unknown payment recovery, pending vs available vs earned balance, exact fees and offline settlement. No optimistic money status. Restrict sensitive logs and admin access. | Fresh auth flow, lost response/reload, provider no-op receipt, clear status in Persian, no double debit. |
| E08 P0 gate | Finance owner validates provider contract, actual approved PSP credentials/capabilities/refund units, pilot test amounts and audit records. Keep live flags disabled until approved. | Controlled consenting payment/refund/payout with reconciliation; named finance and release owners; no fabricated live acceptance. |

### F — Identity, multi-tenancy, security and privacy

| Task | Requirements | Acceptance / evidence |
|---|---|---|
| FSEC01 P0 | Complete endpoint authorization matrix for anonymous/customer/provider/admin roles and scoped admin roles. Derive actor from session, tenant from validated host/ownership not request body; authorize before reading idempotency result. Test alternate IDs, archived/unpublished accounts and all media/downloads. | Every protected route denies unauthenticated/wrong role/cross-business/wrong host; positive cases. Preserve `security_boundaries_test.go`, `security_provider_ownership_test.go`. |
| FSEC02 P0 | OTP/session hardening (`identity`, auth config, web session modules): cryptographic randomness, short TTL/attempt limit, replay prevention, uniform account responses, anti-SMS abuse by IP/phone/device, session fixation/revocation, CSRF and same-origin. Dev OTP impossible in prod. | Enumeration, brute force, distributed abuse, expired/reused OTP, logout/all sessions, login realm switching, key rotation and restart. |
| FSEC03 P0 | Admin: dedicated origin and realm, restricted DB credentials, staff TOTP/step-up, RBAC, maker/checker for high-risk actions where approved, immutable audit reasons, redaction, break-glass with expiry. Check `admin_config.go`, `internal/admin/*`, `admin/lib/*`. | Staff cannot impersonate other roles or access unassigned resource; stale/revoked access denied; sensitive operations require recorded reason/fresh auth; audit records non-editable. |
| FSEC04 P0 | Subdomain/host boundary: registry uniqueness, normalized reserved labels, apex vs tenant vs admin/API ingress, historical aliases, Pro expiry/disable/rename, no takeover, no broad parent-domain cookies, strict Origin and forwarded headers. | Race claim same hostname, reserved/unpublished/ineligible hosts, spoofed Host/XFH, malicious Origin, tenant A/B session and cache isolation, old receipt recovery. |
| FSEC05 P0 | Threat model STRIDE for booking, admin, payments, OTP, uploads, review threads, campaigns, public metadata, PWA and CI. Assess OWASP ASVS/API risks (BOLA, broken auth, resource consumption, SSRF, injection, mass assignment, XSS, CSRF). Use parameterized SQL, schema validation and output encoding. | Security test suite and authorized staging scans; no open confirmed critical/high exploitable issue. |
| FSEC06 P1 | HTTP headers and CSP audit: current production tenant CSP permits inline scripts/styles. Determine Next static export compatibility and required exceptions; migrate to hashes/nonces where feasible, report-only first. HSTS after full HTTPS/wildcard proof; no broad includeSubDomains until safe. | No CSP regressions across public/tenant/admin/PWA, report-only findings addressed, clickjacking/MIME/referrer/permissions policy tests. |
| FSEC07 P0 | Secret lifecycle: inventory AUTH/FINANCE/admin/PSP/SMS/MinIO/FCM/monitoring keys without values, least privilege, encrypted backups and independent recovery keys, rotation runbook, no accidental logs, container/runtime mounts or build args leakage. | Secret scan repo/history/images, rotation drill with ongoing session/financial recovery, credentials isolated staging/prod. |
| FSEC08 P1 | Privacy: define data inventory, purpose, consent, retention, operator access, exports/deletion, redaction/backup reapplication; legal/financial retention requires approved counsel. Never publish private notes, phone, KYC, receipts or customer data. | Data subject request fixture with scoped export, authorized removal/anonymization, no loss of protected financial obligations. |
| FSEC09 P1 | Supply chain: pinned supported Go/Node/Yarn/OS, lockfiles, action SHA pins, digest images, SBOM, dependency provenance, vulnerability triage (including dev/runtime distinction), secret scanning. | CI on changed dependencies, zero unresolved applicable critical/high without explicit reviewed time-limited exception. No blanket audit ignore. |

### G — Customer web, provider experience, PWA and design system

| Task | Requirements | Acceptance / evidence |
|---|---|---|
| G01 P1 | Inventory `web/app/*` route shells and `components/*` including landing, discover, profile, booking, auth, offers, wallet, provider setup/home/calendar/CRM/services/hours/reports/campaign/subscription. For every page specify loading/empty/error/offline/unauthorized/conflict/success states. | Real-browser E2E for every core journey; no dead buttons, mock content or invisible errors in production path. |
| G02 P1 | Consolidate repeated state into cohesive hooks/reducers and domain components. Large files (`booking/journey.tsx`, `public/business.tsx`, provider calendar, offers wizard) are candidates, not automatically defects. Keep command IDs stable, session fences and recovery. | Reduced duplication and measured render/bundle cost; all existing behavior/contract tests pass. No broad state-library rewrite. |
| G03 P1 | Network client: request dedup cancellation isolation, abort stale reads, typed retry classification, jittered bounded safe reads, original command key reuse for unknown mutations, status recovery instead of duplicate create. Invalidate only affected domain revisions. | Parallel read cancel; account switch; stale responses ignored; lost mutation response; reconnect; no retry storm. |
| G04 P2 | Build route budgets from existing `web/perf-budgets.json`, verify compressed export, profile bundle and long tasks. Lazy load calendar/portfolio/review/marketing/finance widgets; avoid route-wide heavy imports; use self-hosted fonts, responsive AVIF/WebP and explicit dimensions. | Existing budgets pass (no arbitrary rebaseline); p75 LCP/INP/CLS targets §7; test low-end Android and slow 4G, no layout jumps. |
| G05 P1 | Accessibility: Persian RTL, logical CSS, keyboard tab order, dialogs with focus return, labels, live announcements, non-color status, contrast, reduced motion, touch controls ≥44px target where feasible. Calendar drag has keyboard/button alternative. | Automated axe checks plus manual screen reader/keyboard, 200% zoom, narrow screens and dark mode. WCAG 2.2 AA target, documented exceptions. |
| G06 P1 | Provider onboarding: minimal required fields, autosave only safe draft data, completion checklist, real validation/public preview, preserve input on errors, explain publish/plan conditions. | New provider creates and publishes page, service and hours, books real fixture; interrupted setup resumes; no duplicate shop. |
| G07 P1 | Provider calendar/today/CRM: consistent live updates and time zones, high-density scrolling, conflict/undo UX only for reversible server commands, accessible reschedule, archived vs active client, secure contact imports, valid exports. | Large synthetic calendar and CRM, stale drag conflict, offline state, duplicate import/CSV injection test. |
| G08 P1 | PWA service worker `web/public/sw.js` and admin SW: versioned shell, old/new assets during rolling releases, network-only private/API writes, session-fenced offline projections, no tenant HTML/person-specific cache. Never background-sync money or booking writes silently. | Real Chrome/Firefox/WebKit where supported; offline upgrade, old tabs, account switch, clear/logout, expiration, corrupted shell, tenant isolation. |
| G09 P2 | Public discovery/profile: indexable canonical metadata, normalized Persian/Arabic characters/digits, relevant local search, public-only caching, accessible service list/reviews/gallery and nearest available time if reliable. No fake availability or unsupported ranking claims. | Real route metadata/OG/canonical/robots/sitemap tests; test published/unpublished and tenant alias; profile useful under poor connectivity. |
| G10 P2 | Design token governance: audit duplicated CSS across web/admin and project design reference; preserve Fire/smoke palette and typography; shared semantic token package or generated source only when it reduces drift. Avoid introducing third-party fonts/CDN dependency. | Visual regression of key screens light/dark/RTL, no conflicting token semantics, no new CSS budget breach. |
| G11 P2 | Marketing studio/share kit (`marketing-studio.tsx`, `share-kit.tsx`, `lib/marketing-kit.ts`, `lib/share-kit.ts`): ensure canonical server-attested destinations and profile/booking QR; printable vector QR with quiet zone, valid PDF xref, high contrast, physical scan tests and story 1080x1920 output (verify actual dimensions). | Scan both destinations from phone and real printed page, long Persian name/address, missing image/font, low-memory Safari/Android, download/print/share fallback, Pro expiry and rename. No untrusted arbitrary URL/HTML. |
| G12 P2 | UX instrumentation: trace funnel step, conflict/OTP failure, time-to-book, abandon, profile share/QR use; collect minimal aggregate data and exclude private contents. | Event schema/version, duplicate suppression, no phone/name/notes/tokens in events; documented metrics and privacy retention. |

### H — Admin console and operator workflows

| Task | Requirements | Acceptance / evidence |
|---|---|---|
| H01 P0 | Inspect `admin/app`, `components`, `lib`, roles and API. Map staff journeys: authentication, dashboards, directory, search, case queues, review moderation, offers, grants, referrals, finance/SMS and monitoring. Distinguish read-only from writes. | Admin matrix with role and scope, fixture browser flows for each operation. |
| H02 P1 | Replace accidental full-resource scans with server-side filtering/cursor pagination; sanitize CSV exports, per-column data permissions, bounded query/export. | 100k synthetic records; search/pagination p95; no hidden-data disclosure or spreadsheet formula execution. |
| H03 P1 | Case workflow: idempotent actions, evidence timeline, reason required, transition permissions, concurrent operator conflict, clear escalation, no destructive raw SQL or unsafe retries. | Two operators act simultaneously; audit trace links request/actor/reason; known vs unknown payment state shown. |
| H04 P1 | Operational dashboard: health vs degraded vs unavailable, queue backlog, finance discrepancy age, vendor status, backup freshness, deploy SHA, error budget; no invented status when telemetry unavailable. | Unreachable monitor renders explicit unavailable; alerts link runbooks; no customer PII in monitoring. |
| H05 P1 | Verify staff PWA and browser storage do not persist protected data, separate cookies/origin, session revocation, no cross-realm token use. | Shared-device logout/account switch, offline and browser cache inspection. |
| H06 P2 | Admin quality: accessible tables/dialogs, keyboard search, detail breadcrumbs, reliable filters, loading/empty/error and explicit destructive confirmation. | Visual/browser regression, workflow completion on typical operator viewport and mobile if supported. |

### I — Jobs, realtime, notifications, SMS and offers

| Task | Requirements | Acceptance / evidence |
|---|---|---|
| I01 P0 | Audit each job producer, lease and consumer (`postgres/jobs.go`, `jobs/worker.go`, money/campaign/notify/offers). Ensure transactional enqueue, stable dedupe IDs, fencing, bounded attempts, poison job dead state, unknown-kind compatibility and safe replay. | Kill worker before/after side effects; expired lease and two workers; one domain effect; redrive requires audited permission. |
| I02 P1 | Worker scaling: distinct priorities for finance/OTP/transactional vs marketing, bounded batch, jittered empty polling, per-provider budget, backoff and vendor circuit breakers; no starvation. | Backlog surge test, priority latency and oldest job alerts, graceful shutdown, DB pool remains available. |
| I03 P1 | Address F03: measure stream query cost and session revocation. Prefer per-replica shared listener/coalesced revision fanout (Postgres LISTEN/NOTIFY or Redis Pub/Sub as hint only), reconnect snapshot from durable source, periodic jittered fallback. Use per-principal limits and backpressure; no new broker unless benchmark warrants it. | 1k concurrent streams staged across replicas, revocation bound, reconnect after dropped invalidation/worker restart, no cross-realm events, no query amplification. |
| I04 P1 | Notification consistency: inbox authoritative, websocket/SSE/poll fallback, dedupe IDs, browser visibility-aware refresh, reconnect jitter, heartbeat aligned with proxy deadlines, permission-safe FCM push. | Network drops, duplicate event, account switching, missing push, stale cache; critical booking state always converges from API. |
| I05 P0 | Kavenegar OTP/transactional/marketing separate purpose, consent at queue and send, unsubscribe cannot be overridden, precise Unicode segmentation, budget reserve/debit/release, acceptance vs delivery distinction, uncertain vendor submission review. | Replay and duplicate callback, unsubscribed at send, vendor timeout/process death, quota boundary, no unwanted SMS or double debit. |
| I06 P1 | Offer engine: stable eligibility based on actual available slots, entitlement/expiry/budget, atomic redemption and booking lock ordering, campaign attribution and accurate reporting. | Concurrent last coupon/slot, changed services, expired offer, cancellation, duplicate redemption, private CRM segment isolation. |
| I07 P2 | Notifications UX and preferences: clear severity, in-app fallback and consent controls; marketing is not operational notification. Retry/recovery visible without misleading delivered status. | Real fixture journeys plus consenting handset acceptance when authorized. |

### J — Media, reviews, public content and SEO

| Task | Requirements | Acceptance / evidence |
|---|---|---|
| J01 P0 | `internal/media/*`, `httpapi/media.go`, object-storage overlay: auth before upload/read, content sniff, safe image decoder limits, maximum dimensions/pixels/size, reject SVG/scripts if not explicitly sanitized, random object keys, no path traversal/SSRF, strip sensitive metadata, private attachments. | Malformed/polyglot/oversize/decompression bomb fixtures, cross-tenant download, orphan cleanup race, authorization after unpublish. |
| J02 P1 | Reliable object lifecycle: DB metadata vs storage write failure, compensating deletion, orphan GC with grace period and backup protection, object checksums, bounded signed URL lifetime where used, restore consistency. | Storage outage/partial upload/retry and backup/restore; no deletion of referenced media. |
| J03 P2 | Responsive thumbnails/variants, lazy gallery loading, immutable cache only on content-hashed public media; no external runtime dependencies for core site. | Smaller bytes and p75 LCP improvement; verify old version cache and private-object no-store. |
| J04 P1 | Reviews/comments/threads/rating: verified appointment linkage where contract requires, unique rating, moderation, ownership, abuse/report rate limits, output encoding, notifications without leaks. | Cross-tenant/duplicate rating, spam, script text, deletion/moderation, revoked session, public visibility rules. |
| J05 P2 | Metadata and SEO across apex/legacy/Pro hostname: canonical/robots/sitemap, preserve links and QR destinations, correct status for unknown/unpublished domains, structured data from real public fields only. | Crawl fixture with canonical consistency; no private data in OG/JSON-LD; no redirect loops or open redirect. |

### K — Hosting, Docker, deployment, DNS and Iran network reliability

| Task | Requirements | Acceptance / evidence |
|---|---|---|
| K01 P0 | Reconcile `compose.yaml`, `compose.server.yaml`, `compose.finance.yaml`, `compose.monitoring.yaml`, `deploy/production/compose.yaml`, MinIO overlays and server scripts. Define one supported production entry point and explicit dev/test alternatives; check effective merged config without printing secrets. Retire or clearly label legacy interrupting deploy path F01. | Document actual topology and supported commands; validate each Compose combination; no accidental exposed ports, duplicate workers, wrong database/volume, mismatched image. |
| K02 P0 | Adopt/verify existing A/B API/admin topology for routine releases; health-gated upstream switching, drain old sessions/streams, immutable matched image pair, backward-compatible schema, release locking. Serve compatible hashed static chunks across the deployment window; account for service-worker versions and old HTML. | Continuous traffic during rolling rollout and binary rollback: no failed valid booking/finance request caused by release, no lost accepted writes, old tabs remain usable. Report interruptions honestly. |
| K03 P1 | Container hardening: non-root user, read-only rootfs and bounded tmpfs, `cap_drop: ALL`, no-new-privileges, PID/CPU/memory limits, private networks, minimal images and digests, log rotation, restart/watchdog, init, health probes. Ensure worker exit/crash alerts and deterministic restart policy. | Inspect built image and effective runtime, scan vulnerabilities, kill replica/worker, OOM staging test; health and resource limits behave as designed. |
| K04 P0 | Ingress routing: separate apex, tenant, admin, api and legacy www; exact Host allowlist, trusted proxy boundaries, TLS termination and real client IP; deny unknown SNI/hosts where safe; no user-controlled forwarded headers. Restrict staff surface per approved access policy. | Nginx config verification and host/origin matrix, including malicious forwarded headers; no cross-tenant redirects or cache collisions. |
| K05 P1 | Iran connectivity investigation (see §6): diagnose actual path before selecting CDN/DNS change. Validate apex, www, api, admin and wildcard TLS on Iranian ISPs with VPN off/on. Baseline direct origin vs CDN through authorized diagnostics. | Reproducible DNS/TCP/TLS/HTTP timing, route failure mode, safe tested rollback; no unsupported claim that CDN or app is the root cause. |
| K06 P1 | Proxy tuning: classify static, HTML, API, upload and stream paths. Compression and immutable asset caching, bounded buffers, upstream keepalive, SSE no buffering, correct timeout hierarchy, do not enable retries of non-idempotent upstream requests. | Staged slow network, upload, long stream, cache header, timeout and rolling deployment tests; no duplicate mutations caused by retry. |
| K07 P0 | DNS/TLS: controlled authoritative zone, DNSSEC chain and DS verification, wildcard DNS and certificate SAN/renewal, CAA, reserved names, IPv4/IPv6 reachability. Certificate issuance and renewal monitoring. Never change nameservers/DS/certs in production without approved staged cutover. | External resolvers, domestic networks, certificate chain/expiry, wildcard-host test, documented DNS rollback including TTL/negative-cache considerations. |
| K08 P1 | Egress resilience: map PSP/SMS/push/registry/monitoring routes from Iran, approved domestic mirror and digest verification, explicit vendor timeouts and availability metrics. Don't fail core browse on nonessential provider outage. | Stub vendor downtime, DNS failure and network partition, controlled backoff, queue preservation and operator alerts. |
| K09 P1 | Capacity sizing: measure memory/CPU/IO contention including PostgreSQL, Redis, MinIO, app/admin, workers and monitoring; preserve headroom; separate monitoring volume and limits. Tune only against observed resource bottlenecks. | Load/soak with host metrics and cost notes; no sustained swap/thrash, OOM, disk full or DB exhaustion. |
| K10 P1 | Disaster recovery and HA roadmap: single-server replicas mitigate process/release failure only. For infrastructure-grade HA add independent host/failure domain, redundant ingress, replicated PostgreSQL with fenced failover, independent storage and object recovery, reliable backups. No split-brain or unattended failover without rehearsal. | Stage-specific availability claim supported by failure injection and recovery time; owner approves extra infra cost. |

### L — Backups, recovery, monitoring and incident management

| Task | Requirements | Acceptance / evidence |
|---|---|---|
| L01 P0 | Verify `deploy/production/backup.sh`, `backup-crypto.sh`, `restore-drill.sh`, MinIO backup, cron and retention. Use encrypted off-host copy (independent failure domain and credentials), authenticated checksum, DB + object manifest + protected config and key recovery. Protect local permissions; do not keep plaintext snapshots. | Restore isolated environment using independent operator credentials; media and financial integrity checks; prove backup not merely present but restorable. |
| L02 P0 | Implement/verify PITR with PostgreSQL WAL archive if required by RPO, test recover to specific time; record backup encryption-key escrow/rotation. Ensure restore does not overwrite unknown completed external payments. | Measured data loss and recovery time; reconciliation of PSP, SMS and finance after simulated recovery; documented operator runbook. |
| L03 P1 | Monitoring: read `compose.monitoring.yaml`, `deploy/monitoring/*`, production collectors and watchdog. Expose bounded-cardinality route/role/status metrics and traces; request correlation with jobs and vendor refs (redacted), structured logs. Keep telemetry private. | Trace one synthetic booking across API/DB/job/vendor; no PII/secret in logs/labels; dashboards for latency/errors/traffic/saturation. |
| L04 P1 | Alerts: multi-window SLO burn, API/DB down, pool/CPU/disk/memory, queue age and dead jobs, holds expiry, PSP unknown outcome and reconciliation discrepancies, SMS provider errors, TLS expiry, backup/off-host failure, replica imbalance. | Alert-rule tests and controlled fire drill, alert reaches responsible human, runbook contains mitigation/recovery and severity. |
| L05 P1 | Synthetic monitoring from domestic ISP and independent external point: public profile, availability, controlled synthetic OTP/booking without real vendor effects, wildcard host, health and static assets. Separate service uptime from vendor success. | At least two vantage points, detect route-specific failure, no production side effects, time-series uptime and latency evidence. |
| L06 P1 | Incident lifecycle: named on-call and escalation, severity, rollback/disable admission only, preserve recovery workers, status communication, evidence timeline, blameless postmortem and corrective action. | Tabletop incident covering DB loss, CDN failure and ambiguous payout; operator can execute documented safe recovery. |

### M — Test engineering, CI/CD and quality gates

| Task | Requirements | Acceptance / evidence |
|---|---|---|
| M01 P0 | Audit current `.github/workflows/mvp.yml`, Make targets and all test configs. Protect `dev`/release branch with required CI, reviews and signed or traceable immutable builds; confirm applicable rulesets. Keep checks mandatory on latest commit. | Required checks verified, PR cannot merge with failing checks under agreed policy, build artifacts tied to commit. |
| M02 P1 | Unit + integration + E2E balance: test pure domain invariants, real Postgres constraints, fake external adapters and real cross-role journeys. Cover failure branches, not coverage gaming. Target ≥80% Go statement coverage overall and ≥90% changed critical domain logic where achievable; report actual coverage and justify exclusions. | Coverage report with per-package risk, test names and no silent skips; existing tests preserved. Thresholds are proposed engineering gates, not current measurements. |
| M03 P0 | Add concurrency/property/fuzz and chaos suites: double booking, duplicate payment, wallet races, state transitions, timezone conversion, malformed JSON/inputs/media, two workers, expired lease, process death, rollback and old/new versions. | Invariant failures = zero in defined reproducible scenarios; fixed random seed captured when failing; repeat race suite. |
| M04 P1 | Browser matrix: chromium, WebKit, Firefox as supported, Android physical device and iOS Safari acceptance, RTL/dark/low-memory/offline/slow network, PWA install/upgrade. Avoid sleeps; use deterministic clocks and fixture data. | Core journey suite green; flaky test quarantine only with named owner, deadline and alternative blocking coverage. |
| M05 P1 | CI improvements: parallel independent jobs, dependency caching keyed by lock, reproducible clean builds, scan SBOM/images, secret scan, contract checks and artifact upload. Keep slow nightly/extended tests separate but required for release if risk warrants. | CI runtime and cache hit baseline; no quality gate removed for speed; signed/verified artifact provenance where feasible. |
| M06 P1 | Load/soak/failover tests (§7) on isolated representative topology using k6 or equivalent; no public load test without operator authorization. Seed realistic volume and tenant skew. | Raw results, traffic shape, system specs, p50/p95/p99, errors and invariants; no test claims from synthetic assumptions. |
| M07 P1 | Test data governance: synthetic people/phones/IBAN, fake credentials, fixture resets isolated per suite, clean test services and deterministic migration fixtures. Redact artifacts. | CI leak scan, no external vendor calls, reliable rerun from fresh checkout. |
| M08 P2 | Developer experience: one documented setup, reproducible tooling, local fixture targets, lint/format and preflight scripts, targeted test commands; eliminate stale duplicated docs and release entry points after audit. | New engineer reproduces build/test from clean environment following README; all supported commands documented and versioned. |

## 6. Iran-first networking: diagnosis and implementation procedure

Founder context indicates the platform is intended for Iranian users and hosted in Iran; recent connectivity concern concerns traffic reaching European CDN edges and returning to Iran, with VPN improving results. These are reported symptoms, not measured evidence for this SHA. A frontend deployment could also change bundle/asset size, static export path, origin routing, headers, service-worker caches, endpoint dependencies or HTTP protocol behavior. Do not select one cause before measuring.

1. Record currently deployed SHA/image IDs, before/after release diff, effective Nginx config, current DNS/DNSSEC and TLS chain. Establish which names/paths fail and whether the problem is navigation, OTP, availability, media, payment, JS assets or service worker. Distinguish apex and tenant.
2. Obtain authorized probes from MCI, Irancell, fixed-line and ideally another domestic network, with VPN off and on, plus one international control. Collect DNS answers/latency (A, AAAA, CNAME, DS), TCP connect, TLS handshake, HTTP TTFB, transfer time, errors, route where measurable, IPv4/IPv6 and HTTP/2 vs HTTP/1.1. Repeat at peak and nonpeak, no real user data. Check external dependencies and resolved addresses; traceroute alone does not establish CDN routing.
3. Compare CDN endpoint with origin using a protected authorized test hostname or `curl --resolve` while preserving Host/SNI and authentication. Do not expose origin publicly just to test. Record cache headers, response sizes, DNS TTL, proxy status, CDN edge evidence, origin request ID and upstream timings. Compare identical paths, including old and new builds and SW disabled in a clean browser profile.
4. Identify bottleneck: invalid DNS/DNSSEC, unreachable IPv6, TLS chain/wildcard mismatch, external edge hairpin, origin firewall/proxy trust, oversized bundles, wrong routing, upstream saturation, stale service worker, third-party asset failures, or vendor-specific outages. Each diagnosis requires evidence and a falsifiable alternative.
5. Choose smallest change: correct DNS/cert/header/route, repair origin or optimize bundle; evaluate domestic CDN or DNS-only routing only if tests justify it and security/DDOS exposure is controlled. A split routing scheme requires trusted health checks, supported routing policies, cache isolation, certificate continuity and a rollback. Do not create self-hosted authoritative DNS as a reliability shortcut; single-server nameservers share the failure domain. Keep public API and admin isolation intact.
6. Canary via test domain/approved small cohort, compare before/after latency and errors from domestic networks, confirm booking/payments and cross-host isolation, and only then promote. Document TTL, rollback, who controls DNS, and how to recover if domestic/foreign connectivity differs. Do not change registrar, CDN, DNSSEC DS or production records as part of this engineering task without approval.

## 7. Measurable quality targets and capacity plan

These are **proposed initial engineering SLOs**, not measured existing performance or promises. Establish actual hardware/traffic and baseline first; if a target is infeasible, record evidence, tradeoff, new target and founder approval rather than inventing results. Count eligible requests consistently, and distinguish expected domain conflicts/validation from server failures; do not hide 429 overload or user-facing timeout failures.

| Metric | Proposed target / definition |
|---|---|
| Availability | 99.9% monthly core journey availability, measured externally including origin/edge and planned release interruptions (~43.2 minutes error budget in a 30-day month). Single host cannot provide a defensible hardware HA guarantee. |
| Correctness | Zero confirmed overlapping capacity reservations, cross-tenant data exposure, negative spendable balance or duplicate financial posting in the defined invariant suites and monitored production events. Any observed breach is P0. |
| Core API latency | p95 public profile/read ≤250 ms, availability ≤350 ms, booking mutation ≤500 ms, p99 ≤1.5 s at target load, measured origin-side excluding separately reported vendor wait. Domestic end-to-end budgets calibrated by baseline. |
| Browser | p75 LCP ≤2.5 s, INP ≤200 ms, CLS ≤0.1 on representative mobile visits; keep per-route compressed bundle ceilings and publish network profile. These are quality targets, not universal promises on weak networks. |
| Errors | <0.1% unexpected 5xx/transport errors in nominal sustained load; rate-limit overload explicitly and record saturation. Expected booking conflicts are separately reported. |
| Notification | p95 in-app invalidation ≤3 s after commit when connected; eventual convergence after reconnect; transactional SMS vendor acceptance/delivery separately reported. |
| Durable jobs | Critical ready work p95 age ≤30 s at nominal load; booking hold cleanup p99 within 60 s of expiry (expired holds already rejected/filtered); finance unknown outcomes reviewed by defined operator SLA. |
| Recovery | Initial target RPO ≤15 min and RTO ≤60 min for core data; requires WAL/off-host replication or backup evidence, realistic restore and finance reconciliation. Until proved, report actual RPO/RTO and no claim. |
| Capacity | 1,000 concurrent simulated active users as requested planning envelope, separately test 1,000 connected streams and hot-tenant contention. Concurrency is not requests/sec; certify actual mix and throughput. |
| Releases | No observed failed valid request or lost acknowledged command due to tested rolling deploy/rollback; mixed version support and asset compatibility proven. |

### 7.1 Workload profile

Seed tiered synthetic datasets (100, 1,000 and 10,000 businesses; realistic services and working hours; representative 30/90/365-day booking history; many clients/reviews/jobs). Adjust cardinality based on actual anonymized aggregate counts. Include busy businesses, empty businesses, unpublished/expired Pro and high-contention same-slot cases. Starting workload hypothesis (not actual traffic): 40% public catalogue/profile, 25% availability, 10% authenticated dashboard/calendar, 10% booking/hold/confirm/request, 5% auth, 5% wallet/payment simulator, 5% notifications/other. Run connected stream workload separately and combined. Do not execute real SMS or payments. Use arrival-rate tests as well as closed virtual-user model; report think time, RPS, connections and errors.

| Test | Procedure and pass conditions |
|---|---|
| Baseline | 10/50/100 VUs, warm and cold cache; capture origin and domestic timing, DB plans and resource utilization. |
| Ramp | 100 → 250 → 500 → 1,000 active simulated users; hold each step long enough for steady state; find bottleneck and saturation, not simply max accepted connections. |
| Sustained | 1,000 users for ≥30 min if hardware can safely support it; meet agreed p95/p99, errors and invariants. Separately test 1,000 connected streams; if combined load is not supported, report exact limitation. |
| Spike | Abrupt 2× verified sustainable arrival rate for bounded duration; load shed safely, no cascading failure, recover quickly. |
| Soak | 6–12 hours staging at measured normal load; stable heap, goroutines, DB pool, storage, queue age and resource headroom. |
| Chaos | Kill one API/admin replica, worker restart, Redis loss, vendor delay/timeout, object-storage failure, slow DB, dropped websocket and mixed-version deploy. Test fault isolation and recovery. DB/host failover only where isolated topology supports it. |
| Contention | Simultaneous holds, approvals, cancellation/reschedule, offer redemption, subscription capture, wallet spend and payout on same resources; verify SQL invariants after every run. |
| Security | Authorized staging abuse scenarios; OTP limits, malformed host and cross-tenant request, review/media spam, admin scope, replay and privacy. No uncontrolled production scanning. |

Collect environment, exact git SHA, fixture version, test script, test duration, seed, raw latency histograms, throughput, server/DB/queue metrics, error classification, before/after and bottleneck. Use regression thresholds based on comparable hardware. Never substitute a theoretical throughput estimate for measured capacity.

## 8. Execution order, dependencies and agent orchestration

Each wave produces reviewable commits and updates this document and audit ledger. Use an orchestrator to allocate disjoint paths and merge after contract review. A full checkout, reproducible fixtures, required tools and enough time are prerequisites; no estimate is presented as a guarantee.

| Wave | Owner(s) and tasks | Exit gate |
|---|---|---|
| A — Discovery | Lead + all domain reviewers: A01–A05, current CI and release docs | Entire tree ledger complete, baseline evidence, current SHA and policy map. |
| 1 — Correctness and critical risk | Booking/DB/finance/security: C01–02, D01–03/05, E01–05, FSEC01–05/07, I01/I05, J01 | Critical invariant, auth, finance and migration suites green; confirmed P0 fixed or blocked with owner, no release if unresolved. |
| 2 — Deployment and recovery | Platform/ops: K01–04/07, L01–02, M01, C08; coordinate migration owner | Staging rolling release/rollback and isolated restore demonstrated, actual production topology known or blocker logged. |
| 3 — Reliability and performance | API/DB/worker/platform: B01–06, C03–07, D04/06/07, I02–04/06, K05–10, L03–06, M06 | Load and fault tests, measured bottlenecks corrected, Iran connectivity diagnosis, SLO telemetry. |
| 4 — Experience and operator quality | Web/admin/media: G01–12, H01–06, J02–05, E06–07, I07, D08, FSEC06/08/09 | Customer/provider/admin end-to-end, accessibility, offline and real mobile checks; no budget regressions. |
| 5 — Certification | Lead/QA/release: M02–08, full regression, operator live gates E08 | Complete evidence packet, explicitly authorized canary and rollback; otherwise a release candidate only. |
| Later — Product evolution | D09 and separately approved roadmap | Product decision and separate acceptance. No automatic multi-resource migration or new charges. |

### 8.1 Parallel worktree ownership

- Lead / integrator owns this specification, audit ledger, shared ADRs, API contract changes, root workflow integration and conflict resolution.
- DB/booking agent: `api/internal/shop`, scheduling-related migrations and tests; coordinates with money and offers before any lock/constraint change.
- Finance/commerce agent: `api/internal/money`, `subscription`, relevant finance docs/tests; shared migration allocator controlled by lead.
- Identity/security/admin backend agent: auth, `identity`, `admin`, security middleware and role/host review; media authorization coordinated.
- Worker/notifications agent: `postgres/jobs`, `jobs`, `notify`, `sms`, `campaign`, push, stream fanout; finance worker contracts coordinated.
- Web agent: `web/` route/component/client/SW, performance and real browser tests; no silent API contract changes.
- Admin UI agent: `admin/`; shares role/API contract with security agent.
- Platform agent: `deploy/`, Compose, Docker, backup/monitoring, release and network diagnostics; no live changes without operator.
- QA/reviewer: independent invariant, integration, load, security and accessibility review; does not mark unexecuted tests passed.

Parallelism is optional; do not assume unavailable multi-agent runtimes can be spawned. For schema, shared contracts and cross-cutting configuration, nominate a single owner and review queue. Never let multiple agents assign the same migration number. Each worktree must be rebased or merged onto integration baseline before final evidence. Make small scoped PRs with behavior tests and rollback steps.

### 8.2 Required task record template

```yaml
id: D02
status: open
baseline_sha: <actual>
priority: P0
finding_kind: confirmed | hypothesis | existing-verified | external-gate
paths: []
evidence: []
reproduction: <exact commands and expected/actual>
implementation: <minimal change>
constraints: [tenant-isolation, financial-integrity, compatibility]
acceptance: []
verification:
  commands: []
  results: []
  artifacts: []
  environment: <actual>
rollback: <safe binary/flag/forward-fix procedure>
residual_risk: <explicit>
owner: <named role>
reviewer: <named role>
```

A verified existing feature needs actual evidence rather than unnecessary code edits. A blocked task needs precise missing access/approval/vendor capability, owner and required proof. A failed task remains open.

## 9. Final release definition of done

Release candidate is complete only when all of the following hold:

- Every tracked source file at the actual baseline and every new file accounted for; route, table, worker, dependency, role and journey inventories complete. The audit ledger and this master specification reflect final commit SHA.
- No unresolved P0 findings. P1 defects fixed and tested or have explicit approved risk acceptance with expiry; no waived tenant/security/financial integrity violation. P2/P3 can be deferred only with reason, evidence and owner.
- Existing Go race/vet, unit, DB integration, OpenAPI/contract, lint/typecheck/build, export budgets, web/admin browser and new failure tests pass on final commit. CI check URLs and exact test output retained. No unexplained skipped or flaky critical tests.
- Realistic capacity test, continuous rollout, rollback and isolated recovery evidence; report actual RPO/RTO and actual supported concurrency. External SLO monitoring and alerting active where released. Single-host limitations stated.
- All money/SMS admission switches preserve existing recovery; real operator/vendor/handset tests completed only with authorization; no payment/OTP certification inferred from mocks. Policy decisions signed and feature flags documented.
- Customer booking from profile to receipt, provider setup to booking handling/settlement, CRM/calendar/report, subscription/custom subdomain/share QR, admin moderation/financial operations verified under supported configurations. Persian mobile UX and WCAG target documented.
- Security reviewer signs endpoint scope, private cache/storage, host boundary, secrets, supply chain and critical/high vulnerability disposition. Privacy policy and retention gates accepted by appropriate owner.
- Actual production image and active configuration match candidate release evidence before promotion. Canary and rollback commands are validated. Founder/release operator explicitly authorizes production rollout; agent stops at reviewed release candidate if approval/access is missing.

## 10. Decision register (do not guess)

| Decision | Default until approved |
|---|---|
| Booking fees, commissions, deposit minimum and cancellation/no-show charges | Preserve actual versioned current policy; older external revenue document is not a new implementation order. Do not add a penalty/fee or alter user funds. |
| Disputes and correction authority | Keep current audited operator recovery; no arbitrary transfer or clawback; founder/finance/legal approval required for changes. |
| Pro/Basic catalogue and entitlement | Preserve latest catalogue and feature-flag settings; validate historical grants and current sales policy. |
| Staff and multi-branch scheduling | Remain within current solo resource contract; design only after explicit scope approval. |
| Production availability/RPO/RTO/load | Proposed §7 targets, calibrated by actual measurements. True host/DB HA may require more budget and independent failure domains. |
| CDN, authoritative DNS, DNSSEC and routing | Diagnose and recommend; no unapproved live changes. |
| Data retention/legal obligations | Privacy/finance owners must approve retention and deletion exemptions. |
| External providers and live payment/SMS | Keep admission defaults and recovery controls; no real charge/send without explicit controlled approval. |
| AI assistant or new growth features | Separate product roadmap; not required for engineering hardening. |

## 11. Reference index (in-repository; pinned commit)

- [Repository baseline](https://github.com/vaghty/barbers/tree/b7e59107a5308ea25e8ea3ec4e5bdfac1f4fa3e1), [README](https://github.com/vaghty/barbers/blob/b7e59107a5308ea25e8ea3ec4e5bdfac1f4fa3e1/README.md).
- `docs/v1.0/contract.md`, `tasks.md`, `production-runbook.md`, `security-boundaries.md`, `worker-safety.md`, `verification.md`, `state.json` — current/historical contract, tasks and evidence; inspect status rather than assume completion.
- `docs/free-wallet-sms.md`, `docs/vandar/`, `docs/kavenegar/`, `docs/pro-commerce/` — finance/SMS and subscription policy, local/live acceptance.
- `docs/gtm-v1/`, `docs/booking-portfolio-reviews/`, `docs/provider-experience/`, `docs/loading-and-state.md`, `docs/performance-frontend.md`, `web/perf-budgets.json` — product and UX constraints and budgets.
- `docs/gtm-v1/pro-custom-subdomains.md` — new hostname and marketing kit contract/gates.
- `docs/audit-2026-11-09/` — historical source/deployment/load evidence, not proof of current readiness.
- `admin/docs/` — staff scope, API, architecture and operator tests.
- `api/openapi.json`, `admin/docs/openapi.json`, `api/migrations/`, `.github/workflows/mvp.yml`, `deploy/production/` — actual contracts, schema, CI and deploy paths.

### Closing directive

Start with Phase A. Update the same specification with the exhaustive file-by-file audit results, including the path-specific fixes not yet discoverable from the targeted review. Then execute in risk order, preserve the current product and its financial data, demonstrate measurable improvements, and stop at an independently verified release candidate until real-world approvals are obtained. The objective is a resilient booking platform, not the greatest possible number of code changes.

## 12. Phase A execution checkpoint — 2026-12-06

This is an evidence update to the original master specification, not a separate
product plan. The Astra Ultra lead ran five Sol Ultra domain reviewers. Counts
below are explicit coverage, not an assurance of correctness.

| Gate | Verified at this checkpoint | Still open |
|---|---|---|
| A01 | Latest remote `dev` matched the pinned commit. Native private git fetch lacked credentials; exact GitHub blob bytes, file modes, the tree and the signed commit object were reconstructed and independently hash-matched in a shallow local checkout. `git rev-parse HEAD`: `b7e59107a5308ea25e8ea3ec4e5bdfac1f4fa3e1`; `git write-tree`: `610cec0294d5f928ab8ea0386bea5d3b4494930c`; `git ls-files -z`: 1,224. Zero blob mismatches. | All paths are accounted for: **1,116 full semantic reviews**, 8 partial, 31 structural-only, 69 binary integrity/format checks, 0 inventory-only. Do not equate SHA match, syntax pass, a source excerpt, or image decoding with a full review. Native authenticated history and unresolved licensing provenance are not certified. |
| A02 | Reviewed authority for Basic/Pro, money, scheduling/tenant identity, offline views and release scope. Domain and route maps are linked below. | Finish semantic, authorization and data-flow coverage for the remaining files, then reconcile every public or staff route, query, mutation and journey. |
| A03 | Exact-commit [dev CI](https://github.com/vaghty/barbers/actions/runs/47678494618) passed all four jobs. New local immutable install, build, type-check, tests, vet, export verification and admin checks passed. New local Pg17.12 suite passed 1,297 test/subtest events; MinIO migration/video fixture skipped. | Exact local Chromium download failed; stock browser suite not certified locally (repository requires CI/operator-started app). Isolated browser observations are separately recorded, never a stand-in for the prescribed toolchain. Build image SBOM and realistic load/recovery remain unverified. Local race result: 1,297 passing test/subtest events, 55.2% statements, original single MinIO skip explicitly retained; separately passed using the CI Moto-compatible fake. See the baseline check table. |
| A04 | Fresh public cloud Google and Cloudflare answers authenticate the apex; registry DS presents algorithm 13. Verisign still lists mixed delegation while validated child NS answers name Cloudflare only. Google API A/AAAA and admin AAAA returned SERVFAIL; random wildcard A/AAAA returned no validated address. Public proxy HEAD reached apex/admin, redirected www, returned API root 404 and wildcard 503. | **blocked-external** for authorized live host configuration and logs, origin/wildcard certificate chain, Iranian ISP access without VPN, vendor activity, offline restore custody and live release sign-off. Public edge responses are not origin TLS or carrier evidence. No live settings changed. |
| A05 | Verified findings and high-risk hypotheses are separated below and in the reviewed risk register. | Keep P0s open until scoped tests prove fixes or exact missing evidence is supplied. All baseline sources are accounted for; the unrestricted/live acceptance gates are **not closed**. |

### Newly verified findings and sequence

1. **D05 (P0) – provider rescheduling policy mismatch.** Existing contract requires
   before-start moves. `api/internal/shop/operations.go:112–132` checks proposed
   time but not the original start. In disposable PostgreSQL, the valid future
   control succeeded and the past-start original was incorrectly moved. No
   production incident inferred. Wave 1 regression: deny after start, keep the
   original slot and funds, retain allowed/idempotent future moves.
2. **E03/E04 (P0) – source-confirmed reconciliation gaps.** Statement comparison
   is not two-way; a scheduled run does not expose the detail report, and
   existing runbooks disagree about operator behavior. This is not evidence
   of a financial loss or real vendor operation. Resolve using only synthetic
   fixtures and reviewed owner policy.
3. **C06/F04 (P1) – cache cancellation coupling.** Two ordinary callers under
   an isolated Go race fixture reproduced the second caller inheriting the
   first caller's cancellation. The no-cancel control passed. Measure a
   bounded fix in Wave 3; preserve caller deadlines and tenant scoped keys.
4. **C05/F07 (P1) – readiness round trips.** Five isolated Pg probes each made
   63 checksum reads; tracer timings were 10.1–25.9 ms, not production
   latency. Retain fail-closed missing/mismatched checksums when optimizing.
5. **D07 (P1) – historical Tehran civil-time boundary mismatch.** A synthetic
   2022-03-22 reporting case included an hour from the next day; the modern
   control passed. No live reports or user data were examined.
6. **B02/H01 and G08 (P1) – contract and compatibility gaps.** Seven staff route
   registrations lack matching contract operations after method-aware
   comparison. The dev/anonymous offline profile rules handle historical
   underscore labels but not the current hyphenated label in a synthetic
   comparison; this does not establish a Go production routing failure.

Keep §8 dependency order after this checkpoint. All 99 rows and acceptance
texts are preserved, with later waves not marked complete. Do not interpret
local source analysis or the old green CI run as acceptance for an unbuilt
change or as rollout permission.

### Evidence files checked into this branch

- [Per-file audit ledger](engineering-audit/phase-a/file-audit-ledger.csv), [binary validation](engineering-audit/phase-a/binary-validation.tsv), [format validation](engineering-audit/phase-a/structural-validation.csv).
- [Requirement and acceptance trace](engineering-audit/phase-a/work-package-trace.csv), [risk and authority register](engineering-audit/phase-a/risk-register.md).
- [Local commands and results](engineering-audit/phase-a/baseline-checks.json), [exact-commit CI job/step results](engineering-audit/phase-a/ci-47678494618-jobs.json).
- [Route-contract map](engineering-audit/phase-a/routes-contract.jsonl), [finance and jobs](engineering-audit/phase-a/finance-and-jobs-map.md), [operations](engineering-audit/phase-a/operations-map.md), [profile route parity](engineering-audit/phase-a/profile-route-parity.json).
- [Public DNS observations](engineering-audit/phase-a/public-dns.json), [public HTTPS observations](engineering-audit/phase-a/public-https.txt). No production secrets or customer data were used.

### Supplemental evidence at this checkpoint

- [Additional isolated verification](engineering-audit/phase-a/isolated-verification.md):
  three 100-way same-slot attempts across two independent PG pools, exactly
  one winner and one persisted capacity record in each; SQL restore fixture
  passed on loopback. Off-host restore, multiple application replicas and
  capacity SLO remain open.
- [Data and scheduling map](engineering-audit/phase-a/data-scheduling-map.md),
  [API and staff map](engineering-audit/phase-a/api-staff-map.md),
  [web scope](engineering-audit/phase-a/web-journeys-map.md), and
  [package dependencies](engineering-audit/phase-a/package-dependencies.tsv).
- Runtime-observed on synthetic local source only: a full-price fractional
  Rial default left the review step disabled
  ([fixture](engineering-audit/phase-a/fractional-booking-check.json));
  closing a dirty provider media composer invoked upload/publish code without
  explicit save ([fixture](engineering-audit/phase-a/media-close-check.json)).
  No real payment, upload or publication occurred. An additional
  [source trace](engineering-audit/phase-a/review-dialog-source-trace.md)
  tracks dialog close routes that discard an in-memory retry reference.
- Ops source mismatch: `docs/production/OPERATIONS.md:123–145` cites
  `deploy/production/release.sh` and `deploy/production/rollback.sh`, which
  are absent in the pinned tree. Confirm a tested, current release path
  with the operator; no inferred replacement command has run.
- GitHub reported classic protection off for `dev`; effective organization
  rulesets could not be established through the available read endpoint.
  Do not claim required-merge enforcement or change repository settings on
  that evidence alone.

All remaining rows have an explicit classification in the file ledger.
A generated/source-derived index, test inventory, local race pass or partial
provider probe is never silently promoted to full acceptance.

- **Receipt routing reproduced in an isolated fixture:** past request receipt routing
  can enter the new-booking redirect when a tenant lapses; the dispatcher
  checks only the appointment `id` and not the owned `request` mode
  (`api/main.go:336–360,466–473`, `api/internal/httpapi/site.go:200–206`).
  A Go overlay on the ordinary tenant fixture returned a 307 that dropped
  the request selector on lapse and another 307 that dropped custom mode
  on the apex redirect. No private records were accessed. The agent wallet GET, not the overview GET, is the one
  with conditional wallet provisioning or earned-internal-credit posting.
- [Staff contract structure](engineering-audit/phase-a/admin-contract-structural-summary.json)
  has 43 documented operations and 31 named schemas (226 local references
  resolve); 13 non-login operations omit an explicit security declaration
  in this document. This is a documentation gap, not proof of missing
  runtime authorization. [Staff journeys](engineering-audit/phase-a/staff-journeys.md)
  and [browser fixture source scope](engineering-audit/phase-a/browser-fixture-scope.md)
  distinguish code inventory from execution and applicable permissions.
- An [audit-branch-only CI job](../.github/workflows/phase-a-sbom.yml) is
  configured to build the pinned baseline runtime/admin images and publish
  CycloneDX plus advisory evidence. [Run 47689824801](https://github.com/vaghty/barbers/actions/runs/47689824801)
  and the concurrent [audit-branch CI](https://github.com/vaghty/barbers/actions/runs/47689824735)
  failed before steps started; GitHub reported all included organization
  Actions minutes consumed. No SBOM was verified and no billing was changed.


### Phase A handoff: development proceeds without hosted CI

At the owner's direction, isolated Wave 1 development proceeds without GitHub
Actions. That does not change any acceptance target and does not authorize
a merge or release. The exact baseline passed earlier CI; a new implementation
commit must not inherit that green status. Use isolated negative controls,
race, review and explicit unexecuted cases for the current candidate.
Missing live access and image evidence remain recorded as blocked-external.

- [Final per-path classification](engineering-audit/phase-a/phase-a-coverage-status.json)
  explains why deliberately partial sources are not represented as fully
  reviewed. Archived generated outputs and contract registries have
  structural, not runtime conformance, evidence.
- [Schema authority](engineering-audit/phase-a/table-authority-map.md),
  [SQL call boundaries](engineering-audit/phase-a/api-sql-boundaries.md),
  [route-to-journey map](engineering-audit/phase-a/route-journey-boundaries.md),
  [main OpenAPI contract](engineering-audit/phase-a/main-openapi-review.md)
  and [job boundaries](engineering-audit/phase-a/job-producer-consumer-map.md)
  expose unresolved manual cases. Per-row data are available as compressed
  JSON Lines alongside these references.
- The first dependency-ready local work is D05 (reject a move after the
  original appointment start without writing the new slot or financial
  fields) and the existing owned request receipt routing regression in
  FSEC04/D06. Preserve the existing transaction order, tenant admission,
  quote price, return origin and recovery boundaries. These slices do not
  close C01/C02/D02/E04 or a full Wave 1 gate on their own.

See also the [85-row risk register summary](engineering-audit/phase-a/risk-summary.md).

### Wave 1 implementation checkpoint (local-only)

See the [Wave 1 verification record](engineering-audit/wave-1/checkpoint.md)
for exact scoped changes, tests and remaining gates. This is not Wave 1 exit
certification. Neither a merge nor a release was performed.
