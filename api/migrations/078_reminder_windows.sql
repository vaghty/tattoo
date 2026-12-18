SET LOCAL lock_timeout='2s';
ALTER TABLE sms_notification_events ADD COLUMN due_at timestamptz;
CREATE INDEX sms_pending_due ON sms_notification_events(due_at,id) WHERE state='pending';
CREATE FUNCTION invalidate_sms_reminders() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 UPDATE sms_notification_events SET state='suppressed'
 WHERE appointment_id=NEW.id AND kind='reminder' AND state='pending'
 AND (NEW.status<>'confirmed' OR appointment_version<>NEW.version OR NEW.starts_at<>(facts->>'start')::timestamptz);
 RETURN NEW;
END $$;
CREATE TRIGGER invalidate_sms_reminders AFTER UPDATE OF version,status,starts_at ON appointments
 FOR EACH ROW EXECUTE FUNCTION invalidate_sms_reminders();
