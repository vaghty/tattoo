-- Keep publication changes in a workspace-local generation. Older approved
-- pins remain private until the owner explicitly approves the new generation.
ALTER TABLE businesses ADD COLUMN geo_publication_epoch bigint NOT NULL DEFAULT 1
 CHECK(geo_publication_epoch>0);
ALTER TABLE business_location_pins ADD COLUMN approved_publication_epoch bigint
 CHECK(approved_publication_epoch>0);

CREATE FUNCTION vaghty_geo_bump_publication_epoch() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $$
BEGIN
 IF NEW.published IS DISTINCT FROM OLD.published THEN
  NEW.geo_publication_epoch:=OLD.geo_publication_epoch+1;
 ELSE
  NEW.geo_publication_epoch:=OLD.geo_publication_epoch;
 END IF;
 RETURN NEW;
END;
$$;
CREATE TRIGGER geo_publication_epoch BEFORE UPDATE ON businesses
FOR EACH ROW EXECUTE FUNCTION vaghty_geo_bump_publication_epoch();

-- Scope is set by the internal read-only Store, never from HTTP input.
-- No SELECT on unconfirmed/draft rows through this scope.
CREATE POLICY geo_candidate_business ON businesses FOR SELECT USING (
 current_setting('vaghty.realm',true)='geo_directory' AND published
);
CREATE POLICY geo_candidate_pin ON business_location_pins FOR SELECT USING (
 current_setting('vaghty.realm',true)='geo_directory' AND public_at=revision AND latitude IS NOT NULL AND
 EXISTS (SELECT 1 FROM businesses b WHERE b.id=business_location_pins.business_id AND b.published
         AND b.geo_publication_epoch=business_location_pins.approved_publication_epoch)
);
CREATE INDEX geo_candidate_position_gist ON business_location_pins
 USING gist (point(longitude,latitude))
 WHERE public_at=revision AND latitude IS NOT NULL AND approved_publication_epoch IS NOT NULL;
