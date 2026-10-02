CREATE TABLE provider_notifications (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 provider_id bigint NOT NULL REFERENCES providers(id),
 kind text NOT NULL,
 title text NOT NULL,
 body text NOT NULL,
 href text NOT NULL,
 event_key text NOT NULL UNIQUE,
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 read_at timestamptz
);
CREATE INDEX provider_notifications_inbox ON provider_notifications(provider_id,id DESC);
CREATE INDEX provider_notifications_unread ON provider_notifications(provider_id,id) WHERE read_at IS NULL;
CREATE TABLE provider_notification_revisions (
 provider_id bigint PRIMARY KEY REFERENCES providers(id),
 revision bigint NOT NULL DEFAULT 1
);
CREATE FUNCTION notification_revision() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 INSERT INTO provider_notification_revisions(provider_id) VALUES(NEW.provider_id)
 ON CONFLICT(provider_id) DO UPDATE SET revision=provider_notification_revisions.revision+1;
 RETURN NEW;
END $$;
CREATE TRIGGER notification_revision AFTER INSERT OR UPDATE OF read_at ON provider_notifications FOR EACH ROW EXECUTE FUNCTION notification_revision();
CREATE FUNCTION appointment_notification() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE event_kind text; event_title text; recipient bigint;
BEGIN
 IF TG_OP='INSERT' THEN
  IF NEW.status='confirmed' THEN event_kind:='appointment.confirmed'; END IF;
 ELSE
  IF NEW.status='confirmed' AND OLD.status IN ('held','pending') THEN event_kind:='appointment.confirmed';
  ELSIF NEW.status='cancelled' AND OLD.status IN ('confirmed','in_progress') THEN event_kind:='appointment.cancelled';
  ELSIF NEW.status IN ('confirmed','in_progress') AND (NEW.starts_at<>OLD.starts_at OR NEW.ends_at<>OLD.ends_at) THEN event_kind:='appointment.rescheduled';
  END IF;
 END IF;
 IF event_kind IS NULL THEN RETURN NEW; END IF;
 event_title:=CASE event_kind WHEN 'appointment.confirmed' THEN 'نوبت تازه ثبت شد' WHEN 'appointment.cancelled' THEN 'نوبت لغو شد' ELSE 'زمان نوبت تغییر کرد' END;
 SELECT owner_id INTO recipient FROM businesses WHERE id=NEW.business_id;
 INSERT INTO provider_notifications(provider_id,kind,title,body,href,event_key)
 VALUES(recipient,event_kind,event_title,'برای دیدن جزئیات، نوبت را باز کنید.','/provider/calendar/?date='||to_char(NEW.starts_at AT TIME ZONE 'Asia/Tehran','YYYY-MM-DD')||'&appointment='||NEW.id,NEW.id||':'||NEW.version||':'||event_kind)
 ON CONFLICT(event_key) DO NOTHING;
 RETURN NEW;
END $$;
CREATE TRIGGER appointment_notification AFTER INSERT OR UPDATE ON appointments FOR EACH ROW EXECUTE FUNCTION appointment_notification();
-- Session family owns the registration. Revoked/expired families never receive fanout.
CREATE TABLE notification_devices (
 installation_id text PRIMARY KEY,
 session_id text NOT NULL REFERENCES auth_sessions(id),
 transport text NOT NULL CHECK(transport IN ('mock','fcm')),
 token text NOT NULL,
 updated_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX notification_devices_session ON notification_devices(session_id);
CREATE TABLE notification_mock_deliveries (
 notification_id bigint NOT NULL REFERENCES provider_notifications(id),
 installation_id text NOT NULL,
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY(notification_id,installation_id)
);
