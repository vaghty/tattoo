package shop

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5"
	"time"
)

// CalendarSpan deliberately contains no identity, contact, or appointment IDs.
type CalendarSpan struct {
	Start string `json:"start"`
	End   string `json:"end"`
	State string `json:"state"`
}
type CalendarDay struct {
	Date         string         `json:"date"`
	Spans        []CalendarSpan `json:"spans"`
	Appointments []Appointment  `json:"appointments,omitempty"`
}
type CalendarRange struct {
	Days []CalendarDay `json:"days"`
}

// Schedule reads the entire visible range from one snapshot. actor is only supplied
// by the authenticated provider adapter; public reads require a published username.
func (s Store) Schedule(ctx context.Context, actor int64, username, from, to string) (CalendarRange, error) {
	out := CalendarRange{Days: []CalendarDay{}}
	first, e := parseDate(from)
	if e != nil {
		return out, e
	}
	last, e := parseDate(to)
	if e != nil || last.Before(first) || last.Sub(first) > 41*24*time.Hour {
		return out, ErrInvalid
	}
	tx, e := s.DB.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if e != nil {
		return out, e
	}
	defer tx.Rollback(ctx)
	var w Workspace
	var doc []byte
	if actor != 0 {
		w, e = read(ctx, tx, actor, false)
	} else {
		e = tx.QueryRow(ctx, `SELECT b.id,b.document FROM businesses b JOIN business_usernames u ON u.business_id=b.id WHERE u.username=$1 AND b.published`, username).Scan(&w.ID, &doc)
		if e == nil {
			e = json.Unmarshal(doc, &w.Document)
		}
	}
	if errors.Is(e, pgx.ErrNoRows) || w.ID == "" && e == nil {
		return out, ErrMissing
	}
	if e != nil {
		return out, e
	}
	var now time.Time
	if e = tx.QueryRow(ctx, `SELECT clock_timestamp()`).Scan(&now); e != nil {
		return out, e
	}
	// Provider history also resolves cancellation notices. Occupancy stays separate:
	// calendarSpans ignores cancelled rows, and public reads never select them.
	rows, e := tx.Query(ctx, `SELECT a.id,a.client_id,c.name,a.service_id,a.service_name,COALESCE(a.price_rial::text,''),a.starts_at,a.ends_at,a.status,a.version,a.services,a.payment_mode,a.online_rial::text,a.offline_rial::text,a.customer_id IS NOT NULL,a.appointment_kind FROM appointments a JOIN shop_clients c ON c.business_id=a.business_id AND c.id=a.client_id WHERE a.business_id=$1 AND a.starts_at>=$2 AND a.starts_at<$3 AND (a.status IN ('held','confirmed','in_progress','completed') OR ($5::boolean AND a.status='cancelled' AND (a.customer_id IS NULL OR a.payment_status IN ('none','simulated_succeeded','paid','refunded')))) AND (a.status<>'held' OR a.hold_expires_at>$4) ORDER BY a.starts_at,a.id`, w.ID, first, last.AddDate(0, 0, 1), now, actor != 0)
	if e != nil {
		return out, e
	}
	byDay := map[string][]Appointment{}
	for rows.Next() {
		var a Appointment
		if e = rows.Scan(&a.ID, &a.ClientID, &a.ClientName, &a.ServiceID, &a.ServiceName, &a.Price, &a.Start, &a.End, &a.Status, &a.Version, &a.Services, &a.PaymentMode, &a.Online, &a.Offline, &a.CustomerBooking, &a.Kind); e != nil {
			rows.Close()
			return out, e
		}
		key := a.Start.In(Tehran).Format("2006-01-02")
		byDay[key] = append(byDay[key], a)
	}
	e = rows.Err()
	rows.Close()
	if e != nil {
		return out, e
	}
	horizon := 180
	if actor == 0 {
		horizon = 60
	}
	for d := first; !d.After(last); d = d.AddDate(0, 0, 1) {
		key := d.Format("2006-01-02")
		appointments := byDay[key]
		dayDoc := w.Document
		if d.After(now.In(Tehran).AddDate(0, 0, horizon)) {
			dayDoc = Document{}
		}
		day := CalendarDay{Date: key, Spans: calendarSpans(dayDoc, d, appointments, now)}
		if actor != 0 {
			for _, a := range appointments {
				if a.Status != "held" {
					day.Appointments = append(day.Appointments, a)
				}
			}
		}
		out.Days = append(out.Days, day)
	}
	return out, tx.Commit(ctx)
}

func calendarSpans(doc Document, date time.Time, appointments []Appointment, now time.Time) []CalendarSpan {
	// Minute precision preserves existing services and hours; adjacent states coalesce.
	states := make([]string, 1440)
	for i := range states {
		states[i] = "closed"
	}
	for _, v := range clipFree(effective(doc, date), date, now) {
		a, _ := minutes(v.Start)
		b, _ := minutes(v.End)
		for i := a; i < b; i++ {
			states[i] = "free"
		}
	}
	for _, v := range appointments {
		if v.Status == "cancelled" || v.Status == "pending" {
			continue
		}
		a := v.Start.In(Tehran)
		b := v.End.In(Tehran)
		state := "booked"
		if v.Status == "held" {
			state = "locked"
		}
		for i := a.Hour()*60 + a.Minute(); i < b.Hour()*60+b.Minute(); i++ {
			states[i] = state
		}
	}
	out := []CalendarSpan{}
	start := 0
	for i := 1; i <= 1440; i++ {
		if i == 1440 || states[i] != states[start] {
			out = append(out, CalendarSpan{clock(start), clock(i), states[start]})
			start = i
		}
	}
	return out
}
