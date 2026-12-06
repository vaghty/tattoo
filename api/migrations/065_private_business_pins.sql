-- An owner draft is private, not a discovery source. No backfill or reading
-- outside owner scope. Separate future public projections must filter consent
-- and publication together without granting access to this table.
CREATE TABLE business_location_pins (
 business_id text PRIMARY KEY REFERENCES businesses(id) ON DELETE CASCADE,
 revision bigint NOT NULL CHECK(revision>0),
 latitude double precision,
 longitude double precision,
 public_at bigint,
 CHECK ((latitude IS NULL) = (longitude IS NULL)),
 CHECK (latitude BETWEEN -90 AND 90 AND longitude BETWEEN -180 AND 180),
 CHECK (public_at IS NULL OR (public_at=revision AND latitude IS NOT NULL AND longitude IS NOT NULL))
);
ALTER TABLE business_location_pins ENABLE ROW LEVEL SECURITY;
ALTER TABLE business_location_pins FORCE ROW LEVEL SECURITY;
CREATE POLICY business_location_pin_owner ON business_location_pins FOR ALL USING (
 current_setting('vaghty.realm',true)='provider' AND
 EXISTS (SELECT 1 FROM businesses b WHERE b.id=business_location_pins.business_id
         AND b.owner_id::text=current_setting('vaghty.provider_id',true))
) WITH CHECK (
 current_setting('vaghty.realm',true)='provider' AND
 EXISTS (SELECT 1 FROM businesses b WHERE b.id=business_location_pins.business_id
         AND b.owner_id::text=current_setting('vaghty.provider_id',true))
);
