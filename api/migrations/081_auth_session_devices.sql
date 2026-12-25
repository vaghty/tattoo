-- Additive session metadata and binding generations. Never manufacture a
-- historical last activity or infer endpoint ownership from an installation ID.
ALTER TABLE auth_sessions
  ADD COLUMN device_name text NOT NULL DEFAULT '' CHECK (length(device_name)<=64),
  ADD COLUMN metadata_version bigint NOT NULL DEFAULT 1 CHECK(metadata_version>0),
  ADD COLUMN last_authenticated_at timestamptz,
  ADD COLUMN revoked_reason text NOT NULL DEFAULT '' CHECK(revoked_reason IN ('','logout','refresh_replay','remote','revoke_others'));
ALTER TABLE auth_sessions ALTER COLUMN last_authenticated_at SET DEFAULT clock_timestamp();
CREATE INDEX auth_sessions_customer_active ON auth_sessions(customer_id,id DESC)
  WHERE realm='customer' AND revoked_at IS NULL;
CREATE INDEX auth_sessions_provider_active ON auth_sessions(provider_id,id DESC)
  WHERE realm='provider' AND revoked_at IS NULL;

-- Add unique, non-repeating generation even when a binding row is deleted then
-- recreated. Legacy registrations are UNVERIFIED; they need explicit safe
-- registration before the new sender may use them. No silent duplicate winner.
CREATE SEQUENCE notification_binding_generation;
ALTER TABLE notification_devices
  ADD COLUMN generation bigint NOT NULL DEFAULT nextval('notification_binding_generation') CHECK(generation>0),
  ADD COLUMN binding_verified boolean NOT NULL DEFAULT false,
  ADD COLUMN token_fingerprint bytea;
ALTER SEQUENCE notification_binding_generation OWNED BY notification_devices.generation;
-- Derive a lookup digest in the database; no raw token in an advisory key.
UPDATE notification_devices SET token_fingerprint=sha256(convert_to(token,'UTF8')) WHERE transport='fcm';
CREATE INDEX notification_devices_token_lookup ON notification_devices(token_fingerprint) WHERE transport='fcm';
CREATE UNIQUE INDEX notification_devices_verified_token ON notification_devices(token_fingerprint)
  WHERE transport='fcm' AND binding_verified;
CREATE UNIQUE INDEX notification_devices_verified_installation ON notification_devices(installation_id)
  WHERE transport='fcm' AND binding_verified;
-- An older binary cannot carry a previous verified generation onto a new
-- endpoint, transport or session. It still must not run a mixed-version sender.
CREATE FUNCTION invalidate_legacy_notification_binding() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 NEW.token_fingerprint:=CASE WHEN NEW.transport='fcm' THEN sha256(convert_to(NEW.token,'UTF8')) ELSE NULL END;
 IF TG_OP='UPDATE' AND NEW.generation=OLD.generation AND
    ROW(NEW.installation_id,NEW.realm,NEW.session_id,NEW.transport,NEW.token)
      IS DISTINCT FROM ROW(OLD.installation_id,OLD.realm,OLD.session_id,OLD.transport,OLD.token) THEN
   NEW.generation:=nextval('notification_binding_generation');
   NEW.binding_verified:=false;
 END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER invalidate_legacy_notification_binding BEFORE INSERT OR UPDATE ON notification_devices
 FOR EACH ROW EXECUTE FUNCTION invalidate_legacy_notification_binding();
