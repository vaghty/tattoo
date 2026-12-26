-- Staged read-only own command receipt, not a payment or command replay.
-- No role/grant is installed. No purchase/worker/vendor side effect.
-- The migration/table owner already holds ledger access. This barrier view
-- narrows that authority to purchase receipts only; no raw ledger grant to
-- the runtime reader or its NOLOGIN capability. Malformed complete rows
-- remain detectable rather than becoming indistinguishable from missing.
CREATE VIEW subscription_purchase_receipt_source WITH (security_barrier=true) AS
 SELECT actor_id,logical_key,request_hash,state,status_code,
 CASE WHEN response=jsonb_build_object('order_id',response->>'order_id','payment_id',response->>'payment_id')
      AND jsonb_typeof(response->'order_id')='string' AND jsonb_typeof(response->'payment_id')='string'
      THEN response->>'order_id' ELSE NULL END AS order_id,
 CASE WHEN response=jsonb_build_object('order_id',response->>'order_id','payment_id',response->>'payment_id')
      AND jsonb_typeof(response->'order_id')='string' AND jsonb_typeof(response->'payment_id')='string'
      THEN response->>'payment_id' ELSE NULL END AS payment_id
 FROM command_results WHERE realm='provider' AND operation='subscription.purchase';
REVOKE ALL ON subscription_purchase_receipt_source FROM PUBLIC;
CREATE FUNCTION subscription_provider_receipt_projection(p_session text,p_access bytea,p_key text,p_hash bytea,p_offer text,p_variant text,p_expected bigint)
RETURNS TABLE(projection jsonb) LANGUAGE sql STABLE SECURITY INVOKER AS $$
WITH instant AS (SELECT statement_timestamp() AS n),
-- The capability itself requires its exact permissive policy on every source
-- whose RLS can hide immutable receipt/order/payment evidence. A missing
-- source never substitutes an unverified receipt. No-login owner,
-- no bypass, no memberships; deployment still requires reader/ACL validation.
namespace AS (SELECT p.pronamespace oid FROM pg_catalog.pg_proc p WHERE p.oid=pg_catalog.to_regprocedure('subscription_provider_receipt_projection(text,bytea,text,bytea,text,text,bigint)')),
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
 AND EXISTS(SELECT 1 FROM pg_catalog.pg_class t WHERE t.oid=pg_catalog.to_regclass('command_results') AND t.relnamespace=n.oid AND t.relkind='r' AND t.relowner<>c.oid AND NOT t.relrowsecurity)
 AND EXISTS(SELECT 1 FROM pg_catalog.pg_class v JOIN pg_catalog.pg_class l ON l.oid=pg_catalog.to_regclass('command_results')
 WHERE v.oid=pg_catalog.to_regclass('subscription_purchase_receipt_source') AND v.relnamespace=n.oid AND v.relkind='v' AND v.relowner=l.relowner AND v.relowner<>c.oid AND v.reloptions=ARRAY['security_barrier=true'])
 AND NOT EXISTS(
  SELECT 1 FROM expected e LEFT JOIN pg_catalog.pg_class t ON t.oid=pg_catalog.to_regclass(e.relname)
  WHERE t.oid IS NULL OR t.relnamespace<>n.oid OR t.relkind<>'r' OR NOT t.relrowsecurity OR NOT t.relforcerowsecurity OR t.relowner=c.oid
  OR NOT EXISTS(SELECT 1 FROM pg_catalog.pg_policy p WHERE p.polrelid=t.oid AND p.polname='commercial_provider_receipt_read'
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
 WHERE octet_length(p_hash)=32 AND octet_length(p_key) BETWEEN 8 AND 128
 AND p_key COLLATE "C" ~ '^[!-~]{8,128}$'
), ledger AS (
 SELECT a.provider_id,c.request_hash,c.state,c.status_code,c.order_id,c.payment_id
 FROM principal a LEFT JOIN subscription_purchase_receipt_source c ON c.actor_id=a.provider_id::text AND c.logical_key=p_key
), bound AS (
 SELECT o.id AS order_id,p.id AS payment_id
 FROM ledger l
 JOIN subscription_orders o ON o.id=l.order_id AND o.provider_id=l.provider_id
 JOIN money_payments p ON p.id=o.payment_id AND p.id=l.payment_id
 AND p.realm='provider' AND p.actor_id=o.provider_id AND p.purpose='subscription' AND p.amount=o.price_rial
 AND p.booking_id IS NULL AND p.quantity=0
 JOIN subscription_offers f ON (f.catalogue_version,f.offer_id)=(o.catalogue_version,o.offer_id)
 WHERE l.state='complete' AND l.status_code=200 AND l.request_hash=p_hash

 AND f.price_rial=o.price_rial AND f.paid_months>0
 AND ((o.state='paid' AND p.state='paid' AND EXISTS(SELECT 1 FROM subscription_captures x WHERE x.order_id=o.id AND x.payment_id=p.id AND x.captured_rial=o.price_rial AND x.source_reference=p.external_id))
 OR (o.state<>'paid' AND p.state<>'paid' AND NOT EXISTS(SELECT 1 FROM subscription_captures x WHERE x.order_id=o.id)))
 AND o.offer_snapshot=jsonb_build_object('id',f.offer_id,'catalogue_version',f.catalogue_version,'plan',f.plan,'paid_months',f.paid_months,'price_rial',f.price_rial::text,'potential_first_purchase_bonus_months',f.potential_first_purchase_bonus_months)
 AND ((p_variant='' AND p_expected=0 AND o.catalogue_version<>'dynamic-pro-v1' AND o.offer_id=p_offer)
 OR (p_variant<>'' AND p_expected>0 AND o.catalogue_version='dynamic-pro-v1' AND o.offer_id=p_variant AND o.price_rial=p_expected
 AND EXISTS(SELECT 1 FROM subscription_commercial_orders x WHERE x.order_id=o.id AND x.epoch=o.catalogue_version
 AND x.offer_id=p_offer AND x.variant_id=o.offer_id AND x.payable_rial=o.price_rial AND f.plan='pro'
 AND x.paid_months=f.paid_months AND x.policy_version=o.policy_version AND x.commission_basis_points=9000
 AND o.granted_bonus_months=0 AND o.campaign_snapshot='{}'::jsonb AND f.potential_first_purchase_bonus_months=0
 AND ((x.promotion_id IS NULL AND NOT EXISTS(SELECT 1 FROM subscription_promotion_reservations r WHERE r.order_id=o.id))
 OR (x.promotion_id IS NOT NULL AND EXISTS(SELECT 1 FROM subscription_promotion_reservations r WHERE r.order_id=o.id AND r.provider_id=o.provider_id AND r.promotion_id=x.promotion_id AND r.promotion_revision=x.promotion_revision)))) ))
)
SELECT CASE WHEN l.state IS NULL THEN jsonb_build_object('state','missing')
 WHEN l.request_hash IS DISTINCT FROM p_hash THEN jsonb_build_object('state','key_reused')
 WHEN l.state='in_flight' THEN jsonb_build_object('state','in_flight')
 WHEN b.order_id IS NOT NULL THEN jsonb_build_object('state','committed','order_id',b.order_id,'payment_id',b.payment_id)
 -- A complete row with inconsistent bound evidence is not a successful receipt.
 ELSE NULL END
FROM ledger l LEFT JOIN bound b ON true
UNION ALL SELECT jsonb_build_object('ready',true) FROM verified
WHERE p_session IS NULL AND p_access IS NULL AND p_key IS NULL AND p_hash IS NULL AND p_offer IS NULL AND p_variant IS NULL AND p_expected IS NULL
$$;
REVOKE ALL ON FUNCTION subscription_provider_receipt_projection(text,bytea,text,bytea,text,text,bigint) FROM PUBLIC;
DO $$
DECLARE installation_schema text:=current_schema();
BEGIN
 EXECUTE format('ALTER FUNCTION %I.subscription_provider_receipt_projection(text,bytea,text,bytea,text,text,bigint) SET search_path TO pg_catalog,%I,pg_temp',installation_schema,installation_schema);
END $$;
