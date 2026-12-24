-- Additive typed scheduling discriminator. Legacy records retain an empty
-- marker and require no rewrite; old decoders still see a string service ID.
SET LOCAL lock_timeout = '2s';
SET LOCAL statement_timeout = '20s';
ALTER TABLE appointments ADD COLUMN appointment_kind text NOT NULL DEFAULT '';
ALTER TABLE appointments ADD CONSTRAINT appointments_manual_tattoo_snapshot CHECK (
 appointment_kind='' OR (
  appointment_kind='tattoo_manual' AND service_id='' AND service_name<>''
  AND services='[]'::jsonb AND customer_id IS NULL AND checkout IS NULL AND quote_key IS NULL
  AND hold_expires_at IS NULL AND status IN ('confirmed','in_progress','completed','cancelled')
  AND price_rial IS NULL AND payment_mode='none' AND payment_status='none'
  AND online_rial=0 AND offline_rial=0 AND collected_rial=0 AND NOT settlement_requested
  AND ends_at-starts_at BETWEEN interval '5 minutes' AND interval '480 minutes'
  AND mod(extract(epoch FROM ends_at-starts_at),300)=0
  AND mod(extract(epoch FROM starts_at),300)=0
 )
) NOT VALID;
ALTER TABLE appointments VALIDATE CONSTRAINT appointments_manual_tattoo_snapshot;
CREATE FUNCTION guard_manual_tattoo_snapshot() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF NEW.appointment_kind IS DISTINCT FROM OLD.appointment_kind OR
  (OLD.appointment_kind='tattoo_manual' AND (NEW.business_id IS DISTINCT FROM OLD.business_id
   OR NEW.client_id IS DISTINCT FROM OLD.client_id OR NEW.service_name IS DISTINCT FROM OLD.service_name
   OR NEW.ends_at-NEW.starts_at IS DISTINCT FROM OLD.ends_at-OLD.starts_at)) THEN
  RAISE EXCEPTION USING ERRCODE='23514',MESSAGE='Immutable typed manual appointment snapshot';
 END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER appointment_tattoo_snapshot_guard BEFORE UPDATE ON appointments
 FOR EACH ROW EXECUTE FUNCTION guard_manual_tattoo_snapshot();

-- All paid-term revocations use the same per-owner transaction advisory lock
-- as existing calendar writes and subscription capture. This doesn't require
-- provider UPDATE privileges on grant rows or a SECURITY DEFINER function.
CREATE FUNCTION serialize_paid_term_revocation() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE owner bigint;
BEGIN
 SELECT owner_id INTO owner FROM businesses WHERE id=OLD.business_id;
 IF owner IS NULL THEN RAISE EXCEPTION 'Paid term has no owner' USING ERRCODE='23514'; END IF;
 PERFORM pg_advisory_xact_lock(hashtextextended('shop:'||owner::text,0));
 RETURN NEW;
END $$;
CREATE TRIGGER subscription_paid_revocation_schedule_lock BEFORE UPDATE OF state ON subscription_grants
 FOR EACH ROW WHEN (OLD.source_kind='paid' AND OLD.state='active' AND NEW.state='revoked')
 EXECUTE FUNCTION serialize_paid_term_revocation();

-- Recheck actual term and clock after durable result/outbox writes, at the end
-- of the transaction. Use the existing authenticated transaction-local RLS
-- context; never establish a different owner from NEW or elevate privileges.
CREATE FUNCTION check_manual_tattoo_entitlement_commit() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE owner bigint; admitted_at timestamptz;
BEGIN
 IF current_setting('vaghty.realm',true) IS DISTINCT FROM 'provider' THEN
  RAISE EXCEPTION 'Typed manual appointment requires authenticated provider context' USING ERRCODE='P0TAT'; END IF;
 SELECT owner_id INTO owner FROM businesses WHERE id=NEW.business_id AND business_type='tattoo'
  AND owner_id::text=current_setting('vaghty.provider_id',true);
 IF owner IS NULL THEN RAISE EXCEPTION 'Typed manual appointment requires a tattoo owner' USING ERRCODE='P0TAT'; END IF;
 PERFORM pg_advisory_xact_lock(hashtextextended('shop:'||owner::text,0));
 admitted_at:=clock_timestamp();
 IF NOT EXISTS (
  SELECT 1 FROM subscription_grants g
  JOIN subscription_orders o ON o.id=g.source_order_id AND o.business_id=NEW.business_id AND o.provider_id=owner
  JOIN subscription_captures c ON c.order_id=o.id AND c.payment_id=o.payment_id
  WHERE g.business_id=NEW.business_id AND g.source_kind='paid' AND g.state='active'
   AND o.state='paid' AND c.captured_rial=o.price_rial AND c.paid_at<=admitted_at
   AND g.starts_at<=admitted_at AND g.ends_at>admitted_at
 ) THEN RAISE EXCEPTION 'Typed manual appointment requires active paid access' USING ERRCODE='P0TAT'; END IF;
 IF TG_OP='INSERT' THEN
  IF NEW.starts_at<=admitted_at THEN RAISE EXCEPTION 'Manual appointment start has passed' USING ERRCODE='P0TME'; END IF;
 ELSIF NEW.starts_at IS DISTINCT FROM OLD.starts_at THEN
  IF NEW.starts_at<=admitted_at OR OLD.starts_at<=admitted_at THEN RAISE EXCEPTION 'Manual appointment move cutoff has passed' USING ERRCODE='P0TME'; END IF;
 END IF;
 RETURN NULL;
END $$;
CREATE CONSTRAINT TRIGGER appointment_tattoo_entitlement_commit AFTER INSERT OR UPDATE ON appointments
 DEFERRABLE INITIALLY DEFERRED FOR EACH ROW
 WHEN (NEW.appointment_kind='tattoo_manual' AND NEW.status<>'cancelled')
 EXECUTE FUNCTION check_manual_tattoo_entitlement_commit();

-- Match the existing subscription guard namespace discipline (migration 044).
-- pg_catalog first, actual installation namespace next, pg_temp explicitly last.
DO $$
DECLARE guard text; installation_schema text:=current_schema();
BEGIN
 FOREACH guard IN ARRAY ARRAY['guard_manual_tattoo_snapshot','serialize_paid_term_revocation','check_manual_tattoo_entitlement_commit'] LOOP
  EXECUTE format('ALTER FUNCTION %I.%I() SET search_path TO pg_catalog,%I,pg_temp',installation_schema,guard,installation_schema);
 END LOOP;
END $$;
