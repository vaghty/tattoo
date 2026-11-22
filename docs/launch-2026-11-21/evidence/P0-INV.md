# P0-INV | Legacy subscription inventory

Tested 2026-11-22 UTC, working-tree patch against d2beb887ca11ba4f7dc83db7e06c47b71a3d13e3. The SELECT reads all four relations at one repeatable-read snapshot, rejects RLS-filtered access, returns aggregate figures and rolls back. Active grants with a future end include scheduled rights. Pending-policy grants and manual/transition records remain visible. The output contains no provider IDs or payment references.

The fixture ran in PostgreSQL 17 Alpine, cached image ID 3540c0362c80, with synthetic session-local tables and no container network. Exit 0. Two scenarios passed, zero skips. Empty schema returned eleven zeros. Mixed catalogues returned one legacy offer, two legacy orders for one business, one unresolved order, one capture of 3,300,000 rial, four grants including two unattributed, one pending, one unexpired and one business with outstanding rights. The fixture deliberately reuses an offer ID under a different catalogue to detect scope leakage.

Reproduce from the repository root:

```sh
docker run --rm --network none --cpus 0.5 --memory 256m --user postgres \
  --tmpfs /tmp:rw,mode=1777 -v "$PWD/scripts:/scripts:ro" --entrypoint sh \
  focker.ir/postgres:17-alpine -ec 'initdb -D /tmp/pg >/dev/null && pg_ctl -D /tmp/pg -o "-k /tmp" -l /tmp/pg.log -w start && PGHOST=/tmp sh /scripts/test-subscription-inventory.sh'
```

An initial container exited 1 before tests because the quoted listener startup option was malformed. The successful run used the socket directory option above. This test establishes aggregate-query behavior on fixtures. Live counts and owner approval of historical-rights policy are separate release evidence.
