ALTER TABLE providers ADD COLUMN account_kind text NOT NULL DEFAULT 'business' CHECK(account_kind IN ('business','agent_wallet'));
-- Dedicated financial identities keep agent earnings separate from shop income.
ALTER TABLE marketing_agents ADD COLUMN wallet_provider_id bigint UNIQUE REFERENCES providers(id);
CREATE TABLE marketing_referral_codes (
 code text PRIMARY KEY CHECK(code ~ '^[a-z0-9][a-z0-9_-]{3,39}$'),
 staff_id text NOT NULL REFERENCES marketing_agents(staff_id),
 active boolean NOT NULL DEFAULT true,
 created_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE TABLE marketing_referral_claims (
 provider_id bigint PRIMARY KEY REFERENCES providers(id),
 code text NOT NULL REFERENCES marketing_referral_codes(code),
 staff_id text NOT NULL REFERENCES marketing_agents(staff_id),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE TRIGGER marketing_referral_claim_immutable BEFORE UPDATE OR DELETE ON marketing_referral_claims FOR EACH ROW EXECUTE FUNCTION prevent_audit_mutation();
ALTER TABLE marketing_referral_codes ENABLE ROW LEVEL SECURITY;
ALTER TABLE marketing_referral_codes FORCE ROW LEVEL SECURITY;
CREATE POLICY referral_self ON marketing_referral_codes FOR ALL USING(admin_source_access(ARRAY['super_admin']) OR staff_id=current_setting('vaghty.admin_id',true) AND admin_source_access(ARRAY['marketing_agent'])) WITH CHECK(admin_source_access(ARRAY['super_admin']) OR staff_id=current_setting('vaghty.admin_id',true) AND admin_source_access(ARRAY['marketing_agent']));
CREATE TABLE marketing_commissions (
 order_id text PRIMARY KEY REFERENCES subscription_orders(id),
 staff_id text NOT NULL REFERENCES marketing_agents(staff_id),
 wallet_provider_id bigint NOT NULL REFERENCES providers(id),
 amount_rial bigint NOT NULL CHECK(amount_rial>0 AND amount_rial%10=0),
 reversed_rial bigint NOT NULL DEFAULT 0 CHECK(reversed_rial>=0 AND reversed_rial<=amount_rial),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
ALTER TABLE money_payments DROP CONSTRAINT money_payments_purpose_check;
ALTER TABLE money_payments ADD CONSTRAINT money_payments_purpose_check CHECK(purpose IN ('topup','booking','settlement','sms','subscription'));
ALTER TABLE marketing_referral_claims ENABLE ROW LEVEL SECURITY;
ALTER TABLE marketing_referral_claims FORCE ROW LEVEL SECURITY;
CREATE POLICY referral_claim_admin ON marketing_referral_claims FOR SELECT USING(admin_source_access(ARRAY['super_admin']));
CREATE FUNCTION bind_business_referral() RETURNS trigger LANGUAGE plpgsql SET search_path FROM CURRENT AS $$
BEGIN
 INSERT INTO marketing_agent_businesses(business_id,staff_id)
 SELECT NEW.id,c.staff_id FROM marketing_referral_claims c JOIN admin_staff u ON u.id=c.staff_id WHERE c.provider_id=NEW.owner_id AND u.active
 ON CONFLICT(business_id) DO NOTHING;
 RETURN NEW;
END $$;
CREATE TRIGGER business_referral_binding AFTER INSERT ON businesses FOR EACH ROW EXECUTE FUNCTION bind_business_referral();
ALTER TABLE money_kyc ENABLE ROW LEVEL SECURITY;
ALTER TABLE money_kyc FORCE ROW LEVEL SECURITY;
CREATE POLICY admin_agent_kyc ON money_kyc FOR ALL USING(admin_source_access(ARRAY['super_admin'])) WITH CHECK(admin_source_access(ARRAY['super_admin']));
