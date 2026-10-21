-- A final database check closes the small interval between Go evaluation and
-- confirmation, and prevents an older worker from confirming an invalid hold.
CREATE FUNCTION offer_confirmation_guard() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE r offer_redemptions; o offers; controls offer_controls; a offer_assignments;
BEGIN
 IF NEW.status<>'confirmed' OR OLD.status<>'held' THEN RETURN NEW; END IF;
 SELECT * INTO r FROM offer_redemptions WHERE booking_id=NEW.id FOR UPDATE;
 IF NOT FOUND THEN RETURN NEW; END IF;
 SELECT * INTO o FROM offers WHERE id=r.offer_id;
 SELECT * INTO controls FROM offer_controls WHERE singleton;
 IF r.state<>'reserved' OR o.status<>'active' OR o.version<>(r.snapshot->>'version')::bigint
 OR NOT controls.enabled OR (o.starts_at IS NOT NULL AND o.starts_at>clock_timestamp())
 OR (o.expires_at IS NOT NULL AND o.expires_at<=clock_timestamp())
 OR EXISTS(SELECT 1 FROM offer_template_settings t WHERE t.template_id=o.template_id AND NOT t.enabled)
 OR (o.definition->'discount'->>'type'='fixed' AND NOT controls.fixed_enabled)
 OR (o.definition->'discount'->>'type'='percentage' AND ((o.definition->'discount'->>'value')::bigint>controls.max_percentage
   OR EXISTS(SELECT 1 FROM jsonb_array_elements(COALESCE(o.definition->'discount'->'tiers','[]'::jsonb)) tier WHERE (tier->>'value')::bigint>controls.max_percentage)))
 OR r.contact_key IS NULL OR r.contact_key IS DISTINCT FROM (SELECT phone_key FROM shop_clients WHERE business_id=NEW.business_id AND id=NEW.client_id)
 OR NEW.price_rial<>r.gross_rial-r.discount_rial
 THEN RAISE EXCEPTION USING ERRCODE='P0OFR',MESSAGE='offer confirmation changed'; END IF;
 IF r.assignment_id IS NOT NULL THEN
  SELECT * INTO a FROM offer_assignments WHERE id=r.assignment_id;
  IF a.revoked_at IS NOT NULL OR a.available_at>clock_timestamp()
   OR (a.expires_at IS NOT NULL AND a.expires_at<=clock_timestamp())
   OR a.contact_key IS DISTINCT FROM r.contact_key
  THEN RAISE EXCEPTION USING ERRCODE='P0OFR',MESSAGE='offer entitlement changed'; END IF;
 END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER offer_confirmation_guard BEFORE UPDATE OF status ON appointments FOR EACH ROW EXECUTE FUNCTION offer_confirmation_guard();
