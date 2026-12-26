-- Staged dynamic admission and atomic evidence validation. The separate flag
-- defaults false, and existing subscription_controls are left unchanged.
-- Runtime roles/grants, product cutover and live gateway activation are separate.
CREATE TABLE subscription_dynamic_admission(singleton boolean PRIMARY KEY DEFAULT true CHECK(singleton), enabled boolean NOT NULL DEFAULT false);
INSERT INTO subscription_dynamic_admission VALUES(true,false);
ALTER TABLE subscription_dynamic_admission ENABLE ROW LEVEL SECURITY;
ALTER TABLE subscription_dynamic_admission FORCE ROW LEVEL SECURITY;
CREATE POLICY subscription_dynamic_admission_admin_read ON subscription_dynamic_admission FOR SELECT USING(admin_source_access(ARRAY['super_admin']));

-- Preserve 089's trigger name. Existing 044 guard still validates controls,
-- owner, exact six-field priced variant snapshot and payment binding independently.
CREATE OR REPLACE FUNCTION subscription_dynamic_admission_closed() RETURNS trigger LANGUAGE plpgsql SET search_path FROM CURRENT AS $$
DECLARE flag boolean; c subscription_controls; p subscription_policy_versions; owner_id bigint;
BEGIN
 IF NEW.catalogue_version<>'dynamic-pro-v1' THEN RETURN NEW; END IF;
 IF current_setting('transaction_isolation')<>'read committed' THEN RAISE EXCEPTION 'dynamic subscription requires read committed' USING ERRCODE='23514'; END IF;
 -- Same lock order as actual checkout and legacy capture; no external I/O.
 PERFORM pg_advisory_xact_lock(hashtextextended('shop:'||NEW.provider_id::text,0));
 PERFORM 1 FROM providers WHERE id=NEW.provider_id AND account_kind='business' FOR UPDATE;
 IF NOT FOUND THEN RAISE EXCEPTION 'dynamic subscription admission closed' USING ERRCODE='23514'; END IF;
 SELECT b.owner_id INTO owner_id FROM businesses b WHERE b.id=NEW.business_id FOR UPDATE;
 IF owner_id IS DISTINCT FROM NEW.provider_id THEN RAISE EXCEPTION 'dynamic subscription admission closed' USING ERRCODE='23514'; END IF;
 SELECT * INTO c FROM subscription_controls WHERE singleton FOR SHARE;
 SELECT enabled INTO flag FROM subscription_dynamic_admission WHERE singleton FOR SHARE;
 SELECT * INTO p FROM subscription_policy_versions WHERE id=c.policy_version;
 IF flag IS DISTINCT FROM true OR c.sales_enabled IS DISTINCT FROM true OR c.active_catalogue_version IS DISTINCT FROM 'dynamic-pro-v1'
 OR c.policy_version IS DISTINCT FROM NEW.policy_version OR p.id IS DISTINCT FROM 'pro-commerce-2026-12-03-v1'
 OR NOT ((p.approved_gates->>'month_activation')::boolean AND (p.approved_gates->>'refund')::boolean AND (p.approved_gates->>'commission')::boolean AND (p.approved_gates->>'visual_release')::boolean)
 THEN RAISE EXCEPTION 'dynamic subscription admission closed' USING ERRCODE='23514'; END IF;
 IF EXISTS(SELECT 1 FROM subscription_orders WHERE provider_id=NEW.provider_id AND state IN ('awaiting_payment','review')) THEN
  RAISE EXCEPTION 'subscription unresolved order exists' USING ERRCODE='23514';
 END IF;
 RETURN NEW;
END $$;
CREATE UNIQUE INDEX subscription_dynamic_one_unresolved_order ON subscription_orders(provider_id) WHERE catalogue_version='dynamic-pro-v1' AND state IN ('awaiting_payment','review');

-- Publish/terminate and checkout serialize on the same logical offer row.
-- Draft data remain private and do not alter active publication.
CREATE FUNCTION subscription_commercial_publication_lock() RETURNS trigger LANGUAGE plpgsql SET search_path FROM CURRENT AS $$
BEGIN
 PERFORM 1 FROM subscription_commercial_offers WHERE id=NEW.offer_id FOR UPDATE;
 IF NOT FOUND THEN RAISE EXCEPTION 'commercial offer unavailable' USING ERRCODE='23514'; END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER subscription_commercial_publication_lock BEFORE INSERT ON subscription_commercial_publications FOR EACH ROW EXECUTE FUNCTION subscription_commercial_publication_lock();
CREATE TRIGGER subscription_promotion_publication_lock BEFORE INSERT OR UPDATE ON subscription_commercial_promotion_publications FOR EACH ROW EXECUTE FUNCTION subscription_commercial_publication_lock();

-- Commercial evidence is admitted at the same instant/lock boundary as the
-- order. The 089 composite FKs prove immutable variant, base, price and policy.
CREATE FUNCTION subscription_dynamic_commercial_order_guard() RETURNS trigger LANGUAGE plpgsql SET search_path FROM CURRENT AS $$
DECLARE o subscription_orders; l subscription_commercial_offers; b subscription_commercial_revisions;
 p subscription_commercial_promotion_publications; pr subscription_commercial_promotion_revisions;
 at_time timestamptz; existing boolean; used bigint; own_used bigint; eligible boolean:=false;
BEGIN
 IF current_setting('transaction_isolation')<>'read committed' THEN RAISE EXCEPTION 'dynamic subscription requires read committed' USING ERRCODE='23514'; END IF;
 SELECT * INTO o FROM subscription_orders WHERE id=NEW.order_id;
 IF o.id IS NULL OR o.catalogue_version<>'dynamic-pro-v1' OR o.state<>'awaiting_payment' OR o.payment_id IS NOT NULL THEN
  RAISE EXCEPTION 'commercial evidence admission invalid' USING ERRCODE='23514'; END IF;
 SELECT * INTO l FROM subscription_commercial_offers WHERE id=NEW.offer_id FOR UPDATE;
 at_time:=clock_timestamp();
 SELECT * INTO b FROM subscription_commercial_revisions WHERE offer_id=l.id AND revision=l.current_revision;
 IF l.id IS NULL OR l.plan<>'pro' OR l.state<>'active' OR b.offer_id IS NULL OR b.revision<>NEW.offer_revision
 OR b.starts_at>at_time OR (b.ends_at IS NOT NULL AND at_time>=b.ends_at) THEN
  RAISE EXCEPTION 'commercial offer stale' USING ERRCODE='23514'; END IF;
 SELECT * INTO p FROM subscription_commercial_promotion_publications WHERE offer_id=l.id AND offer_revision=l.current_revision AND state='published' AND starts_at<=at_time AND at_time<ends_at;
 IF p.promotion_id IS NOT NULL THEN
  SELECT * INTO pr FROM subscription_commercial_promotion_revisions WHERE promotion_id=p.promotion_id AND revision=p.revision;
  SELECT EXISTS(SELECT 1 FROM subscription_orders so JOIN subscription_captures c ON c.order_id=so.id AND c.payment_id=so.payment_id AND c.captured_rial=so.price_rial
   JOIN money_payments mp ON mp.id=so.payment_id AND mp.actor_id=so.provider_id AND mp.realm='provider' AND mp.purpose='subscription' AND mp.amount=c.captured_rial AND mp.external_id=c.source_reference
   WHERE so.provider_id=o.provider_id AND so.state='paid' AND mp.state='paid') INTO existing;
  SELECT count(*),count(*) FILTER(WHERE r.provider_id=o.provider_id) INTO used,own_used FROM subscription_promotion_reservations r WHERE r.promotion_id=p.promotion_id
   AND NOT EXISTS(SELECT 1 FROM subscription_orders so JOIN money_payments mp ON mp.id=so.payment_id AND mp.realm='provider' AND mp.actor_id=so.provider_id AND mp.purpose='subscription' AND mp.amount=so.price_rial
   WHERE so.id=r.order_id AND so.provider_id=r.provider_id AND so.state='failed' AND mp.state='failed' AND mp.error_code='gateway.failed' AND NOT EXISTS(SELECT 1 FROM subscription_captures c WHERE c.order_id=so.id));
  eligible:=pr.promotion_id IS NOT NULL AND (pr.eligibility='all' OR (pr.eligibility='new' AND NOT existing) OR (pr.eligibility='existing' AND existing))
   AND (pr.total_limit IS NULL OR used<pr.total_limit) AND (pr.per_account_limit IS NULL OR own_used<pr.per_account_limit);
 END IF;
 IF (eligible AND (NEW.promotion_id IS DISTINCT FROM p.promotion_id OR NEW.promotion_revision IS DISTINCT FROM p.revision OR NEW.variant_id IS DISTINCT FROM p.variant_id OR NEW.payable_rial IS DISTINCT FROM p.payable_rial))
 OR (NOT eligible AND NEW.promotion_id IS NOT NULL) THEN RAISE EXCEPTION 'commercial price stale' USING ERRCODE='23514'; END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER subscription_dynamic_commercial_order_guard BEFORE INSERT ON subscription_commercial_orders FOR EACH ROW EXECUTE FUNCTION subscription_dynamic_commercial_order_guard();

-- Recheck the capacity at reservation INSERT as well: a transaction cannot
-- validate two links and reserve both against one remaining redemption.
CREATE FUNCTION subscription_dynamic_reservation_guard() RETURNS trigger LANGUAGE plpgsql SET search_path FROM CURRENT AS $$
DECLARE o subscription_orders; x subscription_commercial_orders; l subscription_commercial_offers;
 p subscription_commercial_promotion_publications; pr subscription_commercial_promotion_revisions;
 at_time timestamptz; used bigint; own_used bigint;
BEGIN
 IF current_setting('transaction_isolation')<>'read committed' THEN RAISE EXCEPTION 'dynamic subscription requires read committed' USING ERRCODE='23514'; END IF;
 SELECT * INTO o FROM subscription_orders WHERE id=NEW.order_id;
 SELECT * INTO x FROM subscription_commercial_orders WHERE order_id=NEW.order_id;
 IF o.id IS NULL OR x.order_id IS NULL OR o.state<>'awaiting_payment' OR o.payment_id IS NOT NULL OR o.provider_id IS DISTINCT FROM NEW.provider_id
 OR x.promotion_id IS DISTINCT FROM NEW.promotion_id OR x.promotion_revision IS DISTINCT FROM NEW.promotion_revision THEN
 RAISE EXCEPTION 'promotion reservation invalid' USING ERRCODE='23514'; END IF;
 SELECT * INTO l FROM subscription_commercial_offers WHERE id=x.offer_id FOR UPDATE;
 at_time:=clock_timestamp();
 SELECT * INTO p FROM subscription_commercial_promotion_publications WHERE promotion_id=NEW.promotion_id AND revision=NEW.promotion_revision;
 SELECT * INTO pr FROM subscription_commercial_promotion_revisions WHERE promotion_id=NEW.promotion_id AND revision=NEW.promotion_revision;
 IF l.id IS NULL OR l.state<>'active' OR l.current_revision IS DISTINCT FROM x.offer_revision OR p.state IS DISTINCT FROM 'published'
 OR p.starts_at>at_time OR at_time>=p.ends_at OR pr.promotion_id IS NULL THEN RAISE EXCEPTION 'promotion reservation stale' USING ERRCODE='23514'; END IF;
 SELECT count(*),count(*) FILTER(WHERE r.provider_id=NEW.provider_id) INTO used,own_used FROM subscription_promotion_reservations r WHERE r.promotion_id=NEW.promotion_id
 AND NOT EXISTS(SELECT 1 FROM subscription_orders so JOIN money_payments mp ON mp.id=so.payment_id AND mp.realm='provider' AND mp.actor_id=so.provider_id AND mp.purpose='subscription' AND mp.amount=so.price_rial
 WHERE so.id=r.order_id AND so.provider_id=r.provider_id AND so.state='failed' AND mp.state='failed' AND mp.error_code='gateway.failed' AND NOT EXISTS(SELECT 1 FROM subscription_captures c WHERE c.order_id=so.id));
 IF (pr.total_limit IS NOT NULL AND used>=pr.total_limit) OR (pr.per_account_limit IS NOT NULL AND own_used>=pr.per_account_limit) THEN
 RAISE EXCEPTION 'promotion capacity exhausted' USING ERRCODE='23514'; END IF;
 NEW.reserved_at:=at_time; RETURN NEW;
END $$;
CREATE TRIGGER subscription_dynamic_reservation_guard BEFORE INSERT ON subscription_promotion_reservations FOR EACH ROW EXECUTE FUNCTION subscription_dynamic_reservation_guard();

DO $$
DECLARE installation_schema text:=current_schema(); guard text;
BEGIN
 FOREACH guard IN ARRAY ARRAY['subscription_dynamic_admission_closed','subscription_commercial_publication_lock','subscription_dynamic_commercial_order_guard','subscription_dynamic_reservation_guard'] LOOP
  EXECUTE format('ALTER FUNCTION %I.%I() SET search_path TO pg_catalog,%I,pg_temp',installation_schema,guard,installation_schema);
 END LOOP;
END $$;

-- A new dynamic order must commit with its exact newly-created payment. The
-- existing 044 binding trigger verifies ownership and amount; this deferred
-- final-state check also prevents an orphaned order/reservation at commit.
CREATE FUNCTION subscription_dynamic_payment_required() RETURNS trigger LANGUAGE plpgsql SET search_path FROM CURRENT AS $$
BEGIN
 IF NEW.catalogue_version='dynamic-pro-v1' AND NOT EXISTS(
 SELECT 1 FROM subscription_orders o JOIN money_payments p ON p.id=o.payment_id
 WHERE o.id=NEW.id AND o.state='awaiting_payment' AND p.state='created'
 AND p.realm='provider' AND p.actor_id=o.provider_id AND p.purpose='subscription'
 AND p.amount=o.price_rial AND p.booking_id IS NULL AND p.quantity=0)
 THEN RAISE EXCEPTION 'dynamic order payment evidence missing' USING ERRCODE='23514'; END IF;
 RETURN NULL;
END $$;
CREATE CONSTRAINT TRIGGER subscription_dynamic_payment_evidence AFTER INSERT ON subscription_orders DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION subscription_dynamic_payment_required();
DO $$ DECLARE installation_schema text := current_schema(); BEGIN
 EXECUTE format('ALTER FUNCTION %I.subscription_dynamic_payment_required() SET search_path TO pg_catalog,%I,pg_temp',installation_schema,installation_schema);
END $$;
