# Disposable PostgreSQL archive rehearsal

On 2026-11-22 at 01:29 UTC the PostgreSQL 17 container completed the attached shell procedure, exit 0. The schema comprises the 46 SQL migrations from d2beb887ca11ba4f7dc83db7e06c47b71a3d13e3. The container had no network or host database mounts. Its source and restore databases were both created on temporary storage. One synthetic provider, business, media record, profile reference and audit entry were inserted.

A 332,205-byte custom-format pg_dump archive passed pg_restore --list and a single-transaction restore with exit-on-error. Source and restored query outputs matched byte for byte. Four historical offers totaled 72,600,000 rial in listed prices. One blob retained SHA-256 fb4e531de98ed10a3eaec30220e86a9770503c4c67c2b0072a0e70abf4fec2a6 and its profile relationship. One synthetic audit entry survived. Both schemas contained zero unvalidated constraints. A confirmed synthetic 1,000,000-rial appointment retained its 200,000-rial paid deposit. The restored allocation linked that booking to its customer’s 300,000-rial funding source, with 100,000 rial still available. The deposit transfer, escrow balance and allocation each retained 200,000 rial, the wallet retained 100,000 rial, and all five account balances summed to zero. The rehearsal checked these expected values as well as comparing source and restored results.

Re-run from the repository root with the script and migration directory mounted read-only.

```sh
docker run --rm --network none --cpus 0.5 --memory 384m --user postgres --tmpfs /tmp:rw,mode=1777 -v "$PWD/docs/launch-2026-11-21/evidence/P0-RESTORE.sh:/rehearse:ro" -v "$PWD/api/migrations:/migrations:ro" --entrypoint sh focker.ir/postgres:17-alpine /rehearse
```

This verifies the archive format and restore of a small synthetic workload. Off-host backup retrieval, actual recovery time and point, escrowed keys, gateway reconciliation, roles, and production-scale disaster recovery still need acceptance. Production data and running services were outside the rehearsal.

Repeated on 2026-11-23 against migration 047 inclusive in network-isolated PostgreSQL 17. Exit 0. The 333,132-byte archive restored with all expected booking, escrow, wallet, catalogue, media and audit assertions satisfied. The CI verify job now runs this rehearsal on each push and pull request.
