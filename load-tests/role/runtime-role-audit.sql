-- Read-only conformance inventory for an approved disposable local runtime LOGIN.
-- No roles/policies/grants changed. Must execute directly as runtime role.
SELECT current_user AS actual_current_user,
       session_user AS actual_session_user,
       r.rolsuper,r.rolbypassrls,r.rolcreatedb,r.rolcreaterole,r.rolreplication,r.rolinherit,r.rolcanlogin
FROM pg_roles r WHERE r.rolname=session_user;

-- Ownership/membership is a critical failure even if role flags are false.
SELECT c.relname,c.relrowsecurity,c.relforcerowsecurity,
       pg_get_userbyid(c.relowner) AS owner,
       pg_has_role(session_user,c.relowner,'MEMBER') AS runtime_member_of_owner
FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace
WHERE n.nspname=current_schema() AND c.relname IN
 ('businesses','providers','customers','appointments','shop_events','sms_notices',
  'sms_notification_events','money_payments','money_outgoing')
ORDER BY c.relname;

-- Verify this scoped login has no membership of an admin or migration role.
SELECT granted.rolname AS membership
FROM pg_roles granted
WHERE granted.rolname<>session_user
  AND pg_has_role(session_user,granted.oid,'MEMBER')
ORDER BY granted.rolname;

-- Enumerate actual allowed table/column grants without querying private rows.
SELECT table_schema,table_name,privilege_type
FROM information_schema.role_table_grants
WHERE grantee=session_user AND table_schema=current_schema()
ORDER BY table_name,privilege_type;
SELECT table_schema,table_name,column_name,privilege_type
FROM information_schema.role_column_grants
WHERE grantee=session_user AND table_schema=current_schema()
ORDER BY table_name,column_name,privilege_type;

-- Scope must be neutral on checkout outside an authorized transaction.
SELECT nullif(current_setting('vaghty.realm',true),'') IS NULL AS neutral_realm,
       nullif(current_setting('vaghty.provider_id',true),'') IS NULL AS neutral_provider,
       nullif(current_setting('vaghty.admin_id',true),'') IS NULL AS neutral_admin;

-- Effective privileges (including PUBLIC and any inherited membership), not
-- merely grants named to this login. The fixture's declared allowlist is the
-- comparator; do not broaden access to satisfy a checker.
SELECT current_schema() AS schema,
       has_schema_privilege(session_user,current_schema(),'USAGE') AS usage_allowed,
       has_schema_privilege(session_user,current_schema(),'CREATE') AS create_allowed;
SELECT c.relname,
       has_table_privilege(session_user,c.oid,'SELECT') AS table_select_allowed,
       has_table_privilege(session_user,c.oid,'INSERT') AS insert_allowed,
       has_table_privilege(session_user,c.oid,'UPDATE') AS update_allowed,
       has_table_privilege(session_user,c.oid,'DELETE') AS delete_allowed,
       has_table_privilege(session_user,c.oid,'TRUNCATE') AS truncate_allowed,
       has_table_privilege(session_user,c.oid,'TRIGGER') AS trigger_allowed,
       has_table_privilege(session_user,c.oid,'SELECT WITH GRANT OPTION') AS select_grant_allowed
FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace
WHERE n.nspname=current_schema() AND c.relname IN
 ('businesses','providers','customers','appointments','shop_events','sms_notices',
  'sms_notification_events','money_payments','money_outgoing','admin_staff','admin_sessions',
  'auth_sessions','auth_refresh_tokens','otp_challenges','notification_preferences')
ORDER BY c.relname;
SELECT c.relname,a.attname,has_column_privilege(session_user,c.oid,a.attnum,'SELECT') AS effective_column_select
FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace
JOIN pg_attribute a ON a.attrelid=c.oid AND a.attnum>0 AND NOT a.attisdropped
WHERE n.nspname=current_schema() AND c.relname IN ('businesses','providers','customers')
ORDER BY c.relname,a.attnum;
