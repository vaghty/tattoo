CREATE TABLE money_statement_cursor (
 business text PRIMARY KEY, cursor_id text NOT NULL DEFAULT '', updated_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE TABLE money_statement_items (
 business text NOT NULL, external_id text NOT NULL, amount_rial bigint NOT NULL CHECK(amount_rial>=0),
 fee_rial bigint NOT NULL CHECK(fee_rial>=0), status integer NOT NULL,
 factor_number text NOT NULL, payment_number text NOT NULL,
 observed_at timestamptz NOT NULL DEFAULT clock_timestamp(), PRIMARY KEY(business,external_id)
);
CREATE TABLE money_statement_evidence (
 business text NOT NULL, external_id text NOT NULL, digest text NOT NULL,
 observation jsonb NOT NULL, observed_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY(business,external_id,digest)
);
CREATE TRIGGER money_statement_immutable BEFORE UPDATE OR DELETE ON money_statement_evidence FOR EACH ROW EXECUTE FUNCTION money_immutable();
