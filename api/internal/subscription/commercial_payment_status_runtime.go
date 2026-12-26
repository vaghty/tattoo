package subscription

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
)

// The exact immutable migration-098 function source, not a mutable function
// name alone, is part of the reader capability contract.
const commercialPaymentStatusProjectionBodySHA = "d6955065c555a1bcc4ee7e7893733087674ffaa7e5dc3557cd69695bb2c8be90"

var ErrCommercialPaymentStatusCapability = errors.New("commercial provider payment status reader capability is unavailable")

// VerifyCommercialPaymentStatusReader verifies the actual connected LOGIN and the
// fixed NOLOGIN capability. No privileges or policies are altered. Application
// schema checks intentionally do not claim a whole-cluster security audit.
func VerifyCommercialPaymentStatusReader(ctx context.Context, q CommercialProjectionQuerier, schema string) error {
	var body string
	var valid bool
	// Use explicit catalogue relations and a bound schema. No private table data
	// is read, and a missing row or insufficient visibility fails the check.
	e := q.QueryRow(ctx, `WITH ns AS (SELECT oid,nspname,nspowner FROM pg_catalog.pg_namespace WHERE nspname=$1),
 reader AS (SELECT * FROM pg_catalog.pg_roles WHERE rolname=current_user AND current_user=session_user),
 fn AS (SELECT p.*,n.nspname FROM pg_catalog.pg_proc p JOIN ns n ON n.oid=p.pronamespace WHERE p.proname='subscription_provider_payment_status_projection' AND p.proargtypes='25 17 25'::oidvector AND p.pronargdefaults=0),
 cap AS (SELECT r.* FROM pg_catalog.pg_roles r JOIN fn f ON r.oid=f.proowner),
 rel AS (SELECT c.* FROM pg_catalog.pg_class c JOIN ns n ON c.relnamespace=n.oid WHERE c.relkind IN ('r','p','v','m','f','S')),
 allowed(relname,cols) AS (VALUES
 ('auth_sessions',ARRAY['id','realm','provider_id','customer_id','access_hash','access_expires_at','expires_at','revoked_at']::text[]),
 ('subscription_orders',ARRAY['id','provider_id','payment_id','catalogue_version','offer_id','offer_snapshot','price_rial','policy_version','granted_bonus_months','campaign_snapshot','state']::text[]),
 ('money_payments',ARRAY['id','realm','actor_id','purpose','booking_id','quantity','amount','state','external_id','created_at','token','error_code']::text[]),
 ('subscription_offers',ARRAY['catalogue_version','offer_id','plan','paid_months','price_rial','potential_first_purchase_bonus_months']::text[]),
 ('subscription_commercial_orders',ARRAY['order_id','epoch','variant_id','payable_rial','paid_months','policy_version','commission_basis_points','promotion_id','promotion_revision']::text[]),
 ('subscription_promotion_reservations',ARRAY['order_id','provider_id','promotion_id','promotion_revision']::text[]),
 ('subscription_captures',ARRAY['order_id','payment_id','captured_rial','source_reference']::text[])
 ), expected_policy(relname,qual) AS (VALUES
 ('subscription_orders','true'),
 ('money_payments',$q$((realm = 'provider'::text) AND (purpose = 'subscription'::text))$q$),
 ('subscription_offers','true'),
 ('subscription_commercial_orders','true'),
 ('subscription_promotion_reservations','true'),
 ('subscription_captures','true')
 )
 SELECT f.prosrc,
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
  AND NOT EXISTS(SELECT 1 FROM allowed a LEFT JOIN rel x ON x.relname=a.relname WHERE x.oid IS NULL
   OR x.relkind<>'r'
   OR (a.relname='auth_sessions' AND x.relrowsecurity)
   OR (a.relname<>'auth_sessions' AND (NOT x.relrowsecurity OR NOT x.relforcerowsecurity)))
  AND NOT EXISTS(SELECT 1 FROM expected_policy ep JOIN rel x ON x.relname=ep.relname
   WHERE NOT EXISTS(SELECT 1 FROM pg_catalog.pg_policy p WHERE p.polrelid=x.oid AND p.polname='commercial_provider_payment_status_read' AND p.polroles=ARRAY[c.oid] AND p.polcmd='r' AND p.polpermissive AND p.polwithcheck IS NULL AND pg_catalog.regexp_replace(pg_catalog.pg_get_expr(p.polqual,p.polrelid),'[[:space:]]+',' ','g')=ep.qual))
  AND NOT EXISTS(SELECT 1 FROM expected_policy ep JOIN rel x ON x.relname=ep.relname JOIN pg_catalog.pg_policy p ON p.polrelid=x.oid
   WHERE p.polcmd IN ('r','*') AND NOT p.polpermissive AND (0::oid=ANY(p.polroles) OR c.oid=ANY(p.polroles)))
  AND NOT EXISTS(SELECT 1 FROM allowed a JOIN rel x ON x.relname=a.relname CROSS JOIN LATERAL unnest(a.cols) col(name)
   WHERE NOT EXISTS(SELECT 1 FROM pg_catalog.pg_attribute at WHERE at.attrelid=x.oid AND at.attname=col.name AND at.attnum>0 AND NOT at.attisdropped))
  AND NOT EXISTS(SELECT 1 FROM rel x JOIN pg_catalog.pg_attribute at ON at.attrelid=x.oid LEFT JOIN allowed a ON a.relname=x.relname
   WHERE x.relkind<>'S' AND at.attnum>0 AND NOT at.attisdropped
   AND (pg_catalog.has_column_privilege(c.oid,x.oid,at.attnum,'SELECT') IS DISTINCT FROM COALESCE(at.attname::text=ANY(a.cols),false)))
 ) FROM ns n CROSS JOIN reader r CROSS JOIN fn f CROSS JOIN cap c`, schema).Scan(&body, &valid)
	if e != nil || !valid {
		return ErrCommercialPaymentStatusCapability
	}
	hash := sha256.Sum256([]byte(body))
	if hex.EncodeToString(hash[:]) != commercialPaymentStatusProjectionBodySHA {
		return ErrCommercialPaymentStatusCapability
	}
	return nil
}
