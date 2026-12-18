-- Expand only: NULL preserves the migration-pending state for old workspaces.
-- This migration does not backfill, publish, revoke rights or rewrite history.
SET LOCAL lock_timeout = '2s';
SET LOCAL statement_timeout = '20s';

ALTER TABLE businesses
  ADD COLUMN business_type text,
  ADD COLUMN custom_requests_enabled boolean NOT NULL DEFAULT false,
  ADD CONSTRAINT businesses_type_valid CHECK (business_type IN ('salon', 'tattoo')),
  ADD CONSTRAINT businesses_custom_requests_salon_only CHECK (
    NOT custom_requests_enabled OR business_type IS NOT DISTINCT FROM 'salon'
  );
