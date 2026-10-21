-- Existing message constraints remain for legacy plaintext; encrypted drafts
-- carry the validated body in message_cipher and an empty plaintext column.
ALTER TABLE sms_campaigns DROP CONSTRAINT sms_campaigns_message_check;
ALTER TABLE sms_campaigns ADD CONSTRAINT sms_campaigns_message_check CHECK((message_cipher IS NOT NULL AND message='') OR length(message) BETWEEN 1 AND 1000);
CREATE TABLE sms_http_slots (
 id int PRIMARY KEY CHECK(id IN (1,2)), token text NOT NULL DEFAULT '',
 expires_at timestamptz NOT NULL DEFAULT '-infinity'
);
INSERT INTO sms_http_slots(id) VALUES(1),(2);
CREATE TABLE sms_panel_snapshots (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,account text NOT NULL,balance_rial bigint NOT NULL,
 observed_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE TRIGGER sms_panel_snapshot_immutable BEFORE UPDATE OR DELETE ON sms_panel_snapshots FOR EACH ROW EXECUTE FUNCTION money_immutable();
