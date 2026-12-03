-- Add new immutable Pro terms and attribution evidence. Historical Basic
-- snapshots, grants, first-sale records and unsettled orders stay untouched.
ALTER TABLE subscription_offers DROP CONSTRAINT subscription_offer_version_terms;
ALTER TABLE subscription_offers ADD CONSTRAINT subscription_offer_version_terms CHECK (
 (catalogue_version='basic-pro-2026-11-21-v1' AND potential_first_purchase_bonus_months=0 AND
  ((offer_id='basic-free' AND plan='basic' AND paid_months=0 AND price_rial=0) OR
   (offer_id='pro-monthly-v1' AND plan='pro' AND paid_months=1 AND price_rial=9900000)))
 OR (catalogue_version='basic-pro-2026-12-03-v1' AND potential_first_purchase_bonus_months=0 AND
  ((offer_id='basic-free' AND plan='basic' AND paid_months=0 AND price_rial=0) OR
   (plan='pro' AND paid_months IN (1,3,6,9,12,24)
    AND offer_id='pro-'||paid_months||'m-v1' AND price_rial=9900000::bigint*paid_months)))
 OR (catalogue_version NOT IN ('basic-pro-2026-11-21-v1','basic-pro-2026-12-03-v1')
     AND plan='basic' AND paid_months IN (1,3,6,12) AND price_rial>0 AND price_rial%10=0
     AND potential_first_purchase_bonus_months=paid_months)
);

INSERT INTO subscription_catalogue_versions(id) VALUES ('basic-pro-2026-12-03-v1');
INSERT INTO subscription_offers(catalogue_version,offer_id,plan,paid_months,price_rial,potential_first_purchase_bonus_months)
VALUES ('basic-pro-2026-12-03-v1','basic-free','basic',0,0,0);
INSERT INTO subscription_offers(catalogue_version,offer_id,plan,paid_months,price_rial,potential_first_purchase_bonus_months)
SELECT 'basic-pro-2026-12-03-v1','pro-'||months||'m-v1','pro',months,9900000::bigint*months,0
FROM unnest(ARRAY[1,3,6,9,12,24]) AS terms(months);

INSERT INTO subscription_policy_versions(id,approved_gates,recorded_by)
VALUES ('pro-commerce-2026-12-03-v1',
        '{"month_activation":true,"refund":true,"commission":true,"campaign":false,"transition":false,"negotiated":false,"attachments":false,"visual_release":true}',
        'migration:053');
-- Leave the existing controls unchanged. Operators must select the seeded
-- catalogue/policy explicitly after staging and financial acceptance.

ALTER TABLE subscription_orders ADD CONSTRAINT subscription_order_account_key UNIQUE(id,provider_id);
CREATE UNIQUE INDEX subscription_one_unresolved_pro_order
 ON subscription_orders(provider_id)
 WHERE catalogue_version='basic-pro-2026-12-03-v1' AND state IN ('awaiting_payment','review');
ALTER TABLE marketing_referral_codes ADD CONSTRAINT marketing_referral_code_owner_key UNIQUE(code,staff_id);

CREATE TABLE subscription_checkout_attribution (
 order_id text PRIMARY KEY REFERENCES subscription_orders(id),
 staff_id text NOT NULL REFERENCES marketing_agents(staff_id),
 code text NOT NULL,
 source text NOT NULL CHECK(source IN ('invite','code')),
 recorded_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 FOREIGN KEY(code,staff_id) REFERENCES marketing_referral_codes(code,staff_id),
 UNIQUE(order_id,staff_id)
);
CREATE TRIGGER subscription_checkout_attribution_immutable
 BEFORE UPDATE OR DELETE ON subscription_checkout_attribution FOR EACH ROW EXECUTE FUNCTION prevent_audit_mutation();

CREATE TABLE subscription_account_first_sales (
 provider_id bigint PRIMARY KEY REFERENCES providers(id),
 order_id text NOT NULL UNIQUE REFERENCES subscription_captures(order_id),
 claimed_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 FOREIGN KEY(order_id,provider_id) REFERENCES subscription_orders(id,provider_id)
);
-- Old direct/attributed captures count. Date order and stable ID make the
-- representative deterministic if legacy duplicate records ever existed.
INSERT INTO subscription_account_first_sales(provider_id,order_id,claimed_at)
SELECT DISTINCT ON (o.provider_id) o.provider_id,o.id,c.paid_at
FROM subscription_orders o JOIN subscription_captures c ON c.order_id=o.id
WHERE o.state='paid'
ORDER BY o.provider_id,c.paid_at,o.id;
CREATE TRIGGER subscription_account_first_immutable
 BEFORE UPDATE OR DELETE ON subscription_account_first_sales FOR EACH ROW EXECUTE FUNCTION prevent_audit_mutation();

-- A marketer can accrue without a payout-enabled wallet. Existing
-- marketing_commissions remains the record of a transfer that actually posted.
CREATE TABLE marketing_pro_commission_accruals (
 order_id text PRIMARY KEY REFERENCES subscription_account_first_sales(order_id),
 staff_id text NOT NULL REFERENCES marketing_agents(staff_id),
 amount_rial bigint NOT NULL CHECK(amount_rial>0 AND amount_rial%10=0),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 FOREIGN KEY(order_id,staff_id) REFERENCES subscription_checkout_attribution(order_id,staff_id)
);
CREATE INDEX marketing_pro_accrual_staff ON marketing_pro_commission_accruals(staff_id,created_at,order_id);
CREATE TRIGGER marketing_pro_accrual_immutable
 BEFORE UPDATE OR DELETE ON marketing_pro_commission_accruals FOR EACH ROW EXECUTE FUNCTION prevent_audit_mutation();

ALTER TABLE subscription_checkout_attribution ENABLE ROW LEVEL SECURITY;
ALTER TABLE subscription_checkout_attribution FORCE ROW LEVEL SECURITY;
ALTER TABLE subscription_account_first_sales ENABLE ROW LEVEL SECURITY;
ALTER TABLE subscription_account_first_sales FORCE ROW LEVEL SECURITY;
ALTER TABLE marketing_pro_commission_accruals ENABLE ROW LEVEL SECURITY;
ALTER TABLE marketing_pro_commission_accruals FORCE ROW LEVEL SECURITY;
