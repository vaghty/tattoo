package offers

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/postgres"
)

type Store struct {
	DB       *pgxpool.Pool
	Identity *identity.Service
}
type Query interface {
	QueryRow(context.Context, string, ...any) pgx.Row
	Query(context.Context, string, ...any) (pgx.Rows, error)
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
}
type Mutation struct {
	Definition Definition `json:"definition"`
	ClientIDs  []string   `json:"client_ids"`
}
type OfferList struct {
	Items []Offer `json:"items"`
	Next  string  `json:"next_cursor"`
}
type Assignment struct {
	ID         string     `json:"id"`
	ClientID   string     `json:"client_id"`
	ClientName string     `json:"client_name"`
	Kind       string     `json:"kind"`
	CreatedAt  time.Time  `json:"created_at"`
	ExpiresAt  *time.Time `json:"expires_at"`
	RevokedAt  *time.Time `json:"revoked_at"`
}
type AssignmentList struct {
	Items []Assignment `json:"items"`
	Next  string       `json:"next_cursor"`
}
type Redemption struct {
	ID         string    `json:"id"`
	BookingID  string    `json:"booking_id"`
	ClientID   string    `json:"client_id"`
	ClientName string    `json:"client_name"`
	State      string    `json:"state"`
	Discount   string    `json:"discount_rial"`
	Gross      string    `json:"gross_rial"`
	Snapshot   Snapshot  `json:"snapshot"`
	CreatedAt  time.Time `json:"created_at"`
}
type RedemptionList struct {
	Items []Redemption `json:"items"`
	Next  string       `json:"next_cursor"`
}

func result(v any) (postgres.Result, error) {
	b, e := json.Marshal(v)
	return postgres.Result{Status: 200, Body: b}, e
}
func business(ctx context.Context, q Query, actor int64) (string, error) {
	var id string
	e := q.QueryRow(ctx, `SELECT id FROM businesses WHERE owner_id=$1`, actor).Scan(&id)
	if e == pgx.ErrNoRows {
		return "", ErrMissing
	}
	return id, e
}
func lock(ctx context.Context, q Query, owner int64) error {
	_, e := q.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, fmt.Sprintf("shop:%d", owner))
	return e
}
func audit(ctx context.Context, q Query, biz, id, kind, resource, actor string) error {
	_, e := q.Exec(ctx, `INSERT INTO offer_events(business_id,offer_id,kind,resource_id,actor) VALUES($1,NULLIF($2,''),$3,$4,$5)`, biz, id, kind, resource, actor)
	return e
}
func (s Store) command(ctx context.Context, actor int64, key, op string, input any, fn func(pgx.Tx, string) (any, error)) (postgres.Result, error) {
	body, e := json.Marshal(input)
	if e != nil {
		return postgres.Result{}, e
	}
	return postgres.Execute(ctx, s.DB, postgres.Command{Realm: "provider", ActorID: strconv.FormatInt(actor, 10), Operation: op, Key: key, Body: body}, func(tx pgx.Tx) (postgres.Result, error) {
		if e := lock(ctx, tx, actor); e != nil {
			return postgres.Result{}, e
		}
		biz, e := business(ctx, tx, actor)
		if e != nil {
			return postgres.Result{}, e
		}
		v, e := fn(tx, biz)
		if e != nil {
			return postgres.Result{}, e
		}
		return result(v)
	})
}
func scanOffer(row pgx.Row) (Offer, error) {
	var o Offer
	var raw []byte
	e := row.Scan(&o.ID, &o.BusinessID, &o.Version, &raw, &o.CreatedAt, &o.UpdatedAt)
	if e == pgx.ErrNoRows {
		return o, ErrMissing
	}
	if e != nil {
		return o, e
	}
	e = json.Unmarshal(raw, &o.Definition)
	o.Definition.Defaults()
	return o, e
}

const offerColumns = `id,business_id,version,definition,created_at,updated_at`

func readOffer(ctx context.Context, q Query, biz, id string) (Offer, error) {
	return scanOffer(q.QueryRow(ctx, `SELECT `+offerColumns+` FROM offers WHERE business_id=$1 AND id=$2`, biz, id))
}
func validateReferences(ctx context.Context, q Query, biz string, d Definition) error {
	var raw []byte
	var staff string
	if e := q.QueryRow(ctx, `SELECT b.document,p.id FROM businesses b JOIN practitioners p ON p.business_id=b.id WHERE b.id=$1`, biz).Scan(&raw, &staff); e != nil {
		return e
	}
	var doc struct {
		Services []struct {
			ID       string `json:"id"`
			Archived bool   `json:"archived"`
		} `json:"services"`
	}
	if e := json.Unmarshal(raw, &doc); e != nil {
		return e
	}
	valid := map[string]bool{}
	for _, svc := range doc.Services {
		// Archived services keep their identity/history. They cannot be selected
		// in booking, but do not make an existing definition impossible to edit.
		valid[svc.ID] = true
	}
	for _, id := range append(append([]string{}, d.ServiceIDs...), d.ExcludedServiceIDs...) {
		if !valid[id] {
			return ErrInvalid
		}
	}
	for _, id := range d.EmployeeIDs {
		if id != staff {
			return ErrInvalid
		}
	}
	segments := append([]string{}, d.SegmentIDs...)
	for _, g := range append([][]Rule{d.Rules}, d.AnyOf...) {
		for _, r := range g {
			switch r.Type {
			case "SERVICE_INCLUDED", "BUNDLE_SERVICES", "COMPLETED_VISIT_COUNT", "VISITS_WITHIN_PERIOD":
				for _, id := range r.IDs {
					if !valid[id] {
						return ErrInvalid
					}
				}
			case "EMPLOYEE_INCLUDED":
				for _, id := range r.IDs {
					if id != staff {
						return ErrInvalid
					}
				}
			case "CUSTOMER_IN_SEGMENT":
				segments = append(segments, r.IDs...)
			}
		}
	}
	for _, id := range segments {
		var ok bool
		if e := q.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM offer_segments WHERE business_id=$1 AND id=$2)`, biz, id).Scan(&ok); e != nil {
			return e
		}
		if !ok {
			return ErrInvalid
		}
	}
	return nil
}
func checkControls(ctx context.Context, q Query, d Definition) error {
	var enabled, fixed, template bool
	var percentage int
	if e := q.QueryRow(ctx, `SELECT enabled,fixed_enabled,max_percentage,COALESCE((SELECT enabled FROM offer_template_settings WHERE template_id=$1),true) FROM offer_controls WHERE singleton`, d.TemplateID).Scan(&enabled, &fixed, &percentage, &template); e != nil {
		return e
	}
	if !enabled || !template || (!fixed && d.Discount.Type == "fixed") {
		return ErrUnavailable
	}
	n, _ := Amount(d.Discount.Value)
	if d.Discount.Type == "percentage" && n > int64(percentage) {
		return ErrInvalid
	}
	if d.Discount.Type == "percentage" {
		for _, tier := range d.Discount.Tiers {
			n, _ := Amount(tier.Value)
			if n > int64(percentage) {
				return ErrInvalid
			}
		}
	}
	return nil
}
func (s Store) Save(ctx context.Context, actor int64, key, id string, version int64, in Mutation) (postgres.Result, error) {
	in.Definition.Defaults()
	if e := in.Definition.Validate(); e != nil {
		return postgres.Result{}, e
	}
	if !idsOK(in.ClientIDs, 10000) || (in.Definition.Audience != "assigned" && len(in.ClientIDs) > 0) {
		return postgres.Result{}, ErrInvalid
	}
	if in.Definition.TemplateID != "" && !knownTemplate(in.Definition.TemplateID) {
		return postgres.Result{}, ErrInvalid
	}
	return s.command(ctx, actor, key, "offer.save", struct {
		ID      string
		Version int64
		Input   Mutation
	}{id, version, in}, func(tx pgx.Tx, biz string) (any, error) {
		d := in.Definition
		if d.Status == "active" && d.Audience == "assigned" && id == "" && len(in.ClientIDs) == 0 {
			return nil, ErrInvalid
		}
		if e := checkControls(ctx, tx, d); e != nil {
			return nil, e
		}
		if e := validateReferences(ctx, tx, biz, d); e != nil {
			return nil, e
		}
		now := time.Time{}
		if e := tx.QueryRow(ctx, `SELECT clock_timestamp()`).Scan(&now); e != nil {
			return nil, e
		}
		if id == "" {
			var count int
			if e := tx.QueryRow(ctx, `SELECT count(*) FROM offers WHERE business_id=$1 AND status<>'archived'`, biz).Scan(&count); e != nil {
				return nil, e
			}
			if count >= 200 {
				return nil, ErrUnavailable
			}
			id = identity.NewID("off")
			version = 0
		} else {
			o, e := readOffer(ctx, tx, biz, id)
			if e != nil {
				return nil, e
			}
			if o.Version != version || o.Definition.Status == "archived" {
				return nil, ErrStale
			}
		}
		raw, _ := json.Marshal(d)
		if version == 0 {
			_, e := tx.Exec(ctx, `INSERT INTO offers(id,business_id,name,category,template_id,status,definition,starts_at,expires_at,public_visible) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`, id, biz, d.Name, d.Category, d.TemplateID, d.Status, raw, d.Schedule.StartsAt, d.Schedule.ExpiresAt, d.Visibility.Public)
			if e != nil {
				return nil, e
			}
		} else {
			_, e := tx.Exec(ctx, `UPDATE offers SET version=version+1,name=$3,category=$4,template_id=$5,status=$6,definition=$7,starts_at=$8,expires_at=$9,public_visible=$10,updated_at=clock_timestamp() WHERE business_id=$1 AND id=$2`, biz, id, d.Name, d.Category, d.TemplateID, d.Status, raw, d.Schedule.StartsAt, d.Schedule.ExpiresAt, d.Visibility.Public)
			if e != nil {
				return nil, e
			}
		}
		if _, e := tx.Exec(ctx, `DELETE FROM offer_services WHERE business_id=$1 AND offer_id=$2`, biz, id); e != nil {
			return nil, e
		}
		for _, excluded := range []bool{false, true} {
			ids := d.ServiceIDs
			if excluded {
				ids = d.ExcludedServiceIDs
			}
			for _, svc := range ids {
				if _, e := tx.Exec(ctx, `INSERT INTO offer_services(business_id,offer_id,service_id,excluded) VALUES($1,$2,$3,$4)`, biz, id, svc, excluded); e != nil {
					return nil, e
				}
			}
		}
		if len(in.ClientIDs) > 0 {
			if e := assign(ctx, tx, biz, id, d, in.ClientIDs, now, "personal", "personal"); e != nil {
				return nil, e
			}
		}
		if e := audit(ctx, tx, biz, id, "offer.saved", id, fmt.Sprint(actor)); e != nil {
			return nil, e
		}
		// Scheduled discovery uses clock predicates immediately. A durable campaign
		// tick handles entitlements and inbox delivery without a separate service.
		payload, _ := json.Marshal(map[string]string{"business_id": biz})
		at := now
		if d.Schedule.StartsAt != nil && d.Schedule.StartsAt.After(at) {
			at = *d.Schedule.StartsAt
		}
		if e := postgres.Enqueue(ctx, tx, "offers.tick", "offers:wake:"+biz+":"+at.UTC().Format("200601021504"), payload, at); e != nil {
			return nil, e
		}
		o, e := readOffer(ctx, tx, biz, id)
		o.EffectiveStatus = Effective(d, now)
		return o, e
	})
}
func assign(ctx context.Context, q Query, biz, id string, d Definition, clients []string, now time.Time, kind, issuance string) error {
	if len(clients) == 0 {
		return nil
	}
	var count int
	if e := q.QueryRow(ctx, `SELECT count(*) FROM shop_clients WHERE business_id=$1 AND id=ANY($2) AND NOT archived`, biz, clients).Scan(&count); e != nil {
		return e
	}
	if count != len(clients) {
		return ErrInvalid
	}
	available := now
	if d.Schedule.StartsAt != nil && d.Schedule.StartsAt.After(available) {
		available = *d.Schedule.StartsAt
	}
	expiry := d.Schedule.ExpiresAt
	days := d.Schedule.RelativeDays
	if kind == "reward" {
		days = d.Reward.ValidDays
	}
	if days > 0 {
		relative := available.AddDate(0, 0, days)
		if expiry == nil || relative.Before(*expiry) {
			expiry = &relative
		}
	}
	if expiry != nil && !expiry.After(available) {
		return nil
	}
	rows, e := q.Query(ctx, `INSERT INTO offer_assignments(id,business_id,offer_id,client_id,issuance_key,kind,available_at,expires_at,contact_key) SELECT 'asg_'||md5($2||':'||c.id||':'||$3||':'||encode(c.phone_key,'hex')),$1,$2,c.id,$3||':'||encode(c.phone_key,'hex'),$4,$5,$6,c.phone_key FROM shop_clients c WHERE c.business_id=$1 AND c.id=ANY($7) AND ($4='personal' OR NOT EXISTS(SELECT 1 FROM offer_assignments prior WHERE prior.offer_id=$2 AND prior.client_id=c.id AND (prior.issuance_key=$3 OR left(prior.issuance_key,length($3)+1)=$3||':'))) ON CONFLICT(offer_id,client_id,issuance_key) DO NOTHING RETURNING id,client_id`, biz, id, issuance, kind, available, expiry, clients)
	if e != nil {
		return e
	}
	type made struct{ id, client string }
	created := []made{}
	for rows.Next() {
		var a made
		if e = rows.Scan(&a.id, &a.client); e != nil {
			rows.Close()
			return e
		}
		created = append(created, a)
	}
	e = rows.Err()
	rows.Close()
	if e != nil {
		return e
	}
	for _, a := range created {
		if e = audit(ctx, q, biz, id, "assignment."+kind, a.id, "system"); e != nil {
			return e
		}
		if d.Notify {
			if _, e = q.Exec(ctx, `INSERT INTO offer_notifications(business_id,assignment_id,client_id,kind) SELECT $1,$2,$3,'available' WHERE EXISTS(SELECT 1 FROM offer_customer_preferences p JOIN shop_clients c ON c.phone_key=p.contact_key WHERE c.business_id=$1 AND c.id=$3 AND p.notifications AND (NOT $4 OR EXISTS(SELECT 1 FROM sms_permissions sp WHERE sp.business_id=c.business_id AND sp.phone_key=c.phone_key AND sp.consent AND NOT sp.opted_out))) AND (SELECT count(*) FROM offer_notifications n WHERE n.business_id=$1 AND n.client_id=$3 AND n.created_at>=date_trunc('day',clock_timestamp() AT TIME ZONE 'Asia/Tehran') AT TIME ZONE 'Asia/Tehran')<3 ON CONFLICT DO NOTHING`, biz, a.id, a.client, d.Visibility.Public); e != nil {
				return e
			}
		}
	}
	return nil
}
func (s Store) Assign(ctx context.Context, actor int64, key, id string, version int64, clients []string) (postgres.Result, error) {
	if !idsOK(clients, 10000) || len(clients) == 0 {
		return postgres.Result{}, ErrInvalid
	}
	return s.command(ctx, actor, key, "offer.assign", struct {
		ID      string
		Version int64
		Clients []string
	}{id, version, clients}, func(tx pgx.Tx, biz string) (any, error) {
		o, e := readOffer(ctx, tx, biz, id)
		if e != nil {
			return nil, e
		}
		if o.Version != version {
			return nil, ErrStale
		}
		if o.Definition.Audience != "assigned" || o.Definition.Status == "archived" {
			return nil, ErrInvalid
		}
		var now time.Time
		if e = tx.QueryRow(ctx, `SELECT clock_timestamp()`).Scan(&now); e != nil {
			return nil, e
		}
		e = assign(ctx, tx, biz, id, o.Definition, clients, now, "personal", "personal")
		return map[string]string{"id": id}, e
	})
}
func (s Store) Action(ctx context.Context, actor int64, key, id, action string, version int64) (postgres.Result, error) {
	if !contains([]string{"publish", "pause", "resume", "archive", "duplicate"}, action) {
		return postgres.Result{}, ErrInvalid
	}
	return s.command(ctx, actor, key, "offer.action", struct {
		ID, Action string
		Version    int64
	}{id, action, version}, func(tx pgx.Tx, biz string) (any, error) {
		o, e := readOffer(ctx, tx, biz, id)
		if e != nil {
			return nil, e
		}
		if o.Version != version {
			return nil, ErrStale
		}
		if o.Definition.Status == "archived" && action != "duplicate" {
			return nil, ErrStale
		}
		d := o.Definition
		switch action {
		case "publish", "resume":
			d.Status = "active"
			if e = checkControls(ctx, tx, d); e != nil {
				return nil, e
			}
			if e = validateReferences(ctx, tx, biz, d); e != nil {
				return nil, e
			}
		case "pause":
			d.Status = "paused"
		case "archive":
			d.Status = "archived"
		case "duplicate":
			d.Status = "draft"
			d.Name = string([]rune(d.Name)[:min(len([]rune(d.Name)), 90)]) + " (کپی)"
			id = identity.NewID("off")
		}
		raw, _ := json.Marshal(d)
		if e = d.Validate(); e != nil {
			return nil, e
		}
		if d.Status == "active" && d.Audience == "assigned" {
			var n int
			if e = tx.QueryRow(ctx, `SELECT count(*) FROM offer_assignments WHERE business_id=$1 AND offer_id=$2 AND revoked_at IS NULL`, biz, id).Scan(&n); e != nil {
				return nil, e
			}
			if n == 0 {
				return nil, ErrInvalid
			}
		}
		if action == "duplicate" {
			var count int
			if e = tx.QueryRow(ctx, `SELECT count(*) FROM offers WHERE business_id=$1 AND status<>'archived'`, biz).Scan(&count); e != nil {
				return nil, e
			}
			if count >= 200 {
				return nil, ErrUnavailable
			}
			_, e = tx.Exec(ctx, `INSERT INTO offers(id,business_id,name,category,template_id,status,definition,starts_at,expires_at,public_visible) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`, id, biz, d.Name, d.Category, d.TemplateID, d.Status, raw, d.Schedule.StartsAt, d.Schedule.ExpiresAt, d.Visibility.Public)
		} else {
			_, e = tx.Exec(ctx, `UPDATE offers SET status=$3,definition=$4,version=version+1,updated_at=clock_timestamp() WHERE business_id=$1 AND id=$2`, biz, id, d.Status, raw)
		}
		if e != nil {
			return nil, e
		}
		if e = audit(ctx, tx, biz, id, "offer."+action, id, fmt.Sprint(actor)); e != nil {
			return nil, e
		}
		if d.Status == "active" {
			var now time.Time
			if e = tx.QueryRow(ctx, `SELECT clock_timestamp()`).Scan(&now); e != nil {
				return nil, e
			}
			at := now
			if d.Schedule.StartsAt != nil && d.Schedule.StartsAt.After(at) {
				at = *d.Schedule.StartsAt
			}
			payload, _ := json.Marshal(map[string]string{"business_id": biz})
			if e = postgres.Enqueue(ctx, tx, "offers.tick", "offers:wake:"+biz+":"+at.UTC().Format("200601021504"), payload, at); e != nil {
				return nil, e
			}
		}
		if action == "duplicate" {
			if _, e = tx.Exec(ctx, `INSERT INTO offer_services(business_id,offer_id,service_id,excluded) SELECT business_id,$1,service_id,excluded FROM offer_services WHERE business_id=$2 AND offer_id=$3`, id, biz, o.ID); e != nil {
				return nil, e
			}
		}
		return readOffer(ctx, tx, biz, id)
	})
}
func (s Store) Revoke(ctx context.Context, actor int64, key, id, assignment string) (postgres.Result, error) {
	return s.command(ctx, actor, key, "offer.revoke", []string{id, assignment}, func(tx pgx.Tx, biz string) (any, error) {
		tag, e := tx.Exec(ctx, `UPDATE offer_assignments a SET revoked_at=clock_timestamp() WHERE a.business_id=$1 AND a.offer_id=$2 AND a.id=$3 AND a.revoked_at IS NULL AND NOT EXISTS(SELECT 1 FROM offer_redemptions r WHERE r.assignment_id=a.id AND r.state IN ('reserved','redeemed','completed','cancelled'))`, biz, id, assignment)
		if e != nil {
			return nil, e
		}
		if tag.RowsAffected() != 1 {
			return nil, ErrStale
		}
		return map[string]string{"id": assignment}, audit(ctx, tx, biz, id, "assignment.revoked", assignment, fmt.Sprint(actor))
	})
}
