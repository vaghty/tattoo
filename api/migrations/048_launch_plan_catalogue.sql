-- Extend the immutable catalogue without switching checkout controls.
ALTER TABLE subscription_offers
 DROP CONSTRAINT subscription_offers_plan_check,
 DROP CONSTRAINT subscription_offers_paid_months_check,
 DROP CONSTRAINT subscription_offers_price_rial_check,
 DROP CONSTRAINT subscription_offers_check,
 ADD CONSTRAINT subscription_offer_version_terms CHECK (
   (catalogue_version = 'basic-pro-2026-11-21-v1'
    AND potential_first_purchase_bonus_months = 0
    AND ((offer_id = 'basic-free' AND plan = 'basic' AND paid_months = 0 AND price_rial = 0)
      OR (offer_id = 'pro-monthly-v1' AND plan = 'pro' AND paid_months = 1 AND price_rial = 9900000)))
   OR (catalogue_version <> 'basic-pro-2026-11-21-v1' AND plan = 'basic'
       AND paid_months IN (1,3,6,12) AND price_rial > 0 AND price_rial % 10 = 0
       AND potential_first_purchase_bonus_months = paid_months)
 );

INSERT INTO subscription_catalogue_versions(id) VALUES ('basic-pro-2026-11-21-v1');
INSERT INTO subscription_offers(catalogue_version,offer_id,plan,paid_months,price_rial,potential_first_purchase_bonus_months)
VALUES ('basic-pro-2026-11-21-v1','basic-free','basic',0,0,0),
       ('basic-pro-2026-11-21-v1','pro-monthly-v1','pro',1,9900000,0);
