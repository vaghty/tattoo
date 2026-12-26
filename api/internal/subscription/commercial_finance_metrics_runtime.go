package subscription

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
)

// The exact immutable migration-096 function source, not a mutable function
// name alone, is part of the reader capability contract.
const commercialFinanceMetricsBodySHA = "d74d8e7173418fcfd20b70b5d59581908cd7aa435e80b49da2064eed836cfe2f"

var ErrCommercialFinanceMetricsCapability = errors.New("commercial finance metrics reader capability is unavailable")

// VerifyCommercialFinanceMetricsReader verifies the actual connected LOGIN and the
// fixed NOLOGIN capability. No privileges or policies are altered. Application
// schema checks intentionally do not claim a whole-cluster security audit.
func VerifyCommercialFinanceMetricsReader(ctx context.Context, q CommercialProjectionQuerier, schema string) error {
	var body, viewBody string
	var valid bool
	// Use explicit catalogue relations and a bound schema. No private table data
	// is read, and a missing row or insufficient visibility fails the check.
	e := q.QueryRow(ctx, `WITH ns AS (SELECT oid,nspname,nspowner FROM pg_catalog.pg_namespace WHERE nspname=$1),
 reader AS (SELECT * FROM pg_catalog.pg_roles WHERE rolname=current_user AND current_user=session_user),
 fn AS (SELECT p.*,n.nspname FROM pg_catalog.pg_proc p JOIN ns n ON n.oid=p.pronamespace WHERE p.proname='subscription_finance_metrics_projection' AND p.proargtypes='25 17 17 20'::oidvector AND p.pronargdefaults=0),
 cap AS (SELECT r.* FROM pg_catalog.pg_roles r JOIN fn f ON r.oid=f.proowner),
 rel AS (SELECT c.* FROM pg_catalog.pg_class c JOIN ns n ON c.relnamespace=n.oid WHERE c.relkind IN ('r','p','v','m','f','S')),
 allowed(relname,cols) AS (VALUES
 ('admin_sessions',ARRAY['id','staff_id','token_hash','device_key','last_seen_at','expires_at','revoked_at']::text[]),
 ('admin_staff',ARRAY['id','active','role']::text[]),
 ('subscription_capture_journal_source',ARRAY['id','reference','amount']::text[]),
 ('subscription_orders',ARRAY['id','provider_id','business_id','payment_id','catalogue_version','offer_id','offer_snapshot','price_rial','policy_version','granted_bonus_months','campaign_snapshot','state']::text[]),
 ('money_payments',ARRAY['id','realm','actor_id','purpose','booking_id','quantity','amount','state','external_id']::text[]),
 ('subscription_offers',ARRAY['catalogue_version','offer_id','plan','paid_months','price_rial','potential_first_purchase_bonus_months']::text[]),
 ('subscription_commercial_orders',ARRAY['order_id','epoch','offer_id','offer_revision','variant_id','base_price_rial','payable_rial','paid_months','policy_version','commission_basis_points','promotion_id','promotion_revision']::text[]),
 ('subscription_promotion_reservations',ARRAY['order_id','provider_id','promotion_id','promotion_revision']::text[]),
 ('subscription_captures',ARRAY['order_id','payment_id','captured_rial','source_reference','paid_at']::text[]),
 ('subscription_grants',ARRAY['business_id','source_order_id','source_kind','state','starts_at','ends_at','months','policy_version']::text[])
 ), expected_policy(relname,qual) AS (VALUES
 ('subscription_orders','true'),
 ('money_payments',$q$((realm = 'provider'::text) AND (purpose = 'subscription'::text))$q$),
 ('subscription_offers','true'),
 ('subscription_commercial_orders','true'),
 ('subscription_promotion_reservations','true'),
 ('subscription_captures','true'),
 ('subscription_grants','true')
 ), v AS (SELECT x.* FROM rel x WHERE x.relname='subscription_capture_journal_source'), ledger AS (SELECT x.* FROM rel x WHERE x.relname='money_transfers')
 SELECT f.prosrc,pg_catalog.pg_get_viewdef(v.oid,false),
 (
  current_schema()=n.nspname AND r.rolcanlogin AND NOT r.rolsuper AND NOT r.rolbypassrls AND NOT r.rolcreatedb AND NOT r.rolcreaterole AND NOT r.rolreplication AND NOT r.rolinherit
  AND NOT c.rolcanlogin AND NOT c.rolsuper AND NOT c.rolbypassrls AND NOT c.rolcreatedb AND NOT c.rolcreaterole AND NOT c.rolreplication AND NOT c.rolinherit
  AND r.oid<>c.oid AND r.oid<>n.nspowner AND c.oid<>n.nspowner
  AND NOT EXISTS(SELECT 1 FROM pg_catalog.pg_auth_members m WHERE m.member IN(r.oid,c.oid) OR m.roleid IN(r.oid,c.oid))
  AND NOT pg_catalog.has_schema_privilege(r.oid,n.oid,'CREATE') AND NOT pg_catalog.has_schema_privilege(c.oid,n.oid,'CREATE')
  AND pg_catalog.has_schema_privilege(r.oid,n.oid,'USAGE') AND pg_catalog.has_schema_privilege(c.oid,n.oid,'USAGE')
  AND NOT pg_catalog.has_database_privilege(r.oid,current_database(),'CREATE') AND NOT pg_catalog.has_database_privilege(c.oid,current_database(),'CREATE')
  AND f.prosecdef AND f.provolatile='s' AND f.prokind='f' AND f.proretset AND f.prolang=(SELECT oid FROM pg_catalog.pg_language WHERE lanname='sql') AND pg_catalog.pg_get_function_result(f.oid)='TABLE(projection jsonb)'
  AND f.proconfig=ARRAY[pg_catalog.format('search_path=pg_catalog, %I, pg_temp',n.nspname)]
  AND pg_catalog.has_function_privilege(r.oid,f.oid,'EXECUTE')
  AND NOT EXISTS(SELECT 1 FROM pg_catalog.aclexplode(COALESCE(f.proacl,pg_catalog.acldefault('f',f.proowner))) a WHERE a.privilege_type='EXECUTE' AND (a.grantee NOT IN(r.oid,c.oid) OR (a.grantee=r.oid AND a.is_grantable)))
  AND NOT EXISTS(SELECT 1 FROM pg_catalog.pg_proc p WHERE p.pronamespace=n.oid AND p.oid<>f.oid AND (p.proowner IN(r.oid,c.oid) OR (p.prosecdef AND (pg_catalog.has_function_privilege(r.oid,p.oid,'EXECUTE') OR pg_catalog.has_function_privilege(c.oid,p.oid,'EXECUTE')))))
  AND NOT EXISTS(SELECT 1 FROM rel x WHERE x.relowner IN(r.oid,c.oid))
  AND NOT EXISTS(SELECT 1 FROM rel x WHERE x.relkind='S' AND (pg_catalog.has_sequence_privilege(r.oid,x.oid,'USAGE,SELECT,UPDATE') OR pg_catalog.has_sequence_privilege(c.oid,x.oid,'USAGE,SELECT,UPDATE')))
  AND NOT EXISTS(SELECT 1 FROM rel x WHERE x.relkind<>'S' AND (
   pg_catalog.has_table_privilege(r.oid,x.oid,'SELECT,INSERT,UPDATE,DELETE,TRUNCATE,REFERENCES,TRIGGER')
   OR pg_catalog.has_any_column_privilege(r.oid,x.oid,'SELECT,INSERT,UPDATE,REFERENCES')
   OR pg_catalog.has_table_privilege(c.oid,x.oid,'SELECT,INSERT,UPDATE,DELETE,TRUNCATE,REFERENCES,TRIGGER')
   OR pg_catalog.has_any_column_privilege(c.oid,x.oid,'INSERT,UPDATE,REFERENCES')))
  AND ledger.relkind='r' AND NOT ledger.relrowsecurity
  AND v.relkind='v' AND v.relowner=ledger.relowner AND v.reloptions=ARRAY['security_barrier=true']
  AND NOT EXISTS(SELECT 1 FROM pg_catalog.aclexplode(COALESCE(v.relacl,pg_catalog.acldefault('r',v.relowner))) a WHERE a.grantee<>v.relowner)
  AND NOT EXISTS(SELECT 1 FROM pg_catalog.pg_attribute at CROSS JOIN LATERAL pg_catalog.aclexplode(at.attacl) a
   WHERE at.attrelid=v.oid AND at.attnum>0 AND NOT at.attisdropped AND (a.grantee<>c.oid OR a.privilege_type<>'SELECT' OR a.is_grantable))
  AND NOT EXISTS(SELECT 1 FROM allowed a LEFT JOIN rel x ON x.relname=a.relname WHERE x.oid IS NULL
   OR (a.relname='subscription_capture_journal_source' AND x.relkind<>'v')
   OR (a.relname<>'subscription_capture_journal_source' AND x.relkind<>'r')
   OR (a.relname IN('admin_sessions','admin_staff') AND x.relrowsecurity)
   OR (a.relname NOT IN('admin_sessions','admin_staff','subscription_capture_journal_source') AND (NOT x.relrowsecurity OR NOT x.relforcerowsecurity)))
  AND NOT EXISTS(SELECT 1 FROM expected_policy ep JOIN rel x ON x.relname=ep.relname
   WHERE NOT EXISTS(SELECT 1 FROM pg_catalog.pg_policy p WHERE p.polrelid=x.oid AND p.polname='commercial_finance_metrics_read' AND p.polroles=ARRAY[c.oid] AND p.polcmd='r' AND p.polpermissive AND p.polwithcheck IS NULL AND pg_catalog.regexp_replace(pg_catalog.pg_get_expr(p.polqual,p.polrelid),'[[:space:]]+',' ','g')=ep.qual))
  AND NOT EXISTS(SELECT 1 FROM expected_policy ep JOIN rel x ON x.relname=ep.relname JOIN pg_catalog.pg_policy p ON p.polrelid=x.oid
   WHERE p.polcmd IN ('r','*') AND NOT p.polpermissive AND (0::oid=ANY(p.polroles) OR c.oid=ANY(p.polroles)))
  AND NOT EXISTS(SELECT 1 FROM allowed a JOIN rel x ON x.relname=a.relname CROSS JOIN LATERAL unnest(a.cols) col(name)
   WHERE NOT EXISTS(SELECT 1 FROM pg_catalog.pg_attribute at WHERE at.attrelid=x.oid AND at.attname=col.name AND at.attnum>0 AND NOT at.attisdropped))
  AND NOT EXISTS(SELECT 1 FROM rel x JOIN pg_catalog.pg_attribute at ON at.attrelid=x.oid LEFT JOIN allowed a ON a.relname=x.relname
   WHERE x.relkind<>'S' AND at.attnum>0 AND NOT at.attisdropped
   AND (pg_catalog.has_column_privilege(c.oid,x.oid,at.attnum,'SELECT') IS DISTINCT FROM COALESCE(at.attname::text=ANY(a.cols),false)))
 ) FROM ns n CROSS JOIN reader r CROSS JOIN fn f CROSS JOIN cap c CROSS JOIN v CROSS JOIN ledger`, schema).Scan(&body, &viewBody, &valid)
	if e != nil || !valid {
		return ErrCommercialFinanceMetricsCapability
	}
	hash := sha256.Sum256([]byte(body))
	viewHash := sha256.Sum256([]byte(viewBody))
	if hex.EncodeToString(hash[:]) != commercialFinanceMetricsBodySHA || hex.EncodeToString(viewHash[:]) != "ae1b3264bc270369279443f839b0b286b3716b062082c4b7fd65448c2e2c8ba4" {
		return ErrCommercialFinanceMetricsCapability
	}
	return nil
}
