ALTER TABLE money_kyc DROP CONSTRAINT money_kyc_state_check,
 ADD CONSTRAINT money_kyc_state_check CHECK (state IN ('pending','mobile_verified','verified','rejected','review')),
 ADD CONSTRAINT money_kyc_shahkar CHECK (state <> 'mobile_verified' OR coalesce(checks->>'mobile','')='matched');
