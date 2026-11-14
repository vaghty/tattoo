-- Additive staff enrollment and production source-table isolation.
ALTER TABLE admin_staff ADD COLUMN mfa_enrolled boolean NOT NULL DEFAULT true;
ALTER TABLE admin_staff ADD COLUMN version bigint NOT NULL DEFAULT 1;
CREATE TABLE marketing_agents (
 staff_id text PRIMARY KEY REFERENCES admin_staff(id),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE TABLE marketing_agent_businesses (
 business_id text PRIMARY KEY REFERENCES businesses(id),
 staff_id text NOT NULL REFERENCES marketing_agents(staff_id),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX marketing_agent_businesses_owner ON marketing_agent_businesses(staff_id);
-- Invoker security, fixed schema selected by the migration. No SECURITY DEFINER
-- bypass; the dedicated staff role is not a table owner or BYPASSRLS role.
CREATE FUNCTION admin_source_access(allowed_roles text[]) RETURNS boolean LANGUAGE plpgsql STABLE SET search_path FROM CURRENT AS $$
 BEGIN
 IF current_setting('vaghty.realm',true) IS DISTINCT FROM 'admin' OR current_setting('vaghty.admin_justified',true) IS DISTINCT FROM 'on' THEN RETURN false; END IF;
 RETURN EXISTS(SELECT 1 FROM admin_staff u JOIN admin_sessions s ON s.staff_id=u.id
 WHERE u.id=current_setting('vaghty.admin_id',true)
 AND s.id=current_setting('vaghty.admin_session',true)
 AND u.active AND u.role=ANY(allowed_roles) AND s.revoked_at IS NULL
 AND s.expires_at>statement_timestamp() AND s.last_seen_at>statement_timestamp()-interval '5 minutes');
 END
$$;
DO $$
DECLARE t text; allowed text[];
BEGIN
 FOREACH t IN ARRAY ARRAY['businesses','providers','customers','appointments','shop_events','sms_notices','sms_notification_events','money_payments','money_outgoing'] LOOP
   allowed:=CASE
    WHEN t IN ('money_payments','money_outgoing') THEN ARRAY['super_admin','finance','analyst','operations']
    WHEN t IN ('sms_notices','sms_notification_events') THEN ARRAY['super_admin','support','operations']
    WHEN t='shop_events' THEN ARRAY['super_admin','support','operations','verification','finance','trust']
    ELSE ARRAY['super_admin','support','operations','verification','analyst'] END;
   EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY',t);
   EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY',t);
   EXECUTE format('CREATE POLICY admin_source_read ON %I FOR SELECT USING(admin_source_access(%L::text[]))',t,allowed);
 END LOOP;
 FOREACH t IN ARRAY ARRAY['businesses','providers','customers','appointments','shop_events'] LOOP
   EXECUTE format('CREATE POLICY admin_source_write ON %I FOR ALL USING(admin_source_access(ARRAY[''super_admin''])) WITH CHECK(admin_source_access(ARRAY[''super_admin'']))',t);
 END LOOP;
END $$;
ALTER TABLE marketing_agents ENABLE ROW LEVEL SECURITY;
ALTER TABLE marketing_agents FORCE ROW LEVEL SECURITY;
CREATE POLICY agent_read ON marketing_agents FOR SELECT USING(
 admin_source_access(ARRAY['super_admin']) OR (admin_source_access(ARRAY['marketing_agent']) AND staff_id=current_setting('vaghty.admin_id',true)));
CREATE POLICY agent_manage ON marketing_agents FOR ALL USING(admin_source_access(ARRAY['super_admin'])) WITH CHECK(admin_source_access(ARRAY['super_admin']));
ALTER TABLE marketing_agent_businesses ENABLE ROW LEVEL SECURITY;
ALTER TABLE marketing_agent_businesses FORCE ROW LEVEL SECURITY;
CREATE POLICY agent_business_read ON marketing_agent_businesses FOR SELECT USING(
 admin_source_access(ARRAY['super_admin']) OR (admin_source_access(ARRAY['marketing_agent']) AND staff_id=current_setting('vaghty.admin_id',true)));
CREATE POLICY agent_business_manage ON marketing_agent_businesses FOR ALL USING(admin_source_access(ARRAY['super_admin'])) WITH CHECK(admin_source_access(ARRAY['super_admin']));

CREATE POLICY provider_workspace_read ON businesses FOR SELECT USING(current_setting('vaghty.realm',true)='provider' AND owner_id::text=current_setting('vaghty.provider_id',true));
-- Preserve provider-scoped subscription row locking and ownership checks.
CREATE POLICY provider_workspace_lock ON businesses FOR UPDATE USING(current_setting('vaghty.realm',true)='provider' AND owner_id::text=current_setting('vaghty.provider_id',true)) WITH CHECK(current_setting('vaghty.realm',true)='provider' AND owner_id::text=current_setting('vaghty.provider_id',true));
CREATE POLICY provider_identity_read ON providers FOR SELECT USING(current_setting('vaghty.realm',true)='provider' AND id::text=current_setting('vaghty.provider_id',true));
CREATE POLICY provider_payment_read ON money_payments FOR SELECT USING(current_setting('vaghty.realm',true)='provider' AND realm='provider' AND actor_id::text=current_setting('vaghty.provider_id',true));
