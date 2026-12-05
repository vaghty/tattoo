-- Standalone requests do not create or name a catalogue service.
ALTER TABLE booking_requests ADD COLUMN kind text NOT NULL DEFAULT 'fixed'
 CHECK (kind IN ('fixed', 'custom'));

CREATE INDEX booking_requests_custom_inbox ON booking_requests(business_id, created_at DESC, id DESC)
 WHERE kind='custom' AND state='requested';

-- Separate from portfolio media. These bytes cannot be referenced by any
-- public media route. They are encrypted to the request, tenant, ID and MIME.
CREATE TABLE booking_request_attachments (
 request_id text NOT NULL REFERENCES booking_requests(id) ON DELETE CASCADE,
 id text NOT NULL,
 position smallint NOT NULL CHECK (position BETWEEN 0 AND 4),
 mime text NOT NULL CHECK (mime IN ('image/jpeg','image/png','video/mp4','audio/mp4')),
 size_bytes integer NOT NULL CHECK (size_bytes BETWEEN 1 AND 5242880),
 payload bytea NOT NULL CHECK (octet_length(payload)=size_bytes+28),
 PRIMARY KEY(request_id,id),
 UNIQUE(request_id,position)
);
