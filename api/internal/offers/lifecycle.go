package offers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func (s Store) Reserve(ctx context.Context, q Query, booking, biz, client string, p Pricing, f Facts) error {
	if p.Applied == nil {
		return nil
	}
	snap := p.Applied
	raw, e := json.Marshal(snap)
	if e != nil {
		return e
	}
	_, e = q.Exec(ctx, `INSERT INTO offer_redemptions(id,business_id,offer_id,client_id,booking_id,assignment_id,state,discount_rial,gross_rial,snapshot,new_customer,reactivated,single_entitlement,contact_key) SELECT 'red_'||$1,$2,$3,$4,$1,NULLIF($5,''),CASE WHEN a.status='held' THEN 'reserved' ELSE 'redeemed' END,$6,$7,$8,$9,$10,$11,(SELECT phone_key FROM shop_clients WHERE business_id=$2 AND id=$4) FROM appointments a WHERE a.id=$1 AND a.business_id=$2 AND a.client_id=$4`, booking, biz, snap.OfferID, client, snap.AssignmentID, snap.Discount, p.Original, raw, f.Completed == 0, f.LastVisit != nil && !time.Now().Before(f.LastVisit.AddDate(0, 0, 60)), snap.Definition.Reward.Kind != "none" || nthRule(snap.Definition))
	var pe *pgconn.PgError
	if errors.As(e, &pe) && pe.Code == "23505" {
		return ErrChanged
	}
	if e != nil {
		return e
	}
	return audit(ctx, q, biz, snap.OfferID, "redemption.reserved", "red_"+booking, "booking")
}
func nthRule(d Definition) bool {
	for _, r := range d.Rules {
		if r.Type == "COMPLETED_VISIT_COUNT" && r.Mode == "nth" {
			return true
		}
	}
	return false
}

// ValidateReservation is shared by zero-deposit, mock, wallet and recovered
// gateway confirmation. Call under the business lock, before allocating funds.
// Confirmed bookings deliberately retain their original price and entitlement.
func (s Store) ValidateReservation(ctx context.Context, q Query, booking string) error {
	var binding, currentContact []byte
	var snap Snapshot
	var raw, services []byte
	var biz, client, status, employee string
	var customer *int64
	var now, start, end time.Time
	e := q.QueryRow(ctx, `SELECT r.snapshot,a.business_id,a.client_id,a.customer_id,a.status,a.starts_at,a.ends_at,a.services,COALESCE(p.id,''),clock_timestamp(),r.contact_key,c.phone_key FROM offer_redemptions r JOIN appointments a ON a.id=r.booking_id LEFT JOIN practitioners p ON p.business_id=a.business_id JOIN shop_clients c ON c.business_id=a.business_id AND c.id=a.client_id WHERE r.booking_id=$1`, booking).Scan(&raw, &biz, &client, &customer, &status, &start, &end, &services, &employee, &now, &binding, &currentContact)
	if e == pgx.ErrNoRows {
		return nil
	}
	if e != nil {
		return e
	}
	if status != "held" {
		return nil
	}
	if len(binding) == 0 || !bytes.Equal(binding, currentContact) {
		return ErrChanged
	}
	if e = json.Unmarshal(raw, &snap); e != nil {
		return e
	}
	current, e := readOffer(ctx, q, biz, snap.OfferID)
	if e != nil {
		return e
	}
	if current.Version != snap.Version || Effective(current.Definition, now) != "active" {
		return ErrChanged
	}
	if e = checkControls(ctx, q, current.Definition); e != nil {
		if errors.Is(e, ErrInvalid) {
			return ErrChanged
		}
		return e
	}
	// Archived/disabled services invalidate new confirmation; a catalog price edit
	// does not mutate a held or confirmed quote's immutable monetary snapshot.
	var doc []byte
	if e = q.QueryRow(ctx, `SELECT document FROM businesses WHERE id=$1 AND published`, biz).Scan(&doc); e == pgx.ErrNoRows {
		return ErrChanged
	} else if e != nil {
		return e
	}
	var catalog struct {
		Services []struct {
			ID       string `json:"id"`
			Archived bool   `json:"archived"`
		} `json:"services"`
	}
	if e = json.Unmarshal(doc, &catalog); e != nil {
		return e
	}
	active := map[string]bool{}
	for _, svc := range catalog.Services {
		active[svc.ID] = !svc.Archived
	}
	var selected []struct {
		ID      string `json:"id"`
		Price   string `json:"price_rial"`
		Deposit int    `json:"deposit_percent"`
	}
	if e = json.Unmarshal(services, &selected); e != nil {
		return e
	}
	lines := []Line{}
	for _, svc := range selected {
		if !active[svc.ID] {
			return ErrChanged
		}
		price, e := Amount(svc.Price)
		if e != nil {
			return e
		}
		lines = append(lines, Line{svc.ID, price, svc.Deposit})
	}
	cid := int64(0)
	if customer != nil {
		cid = *customer
	}
	sel := Selection{BusinessID: biz, EmployeeID: employee, Now: now, Start: start, End: end, Lines: lines, SelectedOffer: snap.OfferID, Online: customer != nil}
	pricing, _, e := s.Evaluate(ctx, q, sel, client, cid, booking)
	if e != nil {
		return e
	}
	if pricing.Applied == nil || pricing.Applied.AssignmentID != snap.AssignmentID || pricing.Discount != snap.Discount {
		return ErrChanged
	}
	return nil
}

// A confirmed price is never silently replaced on reschedule. Moving outside
// its snapshotted appointment/lead-time restrictions requires a new booking.
func ValidateMove(ctx context.Context, q Query, biz, booking string, start, end time.Time) error {
	var raw []byte
	var created time.Time
	e := q.QueryRow(ctx, `SELECT r.snapshot,a.created_at FROM offer_redemptions r JOIN appointments a ON a.id=r.booking_id WHERE r.business_id=$1 AND r.booking_id=$2`, biz, booking).Scan(&raw, &created)
	if e == pgx.ErrNoRows {
		return nil
	}
	if e != nil {
		return e
	}
	var snap Snapshot
	if e = json.Unmarshal(raw, &snap); e != nil {
		return e
	}
	if !ScheduleAllows(snap.Definition.Schedule, start, end) {
		return ErrChanged
	}
	for _, r := range snap.Definition.Rules {
		switch r.Type {
		case "ADVANCE_BOOKING_DAYS":
			if start.Before(created.AddDate(0, 0, r.Count)) {
				return ErrChanged
			}
		case "LAST_MINUTE_HOURS":
			if start.After(created.Add(time.Duration(r.Count) * time.Hour)) {
				return ErrChanged
			}
		case "APPOINTMENT_TOMORROW":
			if !dateOnly(start).Equal(dateOnly(created).AddDate(0, 0, 1)) {
				return ErrChanged
			}
		}
	}
	return nil
}
