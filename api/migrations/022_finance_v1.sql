-- Additive finance hardening; keep existing journal and customer lot identities.
ALTER TABLE money_lots ALTER COLUMN customer_id DROP NOT NULL;
ALTER TABLE money_lots ADD COLUMN provider_id bigint REFERENCES providers(id);
ALTER TABLE money_lots ADD CONSTRAINT money_lots_owner CHECK ((customer_id IS NOT NULL)::int+(provider_id IS NOT NULL)::int=1);
CREATE INDEX money_lots_provider ON money_lots(provider_id,created_at,payment_id) WHERE provider_id IS NOT NULL;
ALTER TABLE money_payments ADD COLUMN attempts integer NOT NULL DEFAULT 0;
ALTER TABLE money_payments ADD COLUMN next_attempt_at timestamptz NOT NULL DEFAULT clock_timestamp();
ALTER TABLE money_outgoing ADD COLUMN attempts integer NOT NULL DEFAULT 0;
ALTER TABLE money_outgoing ADD COLUMN next_attempt_at timestamptz NOT NULL DEFAULT clock_timestamp();
ALTER TABLE money_kyc ADD COLUMN attempts integer NOT NULL DEFAULT 0;
ALTER TABLE money_kyc ADD COLUMN next_attempt_at timestamptz NOT NULL DEFAULT clock_timestamp();
ALTER TABLE money_kyc ADD COLUMN checks jsonb NOT NULL DEFAULT '{}';
CREATE INDEX money_payment_due ON money_payments(next_attempt_at,id) WHERE state IN ('created','requesting','ready','verifying');
CREATE INDEX money_outgoing_due ON money_outgoing(next_attempt_at,id) WHERE state IN ('created','submitting','pending');
CREATE TABLE money_gateway_quota (scope text PRIMARY KEY, next_at timestamptz NOT NULL);
-- Simulator state is a separate external boundary: app rollback never rolls it back.
CREATE TABLE money_simulator (
 id text PRIMARY KEY, kind text NOT NULL, amount bigint NOT NULL, state text NOT NULL DEFAULT 'pending',
 reference text NOT NULL, calls integer NOT NULL DEFAULT 1,
 fault text NOT NULL DEFAULT '', created_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
