# Phase A isolated verification (additional evidence)

Pinned source: `b7e59107a5308ea25e8ea3ec4e5bdfac1f4fa3e1`. No production
writes, published feature changes, account/vendor activity, or live load test.
Check GitHub jobs separately; a local supplement does not substitute for the
declared GitHub browser versions or a live operator gate.

## PostgreSQL booking contention baseline

The [capacity fixture](capacity-baseline.go.txt) extends the ordinary existing
store test shape. It uses synthetic providers/customers, signed test quotes and
mock payments; two distinct Go Store instances use independent pgx pools in a
single process against one disposable loopback PostgreSQL 17.12 fixture. Each
pool was capped at 8 connections. A barrier starts 100 same-slot commands.

| Isolated run under Go 1.26.11 race detector | Accepted | Expected capacity conflicts | Other errors | Persisted capacity rows | Batch wall time |
|---|---:|---:|---:|---:|---:|
| 1 | 1 | 99 | 0 | 1 | 847.9 ms |
| 2 | 1 | 99 | 0 | 1 | 609.4 ms |
| 3 | 1 | 99 | 0 | 1 | 704.5 ms |

Reproduce only on disposable loopback storage. Copy fixture to a temporary file
and use Go's `-overlay` with that file replacing a virtual
`api/internal/shop/phase_a_capacity_test.go`. Use the repository synthetic
test role and database, pool_max_conns=8, and a private isolated test endpoint.
The executed target was
`go test -race -v -count=3 -overlay <fixture.json> ./internal/shop -run '^TestPhaseA100SameSlotStoreBaseline$'`
from `api/`. Exit 0. No claim for multiple app processes/API replicas, no
client-network timing, no 1,000-user load, and no improvement vs a different SHA.

## SQL restore fixture

Ran the existing `docs/launch-2026-11-21/evidence/P0-RESTORE.sh` SQL fixture
on an ephemeral local PG17.12 instance. Only scratch paths/migration mount and
transport were adapted; the first socket-only attempt was denied by sandbox,
then loopback-only run passed in 2 seconds. It applied migrations with a separate
transaction per file, generated a 429,168-byte logical dump, restored it into a
second disposable database, and compared the exact fixture results. The
synthetic receipt's 200,000 Rial escrow and 100,000 Rial available allocation,
embedded media digest, protected audit event and zero-sum balances survived.
This is not off-host recovery, encryption-key evidence, object-storage restore,
production data, RPO or RTO certification.

## Local native vs browser supplements

- Go full integration: 1,297 passing test/subtest events, one MinIO fixture
  skipped, exit 0. Race+coverage: same 1,297 + one skip, 178s, exit 0.
  Coverage measured at **55.2% statements**, below the proposed 80% target.
- Web unit tests 103/103; admin units 15/15; local builds, typechecks,
  frontend export route budgets, admin lint/export integrity and `make vet` passed.
- Fallback Chromium 158.0.8127.0 admin export-only fixtures: 32/32 passed
  after correcting the local browser's loopback allow list. Original failed
  before the PWA assertion because of the fixture transport; pinned Chromium 151
  download was unavailable locally. Supplemental Web storefront test
  measurements remain reported separately by browser and scope.
- Full app setup/browser scenarios belong to CI/operator harness under
  `.agent/CONTEXT.md`; a started local Make wrapper was terminated without a
  certified result. Exact-commit dev CI is the independent result.
- Local Go advisory analysis had 0 reachable findings and 2 advisories in
  required modules not reached by this analysis. Image SBOM, live scanning,
  real devices and production carrier acceptance did not run locally.
