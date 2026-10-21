package offers

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"vaghty.com/barbers/internal/postgres"
)

type Preferences struct {
	Birthday      string `json:"birthday"`
	Notifications bool   `json:"notifications"`
	Measurements  bool   `json:"measurements"`
}
type Notice struct {
	ID        string     `json:"id"`
	OfferID   string     `json:"offer_id"`
	Title     string     `json:"title"`
	Kind      string     `json:"kind"`
	CreatedAt time.Time  `json:"created_at"`
	ReadAt    *time.Time `json:"read_at"`
}
type CustomerHistory struct {
	BookingAccessible bool      `json:"booking_accessible"`
	OfferID           string    `json:"offer_id"`
	Name              string    `json:"name"`
	BusinessName      string    `json:"business_name"`
	Username          string    `json:"username"`
	BookingID         string    `json:"booking_id"`
	Discount          string    `json:"discount_rial"`
	State             string    `json:"state"`
	CreatedAt         time.Time `json:"created_at"`
}
type CustomerArea struct {
	Items         []Card            `json:"items"`
	History       []CustomerHistory `json:"history"`
	Notifications []Notice          `json:"notifications"`
	Preferences   Preferences       `json:"preferences"`
	Next          string            `json:"next_cursor"`
}

func (s Store) Preferences(ctx context.Context, customer int64) (Preferences, error) {
	p := Preferences{Notifications: false}
	e := s.DB.QueryRow(ctx, `SELECT COALESCE(birthday::text,''),notifications,measurements FROM offer_customer_preferences WHERE customer_id=$1`, customer).Scan(&p.Birthday, &p.Notifications, &p.Measurements)
	if e == pgx.ErrNoRows {
		return p, nil
	}
	return p, e
}
func (s Store) SavePreferences(ctx context.Context, customer int64, key string, p Preferences) (postgres.Result, error) {
	var birthday any
	var birthdayMonth any
	if p.Birthday != "" {
		d, e := time.Parse("2006-01-02", p.Birthday)
		if e != nil || d.Year() < 1900 || d.After(time.Now()) {
			return postgres.Result{}, ErrInvalid
		}
		birthday = p.Birthday
		_, month, _ := jalali(d)
		birthdayMonth = month
	}
	body, _ := json.Marshal(p)
	return postgres.Execute(ctx, s.DB, postgres.Command{Realm: "customer", ActorID: fmt.Sprint(customer), Operation: "offers.preferences", Key: key, Body: body}, func(tx pgx.Tx) (postgres.Result, error) {
		contact, e := s.CustomerContact(ctx, tx, customer)
		if e != nil {
			return postgres.Result{}, e
		}
		_, e = tx.Exec(ctx, `INSERT INTO offer_customer_preferences(customer_id,contact_key,birthday,notifications,measurements,birthday_month) VALUES($1,$2,$3,$4,$5,$6) ON CONFLICT(customer_id) DO UPDATE SET contact_key=EXCLUDED.contact_key,birthday=EXCLUDED.birthday,birthday_month=EXCLUDED.birthday_month,notifications=EXCLUDED.notifications,measurements=EXCLUDED.measurements,updated_at=clock_timestamp()`, customer, contact, birthday, p.Notifications, p.Measurements, birthdayMonth)
		if e != nil {
			return postgres.Result{}, e
		}
		return result(p)
	})
}
func audienceMatches(c Candidate, f Facts, now time.Time) bool {
	d := c.Offer.Definition
	if d.Audience == "assigned" && !c.Entitled {
		return false
	}
	if (d.UsagePeriod == "assignment" || d.Schedule.RelativeDays > 0) && d.Reward.Kind == "none" && !c.Entitled {
		return false
	}
	if d.Audience == "segment" {
		found := false
		for _, id := range d.SegmentIDs {
			found = found || f.Segments[id]
		}
		if !found {
			return false
		}
	}
	match := func(r Rule) bool {
		switch r.Type {
		case "SERVICE_INCLUDED", "EMPLOYEE_INCLUDED", "BUNDLE_SERVICES", "MINIMUM_SPEND", "ADVANCE_BOOKING_DAYS", "LAST_MINUTE_HOURS", "APPOINTMENT_TOMORROW", "MAX_CAPACITY_PERCENT":
			return true
		default:
			return ruleMatches(r, c, Selection{Now: now, Facts: f, Online: true})
		}
	}
	for _, r := range d.Rules {
		if !match(r) {
			return false
		}
	}
	if len(d.AnyOf) > 0 {
		some := false
		for _, g := range d.AnyOf {
			all := len(g) > 0
			for _, r := range g {
				all = all && match(r)
			}
			some = some || all
		}
		if !some {
			return false
		}
	}
	return true
}
func (s Store) customerBusiness(ctx context.Context, tx pgx.Tx, biz, username, name, client string, customer int64, now time.Time) ([]Card, error) {
	list, e := loadOffers(ctx, tx, biz, now)
	if e != nil {
		return nil, e
	}
	f, e := s.Facts(ctx, tx, biz, client, customer, now, "", list)
	if e != nil {
		return nil, e
	}
	if e = syncEntitlements(ctx, tx, biz, client, f, list, now); e != nil {
		return nil, e
	}
	cs, e := candidates(ctx, tx, biz, client, now, "", list, customer)
	if e != nil {
		return nil, e
	}
	out := []Card{}
	var catalogRaw []byte
	if e = tx.QueryRow(ctx, `SELECT document FROM businesses WHERE id=$1`, biz).Scan(&catalogRaw); e != nil {
		return nil, e
	}
	var catalog struct {
		Services []struct {
			ID       string `json:"id"`
			Price    string `json:"price_rial"`
			Archived bool   `json:"archived"`
			Duration int    `json:"duration_minutes"`
		} `json:"services"`
	}
	if e = json.Unmarshal(catalogRaw, &catalog); e != nil {
		return nil, e
	}
	for _, c := range cs {
		d := c.Offer.Definition
		if !d.Visibility.Customer || !audienceMatches(c, f, now) {
			continue
		}
		v := card(c.Offer, username, name)
		if c.AssignmentExpires != nil && (v.ExpiresAt == nil || c.AssignmentExpires.Before(*v.ExpiresAt)) {
			v.ExpiresAt = c.AssignmentExpires
		}
		if d.GlobalLimit > 0 {
			left := max(0, d.GlobalLimit-c.GlobalUsage)
			v.Remaining = &left
		}
		budget, _ := Amount(d.Budget)
		if c.Usage >= d.PerCustomerLimit || (d.GlobalLimit > 0 && c.GlobalUsage >= d.GlobalLimit) || (budget > 0 && c.Spent >= budget) {
			v.Status = "used"
		}
		if d.Reward.Kind != "none" {
			v.Progress = visitCount(f, d.ServiceIDs, d.Reward.Kind == "monthly")
			v.Target = d.Reward.Count
			if !c.Entitled {
				v.Status = "locked"
				if v.Target > 0 && v.Progress >= v.Target {
					if d.Reward.Repeat {
						v.Progress %= v.Target
					} else {
						v.Status = "used"
					}
				}
			} else {
				v.Status = "earned"
				if v.Target > 0 {
					v.Progress = v.Target
				}
			}
		}
		if timeIndependent(d) && v.Status != "locked" && v.Status != "used" {
			for _, svc := range catalog.Services {
				if svc.Archived {
					continue
				}
				n, err := Amount(svc.Price)
				if err != nil {
					return nil, err
				}
				sel := Selection{BusinessID: biz, Now: now, Start: now.Add(time.Hour), End: now.Add(time.Hour + time.Duration(svc.Duration)*time.Minute), Facts: f, Online: true, Lines: []Line{{ID: svc.ID, Price: n}}, SelectedOffer: c.Offer.ID}
				p, err := Price([]Candidate{c}, sel)
				if err == nil && p.Applied != nil {
					v.ServicePrices = append(v.ServicePrices, p.Lines...)
				}
			}
		}
		if f.Archived {
			v.Status = "revoked"
		}
		if !f.Archived {
			available := false
			for _, svc := range catalog.Services {
				available = available || (!svc.Archived && (len(d.ServiceIDs) == 0 || contains(d.ServiceIDs, svc.ID)) && !contains(d.ExcludedServiceIDs, svc.ID))
			}
			if !available {
				v.Status = "unavailable"
			}
		}
		out = append(out, v)
	}
	return out, nil
}
func timeIndependent(d Definition) bool {
	if len(d.EmployeeIDs) > 0 || len(d.Schedule.Weekdays) > 0 || len(d.Schedule.Hours) > 0 || d.Schedule.AppointmentFrom != nil || d.Schedule.AppointmentUntil != nil {
		return false
	}
	for _, g := range append([][]Rule{d.Rules}, d.AnyOf...) {
		for _, r := range g {
			switch r.Type {
			case "ADVANCE_BOOKING_DAYS", "LAST_MINUTE_HOURS", "APPOINTMENT_TOMORROW", "MAX_CAPACITY_PERCENT", "BUNDLE_SERVICES", "EMPLOYEE_INCLUDED":
				return false
			}
		}
	}
	return true
}
func (s Store) Customer(ctx context.Context, customer int64, username, cursor string) (CustomerArea, error) {
	out := CustomerArea{Items: []Card{}, History: []CustomerHistory{}, Notifications: []Notice{}}
	if len(cursor) > 80 || len(username) > 80 {
		return out, ErrInvalid
	}
	key, e := s.CustomerContact(ctx, s.DB, customer)
	if e != nil {
		return out, e
	}
	out.Preferences, e = s.Preferences(ctx, customer)
	if e != nil {
		return out, e
	}
	type related struct {
		biz, username, name, client string
		owner                       int64
	}
	relatedBusinesses := []related{}
	if username != "" {
		var b related
		e = s.DB.QueryRow(ctx, `SELECT id,username,document->>'name',owner_id FROM businesses WHERE username=$1 AND published`, username).Scan(&b.biz, &b.username, &b.name, &b.owner)
		if e == pgx.ErrNoRows {
			return out, ErrMissing
		} else if e != nil {
			return out, e
		}
		if e = postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
			if e := lock(ctx, tx, b.owner); e != nil {
				return e
			}
			var err error
			b.client, err = s.ClientForCustomer(ctx, tx, b.biz, customer)
			return err
		}); e != nil {
			return out, e
		}
		relatedBusinesses = append(relatedBusinesses, b)
	} else {
		rows, e := s.DB.Query(ctx, `SELECT b.id,b.username,b.document->>'name',b.owner_id,c.id FROM shop_clients c JOIN businesses b ON b.id=c.business_id WHERE c.phone_key=$1 AND NOT c.archived AND b.published AND ($2='' OR b.id>$2) ORDER BY b.id LIMIT 21`, key, cursor)
		if e != nil {
			return out, e
		}
		for rows.Next() {
			var b related
			if e = rows.Scan(&b.biz, &b.username, &b.name, &b.owner, &b.client); e != nil {
				rows.Close()
				return out, e
			}
			relatedBusinesses = append(relatedBusinesses, b)
		}
		e = rows.Err()
		rows.Close()
		if e != nil {
			return out, e
		}
		if len(relatedBusinesses) > 20 {
			relatedBusinesses = relatedBusinesses[:20]
			out.Next = relatedBusinesses[19].biz
		}
	}
	for _, b := range relatedBusinesses {
		e = postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
			if e := lock(ctx, tx, b.owner); e != nil {
				return e
			}
			var now time.Time
			if e := tx.QueryRow(ctx, `SELECT clock_timestamp()`).Scan(&now); e != nil {
				return e
			}
			cards, e := s.customerBusiness(ctx, tx, b.biz, b.username, b.name, b.client, customer, now)
			if e != nil {
				return e
			}
			out.Items = append(out.Items, cards...)
			return nil
		})
		if e != nil {
			return out, e
		}
	}
	// Historical money/name come from immutable snapshots even after campaign edits.
	rows, e := s.DB.Query(ctx, `SELECT r.offer_id,r.snapshot->'definition'->>'name',b.document->>'name',b.username,r.booking_id,r.discount_rial::text,r.state,r.created_at,COALESCE(owned.customer_id=$3,false) FROM offer_redemptions r JOIN appointments owned ON owned.id=r.booking_id JOIN businesses b ON b.id=r.business_id JOIN shop_clients c ON c.business_id=r.business_id AND c.id=r.client_id WHERE (r.contact_key=$1 OR owned.customer_id=$3) AND ($2='' OR b.username=$2) ORDER BY r.created_at DESC,r.id DESC LIMIT 50`, key, username, customer)
	if e != nil {
		return out, e
	}
	for rows.Next() {
		var h CustomerHistory
		if e = rows.Scan(&h.OfferID, &h.Name, &h.BusinessName, &h.Username, &h.BookingID, &h.Discount, &h.State, &h.CreatedAt, &h.BookingAccessible); e != nil {
			rows.Close()
			return out, e
		}
		out.History = append(out.History, h)
	}
	e = rows.Err()
	rows.Close()
	if e != nil {
		return out, e
	}
	rows, e = s.DB.Query(ctx, `SELECT o.id,o.business_id,o.version,o.definition,o.created_at,o.updated_at,a.expires_at,a.revoked_at,b.username,b.document->>'name' FROM offer_assignments a JOIN offers o ON o.id=a.offer_id JOIN businesses b ON b.id=a.business_id JOIN shop_clients c ON c.business_id=a.business_id AND c.id=a.client_id WHERE a.contact_key=$1 AND c.phone_key=$1 AND ($2='' OR b.username=$2) AND (a.expires_at<=clock_timestamp() OR a.revoked_at IS NOT NULL OR o.status='archived' OR o.expires_at<=clock_timestamp()) ORDER BY a.created_at DESC LIMIT 50`, key, username)
	if e != nil {
		return out, e
	}
	for rows.Next() {
		var o Offer
		var raw []byte
		var expiry, revoked *time.Time
		var handle, name string
		if e = rows.Scan(&o.ID, &o.BusinessID, &o.Version, &raw, &o.CreatedAt, &o.UpdatedAt, &expiry, &revoked, &handle, &name); e != nil {
			rows.Close()
			return out, e
		}
		if e = json.Unmarshal(raw, &o.Definition); e != nil {
			rows.Close()
			return out, e
		}
		v := card(o, handle, name)
		v.ExpiresAt = expiry
		v.Status = "expired"
		if revoked != nil {
			v.Status = "revoked"
		}
		out.Items = append(out.Items, v)
	}
	e = rows.Err()
	rows.Close()
	if e != nil {
		return out, e
	}
	if out.Preferences.Notifications {
		rows, e = s.DB.Query(ctx, `SELECT n.id::text,a.offer_id,o.name,n.kind,n.created_at,n.read_at FROM offer_notifications n JOIN offer_assignments a ON a.id=n.assignment_id JOIN offers o ON o.id=a.offer_id JOIN shop_clients c ON c.business_id=n.business_id AND c.id=n.client_id WHERE a.contact_key=$1 AND c.phone_key=$1 AND a.revoked_at IS NULL AND a.available_at<=clock_timestamp() AND (a.expires_at IS NULL OR a.expires_at>clock_timestamp()) AND o.status='active' AND (o.starts_at IS NULL OR o.starts_at<=clock_timestamp()) AND (o.expires_at IS NULL OR o.expires_at>clock_timestamp()) AND EXISTS(SELECT 1 FROM businesses b WHERE b.id=o.business_id AND b.published) AND ($2='' OR o.business_id=(SELECT id FROM businesses WHERE username=$2)) ORDER BY n.id DESC LIMIT 50`, key, username)
		if e != nil {
			return out, e
		}
		for rows.Next() {
			var n Notice
			if e = rows.Scan(&n.ID, &n.OfferID, &n.Title, &n.Kind, &n.CreatedAt, &n.ReadAt); e != nil {
				rows.Close()
				return out, e
			}
			out.Notifications = append(out.Notifications, n)
		}
		e = rows.Err()
		rows.Close()
	}
	return out, e
}
func (s Store) MarkRead(ctx context.Context, customer int64, key string, ids []string) (postgres.Result, error) {
	if !idsOK(ids, 50) {
		return postgres.Result{}, ErrInvalid
	}
	body, _ := json.Marshal(ids)
	return postgres.Execute(ctx, s.DB, postgres.Command{Realm: "customer", ActorID: fmt.Sprint(customer), Operation: "offers.read", Key: key, Body: body}, func(tx pgx.Tx) (postgres.Result, error) {
		contact, e := s.CustomerContact(ctx, tx, customer)
		if e != nil {
			return postgres.Result{}, e
		}
		_, e = tx.Exec(ctx, `UPDATE offer_notifications n SET read_at=COALESCE(n.read_at,clock_timestamp()) FROM shop_clients c,offer_assignments a WHERE c.id=n.client_id AND c.business_id=n.business_id AND a.id=n.assignment_id AND a.contact_key=$1 AND c.phone_key=$1 AND n.id::text=ANY($2)`, contact, ids)
		if e != nil {
			return postgres.Result{}, e
		}
		return result(map[string]bool{"read": true})
	})
}
func (s Store) View(ctx context.Context, customer int64, key, id string) (postgres.Result, error) {
	body, _ := json.Marshal(id)
	return postgres.Execute(ctx, s.DB, postgres.Command{Realm: "customer", ActorID: fmt.Sprint(customer), Operation: "offers.view", Key: key, Body: body}, func(tx pgx.Tx) (postgres.Result, error) {
		contact, e := s.CustomerContact(ctx, tx, customer)
		if e != nil {
			return postgres.Result{}, e
		}
		var biz string
		e = tx.QueryRow(ctx, `SELECT o.business_id FROM offers o JOIN businesses b ON b.id=o.business_id WHERE o.id=$1 AND b.published AND o.status='active' AND (o.starts_at IS NULL OR o.starts_at<=clock_timestamp()) AND (o.expires_at IS NULL OR o.expires_at>clock_timestamp()) AND (o.public_visible OR EXISTS(SELECT 1 FROM offer_assignments a JOIN shop_clients c ON c.id=a.client_id AND c.business_id=a.business_id WHERE a.offer_id=o.id AND a.contact_key=$2 AND c.phone_key=$2 AND a.revoked_at IS NULL))`, id, contact).Scan(&biz)
		if e == pgx.ErrNoRows {
			return postgres.Result{}, ErrMissing
		} else if e != nil {
			return postgres.Result{}, e
		}
		_, e = tx.Exec(ctx, `INSERT INTO offer_impressions(business_id,offer_id,customer_id) SELECT $1,$2,$3 WHERE EXISTS(SELECT 1 FROM offer_customer_preferences WHERE customer_id=$3 AND measurements) ON CONFLICT DO NOTHING`, biz, id, customer)
		if e != nil {
			return postgres.Result{}, e
		}
		return result(map[string]bool{"recorded": true})
	})
}
