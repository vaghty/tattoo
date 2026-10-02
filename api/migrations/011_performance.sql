-- Read-mostly live polling uses a compact, transactionally updated provider row.
-- Existing notification writes already increment this same revision.
CREATE FUNCTION shop_home_revision() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE recipient bigint;
BEGIN
 IF TG_TABLE_NAME='businesses' THEN
  recipient := NEW.owner_id;
 ELSE
  SELECT owner_id INTO recipient FROM businesses WHERE id=NEW.business_id;
 END IF;
 IF recipient IS NOT NULL THEN
  INSERT INTO provider_notification_revisions(provider_id) VALUES(recipient)
  ON CONFLICT(provider_id) DO UPDATE SET revision=provider_notification_revisions.revision+1;
 END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER business_home_revision AFTER INSERT OR UPDATE ON businesses FOR EACH ROW EXECUTE FUNCTION shop_home_revision();
CREATE TRIGGER appointment_home_revision AFTER INSERT OR UPDATE ON appointments FOR EACH ROW EXECUTE FUNCTION shop_home_revision();
CREATE TRIGGER event_home_revision AFTER INSERT ON shop_events FOR EACH ROW EXECUTE FUNCTION shop_home_revision();
CREATE TRIGGER view_home_revision AFTER INSERT ON profile_views FOR EACH ROW EXECUTE FUNCTION shop_home_revision();
-- Range access for tenant expiry and next-expiry time invalidation; customer
-- expiry also releases cross-business exclusion constraints before a new hold.
CREATE INDEX appointment_business_expiring_holds ON appointments(business_id,hold_expires_at) WHERE status='held';
CREATE INDEX appointment_customer_expiring_holds ON appointments(customer_id,hold_expires_at) WHERE status='held';
CREATE INDEX public_booking_rates_expiry ON public_booking_rates(window_start);
