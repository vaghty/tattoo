-- Entitlements follow the contact identity at issuance. Editing a CRM phone
-- never transfers a private offer or its history to the new phone holder.
ALTER TABLE offer_assignments ADD COLUMN contact_key bytea;
ALTER TABLE offer_redemptions ADD COLUMN contact_key bytea;
-- Pre-binding records fail closed for new private redemption. Existing customer
-- booking ownership still permits historical receipt reads. Reassign explicitly.
CREATE FUNCTION offer_contact_binding_immutable() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF NEW.contact_key IS DISTINCT FROM OLD.contact_key THEN
  RAISE EXCEPTION 'offer contact binding is immutable';
 END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER offer_assignment_contact_immutable BEFORE UPDATE OF contact_key ON offer_assignments FOR EACH ROW EXECUTE FUNCTION offer_contact_binding_immutable();
CREATE TRIGGER offer_redemption_contact_immutable BEFORE UPDATE OF contact_key ON offer_redemptions FOR EACH ROW EXECUTE FUNCTION offer_contact_binding_immutable();
CREATE INDEX offer_assignment_contact ON offer_assignments(contact_key,offer_id) WHERE contact_key IS NOT NULL;
CREATE INDEX offer_redemption_contact ON offer_redemptions(contact_key,created_at DESC) WHERE contact_key IS NOT NULL;
