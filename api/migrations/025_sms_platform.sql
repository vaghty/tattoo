-- SMS identities remain account-wide and are never recycled. Existing campaigns
-- retain their IDs; transactionals use the same sequence from now on.
CREATE TABLE sms_controls (
 singleton boolean PRIMARY KEY DEFAULT true CHECK(singleton), version bigint NOT NULL DEFAULT 1,
 frozen boolean NOT NULL DEFAULT false, next_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 blocked_until timestamptz NOT NULL DEFAULT '-infinity', balance_rial bigint,
 balance_at timestamptz, estimate_per_segment_rial bigint, tariff_at timestamptz,
 campaign_daily_limit bigint NOT NULL DEFAULT 100000, transaction_daily_limit bigint NOT NULL DEFAULT 10000
);
INSERT INTO sms_controls(singleton) VALUES(true);
CREATE TABLE sms_notification_events (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 event_key text NOT NULL UNIQUE, appointment_id text NOT NULL REFERENCES appointments(id),
 business_id text NOT NULL REFERENCES businesses(id), provider_id bigint NOT NULL REFERENCES providers(id),
 kind text NOT NULL, appointment_version bigint NOT NULL, transaction_id bigint NOT NULL DEFAULT txid_current(),
 facts jsonb NOT NULL, customer_phone bytea NOT NULL, provider_phone bytea NOT NULL,
 customer_key bytea NOT NULL, provider_key bytea NOT NULL,
 state text NOT NULL DEFAULT 'pending' CHECK(state IN ('pending','expanded','suppressed','review')),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX sms_events_due ON sms_notification_events(id) WHERE state='pending';
CREATE TABLE sms_notices (
 id bigint PRIMARY KEY DEFAULT nextval(pg_get_serial_sequence('sms_recipients','id')),
 event_id bigint NOT NULL REFERENCES sms_notification_events(id),
 role text NOT NULL CHECK(role IN ('provider','customer','both')),
 phone_cipher bytea NOT NULL, body_cipher bytea NOT NULL, phone_key bytea NOT NULL,
 segments int NOT NULL CHECK(segments BETWEEN 1 AND 30),
 state text NOT NULL DEFAULT 'queued' CHECK(state IN ('queued','submitting','accepted','delivered','undelivered','rejected','review','suppressed')),
 external_id bigint, submitted_at timestamptz, accepted_at timestamptz,
 next_at timestamptz NOT NULL DEFAULT clock_timestamp(), attempts int NOT NULL DEFAULT 0,
 error_code text NOT NULL DEFAULT '', raw_status int, created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 UNIQUE(event_id,role)
);
CREATE INDEX sms_notices_due ON sms_notices(next_at,id) WHERE state IN ('queued','submitting','accepted');
CREATE TABLE sms_contacts (
 provider_id bigint PRIMARY KEY REFERENCES providers(id), phone_cipher bytea NOT NULL,
 updated_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE TABLE sms_costs (
 account text NOT NULL, message_id bigint NOT NULL, purpose text NOT NULL,
 local_id bigint, provider_id bigint REFERENCES providers(id), campaign_id text,
 cost_rial bigint CHECK(cost_rial>=0), raw_status int NOT NULL,
 adjustment_pending boolean NOT NULL DEFAULT false,
 observed_at timestamptz NOT NULL DEFAULT clock_timestamp(), PRIMARY KEY(account,message_id)
);
CREATE TABLE sms_cost_adjustments (
 reference text PRIMARY KEY, account text NOT NULL, message_id bigint NOT NULL,
 refund_rial bigint NOT NULL CHECK(refund_rial>0), operator text NOT NULL, reason text NOT NULL,
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 FOREIGN KEY(account,message_id) REFERENCES sms_costs(account,message_id)
);
CREATE TRIGGER sms_adjustment_immutable BEFORE UPDATE OR DELETE ON sms_cost_adjustments FOR EACH ROW EXECUTE FUNCTION money_immutable();
CREATE TABLE sms_panel_funding (
 reference text PRIMARY KEY, cash_rial bigint NOT NULL CHECK(cash_rial>0),
 credited_rial bigint NOT NULL CHECK(credited_rial>0), operator text NOT NULL,
 reason text NOT NULL, created_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE TRIGGER sms_funding_immutable BEFORE UPDATE OR DELETE ON sms_panel_funding FOR EACH ROW EXECUTE FUNCTION money_immutable();
CREATE TABLE sms_observations (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, account text NOT NULL,
 message_id bigint NOT NULL, cost_rial bigint, raw_status int NOT NULL,
 observed_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE TRIGGER sms_observation_immutable BEFORE UPDATE OR DELETE ON sms_observations FOR EACH ROW EXECUTE FUNCTION money_immutable();
ALTER TABLE sms_recipients ADD COLUMN raw_status int;
ALTER TABLE sms_recipients ADD COLUMN error_code text NOT NULL DEFAULT '';
ALTER TABLE sms_recipients ADD COLUMN next_at timestamptz NOT NULL DEFAULT clock_timestamp();
ALTER TABLE sms_recipients ADD COLUMN attempts integer NOT NULL DEFAULT 0;
ALTER TABLE sms_recipients ADD COLUMN body_cipher bytea;
ALTER TABLE sms_campaigns ADD COLUMN audience_all boolean NOT NULL DEFAULT false;
ALTER TABLE sms_campaigns ADD COLUMN audience_search text NOT NULL DEFAULT '';
ALTER TABLE sms_campaigns ADD COLUMN quote_expires_at timestamptz;
ALTER TABLE sms_campaigns ADD COLUMN cancelled boolean NOT NULL DEFAULT false;
CREATE TABLE sms_batches (
 id text PRIMARY KEY, purpose text NOT NULL, local_ids bigint[] NOT NULL,
 created_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE TRIGGER sms_batch_immutable BEFORE UPDATE OR DELETE ON sms_batches FOR EACH ROW EXECUTE FUNCTION money_immutable();
CREATE TABLE sms_purchase_lots (
 id text PRIMARY KEY REFERENCES sms_credit_entries(id), provider_id bigint NOT NULL REFERENCES providers(id),
 quantity bigint NOT NULL CHECK(quantity>0), remaining bigint NOT NULL CHECK(remaining>=0),
 unit_price_rial bigint NOT NULL DEFAULT 10000, source text NOT NULL DEFAULT 'legacy',
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(), CHECK(remaining<=quantity)
);
CREATE TABLE sms_purchase_funding (
 purchase_id text NOT NULL REFERENCES sms_purchase_lots(id), source_reference text NOT NULL,
 amount_rial bigint NOT NULL CHECK(amount_rial>0), PRIMARY KEY(purchase_id,source_reference)
);
CREATE TRIGGER sms_purchase_funding_immutable BEFORE UPDATE OR DELETE ON sms_purchase_funding FOR EACH ROW EXECUTE FUNCTION money_immutable();
CREATE TABLE sms_consumption (
 entry_id text NOT NULL REFERENCES sms_credit_entries(id), lot_id text NOT NULL REFERENCES sms_purchase_lots(id),
 quantity bigint NOT NULL CHECK(quantity>0), PRIMARY KEY(entry_id,lot_id)
);
CREATE TRIGGER sms_consumption_immutable BEFORE UPDATE OR DELETE ON sms_consumption FOR EACH ROW EXECUTE FUNCTION money_immutable();
CREATE FUNCTION sms_lot_post() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE needed bigint; take bigint; lot record;
BEGIN
 IF NEW.kind='purchase' AND NEW.available_delta>0 THEN
  INSERT INTO sms_purchase_lots(id,provider_id,quantity,remaining) VALUES(NEW.id,NEW.provider_id,NEW.available_delta,NEW.available_delta);
 ELSIF NEW.reserved_delta<0 AND NEW.available_delta=0 THEN
  needed:=-NEW.reserved_delta;
  FOR lot IN SELECT * FROM sms_purchase_lots WHERE provider_id=NEW.provider_id AND remaining>0 ORDER BY created_at,id FOR UPDATE LOOP
   take:=LEAST(needed,lot.remaining);
   INSERT INTO sms_consumption(entry_id,lot_id,quantity) VALUES(NEW.id,lot.id,take);
   UPDATE sms_purchase_lots SET remaining=remaining-take WHERE id=lot.id;
   needed:=needed-take; EXIT WHEN needed=0;
  END LOOP;
  -- Legacy/test grants without provenance remain explicitly unattributed.
 END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER sms_lot_post AFTER INSERT ON sms_credit_entries FOR EACH ROW EXECUTE FUNCTION sms_lot_post();
CREATE TABLE sms_blocks (
 phone_key bytea PRIMARY KEY, source text NOT NULL, updated_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE TABLE sms_consent_audit (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, business_id text NOT NULL,
 phone_key bytea NOT NULL, consent boolean NOT NULL, opted_out boolean NOT NULL,
 source text NOT NULL, created_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE FUNCTION sms_consent_log() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN
 INSERT INTO sms_consent_audit(business_id,phone_key,consent,opted_out,source) VALUES(NEW.business_id,NEW.phone_key,NEW.consent,NEW.opted_out,NEW.source); RETURN NEW;
END $$;
CREATE TRIGGER sms_consent_log AFTER INSERT OR UPDATE ON sms_permissions FOR EACH ROW EXECUTE FUNCTION sms_consent_log();
CREATE TRIGGER sms_consent_audit_immutable BEFORE UPDATE OR DELETE ON sms_consent_audit FOR EACH ROW EXECUTE FUNCTION money_immutable();
CREATE FUNCTION sms_appointment_event() RETURNS trigger LANGUAGE plpgsql AS $$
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
 'service',NEW.service_name,'start',NEW.starts_at,'old_start',previous_start,'price',NEW.price_rial,
 'paid',NEW.online_rial,'offline',NEW.offline_rial,'refund',NEW.payment_status='refunded','delta',NEW.online_rial-previous_paid,
 'first_payment',previous_paid=0,'payment_mode',NEW.payment_mode);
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
CREATE TRIGGER sms_appointment_event AFTER INSERT OR UPDATE ON appointments FOR EACH ROW EXECUTE FUNCTION sms_appointment_event();
