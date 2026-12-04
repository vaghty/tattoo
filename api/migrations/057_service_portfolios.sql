-- Service records are stable IDs inside businesses.document; the application
-- validates them while holding the same business row lock as workspace writes.
-- The two composite references below forbid foreign posts and stories even
-- if a future writer forgets to check the application boundary.
ALTER TABLE shop_content ADD CONSTRAINT shop_content_portfolio_target UNIQUE (business_id,id,kind);

CREATE TABLE service_portfolios (
 business_id text NOT NULL REFERENCES businesses(id),
 service_id text NOT NULL CHECK(length(service_id) BETWEEN 1 AND 128),
 version bigint NOT NULL DEFAULT 1 CHECK(version>0),
 cover_post_id text,
 PRIMARY KEY(business_id,service_id)
);

CREATE TABLE service_portfolio_posts (
 business_id text NOT NULL,
 service_id text NOT NULL,
 post_id text NOT NULL,
 post_kind text NOT NULL DEFAULT 'post' CHECK(post_kind='post'),
 position bigint NOT NULL CHECK(position>=0),
 PRIMARY KEY(business_id,service_id,post_id),
 CONSTRAINT service_portfolio_position UNIQUE(business_id,service_id,position) DEFERRABLE INITIALLY DEFERRED,
 FOREIGN KEY(business_id,service_id) REFERENCES service_portfolios(business_id,service_id) ON DELETE CASCADE,
 FOREIGN KEY(business_id,post_id,post_kind) REFERENCES shop_content(business_id,id,kind) ON DELETE CASCADE
);

CREATE INDEX service_portfolio_by_post ON service_portfolio_posts(business_id,post_id);

ALTER TABLE service_portfolios ADD CONSTRAINT service_portfolio_cover_is_attached
 FOREIGN KEY(business_id,service_id,cover_post_id) REFERENCES service_portfolio_posts(business_id,service_id,post_id)
 ON DELETE SET NULL (cover_post_id) DEFERRABLE INITIALLY DEFERRED;
