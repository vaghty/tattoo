-- An isolated contract; no current route creates these intents, and the
-- existing worker still rejects unknown purposes rather than funding a wallet.
ALTER TABLE money_payments DROP CONSTRAINT money_payments_purpose_check;
ALTER TABLE money_payments ADD CONSTRAINT money_payments_purpose_check
 CHECK(purpose IN ('topup','booking','settlement','sms','subscription','settlement_exact_card'));
CREATE TABLE exact_card_settlement_intents (
 payment_id text PRIMARY KEY REFERENCES money_payments(id),
 booking_id text NOT NULL REFERENCES appointments(id),
 business_id text NOT NULL REFERENCES businesses(id),
 customer_id bigint NOT NULL REFERENCES customers(id),
 provider_id bigint NOT NULL REFERENCES providers(id),
 booking_version bigint NOT NULL CHECK(booking_version>0),
 amount_rial bigint NOT NULL CHECK(amount_rial BETWEEN 1000 AND 10000000000 AND amount_rial%10=0)
);
CREATE TRIGGER exact_card_intent_immutable BEFORE UPDATE OR DELETE ON exact_card_settlement_intents
 FOR EACH ROW EXECUTE FUNCTION money_immutable();
