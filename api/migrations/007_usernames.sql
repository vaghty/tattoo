-- One namespace for current handles and permanent aliases prevents link takeover.
ALTER TABLE businesses ADD COLUMN username text;
ALTER TABLE businesses ADD COLUMN username_changed_at timestamptz;
CREATE TABLE business_usernames (
 username text PRIMARY KEY CHECK (username ~ '^[a-z][a-z0-9_]{2,29}$'),
 business_id text NOT NULL REFERENCES businesses(id) ON DELETE CASCADE,
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 UNIQUE (business_id, username)
);
CREATE INDEX business_usernames_business ON business_usernames(business_id);
UPDATE businesses SET username='barber_' || substr(md5(random()::text || clock_timestamp()::text || id),1,23);
INSERT INTO business_usernames(username,business_id) SELECT username,id FROM businesses;
ALTER TABLE businesses ALTER COLUMN username SET NOT NULL;
ALTER TABLE businesses ADD CONSTRAINT businesses_username_format CHECK (username ~ '^[a-z][a-z0-9_]{2,29}$');
ALTER TABLE businesses ADD CONSTRAINT businesses_username_unique UNIQUE(username);
-- Deferred FK allows inserting the generated namespace entry before its new business.
ALTER TABLE business_usernames DROP CONSTRAINT business_usernames_business_id_fkey;
ALTER TABLE business_usernames ADD FOREIGN KEY(business_id) REFERENCES businesses(id) ON DELETE CASCADE DEFERRABLE INITIALLY DEFERRED;
ALTER TABLE businesses ADD CONSTRAINT businesses_username_owner FOREIGN KEY(id,username) REFERENCES business_usernames(business_id,username) DEFERRABLE INITIALLY DEFERRED;
CREATE FUNCTION assign_business_username() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF NEW.username IS NULL THEN
  LOOP
   NEW.username := 'barber_' || substr(md5(random()::text || clock_timestamp()::text || NEW.id),1,23);
   INSERT INTO business_usernames(username,business_id) VALUES(NEW.username,NEW.id) ON CONFLICT DO NOTHING;
   EXIT WHEN FOUND;
  END LOOP;
 ELSE
  INSERT INTO business_usernames(username,business_id) VALUES(NEW.username,NEW.id);
 END IF;
 RETURN NEW;
END;
$$;
CREATE TRIGGER businesses_assign_username BEFORE INSERT ON businesses FOR EACH ROW EXECUTE FUNCTION assign_business_username();
