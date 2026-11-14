-- Nonpayable subscription evidence foundation. No approved policy, grant,
-- payment purpose, runtime role, or runtime privilege is created by this file.
CREATE TABLE subscription_catalogue_versions (
 id text PRIMARY KEY,
 created_at timestamptz NOT NULL DEFAULT clock_timestamp() CHECK(isfinite(created_at))
);
CREATE TABLE subscription_offers (
 catalogue_version text NOT NULL REFERENCES subscription_catalogue_versions(id),
 offer_id text NOT NULL,
 plan text NOT NULL CHECK(plan='basic'),
 paid_months integer NOT NULL CHECK(paid_months IN (1,3,6,12)),
 price_rial bigint NOT NULL CHECK(price_rial>0 AND price_rial%10=0),
 potential_first_purchase_bonus_months integer NOT NULL CHECK(potential_first_purchase_bonus_months=paid_months),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp() CHECK(isfinite(created_at)),
 PRIMARY KEY(catalogue_version,offer_id)
);

CREATE FUNCTION subscription_valid_gates(gates jsonb) RETURNS boolean LANGUAGE plpgsql IMMUTABLE AS $$
DECLARE item record; count_fields integer:=0;
BEGIN
 IF jsonb_typeof(gates) IS DISTINCT FROM 'object' THEN RETURN false; END IF;
 FOR item IN SELECT key,value FROM jsonb_each(gates) LOOP
  IF item.key NOT IN ('month_activation','campaign','refund','commission','transition','negotiated','attachments','visual_release')
     OR jsonb_typeof(item.value) IS DISTINCT FROM 'boolean' THEN RETURN false; END IF;
  count_fields:=count_fields+1;
 END LOOP;
 RETURN count_fields=8;
END $$;
CREATE TABLE subscription_policy_versions (
 id text PRIMARY KEY,
 approved_gates jsonb NOT NULL CHECK(subscription_valid_gates(approved_gates)),
 campaign_id text,
 campaign_starts_at timestamptz CHECK(campaign_starts_at IS NULL OR isfinite(campaign_starts_at)),
 campaign_ends_at timestamptz CHECK(campaign_ends_at IS NULL OR isfinite(campaign_ends_at)),
 campaign_cohort_key text,
 commission_basis_points integer NOT NULL DEFAULT 9000 CHECK(commission_basis_points=9000),
 recorded_by text NOT NULL CHECK(length(btrim(recorded_by))>0),
 recorded_at timestamptz NOT NULL DEFAULT clock_timestamp() CHECK(isfinite(recorded_at)),
 CHECK((campaign_starts_at IS NULL AND campaign_ends_at IS NULL AND campaign_id IS NULL AND campaign_cohort_key IS NULL)
    OR (campaign_starts_at IS NOT NULL AND campaign_ends_at IS NOT NULL AND campaign_id IS NOT NULL AND campaign_cohort_key IS NOT NULL AND campaign_ends_at>campaign_starts_at
        AND length(btrim(campaign_id))>0 AND length(btrim(campaign_cohort_key))>0)),
 CHECK(NOT (approved_gates->>'campaign')::boolean OR
       (campaign_starts_at IS NOT NULL AND campaign_ends_at IS NOT NULL AND campaign_id IS NOT NULL AND campaign_cohort_key IS NOT NULL))
);
CREATE TABLE subscription_controls (
 singleton boolean PRIMARY KEY DEFAULT true CHECK(singleton),
 version bigint NOT NULL DEFAULT 1 CHECK(version>0),
 sales_enabled boolean NOT NULL DEFAULT false,
 active_catalogue_version text NOT NULL REFERENCES subscription_catalogue_versions(id),
 policy_version text REFERENCES subscription_policy_versions(id),
 updated_at timestamptz NOT NULL DEFAULT clock_timestamp() CHECK(isfinite(updated_at))
);
CREATE TABLE subscription_orders (
 id text PRIMARY KEY,
 business_id text NOT NULL REFERENCES businesses(id),
 provider_id bigint NOT NULL REFERENCES providers(id),
 catalogue_version text NOT NULL,
 offer_id text NOT NULL,
 offer_snapshot jsonb NOT NULL CHECK(jsonb_typeof(offer_snapshot)='object'),
 price_rial bigint NOT NULL CHECK(price_rial>0 AND price_rial%10=0),
 granted_bonus_months integer NOT NULL DEFAULT 0 CHECK(granted_bonus_months>=0),
 campaign_snapshot jsonb NOT NULL DEFAULT '{}' CHECK(jsonb_typeof(campaign_snapshot)='object'),
 policy_version text NOT NULL REFERENCES subscription_policy_versions(id),
 first_sale_candidate boolean NOT NULL DEFAULT false,
 payment_id text UNIQUE REFERENCES money_payments(id),
 state text NOT NULL DEFAULT 'awaiting_payment' CHECK(state IN ('awaiting_payment','review','paid','failed')),
 version bigint NOT NULL DEFAULT 1 CHECK(version>0),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp() CHECK(isfinite(created_at)),
 updated_at timestamptz NOT NULL DEFAULT clock_timestamp() CHECK(isfinite(updated_at)),
 FOREIGN KEY(catalogue_version,offer_id) REFERENCES subscription_offers(catalogue_version,offer_id),
 UNIQUE(id,business_id), UNIQUE(id,payment_id)
);
CREATE UNIQUE INDEX subscription_one_unresolved_first_order ON subscription_orders(business_id)
 WHERE first_sale_candidate AND state IN ('awaiting_payment','review');
CREATE INDEX subscription_orders_owner ON subscription_orders(provider_id,created_at DESC,id);
CREATE TABLE subscription_captures (
 order_id text PRIMARY KEY,
 payment_id text NOT NULL UNIQUE,
 source_reference text NOT NULL UNIQUE CHECK(length(btrim(source_reference))>0),
 captured_rial bigint NOT NULL CHECK(captured_rial>0 AND captured_rial%10=0),
 paid_at timestamptz NOT NULL CHECK(isfinite(paid_at)),
 recorded_at timestamptz NOT NULL DEFAULT clock_timestamp() CHECK(isfinite(recorded_at)),
 FOREIGN KEY(order_id,payment_id) REFERENCES subscription_orders(id,payment_id)
);
CREATE TABLE subscription_first_sales (
 business_id text PRIMARY KEY REFERENCES businesses(id),
 order_id text NOT NULL UNIQUE REFERENCES subscription_captures(order_id),
 claimed_at timestamptz NOT NULL DEFAULT clock_timestamp() CHECK(isfinite(claimed_at)),
 FOREIGN KEY(order_id,business_id) REFERENCES subscription_orders(id,business_id)
);
CREATE TABLE subscription_grants (
 id text PRIMARY KEY,
 business_id text NOT NULL REFERENCES businesses(id),
 source_order_id text REFERENCES subscription_captures(order_id),
 source_kind text NOT NULL CHECK(source_kind IN ('paid','campaign_bonus','transition','manual')),
 source_reference text NOT NULL UNIQUE CHECK(length(btrim(source_reference))>0),
 months integer,
 reason text NOT NULL DEFAULT '',
 recorded_by text NOT NULL CHECK(length(btrim(recorded_by))>0),
 policy_version text NOT NULL REFERENCES subscription_policy_versions(id),
 state text NOT NULL CHECK(state IN ('pending_policy','active','revoked')),
 starts_at timestamptz CHECK(starts_at IS NULL OR isfinite(starts_at)),
 ends_at timestamptz CHECK(ends_at IS NULL OR isfinite(ends_at)),
 anchor_at timestamptz CHECK(anchor_at IS NULL OR isfinite(anchor_at)),
 reversal_reference text UNIQUE,
 reversal_reason text,
 version bigint NOT NULL DEFAULT 1 CHECK(version>0),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp() CHECK(isfinite(created_at)),
 FOREIGN KEY(source_order_id,business_id) REFERENCES subscription_orders(id,business_id),
 UNIQUE(source_order_id,source_kind),
 CHECK((source_kind IN ('paid','campaign_bonus') AND source_order_id IS NOT NULL AND months IS NOT NULL AND months>0)
    OR (source_kind IN ('transition','manual') AND source_order_id IS NULL AND months IS NULL AND length(btrim(reason))>0)),
 CHECK((starts_at IS NULL AND ends_at IS NULL AND anchor_at IS NULL AND state IN ('pending_policy','revoked'))
    OR (starts_at IS NOT NULL AND ends_at IS NOT NULL AND anchor_at IS NOT NULL
        AND ends_at>starts_at AND anchor_at<=starts_at AND state IN ('active','revoked'))),
 CHECK((state='revoked' AND reversal_reference IS NOT NULL AND reversal_reason IS NOT NULL AND length(btrim(reversal_reference))>0 AND length(btrim(reversal_reason))>0)
    OR (state<>'revoked' AND reversal_reference IS NULL AND reversal_reason IS NULL))
);
CREATE INDEX subscription_grants_effective ON subscription_grants(business_id,ends_at) WHERE state='active';

CREATE TRIGGER subscription_catalogue_immutable BEFORE UPDATE OR DELETE ON subscription_catalogue_versions FOR EACH ROW EXECUTE FUNCTION prevent_audit_mutation();
CREATE TRIGGER subscription_offers_immutable BEFORE UPDATE OR DELETE ON subscription_offers FOR EACH ROW EXECUTE FUNCTION prevent_audit_mutation();
CREATE TRIGGER subscription_policies_immutable BEFORE UPDATE OR DELETE ON subscription_policy_versions FOR EACH ROW EXECUTE FUNCTION prevent_audit_mutation();
CREATE TRIGGER subscription_captures_immutable BEFORE UPDATE OR DELETE ON subscription_captures FOR EACH ROW EXECUTE FUNCTION prevent_audit_mutation();
CREATE TRIGGER subscription_first_sales_immutable BEFORE UPDATE OR DELETE ON subscription_first_sales FOR EACH ROW EXECUTE FUNCTION prevent_audit_mutation();

CREATE FUNCTION subscription_guard_controls() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF TG_OP='DELETE' THEN RAISE EXCEPTION 'subscription controls cannot be deleted' USING ERRCODE='23514'; END IF;
 NEW.version:=OLD.version+1; NEW.updated_at:=clock_timestamp();
 RETURN NEW;
END $$;
CREATE TRIGGER subscription_controls_guard BEFORE UPDATE OR DELETE ON subscription_controls FOR EACH ROW EXECUTE FUNCTION subscription_guard_controls();

CREATE FUNCTION subscription_guard_order() RETURNS trigger LANGUAGE plpgsql SET search_path FROM CURRENT AS $$
DECLARE offer subscription_offers; policy subscription_policy_versions; controls subscription_controls;
        owner_id bigint; expected jsonb; payment money_payments; key_count integer; admitted_at timestamptz;
BEGIN
 IF TG_OP='DELETE' THEN RAISE EXCEPTION 'subscription order is immutable' USING ERRCODE='23514'; END IF;
 -- Shared order: business row, order row, payment/capture, journal accounts.
 SELECT b.owner_id INTO owner_id FROM businesses b WHERE b.id=NEW.business_id FOR UPDATE;
 IF owner_id IS NULL OR owner_id<>NEW.provider_id THEN RAISE EXCEPTION 'subscription owner mismatch' USING ERRCODE='23514'; END IF;
 IF TG_OP='INSERT' THEN
  SELECT * INTO controls FROM subscription_controls WHERE singleton;
  SELECT * INTO policy FROM subscription_policy_versions WHERE id=NEW.policy_version;
  SELECT * INTO offer FROM subscription_offers WHERE catalogue_version=NEW.catalogue_version AND offer_id=NEW.offer_id;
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
   SELECT * INTO payment FROM money_payments WHERE id=NEW.payment_id;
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
CREATE TRIGGER subscription_orders_guard BEFORE INSERT OR UPDATE OR DELETE ON subscription_orders FOR EACH ROW EXECUTE FUNCTION subscription_guard_order();

CREATE FUNCTION subscription_guard_capture() RETURNS trigger LANGUAGE plpgsql SET search_path FROM CURRENT AS $$
DECLARE source subscription_orders;
BEGIN
 SELECT * INTO source FROM subscription_orders WHERE id=NEW.order_id;
 IF source.id IS NULL OR source.payment_id IS DISTINCT FROM NEW.payment_id OR source.price_rial<>NEW.captured_rial
    OR NEW.paid_at<source.created_at OR (source.granted_bonus_months>0 AND NEW.paid_at<(source.campaign_snapshot->>'quoted_at')::timestamptz)
    THEN RAISE EXCEPTION 'subscription capture mismatch' USING ERRCODE='23514'; END IF;
 NEW.recorded_at:=clock_timestamp();
 RETURN NEW;
END $$;
CREATE TRIGGER subscription_capture_guard BEFORE INSERT ON subscription_captures FOR EACH ROW EXECUTE FUNCTION subscription_guard_capture();

CREATE FUNCTION subscription_guard_first_sale() RETURNS trigger LANGUAGE plpgsql SET search_path FROM CURRENT AS $$
BEGIN
 IF NOT EXISTS(SELECT 1 FROM subscription_orders o JOIN subscription_captures c ON c.order_id=o.id
   WHERE o.id=NEW.order_id AND o.business_id=NEW.business_id AND o.first_sale_candidate)
   THEN RAISE EXCEPTION 'first subscription sale requires its captured candidate' USING ERRCODE='23514'; END IF;
 NEW.claimed_at:=clock_timestamp();
 RETURN NEW;
END $$;
CREATE TRIGGER subscription_first_sale_guard BEFORE INSERT ON subscription_first_sales FOR EACH ROW EXECUTE FUNCTION subscription_guard_first_sale();

CREATE FUNCTION subscription_check_paid() RETURNS trigger LANGUAGE plpgsql SET search_path FROM CURRENT AS $$
BEGIN
 IF NEW.state='paid' THEN
  IF NOT EXISTS(SELECT 1 FROM subscription_captures c WHERE c.order_id=NEW.id AND c.payment_id=NEW.payment_id AND c.captured_rial=NEW.price_rial)
    OR (NEW.first_sale_candidate AND NOT EXISTS(SELECT 1 FROM subscription_first_sales f WHERE f.business_id=NEW.business_id AND f.order_id=NEW.id))
    THEN RAISE EXCEPTION 'paid subscription requires capture and first-sale evidence' USING ERRCODE='23514'; END IF;
 END IF;
 RETURN NULL;
END $$;
CREATE CONSTRAINT TRIGGER subscription_paid_evidence AFTER INSERT OR UPDATE ON subscription_orders
 DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION subscription_check_paid();

CREATE FUNCTION subscription_check_capture_commit() RETURNS trigger LANGUAGE plpgsql SET search_path FROM CURRENT AS $$
BEGIN
 IF NOT EXISTS(SELECT 1 FROM subscription_orders o JOIN money_payments p ON p.id=o.payment_id
  WHERE o.id=NEW.order_id AND o.state='paid' AND p.state='paid' AND p.purpose='subscription'
   AND p.realm='provider' AND p.actor_id=o.provider_id AND p.amount=NEW.captured_rial AND p.booking_id IS NULL
   AND p.external_id=NEW.source_reference)
  THEN RAISE EXCEPTION 'subscription capture must commit with its paid order and payment' USING ERRCODE='23514'; END IF;
 RETURN NULL;
END $$;
CREATE CONSTRAINT TRIGGER subscription_capture_committed AFTER INSERT ON subscription_captures
 DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION subscription_check_capture_commit();

CREATE FUNCTION subscription_guard_grant() RETURNS trigger LANGUAGE plpgsql SET search_path FROM CURRENT AS $$
DECLARE source subscription_orders; policy subscription_policy_versions;
BEGIN
 IF TG_OP='DELETE' THEN RAISE EXCEPTION 'subscription grant is immutable' USING ERRCODE='23514'; END IF;
 SELECT * INTO policy FROM subscription_policy_versions WHERE id=NEW.policy_version;
 IF TG_OP='UPDATE' THEN
  IF (NEW.id,NEW.business_id,NEW.source_order_id,NEW.source_kind,NEW.source_reference,NEW.months,NEW.reason,NEW.recorded_by,NEW.policy_version,NEW.created_at)
    IS DISTINCT FROM (OLD.id,OLD.business_id,OLD.source_order_id,OLD.source_kind,OLD.source_reference,OLD.months,OLD.reason,OLD.recorded_by,OLD.policy_version,OLD.created_at)
    OR OLD.state='revoked' OR (OLD.state='active' AND NEW.state<>'revoked')
    OR (OLD.state='active' AND (NEW.starts_at,NEW.ends_at,NEW.anchor_at) IS DISTINCT FROM (OLD.starts_at,OLD.ends_at,OLD.anchor_at))
    THEN RAISE EXCEPTION 'invalid subscription grant mutation' USING ERRCODE='23514'; END IF;
  NEW.version:=OLD.version+1;
 END IF;
 IF NEW.source_kind IN ('paid','campaign_bonus') THEN
  SELECT * INTO source FROM subscription_orders WHERE id=NEW.source_order_id;
  IF source.id IS NULL OR source.state<>'paid' OR source.business_id<>NEW.business_id OR source.policy_version<>NEW.policy_version
    OR (NEW.source_kind='paid' AND NEW.months<>(source.offer_snapshot->>'paid_months')::integer)
    OR (NEW.source_kind='campaign_bonus' AND (NEW.months<>source.granted_bonus_months OR NOT EXISTS(
       SELECT 1 FROM subscription_first_sales WHERE business_id=NEW.business_id AND order_id=NEW.source_order_id)))
    THEN RAISE EXCEPTION 'subscription grant source mismatch' USING ERRCODE='23514'; END IF;
 END IF;
 IF NEW.state='active' AND (policy.id IS NULL OR NOT (policy.approved_gates->>'month_activation')::boolean
    OR NOT (policy.approved_gates->>'refund')::boolean
    OR (NEW.source_kind='transition' AND NOT (policy.approved_gates->>'transition')::boolean)
    OR (NEW.source_kind='campaign_bonus' AND NOT (policy.approved_gates->>'campaign')::boolean))
    THEN RAISE EXCEPTION 'subscription grant policy pending' USING ERRCODE='23514'; END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER subscription_grants_guard BEFORE INSERT OR UPDATE OR DELETE ON subscription_grants FOR EACH ROW EXECUTE FUNCTION subscription_guard_grant();

CREATE FUNCTION subscription_check_bonus_interval() RETURNS trigger LANGUAGE plpgsql SET search_path FROM CURRENT AS $$
BEGIN
 IF NEW.source_order_id IS NOT NULL AND EXISTS(
  SELECT 1 FROM subscription_grants b WHERE b.source_order_id=NEW.source_order_id AND b.source_kind='campaign_bonus' AND b.state='active'
   AND NOT EXISTS(SELECT 1 FROM subscription_grants p WHERE p.source_order_id=b.source_order_id AND p.source_kind='paid'
      AND p.state='active' AND p.ends_at=b.starts_at AND p.anchor_at=b.anchor_at))
  THEN RAISE EXCEPTION 'subscription bonus must extend its paid grant' USING ERRCODE='23514'; END IF;
 RETURN NULL;
END $$;
CREATE CONSTRAINT TRIGGER subscription_bonus_interval AFTER INSERT OR UPDATE ON subscription_grants
 DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION subscription_check_bonus_interval();

-- Pin invoker guards to the actual installation namespace. In particular,
-- neither a caller's $user schema nor an implicitly first pg_temp may shadow
-- authoritative controls/orders while a guarded write is being validated.
DO $$
DECLARE guard text; installation_schema text:=current_schema();
BEGIN
 FOREACH guard IN ARRAY ARRAY['subscription_guard_controls','subscription_guard_order','subscription_guard_capture',
  'subscription_guard_first_sale','subscription_check_paid','subscription_check_capture_commit',
  'subscription_guard_grant','subscription_check_bonus_interval'] LOOP
  EXECUTE format('ALTER FUNCTION %I.%I() SET search_path TO pg_catalog,%I,pg_temp',installation_schema,guard,installation_schema);
 END LOOP;
END $$;

INSERT INTO subscription_catalogue_versions(id) VALUES('basic-2026-11-14-v1');
INSERT INTO subscription_offers(catalogue_version,offer_id,plan,paid_months,price_rial,potential_first_purchase_bonus_months) VALUES
 ('basic-2026-11-14-v1','basic-1m','basic',1,3300000,1),
 ('basic-2026-11-14-v1','basic-3m','basic',3,9900000,3),
 ('basic-2026-11-14-v1','basic-6m','basic',6,19800000,6),
 ('basic-2026-11-14-v1','basic-12m','basic',12,39600000,12);
INSERT INTO subscription_controls(singleton,sales_enabled,active_catalogue_version) VALUES(true,false,'basic-2026-11-14-v1');

-- Context is transaction-local application authentication, not a replacement
-- for separate verified runtime roles/grants. No SQL GRANT is issued here.
ALTER TABLE subscription_catalogue_versions ENABLE ROW LEVEL SECURITY;
ALTER TABLE subscription_catalogue_versions FORCE ROW LEVEL SECURITY;
CREATE POLICY subscription_catalogue_public ON subscription_catalogue_versions FOR SELECT USING(true);
ALTER TABLE subscription_offers ENABLE ROW LEVEL SECURITY;
ALTER TABLE subscription_offers FORCE ROW LEVEL SECURITY;
CREATE POLICY subscription_offers_public ON subscription_offers FOR SELECT USING(true);
ALTER TABLE subscription_policy_versions ENABLE ROW LEVEL SECURITY;
ALTER TABLE subscription_policy_versions FORCE ROW LEVEL SECURITY;
CREATE POLICY subscription_policies_provider_read ON subscription_policy_versions FOR SELECT USING(
 current_setting('vaghty.realm',true)='provider' AND NULLIF(current_setting('vaghty.provider_id',true),'') IS NOT NULL);
ALTER TABLE subscription_controls ENABLE ROW LEVEL SECURITY;
ALTER TABLE subscription_controls FORCE ROW LEVEL SECURITY;
CREATE POLICY subscription_controls_provider_read ON subscription_controls FOR SELECT USING(
 current_setting('vaghty.realm',true)='provider' AND NULLIF(current_setting('vaghty.provider_id',true),'') IS NOT NULL);
ALTER TABLE subscription_orders ENABLE ROW LEVEL SECURITY;
ALTER TABLE subscription_orders FORCE ROW LEVEL SECURITY;
CREATE POLICY subscription_orders_provider_read ON subscription_orders FOR SELECT USING(
 current_setting('vaghty.realm',true)='provider' AND provider_id::text=current_setting('vaghty.provider_id',true)
 AND EXISTS(SELECT 1 FROM businesses b WHERE b.id=business_id AND b.owner_id=provider_id));
CREATE POLICY subscription_orders_provider_insert ON subscription_orders FOR INSERT WITH CHECK(
 current_setting('vaghty.realm',true)='provider' AND provider_id::text=current_setting('vaghty.provider_id',true)
 AND EXISTS(SELECT 1 FROM businesses b WHERE b.id=business_id AND b.owner_id=provider_id));
ALTER TABLE subscription_captures ENABLE ROW LEVEL SECURITY;
ALTER TABLE subscription_captures FORCE ROW LEVEL SECURITY;
CREATE POLICY subscription_captures_provider_read ON subscription_captures FOR SELECT USING(
 EXISTS(SELECT 1 FROM subscription_orders o WHERE o.id=order_id));
ALTER TABLE subscription_first_sales ENABLE ROW LEVEL SECURITY;
ALTER TABLE subscription_first_sales FORCE ROW LEVEL SECURITY;
CREATE POLICY subscription_first_sales_provider_read ON subscription_first_sales FOR SELECT USING(
 current_setting('vaghty.realm',true)='provider' AND EXISTS(SELECT 1 FROM businesses b WHERE b.id=business_id AND b.owner_id::text=current_setting('vaghty.provider_id',true)));
ALTER TABLE subscription_grants ENABLE ROW LEVEL SECURITY;
ALTER TABLE subscription_grants FORCE ROW LEVEL SECURITY;
CREATE POLICY subscription_grants_provider_read ON subscription_grants FOR SELECT USING(
 current_setting('vaghty.realm',true)='provider' AND EXISTS(SELECT 1 FROM businesses b WHERE b.id=business_id AND b.owner_id::text=current_setting('vaghty.provider_id',true)));
