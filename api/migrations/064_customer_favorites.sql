-- Favorites are private to the customer, independent of public reviews and
-- stable across business username, subdomain, and publication changes.
CREATE TABLE customer_favorites (
 customer_id bigint NOT NULL REFERENCES customers(id) ON DELETE CASCADE,
 business_id text NOT NULL REFERENCES businesses(id) ON DELETE CASCADE,
 PRIMARY KEY (customer_id,business_id)
);
CREATE INDEX customer_favorites_business ON customer_favorites(business_id);

ALTER TABLE customer_favorites ENABLE ROW LEVEL SECURITY;
ALTER TABLE customer_favorites FORCE ROW LEVEL SECURITY;
CREATE POLICY customer_favorites_own ON customer_favorites FOR ALL USING (
 customer_id::text=current_setting('vaghty.favorites_customer_id',true)
) WITH CHECK (
 customer_id::text=current_setting('vaghty.favorites_customer_id',true)
);
