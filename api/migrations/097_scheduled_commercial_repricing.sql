-- Additive, workerless scheduled active-offer replacement. No new grants,
-- sale switches or payments. The old immutable published revision remains
-- current until the successor's exact immutable starts_at; no fallback later.
ALTER TABLE subscription_commercial_revisions ADD CONSTRAINT subscription_commercial_revision_start_key UNIQUE(offer_id,revision,starts_at);
ALTER TABLE subscription_commercial_offers ADD COLUMN scheduled_revision bigint, ADD COLUMN scheduled_starts_at timestamptz;
ALTER TABLE subscription_commercial_offers ADD CONSTRAINT subscription_commercial_schedule_pair CHECK(
 (scheduled_revision IS NULL AND scheduled_starts_at IS NULL) OR
 (scheduled_revision IS NOT NULL AND scheduled_starts_at IS NOT NULL AND isfinite(scheduled_starts_at)
  AND plan='pro' AND state IN('active','inactive') AND current_revision IS NOT NULL AND scheduled_revision>current_revision));
ALTER TABLE subscription_commercial_offers ADD CONSTRAINT subscription_scheduled_published_revision FOREIGN KEY(id,scheduled_revision) REFERENCES subscription_commercial_publications(offer_id,revision);
ALTER TABLE subscription_commercial_offers ADD CONSTRAINT subscription_scheduled_revision_start FOREIGN KEY(id,scheduled_revision,scheduled_starts_at) REFERENCES subscription_commercial_revisions(offer_id,revision,starts_at);
CREATE OR REPLACE FUNCTION subscription_commercial_offer_guard() RETURNS trigger LANGUAGE plpgsql SET search_path FROM CURRENT AS $$
DECLARE n timestamptz:=clock_timestamp(); old_terms subscription_commercial_revisions; next_terms subscription_commercial_revisions;
BEGIN
 IF TG_OP='DELETE' THEN RAISE EXCEPTION 'commercial offer history is immutable' USING ERRCODE='23514'; END IF;
 IF NEW.id IS DISTINCT FROM OLD.id OR NEW.plan IS DISTINCT FROM OLD.plan OR OLD.state='archived'
 OR (OLD.current_revision IS NOT NULL AND (NEW.current_revision IS NULL OR NEW.current_revision<OLD.current_revision))
 OR (OLD.plan='basic' AND OLD.current_revision IS NOT NULL AND NEW.current_revision IS DISTINCT FROM OLD.current_revision)
 THEN RAISE EXCEPTION 'commercial offer transition invalid' USING ERRCODE='23514'; END IF;
 IF OLD.scheduled_revision IS NOT NULL THEN
  IF NEW.scheduled_revision IS NULL THEN
   IF n>=OLD.scheduled_starts_at THEN
    IF NEW.current_revision IS DISTINCT FROM OLD.scheduled_revision THEN RAISE EXCEPTION 'commercial scheduled successor already effective' USING ERRCODE='23514'; END IF;
   ELSIF NEW.current_revision IS DISTINCT FROM OLD.current_revision THEN
    RAISE EXCEPTION 'commercial scheduled successor not yet effective' USING ERRCODE='23514';
   END IF;
  ELSIF (NEW.scheduled_revision,NEW.scheduled_starts_at,NEW.current_revision) IS DISTINCT FROM
        (OLD.scheduled_revision,OLD.scheduled_starts_at,OLD.current_revision) THEN
   RAISE EXCEPTION 'commercial pending schedule conflict' USING ERRCODE='23514';
  END IF;
 ELSIF NEW.scheduled_revision IS NOT NULL THEN
  SELECT * INTO old_terms FROM subscription_commercial_revisions WHERE offer_id=OLD.id AND revision=OLD.current_revision;
  SELECT * INTO next_terms FROM subscription_commercial_revisions WHERE offer_id=NEW.id AND revision=NEW.scheduled_revision;
  IF OLD.state<>'active' OR NEW.state<>'active' OR NEW.current_revision IS DISTINCT FROM OLD.current_revision
   OR NEW.scheduled_starts_at<=n OR old_terms.offer_id IS NULL OR old_terms.starts_at>n
   OR (old_terms.ends_at IS NOT NULL AND old_terms.ends_at<NEW.scheduled_starts_at)
   OR next_terms.offer_id IS NULL OR next_terms.starts_at IS DISTINCT FROM NEW.scheduled_starts_at
   OR EXISTS(SELECT 1 FROM subscription_commercial_promotion_publications p WHERE p.offer_id=OLD.id AND p.offer_revision=OLD.current_revision AND p.state='published' AND p.ends_at>NEW.scheduled_starts_at)
  THEN RAISE EXCEPTION 'commercial schedule would leave gap or conflict' USING ERRCODE='23514'; END IF;
 ELSIF OLD.state='active' AND NEW.state='active' AND NEW.current_revision IS DISTINCT FROM OLD.current_revision THEN
  SELECT * INTO next_terms FROM subscription_commercial_revisions WHERE offer_id=NEW.id AND revision=NEW.current_revision;
  IF next_terms.starts_at>n THEN RAISE EXCEPTION 'commercial future replacement must be scheduled' USING ERRCODE='23514'; END IF;
 END IF;
 NEW.version:=OLD.version+1; RETURN NEW;
END $$;
-- Promotion publication uses the same lock as scheduled repricing. Scheduled
-- successor promotions are not published until effective; current promos may
-- end exactly at the boundary, never cross it.
CREATE OR REPLACE FUNCTION subscription_commercial_publication_lock() RETURNS trigger LANGUAGE plpgsql SET search_path FROM CURRENT AS $$
DECLARE l subscription_commercial_offers; n timestamptz;
BEGIN
 SELECT * INTO l FROM subscription_commercial_offers WHERE id=NEW.offer_id FOR UPDATE;
 IF NOT FOUND THEN RAISE EXCEPTION 'commercial offer unavailable' USING ERRCODE='23514'; END IF;
 IF TG_TABLE_NAME='subscription_commercial_promotion_publications' AND TG_OP='INSERT' THEN
  n:=clock_timestamp();
  IF NEW.offer_revision IS DISTINCT FROM (CASE WHEN l.scheduled_starts_at<=n THEN l.scheduled_revision ELSE l.current_revision END)
   OR (l.scheduled_starts_at>n AND NEW.ends_at>l.scheduled_starts_at)
  THEN RAISE EXCEPTION 'commercial promotion crosses scheduled replacement' USING ERRCODE='23514'; END IF;
 END IF;
 RETURN NEW;
END $$;

CREATE OR REPLACE FUNCTION subscription_dynamic_commercial_order_guard() RETURNS trigger LANGUAGE plpgsql SET search_path FROM CURRENT AS $$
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
 SELECT * INTO b FROM subscription_commercial_revisions WHERE offer_id=l.id AND revision=(CASE WHEN l.scheduled_starts_at<=at_time THEN l.scheduled_revision ELSE l.current_revision END);
 IF l.id IS NULL OR l.plan<>'pro' OR l.state<>'active' OR b.offer_id IS NULL OR b.revision<>NEW.offer_revision
 OR b.starts_at>at_time OR (b.ends_at IS NOT NULL AND at_time>=b.ends_at) THEN
  RAISE EXCEPTION 'commercial offer stale' USING ERRCODE='23514'; END IF;
 SELECT * INTO p FROM subscription_commercial_promotion_publications WHERE offer_id=l.id AND offer_revision=(CASE WHEN l.scheduled_starts_at<=at_time THEN l.scheduled_revision ELSE l.current_revision END) AND state='published' AND starts_at<=at_time AND at_time<ends_at;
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

CREATE OR REPLACE FUNCTION subscription_dynamic_reservation_guard() RETURNS trigger LANGUAGE plpgsql SET search_path FROM CURRENT AS $$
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
 IF l.id IS NULL OR l.state<>'active' OR (CASE WHEN l.scheduled_starts_at<=at_time THEN l.scheduled_revision ELSE l.current_revision END) IS DISTINCT FROM x.offer_revision OR p.state IS DISTINCT FROM 'published'
 OR p.starts_at>at_time OR at_time>=p.ends_at OR pr.promotion_id IS NULL THEN RAISE EXCEPTION 'promotion reservation stale' USING ERRCODE='23514'; END IF;
 SELECT count(*),count(*) FILTER(WHERE r.provider_id=NEW.provider_id) INTO used,own_used FROM subscription_promotion_reservations r WHERE r.promotion_id=NEW.promotion_id
 AND NOT EXISTS(SELECT 1 FROM subscription_orders so JOIN money_payments mp ON mp.id=so.payment_id AND mp.realm='provider' AND mp.actor_id=so.provider_id AND mp.purpose='subscription' AND mp.amount=so.price_rial
 WHERE so.id=r.order_id AND so.provider_id=r.provider_id AND so.state='failed' AND mp.state='failed' AND mp.error_code='gateway.failed' AND NOT EXISTS(SELECT 1 FROM subscription_captures c WHERE c.order_id=so.id));
 IF (pr.total_limit IS NOT NULL AND used>=pr.total_limit) OR (pr.per_account_limit IS NOT NULL AND own_used>=pr.per_account_limit) THEN
 RAISE EXCEPTION 'promotion capacity exhausted' USING ERRCODE='23514'; END IF;
 NEW.reserved_at:=at_time; RETURN NEW;
END $$;

CREATE OR REPLACE FUNCTION subscription_public_catalogue_projection()
RETURNS TABLE(visible boolean,terms jsonb)
LANGUAGE sql STABLE SECURITY INVOKER AS $$
WITH marker AS (SELECT m.visible FROM subscription_dynamic_public_catalogue m WHERE singleton),
instant AS (SELECT statement_timestamp() n),
current_terms AS (
 SELECT o.id,r.revision,COALESCE(promo.variant_id,p.variant_id) variant,r.plan,r.paid_months,
  r.base_price_rial,COALESCE(promo.payable_rial,r.base_price_rial) payable_rial,r.name,r.description,r.recommended,
  COALESCE(promo.label,'') promo_label,promo.ends_at,r.display_priority
 FROM marker m CROSS JOIN instant i
 JOIN subscription_commercial_offers o ON m.visible AND o.state='active'
 JOIN subscription_commercial_publications p ON p.offer_id=o.id AND p.revision=(CASE WHEN o.scheduled_starts_at<=i.n THEN o.scheduled_revision ELSE o.current_revision END)
 JOIN subscription_commercial_revisions r ON r.offer_id=p.offer_id AND r.revision=p.revision
 LEFT JOIN LATERAL (
  SELECT pp.variant_id,pp.payable_rial,pr.label,pr.ends_at
  FROM subscription_commercial_promotion_publications pp
  JOIN subscription_commercial_promotion_revisions pr ON pr.promotion_id=pp.promotion_id AND pr.revision=pp.revision
  WHERE pp.offer_id=o.id AND pp.offer_revision=(CASE WHEN o.scheduled_starts_at<=i.n THEN o.scheduled_revision ELSE o.current_revision END) AND pp.state='published'
  AND pr.starts_at<=i.n AND i.n<pr.ends_at AND pr.eligibility='all'
  AND pr.total_limit IS NULL AND pr.per_account_limit IS NULL
 ) promo ON true
 WHERE r.starts_at<=i.n AND (r.ends_at IS NULL OR i.n<r.ends_at)
 ORDER BY r.display_priority,o.id LIMIT 101
)
SELECT m.visible,COALESCE((SELECT jsonb_agg(jsonb_build_object(
 'id',t.id,'revision',t.revision,'variant',t.variant,'plan',t.plan,'months',t.paid_months,
 'base_rial',t.base_price_rial::text,'payable_rial',t.payable_rial::text,'name',t.name,
 'description',t.description,'recommended',t.recommended,'promotion_label',t.promo_label,
 'promotion_ends_at',t.ends_at) ORDER BY t.display_priority,t.id) FROM current_terms t),'[]'::jsonb)
FROM marker m
$$;
REVOKE ALL ON FUNCTION subscription_public_catalogue_projection() FROM PUBLIC;

CREATE OR REPLACE FUNCTION subscription_provider_quote_projection(p_session text,p_access bytea,p_offer text)
RETURNS TABLE(projection jsonb)
LANGUAGE sql STABLE SECURITY INVOKER AS $$
WITH instant AS (SELECT statement_timestamp() AS n),
-- The capability itself requires its exact permissive policy on every source
-- whose RLS can hide eligibility or consumption. This prevents a filtered zero
-- from being treated as an authoritative available promotion. No-login owner,
-- no bypass, no memberships; deployment still requires reader/ACL validation.
namespace AS (SELECT p.pronamespace oid FROM pg_catalog.pg_proc p WHERE p.oid=pg_catalog.to_regprocedure('subscription_provider_quote_projection(text,bytea,text)')),
cap AS (
 SELECT r.oid FROM pg_catalog.pg_roles r CROSS JOIN pg_catalog.pg_roles u WHERE r.rolname=current_user AND u.rolname=session_user AND u.oid<>r.oid
 AND u.rolcanlogin AND NOT (u.rolsuper OR u.rolbypassrls OR u.rolcreatedb OR u.rolcreaterole OR u.rolreplication OR u.rolinherit)
 AND NOT (r.rolcanlogin OR r.rolsuper OR r.rolbypassrls OR r.rolcreatedb OR r.rolcreaterole OR r.rolreplication OR r.rolinherit)
 AND NOT EXISTS(SELECT 1 FROM pg_catalog.pg_auth_members m WHERE m.member IN(r.oid,u.oid) OR m.roleid IN(r.oid,u.oid))
), expected(relname,qual) AS (VALUES
 ('subscription_dynamic_public_catalogue','singleton'),
 ('providers',$q$(account_kind = 'business'::text)$q$),
 ('businesses','true'),
 ('subscription_commercial_offers',$q$(state = 'active'::text)$q$),
 ('subscription_commercial_publications','true'),
 ('subscription_commercial_revisions','true'),
 ('subscription_commercial_promotion_publications','true'),
 ('subscription_commercial_promotion_revisions','true'),
 ('subscription_promotion_reservations','true'),
 ('subscription_orders',$q$((state = 'paid'::text) OR (catalogue_version = 'dynamic-pro-v1'::text))$q$),
 ('subscription_captures','true'),
 ('money_payments',$q$((realm = 'provider'::text) AND (purpose = 'subscription'::text))$q$)
), verified AS (
 SELECT c.oid FROM cap c CROSS JOIN namespace n
 WHERE EXISTS(SELECT 1 FROM pg_catalog.pg_class t WHERE t.oid=pg_catalog.to_regclass('auth_sessions') AND t.relnamespace=n.oid AND t.relkind='r' AND t.relowner<>c.oid AND NOT t.relrowsecurity)
 AND NOT EXISTS(
  SELECT 1 FROM expected e LEFT JOIN pg_catalog.pg_class t ON t.oid=pg_catalog.to_regclass(e.relname)
  WHERE t.oid IS NULL OR t.relnamespace<>n.oid OR t.relkind<>'r' OR NOT t.relrowsecurity OR NOT t.relforcerowsecurity OR t.relowner=c.oid
  OR NOT EXISTS(SELECT 1 FROM pg_catalog.pg_policy p WHERE p.polrelid=t.oid AND p.polname='commercial_provider_quote_read'
   AND p.polroles=ARRAY[c.oid] AND p.polcmd='r' AND p.polpermissive AND p.polwithcheck IS NULL
   AND pg_catalog.regexp_replace(pg_catalog.pg_get_expr(p.polqual,p.polrelid),'[[:space:]]+',' ','g')=e.qual)
  OR EXISTS(SELECT 1 FROM pg_catalog.pg_policy p WHERE p.polrelid=t.oid AND p.polcmd IN('r','*') AND NOT p.polpermissive
   AND (0::oid=ANY(p.polroles) OR c.oid=ANY(p.polroles)))
 )
), principal AS (
 SELECT s.provider_id FROM verified v CROSS JOIN instant i
 JOIN auth_sessions s ON s.id=p_session AND s.realm='provider' AND s.customer_id IS NULL
 AND s.access_hash=p_access AND octet_length(p_access)=32 AND s.revoked_at IS NULL
 AND s.access_expires_at>i.n AND s.expires_at>i.n
 JOIN providers p ON p.id=s.provider_id AND p.account_kind='business'
 WHERE EXISTS(SELECT 1 FROM businesses b WHERE b.owner_id=s.provider_id)
), marker AS (
 SELECT m.visible FROM subscription_dynamic_public_catalogue m WHERE singleton
), base AS (
 SELECT o.id,r.revision,r.plan,r.paid_months,r.base_price_rial,p.variant_id,p.epoch,
 r.name,r.description,r.recommended
 FROM principal a CROSS JOIN marker m CROSS JOIN instant i
 JOIN subscription_commercial_offers o ON m.visible AND o.id=p_offer AND o.state='active' AND o.plan='pro'
 JOIN subscription_commercial_revisions r ON r.offer_id=o.id AND r.revision=(CASE WHEN o.scheduled_starts_at<=i.n THEN o.scheduled_revision ELSE o.current_revision END)
 JOIN subscription_commercial_publications p ON p.offer_id=r.offer_id AND p.revision=r.revision
 WHERE r.plan='pro' AND r.starts_at<=i.n AND (r.ends_at IS NULL OR i.n<r.ends_at)
), existing AS (
 SELECT EXISTS(SELECT 1 FROM principal a JOIN subscription_orders o ON o.provider_id=a.provider_id
 JOIN subscription_captures c ON c.order_id=o.id AND c.payment_id=o.payment_id AND c.captured_rial=o.price_rial
 JOIN money_payments p ON p.id=o.payment_id AND p.actor_id=o.provider_id AND p.realm='provider' AND p.purpose='subscription'
 AND p.amount=c.captured_rial AND p.external_id=c.source_reference WHERE o.state='paid' AND p.state='paid') paid
), candidates AS (
 SELECT p.promotion_id,p.revision,p.variant_id,p.payable_rial,r.kind,r.discount_value,r.eligibility,r.total_limit,r.per_account_limit,r.starts_at,r.ends_at,r.label
 FROM base b CROSS JOIN instant i JOIN subscription_commercial_promotion_publications p ON p.offer_id=b.id AND p.offer_revision=b.revision
 JOIN subscription_commercial_promotion_revisions r ON r.promotion_id=p.promotion_id AND r.revision=p.revision
 WHERE p.state='published' AND p.starts_at<=i.n AND i.n<p.ends_at
 LIMIT 2
), eligible AS (
 SELECT c.* FROM candidates c CROSS JOIN principal a CROSS JOIN existing e
 CROSS JOIN LATERAL (
  SELECT count(*) total_used,count(*) FILTER(WHERE r.provider_id=a.provider_id) account_used
  FROM subscription_promotion_reservations r WHERE r.promotion_id=c.promotion_id
  AND NOT EXISTS(SELECT 1 FROM subscription_orders o JOIN money_payments p ON p.id=o.payment_id AND p.realm='provider' AND p.actor_id=o.provider_id AND p.purpose='subscription' AND p.amount=o.price_rial
   WHERE o.id=r.order_id AND o.provider_id=r.provider_id AND o.state='failed' AND p.state='failed' AND p.error_code='gateway.failed' AND NOT EXISTS(SELECT 1 FROM subscription_captures x WHERE x.order_id=o.id))
 ) usage
 WHERE (c.eligibility='all' OR (c.eligibility='new' AND NOT e.paid) OR (c.eligibility='existing' AND e.paid))
 AND (c.total_limit IS NULL OR usage.total_used<c.total_limit)
 AND (c.per_account_limit IS NULL OR usage.account_used<c.per_account_limit)
), decision AS (
 SELECT a.provider_id,m.visible,i.n,b.*,q.promotion_id,q.revision promotion_revision,q.variant_id promo_variant,q.payable_rial promo_price,q.kind,q.discount_value,q.label,q.starts_at,q.ends_at,
 (SELECT count(*) FROM candidates) promo_count
 FROM principal a CROSS JOIN marker m CROSS JOIN instant i LEFT JOIN base b ON true LEFT JOIN eligible q ON true
)
SELECT jsonb_build_object('state',CASE WHEN NOT d.visible THEN 'closed' WHEN d.id IS NULL OR d.promo_count>1 THEN 'unavailable' ELSE 'quoted' END,
 'as_of',d.n,'offer',CASE WHEN NOT d.visible OR d.id IS NULL OR d.promo_count>1 THEN NULL ELSE jsonb_build_object(
 'id',d.id,'revision',d.revision,'base_variant',d.variant_id,'variant',COALESCE(d.promo_variant,d.variant_id),'epoch',d.epoch,'plan',d.plan,'months',d.paid_months,
 'base_rial',d.base_price_rial::text,'payable_rial',COALESCE(d.promo_price,d.base_price_rial)::text,'name',d.name,'description',d.description,'recommended',d.recommended,
 'promotion_id',d.promotion_id,'promotion_revision',d.promotion_revision,'promotion_kind',d.kind,'promotion_discount_value',d.discount_value::text,'promotion_label',d.label,'promotion_starts_at',d.starts_at,'promotion_ends_at',d.ends_at) END)
FROM decision d
UNION ALL
-- A reserved all-null readiness call proves exact marker existence without
-- authentication, identity lookup, pricing, or exposing the marker's value.
SELECT jsonb_build_object('ready',true)
FROM verified v CROSS JOIN marker m
WHERE p_session IS NULL AND p_access IS NULL AND p_offer IS NULL
$$;
REVOKE ALL ON FUNCTION subscription_provider_quote_projection(text,bytea,text) FROM PUBLIC;

DO $$ DECLARE installation_schema text:=current_schema();guard text;
BEGIN
 FOREACH guard IN ARRAY ARRAY['subscription_commercial_offer_guard','subscription_commercial_publication_lock','subscription_dynamic_commercial_order_guard','subscription_dynamic_reservation_guard','subscription_public_catalogue_projection']
 LOOP EXECUTE format('ALTER FUNCTION %I.%I() SET search_path TO pg_catalog,%I,pg_temp',installation_schema,guard,installation_schema); END LOOP;
 EXECUTE format('ALTER FUNCTION %I.subscription_provider_quote_projection(text,bytea,text) SET search_path TO pg_catalog,%I,pg_temp',installation_schema,installation_schema);
END $$;
