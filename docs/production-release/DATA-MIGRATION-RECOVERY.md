# Data, migration and recovery

Local PostgreSQL major 17 matches repository major; Debian package kernel/build differs from container image. Local disposable fixture successfully enabled btree_gist/pgcrypto and exercised pg_dump/pg_restore of synthetic SQL. This does not establish production-shaped migration compatibility, paired database/object-store backup, RPO/RTO, old/new running binaries or actual rollback. No production data was copied or accessed. Any new additive migration requires valid old-row compatibility, exact checksums and contention proof before G-DB.
