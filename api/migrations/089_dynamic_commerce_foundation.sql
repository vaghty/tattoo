-- Additive, inactive dynamic commerce foundation. No current control change,
-- no old order mutation and no new dynamic purchase until a later verified
-- admission migration. This is not a production cutover.
ALTER TABLE subscription_offers DROP CONSTRAINT subscription_offer_version_terms;
ALTER TABLE subscription_offers ADD CONSTRAINT subscription_offer_version_terms CHECK (
 (catalogue_version='basic-pro-2026-11-21-v1' AND potential_first_purchase_bonus_months=0 AND
  ((offer_id='basic-free' AND plan='basic' AND paid_months=0 AND price_rial=0) OR
   (offer_id='pro-monthly-v1' AND plan='pro' AND paid_months=1 AND price_rial=9900000)))
 OR (catalogue_version='basic-pro-2026-12-03-v1' AND potential_first_purchase_bonus_months=0 AND
  ((offer_id='basic-free' AND plan='basic' AND paid_months=0 AND price_rial=0) OR
   (plan='pro' AND paid_months IN (1,3,6,9,12,24)
    AND offer_id='pro-'||paid_months||'m-v1' AND price_rial=9900000::bigint*paid_months)))
 OR (catalogue_version='dynamic-pro-v1' AND potential_first_purchase_bonus_months=0 AND
  ((offer_id='basic-free-r1' AND plan='basic' AND paid_months=0 AND price_rial=0) OR
   (plan='pro' AND paid_months BETWEEN 1 AND 24 AND price_rial BETWEEN 10 AND 10000000000 AND price_rial%10=0)))
 OR (catalogue_version NOT IN ('basic-pro-2026-11-21-v1','basic-pro-2026-12-03-v1','dynamic-pro-v1')
     AND plan='basic' AND paid_months IN (1,3,6,12) AND price_rial>0 AND price_rial%10=0
     AND potential_first_purchase_bonus_months=paid_months)
);

INSERT INTO subscription_catalogue_versions(id) VALUES ('dynamic-pro-v1');
ALTER TABLE subscription_offers ADD CONSTRAINT subscription_offer_exact_terms_key UNIQUE(catalogue_version,offer_id,plan,paid_months,price_rial);
CREATE TABLE subscription_commercial_offers(
 id text PRIMARY KEY CHECK(id~'^[a-z0-9][a-z0-9_-]{0,63}$' AND id NOT LIKE 'promo-%'),
 plan text NOT NULL CHECK(plan IN ('basic','pro')),
 current_revision bigint,
 state text NOT NULL DEFAULT 'draft' CHECK(state IN ('draft','active','inactive','archived')),
 version bigint NOT NULL DEFAULT 1 CHECK(version>0),
 UNIQUE(id,plan), CHECK(state='draft' OR current_revision IS NOT NULL),
 CHECK((plan='basic')=(id='basic-free')),
 CHECK(plan<>'basic' OR state<>'archived')
);
CREATE TABLE subscription_commercial_revisions(
 offer_id text NOT NULL, revision bigint NOT NULL CHECK(revision>0), plan text NOT NULL,
 paid_months integer NOT NULL, base_price_rial bigint NOT NULL,
 name text NOT NULL CHECK(length(btrim(name)) BETWEEN 1 AND 100),
 description text NOT NULL DEFAULT '' CHECK(length(description)<=2000),
 display_priority integer NOT NULL DEFAULT 0, recommended boolean NOT NULL DEFAULT false,
 starts_at timestamptz NOT NULL CHECK(isfinite(starts_at)),
 ends_at timestamptz CHECK(ends_at IS NULL OR (isfinite(ends_at) AND ends_at>starts_at)),
 PRIMARY KEY(offer_id,revision), UNIQUE(offer_id,revision,plan,paid_months,base_price_rial),
 FOREIGN KEY(offer_id,plan) REFERENCES subscription_commercial_offers(id,plan),
 CHECK((plan='basic' AND paid_months=0 AND base_price_rial=0 AND NOT recommended AND ends_at IS NULL) OR
       (plan='pro' AND paid_months BETWEEN 1 AND 24 AND base_price_rial BETWEEN 10 AND 10000000000 AND base_price_rial%10=0))
);
CREATE TABLE subscription_commercial_publications(
 offer_id text NOT NULL, revision bigint NOT NULL, plan text NOT NULL,
 paid_months integer NOT NULL, base_price_rial bigint NOT NULL,
 epoch text NOT NULL DEFAULT 'dynamic-pro-v1' CHECK(epoch='dynamic-pro-v1'),
 variant_id text NOT NULL UNIQUE CHECK(variant_id=offer_id||'-r'||revision), published_at timestamptz NOT NULL DEFAULT clock_timestamp() CHECK(isfinite(published_at)),
 PRIMARY KEY(offer_id,revision), UNIQUE(offer_id,revision,plan,paid_months,base_price_rial,variant_id),
 FOREIGN KEY(offer_id,revision,plan,paid_months,base_price_rial) REFERENCES subscription_commercial_revisions(offer_id,revision,plan,paid_months,base_price_rial),
 FOREIGN KEY(epoch,variant_id,plan,paid_months,base_price_rial) REFERENCES subscription_offers(catalogue_version,offer_id,plan,paid_months,price_rial)
);
ALTER TABLE subscription_commercial_offers ADD CONSTRAINT subscription_current_published_revision FOREIGN KEY(id,current_revision) REFERENCES subscription_commercial_publications(offer_id,revision);
CREATE TRIGGER subscription_commercial_revision_immutable BEFORE UPDATE OR DELETE ON subscription_commercial_revisions FOR EACH ROW EXECUTE FUNCTION prevent_audit_mutation();
CREATE TRIGGER subscription_commercial_publication_immutable BEFORE UPDATE OR DELETE ON subscription_commercial_publications FOR EACH ROW EXECUTE FUNCTION prevent_audit_mutation();
CREATE FUNCTION subscription_commercial_offer_guard() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF TG_OP='DELETE' THEN RAISE EXCEPTION 'commercial offer history is immutable' USING ERRCODE='23514'; END IF;
 IF NEW.id IS DISTINCT FROM OLD.id OR NEW.plan IS DISTINCT FROM OLD.plan OR OLD.state='archived'
 OR (OLD.current_revision IS NOT NULL AND (NEW.current_revision IS NULL OR NEW.current_revision<OLD.current_revision))
 OR (OLD.plan='basic' AND OLD.current_revision IS NOT NULL AND NEW.current_revision IS DISTINCT FROM OLD.current_revision)
 THEN RAISE EXCEPTION 'commercial offer transition invalid' USING ERRCODE='23514'; END IF;
 NEW.version:=OLD.version+1; RETURN NEW;
END $$;
CREATE TRIGGER subscription_commercial_offer_guard BEFORE UPDATE OR DELETE ON subscription_commercial_offers FOR EACH ROW EXECUTE FUNCTION subscription_commercial_offer_guard();

CREATE TABLE subscription_commercial_promotions(
 id text PRIMARY KEY CHECK(id~'^[a-z0-9][a-z0-9_-]{0,63}$'),
 offer_id text NOT NULL REFERENCES subscription_commercial_offers(id), UNIQUE(id,offer_id), CHECK(offer_id<>'basic-free')
);
CREATE TRIGGER subscription_commercial_promotion_immutable BEFORE UPDATE OR DELETE ON subscription_commercial_promotions FOR EACH ROW EXECUTE FUNCTION prevent_audit_mutation();
CREATE TABLE subscription_commercial_promotion_revisions(
 promotion_id text NOT NULL, revision bigint NOT NULL CHECK(revision>0), offer_id text NOT NULL, offer_revision bigint NOT NULL,
 plan text NOT NULL CHECK(plan='pro'), paid_months integer NOT NULL, base_price_rial bigint NOT NULL, base_variant_id text NOT NULL,
 kind text NOT NULL CHECK(kind IN ('fixed_price','percentage_bps','fixed_amount')), discount_value bigint NOT NULL CHECK(discount_value>0),
 payable_rial bigint NOT NULL CHECK(payable_rial BETWEEN 10 AND 10000000000 AND payable_rial%10=0 AND payable_rial<base_price_rial),
 label text NOT NULL CHECK(length(btrim(label)) BETWEEN 1 AND 100),
 starts_at timestamptz NOT NULL CHECK(isfinite(starts_at)), ends_at timestamptz NOT NULL CHECK(isfinite(ends_at) AND ends_at>starts_at),
 total_limit bigint CHECK(total_limit>0), per_account_limit bigint CHECK(per_account_limit>0),
 eligibility text NOT NULL DEFAULT 'all' CHECK(eligibility IN ('all','new','existing')),
 PRIMARY KEY(promotion_id,revision),
 UNIQUE(promotion_id,revision,offer_id,offer_revision,plan,paid_months,base_price_rial,payable_rial,starts_at,ends_at),
 FOREIGN KEY(promotion_id,offer_id) REFERENCES subscription_commercial_promotions(id,offer_id),
 FOREIGN KEY(offer_id,offer_revision,plan,paid_months,base_price_rial,base_variant_id) REFERENCES subscription_commercial_publications(offer_id,revision,plan,paid_months,base_price_rial,variant_id),
 CHECK(total_limit IS NULL OR per_account_limit IS NULL OR per_account_limit<=total_limit),
 -- Same half-up whole-Toman payable rounding as CommercialPromotion.effectivePrice.
 CHECK((kind='fixed_price' AND discount_value=payable_rial) OR
       (kind='fixed_amount' AND discount_value%10=0 AND base_price_rial-payable_rial=discount_value) OR
       (kind='percentage_bps' AND discount_value BETWEEN 1 AND 9999 AND payable_rial=floor((base_price_rial::numeric/10*(10000-discount_value)+5000)/10000)*10))
);
CREATE TRIGGER subscription_promotion_revision_immutable BEFORE UPDATE OR DELETE ON subscription_commercial_promotion_revisions FOR EACH ROW EXECUTE FUNCTION prevent_audit_mutation();
CREATE TABLE subscription_commercial_promotion_publications(
 promotion_id text NOT NULL, revision bigint NOT NULL, offer_id text NOT NULL, offer_revision bigint NOT NULL,
 plan text NOT NULL, paid_months integer NOT NULL, base_price_rial bigint NOT NULL, payable_rial bigint NOT NULL,
 starts_at timestamptz NOT NULL, ends_at timestamptz NOT NULL,
 epoch text NOT NULL DEFAULT 'dynamic-pro-v1' CHECK(epoch='dynamic-pro-v1'), variant_id text NOT NULL UNIQUE CHECK(variant_id='promo-'||promotion_id||'-r'||revision),
 state text NOT NULL DEFAULT 'published' CHECK(state IN ('published','terminated')),
 version bigint NOT NULL DEFAULT 1 CHECK(version>0),
 PRIMARY KEY(promotion_id,revision), UNIQUE(promotion_id,revision,offer_id,offer_revision,variant_id,payable_rial),
 FOREIGN KEY(promotion_id,revision,offer_id,offer_revision,plan,paid_months,base_price_rial,payable_rial,starts_at,ends_at)
 REFERENCES subscription_commercial_promotion_revisions(promotion_id,revision,offer_id,offer_revision,plan,paid_months,base_price_rial,payable_rial,starts_at,ends_at),
 FOREIGN KEY(epoch,variant_id,plan,paid_months,payable_rial) REFERENCES subscription_offers(catalogue_version,offer_id,plan,paid_months,price_rial),
 -- Excludes overlaps even across different promotion ids and offer revisions.
 EXCLUDE USING gist(offer_id WITH =, tstzrange(starts_at,ends_at,'[)') WITH &&) WHERE (state='published')
);
CREATE FUNCTION subscription_promotion_publication_guard() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF TG_OP='DELETE' THEN RAISE EXCEPTION 'commercial promotion history is immutable' USING ERRCODE='23514'; END IF;
 IF (to_jsonb(NEW)-'state'-'version') IS DISTINCT FROM (to_jsonb(OLD)-'state'-'version') OR OLD.state<>'published' OR NEW.state<>'terminated'
 THEN RAISE EXCEPTION 'commercial promotion publication transition invalid' USING ERRCODE='23514'; END IF;
 NEW.version:=OLD.version+1; RETURN NEW;
END $$;
CREATE TRIGGER subscription_promotion_publication_guard BEFORE UPDATE OR DELETE ON subscription_commercial_promotion_publications FOR EACH ROW EXECUTE FUNCTION subscription_promotion_publication_guard();

ALTER TABLE subscription_orders ADD CONSTRAINT subscription_order_exact_terms_key UNIQUE(id,catalogue_version,offer_id,price_rial,policy_version);
ALTER TABLE subscription_policy_versions ADD CONSTRAINT subscription_policy_commission_key UNIQUE(id,commission_basis_points);
CREATE TABLE subscription_commercial_orders(
 order_id text PRIMARY KEY, epoch text NOT NULL DEFAULT 'dynamic-pro-v1' CHECK(epoch='dynamic-pro-v1'),
 offer_id text NOT NULL, offer_revision bigint NOT NULL, plan text NOT NULL CHECK(plan='pro'), paid_months integer NOT NULL,
 base_price_rial bigint NOT NULL, base_variant_id text NOT NULL, payable_rial bigint NOT NULL, variant_id text NOT NULL,
 policy_version text NOT NULL, commission_basis_points integer NOT NULL,
 promotion_id text, promotion_revision bigint,
 UNIQUE(order_id,promotion_id,promotion_revision),
 FOREIGN KEY(order_id,epoch,variant_id,payable_rial,policy_version) REFERENCES subscription_orders(id,catalogue_version,offer_id,price_rial,policy_version),
 FOREIGN KEY(policy_version,commission_basis_points) REFERENCES subscription_policy_versions(id,commission_basis_points),
 FOREIGN KEY(offer_id,offer_revision,plan,paid_months,base_price_rial,base_variant_id) REFERENCES subscription_commercial_publications(offer_id,revision,plan,paid_months,base_price_rial,variant_id),
 FOREIGN KEY(promotion_id,promotion_revision,offer_id,offer_revision,variant_id,payable_rial) REFERENCES subscription_commercial_promotion_publications(promotion_id,revision,offer_id,offer_revision,variant_id,payable_rial),
 CHECK((promotion_id IS NULL AND promotion_revision IS NULL AND variant_id=base_variant_id AND payable_rial=base_price_rial) OR
       (promotion_id IS NOT NULL AND promotion_revision IS NOT NULL AND variant_id<>base_variant_id AND payable_rial<base_price_rial))
);
CREATE TABLE subscription_promotion_reservations(
 order_id text PRIMARY KEY, promotion_id text NOT NULL, promotion_revision bigint NOT NULL, provider_id bigint NOT NULL,
 reserved_at timestamptz NOT NULL DEFAULT clock_timestamp() CHECK(isfinite(reserved_at)),
 FOREIGN KEY(order_id,promotion_id,promotion_revision) REFERENCES subscription_commercial_orders(order_id,promotion_id,promotion_revision),
 FOREIGN KEY(order_id,provider_id) REFERENCES subscription_orders(id,provider_id)
);
CREATE INDEX subscription_promotion_reservation_capacity ON subscription_promotion_reservations(promotion_id,promotion_revision,provider_id);
CREATE TRIGGER subscription_commercial_order_immutable BEFORE UPDATE OR DELETE ON subscription_commercial_orders FOR EACH ROW EXECUTE FUNCTION prevent_audit_mutation();
CREATE TRIGGER subscription_promotion_reservation_immutable BEFORE UPDATE OR DELETE ON subscription_promotion_reservations FOR EACH ROW EXECUTE FUNCTION prevent_audit_mutation();
CREATE FUNCTION subscription_dynamic_admission_closed() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF NEW.catalogue_version='dynamic-pro-v1' THEN RAISE EXCEPTION 'dynamic subscription admission closed' USING ERRCODE='23514'; END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER subscription_dynamic_admission_closed BEFORE INSERT ON subscription_orders FOR EACH ROW EXECUTE FUNCTION subscription_dynamic_admission_closed();
CREATE FUNCTION subscription_dynamic_order_link_required() RETURNS trigger LANGUAGE plpgsql SET search_path FROM CURRENT AS $$
BEGIN
 IF NEW.catalogue_version='dynamic-pro-v1' AND NOT EXISTS(
 SELECT 1 FROM subscription_commercial_orders x WHERE x.order_id=NEW.id
 AND ((x.promotion_id IS NULL AND NOT EXISTS(SELECT 1 FROM subscription_promotion_reservations r WHERE r.order_id=NEW.id))
 OR (x.promotion_id IS NOT NULL AND EXISTS(SELECT 1 FROM subscription_promotion_reservations r WHERE r.order_id=NEW.id))))
 THEN RAISE EXCEPTION 'dynamic order commercial evidence missing' USING ERRCODE='23514'; END IF;
 RETURN NULL;
END $$;
CREATE CONSTRAINT TRIGGER subscription_dynamic_order_evidence AFTER INSERT ON subscription_orders DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION subscription_dynamic_order_link_required();

-- Inactive founder-approved initial catalogue. No promotional example is seeded.
INSERT INTO subscription_commercial_offers(id,plan) VALUES('basic-free','basic'),('pro-monthly','pro'),('pro-annual','pro');
INSERT INTO subscription_commercial_revisions(offer_id,revision,plan,paid_months,base_price_rial,name,display_priority,recommended,starts_at) VALUES
 ('basic-free',1,'basic',0,0,'پایه',10,false,clock_timestamp()),
 ('pro-monthly',1,'pro',1,9900000,'پرو ماهانه',20,false,clock_timestamp()),
 ('pro-annual',1,'pro',12,60000000,'پرو سالانه',30,true,clock_timestamp());
INSERT INTO subscription_offers(catalogue_version,offer_id,plan,paid_months,price_rial,potential_first_purchase_bonus_months) VALUES
 ('dynamic-pro-v1','basic-free-r1','basic',0,0,0),('dynamic-pro-v1','pro-monthly-r1','pro',1,9900000,0),('dynamic-pro-v1','pro-annual-r1','pro',12,60000000,0);
INSERT INTO subscription_commercial_publications(offer_id,revision,plan,paid_months,base_price_rial,variant_id) VALUES
 ('basic-free',1,'basic',0,0,'basic-free-r1'),('pro-monthly',1,'pro',1,9900000,'pro-monthly-r1'),('pro-annual',1,'pro',12,60000000,'pro-annual-r1');
UPDATE subscription_commercial_offers SET current_revision=1,state='inactive';

-- New metadata is private. No SQL GRANT or modification to existing RLS is
-- issued. Future public/principal projections and writes require their own
-- reviewed scoped role/capability. Existing ordinary role gates remain closed.
DO $$
DECLARE t text;
BEGIN
 FOREACH t IN ARRAY ARRAY['subscription_commercial_offers','subscription_commercial_revisions','subscription_commercial_publications','subscription_commercial_promotions','subscription_commercial_promotion_revisions','subscription_commercial_promotion_publications','subscription_commercial_orders','subscription_promotion_reservations'] LOOP
  EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY',t);
  EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY',t);
  EXECUTE format('CREATE POLICY commercial_admin_read ON %I FOR SELECT USING(admin_source_access(ARRAY[''super_admin'']))',t);
 END LOOP;
END $$;

-- Pin invoker trigger paths to the actual migrated namespace, not caller paths.
DO $$
DECLARE installation_schema text:=current_schema(); guard text;
BEGIN
 FOREACH guard IN ARRAY ARRAY['subscription_commercial_offer_guard','subscription_promotion_publication_guard','subscription_dynamic_admission_closed','subscription_dynamic_order_link_required'] LOOP
  EXECUTE format('ALTER FUNCTION %I.%I() SET search_path TO pg_catalog,%I,pg_temp',installation_schema,guard,installation_schema);
 END LOOP;
END $$;
