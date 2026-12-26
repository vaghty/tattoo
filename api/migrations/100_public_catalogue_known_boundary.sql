-- Public statement-clock snapshot and only already-visible expiry or active published scheduled boundary.
-- No additional source columns, no changed RLS or grants, no future offer terms. Unknown future starts still require polling.
CREATE OR REPLACE FUNCTION subscription_public_catalogue_projection()
RETURNS TABLE(visible boolean,terms jsonb)
LANGUAGE sql STABLE SECURITY INVOKER AS $$
WITH marker AS (SELECT m.visible FROM subscription_dynamic_public_catalogue m WHERE singleton),
instant AS (SELECT statement_timestamp() n),
current_terms AS (
 SELECT o.id,r.revision,COALESCE(promo.variant_id,p.variant_id) variant,r.plan,r.paid_months,
  r.base_price_rial,COALESCE(promo.payable_rial,r.base_price_rial) payable_rial,r.name,r.description,r.recommended,
  COALESCE(promo.label,'') promo_label,promo.ends_at,r.display_priority,r.ends_at AS offer_ends_at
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
SELECT m.visible,jsonb_build_object('as_of',i.n,'next_known_change_at',
 CASE WHEN m.visible THEN (SELECT min(boundary) FROM (
 SELECT o.scheduled_starts_at boundary FROM subscription_commercial_offers o
 WHERE o.state='active' AND o.scheduled_starts_at>i.n
 UNION ALL SELECT t.offer_ends_at FROM current_terms t WHERE t.offer_ends_at>i.n
 UNION ALL SELECT t.ends_at FROM current_terms t WHERE t.ends_at>i.n
 ) known_boundaries) ELSE NULL END,'rows',
 COALESCE((SELECT jsonb_agg(jsonb_build_object(
 'id',t.id,'revision',t.revision,'variant',t.variant,'plan',t.plan,'months',t.paid_months,
 'base_rial',t.base_price_rial::text,'payable_rial',t.payable_rial::text,'name',t.name,
 'description',t.description,'recommended',t.recommended,'promotion_label',t.promo_label,
 'promotion_ends_at',t.ends_at) ORDER BY t.display_priority,t.id) FROM current_terms t),'[]'::jsonb))
FROM marker m CROSS JOIN instant i
$$;
REVOKE ALL ON FUNCTION subscription_public_catalogue_projection() FROM PUBLIC;

DO $$ DECLARE installation_schema text:=current_schema();
BEGIN
 EXECUTE format('ALTER FUNCTION %I.subscription_public_catalogue_projection() SET search_path TO pg_catalog,%I,pg_temp',installation_schema,installation_schema);
END $$;
