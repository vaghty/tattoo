package offers

import (
	"context"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5"
	"vaghty.com/barbers/internal/postgres"
)

func (s Store) Preview(ctx context.Context, actor int64, client string, ids []string, date, start, offerID string) (Pricing, error) {
	var out Pricing
	if !idsOK(ids, 10) || len(ids) == 0 {
		return out, ErrInvalid
	}
	d, e := time.ParseInLocation("2006-01-02", date, Tehran)
	m, ok := clockMinutes(start)
	if e != nil || !ok || m%5 != 0 {
		return out, ErrInvalid
	}
	e = postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		if e := lock(ctx, tx, actor); e != nil {
			return e
		}
		biz, e := business(ctx, tx, actor)
		if e != nil {
			return e
		}
		var raw []byte
		var employee string
		var now time.Time
		if e = tx.QueryRow(ctx, `SELECT b.document,p.id,clock_timestamp() FROM businesses b JOIN practitioners p ON p.business_id=b.id WHERE b.id=$1`, biz).Scan(&raw, &employee, &now); e != nil {
			return e
		}
		if client != "" {
			var own bool
			if e = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM shop_clients WHERE business_id=$1 AND id=$2 AND NOT archived)`, biz, client).Scan(&own); e != nil {
				return e
			}
			if !own {
				return ErrMissing
			}
		}
		var doc struct {
			Services []struct {
				ID       string `json:"id"`
				Price    string `json:"price_rial"`
				Deposit  int    `json:"deposit_percent"`
				Duration int    `json:"duration_minutes"`
				Archived bool   `json:"archived"`
			} `json:"services"`
		}
		if e = json.Unmarshal(raw, &doc); e != nil {
			return e
		}
		lines := []Line{}
		duration := 0
		for _, id := range ids {
			found := false
			for _, svc := range doc.Services {
				if svc.ID == id && !svc.Archived {
					n, e := Amount(svc.Price)
					if e != nil {
						return e
					}
					lines = append(lines, Line{ID: id, Price: n, DepositPercent: svc.Deposit})
					duration += svc.Duration
					found = true
				}
			}
			if !found {
				return ErrInvalid
			}
		}
		var cid int64
		if client != "" {
			if e = tx.QueryRow(ctx, `SELECT COALESCE((SELECT p.customer_id FROM offer_customer_preferences p JOIN shop_clients c ON c.phone_key=p.contact_key WHERE c.business_id=$1 AND c.id=$2),0)`, biz, client).Scan(&cid); e != nil {
				return e
			}
		}
		sel := Selection{BusinessID: biz, EmployeeID: employee, Now: now, Start: d.Add(time.Duration(m) * time.Minute), End: d.Add(time.Duration(m+duration) * time.Minute), Lines: lines, SelectedOffer: offerID, Online: true}
		if client == "" {
			sel.Facts = Facts{Known: true}
			list, e := loadOffers(ctx, tx, biz, now)
			if e != nil {
				return e
			}
			cs, e := candidates(ctx, tx, biz, "", now, "", list)
			if e != nil {
				return e
			}
			out, e = Price(cs, sel)
			return e
		}
		out, _, e = s.Evaluate(ctx, tx, sel, client, cid, "")
		return e
	})
	return out, e
}
func (s Store) ClientArea(ctx context.Context, actor int64, client string) (CustomerArea, error) {
	out := CustomerArea{Items: []Card{}, History: []CustomerHistory{}, Notifications: []Notice{}}
	e := postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		if e := lock(ctx, tx, actor); e != nil {
			return e
		}
		var biz, handle, name string
		var cid int64
		var now time.Time
		e := tx.QueryRow(ctx, `SELECT b.id,b.username,b.document->>'name',COALESCE(p.customer_id,0),clock_timestamp() FROM shop_clients c JOIN businesses b ON b.id=c.business_id LEFT JOIN offer_customer_preferences p ON p.contact_key=c.phone_key WHERE b.owner_id=$1 AND c.id=$2`, actor, client).Scan(&biz, &handle, &name, &cid, &now)
		if e == pgx.ErrNoRows {
			return ErrMissing
		} else if e != nil {
			return e
		}
		out.Items, e = s.customerBusiness(ctx, tx, biz, handle, name, client, cid, now)
		if e != nil {
			return e
		}
		rows, e := tx.Query(ctx, `SELECT r.offer_id,r.snapshot->'definition'->>'name',r.booking_id,r.discount_rial::text,r.state,r.created_at FROM offer_redemptions r WHERE r.business_id=$1 AND r.client_id=$2 ORDER BY r.created_at DESC LIMIT 50`, biz, client)
		if e != nil {
			return e
		}
		defer rows.Close()
		for rows.Next() {
			h := CustomerHistory{BusinessName: name, Username: handle}
			if e = rows.Scan(&h.OfferID, &h.Name, &h.BookingID, &h.Discount, &h.State, &h.CreatedAt); e != nil {
				return e
			}
			out.History = append(out.History, h)
		}
		return rows.Err()
	})
	return out, e
}
