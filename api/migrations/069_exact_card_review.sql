-- Durable observation of an exact card receipt that cannot be applied.
-- This is not a ledger transfer, booking receipt, or outgoing refund.
CREATE TABLE exact_card_settlement_reviews (
 payment_id text PRIMARY KEY REFERENCES exact_card_settlement_intents(payment_id),
 external_reference text NOT NULL CHECK(octet_length(external_reference) BETWEEN 1 AND 160),
 verified_rial bigint NOT NULL CHECK(verified_rial BETWEEN 1000 AND 10000000000 AND verified_rial%10=0),
 fee_rial bigint NOT NULL CHECK(fee_rial BETWEEN 0 AND 10000000000),
 observed_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE TRIGGER exact_card_review_immutable BEFORE UPDATE OR DELETE ON exact_card_settlement_reviews
 FOR EACH ROW EXECUTE FUNCTION money_immutable();
