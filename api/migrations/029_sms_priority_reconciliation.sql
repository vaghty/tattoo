ALTER TABLE sms_controls ADD COLUMN otp_until timestamptz NOT NULL DEFAULT '-infinity';
ALTER TABLE sms_controls ADD COLUMN outbox_at timestamptz;
CREATE TABLE sms_outbox_totals (
 account text NOT NULL, starts_at timestamptz NOT NULL, ends_at timestamptz NOT NULL,
 messages bigint NOT NULL, segments bigint NOT NULL, cost_rial bigint NOT NULL,
 observed_at timestamptz NOT NULL DEFAULT clock_timestamp(), PRIMARY KEY(account,starts_at,ends_at)
);
CREATE TABLE sms_tariff_observations (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, account text NOT NULL, message_id bigint NOT NULL,
 per_segment_rial bigint NOT NULL, observed_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE TRIGGER sms_tariff_observation_immutable BEFORE UPDATE OR DELETE ON sms_tariff_observations FOR EACH ROW EXECUTE FUNCTION money_immutable();
