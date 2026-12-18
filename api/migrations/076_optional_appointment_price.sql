-- Unquoted services retain a NULL price even after confirmation.
SET LOCAL lock_timeout = '2s';
SET LOCAL statement_timeout = '20s';
ALTER TABLE appointments ALTER COLUMN price_rial DROP NOT NULL;
ALTER TABLE appointments ADD CONSTRAINT appointments_unknown_price_no_payment
 CHECK (price_rial IS NOT NULL OR (payment_mode IN ('none','manual') AND online_rial=0
 AND offline_rial=0 AND collected_rial=0 AND NOT settlement_requested)) NOT VALID;
ALTER TABLE appointments VALIDATE CONSTRAINT appointments_unknown_price_no_payment;
