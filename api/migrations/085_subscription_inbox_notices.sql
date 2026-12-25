-- Inbox only: no SMS, new payment operation, external-delivery permission,
-- backfill or entitlement mutation. The parent enqueue trigger shares this
-- fail-closed namespace rule; workers need the same deny before dispatch.
SET LOCAL lock_timeout='2s';
SET LOCAL statement_timeout='20s';

CREATE OR REPLACE FUNCTION notification_remote_kind_allowed(v_kind text) RETURNS boolean
LANGUAGE sql IMMUTABLE SET search_path TO pg_catalog,pg_temp AS $$
 SELECT COALESCE(v_kind NOT LIKE 'subscription.%' AND v_kind NOT IN (
  'appointment.payment',
  'appointment.settlement_requested',
  'booking_request.payment_failed_retryable',
  'custom_booking_request.payment_failed_retryable',
  'system.test'
 ), false)
$$;

-- The existing verified payment worker writes its final outcome in the same
-- transaction as the guarded order, immutable capture, paid term and journal.
-- Observe that final state, not the browser callback, order inception, or
-- ambiguous review/verification states. Deferred execution also permits
-- checking all evidence after the worker's writes have completed.
CREATE FUNCTION subscription_payment_inbox_notice() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE o subscription_orders; g subscription_grants; v_paid_at timestamptz;
        k text; title_text text; body_text text;
BEGIN
 SELECT ord.* INTO o
 FROM subscription_orders ord
 JOIN businesses b ON b.id=ord.business_id AND b.owner_id=ord.provider_id
 JOIN money_payments p ON p.id=ord.payment_id
 WHERE p.id=NEW.id AND p.state=NEW.state AND ord.state=p.state
   AND p.purpose='subscription' AND p.realm='provider' AND p.actor_id=ord.provider_id
   AND p.amount=ord.price_rial AND p.booking_id IS NULL AND p.quantity=0
   AND NULLIF(btrim(p.token),'') IS NOT NULL AND p.token=OLD.token
   AND p.token=NEW.token AND p.external_id IS NOT DISTINCT FROM NEW.external_id
   AND p.error_code=NEW.error_code;
 IF o.id IS NULL THEN RETURN NULL; END IF;

 IF NEW.state='failed' AND NEW.error_code='gateway.failed' AND NEW.external_id IS NULL
  AND NOT EXISTS(SELECT 1 FROM subscription_captures WHERE order_id=o.id)
 THEN
  k:='subscription.payment_failed';
  title_text:='پرداخت اشتراک ناموفق بود';
  body_text:='برای بررسی وضعیت و گزینه‌های موجود، بخش اشتراک را باز کنید.';
 ELSIF NEW.state='paid' AND NEW.error_code='' AND NULLIF(btrim(NEW.external_id),'') IS NOT NULL THEN
  SELECT grant_row.* INTO g
  FROM subscription_captures c
  JOIN subscription_grants grant_row ON grant_row.source_order_id=c.order_id
  JOIN money_transfers j ON j.id='capture:'||c.payment_id
    AND j.reference=c.order_id AND j.kind='subscription.capture'
    AND j.debit='system:clearing' AND j.credit='system:subscriptions' AND j.amount=c.captured_rial
  WHERE c.order_id=o.id AND c.payment_id=NEW.id AND c.source_reference=NEW.external_id
    AND c.captured_rial=o.price_rial AND grant_row.business_id=o.business_id
    AND grant_row.source_kind='paid' AND grant_row.state='active'
    AND grant_row.recorded_by='verified-gateway'
    AND grant_row.source_reference='capture:'||c.payment_id
    AND grant_row.policy_version=o.policy_version AND grant_row.ends_at>clock_timestamp();
  IF g.id IS NULL THEN RETURN NULL; END IF;
  SELECT c.paid_at INTO v_paid_at FROM subscription_captures c WHERE c.order_id=o.id;
  IF g.starts_at=v_paid_at AND g.anchor_at=v_paid_at AND g.starts_at<=clock_timestamp() THEN
   k:='subscription.activated';
   title_text:='دسترسی اشتراک ثبت شد';
  ELSIF g.starts_at>v_paid_at AND g.anchor_at<=v_paid_at AND EXISTS (
   -- A scheduled extension is a renewal only if a verified, same-plan,
   -- same-anchor, gap-free predecessor chain was effective at capture.
   WITH RECURSIVE prior_terms AS MATERIALIZED (
    SELECT pg.starts_at,pg.ends_at
    FROM subscription_grants pg
    JOIN subscription_orders po ON po.id=pg.source_order_id AND po.business_id=pg.business_id
    JOIN subscription_captures pc ON pc.order_id=po.id AND pc.payment_id=po.payment_id
    JOIN money_payments pp ON pp.id=pc.payment_id AND pp.external_id=pc.source_reference
    WHERE pg.business_id=o.business_id AND pg.source_kind='paid' AND pg.state='active'
      AND pg.recorded_by='verified-gateway' AND pg.source_reference='capture:'||pc.payment_id
      AND pg.anchor_at=g.anchor_at AND pg.ends_at<=g.starts_at
      AND po.id<>o.id AND po.provider_id=o.provider_id AND po.state='paid'
      AND po.offer_snapshot->>'plan'=o.offer_snapshot->>'plan'
      AND pc.paid_at<=v_paid_at AND pc.captured_rial=po.price_rial
      AND pp.state='paid' AND pp.purpose='subscription' AND pp.realm='provider'
      AND pp.actor_id=o.provider_id AND pp.amount=pc.captured_rial AND pp.booking_id IS NULL AND pp.quantity=0
   ), reachable(ends_at) AS (
    SELECT ends_at FROM prior_terms WHERE starts_at<=v_paid_at AND ends_at>v_paid_at
    UNION
    SELECT p.ends_at FROM prior_terms p JOIN reachable r ON p.starts_at=r.ends_at AND p.ends_at>r.ends_at
   ) SELECT 1 FROM reachable WHERE ends_at=g.starts_at
  ) THEN
   k:='subscription.renewed';
   title_text:='تمدید اشتراک ثبت شد';
  END IF;
  body_text:='برای دیدن وضعیت و مدت دسترسی، بخش اشتراک را باز کنید.';
 END IF;
 IF k IS NULL THEN RETURN NULL; END IF;
 INSERT INTO provider_notifications(provider_id,kind,title,body,href,event_key)
 VALUES(o.provider_id,k,title_text,body_text,'/provider/subscription/','subscription:order:'||o.id||':'||k)
 ON CONFLICT(event_key) DO NOTHING;
 RETURN NULL;
END $$;
CREATE CONSTRAINT TRIGGER subscription_payment_inbox_notice
 AFTER UPDATE OF state ON money_payments DEFERRABLE INITIALLY DEFERRED FOR EACH ROW
 WHEN (OLD.state IN ('ready','verifying','review') AND NEW.state IN ('paid','failed')
       AND OLD.state IS DISTINCT FROM NEW.state AND NEW.purpose='subscription')
 EXECUTE FUNCTION subscription_payment_inbox_notice();

-- Existing super-admin complimentary grant is a distinct, audited entitlement
-- operation. It grants no sale, debit, or promise of extra time. Do not query
-- private paid order/capture tables under the restricted staff role.
CREATE FUNCTION subscription_manual_inbox_notice() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE recipient bigint;
BEGIN
 IF NOT admin_source_access(ARRAY['super_admin']) OR
    NEW.recorded_by IS DISTINCT FROM current_setting('vaghty.admin_id',true) THEN RETURN NULL; END IF;
 SELECT b.owner_id INTO recipient
 FROM businesses b JOIN subscription_grants g ON g.business_id=b.id
 WHERE g.id=NEW.id AND g.source_kind='manual' AND g.policy_version='admin-pro-grant-v1'
   AND g.source_order_id IS NULL AND g.source_reference=g.id AND g.state='active'
   AND g.starts_at<=clock_timestamp() AND g.ends_at>clock_timestamp()
   AND g.recorded_by=NEW.recorded_by;
 IF recipient IS NULL THEN RETURN NULL; END IF;
 INSERT INTO provider_notifications(provider_id,kind,title,body,href,event_key)
 VALUES(recipient,'subscription.activated','دسترسی اشتراک ثبت شد',
  'برای دیدن وضعیت و مدت دسترسی، بخش اشتراک را باز کنید.',
  '/provider/subscription/','subscription:grant:'||NEW.id||':subscription.activated')
 ON CONFLICT(event_key) DO NOTHING;
 RETURN NULL;
END $$;
CREATE CONSTRAINT TRIGGER subscription_manual_inbox_notice
 AFTER INSERT ON subscription_grants DEFERRABLE INITIALLY DEFERRED FOR EACH ROW
 WHEN (NEW.source_kind='manual' AND NEW.policy_version='admin-pro-grant-v1' AND NEW.state='active')
 EXECUTE FUNCTION subscription_manual_inbox_notice();

-- Do not confer table or schema permissions. Preserve the installation's
-- current invoker context, with only built-ins and authoritative tables.
DO $$
DECLARE installation_schema text:=current_schema();
BEGIN
 EXECUTE format('ALTER FUNCTION %I.subscription_payment_inbox_notice() SET search_path TO pg_catalog,%I,pg_temp',installation_schema,installation_schema);
 EXECUTE format('ALTER FUNCTION %I.subscription_manual_inbox_notice() SET search_path TO pg_catalog,%I,pg_temp',installation_schema,installation_schema);
END $$;
