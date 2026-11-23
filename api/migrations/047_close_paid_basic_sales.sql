-- Existing orders remain eligible for inquiry, capture and reconciliation.
-- Fence stale application versions that still offer the retired catalogue.
CREATE FUNCTION reject_retired_subscription_sale() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
 IF NEW.catalogue_version = 'basic-2026-11-14-v1' THEN
   RAISE EXCEPTION 'retired subscription catalogue' USING ERRCODE = '23514';
 END IF;
 RETURN NEW;
END
$$;
CREATE TRIGGER subscription_order_admission
 BEFORE INSERT ON subscription_orders
 FOR EACH ROW EXECUTE FUNCTION reject_retired_subscription_sale();
