package offers

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"vaghty.com/barbers/internal/postgres"
)

// Tick uses the existing leased durable jobs. Pages bound each transaction; the
// next page/hour is committed with issued rewards, so retry cannot lose work.
func (s Store) Tick(ctx context.Context, job *postgres.Job) error {
	var in struct {
		Business string `json:"business_id"`
		Cursor   string `json:"cursor"`
		Cycle    string `json:"cycle"`
	}
	if json.Unmarshal(job.Payload, &in) != nil || in.Business == "" {
		return ErrInvalid
	}
	return postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		var owner int64
		if e := tx.QueryRow(ctx, `SELECT owner_id FROM businesses WHERE id=$1 AND published`, in.Business).Scan(&owner); e == pgx.ErrNoRows {
			return nil
		} else if e != nil {
			return e
		}
		if e := lock(ctx, tx, owner); e != nil {
			return e
		}
		var now time.Time
		if e := tx.QueryRow(ctx, `SELECT clock_timestamp()`).Scan(&now); e != nil {
			return e
		}
		list, e := loadOffers(ctx, tx, in.Business, now)
		if e != nil {
			return e
		}
		if len(list) == 0 {
			return nil
		}
		if in.Cycle == "" {
			in.Cycle = now.UTC().Format("2006010215")
		}
		rows, e := tx.Query(ctx, `SELECT c.id,COALESCE(p.customer_id,0) FROM shop_clients c LEFT JOIN offer_customer_preferences p ON p.contact_key=c.phone_key WHERE c.business_id=$1 AND NOT c.archived AND ($2='' OR c.id>$2) ORDER BY c.id LIMIT 51`, in.Business, in.Cursor)
		if e != nil {
			return e
		}
		type contact struct {
			id       string
			customer int64
		}
		clients := []contact{}
		for rows.Next() {
			var c contact
			if e = rows.Scan(&c.id, &c.customer); e != nil {
				rows.Close()
				return e
			}
			clients = append(clients, c)
		}
		e = rows.Err()
		rows.Close()
		if e != nil {
			return e
		}
		more := len(clients) > 50
		if more {
			clients = clients[:50]
		}
		for _, c := range clients {
			f, e := s.Facts(ctx, tx, in.Business, c.id, c.customer, now, "", list)
			if e != nil {
				return e
			}
			if e = syncEntitlements(ctx, tx, in.Business, c.id, f, list, now); e != nil {
				return e
			}
		}
		// Rank the whole batch before inserting: a count predicate on INSERT SELECT
		// alone sees the same pre-insert count for every row and exceeds the cap.
		// Business locking serializes this with assignment delivery and other ticks.
		if _, e = tx.Exec(ctx, `WITH pending AS (
 SELECT a.business_id,a.id,a.client_id,
 row_number() OVER(PARTITION BY a.client_id ORDER BY a.expires_at,a.id) ordinal,
 (SELECT count(*) FROM offer_notifications n WHERE n.business_id=a.business_id AND n.client_id=a.client_id AND n.created_at>=date_trunc('day',clock_timestamp() AT TIME ZONE 'Asia/Tehran') AT TIME ZONE 'Asia/Tehran') delivered
 FROM offer_assignments a JOIN offers o ON o.id=a.offer_id
 JOIN shop_clients c ON c.business_id=a.business_id AND c.id=a.client_id AND c.phone_key=a.contact_key AND NOT c.archived
 JOIN offer_customer_preferences p ON p.contact_key=c.phone_key
 WHERE a.business_id=$1 AND p.notifications AND a.revoked_at IS NULL AND a.available_at<=clock_timestamp()
 AND a.expires_at>clock_timestamp() AND a.expires_at<=clock_timestamp()+interval '24 hours'
 AND o.id=ANY($2::text[]) AND (o.definition->>'notify')::boolean
 AND (NOT o.public_visible OR EXISTS(SELECT 1 FROM sms_permissions sp WHERE sp.business_id=c.business_id AND sp.phone_key=c.phone_key AND sp.consent AND NOT sp.opted_out))
 AND NOT EXISTS(SELECT 1 FROM offer_redemptions r WHERE r.assignment_id=a.id AND r.state IN ('redeemed','completed','cancelled'))
 AND NOT EXISTS(SELECT 1 FROM offer_notifications n WHERE n.assignment_id=a.id AND n.kind='expiring')
 ) INSERT INTO offer_notifications(business_id,assignment_id,client_id,kind)
 SELECT business_id,id,client_id,'expiring' FROM pending WHERE ordinal<=GREATEST(0,3-delivered)
 ON CONFLICT DO NOTHING`, in.Business, offerIDs(list)); e != nil {
			return e
		}
		next := now.Add(time.Hour)
		cursor := ""
		cycle := next.UTC().Format("2006010215")
		if more {
			next = now
			cursor = clients[len(clients)-1].id
			cycle = in.Cycle
		}
		payload, _ := json.Marshal(map[string]string{"business_id": in.Business, "cursor": cursor, "cycle": cycle})
		return postgres.Enqueue(ctx, tx, "offers.tick", fmt.Sprintf("offers:tick:%s:%s:%s", in.Business, cycle, cursor), payload, next)
	})
}

func offerIDs(list []Offer) []string {
	ids := make([]string, len(list))
	for i, o := range list {
		ids[i] = o.ID
	}
	return ids
}
