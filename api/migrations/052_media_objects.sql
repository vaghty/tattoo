ALTER TABLE shop_media
    ADD COLUMN object_key text UNIQUE,
    ADD COLUMN object_size integer,
    ADD COLUMN object_sha256 text,
    ALTER COLUMN data DROP NOT NULL,
    DROP CONSTRAINT shop_media_mime_check,
    ADD CHECK (mime IN ('image/jpeg', 'image/png', 'video/mp4')),
    ADD CHECK (data IS NOT NULL OR object_key IS NOT NULL),
    ADD CHECK ((object_key IS NULL AND object_size IS NULL AND object_sha256 IS NULL)
        OR (object_key IS NOT NULL AND object_size BETWEEN 1 AND 5242880
            AND object_sha256 IS NOT NULL AND object_sha256 ~ '^[0-9a-f]{64}$'
            AND object_key ~ '^provider/v1/[a-z0-9_-]+/[a-f0-9]{64}$'
            AND right(object_key, 64) = object_sha256
            AND object_size IS NOT NULL AND (data IS NULL OR octet_length(data) = object_size))),
    ADD CHECK (mime <> 'video/mp4' OR data IS NULL);

CREATE INDEX shop_media_legacy ON shop_media (id) WHERE object_key IS NULL;
CREATE INDEX shop_content_media ON shop_content (business_id, media_id);
CREATE INDEX shop_media_profile_avatar ON shop_media_profile (avatar_media_id);
CREATE TABLE shop_media_object_deletions (
    object_key text PRIMARY KEY,
    delete_after timestamptz NOT NULL DEFAULT (clock_timestamp() + interval '7 days')
);

CREATE FUNCTION retain_deleted_shop_media_object() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF OLD.object_key IS NOT NULL THEN
        INSERT INTO shop_media_object_deletions(object_key) VALUES (OLD.object_key);
    END IF;
    RETURN OLD;
END;
$$;

CREATE TRIGGER retain_deleted_shop_media_object
AFTER DELETE ON shop_media FOR EACH ROW EXECUTE FUNCTION retain_deleted_shop_media_object();
