-- Brand eligibility is a public boolean, not public access to subscription records.
-- The evaluator's invoker privileges still apply, and its temporary RLS context
-- is confined to this function call, one business and currently relevant rows.
CREATE POLICY businesses_pro_site_read ON businesses FOR SELECT USING (
 current_setting('vaghty.realm',true)='public_site'
 AND id=current_setting('vaghty.public_site_business',true) AND published
);
CREATE POLICY subscription_grants_pro_site_read ON subscription_grants FOR SELECT USING (
 current_setting('vaghty.realm',true)='public_site'
 AND business_id=current_setting('vaghty.public_site_business',true)
 AND state='active' AND starts_at<=statement_timestamp() AND ends_at>statement_timestamp()
 AND (source_kind='paid' OR (source_kind='manual' AND policy_version='admin-pro-grant-v1'))
);
CREATE POLICY subscription_orders_pro_site_read ON subscription_orders FOR SELECT USING (
 current_setting('vaghty.realm',true)='public_site'
 AND business_id=current_setting('vaghty.public_site_business',true)
 AND state='paid' AND offer_snapshot->>'plan'='pro'
);

CREATE FUNCTION vaghty_pro_site_eligible(site_business text) RETURNS boolean
LANGUAGE plpgsql STABLE SECURITY INVOKER
SET search_path FROM CURRENT
SET vaghty.realm TO 'public_site'
SET vaghty.public_site_business TO ''
AS $$
BEGIN
 PERFORM set_config('vaghty.public_site_business',site_business,true);
 RETURN EXISTS (
  SELECT 1 FROM businesses b JOIN subscription_grants g ON g.business_id=b.id
  WHERE b.id=site_business AND b.published
  AND g.state='active' AND g.starts_at<=statement_timestamp() AND g.ends_at>statement_timestamp()
  AND (
   (g.source_kind='manual' AND g.policy_version='admin-pro-grant-v1')
   OR (
    g.source_kind='paid' AND EXISTS (
     SELECT 1 FROM subscription_orders o WHERE o.id=g.source_order_id AND o.business_id=b.id
     AND o.state='paid' AND o.offer_snapshot->>'plan'='pro'
    )
   )
  )
 );
END;
$$;
