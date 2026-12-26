-- Narrow explicit read projections for existing admission guards. No new role, grants, RLS policy, trigger bypass, financial behavior, or activation.
-- Retain all checks, locks, timestamps, exception codes, and constraint triggers unchanged.

CREATE OR REPLACE FUNCTION subscription_guard_order() RETURNS trigger LANGUAGE plpgsql SET search_path FROM CURRENT AS $$
DECLARE offer record; policy record; controls record;
        owner_id bigint; expected jsonb; payment record; key_count integer; admitted_at timestamptz;
BEGIN
 IF TG_OP='DELETE' THEN RAISE EXCEPTION 'subscription order is immutable' USING ERRCODE='23514'; END IF;
 -- Shared order: business row, order row, payment/capture, journal accounts.
 SELECT b.owner_id INTO owner_id FROM businesses b WHERE b.id=NEW.business_id FOR UPDATE;
 IF owner_id IS NULL OR owner_id<>NEW.provider_id THEN RAISE EXCEPTION 'subscription owner mismatch' USING ERRCODE='23514'; END IF;
 IF TG_OP='INSERT' THEN
  SELECT active_catalogue_version,policy_version,sales_enabled,singleton INTO controls FROM subscription_controls WHERE singleton;
  SELECT approved_gates,campaign_cohort_key,campaign_ends_at,campaign_id,campaign_starts_at,id INTO policy FROM subscription_policy_versions WHERE id=NEW.policy_version;
  SELECT catalogue_version,offer_id,paid_months,plan,potential_first_purchase_bonus_months,price_rial INTO offer FROM subscription_offers WHERE catalogue_version=NEW.catalogue_version AND offer_id=NEW.offer_id;
  IF controls.singleton IS NULL OR NOT controls.sales_enabled OR controls.policy_version IS DISTINCT FROM NEW.policy_version
    OR controls.active_catalogue_version IS DISTINCT FROM NEW.catalogue_version OR policy.id IS NULL
    OR NOT (policy.approved_gates->>'month_activation')::boolean OR NOT (policy.approved_gates->>'refund')::boolean
    THEN RAISE EXCEPTION 'subscription admission disabled' USING ERRCODE='23514'; END IF;
  expected:=jsonb_build_object('id',offer.offer_id,'catalogue_version',offer.catalogue_version,'plan',offer.plan,
    'paid_months',offer.paid_months,'price_rial',offer.price_rial::text,
    'potential_first_purchase_bonus_months',offer.potential_first_purchase_bonus_months);
  IF offer.offer_id IS NULL OR NEW.offer_snapshot IS DISTINCT FROM expected OR NEW.price_rial<>offer.price_rial
    OR NEW.state<>'awaiting_payment' OR NEW.payment_id IS NOT NULL OR NEW.version<>1
    THEN RAISE EXCEPTION 'invalid subscription order snapshot' USING ERRCODE='23514'; END IF;
  NEW.first_sale_candidate:=NOT EXISTS(SELECT 1 FROM subscription_first_sales WHERE business_id=NEW.business_id);
  IF NEW.granted_bonus_months=0 THEN
   IF NEW.campaign_snapshot<>'{}'::jsonb THEN RAISE EXCEPTION 'undisclosed subscription campaign' USING ERRCODE='23514'; END IF;
  ELSE
   admitted_at:=clock_timestamp();
   SELECT count(*) INTO key_count FROM jsonb_object_keys(NEW.campaign_snapshot);
   IF NOT NEW.first_sale_candidate OR NOT (policy.approved_gates->>'campaign')::boolean
      OR admitted_at<policy.campaign_starts_at OR admitted_at>=policy.campaign_ends_at
      OR NEW.granted_bonus_months<>offer.potential_first_purchase_bonus_months OR key_count<>6
      OR EXISTS(SELECT 1 FROM jsonb_each(NEW.campaign_snapshot) item WHERE jsonb_typeof(item.value)<>'string')
      OR NEW.campaign_snapshot->>'id' IS DISTINCT FROM policy.campaign_id
      OR NEW.campaign_snapshot->>'terms_version' IS DISTINCT FROM policy.id
      OR NEW.campaign_snapshot->>'cohort' IS DISTINCT FROM policy.campaign_cohort_key
      OR (NEW.campaign_snapshot->>'starts_at')::timestamptz IS DISTINCT FROM policy.campaign_starts_at
      OR (NEW.campaign_snapshot->>'ends_at')::timestamptz IS DISTINCT FROM policy.campaign_ends_at
      OR (NEW.campaign_snapshot->>'quoted_at')::timestamptz IS NULL
      OR NOT isfinite((NEW.campaign_snapshot->>'quoted_at')::timestamptz)
      OR (NEW.campaign_snapshot->>'quoted_at')::timestamptz>admitted_at
      OR (NEW.campaign_snapshot->>'quoted_at')::timestamptz<policy.campaign_starts_at
      OR (NEW.campaign_snapshot->>'quoted_at')::timestamptz>=policy.campaign_ends_at
      THEN RAISE EXCEPTION 'invalid subscription campaign snapshot' USING ERRCODE='23514'; END IF;
  END IF;
  NEW.created_at:=clock_timestamp(); NEW.updated_at:=NEW.created_at;
 ELSE
  IF (NEW.id,NEW.business_id,NEW.provider_id,NEW.catalogue_version,NEW.offer_id,NEW.offer_snapshot,NEW.price_rial,
      NEW.granted_bonus_months,NEW.campaign_snapshot,NEW.policy_version,NEW.first_sale_candidate,NEW.created_at)
     IS DISTINCT FROM
     (OLD.id,OLD.business_id,OLD.provider_id,OLD.catalogue_version,OLD.offer_id,OLD.offer_snapshot,OLD.price_rial,
      OLD.granted_bonus_months,OLD.campaign_snapshot,OLD.policy_version,OLD.first_sale_candidate,OLD.created_at)
     THEN RAISE EXCEPTION 'subscription order source is immutable' USING ERRCODE='23514'; END IF;
  IF OLD.state IN ('paid','failed') AND NEW.state<>OLD.state
    OR OLD.state='review' AND NEW.state='awaiting_payment'
    THEN RAISE EXCEPTION 'invalid subscription order transition' USING ERRCODE='23514'; END IF;
  IF OLD.payment_id IS NOT NULL AND NEW.payment_id IS DISTINCT FROM OLD.payment_id
    THEN RAISE EXCEPTION 'subscription payment binding is immutable' USING ERRCODE='23514'; END IF;
  IF NEW.payment_id IS DISTINCT FROM OLD.payment_id THEN
   IF OLD.state<>'awaiting_payment' THEN RAISE EXCEPTION 'subscription payment admission is closed' USING ERRCODE='23514'; END IF;
   SELECT actor_id,amount,booking_id,id,purpose,realm INTO payment FROM money_payments WHERE id=NEW.payment_id;
   -- The legacy purpose CHECK intentionally makes this binding unavailable
   -- until a later compatible capture/accounting implementation is installed.
   IF payment.id IS NULL OR payment.realm<>'provider' OR payment.actor_id<>NEW.provider_id
      OR payment.purpose<>'subscription' OR payment.amount<>NEW.price_rial OR payment.booking_id IS NOT NULL
      THEN RAISE EXCEPTION 'unsupported subscription payment binding' USING ERRCODE='23514'; END IF;
  END IF;
  NEW.version:=OLD.version+1; NEW.updated_at:=clock_timestamp();
 END IF;
 RETURN NEW;
END $$;

CREATE OR REPLACE FUNCTION subscription_dynamic_admission_closed() RETURNS trigger LANGUAGE plpgsql SET search_path FROM CURRENT AS $$
DECLARE flag boolean; c record; p record; owner_id bigint;
BEGIN
 IF NEW.catalogue_version<>'dynamic-pro-v1' THEN RETURN NEW; END IF;
 IF current_setting('transaction_isolation')<>'read committed' THEN RAISE EXCEPTION 'dynamic subscription requires read committed' USING ERRCODE='23514'; END IF;
 -- Same lock order as actual checkout and legacy capture; no external I/O.
 PERFORM pg_advisory_xact_lock(hashtextextended('shop:'||NEW.provider_id::text,0));
 PERFORM 1 FROM providers WHERE id=NEW.provider_id AND account_kind='business' FOR UPDATE;
 IF NOT FOUND THEN RAISE EXCEPTION 'dynamic subscription admission closed' USING ERRCODE='23514'; END IF;
 SELECT b.owner_id INTO owner_id FROM businesses b WHERE b.id=NEW.business_id FOR UPDATE;
 IF owner_id IS DISTINCT FROM NEW.provider_id THEN RAISE EXCEPTION 'dynamic subscription admission closed' USING ERRCODE='23514'; END IF;
 SELECT active_catalogue_version,policy_version,sales_enabled INTO c FROM subscription_controls WHERE singleton FOR SHARE;
 SELECT enabled INTO flag FROM subscription_dynamic_admission WHERE singleton FOR SHARE;
 SELECT approved_gates,id INTO p FROM subscription_policy_versions WHERE id=c.policy_version;
 IF flag IS DISTINCT FROM true OR c.sales_enabled IS DISTINCT FROM true OR c.active_catalogue_version IS DISTINCT FROM 'dynamic-pro-v1'
 OR c.policy_version IS DISTINCT FROM NEW.policy_version OR p.id IS DISTINCT FROM 'pro-commerce-2026-12-03-v1'
 OR NOT ((p.approved_gates->>'month_activation')::boolean AND (p.approved_gates->>'refund')::boolean AND (p.approved_gates->>'commission')::boolean AND (p.approved_gates->>'visual_release')::boolean)
 THEN RAISE EXCEPTION 'dynamic subscription admission closed' USING ERRCODE='23514'; END IF;
 IF EXISTS(SELECT 1 FROM subscription_orders WHERE provider_id=NEW.provider_id AND state IN ('awaiting_payment','review')) THEN
  RAISE EXCEPTION 'subscription unresolved order exists' USING ERRCODE='23514';
 END IF;
 RETURN NEW;
END $$;

CREATE OR REPLACE FUNCTION subscription_dynamic_commercial_order_guard() RETURNS trigger LANGUAGE plpgsql SET search_path FROM CURRENT AS $$
DECLARE o record; l record; b record;
 p record; pr record;
 at_time timestamptz; existing boolean; used bigint; own_used bigint; eligible boolean:=false;
BEGIN
 IF current_setting('transaction_isolation')<>'read committed' THEN RAISE EXCEPTION 'dynamic subscription requires read committed' USING ERRCODE='23514'; END IF;
 SELECT catalogue_version,id,payment_id,provider_id,state INTO o FROM subscription_orders WHERE id=NEW.order_id;
 IF o.id IS NULL OR o.catalogue_version<>'dynamic-pro-v1' OR o.state<>'awaiting_payment' OR o.payment_id IS NOT NULL THEN
  RAISE EXCEPTION 'commercial evidence admission invalid' USING ERRCODE='23514'; END IF;
 SELECT current_revision,id,plan,scheduled_revision,scheduled_starts_at,state INTO l FROM subscription_commercial_offers WHERE id=NEW.offer_id FOR UPDATE;
 at_time:=clock_timestamp();
 SELECT ends_at,offer_id,revision,starts_at INTO b FROM subscription_commercial_revisions WHERE offer_id=l.id AND revision=(CASE WHEN l.scheduled_starts_at<=at_time THEN l.scheduled_revision ELSE l.current_revision END);
 IF l.id IS NULL OR l.plan<>'pro' OR l.state<>'active' OR b.offer_id IS NULL OR b.revision<>NEW.offer_revision
 OR b.starts_at>at_time OR (b.ends_at IS NOT NULL AND at_time>=b.ends_at) THEN
  RAISE EXCEPTION 'commercial offer stale' USING ERRCODE='23514'; END IF;
 SELECT payable_rial,promotion_id,revision,variant_id INTO p FROM subscription_commercial_promotion_publications WHERE offer_id=l.id AND offer_revision=(CASE WHEN l.scheduled_starts_at<=at_time THEN l.scheduled_revision ELSE l.current_revision END) AND state='published' AND starts_at<=at_time AND at_time<ends_at;
 IF p.promotion_id IS NOT NULL THEN
  SELECT eligibility,per_account_limit,promotion_id,total_limit INTO pr FROM subscription_commercial_promotion_revisions WHERE promotion_id=p.promotion_id AND revision=p.revision;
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

CREATE OR REPLACE FUNCTION subscription_dynamic_reservation_guard() RETURNS trigger LANGUAGE plpgsql SET search_path FROM CURRENT AS $$
DECLARE o record; x record; l record;
 p record; pr record;
 at_time timestamptz; used bigint; own_used bigint;
BEGIN
 IF current_setting('transaction_isolation')<>'read committed' THEN RAISE EXCEPTION 'dynamic subscription requires read committed' USING ERRCODE='23514'; END IF;
 SELECT id,payment_id,provider_id,state INTO o FROM subscription_orders WHERE id=NEW.order_id;
 SELECT offer_id,offer_revision,order_id,promotion_id,promotion_revision INTO x FROM subscription_commercial_orders WHERE order_id=NEW.order_id;
 IF o.id IS NULL OR x.order_id IS NULL OR o.state<>'awaiting_payment' OR o.payment_id IS NOT NULL OR o.provider_id IS DISTINCT FROM NEW.provider_id
 OR x.promotion_id IS DISTINCT FROM NEW.promotion_id OR x.promotion_revision IS DISTINCT FROM NEW.promotion_revision THEN
 RAISE EXCEPTION 'promotion reservation invalid' USING ERRCODE='23514'; END IF;
 SELECT current_revision,id,scheduled_revision,scheduled_starts_at,state INTO l FROM subscription_commercial_offers WHERE id=x.offer_id FOR UPDATE;
 at_time:=clock_timestamp();
 SELECT ends_at,starts_at,state INTO p FROM subscription_commercial_promotion_publications WHERE promotion_id=NEW.promotion_id AND revision=NEW.promotion_revision;
 SELECT per_account_limit,promotion_id,total_limit INTO pr FROM subscription_commercial_promotion_revisions WHERE promotion_id=NEW.promotion_id AND revision=NEW.promotion_revision;
 IF l.id IS NULL OR l.state<>'active' OR (CASE WHEN l.scheduled_starts_at<=at_time THEN l.scheduled_revision ELSE l.current_revision END) IS DISTINCT FROM x.offer_revision OR p.state IS DISTINCT FROM 'published'
 OR p.starts_at>at_time OR at_time>=p.ends_at OR pr.promotion_id IS NULL THEN RAISE EXCEPTION 'promotion reservation stale' USING ERRCODE='23514'; END IF;
 SELECT count(*),count(*) FILTER(WHERE r.provider_id=NEW.provider_id) INTO used,own_used FROM subscription_promotion_reservations r WHERE r.promotion_id=NEW.promotion_id
 AND NOT EXISTS(SELECT 1 FROM subscription_orders so JOIN money_payments mp ON mp.id=so.payment_id AND mp.realm='provider' AND mp.actor_id=so.provider_id AND mp.purpose='subscription' AND mp.amount=so.price_rial
 WHERE so.id=r.order_id AND so.provider_id=r.provider_id AND so.state='failed' AND mp.state='failed' AND mp.error_code='gateway.failed' AND NOT EXISTS(SELECT 1 FROM subscription_captures c WHERE c.order_id=so.id));
 IF (pr.total_limit IS NOT NULL AND used>=pr.total_limit) OR (pr.per_account_limit IS NOT NULL AND own_used>=pr.per_account_limit) THEN
 RAISE EXCEPTION 'promotion capacity exhausted' USING ERRCODE='23514'; END IF;
 NEW.reserved_at:=at_time; RETURN NEW;
END $$;

DO $$ DECLARE installation_schema text:=current_schema();guard text;
BEGIN
 FOREACH guard IN ARRAY ARRAY['subscription_guard_order','subscription_dynamic_admission_closed','subscription_dynamic_commercial_order_guard','subscription_dynamic_reservation_guard']
 LOOP EXECUTE format('ALTER FUNCTION %I.%I() SET search_path TO pg_catalog,%I,pg_temp',installation_schema,guard,installation_schema); END LOOP;
END $$;
