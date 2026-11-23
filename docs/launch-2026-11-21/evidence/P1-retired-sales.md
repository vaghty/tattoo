# Closing legacy Basic sales

Tested against base 85d287d and working-tree migration 047 on 2026-11-22. An isolated PostgreSQL 17 instance applied migrations 001–046 before loading scripts/test-retired-basic-migration.sql with psql. Exit 0. The fixture created a valid Basic invoice under the former sales policy, applied 047, captured the invoice and checked its original JSON snapshot, payment ID and 3,300,000-rial amount. An otherwise valid new insert raised SQLSTATE 23514 from the new admission trigger. No gateway was involved.

The migration applies only to inserts for the retired catalogue. Reverting application binaries after applying this migration keeps new Basic sales closed. Keep 047 in place during rollback and recheck pre-existing orders by their payment IDs. Live deployment requires a cutover inventory and reconciliation of pending financial obligations.
