-- Staged aggregate-only financial evidence. No role, grant, sale switch or
-- financial operation is installed. No refund/net inference.
CREATE VIEW subscription_capture_journal_source WITH (security_barrier=true) AS
 SELECT id,reference,amount FROM money_transfers
 WHERE kind='subscription.capture' AND debit='system:clearing' AND credit='system:subscriptions';
REVOKE ALL ON subscription_capture_journal_source FROM PUBLIC;
CREATE FUNCTION subscription_finance_metrics_projection(p_session text,p_token bytea,p_device bytea,p_idle bigint)
RETURNS TABLE(projection jsonb) LANGUAGE sql STABLE SECURITY INVOKER AS $$
WITH instant AS (SELECT statement_timestamp() AS n),
-- The capability itself requires its exact permissive policy on every source
-- whose RLS can hide immutable capture/order/payment evidence. A missing
-- source never substitutes unverified financial totals. No-login owner,
-- no bypass, no memberships; deployment still requires reader/ACL validation.
namespace AS (SELECT p.pronamespace oid FROM pg_catalog.pg_proc p WHERE p.oid=pg_catalog.to_regprocedure('subscription_finance_metrics_projection(text,bytea,bytea,bigint)')),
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
 ('subscription_captures','true'),
 ('subscription_grants','true')
), verified AS (
 SELECT c.oid FROM cap c CROSS JOIN namespace n
 WHERE EXISTS(SELECT 1 FROM pg_catalog.pg_class t WHERE t.oid=pg_catalog.to_regclass('admin_sessions') AND t.relnamespace=n.oid AND t.relkind='r' AND t.relowner<>c.oid AND NOT t.relrowsecurity)
 AND EXISTS(SELECT 1 FROM pg_catalog.pg_class t WHERE t.oid=pg_catalog.to_regclass('admin_staff') AND t.relnamespace=n.oid AND t.relkind='r' AND t.relowner<>c.oid AND NOT t.relrowsecurity)
 AND EXISTS(SELECT 1 FROM pg_catalog.pg_class v JOIN pg_catalog.pg_class l ON l.oid=pg_catalog.to_regclass('money_transfers')
 WHERE v.oid=pg_catalog.to_regclass('subscription_capture_journal_source') AND v.relnamespace=n.oid AND v.relkind='v' AND v.relowner=l.relowner AND v.relowner<>c.oid AND v.reloptions=ARRAY['security_barrier=true'] AND NOT l.relrowsecurity)
 AND NOT EXISTS(
  SELECT 1 FROM expected e LEFT JOIN pg_catalog.pg_class t ON t.oid=pg_catalog.to_regclass(e.relname)
  WHERE t.oid IS NULL OR t.relnamespace<>n.oid OR t.relkind<>'r' OR NOT t.relrowsecurity OR NOT t.relforcerowsecurity OR t.relowner=c.oid
  OR NOT EXISTS(SELECT 1 FROM pg_catalog.pg_policy p WHERE p.polrelid=t.oid AND p.polname='commercial_finance_metrics_read'
   AND p.polroles=ARRAY[c.oid] AND p.polcmd='r' AND p.polpermissive AND p.polwithcheck IS NULL
   AND pg_catalog.regexp_replace(pg_catalog.pg_get_expr(p.polqual,p.polrelid),'[[:space:]]+',' ','g')=e.qual)
  OR EXISTS(SELECT 1 FROM pg_catalog.pg_policy p WHERE p.polrelid=t.oid AND p.polcmd IN('r','*') AND NOT p.polpermissive
   AND (0::oid=ANY(p.polroles) OR c.oid=ANY(p.polroles)))
 )
), principal AS (
 SELECT a.id FROM verified v CROSS JOIN instant i
 JOIN admin_sessions a ON a.id=p_session AND a.token_hash=p_token AND a.device_key=p_device
 AND octet_length(p_token)=32 AND octet_length(p_device)=32 AND a.revoked_at IS NULL
 AND a.expires_at>i.n AND a.last_seen_at>i.n-(LEAST(p_idle,300)*interval '1 second')
 JOIN admin_staff u ON u.id=a.staff_id AND u.active AND u.role='super_admin'
 WHERE p_idle BETWEEN 1 AND 3600
), orders AS (
 SELECT o.id,o.provider_id,o.business_id,o.price_rial,o.payment_id,o.state,o.offer_id AS variant,
 o.catalogue_version,o.policy_version,o.offer_snapshot,o.granted_bonus_months,o.campaign_snapshot
 FROM subscription_orders o CROSS JOIN principal a WHERE o.catalogue_version='dynamic-pro-v1'
), captured AS (
 SELECT o.*,x.offer_id AS logical_offer_id,x.offer_revision,x.base_price_rial,x.payable_rial,c.captured_rial,c.paid_at,
 g.state AS grant_state,g.starts_at,g.ends_at
 FROM orders o
 JOIN subscription_commercial_orders x ON x.order_id=o.id AND x.epoch=o.catalogue_version AND x.variant_id=o.variant
 AND x.payable_rial=o.price_rial AND x.policy_version=o.policy_version AND x.commission_basis_points=9000 AND x.base_price_rial>=x.payable_rial
 JOIN subscription_offers f ON f.catalogue_version=o.catalogue_version AND f.offer_id=o.variant AND f.plan='pro'
 AND f.paid_months=x.paid_months AND f.price_rial=o.price_rial AND f.potential_first_purchase_bonus_months=0
 JOIN subscription_captures c ON c.order_id=o.id AND c.payment_id=o.payment_id AND c.captured_rial=o.price_rial
 JOIN money_payments p ON p.id=o.payment_id AND p.state='paid' AND p.realm='provider' AND p.purpose='subscription'
 AND p.actor_id=o.provider_id AND p.amount=c.captured_rial AND p.external_id=c.source_reference AND p.booking_id IS NULL AND p.quantity=0
 JOIN subscription_capture_journal_source j ON j.id='capture:'||p.id AND j.reference=o.id AND j.amount=c.captured_rial
 JOIN subscription_grants g ON g.source_order_id=o.id AND g.business_id=o.business_id AND g.source_kind='paid'
 AND g.months=f.paid_months AND g.policy_version=o.policy_version
 CROSS JOIN instant i
 WHERE o.state='paid' AND c.paid_at<=i.n AND o.granted_bonus_months=0 AND o.campaign_snapshot='{}'::jsonb
 AND o.offer_snapshot=jsonb_build_object('id',f.offer_id,'catalogue_version',f.catalogue_version,'plan',f.plan,'paid_months',f.paid_months,'price_rial',f.price_rial::text,'potential_first_purchase_bonus_months',0)
 AND ((x.promotion_id IS NULL AND NOT EXISTS(SELECT 1 FROM subscription_promotion_reservations r WHERE r.order_id=o.id))
 OR (x.promotion_id IS NOT NULL AND EXISTS(SELECT 1 FROM subscription_promotion_reservations r WHERE r.order_id=o.id AND r.provider_id=o.provider_id AND r.promotion_id=x.promotion_id AND r.promotion_revision=x.promotion_revision)))
), integrity AS (
 SELECT NOT EXISTS(SELECT 1 FROM orders o WHERE NOT EXISTS(SELECT 1 FROM captured c WHERE c.id=o.id)
 AND (o.state='paid' OR EXISTS(SELECT 1 FROM subscription_captures c WHERE c.order_id=o.id)
 OR EXISTS(SELECT 1 FROM money_payments p WHERE p.id=o.payment_id AND p.state='paid')
 OR EXISTS(SELECT 1 FROM subscription_capture_journal_source j WHERE j.reference=o.id OR j.id='capture:'||o.payment_id)))
 AND NOT EXISTS(SELECT 1 FROM orders o JOIN subscription_capture_journal_source j ON j.reference=o.id
 WHERE j.id IS DISTINCT FROM 'capture:'||o.payment_id OR j.amount<>o.price_rial) ok
), verified_rows AS (
 SELECT c.*, (c.grant_state='active' AND c.starts_at<=i.n AND i.n<c.ends_at) AS active
 FROM captured c CROSS JOIN instant i
), totals AS (
 SELECT count(*) sales,count(DISTINCT provider_id) FILTER(WHERE active) subscribers,
 COALESCE(sum(captured_rial),0)::text gross,COALESCE(sum(base_price_rial-payable_rial),0)::text discount FROM verified_rows
), grouped AS (
 SELECT logical_offer_id,count(*) sales,count(DISTINCT provider_id) FILTER(WHERE active) subscribers,
 sum(captured_rial)::text gross,sum(base_price_rial-payable_rial)::text discount
 FROM verified_rows GROUP BY logical_offer_id ORDER BY logical_offer_id LIMIT 101
), revisions AS (
 SELECT logical_offer_id,offer_revision,count(*) sales,count(DISTINCT provider_id) FILTER(WHERE active) subscribers,
 sum(captured_rial)::text gross,sum(base_price_rial-payable_rial)::text discount
 FROM verified_rows GROUP BY logical_offer_id,offer_revision ORDER BY logical_offer_id,offer_revision LIMIT 101
), breakdown AS (
 SELECT (SELECT count(*)<=100 FROM grouped) AND (SELECT count(*)<=100 FROM revisions) complete
)
SELECT jsonb_build_object('as_of',i.n,'scope','dynamic_catalogue','successful_sales',t.sales,
 'active_subscribers',t.subscribers,'gross_captured_rial',t.gross,'discounts_rial',t.discount,
 'breakdown_complete',b.complete,
 'by_offer',CASE WHEN b.complete THEN COALESCE((SELECT jsonb_agg(jsonb_build_object('offer_id',logical_offer_id,'successful_sales',sales,'active_subscribers',subscribers,'gross_captured_rial',gross,'discounts_rial',discount) ORDER BY logical_offer_id) FROM grouped),'[]'::jsonb) ELSE '[]'::jsonb END,
 'by_revision',CASE WHEN b.complete THEN COALESCE((SELECT jsonb_agg(jsonb_build_object('offer_id',logical_offer_id,'revision',offer_revision::text,'successful_sales',sales,'active_subscribers',subscribers,'gross_captured_rial',gross,'discounts_rial',discount) ORDER BY logical_offer_id,offer_revision) FROM revisions),'[]'::jsonb) ELSE '[]'::jsonb END)
 FROM principal a CROSS JOIN instant i CROSS JOIN integrity x CROSS JOIN totals t CROSS JOIN breakdown b WHERE x.ok
UNION ALL SELECT jsonb_build_object('ready',true) FROM verified
WHERE p_session IS NULL AND p_token IS NULL AND p_device IS NULL AND p_idle IS NULL
$$;
REVOKE ALL ON FUNCTION subscription_finance_metrics_projection(text,bytea,bytea,bigint) FROM PUBLIC;
DO $$
DECLARE installation_schema text:=current_schema();
BEGIN
 EXECUTE format('ALTER FUNCTION %I.subscription_finance_metrics_projection(text,bytea,bytea,bigint) SET search_path TO pg_catalog,%I,pg_temp',installation_schema,installation_schema);
END $$;
