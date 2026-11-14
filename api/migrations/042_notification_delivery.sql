-- Additive both-realm inbox and acknowledged-device push delivery.
CREATE TABLE customer_notifications (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 customer_id bigint NOT NULL REFERENCES customers(id),
 kind text NOT NULL,title text NOT NULL,body text NOT NULL,href text NOT NULL,
 event_key text NOT NULL UNIQUE,created_at timestamptz NOT NULL DEFAULT clock_timestamp(),read_at timestamptz
);
CREATE INDEX customer_notifications_inbox ON customer_notifications(customer_id,id DESC);
CREATE INDEX customer_notifications_unread ON customer_notifications(customer_id,id) WHERE read_at IS NULL;
CREATE TABLE customer_notification_revisions(customer_id bigint PRIMARY KEY REFERENCES customers(id),revision bigint NOT NULL DEFAULT 1);
CREATE FUNCTION customer_notification_revision() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 INSERT INTO customer_notification_revisions(customer_id) VALUES(NEW.customer_id)
 ON CONFLICT(customer_id) DO UPDATE SET revision=customer_notification_revisions.revision+1;
 RETURN NEW;
END $$;
CREATE TRIGGER customer_notification_revision AFTER INSERT OR UPDATE OF read_at ON customer_notifications FOR EACH ROW EXECUTE FUNCTION customer_notification_revision();

ALTER TABLE notification_devices ADD COLUMN realm text NOT NULL DEFAULT 'provider' CHECK(realm IN ('customer','provider'));
ALTER TABLE notification_devices DROP CONSTRAINT notification_devices_pkey;
ALTER TABLE notification_devices ADD PRIMARY KEY(installation_id,realm);
CREATE TABLE notification_receipts (
 realm text NOT NULL CHECK(realm IN ('customer','provider')),notification_id bigint NOT NULL,
 installation_id text NOT NULL,session_id text NOT NULL REFERENCES auth_sessions(id),
 received_at timestamptz NOT NULL DEFAULT clock_timestamp(),PRIMARY KEY(realm,notification_id,installation_id)
);
CREATE TABLE notification_push_deliveries (
 realm text NOT NULL CHECK(realm IN ('customer','provider')),notification_id bigint NOT NULL,
 installation_id text NOT NULL,session_id text NOT NULL REFERENCES auth_sessions(id),
 state text NOT NULL DEFAULT 'pending' CHECK(state IN ('pending','sent','suppressed','invalid')),
 attempts int NOT NULL DEFAULT 0,last_error_code text NOT NULL DEFAULT '',
 updated_at timestamptz NOT NULL DEFAULT clock_timestamp(),PRIMARY KEY(realm,notification_id,installation_id)
);
CREATE FUNCTION notification_push_enqueue() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE r text; owner bigint;
BEGIN
 IF TG_TABLE_NAME='provider_notifications' THEN r:='provider';owner:=NEW.provider_id;
 ELSE r:='customer';owner:=NEW.customer_id; END IF;
 INSERT INTO jobs(kind,dedupe_key,payload,available_at)
 VALUES('notification.push','notification:push:'||r||':'||NEW.id,
 jsonb_build_object('realm',r,'notification_id',NEW.id,'actor_id',owner),clock_timestamp()+interval '20 seconds')
 ON CONFLICT(dedupe_key) DO NOTHING;
 RETURN NEW;
END $$;
CREATE TRIGGER notification_push_enqueue AFTER INSERT ON provider_notifications FOR EACH ROW EXECUTE FUNCTION notification_push_enqueue();
CREATE TRIGGER notification_push_enqueue AFTER INSERT ON customer_notifications FOR EACH ROW EXECUTE FUNCTION notification_push_enqueue();

-- New lifecycle facts reach both authenticated inboxes in the domain transaction.
CREATE OR REPLACE FUNCTION appointment_notification() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE event_kind text;event_title text;recipient bigint;event_suffix text;
BEGIN
 IF TG_OP='INSERT' THEN
  IF NEW.status='confirmed' THEN event_kind:='appointment.confirmed'; END IF;
 ELSE
  IF NEW.status<>OLD.status AND NEW.status IN ('confirmed','cancelled','in_progress','completed') THEN
   IF NEW.status<>'cancelled' OR OLD.status IN ('confirmed','in_progress') THEN event_kind:='appointment.'||NEW.status; END IF;
  ELSIF NEW.status IN ('confirmed','in_progress') AND (NEW.starts_at<>OLD.starts_at OR NEW.ends_at<>OLD.ends_at) THEN event_kind:='appointment.rescheduled';
  ELSIF NEW.settlement_requested AND NOT OLD.settlement_requested THEN event_kind:='appointment.settlement_requested';
  ELSIF NEW.online_rial>OLD.online_rial AND NEW.status<>'held' AND NEW.payment_mode<>'mock' THEN event_kind:='appointment.payment';
  END IF;
 END IF;
 IF event_kind IS NULL THEN RETURN NEW; END IF;
 event_title:=CASE event_kind
 WHEN 'appointment.confirmed' THEN 'نوبت ثبت شد' WHEN 'appointment.cancelled' THEN 'نوبت لغو شد'
 WHEN 'appointment.rescheduled' THEN 'زمان نوبت تغییر کرد' WHEN 'appointment.in_progress' THEN 'انجام خدمت آغاز شد'
 WHEN 'appointment.completed' THEN 'نوبت انجام شد' WHEN 'appointment.payment' THEN 'پرداخت نوبت ثبت شد'
 ELSE 'درخواست پرداخت مانده نوبت' END;
 event_suffix:=NEW.id||':'||NEW.version||':'||event_kind;
 SELECT owner_id INTO recipient FROM businesses WHERE id=NEW.business_id;
 INSERT INTO provider_notifications(provider_id,kind,title,body,href,event_key)
 VALUES(recipient,event_kind,event_title,'برای دیدن جزئیات، نوبت را باز کنید.','/booking/?realm=provider&id='||NEW.id,event_suffix) ON CONFLICT(event_key) DO NOTHING;
 IF NEW.customer_id IS NOT NULL THEN
  INSERT INTO customer_notifications(customer_id,kind,title,body,href,event_key)
  VALUES(NEW.customer_id,event_kind,event_title,'برای دیدن جزئیات، نوبت را باز کنید.','/booking/?realm=customer&id='||NEW.id,event_suffix) ON CONFLICT(event_key) DO NOTHING;
 END IF;
 RETURN NEW;
END $$;

-- Capture the public business address in the payment notice facts.
CREATE OR REPLACE FUNCTION sms_appointment_event() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE k text; previous_start timestamptz; previous_paid bigint:=0; f jsonb;
BEGIN
 IF TG_OP='INSERT' THEN
  IF NEW.status='confirmed' THEN k:='confirmed'; END IF;
 ELSE
  previous_start:=OLD.starts_at; previous_paid:=OLD.online_rial;
  IF NEW.status<>OLD.status AND NEW.status IN ('confirmed','cancelled','in_progress','completed') THEN
   IF NEW.status<>'cancelled' OR OLD.status IN ('confirmed','in_progress') THEN k:=NEW.status; END IF;
  ELSIF NEW.status IN ('confirmed','in_progress') AND (NEW.starts_at<>OLD.starts_at OR NEW.ends_at<>OLD.ends_at) THEN k:='rescheduled';
  END IF;
 END IF;
 f:=jsonb_build_object('business', (SELECT document->>'name' FROM businesses WHERE id=NEW.business_id),
 'provider_name',(SELECT COALESCE(NULLIF(document->>'owner_name',''),document->>'name') FROM businesses WHERE id=NEW.business_id),'address',(SELECT document->>'address' FROM businesses WHERE id=NEW.business_id),'service',NEW.service_name,'start',NEW.starts_at,'old_start',previous_start,'price',NEW.price_rial,
 'paid',NEW.online_rial,'offline',NEW.offline_rial,'refund',NEW.payment_status='refunded','delta',NEW.online_rial-previous_paid,
 'actor',COALESCE(NULLIF(current_setting('barbers.actor',true),''),'platform'),'first_payment',previous_paid=0,'payment_mode',NEW.payment_mode);
 IF k IS NOT NULL THEN
  INSERT INTO sms_notification_events(event_key,appointment_id,business_id,provider_id,kind,appointment_version,facts,customer_phone,provider_phone,customer_key,provider_key)
  SELECT NEW.id||':'||NEW.version||':'||k,NEW.id,NEW.business_id,b.owner_id,k,NEW.version,f,COALESCE(cu.phone_cipher,c.phone_cipher),p.phone_cipher,c.phone_key,p.phone_key
  FROM businesses b JOIN providers p ON p.id=b.owner_id JOIN shop_clients c ON c.id=NEW.client_id AND c.business_id=b.id LEFT JOIN customers cu ON cu.id=NEW.customer_id WHERE b.id=NEW.business_id ON CONFLICT DO NOTHING;
 END IF;
 IF TG_OP='UPDATE' AND NEW.online_rial>OLD.online_rial AND NEW.payment_mode<>'mock' THEN
  INSERT INTO sms_notification_events(event_key,appointment_id,business_id,provider_id,kind,appointment_version,facts,customer_phone,provider_phone,customer_key,provider_key)
  SELECT NEW.id||':paid:'||NEW.online_rial,NEW.id,NEW.business_id,b.owner_id,'payment',NEW.version,f,COALESCE(cu.phone_cipher,c.phone_cipher),p.phone_cipher,c.phone_key,p.phone_key
  FROM businesses b JOIN providers p ON p.id=b.owner_id JOIN shop_clients c ON c.id=NEW.client_id AND c.business_id=b.id LEFT JOIN customers cu ON cu.id=NEW.customer_id WHERE b.id=NEW.business_id ON CONFLICT DO NOTHING;
 END IF;
 RETURN NEW;
END $$;
