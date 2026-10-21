-- Provider-owned contact details are separate from customer account identity.
ALTER TABLE shop_clients
 ADD COLUMN profile_cipher bytea,
 ADD COLUMN contact_created_at timestamptz,
 ADD COLUMN contact_updated_at timestamptz;

-- Existing rows have unknown creation times; do not invent historical dates.
ALTER TABLE shop_clients
 ALTER COLUMN contact_created_at SET DEFAULT clock_timestamp(),
 ALTER COLUMN contact_updated_at SET DEFAULT clock_timestamp();

CREATE FUNCTION client_contact_updated() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 NEW.contact_updated_at := clock_timestamp();
 RETURN NEW;
END;
$$;
CREATE TRIGGER client_contact_updated BEFORE UPDATE OF name,phone_key,archived,profile_cipher,note_cipher
 ON shop_clients FOR EACH ROW EXECUTE FUNCTION client_contact_updated();

CREATE INDEX shop_events_client_activity ON shop_events(business_id,resource_id,created_at DESC,id DESC)
 WHERE kind LIKE 'client.%';
