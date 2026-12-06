package admin

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"vaghty.com/barbers/internal/postgres"
	"vaghty.com/barbers/internal/shop"
)

type Query struct {
	Search, Status, Cursor, Entity, From, To, Priority, Owner string
	Limit                                                     int
}
type List struct {
	Items []json.RawMessage `json:"items"`
	Total int               `json:"total"`
	Next  string            `json:"next_cursor"`
	AsOf  time.Time         `json:"as_of"`
}

func (q *Query) validate() error {
	if q.Limit == 0 {
		q.Limit = 20
	}
	if q.Limit < 1 || q.Limit > 100 || len(q.Search) > 240 || len(q.Cursor) > 80 || len(q.Entity) > 80 || len(q.Status) > 40 || len(q.Owner) > 40 || len(q.Priority) > 20 {
		return ErrInvalid
	}
	return nil
}
func dateRange(q Query) (from, to *time.Time, err error) {
	if q.From != "" {
		t, e := time.ParseInLocation("2006-01-02", q.From, shop.Tehran)
		if e != nil {
			return nil, nil, ErrInvalid
		}
		from = &t
	}
	if q.To != "" {
		t, e := time.ParseInLocation("2006-01-02", q.To, shop.Tehran)
		if e != nil {
			return nil, nil, ErrInvalid
		}
		t = t.AddDate(0, 0, 1)
		to = &t
	}
	if from != nil && to != nil && !from.Before(*to) {
		return nil, nil, ErrInvalid
	}
	return
}

// unsafeAllTenantsList is the sole explicitly authorized cross-platform list
// boundary. All SQL is constant and projection-only; private CRM/keys/messages
// are never selected. Audit must commit before any result leaves the service.
func (s *Service) UnsafeAllTenantsList(ctx context.Context, p Principal, resource string, q Query, requestID string) (out List, err error) {
	out.Items = []json.RawMessage{}
	out.AsOf = time.Now().UTC()
	if err = q.validate(); err != nil {
		return
	}
	from, to, e := dateRange(q)
	if e != nil {
		return out, e
	}
	var sql, permission string
	var args []any
	switch resource {
	case "activity":
		permission = "activity.read"
		sql = `WITH events AS (
SELECT 'case:'||e.id AS id,c.title,e.action,e.created_at,u.name AS actor_name,'cases' AS entity_type,c.id AS entity_id,c.entity_id AS related_id
FROM admin_case_events e JOIN admin_cases c ON c.id=e.case_id JOIN admin_staff u ON u.id=e.actor_id
WHERE (c.category=ANY($7::text[]) OR c.created_by=$8 OR c.owner_id=$8)
UNION ALL
SELECT 'booking:'||e.id::text,a.service_name,e.kind,e.created_at,'ارائه‌دهنده','bookings',a.id,a.business_id
FROM shop_events e JOIN appointments a ON a.id=e.resource_id AND a.business_id=e.business_id WHERE $9
), filtered AS (
SELECT to_char(created_at AT TIME ZONE 'UTC','YYYYMMDDHH24MISSUS')||':'||id AS sort_key,
jsonb_build_object('id',id,'title',title,'action',action,'created_at',created_at,'actor_name',actor_name,'entity_type',entity_type,'entity_id',entity_id) AS data
FROM events WHERE ($1='' OR strpos(lower(title),lower($1))>0 OR strpos(action,$1)>0 OR entity_id=$1) AND ($2='' OR entity_id=$2 OR related_id=$2) AND ($3::timestamptz IS NULL OR created_at>=$3) AND ($4::timestamptz IS NULL OR created_at<$4)
) SELECT sort_key,data,(SELECT count(*) FROM filtered) FROM filtered WHERE ($5='' OR sort_key<$5) ORDER BY sort_key DESC LIMIT $6`
		args = []any{q.Search, q.Entity, from, to, q.Cursor, q.Limit + 1, caseCategories(p.Role), p.ID, Allowed(p.Role, "bookings.read")}
	case "businesses":
		permission = "businesses.read"
		var phoneKey []byte
		phoneKey, _ = s.Identity.AccountPhoneKey(q.Search)
		sql = `WITH filtered AS (SELECT b.id,jsonb_build_object('id',b.id,'name',b.document->>'name','username',b.username,'neighborhood',b.document->>'neighborhood','published',b.published,'created_at',b.created_at,'phone_masked','••••••••••','verification_status','unavailable') AS data FROM businesses b JOIN providers p ON p.id=b.owner_id WHERE ($1='' OR strpos(lower(COALESCE(b.document->>'name','')),lower($1))>0 OR strpos(b.username,lower($1))>0 OR b.id=$1 OR p.phone_key=$2) AND ($3='' OR ($3='published' AND b.published) OR ($3='draft' AND NOT b.published)) AND ($6::timestamptz IS NULL OR b.created_at>=$6) AND ($7::timestamptz IS NULL OR b.created_at<$7)) SELECT id,data,(SELECT count(*) FROM filtered) FROM filtered WHERE ($4='' OR id<$4) ORDER BY id DESC LIMIT $5`
		args = []any{q.Search, phoneKey, q.Status, q.Cursor, q.Limit + 1, from, to}
	case "customers":
		permission = "customers.read"
		var phoneKey []byte
		phoneKey, _ = s.Identity.AccountPhoneKey(q.Search)
		sql = `WITH filtered AS (SELECT c.public_id AS id,jsonb_build_object('id',c.public_id,'name',c.name,'version',c.version,'phone_masked','••••••••••','created_at',c.created_at,'account_status','unavailable') AS data FROM customers c WHERE ($1='' OR strpos(lower(c.name),lower($1))>0 OR c.public_id=$1 OR c.phone_key=$2 OR EXISTS(SELECT 1 FROM appointments a WHERE a.customer_id=c.id AND a.id=$1))) SELECT id,data,(SELECT count(*) FROM filtered) FROM filtered WHERE ($3='' OR id<$3) ORDER BY id DESC LIMIT $4`
		args = []any{q.Search, phoneKey, q.Cursor, q.Limit + 1}
	case "bookings":
		permission = "bookings.read"
		sql = `WITH filtered AS (SELECT a.id,jsonb_build_object('id',a.id,'business_id',b.id,'business_name',b.document->>'name','customer_id',c.public_id,'service_name',a.service_name,'status',a.status,'payment_status',a.payment_status,'payment_mode',a.payment_mode,'price_rial',a.price_rial::text,'starts_at',a.starts_at,'created_at',a.created_at,'source',CASE WHEN a.customer_id IS NULL THEN 'manual' ELSE 'customer' END) AS data FROM appointments a JOIN businesses b ON b.id=a.business_id LEFT JOIN customers c ON c.id=a.customer_id WHERE ($1='' OR a.id=$1 OR b.id=$1 OR c.public_id=$1 OR strpos(lower(a.service_name),lower($1))>0 OR strpos(lower(COALESCE(b.document->>'name','')),lower($1))>0 OR strpos(lower(COALESCE(c.name,'')),lower($1))>0) AND ($2='' OR a.status=$2) AND ($3='' OR b.id=$3 OR c.public_id=$3) AND ($4::timestamptz IS NULL OR a.starts_at>=$4) AND ($5::timestamptz IS NULL OR a.starts_at<$5)) SELECT id,data,(SELECT count(*) FROM filtered) FROM filtered WHERE ($6='' OR id<$6) ORDER BY id DESC LIMIT $7`
		args = []any{q.Search, q.Status, q.Entity, from, to, q.Cursor, q.Limit + 1}
	case "cases":
		permission = "cases.read"
		sql = `WITH filtered AS (SELECT (CASE c.priority WHEN 'urgent' THEN '3' WHEN 'high' THEN '2' ELSE '1' END)||c.id AS sort_key,to_jsonb(c)||jsonb_build_object('owner_name',u.name) AS data FROM admin_cases c LEFT JOIN admin_staff u ON u.id=c.owner_id WHERE ($1='' OR strpos(lower(c.title),lower($1))>0 OR c.id=$1 OR c.entity_id=$1) AND ($2='' OR c.status=$2 OR ($2='active' AND c.status<>'resolved')) AND ($3='' OR c.entity_id=$3) AND ($4='' OR c.priority=$4) AND ($5='' OR c.owner_id=$5 OR ($5='unassigned' AND c.owner_id IS NULL)) AND (c.category=ANY($8::text[]) OR c.created_by=$9 OR c.owner_id=$9)) SELECT sort_key,data,(SELECT count(*) FROM filtered) FROM filtered WHERE ($6='' OR sort_key<$6) ORDER BY sort_key DESC LIMIT $7`
		args = []any{q.Search, q.Status, q.Entity, q.Priority, q.Owner, q.Cursor, q.Limit + 1, caseCategories(p.Role), p.ID}
	case "audit":
		permission = "audit.read"
		sql = `WITH filtered AS (SELECT id,jsonb_build_object('id',id::text,'actor_id',actor_id,'action',action,'resource_id',resource_id,'change_summary',change_summary,'reason',reason,'request_id',request_id,'created_at',created_at) AS data FROM audit_entries WHERE realm='admin' AND ($1='' OR actor_id=$1 OR resource_id=$1 OR request_id=$1 OR strpos(action,$1)>0) AND ($2::timestamptz IS NULL OR created_at>=$2) AND ($3::timestamptz IS NULL OR created_at<$3)) SELECT id::text,data,(SELECT count(*) FROM filtered) FROM filtered WHERE ($4='' OR id<NULLIF($4,'')::bigint) ORDER BY id DESC LIMIT $5`
		args = []any{q.Search, from, to, q.Cursor, q.Limit + 1}
	case "staff":
		permission = "staff.read"
		sql = `WITH filtered AS (SELECT u.id,jsonb_build_object('id',u.id,'name',u.name,'role',u.role,'active',u.active,'created_at',u.created_at,'active_sessions',(SELECT count(*) FROM admin_sessions a WHERE a.staff_id=u.id AND a.revoked_at IS NULL AND a.expires_at>clock_timestamp() AND a.last_seen_at>clock_timestamp()-($1::bigint*interval '1 second'))) AS data FROM admin_staff u WHERE ($2='' OR strpos(lower(u.name),lower($2))>0 OR u.id=$2)) SELECT id,data,(SELECT count(*) FROM filtered) FROM filtered WHERE ($3='' OR id<$3) ORDER BY id DESC LIMIT $4`
		args = []any{int64(s.Settings.Idle.Seconds()), q.Search, q.Cursor, q.Limit + 1}
	case "notifications":
		permission = "notifications.read"
		sql = `WITH filtered AS (SELECT n.id,jsonb_build_object('id',n.id::text,'booking_id',e.appointment_id,'business_id',e.business_id,'kind',e.kind,'channel','sms','role',n.role,'state',n.state,'attempts',n.attempts,'submitted_at',n.submitted_at,'created_at',n.created_at) AS data FROM sms_notices n JOIN sms_notification_events e ON e.id=n.event_id WHERE ($1='' OR e.appointment_id=$1 OR e.business_id=$1) AND ($2='' OR n.state=$2)) SELECT id::text,data,(SELECT count(*) FROM filtered) FROM filtered WHERE ($3='' OR id<NULLIF($3,'')::bigint) ORDER BY id DESC LIMIT $4`
		args = []any{q.Search, q.Status, q.Cursor, q.Limit + 1}
	case "transactions":
		permission = "finance.read"
		sql = `WITH filtered AS (SELECT m.id,jsonb_build_object('id',m.id,'kind',m.purpose,'realm',m.realm,'booking_id',m.booking_id,'amount_rial',m.amount::text,'state',m.state,'created_at',m.created_at,'updated_at',m.updated_at,'external_reference',m.external_id) AS data FROM money_payments m WHERE ($1='' OR m.id=$1 OR m.booking_id=$1 OR m.external_id=$1) AND ($2='' OR m.state=$2) AND ($3::timestamptz IS NULL OR m.created_at>=$3) AND ($4::timestamptz IS NULL OR m.created_at<$4)) SELECT id,data,(SELECT count(*) FROM filtered) FROM filtered WHERE ($5='' OR id<$5) ORDER BY id DESC LIMIT $6`
		args = []any{q.Search, q.Status, from, to, q.Cursor, q.Limit + 1}
	case "outgoing":
		permission = "finance.read"
		sql = `WITH filtered AS (SELECT m.id,jsonb_build_object('id',m.id,'kind',m.kind,'realm',m.realm,'payment_id',m.payment_id,'amount_rial',m.amount::text,'state',m.state,'created_at',m.created_at,'updated_at',m.updated_at) AS data FROM money_outgoing m WHERE ($1='' OR m.id=$1 OR m.payment_id=$1) AND ($2='' OR m.state=$2) AND ($3::timestamptz IS NULL OR m.created_at>=$3) AND ($4::timestamptz IS NULL OR m.created_at<$4)) SELECT id,data,(SELECT count(*) FROM filtered) FROM filtered WHERE ($5='' OR id<$5) ORDER BY id DESC LIMIT $6`
		args = []any{q.Search, q.Status, from, to, q.Cursor, q.Limit + 1}
	default:
		return out, ErrMissing
	}
	err = postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		if e := s.authorize(ctx, tx, p, permission); e != nil {
			return e
		}
		rows, e := tx.Query(ctx, sql, args...)
		if e != nil {
			return e
		}
		defer rows.Close()
		ids := []string{}
		for rows.Next() {
			var id string
			var data json.RawMessage
			if e = rows.Scan(&id, &data, &out.Total); e != nil {
				return e
			}
			ids = append(ids, id)
			out.Items = append(out.Items, data)
		}
		if e = rows.Err(); e != nil {
			return e
		}
		rows.Close()
		if len(out.Items) > q.Limit {
			out.Items = out.Items[:q.Limit]
			out.Next = ids[q.Limit-1]
		}
		return audit(ctx, tx, p, permission, resource, p.Purpose, requestID)
	})
	return
}

func (s *Service) UnsafeAllTenantsDetail(ctx context.Context, p Principal, resource, id, requestID string) (out json.RawMessage, err error) {
	if len(id) > 80 || id == "" {
		return nil, ErrInvalid
	}
	var sql, permission string
	switch resource {
	case "businesses":
		permission = "businesses.read"
		sql = `SELECT jsonb_build_object('id',b.id,'version',b.version,'name',b.document->>'name','username',b.username,'published',b.published,'created_at',b.created_at,'custom_subdomain',(
     SELECT jsonb_build_object('label',d.subdomain,'enabled',d.enabled)
     FROM business_subdomains d WHERE d.business_id=b.id
    ),'profile',jsonb_build_object('owner_name',b.document->>'owner_name','address',b.document->>'address','neighborhood',b.document->>'neighborhood','bio',b.document->>'bio'),'services',b.document->'services','week',b.document->'week','exceptions',b.document->'exceptions','verification_status','unavailable','source_attribution','unavailable','booking_counts',(SELECT jsonb_object_agg(status,n) FROM (SELECT status,count(*) n FROM appointments WHERE business_id=b.id GROUP BY status) x)) FROM businesses b WHERE b.id=$1`
	case "customers":
		permission = "customers.read"
		sql = `SELECT jsonb_build_object('id',c.public_id,'name',c.name,'version',c.version,'phone_masked','••••••••••','created_at',c.created_at,'account_status','unavailable','consent_status','business_specific','booking_counts',(SELECT jsonb_object_agg(status,n) FROM (SELECT status,count(*) n FROM appointments WHERE customer_id=c.id GROUP BY status) x)) FROM customers c WHERE c.public_id=$1`
	case "bookings":
		permission = "bookings.read"
		sql = `SELECT jsonb_build_object('id',a.id,'business_id',b.id,'business_name',b.document->>'name','customer_id',c.public_id,'customer_name',c.name,'service_name',a.service_name,'services',a.services,'status',a.status,'price_rial',a.price_rial::text,'online_rial',a.online_rial::text,'offline_rial',a.offline_rial::text,'payment_status',a.payment_status,'payment_mode',a.payment_mode,'starts_at',a.starts_at,'ends_at',a.ends_at,'created_at',a.created_at,'completed_at',a.completed_at,'hold_expires_at',a.hold_expires_at,'source',CASE WHEN a.customer_id IS NULL THEN 'manual' ELSE 'customer' END,'terms',jsonb_build_object('policy_version',a.checkout->>'policy_version','deposit_rial',a.checkout->>'deposit_rial','prepayment_rial',a.checkout->>'prepayment_rial','guarantee_rial',a.checkout->>'guarantee_rial','total_rial',a.checkout->>'total_rial'),'timeline',(SELECT COALESCE(jsonb_agg(jsonb_build_object('action',e.kind,'created_at',e.created_at) ORDER BY e.created_at,e.id),'[]'::jsonb) FROM shop_events e WHERE e.business_id=a.business_id AND e.resource_id=a.id)) FROM appointments a JOIN businesses b ON b.id=a.business_id LEFT JOIN customers c ON c.id=a.customer_id WHERE a.id=$1`
	case "cases":
		permission = "cases.read"
		sql = `SELECT to_jsonb(c)||jsonb_build_object('owner_name',u.name,'events',(SELECT COALESCE(jsonb_agg(jsonb_build_object('id',e.id,'actor_id',e.actor_id,'actor_name',s.name,'action',e.action,'reason',e.reason,'transition',e.transition,'created_at',e.created_at) ORDER BY e.created_at,e.id),'[]'::jsonb) FROM admin_case_events e JOIN admin_staff s ON s.id=e.actor_id WHERE e.case_id=c.id)) FROM admin_cases c LEFT JOIN admin_staff u ON u.id=c.owner_id WHERE c.id=$1 AND (c.category=ANY($2::text[]) OR c.created_by=$3 OR c.owner_id=$3)`
	default:
		return nil, ErrMissing
	}
	err = postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		if e := s.authorize(ctx, tx, p, permission); e != nil {
			return e
		}
		// Business detail alone opens the current subdomain row for this
		// authorized staff session. Neither list nor export sets the scope.
		if resource == "businesses" {
			if _, e := tx.Exec(ctx, `SELECT set_config('vaghty.admin_business_id',$1,true)`, id); e != nil {
				return e
			}
		}
		args := []any{id}
		if resource == "cases" {
			args = append(args, caseCategories(p.Role), p.ID)
		}
		e := tx.QueryRow(ctx, sql, args...).Scan(&out)
		if errors.Is(e, pgx.ErrNoRows) {
			return ErrMissing
		}
		if e != nil {
			return e
		}
		return audit(ctx, tx, p, permission, id, p.Purpose, requestID)
	})
	return
}

func (s *Service) Overview(ctx context.Context, p Principal, requestID string) (out json.RawMessage, err error) {
	err = postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		if e := s.authorize(ctx, tx, p, "overview.read"); e != nil {
			return e
		}
		if e := tx.QueryRow(ctx, `SELECT jsonb_build_object('as_of',statement_timestamp(),'timezone','Asia/Tehran','registered_businesses',(SELECT count(*) FROM businesses),'published_businesses',(SELECT count(*) FROM businesses WHERE published),'bookings_today',(SELECT count(*) FROM appointments WHERE starts_at>=(date_trunc('day',statement_timestamp() AT TIME ZONE 'Asia/Tehran') AT TIME ZONE 'Asia/Tehran') AND starts_at<(date_trunc('day',statement_timestamp() AT TIME ZONE 'Asia/Tehran') AT TIME ZONE 'Asia/Tehran')+interval '1 day'),'completed_today',(SELECT count(*) FROM appointments WHERE status='completed' AND starts_at>=(date_trunc('day',statement_timestamp() AT TIME ZONE 'Asia/Tehran') AT TIME ZONE 'Asia/Tehran') AND starts_at<(date_trunc('day',statement_timestamp() AT TIME ZONE 'Asia/Tehran') AT TIME ZONE 'Asia/Tehran')+interval '1 day'),'cancelled_today',(SELECT count(*) FROM appointments WHERE status='cancelled' AND starts_at>=(date_trunc('day',statement_timestamp() AT TIME ZONE 'Asia/Tehran') AT TIME ZONE 'Asia/Tehran') AND starts_at<(date_trunc('day',statement_timestamp() AT TIME ZONE 'Asia/Tehran') AT TIME ZONE 'Asia/Tehran')+interval '1 day'))`).Scan(&out); e != nil {
			return e
		}
		return audit(ctx, tx, p, "overview.read", "overview", p.Purpose, requestID)
	})
	return
}

func (s *Service) Search(ctx context.Context, p Principal, query, requestID string) (map[string]List, error) {
	if len(strings.TrimSpace(query)) < 2 {
		return nil, ErrInvalid
	}
	out := map[string]List{}
	for _, resource := range []string{"businesses", "customers", "bookings", "cases", "transactions"} {
		right := resource + ".read"
		if resource == "transactions" {
			right = "finance.read"
		}
		if Allowed(p.Role, right) {
			list, e := s.UnsafeAllTenantsList(ctx, p, resource, Query{Search: query, Limit: 5}, requestID)
			if e != nil {
				return nil, e
			}
			out[resource] = list
		}
	}
	if len(out) == 0 {
		return nil, ErrDenied
	}
	return out, nil
}
