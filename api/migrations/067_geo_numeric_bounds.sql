-- Where row policies apply, stock point containment cannot narrow the index
-- before authorization. Numeric range comparisons can use an index condition
-- while still retaining the existing row policies and eligibility predicates.
CREATE INDEX geo_candidate_latlon_idx ON business_location_pins (latitude,longitude)
 WHERE public_at=revision AND latitude IS NOT NULL AND approved_publication_epoch IS NOT NULL;
-- The provisional GiST served the synthetic proof but no longer serves the
-- product SQL. This removes only the unused index, not any data or RLS rule.
DROP INDEX geo_candidate_position_gist;
