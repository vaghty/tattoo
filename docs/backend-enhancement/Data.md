# PostgreSQL and reliability plan

Evidence in [Schema](Schema.md) covers 001–079. Business rules span the workspace document and normalized rows. In api/internal/shop/store.go a locked workspace read can use FOR UPDATE and save rewrites businesses.document, publication state and version. The save path also checks schedules, forms and dependent operations. Preserve atomicity. A wide lock is a contention hypothesis to measure.

## DB1 • Reconstruct and protect

1. Read api/migrations/migrate.go for advisory lock, transaction and Check behavior. Run isolated empty install and upgrade from the previous release with synthetic salon and tattoo fixtures. Compare pg_dump --schema-only without owner or ACL and separately compare grants, policies and ownership. Capture PostgreSQL version, extensions, collation, timezone, search path, checksums and migration history. Fail CI on unexplained differences.
2. Export pg_constraint definitions and validation flags, pg_indexes, pg_trigger, pg_depend, column nullability, defaults, generated expressions, identity sequences and foreign key delete actions. For each table in Schema assign writer, tenant key, sensitive fields, purpose, retention, archival and restore owner. Resolve apparent missing relationships against document references before proposing FKs.
3. Build fixtures for optional appointment price vs zero, exact rial amounts, salon custom opt-in, private tattoo questions, replaced references, revoked access, overlapping holds and Tehran day edges. Assert consistency across workspace versions, studio_forms snapshots, media objects, booking requests and appointments. Historical answers must retain their original question meanings.
4. Restore a paired PostgreSQL and object-store backup into a clean network with outbound messaging disabled. Verify object lengths and digests, preview ownership, sample appointment histories and subscription totals. Record last recoverable timestamp and elapsed recovery. Repeat after key rotation using authorized test keys. Set release RPO/RTO with operations before launch.

## DB2 • Concurrency and commands

Trace workspace save, appointment move, request acceptance, hold expiry and subscription callback transactions. Document actual lock order and enforce a single order across competing writers. Keep GiST half-open range protections for business and customer where applicable. Verify final predicates against catalog, including held, confirmed, in_progress and completed. Test adjacent slots, same customer across businesses, cancellation race, rejected proposal and two accepts. Assert one legal transition, one history entry per transition, correct notices and no orphan holds. Map collisions to stable conflict responses and refresh UI.

Review command_results and jobs.dedupe_key. Scope retries by authenticated actor, operation and idempotency key with request digest. Reject changed bodies for reused keys. Persist command result with the domain mutation. Scrub or expire sensitive results. For unknown provider outcomes reconcile before any retry. Bound retry count and total deadline for safe serialization failures. Never retry a vendor debit blindly.

## DB3 • Measure before indexing

|Path|Collect|Decision rule|
|---|---|---|
|shop/store.go day query and calendar.go|Tenant size, starts_at range, sort cost, join to shop_clients, rows removed|Compare existing business/time indexes with selective alternatives under skew|
|shop/notifications.go|Earliest active hold, provider revision, business owner lookup|Evaluate partial held index by business and expiry only if plan shows excess reads|
|shop/booking_requests.go|Owner vs customer lists, status, cursor ties, attachment reads|Use stable cursor with ID tie-break, avoid fetching blobs in lists|
|shop/discover.go and geodiscovery|Candidate count, exact distance calls, cache misses|Bound candidates before expensive work while preserving ranking fixtures|
|jobs, notify, sms and campaign|Ready age, skipped locks, reclaim rate, table churn|Compare lease and ready indexes, batch size and autovacuum cost|
|admin/reads.go and reports|Deep pages, filters, count queries, pool occupancy|Separate bounded exports from interactive reads if contention is measured|

Seed small, median and hot businesses. Use anonymized query fingerprints and pg_stat_statements where available. Run EXPLAIN (ANALYZE, BUFFERS) for reads on isolated data only. Compare cold/warm p50/p95/p99, buffers, WAL, write cost, lock waits and pool acquisition at equal concurrency. Reject redundant indexes. Budget total connections across replicas, workers, migration, monitoring and emergency reserve below server capacity.

## DB4 • Change safety

Use expand, compatible reads/writes, checkpointed backfill, mismatch reporting, switch reads, delayed contract. Keep previous binaries compatible. Concurrent index creation needs a separate reviewed non-transactional path if required by the migration runner. Set lock timeout, detect invalid indexes and prove retry. For JSON extraction first benchmark payload bytes, update frequency and version conflicts. Extract one hot field only when measurable and keep a single declared authority during each phase. Stop on divergence and revert reads. Preserve committed business data.
