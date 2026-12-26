-- Emergency stop of new dynamic-catalogue admissions only. Existing orders,
-- captures, policies, legacy switch, and public-catalogue marker are unchanged.
-- No grants issued; the admin runtime must be separately authorized.
ALTER TABLE subscription_dynamic_admission ADD COLUMN version bigint NOT NULL DEFAULT 1 CHECK(version>0);
CREATE FUNCTION subscription_dynamic_admission_version_guard() RETURNS trigger LANGUAGE plpgsql SET search_path FROM CURRENT AS $$
BEGIN
 IF NEW.singleton IS DISTINCT FROM OLD.singleton OR NEW.version IS DISTINCT FROM OLD.version THEN
  RAISE EXCEPTION 'dynamic admission version is server managed' USING ERRCODE='23514';
 END IF;
 IF NEW.enabled IS DISTINCT FROM OLD.enabled THEN
  NEW.version:=OLD.version+1;
 END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER subscription_dynamic_admission_version_guard BEFORE UPDATE ON subscription_dynamic_admission
 FOR EACH ROW EXECUTE FUNCTION subscription_dynamic_admission_version_guard();
-- Only an existing justified super-admin session can change this one row, and
-- the resulting flag must be false. Nothing here permits enabling sales.
CREATE POLICY commercial_admin_pause_dynamic_admission ON subscription_dynamic_admission
 FOR UPDATE USING(admin_source_access(ARRAY['super_admin']))
 WITH CHECK(admin_source_access(ARRAY['super_admin']) AND enabled=false);
