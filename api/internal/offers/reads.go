package offers

import (
	"context"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5"
)

func (s Store) Performance(ctx context.Context, q Query, biz, id string) (Performance, error) {
	p := Performance{Discount: "0", Gross: "0", Net: "0"}
	e := q.QueryRow(ctx, `SELECT count(*) FILTER(WHERE r.state='reserved' AND a.hold_expires_at>clock_timestamp()),count(*) FILTER(WHERE r.state IN ('redeemed','completed')),count(*) FILTER(WHERE r.state='completed' AND a.payment_mode<>'mock'),count(*) FILTER(WHERE a.status='cancelled'),count(DISTINCT r.client_id) FILTER(WHERE r.new_customer AND r.state='completed' AND a.payment_mode<>'mock'),count(DISTINCT r.client_id) FILTER(WHERE r.reactivated AND r.state='completed' AND a.payment_mode<>'mock'),COALESCE(sum(r.discount_rial) FILTER(WHERE r.state='completed' AND a.payment_mode<>'mock'),0)::text,COALESCE(sum(r.gross_rial) FILTER(WHERE r.state='completed' AND a.payment_mode<>'mock'),0)::text,COALESCE(sum(r.gross_rial-r.discount_rial) FILTER(WHERE r.state='completed' AND a.payment_mode<>'mock'),0)::text FROM offer_redemptions r JOIN appointments a ON a.id=r.booking_id WHERE r.business_id=$1 AND r.offer_id=$2`, biz, id).Scan(&p.Reservations, &p.Bookings, &p.Completed, &p.Cancelled, &p.NewCustomers, &p.Reactivated, &p.Discount, &p.Gross, &p.Net)
	if e != nil {
		return p, e
	}
	e = q.QueryRow(ctx, `SELECT (SELECT count(*) FROM offer_assignments WHERE business_id=$1 AND offer_id=$2),(SELECT count(*) FROM offer_impressions WHERE business_id=$1 AND offer_id=$2)`, biz, id).Scan(&p.Assignments, &p.Views)
	return p, e
}
func (s Store) List(ctx context.Context, actor int64, cursor string) (OfferList, error) {
	out := OfferList{Items: []Offer{}}
	if len(cursor) > 80 {
		return out, ErrInvalid
	}
	biz, e := business(ctx, s.DB, actor)
	if e == ErrMissing {
		return out, nil
	}
	if e != nil {
		return out, e
	}
	// The lateral aggregates form one query, rather than one read per offer.
	rows, e := s.DB.Query(ctx, `SELECT o.id,o.business_id,o.version,o.definition,o.created_at,o.updated_at,
 (SELECT count(*) FROM offer_assignments a WHERE a.offer_id=o.id),
 (SELECT count(*) FROM offer_impressions v WHERE v.offer_id=o.id),
 p.reservations,p.bookings,p.completed,p.cancelled,p.new_customers,p.reactivated,p.discount,p.gross,p.net,clock_timestamp()
 FROM offers o LEFT JOIN LATERAL (
 SELECT count(*) FILTER(WHERE r.state='reserved' AND a.hold_expires_at>clock_timestamp()) reservations,count(*) FILTER(WHERE r.state IN ('redeemed','completed')) bookings,count(*) FILTER(WHERE r.state='completed' AND a.payment_mode<>'mock') completed,count(*) FILTER(WHERE a.status='cancelled') cancelled,count(DISTINCT r.client_id) FILTER(WHERE r.new_customer AND r.state='completed' AND a.payment_mode<>'mock') new_customers,count(DISTINCT r.client_id) FILTER(WHERE r.reactivated AND r.state='completed' AND a.payment_mode<>'mock') reactivated,COALESCE(sum(r.discount_rial) FILTER(WHERE r.state='completed' AND a.payment_mode<>'mock'),0)::text discount,COALESCE(sum(r.gross_rial) FILTER(WHERE r.state='completed' AND a.payment_mode<>'mock'),0)::text gross,COALESCE(sum(r.gross_rial-r.discount_rial) FILTER(WHERE r.state='completed' AND a.payment_mode<>'mock'),0)::text net FROM offer_redemptions r JOIN appointments a ON a.id=r.booking_id WHERE r.offer_id=o.id
 ) p ON true WHERE o.business_id=$1 AND ($2='' OR o.id<$2) ORDER BY o.id DESC LIMIT 51`, biz, cursor)
	if e != nil {
		return out, e
	}
	defer rows.Close()
	for rows.Next() {
		var o Offer
		var raw []byte
		var now time.Time
		p := &o.Performance
		if e = rows.Scan(&o.ID, &o.BusinessID, &o.Version, &raw, &o.CreatedAt, &o.UpdatedAt, &p.Assignments, &p.Views, &p.Reservations, &p.Bookings, &p.Completed, &p.Cancelled, &p.NewCustomers, &p.Reactivated, &p.Discount, &p.Gross, &p.Net, &now); e != nil {
			return out, e
		}
		if e = json.Unmarshal(raw, &o.Definition); e != nil {
			return out, e
		}
		o.EffectiveStatus = Effective(o.Definition, now)
		out.Items = append(out.Items, o)
	}
	if len(out.Items) > 50 {
		out.Items = out.Items[:50]
		out.Next = out.Items[49].ID
	}
	return out, rows.Err()
}
func (s Store) Get(ctx context.Context, actor int64, id string) (Offer, error) {
	biz, e := business(ctx, s.DB, actor)
	if e != nil {
		return Offer{}, e
	}
	o, e := readOffer(ctx, s.DB, biz, id)
	if e != nil {
		return o, e
	}
	var now time.Time
	if e = s.DB.QueryRow(ctx, `SELECT clock_timestamp()`).Scan(&now); e != nil {
		return o, e
	}
	o.EffectiveStatus = Effective(o.Definition, now)
	o.Performance, e = s.Performance(ctx, s.DB, biz, id)
	return o, e
}
func (s Store) Assignments(ctx context.Context, actor int64, id, cursor string) (AssignmentList, error) {
	out := AssignmentList{Items: []Assignment{}}
	if len(cursor) > 80 {
		return out, ErrInvalid
	}
	biz, e := business(ctx, s.DB, actor)
	if e != nil {
		return out, e
	}
	if _, e = readOffer(ctx, s.DB, biz, id); e != nil {
		return out, e
	}
	rows, e := s.DB.Query(ctx, `SELECT a.id,a.client_id,c.name,a.kind,a.created_at,a.expires_at,a.revoked_at FROM offer_assignments a JOIN shop_clients c ON c.business_id=a.business_id AND c.id=a.client_id WHERE a.business_id=$1 AND a.offer_id=$2 AND ($3='' OR a.id>$3) ORDER BY a.id LIMIT 51`, biz, id, cursor)
	if e != nil {
		return out, e
	}
	defer rows.Close()
	for rows.Next() {
		var a Assignment
		if e = rows.Scan(&a.ID, &a.ClientID, &a.ClientName, &a.Kind, &a.CreatedAt, &a.ExpiresAt, &a.RevokedAt); e != nil {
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
func (s Store) Redemptions(ctx context.Context, actor int64, id, cursor string) (RedemptionList, error) {
	out := RedemptionList{Items: []Redemption{}}
	if len(cursor) > 80 {
		return out, ErrInvalid
	}
	biz, e := business(ctx, s.DB, actor)
	if e != nil {
		return out, e
	}
	if _, e = readOffer(ctx, s.DB, biz, id); e != nil {
		return out, e
	}
	rows, e := s.DB.Query(ctx, `SELECT r.id,r.booking_id,r.client_id,c.name,r.state,r.discount_rial::text,r.gross_rial::text,r.snapshot,r.created_at FROM offer_redemptions r JOIN shop_clients c ON c.business_id=r.business_id AND c.id=r.client_id WHERE r.business_id=$1 AND r.offer_id=$2 AND ($3='' OR r.id>$3) ORDER BY r.id LIMIT 51`, biz, id, cursor)
	if e != nil {
		return out, e
	}
	defer rows.Close()
	for rows.Next() {
		var r Redemption
		var raw []byte
		if e = rows.Scan(&r.ID, &r.BookingID, &r.ClientID, &r.ClientName, &r.State, &r.Discount, &r.Gross, &raw, &r.CreatedAt); e != nil {
			return out, e
		}
		if e = json.Unmarshal(raw, &r.Snapshot); e != nil {
			return out, e
		}
		out.Items = append(out.Items, r)
	}
	if len(out.Items) > 50 {
		out.Items = out.Items[:50]
		out.Next = out.Items[49].ID
	}
	return out, rows.Err()
}

type Card struct {
	ServicePrices      []PriceLine `json:"service_prices,omitempty"`
	ID                 string      `json:"id"`
	BusinessID         string      `json:"business_id"`
	Username           string      `json:"username"`
	BusinessName       string      `json:"business_name"`
	Name               string      `json:"name"`
	Description        string      `json:"description"`
	Message            string      `json:"message"`
	Discount           Discount    `json:"discount"`
	ServiceIDs         []string    `json:"service_ids"`
	ExcludedServiceIDs []string    `json:"excluded_service_ids"`
	ExpiresAt          *time.Time  `json:"expires_at"`
	Conditions         []string    `json:"conditions"`
	Visibility         Visibility  `json:"visibility"`
	Private            bool        `json:"private"`
	Status             string      `json:"status"`
	Remaining          *int        `json:"remaining"`
	Progress           int         `json:"progress"`
	Target             int         `json:"target"`
}
type Cards struct {
	Items []Card `json:"items"`
	Next  string `json:"next_cursor"`
}

func conditions(d Definition) []string {
	out := []string{}
	for _, r := range d.Rules {
		switch r.Type {
		case "FIRST_COMPLETED_VISIT":
			out = append(out, "ویژهٔ اولین مراجعه به این مجموعه")
		case "FIRST_ONLINE_BOOKING":
			out = append(out, "ویژهٔ اولین رزرو آنلاین در این مجموعه")
		case "COMPLETED_VISIT_COUNT":
			if r.Mode == "nth" {
				out = append(out, "هر "+money(int64(r.Count))+" مراجعه، یک تخفیف")
			} else {
				out = append(out, "حداقل "+money(int64(r.Count))+" مراجعهٔ انجام‌شده")
			}
		case "VISITS_WITHIN_PERIOD":
			out = append(out, "حداقل "+money(int64(r.Count))+" مراجعهٔ انجام‌شده در ماه شمسی جاری")
		case "DAYS_SINCE_LAST_VISIT":
			out = append(out, "حداقل "+money(int64(r.Count))+" روز از آخرین مراجعه گذشته باشد")
		case "BIRTHDAY_WINDOW":
			out = append(out, "ویژهٔ بازهٔ تولد ثبت‌شده توسط مشتری")
		case "ANNIVERSARY_WINDOW":
			out = append(out, "ویژهٔ سالگرد اولین مراجعه")
		case "LAST_MINUTE_HOURS":
			out = append(out, "نوبت‌های آزاد تا "+money(int64(r.Count))+" ساعت آینده")
		case "ADVANCE_BOOKING_DAYS":
			out = append(out, "رزرو حداقل "+money(int64(r.Count))+" روز زودتر")
		case "APPOINTMENT_TOMORROW":
			out = append(out, "فقط نوبت‌های آزاد فردا")
		case "CUSTOMER_IN_SEGMENT":
			out = append(out, "ویژهٔ گروه منتخب مشتریان")
		case "RETURNING_CUSTOMER":
			out = append(out, "ویژهٔ مشتریان دارای مراجعهٔ انجام‌شده")
		case "TOTAL_HISTORICAL_SPEND":
			out = append(out, "پس از رسیدن مجموع دریافتی خدمات به حد مشخص‌شده")
		case "BUNDLE_SERVICES":
			out = append(out, "خدمات پکیج باید با هم انتخاب شوند")
		case "MAX_CAPACITY_PERCENT":
			out = append(out, "مشروط به ظرفیت خالی روز رزرو")
		case "ASSOCIATED_WITHIN_DAYS":
			out = append(out, "تا "+money(int64(r.Count))+" روز پس از آشنایی با مجموعه")
		}
	}
	if len(d.AnyOf) > 0 {
		out = append(out, "احراز یکی از گروه‌های شرایط در جزئیات رزرو لازم است")
	}
	if len(d.EmployeeIDs) > 0 {
		out = append(out, "با آرایشگر منتخب مجموعه")
	}
	if len(d.Schedule.Hours) > 0 {
		for _, w := range d.Schedule.Hours {
			out = append(out, "در بازهٔ "+w.Start+" تا "+w.End)
		}
	}
	if len(d.Schedule.Weekdays) > 0 {
		names := []string{"یکشنبه", "دوشنبه", "سه‌شنبه", "چهارشنبه", "پنجشنبه", "جمعه", "شنبه"}
		days := ""
		for _, day := range d.Schedule.Weekdays {
			if days != "" {
				days += "، "
			}
			days += names[day]
		}
		out = append(out, days)
	}
	if d.Schedule.AppointmentFrom != nil || d.Schedule.AppointmentUntil != nil {
		out = append(out, "فقط در بازهٔ زمانی منتخب تقویم")
	}
	if d.Discount.Minimum != "0" {
		out = append(out, "حداقل مبلغ خدمات مشمول: "+d.Discount.Minimum+" ریال")
	}
	if d.Reward.Kind != "none" {
		out = append(out, "هدیه پس از تکمیل مراجعه‌های لازم فعال می‌شود")
	}
	out = append(out, "تخفیف نهایی هنگام رزرو بررسی می‌شود؛ هم‌زمان یک پیشنهاد اعمال می‌شود")
	return out
}
func card(o Offer, username, name string) Card {
	d := o.Definition
	return Card{ID: o.ID, BusinessID: o.BusinessID, Username: username, BusinessName: name, Name: d.Name, Description: d.Description, Message: d.Message, Discount: d.Discount, ServiceIDs: d.ServiceIDs, ExcludedServiceIDs: d.ExcludedServiceIDs, ExpiresAt: d.Schedule.ExpiresAt, Conditions: conditions(d), Visibility: d.Visibility, Private: !d.Visibility.Public, Status: "available"}
}
func (s Store) Public(ctx context.Context, username string) (Cards, error) {
	out := Cards{Items: []Card{}}
	var biz, name string
	var now time.Time
	var raw []byte
	if e := s.DB.QueryRow(ctx, `SELECT id,document->>'name',clock_timestamp(),document FROM businesses WHERE username=$1 AND published`, username).Scan(&biz, &name, &now, &raw); e == pgx.ErrNoRows {
		return out, ErrMissing
	} else if e != nil {
		return out, e
	}
	list, e := loadOffers(ctx, s.DB, biz, now)
	if e != nil {
		return out, e
	}
	cs, e := candidates(ctx, s.DB, biz, "", now, "", list)
	if e != nil {
		return out, e
	}
	var catalog struct {
		Services []struct {
			ID       string `json:"id"`
			Archived bool   `json:"archived"`
			Duration int    `json:"duration_minutes"`
		} `json:"services"`
	}
	if e = json.Unmarshal(raw, &catalog); e != nil {
		return out, e
	}
	for _, c := range cs {
		d := c.Offer.Definition
		if !d.Visibility.Public || !d.Visibility.Profile {
			continue
		}
		if d.GlobalLimit > 0 && c.GlobalUsage >= d.GlobalLimit {
			continue
		}
		budget, _ := Amount(d.Budget)
		if budget > 0 && c.Spent >= budget {
			continue
		}
		availableService := false
		for _, svc := range catalog.Services {
			fitsSlot := true
			if d.TemplateID == "empty_slot" && d.Schedule.AppointmentFrom != nil && d.Schedule.AppointmentUntil != nil {
				fitsSlot = time.Duration(svc.Duration)*time.Minute <= d.Schedule.AppointmentUntil.Sub(*d.Schedule.AppointmentFrom)
			}
			availableService = availableService || (fitsSlot && !svc.Archived && (len(d.ServiceIDs) == 0 || contains(d.ServiceIDs, svc.ID)) && !contains(d.ExcludedServiceIDs, svc.ID))
		}
		if !availableService {
			continue
		}
		if d.TemplateID == "empty_slot" && d.Schedule.AppointmentFrom != nil && d.Schedule.AppointmentUntil != nil {
			working, err := workingInterval(raw, *d.Schedule.AppointmentFrom, *d.Schedule.AppointmentUntil)
			if err != nil {
				return out, err
			}
			if !working {
				continue
			}
			var busy bool
			if e = s.DB.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM appointments WHERE business_id=$1 AND starts_at<$3 AND ends_at>$2 AND status IN ('held','confirmed','in_progress','completed') AND (status<>'held' OR hold_expires_at>clock_timestamp()))`, biz, d.Schedule.AppointmentFrom, d.Schedule.AppointmentUntil).Scan(&busy); e != nil {
				return out, e
			}
			if busy || !d.Schedule.AppointmentUntil.After(now) {
				continue
			}
		}
		v := card(c.Offer, username, name)
		if d.GlobalLimit > 0 {
			left := max(0, d.GlobalLimit-c.GlobalUsage)
			v.Remaining = &left
		}
		out.Items = append(out.Items, v)
	}
	return out, nil
}
