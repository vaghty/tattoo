# Ordered implementation program
Each phase: inspect dependencies, write failing regression, implement smallest change, run unit/integration/race/contract tests, update ADR and evidence, commit; do not advance with unresolved P0. Parallelize only independent work. Rebase against current dev before integration.

| Phase | Priority | Deliverable / exit gate |
|---|---|---|
| P00 | P0 | Full source/route/schema audit; baseline CI failures diagnosed; reproducible test and load baseline; inventory 100% disposition |
| P01 | P0 | Security and tenant boundaries; auth matrix, threat model, finance shutdown, secrets and privacy tests |
| P02 | P0 | Database integrity, migrations, backup restore, booking and subscription invariants; concurrency tests |
| P03 | P0 | Observability foundation; correlated API/worker traces, metrics, dashboards and tested alerts |
| P04 | P1 | Modular boundaries and typed domain events; transactional event outbox; crash/replay tests |
| P05 | P1 | WebSocket gateway, authorization, lifecycle, budgets, SSE fallback; protocol contract and race tests |
| P06 | P1 | Multi-instance fanout, replay, revocation, presence; partition and reconnect tests |
| P07 | P1 | Frontend integration, cache invalidation, dashboard and calendar live updates; browser E2E |
| P08 | P1 | Query/index/cache optimization; profiling, capacity and load evidence |
| P09 | P1 | Product gaps: manual tattoo scheduling, booking revisions, notifications, customer history, operational analytics; explicit acceptance |
| P10 | P0 | Release hardening, full test matrix, restore and rollback drill, staging soak, release sign-off |

P04 refactor by vertical slice: HTTP adapter -> application command/query -> domain policy -> pgx repository; keep transaction ownership explicit. Prefer existing packages and small interfaces at consumer boundary. Avoid generic repositories, speculative microservices, event sourcing or CQRS infrastructure; separate read projections only where measured. Inject clock, ID generator and external adapters for tests. Preserve stable errors and OpenAPI. Inventory cycles, duplicate policy, large functions, goroutine ownership and external I/O inside transactions; prioritize by risk and measured cost. ADR per consequential decision. Maintain task ledger with ID, dependency, owner, status, SHA, test command/output, risk, rollback and reviewer.
