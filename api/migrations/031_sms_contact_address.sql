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
 'address',(SELECT document->>'address' FROM businesses WHERE id=NEW.business_id),'service',NEW.service_name,'start',NEW.starts_at,'old_start',previous_start,'price',NEW.price_rial,
 'paid',NEW.online_rial,'offline',NEW.offline_rial,'refund',NEW.payment_status='refunded','delta',NEW.online_rial-previous_paid,
 'actor',COALESCE(NULLIF(current_setting('barbers.actor',true),''),'platform'),'first_payment',previous_paid=0,'payment_mode',NEW.payment_mode);
 IF k IS NOT NULL THEN
  INSERT INTO sms_notification_events(event_key,appointment_id,business_id,provider_id,kind,appointment_version,facts,customer_phone,provider_phone,customer_key,provider_key)
  SELECT NEW.id||':'||NEW.version||':'||k,NEW.id,NEW.business_id,b.owner_id,k,NEW.version,f,c.phone_cipher,p.phone_cipher,c.phone_key,p.phone_key
  FROM businesses b JOIN providers p ON p.id=b.owner_id JOIN shop_clients c ON c.id=NEW.client_id AND c.business_id=b.id WHERE b.id=NEW.business_id ON CONFLICT DO NOTHING;
 END IF;
 IF TG_OP='UPDATE' AND NEW.online_rial>OLD.online_rial AND NEW.payment_mode<>'mock' THEN
  INSERT INTO sms_notification_events(event_key,appointment_id,business_id,provider_id,kind,appointment_version,facts,customer_phone,provider_phone,customer_key,provider_key)
  SELECT NEW.id||':paid:'||NEW.online_rial,NEW.id,NEW.business_id,b.owner_id,'payment',NEW.version,f,c.phone_cipher,p.phone_cipher,c.phone_key,p.phone_key
  FROM businesses b JOIN providers p ON p.id=b.owner_id JOIN shop_clients c ON c.id=NEW.client_id AND c.business_id=b.id WHERE b.id=NEW.business_id ON CONFLICT DO NOTHING;
 END IF;
 RETURN NEW;
END $$;
