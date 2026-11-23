-- Run in a disposable database migrated through 046. No gateway calls.
\set ON_ERROR_STOP on
BEGIN;
INSERT INTO providers(public_id,phone_key,phone_cipher) VALUES ('fixture','x','x');
INSERT INTO businesses(id,owner_id,document) SELECT 'shop',id,'{}' FROM providers WHERE public_id='fixture';
INSERT INTO subscription_policy_versions(id,approved_gates,recorded_by) VALUES
 ('fixture','{"month_activation":true,"campaign":false,"refund":true,"commission":false,"transition":false,"negotiated":false,"attachments":false,"visual_release":false}','fixture');
UPDATE subscription_controls SET sales_enabled=true, policy_version='fixture';
CREATE TEMP VIEW legacy_quote AS
 SELECT b.id AS business_id,b.owner_id AS provider_id,o.catalogue_version,o.offer_id,o.price_rial,
        jsonb_build_object('id',o.offer_id,'catalogue_version',o.catalogue_version,'plan',o.plan,'paid_months',o.paid_months,
          'price_rial',o.price_rial::text,'potential_first_purchase_bonus_months',o.potential_first_purchase_bonus_months) AS snapshot
 FROM businesses b CROSS JOIN subscription_offers o WHERE b.id='shop' AND o.offer_id='basic-1m';
INSERT INTO subscription_orders(id,business_id,provider_id,catalogue_version,offer_id,price_rial,offer_snapshot,policy_version)
 SELECT 'old',business_id,provider_id,catalogue_version,offer_id,price_rial,snapshot,'fixture' FROM legacy_quote;
INSERT INTO money_payments(id,realm,actor_id,purpose,amount,state) SELECT 'payment','provider',provider_id,'subscription',price_rial,'ready' FROM legacy_quote;
UPDATE subscription_orders SET payment_id='payment' WHERE id='old';
COMMIT;
\ir ../api/migrations/047_close_paid_basic_sales.sql
BEGIN;
UPDATE money_payments SET state='paid',external_id='fixture-source' WHERE id='payment';
INSERT INTO subscription_captures(order_id,payment_id,source_reference,captured_rial,paid_at)
 SELECT id,payment_id,'fixture-source',price_rial,clock_timestamp() FROM subscription_orders WHERE id='old';
INSERT INTO subscription_first_sales(business_id,order_id) VALUES ('shop','old');
UPDATE subscription_orders SET state='paid' WHERE id='old';
COMMIT;
DO $test$
BEGIN
 IF NOT EXISTS(SELECT 1 FROM subscription_orders o JOIN subscription_captures c ON c.order_id=o.id
  JOIN legacy_quote q ON o.offer_snapshot=q.snapshot WHERE o.state='paid' AND o.business_id='shop'
  AND c.captured_rial=3300000 AND c.payment_id='payment') THEN
  RAISE EXCEPTION 'historical receipt missing';
 END IF;
 BEGIN
  INSERT INTO subscription_orders(id,business_id,provider_id,catalogue_version,offer_id,price_rial,offer_snapshot,policy_version)
   SELECT 'new',business_id,provider_id,catalogue_version,offer_id,price_rial,snapshot,'fixture' FROM legacy_quote;
  RAISE EXCEPTION 'new retired order admitted';
 EXCEPTION WHEN check_violation THEN
  IF SQLERRM <> 'retired subscription catalogue' THEN RAISE; END IF;
 END;
END
$test$;
