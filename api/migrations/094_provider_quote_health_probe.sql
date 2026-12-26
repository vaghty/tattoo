-- Additive provider quote capability health probe. Preserve every prior
-- migration byte. Like 093, installation remains INVOKER, PUBLIC revoked;
-- a reviewed dedicated capability may be provisioned only after migration.
-- Any existing staged definer must be deliberately re-verified/reprovisioned.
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
 JOIN subscription_commercial_revisions r ON r.offer_id=o.id AND r.revision=o.current_revision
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
DO $$
DECLARE installation_schema text:=current_schema();
BEGIN
 EXECUTE format('ALTER FUNCTION %I.subscription_provider_quote_projection(text,bytea,text) SET search_path TO pg_catalog,%I,pg_temp',installation_schema,installation_schema);
END $$;
