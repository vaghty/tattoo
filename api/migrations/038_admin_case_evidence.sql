-- Additive evidence for assignment/status transitions. Earlier history remains
-- immutable and accurately has no additional transition snapshot.
ALTER TABLE admin_case_events ADD COLUMN transition jsonb NOT NULL DEFAULT '{}'
 CHECK(jsonb_typeof(transition)='object');
