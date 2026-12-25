-- Account-wide notification preferences only. No queue, consent, billing,
-- notification/device, existing RLS or other delivery behavior changes.
-- Absent record is the virtual version 1 defaults; the first changed
-- preference is version 2. Not pre-populated or inferred from device tokens.
SET LOCAL lock_timeout='2s';
SET LOCAL statement_timeout='20s';

CREATE TABLE notification_preferences (
 realm text NOT NULL CHECK(realm IN ('provider','customer')),
 principal_id bigint NOT NULL CHECK(principal_id>0),
 customer_id bigint GENERATED ALWAYS AS (CASE WHEN realm='customer' THEN principal_id END) STORED REFERENCES customers(id) ON DELETE CASCADE,
 provider_id bigint GENERATED ALWAYS AS (CASE WHEN realm='provider' THEN principal_id END) STORED REFERENCES providers(id) ON DELETE CASCADE,
 schema_version smallint NOT NULL DEFAULT 1 CHECK(schema_version=1),
 version bigint NOT NULL CHECK(version>=2),
 push_appointments boolean NOT NULL,
 push_consultations boolean NOT NULL,
 push_reviews boolean NOT NULL,
 push_reminders boolean NOT NULL,
 push_subscriptions boolean NOT NULL CHECK(realm='provider' OR NOT push_subscriptions),
 push_digest boolean NOT NULL,
 quiet_enabled boolean NOT NULL,
 quiet_start_minute smallint NOT NULL CHECK(quiet_start_minute BETWEEN 0 AND 1439),
 quiet_end_minute smallint NOT NULL CHECK(quiet_end_minute BETWEEN 0 AND 1439 AND quiet_start_minute<>quiet_end_minute),
 updated_at timestamptz NOT NULL DEFAULT clock_timestamp() CHECK(isfinite(updated_at)),
 PRIMARY KEY (realm,principal_id)
);
-- The generated owner FKs have supporting indexes for parent deletion checks.
CREATE INDEX notification_preferences_customer ON notification_preferences(customer_id) WHERE customer_id IS NOT NULL;
CREATE INDEX notification_preferences_provider ON notification_preferences(provider_id) WHERE provider_id IS NOT NULL;

-- Defense in depth: the already authenticated and freshly locked family
-- establishes dedicated local context. No caller-supplied realm/owner values,
-- unrestricted table policy, SECURITY DEFINER, nor role grant additions.
ALTER TABLE notification_preferences ENABLE ROW LEVEL SECURITY;
ALTER TABLE notification_preferences FORCE ROW LEVEL SECURITY;
CREATE POLICY notification_preferences_read ON notification_preferences FOR SELECT USING(
 realm=current_setting('vaghty.notification_preference_realm',true) AND
 principal_id::text=current_setting('vaghty.notification_preference_owner',true));
CREATE POLICY notification_preferences_insert ON notification_preferences FOR INSERT WITH CHECK(
 realm=current_setting('vaghty.notification_preference_realm',true) AND
 principal_id::text=current_setting('vaghty.notification_preference_owner',true));
CREATE POLICY notification_preferences_update ON notification_preferences FOR UPDATE USING(
 realm=current_setting('vaghty.notification_preference_realm',true) AND
 principal_id::text=current_setting('vaghty.notification_preference_owner',true)) WITH CHECK(
 realm=current_setting('vaghty.notification_preference_realm',true) AND
 principal_id::text=current_setting('vaghty.notification_preference_owner',true));

CREATE FUNCTION notification_preferences_guard() RETURNS trigger LANGUAGE plpgsql
 SET search_path TO pg_catalog,pg_temp AS $$
BEGIN
 IF TG_OP='INSERT' THEN
  IF NEW.version<>2 THEN RAISE EXCEPTION 'invalid initial notification preference version' USING ERRCODE='23514'; END IF;
 ELSE
  IF (NEW.realm,NEW.principal_id,NEW.schema_version) IS DISTINCT FROM
     (OLD.realm,OLD.principal_id,OLD.schema_version) OR NEW.version<>OLD.version+1 THEN
   RAISE EXCEPTION 'invalid notification preference mutation' USING ERRCODE='23514';
  END IF;
 END IF;
 NEW.updated_at:=clock_timestamp();
 RETURN NEW;
END $$;
CREATE TRIGGER notification_preferences_guard BEFORE INSERT OR UPDATE ON notification_preferences
 FOR EACH ROW EXECUTE FUNCTION notification_preferences_guard();
