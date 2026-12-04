-- Booking feedback is individual, private to the booking customer, and never
-- included in business_reviews aggregates. NULL represents a withdrawal; its
-- monotonically increasing version prevents stale tabs from restoring a vote.
CREATE TABLE appointment_ratings (
 appointment_id text PRIMARY KEY REFERENCES appointments(id),
 stars smallint CHECK(stars BETWEEN 1 AND 5),
 version bigint NOT NULL DEFAULT 2 CHECK(version>=2),
 updated_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
