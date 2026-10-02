CREATE TABLE shop_media (
 id text PRIMARY KEY,
 business_id text NOT NULL REFERENCES businesses(id),
 mime text NOT NULL CHECK(mime IN ('image/jpeg','image/png')),
 data bytea NOT NULL CHECK(octet_length(data)<=5242880),
 width integer NOT NULL CHECK(width BETWEEN 1 AND 4096),
 height integer NOT NULL CHECK(height BETWEEN 1 AND 4096),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 UNIQUE(business_id,id)
);
CREATE TABLE shop_media_profile (
 business_id text PRIMARY KEY REFERENCES businesses(id),
 avatar_media_id text,
 version bigint NOT NULL DEFAULT 1,
 FOREIGN KEY(business_id,avatar_media_id) REFERENCES shop_media(business_id,id)
);
CREATE TABLE shop_content (
 id text PRIMARY KEY,
 business_id text NOT NULL REFERENCES businesses(id),
 media_id text NOT NULL,
 kind text NOT NULL CHECK(kind IN ('post','story')),
 caption text NOT NULL CHECK(length(caption)<=1000),
 archived boolean NOT NULL DEFAULT false,
 version bigint NOT NULL DEFAULT 1,
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 expires_at timestamptz,
 FOREIGN KEY(business_id,media_id) REFERENCES shop_media(business_id,id),
 CHECK((kind='story' AND expires_at IS NOT NULL) OR (kind='post' AND expires_at IS NULL))
);
CREATE INDEX shop_content_business ON shop_content(business_id,created_at DESC);
