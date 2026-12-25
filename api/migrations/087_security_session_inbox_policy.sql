-- New OTP session notices are authorized for the private inbox only.
-- Cross-device push to a new login must not be enabled until the distinct
-- existing-session recipient policy and controlled device pilot pass. Preserve
-- all existing policy denials and other channel semantics; no backfill or sends.
SET LOCAL lock_timeout='2s';
SET LOCAL statement_timeout='20s';

CREATE OR REPLACE FUNCTION notification_remote_kind_allowed(v_kind text) RETURNS boolean
LANGUAGE sql IMMUTABLE SET search_path TO pg_catalog,pg_temp AS $$
 SELECT COALESCE(v_kind NOT LIKE 'subscription.%' AND v_kind NOT IN (
  'appointment.payment',
  'appointment.settlement_requested',
  'booking_request.payment_failed_retryable',
  'custom_booking_request.payment_failed_retryable',
  'system.test',
  'security.new_session'
 ), false)
$$;
