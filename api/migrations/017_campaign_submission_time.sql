-- Anchor the provider's local-ID lookup window to the actual submission. A
-- recipient may have remained queued while new campaign admission was disabled.
ALTER TABLE sms_recipients ADD COLUMN submitted_at timestamptz;

-- Preserve the existing conservative lookup window for historical attempts;
-- never grant an unknown send a fresh submission identity or an extended lease.
UPDATE sms_recipients SET submitted_at=created_at
WHERE state IN ('submitting','accepted','delivered','undelivered','review');
