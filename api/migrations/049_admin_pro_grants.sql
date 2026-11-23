-- Isolated policy for complimentary access. Never selected by checkout controls.
INSERT INTO subscription_policy_versions(id,approved_gates,recorded_by)
VALUES ('admin-pro-grant-v1','{"month_activation":true,"refund":true,"campaign":false,"commission":false,"transition":false,"negotiated":false,"attachments":false,"visual_release":false}','migration:049');

CREATE POLICY admin_pro_policy_read ON subscription_policy_versions FOR SELECT
 USING (id='admin-pro-grant-v1' AND admin_source_access(ARRAY['super_admin']));
CREATE POLICY admin_pro_grant_read ON subscription_grants FOR SELECT
 USING (admin_source_access(ARRAY['super_admin']));
CREATE POLICY admin_pro_grant_insert ON subscription_grants FOR INSERT
 WITH CHECK (admin_source_access(ARRAY['super_admin']) AND source_kind='manual'
 AND policy_version='admin-pro-grant-v1' AND source_order_id IS NULL
 AND state='active' AND recorded_by=current_setting('vaghty.admin_id',true)
 AND starts_at<=statement_timestamp() AND ends_at>statement_timestamp());
