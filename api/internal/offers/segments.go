package offers

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/postgres"
)

type AudienceQuery struct {
	Kind      string `json:"kind"`
	Search    string `json:"search"`
	ServiceID string `json:"service_id"`
	Cursor    string `json:"cursor"`
	Days      int    `json:"days"`
	Milestone int    `json:"milestone"`
}
type AudienceClient struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Completed    int    `json:"completed"`
	ActiveOffers int    `json:"active_offers"`
}
type AudiencePage struct {
	Items []AudienceClient `json:"items"`
	Next  string           `json:"next_cursor"`
	Total int              `json:"total"`
}
type Segment struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	Version   int64    `json:"version"`
	Count     int      `json:"count"`
	ClientIDs []string `json:"client_ids"`
}

func (s Store) Audience(ctx context.Context, actor int64, in AudienceQuery) (AudiencePage, error) {
	out := AudiencePage{Items: []AudienceClient{}}
	if in.Kind == "" {
		in.Kind = "all"
	}
	if !contains([]string{"all", "new", "once", "frequent", "vip", "inactive", "birthday", "service", "milestone"}, in.Kind) || len(in.Search) > 200 || len(in.Cursor) > 80 || in.Days < 0 || in.Days > 3650 || in.Milestone < 0 || in.Milestone > 10000 {
		return out, ErrInvalid
	}
	if in.Kind == "service" && in.ServiceID == "" {
		return out, ErrInvalid
	}
	if in.Days == 0 {
		in.Days = 60
	}
	if in.Milestone == 0 {
		in.Milestone = 5
	}
	biz, e := business(ctx, s.DB, actor)
	if e != nil {
		return out, e
	}
	var phoneKey []byte
	if _, e := identity.Phone(in.Search); e == nil {
		phoneKey, _, _ = s.Identity.ProtectContact(in.Search)
	}
	// Exact phone lookup remains protected; name patterns escape wildcard input.
	search := strings.NewReplacer("\\", "\\\\", "%", "\\%", "_", "\\_").Replace(strings.TrimSpace(in.Search))
	_, birthdayMonth, _ := jalali(time.Now())
	rows, e := s.DB.Query(ctx, `WITH audience AS (
 SELECT c.id,c.name,COALESCE(h.completed,0) completed,(SELECT count(*) FROM offer_assignments x JOIN offers o ON o.id=x.offer_id WHERE x.client_id=c.id AND x.business_id=c.business_id AND x.revoked_at IS NULL AND x.available_at<=clock_timestamp() AND (x.expires_at IS NULL OR x.expires_at>clock_timestamp()) AND o.status='active' AND (o.expires_at IS NULL OR o.expires_at>clock_timestamp())) active_offers
 FROM shop_clients c LEFT JOIN LATERAL (SELECT count(*) completed,max(a.starts_at) last_visit,bool_or(EXISTS(SELECT 1 FROM jsonb_array_elements(a.services) s WHERE s->>'id'=$5)) service_match FROM appointments a WHERE a.business_id=c.business_id AND a.client_id=c.id AND a.status='completed' AND a.payment_mode<>'mock') h ON true
 LEFT JOIN offer_customer_preferences p ON p.contact_key=c.phone_key
 WHERE c.business_id=$1 AND NOT c.archived AND ($3='' OR c.name ILIKE '%'||$3||'%' ESCAPE '\' OR c.phone_key=$4) AND CASE $2
 WHEN 'new' THEN COALESCE(h.completed,0)=0 WHEN 'once' THEN h.completed=1 WHEN 'frequent' THEN h.completed>=3 WHEN 'vip' THEN h.completed>=10 WHEN 'inactive' THEN h.last_visit<clock_timestamp()-make_interval(days=>$6) WHEN 'service' THEN h.service_match WHEN 'milestone' THEN h.completed>0 AND (h.completed+1)%$7=0 WHEN 'birthday' THEN p.birthday IS NOT NULL AND p.birthday_month=$9 ELSE true END
 ) SELECT id,name,completed,active_offers,(SELECT count(*) FROM audience) FROM audience WHERE ($8='' OR id>$8) ORDER BY id LIMIT 51`, biz, in.Kind, search, phoneKey, in.ServiceID, in.Days, in.Milestone, in.Cursor, birthdayMonth)
	if e != nil {
		return out, e
	}
	defer rows.Close()
	for rows.Next() {
		var a AudienceClient
		if e = rows.Scan(&a.ID, &a.Name, &a.Completed, &a.ActiveOffers, &out.Total); e != nil {
			return out, e
		}
		out.Items = append(out.Items, a)
	}
	if len(out.Items) > 50 {
		out.Items = out.Items[:50]
		out.Next = out.Items[49].ID
	}
	return out, rows.Err()
}
func (s Store) Segments(ctx context.Context, actor int64) ([]Segment, error) {
	out := []Segment{}
	biz, e := business(ctx, s.DB, actor)
	if e == ErrMissing {
		return out, nil
	}
	if e != nil {
		return out, e
	}
	rows, e := s.DB.Query(ctx, `SELECT s.id,s.name,s.version,count(m.client_id),COALESCE(jsonb_agg(m.client_id ORDER BY m.client_id) FILTER(WHERE m.client_id IS NOT NULL),'[]') FROM offer_segments s LEFT JOIN offer_segment_members m ON m.segment_id=s.id WHERE s.business_id=$1 GROUP BY s.id ORDER BY s.name,s.id LIMIT 100`, biz)
	if e != nil {
		return out, e
	}
	defer rows.Close()
	for rows.Next() {
		var a Segment
		var raw []byte
		if e = rows.Scan(&a.ID, &a.Name, &a.Version, &a.Count, &raw); e != nil {
			return out, e
		}
		if e = json.Unmarshal(raw, &a.ClientIDs); e != nil {
			return out, e
		}
		out = append(out, a)
	}
	return out, rows.Err()
}
func (s Store) SaveSegment(ctx context.Context, actor int64, key string, in Segment) (postgres.Result, error) {
	if !textOK(in.Name, 100, true) || !idsOK(in.ClientIDs, 10000) {
		return postgres.Result{}, ErrInvalid
	}
	return s.command(ctx, actor, key, "offer.segment.save", in, func(tx pgx.Tx, biz string) (any, error) {
		var count int
		if e := tx.QueryRow(ctx, `SELECT count(*) FROM shop_clients WHERE business_id=$1 AND id=ANY($2) AND NOT archived`, biz, in.ClientIDs).Scan(&count); e != nil {
			return nil, e
		}
		if count != len(in.ClientIDs) {
			return nil, ErrInvalid
		}
		if in.ID == "" {
			if e := tx.QueryRow(ctx, `SELECT count(*) FROM offer_segments WHERE business_id=$1`, biz).Scan(&count); e != nil {
				return nil, e
			}
			if count >= 100 {
				return nil, ErrUnavailable
			}
			in.ID = identity.NewID("seg")
			in.Version = 1
			if _, e := tx.Exec(ctx, `INSERT INTO offer_segments(id,business_id,name) VALUES($1,$2,$3)`, in.ID, biz, in.Name); e != nil {
				return nil, e
			}
		} else {
			tag, e := tx.Exec(ctx, `UPDATE offer_segments SET name=$3,version=version+1 WHERE business_id=$1 AND id=$2 AND version=$4`, biz, in.ID, in.Name, in.Version)
			if e != nil {
				return nil, e
			}
			if tag.RowsAffected() != 1 {
				return nil, ErrStale
			}
			in.Version++
		}
		if _, e := tx.Exec(ctx, `DELETE FROM offer_segment_members WHERE business_id=$1 AND segment_id=$2`, biz, in.ID); e != nil {
			return nil, e
		}
		if _, e := tx.Exec(ctx, `INSERT INTO offer_segment_members(business_id,segment_id,client_id) SELECT $1,$2,unnest($3::text[])`, biz, in.ID, in.ClientIDs); e != nil {
			return nil, e
		}
		in.Count = len(in.ClientIDs)
		return in, audit(ctx, tx, biz, "", "segment.saved", in.ID, fmt.Sprint(actor))
	})
}
