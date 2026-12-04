-- Ratings remain one per customer and business. Comments are independent rows
-- (including if the customer never gave a rating). Previously visible review
-- text is copied, not destroyed or silently restored if it had been moderated.
CREATE TABLE business_review_comments (
 id text PRIMARY KEY,
 business_id text NOT NULL REFERENCES businesses(id),
 customer_id bigint NOT NULL REFERENCES customers(id),
 legacy_review_id text UNIQUE REFERENCES business_reviews(id),
 comment text NOT NULL CHECK (length(comment)<=1000),
 state text NOT NULL DEFAULT 'active' CHECK (state IN ('active','hidden','deleted')),
 version bigint NOT NULL DEFAULT 1 CHECK (version>0),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 updated_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 CHECK ((state='active') = (length(comment)>0))
);
CREATE INDEX business_review_comments_page ON business_review_comments(business_id,created_at DESC,id DESC) INCLUDE (state);
INSERT INTO business_review_comments(id,business_id,customer_id,legacy_review_id,comment,state,created_at,updated_at)
 SELECT 'cmt_'||substr(id,5),business_id,customer_id,id,
        CASE WHEN state='active' AND NOT comment_hidden THEN comment ELSE '' END,
        CASE WHEN state='withdrawn' THEN 'deleted' WHEN state='admin_hidden' OR comment_hidden THEN 'hidden' ELSE 'active' END,
        created_at,updated_at
 FROM business_reviews WHERE length(comment)>0;

CREATE TABLE business_review_replies (
 id text PRIMARY KEY,
 comment_id text NOT NULL REFERENCES business_review_comments(id),
 parent_id text,
 customer_id bigint REFERENCES customers(id),
 provider_id bigint REFERENCES providers(id),
 comment text NOT NULL CHECK (length(comment)<=1000),
 state text NOT NULL DEFAULT 'active' CHECK (state IN ('active','hidden','deleted')),
 version bigint NOT NULL DEFAULT 1 CHECK (version>0),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 updated_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 CHECK ((customer_id IS NULL) <> (provider_id IS NULL)),
 CHECK ((state='active') = (length(comment)>0)),
 CHECK (parent_id IS DISTINCT FROM id),
 UNIQUE(comment_id,id),
 FOREIGN KEY(comment_id,parent_id) REFERENCES business_review_replies(comment_id,id)
);
CREATE INDEX business_review_replies_page ON business_review_replies(comment_id,created_at DESC,id DESC) INCLUDE (state);

CREATE TABLE business_review_discussion_audit (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 comment_id text NOT NULL REFERENCES business_review_comments(id),
 reply_id text,
 actor_realm text NOT NULL CHECK (actor_realm IN ('customer','provider')),
 actor_id bigint NOT NULL,
 action text NOT NULL CHECK (action IN ('create','edit','delete','hide')),
 reason text NOT NULL DEFAULT '' CHECK (length(reason)<=500),
 at timestamptz NOT NULL DEFAULT clock_timestamp(),
 FOREIGN KEY(comment_id,reply_id) REFERENCES business_review_replies(comment_id,id)
);
CREATE INDEX review_discussion_actor_rate ON business_review_discussion_audit(actor_realm,actor_id,at DESC);
CREATE TRIGGER review_discussion_audit_append_only BEFORE UPDATE OR DELETE ON business_review_discussion_audit
 FOR EACH ROW EXECUTE FUNCTION reject_review_audit_change();
