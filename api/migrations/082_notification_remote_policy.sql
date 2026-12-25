-- Current subscription-only release: do not create external push work for
-- legacy appointment money or the local-only mock. Keep authorized historical
-- inbox rows/read revisions and ordinary legacy expiry/inquiry records intact.
-- This is a narrow existing-kind denial, NOT the complete event catalog or a
-- new dispatch permission. Existing queued jobs need the same check at admission.
SET LOCAL lock_timeout = '2s';
SET LOCAL statement_timeout = '20s';

CREATE FUNCTION notification_remote_kind_allowed(v_kind text) RETURNS boolean
LANGUAGE sql IMMUTABLE SET search_path TO pg_catalog,pg_temp AS $$
 SELECT COALESCE(v_kind NOT IN (
  'appointment.payment',
  'appointment.settlement_requested',
  'booking_request.payment_failed_retryable',
  'custom_booking_request.payment_failed_retryable',
  'system.test'
 ), false)
$$;

CREATE OR REPLACE FUNCTION notification_push_enqueue() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE r text; owner bigint;
BEGIN
 IF NOT notification_remote_kind_allowed(NEW.kind) THEN RETURN NEW; END IF;
 IF TG_TABLE_NAME='provider_notifications' THEN r:='provider'; owner:=NEW.provider_id;
 ELSE r:='customer'; owner:=NEW.customer_id; END IF;
 INSERT INTO jobs(kind,dedupe_key,payload,available_at)
 VALUES('notification.push','notification:push:'||r||':'||NEW.id,
 jsonb_build_object('realm',r,'notification_id',NEW.id,'actor_id',owner),clock_timestamp()+interval '20 seconds')
 ON CONFLICT(dedupe_key) DO NOTHING;
 RETURN NEW;
END $$;

-- Existing installation namespace, built-ins first, temporary objects last.
-- Both functions retain invoker semantics; no grants, RLS or table rewrites.
DO $$
DECLARE installation_schema text:=current_schema();
BEGIN
 EXECUTE format('ALTER FUNCTION %I.notification_push_enqueue() SET search_path TO pg_catalog,%I,pg_temp',installation_schema,installation_schema);
END $$;
