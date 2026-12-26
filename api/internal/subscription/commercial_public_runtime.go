package subscription

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
)

// The exact immutable migration-100 function source, not a mutable function
// name alone, is part of the reader capability contract.
const commercialPublicProjectionBodySHA = "0cdbef7f44b196be3764e5aa99ebd65773b8d65c367f945f7d62b3d7c6ae89dc"

var ErrCommercialPublicCapability = errors.New("commercial public catalogue reader capability is unavailable")

// VerifyCommercialPublicReader verifies the actual connected LOGIN and the
// fixed NOLOGIN capability. No privileges or policies are altered. Application
// schema checks intentionally do not claim a whole-cluster security audit.
func VerifyCommercialPublicReader(ctx context.Context, q CommercialProjectionQuerier, schema string) error {
	var body string
	var valid bool
	// Use explicit catalogue relations and a bound schema. No private table data
	// is read, and a missing row or insufficient visibility fails the check.
	e := q.QueryRow(ctx, `WITH ns AS (SELECT oid,nspname,nspowner FROM pg_catalog.pg_namespace WHERE nspname=$1),
 reader AS (SELECT * FROM pg_catalog.pg_roles WHERE rolname=current_user AND current_user=session_user),
 fn AS (SELECT p.*,n.nspname FROM pg_catalog.pg_proc p JOIN ns n ON n.oid=p.pronamespace WHERE p.proname='subscription_public_catalogue_projection' AND p.pronargs=0),
 cap AS (SELECT r.* FROM pg_catalog.pg_roles r JOIN fn f ON r.oid=f.proowner),
 rel AS (SELECT c.* FROM pg_catalog.pg_class c JOIN ns n ON c.relnamespace=n.oid WHERE c.relkind IN ('r','p','v','m','f','S')),
 allowed(relname,cols) AS (VALUES
 ('subscription_dynamic_public_catalogue',ARRAY['singleton','visible']::text[]),
 ('subscription_commercial_offers',ARRAY['id','current_revision','state','scheduled_revision','scheduled_starts_at']),
 ('subscription_commercial_publications',ARRAY['offer_id','revision','variant_id']),
 ('subscription_commercial_revisions',ARRAY['offer_id','revision','plan','paid_months','base_price_rial','name','description','recommended','display_priority','starts_at','ends_at']),
 ('subscription_commercial_promotion_publications',ARRAY['promotion_id','revision','offer_id','offer_revision','state','variant_id','payable_rial','starts_at','ends_at']),
 ('subscription_commercial_promotion_revisions',ARRAY['promotion_id','revision','label','ends_at','starts_at','eligibility','total_limit','per_account_limit'])
 ), expected_policy(relname,qual) AS (VALUES
 ('subscription_dynamic_public_catalogue','singleton'),
 ('subscription_commercial_offers',$policy$(state = 'active'::text)$policy$),
 ('subscription_commercial_publications',$policy$(EXISTS ( SELECT 1 FROM subscription_commercial_offers o WHERE ((o.id = subscription_commercial_publications.offer_id) AND ( CASE WHEN (o.scheduled_starts_at <= statement_timestamp()) THEN o.scheduled_revision ELSE o.current_revision END = subscription_commercial_publications.revision) AND (o.state = 'active'::text))))$policy$),
 ('subscription_commercial_revisions',$policy$((starts_at <= statement_timestamp()) AND ((ends_at IS NULL) OR (statement_timestamp() < ends_at)) AND (EXISTS ( SELECT 1 FROM subscription_commercial_publications p WHERE ((p.offer_id = subscription_commercial_revisions.offer_id) AND (p.revision = subscription_commercial_revisions.revision)))))$policy$),
 ('subscription_commercial_promotion_publications',$policy$((state = 'published'::text) AND (starts_at <= statement_timestamp()) AND (statement_timestamp() < ends_at) AND (EXISTS ( SELECT 1 FROM subscription_commercial_offers o WHERE ((o.id = subscription_commercial_promotion_publications.offer_id) AND ( CASE WHEN (o.scheduled_starts_at <= statement_timestamp()) THEN o.scheduled_revision ELSE o.current_revision END = subscription_commercial_promotion_publications.offer_revision) AND (o.state = 'active'::text)))))$policy$),
 ('subscription_commercial_promotion_revisions',$policy$((eligibility = 'all'::text) AND (total_limit IS NULL) AND (per_account_limit IS NULL) AND (starts_at <= statement_timestamp()) AND (statement_timestamp() < ends_at) AND (EXISTS ( SELECT 1 FROM subscription_commercial_promotion_publications p WHERE ((p.promotion_id = subscription_commercial_promotion_revisions.promotion_id) AND (p.revision = subscription_commercial_promotion_revisions.revision)))))$policy$)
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
  AND f.prosecdef AND f.provolatile='s' AND f.prokind='f' AND f.proretset AND f.prolang=(SELECT oid FROM pg_catalog.pg_language WHERE lanname='sql') AND pg_catalog.pg_get_function_result(f.oid)='TABLE(visible boolean, terms jsonb)'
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
  AND NOT EXISTS(SELECT 1 FROM allowed a LEFT JOIN rel x ON x.relname=a.relname WHERE x.oid IS NULL OR NOT x.relrowsecurity OR NOT x.relforcerowsecurity)
  AND NOT EXISTS(SELECT 1 FROM expected_policy ep JOIN rel x ON x.relname=ep.relname
   WHERE NOT EXISTS(SELECT 1 FROM pg_catalog.pg_policy p WHERE p.polrelid=x.oid AND p.polname='commercial_public_projection_read' AND p.polroles=ARRAY[c.oid] AND p.polcmd='r' AND p.polpermissive AND p.polwithcheck IS NULL AND pg_catalog.regexp_replace(pg_catalog.pg_get_expr(p.polqual,p.polrelid),'[[:space:]]+',' ','g')=ep.qual))
  AND NOT EXISTS(SELECT 1 FROM expected_policy ep JOIN rel x ON x.relname=ep.relname WHERE ep.relname<>'subscription_dynamic_public_catalogue'
   AND NOT EXISTS(SELECT 1 FROM pg_catalog.pg_policy p WHERE p.polrelid=x.oid AND p.polname='commercial_admin_read' AND p.polroles=ARRAY[0::oid] AND p.polcmd='r' AND p.polpermissive AND p.polwithcheck IS NULL AND pg_catalog.pg_get_expr(p.polqual,p.polrelid)=$policy$admin_source_access(ARRAY['super_admin'::text])$policy$))
  AND NOT EXISTS(SELECT 1 FROM expected_policy ep JOIN rel x ON x.relname=ep.relname JOIN pg_catalog.pg_policy p ON p.polrelid=x.oid
   WHERE p.polcmd IN ('r','*') AND (0::oid=ANY(p.polroles) OR c.oid=ANY(p.polroles))
   AND NOT ((p.polname='commercial_public_projection_read' AND p.polroles=ARRAY[c.oid] AND p.polcmd='r' AND p.polpermissive) OR (ep.relname<>'subscription_dynamic_public_catalogue' AND p.polname='commercial_admin_read' AND p.polroles=ARRAY[0::oid] AND p.polcmd='r' AND p.polpermissive)))
  AND NOT EXISTS(SELECT 1 FROM allowed a JOIN rel x ON x.relname=a.relname CROSS JOIN LATERAL unnest(a.cols) col(name)
   WHERE NOT EXISTS(SELECT 1 FROM pg_catalog.pg_attribute at WHERE at.attrelid=x.oid AND at.attname=col.name AND at.attnum>0 AND NOT at.attisdropped))
  AND NOT EXISTS(SELECT 1 FROM rel x JOIN pg_catalog.pg_attribute at ON at.attrelid=x.oid LEFT JOIN allowed a ON a.relname=x.relname
   WHERE x.relkind<>'S' AND at.attnum>0 AND NOT at.attisdropped
   AND (pg_catalog.has_column_privilege(c.oid,x.oid,at.attnum,'SELECT') IS DISTINCT FROM COALESCE(at.attname::text=ANY(a.cols),false)))
 ) FROM ns n CROSS JOIN reader r CROSS JOIN fn f CROSS JOIN cap c`, schema).Scan(&body, &valid)
	if e != nil || !valid {
		return ErrCommercialPublicCapability
	}
	hash := sha256.Sum256([]byte(body))
	if hex.EncodeToString(hash[:]) != commercialPublicProjectionBodySHA {
		return ErrCommercialPublicCapability
	}
	return nil
}
