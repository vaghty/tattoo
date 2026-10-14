-- Keep 012 immutable: partial payout accounting was added after dev applied it.
-- IF NOT EXISTS also supports the pre-release test schema that had these fields.
ALTER TABLE money_outgoing ADD COLUMN IF NOT EXISTS settled_rial bigint NOT NULL DEFAULT 0 CHECK(settled_rial>=0);
ALTER TABLE money_outgoing ADD COLUMN IF NOT EXISTS returned_rial bigint NOT NULL DEFAULT 0 CHECK(returned_rial>=0);
ALTER TABLE money_outgoing DROP CONSTRAINT money_outgoing_state_check;
ALTER TABLE money_outgoing ADD CONSTRAINT money_outgoing_state_check CHECK(state IN ('created','submitting','pending','settled','partial','failed','review'));
