-- Small derivatives follow the lifecycle of the original media row.
ALTER TABLE shop_media ADD COLUMN preview bytea
 CHECK (octet_length(preview) BETWEEN 1 AND 49152);

-- Private derivatives have their own authenticated encryption scope.
ALTER TABLE booking_request_attachments ADD COLUMN preview_payload bytea
 CHECK (octet_length(preview_payload) BETWEEN 29 AND 49180);
ALTER TABLE booking_request_staged_attachments ADD COLUMN preview_payload bytea
 CHECK (octet_length(preview_payload) BETWEEN 29 AND 49180);
