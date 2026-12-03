-- A complimentary segment is not a funded purchase lot. Keep its reservation
-- provenance beside the recipient, independently of the cash-backed ledger.
CREATE TABLE sms_pro_allocations (
 recipient_id bigint PRIMARY KEY REFERENCES sms_recipients(id),
 provider_id bigint NOT NULL REFERENCES providers(id),
 period_start timestamptz NOT NULL CHECK(isfinite(period_start)),
 segments integer NOT NULL CHECK(segments BETWEEN 1 AND 100),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX sms_pro_allocation_period ON sms_pro_allocations(provider_id,period_start);
CREATE TRIGGER sms_pro_allocation_immutable BEFORE UPDATE OR DELETE ON sms_pro_allocations
 FOR EACH ROW EXECUTE FUNCTION money_immutable();
