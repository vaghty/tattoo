-- A committed ordinary request expiry is relevant to the affected provider
-- as well as the existing customer. Add an inbox-only provider fact for
-- future transitions, not a financial/linked appointment event or backfill.
SET LOCAL lock_timeout='2s';
SET LOCAL statement_timeout='20s';

-- Preserve 083's exact existing queue shape and 087 kind policy. Only the
-- new provider-recipient expiry hints are inbox-only. Customer expiry and
-- every other existing push kind retain the original behavior.
CREATE OR REPLACE FUNCTION notification_push_enqueue() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE r text; owner bigint;
BEGIN
 IF NOT notification_remote_kind_allowed(NEW.kind) THEN RETURN NEW; END IF;
 IF TG_TABLE_NAME='provider_notifications' THEN r:='provider';owner:=NEW.provider_id;
 ELSE r:='customer';owner:=NEW.customer_id; END IF;
 IF r='provider' AND NEW.kind IN ('booking_request.expired','custom_booking_request.expired') THEN RETURN NEW; END IF;
 INSERT INTO jobs(kind,dedupe_key,payload,available_at)
 VALUES('notification.push','notification:push:'||r||':'||NEW.id,
 jsonb_build_object('realm',r,'notification_id',NEW.id,'actor_id',owner,'schema_version',2),clock_timestamp()+interval '20 seconds')
 ON CONFLICT(dedupe_key) DO NOTHING;
 RETURN NEW;
END $$;

CREATE FUNCTION booking_request_provider_expiry_notice() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 -- Match the real ordinary expiry worker's transition, not finance/linked
 -- appointment states, non-expiry updates, stale revisions or premature facts.
 IF OLD.state NOT IN ('requested','offered') OR NEW.state<>'expired'
  OR NEW.version<>OLD.version+1 OR OLD.booking_id IS NOT NULL OR NEW.booking_id IS NOT NULL
  OR OLD.expires_at>clock_timestamp() OR NEW.expires_at IS DISTINCT FROM OLD.expires_at
  OR NEW.id IS DISTINCT FROM OLD.id OR NEW.business_id IS DISTINCT FROM OLD.business_id OR NEW.customer_id IS DISTINCT FROM OLD.customer_id
  OR NEW.kind IS DISTINCT FROM OLD.kind OR NEW.revision IS DISTINCT FROM OLD.revision THEN
  RETURN NEW;
 END IF;
 -- Current durable business owner is the existing provider inbox recipient
 -- resolver. 062's before-insert label preserves the custom request alias.
 -- No quote, attachment, contact, private answers, price or slot commitment.
 INSERT INTO provider_notifications(provider_id,kind,title,body,href,event_key)
 SELECT b.owner_id,'booking_request.expired','مهلت درخواست نوبت تمام شد',
        'برای دیدن وضعیت، درخواست را باز کنید.','/provider/calendar/?request='||NEW.id,NEW.id||':'||NEW.version
 FROM businesses b WHERE b.id=NEW.business_id
 ON CONFLICT(event_key) DO NOTHING;
 RETURN NEW;
END $$;
CREATE TRIGGER booking_request_provider_expiry_notice AFTER UPDATE OF state ON booking_requests
 FOR EACH ROW EXECUTE FUNCTION booking_request_provider_expiry_notice();

-- Preserve the installed invoker search path hardening, no role or RLS edits.
DO $$
DECLARE installation_schema text:=current_schema();
BEGIN
 EXECUTE format('ALTER FUNCTION %I.notification_push_enqueue() SET search_path TO pg_catalog,%I,pg_temp',installation_schema,installation_schema);
 EXECUTE format('ALTER FUNCTION %I.booking_request_provider_expiry_notice() SET search_path TO pg_catalog,%I,pg_temp',installation_schema,installation_schema);
END $$;
