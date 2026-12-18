SET LOCAL lock_timeout='2s';
-- No default. Old writers and existing ciphertext must remain distinguishable.
-- Only queued items need review. In-flight submissions retain their inquiry IDs.
ALTER TABLE sms_notices ADD COLUMN renderer_version smallint;
