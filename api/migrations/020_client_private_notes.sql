ALTER TABLE shop_clients
 ADD COLUMN note_cipher bytea,
 ADD COLUMN note_version bigint NOT NULL DEFAULT 1 CHECK(note_version > 0);

CREATE INDEX appointments_client_history ON appointments(business_id,client_id,starts_at DESC,id DESC);
