ALTER TABLE appointments DROP CONSTRAINT appointments_status_check;
ALTER TABLE appointments ADD CONSTRAINT appointments_status_check CHECK(status IN ('confirmed','in_progress','completed','cancelled'));
ALTER TABLE appointments DROP CONSTRAINT appointments_business_id_tstzrange_excl;
ALTER TABLE appointments ADD CONSTRAINT appointments_no_overlap EXCLUDE USING gist(business_id WITH =,tstzrange(starts_at,ends_at,'[)') WITH &&) WHERE(status IN ('confirmed','in_progress','completed'));
ALTER TABLE appointments ADD COLUMN collected_rial bigint NOT NULL DEFAULT 0 CHECK(collected_rial>=0 AND collected_rial<=100000000000);
ALTER TABLE appointments ADD COLUMN completed_at timestamptz;
CREATE TABLE profile_views (
 business_id text NOT NULL REFERENCES businesses(id),
 day date NOT NULL,
 visitor_key bytea NOT NULL,
 PRIMARY KEY(business_id,day,visitor_key)
);
CREATE INDEX business_neighborhood ON businesses((document->>'neighborhood'),id) WHERE published;
