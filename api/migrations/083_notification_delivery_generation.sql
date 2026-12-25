-- Generation 0 is historical and can never authorize a current verified binding.
-- Preserve the existing per-installation semantic dedupe constraint: a new
-- generation may not replay an old event to the same installation.
SET LOCAL lock_timeout = '2s';
SET LOCAL statement_timeout = '20s';
ALTER TABLE notification_receipts
 ADD COLUMN binding_generation bigint NOT NULL DEFAULT 0 CHECK(binding_generation>=0);
ALTER TABLE notification_push_deliveries
 ADD COLUMN binding_generation bigint NOT NULL DEFAULT 0 CHECK(binding_generation>=0);

-- New parent intents have an explicit schema version. Historical queued parent
-- jobs from before this migration are not automatically expanded on enable.
CREATE OR REPLACE FUNCTION notification_push_enqueue() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE r text; owner bigint;
BEGIN
 IF NOT notification_remote_kind_allowed(NEW.kind) THEN RETURN NEW; END IF;
 IF TG_TABLE_NAME='provider_notifications' THEN r:='provider';owner:=NEW.provider_id;
 ELSE r:='customer';owner:=NEW.customer_id; END IF;
 INSERT INTO jobs(kind,dedupe_key,payload,available_at)
 VALUES('notification.push','notification:push:'||r||':'||NEW.id,
 jsonb_build_object('realm',r,'notification_id',NEW.id,'actor_id',owner,'schema_version',2),clock_timestamp()+interval '20 seconds')
 ON CONFLICT(dedupe_key) DO NOTHING;
 RETURN NEW;
END $$;
-- Preserve the installed invoker search path hardening from 082.
DO $$
DECLARE installation_schema text:=current_schema();
BEGIN
 EXECUTE format('ALTER FUNCTION %I.notification_push_enqueue() SET search_path TO pg_catalog,%I,pg_temp',installation_schema,installation_schema);
END $$;
