SET LOCAL lock_timeout = '2s';
CREATE TABLE studio_forms (
 business_id text NOT NULL REFERENCES businesses(id),
 version bigint NOT NULL CHECK (version>0),
 definition jsonb NOT NULL,
 published_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY (business_id,version)
);
CREATE FUNCTION reject_studio_revision_edit() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 RAISE EXCEPTION 'Published form revisions are immutable';
END $$;
CREATE TRIGGER immutable_studio_revision BEFORE UPDATE OR DELETE ON studio_forms
 FOR EACH ROW EXECUTE FUNCTION reject_studio_revision_edit();
