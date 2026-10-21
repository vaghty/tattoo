CREATE TABLE sms_authorizations (
 local_id bigint PRIMARY KEY, purpose text NOT NULL, provider_id bigint REFERENCES providers(id),
 segments int NOT NULL CHECK(segments>0), created_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE TRIGGER sms_authorization_immutable BEFORE UPDATE OR DELETE ON sms_authorizations FOR EACH ROW EXECUTE FUNCTION money_immutable();
ALTER TABLE sms_controls ADD COLUMN blocks_page int NOT NULL DEFAULT 1;
ALTER TABLE sms_controls ADD COLUMN blocks_at timestamptz;
CREATE TABLE sms_callback_hints(message_id bigint PRIMARY KEY,received_at timestamptz NOT NULL DEFAULT clock_timestamp());
ALTER TABLE sms_campaigns ADD COLUMN message_cipher bytea;
