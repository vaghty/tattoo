-- Preserve historical underscore handles as permanent path aliases while new
-- canonical handles use DNS-safe labels. Applied migrations stay immutable.
ALTER TABLE business_usernames DROP CONSTRAINT business_usernames_username_check;
ALTER TABLE business_usernames ADD CONSTRAINT business_usernames_username_check
 CHECK (username ~ '^[a-z][a-z0-9_]{2,29}$' OR username ~ '^[a-z][a-z0-9-]{1,28}[a-z0-9]$');
ALTER TABLE businesses DROP CONSTRAINT businesses_username_format;
ALTER TABLE businesses ADD CONSTRAINT businesses_username_format
 CHECK (username ~ '^[a-z][a-z0-9_]{2,29}$' OR username ~ '^[a-z][a-z0-9-]{1,28}[a-z0-9]$');
CREATE OR REPLACE FUNCTION assign_business_username() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF NEW.username IS NULL THEN
  LOOP
   NEW.username := 'barber-' || substr(md5(random()::text || clock_timestamp()::text || NEW.id),1,23);
   INSERT INTO business_usernames(username,business_id) VALUES(NEW.username,NEW.id) ON CONFLICT DO NOTHING;
   EXIT WHEN FOUND;
  END LOOP;
 ELSE
  INSERT INTO business_usernames(username,business_id) VALUES(NEW.username,NEW.id);
 END IF;
 RETURN NEW;
END;
$$;
-- A payment return is a fixed server-controlled continuation, never a supplied URL.
ALTER TABLE money_payments ADD COLUMN return_host text NOT NULL DEFAULT '' CHECK(length(return_host)<=260);
ALTER TABLE money_payments ADD COLUMN return_business_id text REFERENCES businesses(id);
