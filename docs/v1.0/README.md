# Barbers v1.0 delivery plan

Prepared 2026-10-17 against `ef1de56a61db6e9f7ae8ac80c53554389b691e98` on `main`. `git pull --ff-only origin main` reported already up to date. The existing edit to `notes/ideas.txt` was preserved. This package is a source-backed implementation and operations plan, not a claim that v1.0 has shipped.

## Start here

1. Give the next agent [the handoff prompt](handoff.md).
2. Execute the next dependency-ready card in [tasks.md](tasks.md). [state.json](state.json) is the progress ledger; it initially marks all implementation work pending.
3. Attach evidence using [verification.md](verification.md). A passing mock test never closes a live payment, delivery, restore, device, or capacity gate.
4. Operators use [production-runbook.md](production-runbook.md). It distinguishes existing commands from missing production infrastructure.
5. Implement user activity and marketing measurement from [tracking.md](tracking.md).

Evidence and source locations: [backend audit](backend-audit.md), [frontend audit](frontend-audit.md). These are supporting inventories; task ordering and completion status live only in `tasks.md` / `state.json`.

Current check results are recorded in [the planning baseline](evidence/baseline-2026-10-17.md). Build/types/unit checks pass, but the profile JavaScript budget fails by 66 bytes and the fresh dependency audit reports 13 advisories. Real DB/browser/vendor/device/load gates were not run in this planning session.

## The decision

Finish one coherent, production-operated **single-owner, single-scheduling-resource business application**. Preserve the existing Go binary, PostgreSQL, Redis cache, and Next.js static export. Close integrity and recovery gaps before expanding UI surface. Prove real external integrations on staging, then release in small cohorts. Reuse existing functionality; do not reimplement wallet, booking, campaign, calendar, or identity modules because an old document calls them absent.

“Feature complete v1.0” means:

| Person | Complete supported journey |
| --- | --- |
| Provider | OTP → resumable setup → publish/share profile → services/hours/closures → search and manage clients → book/move/cancel/start/complete → explicit attendance/correction history → actual receipts → notification/reminder visibility |
| Customer | Discover/direct link → service/slot/server quote → independent OTP → zero-deposit or funded confirmation → receipt/history → cancel/reschedule → explicit remaining-payment approval → wallet/source refund |
| Provider finance | See pending/earned/paid funds → identity/bank verification → fresh authentication → withdrawal → truthful pending/partial/failed/settled states |
| Provider marketing | Explicit client consent → purchase SMS credits → exact recipient/message/segment preview → intentional send → acceptance/delivery/unsubscribe history; no implicit opt-in |
| Operator | Release/rollback → observe failures → reconcile money → resolve supported cases with audit → export/delete eligible user data → recover DB and both keys → measure acquisition, activation and retention |

The service remains an online PWA. No private offline write queue. Remote push is optional, but is either certified and enabled or consistently off without a delivery promise. SMS booking notices/reminders are part of the v1.0 reliability loop and separate from paid promotional SMS.

Multi-staff scheduling, chains, payroll, inventory, chat, AI agents, public partner APIs, advanced loyalty, sponsored ranking, and 3D/WebGL UI are **v1.x candidates**. Multi-staff is a new resource/permission model, not a styling task; the current unique business/practitioner schema cannot honestly claim it. Keep these out of v1.0's critical path. The user's motion idea is covered by V1-34 after navigation correctness and performance.

## Source authority and fixed invariants

Direct founder instructions come first. For this standalone repository, [free-wallet-sms.md](../free-wallet-sms.md) explicitly supersedes the older parent CANON and historical `plan.md` / `proposal.md` on commissions, guarantees and cancellation fees. Preserve `free-wallet-v1`: **no commission, no booking fee, no customer penalty**. Parent architecture is reference, not permission to copy its modules or resurrect its commercial policy. V1-01 will consolidate dated contradictions, including `.claude/product-marketing-context.md` and the October 8 readiness report.

- Money is integer Rial end to end; JSON money is a string. UI Toman conversion and rounding must be exact. Mock/manual receipts do not create wallet funds.
- PostgreSQL owns bookings, commands, money, jobs and consent. Redis/cache/browser state cannot authorize a transaction or define a balance.
- Provider and customer realms remain separate; every query/write is explicitly tenant/owner scoped. CRM clients are not automatically authenticated customers.
- Preserve exclusion constraints, versions/`If-Match`, scoped idempotency, source lots and immutable transfers. Unknown external outcomes stay unknown until verified.
- Never modify an applied migration, especially migration 012. Add migrations; obtain the next number immediately before merging.
- Keep auth and finance encryption keys stable and separately recoverable. Do not print secrets or use production data in fixtures.
- Payment callbacks are hints; authenticated vendor evidence is truth. Unresolved obligations must continue to reconcile when new sales are disabled.
- Persian RTL, Tehran timezone, Saturday-first Persian calendar, local fonts, 44px targets, readable forms and reduced-motion behavior are product requirements.
- Keep static export. Runtime public profile metadata, redirects and APIs belong in Go/proxy, not unsupported Next server features. [Next.js static export guidance](https://nextjs.org/docs/app/guides/static-exports).
- Current user preference: **agents do not start application servers**. Use non-server checks and export-only browser fixtures; use already-running services or hand the user the exact startup command for real integration checks.

## Phase gates and parallel execution

| Phase | Scope / task cards | Gate |
| --- | --- | --- |
| A — reproducible contract | 01–02 | Current policy, capability map and dependency/test baseline agreed; no stale generated contract |
| B — integrity and operability | 03–10, 26 | Regressions fixed, workers recover safely, HTTPS staging, least privilege, useful alerts, immutable deploy and proven recovery |
| C — coherent journeys | 11–17, 24–25 | Every supported UI reaches truthful terminal or recoverable state; long histories/search and cross-feature cancellation work |
| D — live obligations | 18–23 | Durable notices, provider certification, statement reconciliation and audited support; optional push separately gated |
| E — measurable polished product | 27–34 | Privacy controls, defined events/reports, honest SEO/copy, accessible PWA, conservative motion |
| F — capacity and release | 35–39 | Real DB/browser/device/load/restore evidence, cohort acceptance and signed release record |

This is not a requirement to finish a whole row before starting the next: follow individual dependencies. After V1-01, run one backend/integrity lane, one frontend journey lane, and one operations lane. A reviewer integrates shared contracts and migrations. Measurement design can run alongside these lanes. Do not let two agents edit the same migration, `api/openapi.json`, generated types, or shared shell at once.

Critical path: 01 → 02/03/04/05 → 07/08/09/10 → 18/19/21/22/23 → 35/36/37 → 38 → 39. Frontend 11–17 and 24–34 must join before 37/38. Start host, SMS-template and merchant onboarding immediately; these external lead times are independent of code throughput.

Plan in **small verified sessions**, not calendar promises. An S card is usually one focused change; M should close in one or two sessions; L must first be split into small vertical subcards. Estimates are planning assumptions, not measured developer velocity. After five cards, re-estimate from actual cycle time and unresolved vendor work.

## Production scale assumptions

Until the founder supplies a target, design for a controlled launch toward **100 active shops / 10,000 registered customers**, and test an expansion envelope of **1,000 active shops**. These counts are product assumptions, not infrastructure capacity claims. Request rate, concurrent streams, table size, image bytes and external vendor limits determine capacity.

- Start: one region, dedicated staging, one application host, private PostgreSQL and Redis, off-host encrypted backup, external monitor. This has a host failure domain; it is not HA.
- Before broad money-enabled launch: tested point-in-time recovery (PITR), independent key recovery, financial reconciliation and incident ownership. Candidate targets: RPO ≤5 minutes and RTO ≤60 minutes. A daily dump alone does not meet them.
- Broad public v1.0 gate: two compatible app instances on separate failure domains behind TLS load balancing; independent database with tested managed/operated failover and PITR; Redis failure policy; bounded worker pools; connection budget across every instance. Single-host operation is a controlled-pilot exception only. Changing the public gate requires an explicit founder/operator release decision. Preserve PostgreSQL session advisory lock semantics; do not introduce transaction pooling under them.
- Proposed SLO after pilot: 99.9% monthly availability of valid core requests; p95 server reads ≤300ms and writes ≤700ms excluding external OTP/payment latency; <0.5% unexpected 5xx during load; no duplicate booking/credit/send after retries. These are release targets to validate, not current achievements.
- Capacity gate: 30-minute baseline at 25 read RPS + 5 write RPS + 100 SSE clients; 2-hour soak at baseline; then expansion at 100 read RPS + 20 write RPS + 1,000 SSE clients and a short 2× burst. Use synthetic data and vendor stubs. Adjust from observed pilot traffic. Initial stream limit is 128, so the expansion cannot pass unchanged on one process.

## Inputs and decisions to resolve without blocking unrelated work

| Input | Default for planning | Required before |
| --- | --- | --- |
| Production domain, host, region, budget | Provider-neutral Linux/Docker, separate staging/prod | V1-07 deployment |
| Scale and uptime promise | Assumptions above; no uptime claim yet | V1-35 workload approval / V1-39 |
| Merchant capabilities, refund denomination, KYC/payout support | Disabled until verified; merchant pays external fees | V1-23 and public money |
| Transactional/promo sender and templates | Separate purposes and credentials/settings | V1-19 / V1-23 |
| Attendance corrections, disputed funds | No new penalty; no unilateral wallet debit; unresolved obligations held | V1-17 / V1-22 policy |
| Privacy notice, retention and custody/tax requirements | Minimize data; proposed retention in tracking doc | V1-27 / real-data/public-money gates |
| Incident operator and backup destination | Named person and off-host destination pending | V1-10 / V1-38 |

Record choices in the repo rather than repeatedly interviewing the founder. Only block the dependent task. No deployment, SMS transmission, payment or production database action was performed by this planning session.
