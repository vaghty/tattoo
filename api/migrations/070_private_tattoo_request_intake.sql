ALTER TABLE booking_requests ADD COLUMN decline_reason_cipher bytea
 CHECK (decline_reason_cipher IS NULL OR (kind='custom' AND state='declined'));

-- Customer uploads are private until an authorized request consumes them.
CREATE TABLE booking_request_staged_attachments (
 id text PRIMARY KEY,
 business_id text NOT NULL REFERENCES businesses(id) ON DELETE CASCADE,
 customer_id bigint NOT NULL REFERENCES customers(id) ON DELETE CASCADE,
 upload_key text,
 mime text NOT NULL CHECK (mime IN ('image/jpeg','image/png','video/mp4','audio/mp4')),
 size_bytes integer NOT NULL CHECK (size_bytes BETWEEN 1 AND 5242880),
 source_size_bytes integer NOT NULL CHECK (source_size_bytes BETWEEN 1 AND 5242880),
 source_digest text NOT NULL CHECK (length(source_digest)=64),
 payload bytea NOT NULL CHECK (octet_length(payload)=size_bytes+28),
 expires_at timestamptz NOT NULL,
 UNIQUE(customer_id,business_id,upload_key)
);

CREATE INDEX booking_request_staged_attachments_customer_expiry
 ON booking_request_staged_attachments(customer_id,expires_at);
