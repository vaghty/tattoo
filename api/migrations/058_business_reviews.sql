CREATE TABLE business_reviews (
 id text PRIMARY KEY,
 business_id text NOT NULL REFERENCES businesses(id),
 customer_id bigint NOT NULL REFERENCES customers(id),
 rating smallint NOT NULL CHECK (rating BETWEEN 1 AND 5),
 comment text NOT NULL DEFAULT '' CHECK (length(comment)<=1000),
 comment_hidden boolean NOT NULL DEFAULT false,
 state text NOT NULL DEFAULT 'active' CHECK (state IN ('active','withdrawn','admin_hidden')),
 version bigint NOT NULL DEFAULT 2 CHECK (version>=2),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 updated_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 UNIQUE (business_id,customer_id)
);
CREATE INDEX business_reviews_public ON business_reviews(business_id,created_at DESC,id DESC) INCLUDE (rating) WHERE state='active';
CREATE INDEX business_reviews_completed_visit ON appointments(business_id,customer_id) WHERE status='completed' AND customer_id IS NOT NULL;

CREATE TABLE business_review_audit (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 review_id text NOT NULL REFERENCES business_reviews(id),
 actor_realm text NOT NULL CHECK (actor_realm IN ('customer','provider')),
 actor_id bigint NOT NULL,
 action text NOT NULL CHECK (action IN ('save','withdraw','hide_comment')),
 reason text NOT NULL DEFAULT '' CHECK (length(reason)<=500),
 at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX business_review_actor_rate ON business_review_audit(actor_realm,actor_id,at DESC);
CREATE FUNCTION reject_review_audit_change() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 RAISE EXCEPTION 'review audit history is append-only';
END $$;
CREATE TRIGGER review_audit_append_only BEFORE UPDATE OR DELETE ON business_review_audit
 FOR EACH ROW EXECUTE FUNCTION reject_review_audit_change();

CREATE TABLE review_blocklist (
 id text PRIMARY KEY,
 phrase text NOT NULL CHECK (length(phrase) BETWEEN 1 AND 80),
 match_key text NOT NULL UNIQUE CHECK (length(match_key) BETWEEN 1 AND 80),
 enabled boolean NOT NULL,
 version bigint NOT NULL DEFAULT 2 CHECK (version>=2)
);

-- App/migration owner operates its domain tables; the distinct, non-owning
-- admin runtime gets only explicit grants and transaction-scoped RLS access.
ALTER TABLE business_reviews ENABLE ROW LEVEL SECURITY;
ALTER TABLE review_blocklist ENABLE ROW LEVEL SECURITY;
CREATE POLICY business_reviews_scoped_staff ON business_reviews
 USING (current_setting('vaghty.review_staff',true)='on' AND nullif(current_setting('vaghty.admin_session',true),'') IS NOT NULL)
 WITH CHECK (current_setting('vaghty.review_staff',true)='on' AND nullif(current_setting('vaghty.admin_session',true),'') IS NOT NULL);
CREATE POLICY review_blocklist_scoped_staff ON review_blocklist
 USING (current_setting('vaghty.review_staff',true)='on' AND nullif(current_setting('vaghty.admin_session',true),'') IS NOT NULL)
 WITH CHECK (current_setting('vaghty.review_staff',true)='on' AND nullif(current_setting('vaghty.admin_session',true),'') IS NOT NULL);
