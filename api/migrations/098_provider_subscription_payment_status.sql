-- Staged fixed own subscription payment observation; no raw table grant, no mutation or vendor call.
-- Does not determine or settle a payment. Only the authenticated own ready payment may include redirect-token evidence for the existing gateway adapter.
CREATE FUNCTION subscription_provider_payment_status_projection(p_session text,p_access bytea,p_payment text)
RETURNS TABLE(projection jsonb) LANGUAGE sql STABLE SECURITY INVOKER AS $$
WITH instant AS (SELECT statement_timestamp() AS n),
-- The capability itself requires its exact permissive policy on every source
-- whose RLS can hide immutable receipt/order/payment evidence. A missing
-- source never substitutes an unverified receipt. No-login owner,
-- no bypass, no memberships; deployment still requires reader/ACL validation.
namespace AS (SELECT p.pronamespace oid FROM pg_catalog.pg_proc p WHERE p.oid=pg_catalog.to_regprocedure('subscription_provider_payment_status_projection(text,bytea,text)')),
cap AS (
 SELECT r.oid FROM pg_catalog.pg_roles r CROSS JOIN pg_catalog.pg_roles u WHERE r.rolname=current_user AND u.rolname=session_user AND u.oid<>r.oid
 AND u.rolcanlogin AND NOT (u.rolsuper OR u.rolbypassrls OR u.rolcreatedb OR u.rolcreaterole OR u.rolreplication OR u.rolinherit)
 AND NOT (r.rolcanlogin OR r.rolsuper OR r.rolbypassrls OR r.rolcreatedb OR r.rolcreaterole OR r.rolreplication OR r.rolinherit)
 AND NOT EXISTS(SELECT 1 FROM pg_catalog.pg_auth_members m WHERE m.member IN(r.oid,u.oid) OR m.roleid IN(r.oid,u.oid))
), expected(relname,qual) AS (VALUES
 ('subscription_orders','true'),
 ('money_payments',$q$((realm = 'provider'::text) AND (purpose = 'subscription'::text))$q$),
 ('subscription_offers','true'),
 ('subscription_commercial_orders','true'),
 ('subscription_promotion_reservations','true'),
 ('subscription_captures','true')
), verified AS (
 SELECT c.oid FROM cap c CROSS JOIN namespace n
 WHERE EXISTS(SELECT 1 FROM pg_catalog.pg_class t WHERE t.oid=pg_catalog.to_regclass('auth_sessions') AND t.relnamespace=n.oid AND t.relkind='r' AND t.relowner<>c.oid AND NOT t.relrowsecurity)
 AND NOT EXISTS(
  SELECT 1 FROM expected e LEFT JOIN pg_catalog.pg_class t ON t.oid=pg_catalog.to_regclass(e.relname)
  WHERE t.oid IS NULL OR t.relnamespace<>n.oid OR t.relkind<>'r' OR NOT t.relrowsecurity OR NOT t.relforcerowsecurity OR t.relowner=c.oid
  OR NOT EXISTS(SELECT 1 FROM pg_catalog.pg_policy p WHERE p.polrelid=t.oid AND p.polname='commercial_provider_payment_status_read'
   AND p.polroles=ARRAY[c.oid] AND p.polcmd='r' AND p.polpermissive AND p.polwithcheck IS NULL
   AND pg_catalog.regexp_replace(pg_catalog.pg_get_expr(p.polqual,p.polrelid),'[[:space:]]+',' ','g')=e.qual)
  OR EXISTS(SELECT 1 FROM pg_catalog.pg_policy p WHERE p.polrelid=t.oid AND p.polcmd IN('r','*') AND NOT p.polpermissive
   AND (0::oid=ANY(p.polroles) OR c.oid=ANY(p.polroles)))
 )
),principal AS (
 SELECT s.provider_id FROM verified v CROSS JOIN instant i
 JOIN auth_sessions s ON s.id=p_session AND s.realm='provider' AND s.customer_id IS NULL
 AND s.access_hash=p_access AND octet_length(p_access)=32 AND s.revoked_at IS NULL
 AND s.access_expires_at>i.n AND s.expires_at>i.n
 WHERE p_payment COLLATE "C" ~ '^[A-Za-z][A-Za-z0-9_-]{1,100}$'
), bound AS (
 SELECT o.id AS order_id,p.id AS payment_id,p.amount,p.created_at,
 CASE WHEN p.state='review' AND COALESCE(p.token,'')<>'' THEN 'verifying' ELSE p.state END AS state,
 CASE WHEN p.state='ready' THEN p.token ELSE NULL END AS ready_token
 FROM principal a
 JOIN money_payments p ON p.id=p_payment AND p.actor_id=a.provider_id AND p.realm='provider' AND p.purpose='subscription'
 AND p.booking_id IS NULL AND p.quantity=0
 JOIN subscription_orders o ON o.payment_id=p.id AND o.provider_id=a.provider_id AND o.price_rial=p.amount
 JOIN subscription_offers f ON (f.catalogue_version,f.offer_id)=(o.catalogue_version,o.offer_id)
 WHERE f.price_rial=o.price_rial AND f.paid_months>0 AND isfinite(p.created_at)
 AND (p.state<>'ready' OR octet_length(p.token) BETWEEN 8 AND 512)
 AND ((o.state='paid' AND p.state='paid' AND p.error_code='' AND NULLIF(btrim(p.external_id),'') IS NOT NULL AND EXISTS(SELECT 1 FROM subscription_captures x WHERE x.order_id=o.id AND x.payment_id=p.id AND x.captured_rial=o.price_rial AND x.source_reference=p.external_id))
 OR (o.state='failed' AND p.state='failed' AND p.error_code='gateway.failed' AND p.external_id IS NULL AND NOT EXISTS(SELECT 1 FROM subscription_captures x WHERE x.order_id=o.id))
 OR (o.state IN('awaiting_payment','review') AND p.state IN('created','requesting','ready','verifying','review') AND NOT EXISTS(SELECT 1 FROM subscription_captures x WHERE x.order_id=o.id)))
 AND o.offer_snapshot=jsonb_build_object('id',f.offer_id,'catalogue_version',f.catalogue_version,'plan',f.plan,'paid_months',f.paid_months,'price_rial',f.price_rial::text,'potential_first_purchase_bonus_months',f.potential_first_purchase_bonus_months)
 AND (o.catalogue_version<>'dynamic-pro-v1' OR EXISTS(SELECT 1 FROM subscription_commercial_orders x WHERE x.order_id=o.id AND x.epoch=o.catalogue_version
 AND x.variant_id=o.offer_id AND x.payable_rial=o.price_rial AND f.plan='pro'
 AND x.paid_months=f.paid_months AND x.policy_version=o.policy_version AND x.commission_basis_points=9000
 AND o.granted_bonus_months=0 AND o.campaign_snapshot='{}'::jsonb AND f.potential_first_purchase_bonus_months=0
 AND ((x.promotion_id IS NULL AND NOT EXISTS(SELECT 1 FROM subscription_promotion_reservations r WHERE r.order_id=o.id))
 OR (x.promotion_id IS NOT NULL AND EXISTS(SELECT 1 FROM subscription_promotion_reservations r WHERE r.order_id=o.id AND r.provider_id=o.provider_id AND r.promotion_id=x.promotion_id AND r.promotion_revision=x.promotion_revision)))))
)
SELECT jsonb_build_object('order_id',order_id,'payment_id',payment_id,'amount_rial',amount::text,'created_at',created_at,'state',state,'ready_token',ready_token)
FROM bound
UNION ALL SELECT jsonb_build_object('ready',true) FROM verified
WHERE p_session IS NULL AND p_access IS NULL AND p_payment IS NULL
$$;
REVOKE ALL ON FUNCTION subscription_provider_payment_status_projection(text,bytea,text) FROM PUBLIC;
DO $$
DECLARE installation_schema text:=current_schema();
BEGIN
 EXECUTE format('ALTER FUNCTION %I.subscription_provider_payment_status_projection(text,bytea,text) SET search_path TO pg_catalog,%I,pg_temp',installation_schema,installation_schema);
END $$;
