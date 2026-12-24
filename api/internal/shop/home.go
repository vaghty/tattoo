package shop

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5"
)

type HomeSummary struct {
	Total          int    `json:"total"`
	Remaining      int    `json:"remaining"`
	Completed      int    `json:"completed"`
	Cancelled      int    `json:"cancelled"`
	Scheduled      string `json:"scheduled_rial"`
	Outstanding    string `json:"outstanding_rial"`
	WorkingMinutes int    `json:"working_minutes"`
	BookedMinutes  int    `json:"booked_minutes"`
	FreeMinutes    int    `json:"free_minutes"`
	OnlineBookings int    `json:"online_bookings"`
}
type HomeDay struct {
	Date         string `json:"date"`
	Appointments int    `json:"appointments"`
	Completed    int    `json:"completed"`
	Income       string `json:"income_rial"`
}
type Home struct {
	Workspace   Workspace   `json:"workspace"`
	Date        string      `json:"date"`
	GeneratedAt time.Time   `json:"generated_at"`
	Calendar    Calendar    `json:"calendar"`
	Stats       Stats       `json:"stats"`
	Summary     HomeSummary `json:"summary"`
	Week        []HomeDay   `json:"week"`
	Revision    string      `json:"revision"`
}

// Home reads one repeatable snapshot so a concurrent confirmation cannot produce
// contradictory totals, capacity and agenda. Money stays integer-valued in SQL.
func (s Store) Home(ctx context.Context, actor int64, date string) (Home, error) {
	out := Home{Date: date, Calendar: Calendar{Date: date, Appointments: []Appointment{}, Free: []Interval{}}, Stats: Stats{Income: "0"}, Summary: HomeSummary{Scheduled: "0", Outstanding: "0"}, Week: []HomeDay{}}
	d, err := parseDate(date)
	if err != nil {
		return out, err
	}
	if err = s.expireProviderHolds(ctx, actor); err != nil {
		return out, err
	}
	tx, err := s.DB.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return out, err
	}
	defer tx.Rollback(ctx)
	if err = tx.QueryRow(ctx, `SELECT clock_timestamp()`).Scan(&out.GeneratedAt); err != nil {
		return out, err
	}
	w, err := read(ctx, tx, actor, false)
	if err != nil {
		return out, err
	}
	out.Workspace = w
	appointments := []Appointment{}
	// Refunded is a payment outcome, not an instruction to hide lifecycle history.
	rows, err := tx.Query(ctx, `SELECT a.id,a.client_id,c.name,a.service_id,a.service_name,COALESCE(a.price_rial::text,''),a.starts_at,a.ends_at,a.status,a.version,a.services,a.payment_mode,a.online_rial::text,a.offline_rial::text,a.customer_id IS NOT NULL,a.appointment_kind FROM appointments a JOIN shop_clients c ON c.business_id=a.business_id AND c.id=a.client_id WHERE a.business_id=$1 AND a.starts_at>=$2 AND a.starts_at<$3 AND (a.customer_id IS NULL OR a.status='held' OR a.payment_status IN ('none','simulated_succeeded','paid','refunded')) ORDER BY a.starts_at,a.id`, w.ID, d, d.AddDate(0, 0, 1))
	if err != nil {
		return out, err
	}
	for rows.Next() {
		var a Appointment
		if err = rows.Scan(&a.ID, &a.ClientID, &a.ClientName, &a.ServiceID, &a.ServiceName, &a.Price, &a.Start, &a.End, &a.Status, &a.Version, &a.Services, &a.PaymentMode, &a.Online, &a.Offline, &a.CustomerBooking, &a.Kind); err != nil {
			rows.Close()
			return out, err
		}
		appointments = append(appointments, a)
		if a.Status != "held" && a.Status != "pending" {
			out.Calendar.Appointments = append(out.Calendar.Appointments, a)
		}
		if a.Status != "cancelled" && a.Status != "pending" {
			out.Summary.BookedMinutes += int(a.End.Sub(a.Start) / time.Minute)
		}
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return out, err
	}
	out.Calendar.Free = clipFree(free(w.Document, d, appointments), d, out.GeneratedAt)
	out.Summary.WorkingMinutes = intervalMinutes(effective(w.Document, d))
	out.Summary.FreeMinutes = intervalMinutes(out.Calendar.Free)
	err = tx.QueryRow(ctx, `SELECT
 count(*) FILTER(WHERE status IN ('confirmed','in_progress','completed')),
 count(*) FILTER(WHERE status IN ('confirmed','in_progress')),
 count(*) FILTER(WHERE status='completed'),
 count(*) FILTER(WHERE status='cancelled' AND (customer_id IS NULL OR payment_status IN ('none','simulated_succeeded','paid','refunded'))),
 COALESCE(sum(price_rial) FILTER(WHERE status IN ('confirmed','in_progress','completed')),0)::text,
 COALESCE(sum(GREATEST(price_rial-collected_rial,0)) FILTER(WHERE status='completed'),0)::text,
 count(*) FILTER(WHERE customer_id IS NOT NULL AND status IN ('confirmed','in_progress','completed')),
 count(DISTINCT client_id) FILTER(WHERE status IN ('confirmed','in_progress','completed')),
 count(*) FILTER(WHERE status='in_progress')
 FROM appointments WHERE business_id=$1 AND starts_at>=$2 AND starts_at<$3`, w.ID, d, d.AddDate(0, 0, 1)).Scan(&out.Summary.Total, &out.Summary.Remaining, &out.Summary.Completed, &out.Summary.Cancelled, &out.Summary.Scheduled, &out.Summary.Outstanding, &out.Summary.OnlineBookings, &out.Stats.Clients, &out.Stats.InProgress)
	if err != nil {
		return out, err
	}
	out.Stats.Completed = out.Summary.Completed
	if err = tx.QueryRow(ctx, `SELECT count(*) FROM profile_views WHERE business_id=$1 AND day=$2::date`, w.ID, date).Scan(&out.Stats.Views); err != nil {
		return out, err
	}
	// Two bounded range scans aggregate the whole week; Tehran determines both
	// appointment days and receipt days, which can differ.
	rows, err = tx.Query(ctx, `WITH days AS (
 SELECT generate_series($2::date,$3::date,interval '1 day')::date AS day
), booked AS (
 SELECT (starts_at AT TIME ZONE 'Asia/Tehran')::date AS day,
 count(*) FILTER(WHERE status IN ('confirmed','in_progress','completed')) AS appointments,
 count(*) FILTER(WHERE status='completed') AS completed
 FROM appointments WHERE business_id=$1 AND starts_at >= $4 AND starts_at < $5 GROUP BY 1
), receipts AS (
 SELECT (completed_at AT TIME ZONE 'Asia/Tehran')::date AS day,sum(collected_rial) AS income
 FROM appointments WHERE business_id=$1 AND status='completed' AND completed_at >= $4 AND completed_at < $5 GROUP BY 1
) SELECT to_char(days.day,'YYYY-MM-DD'),COALESCE(booked.appointments,0),COALESCE(booked.completed,0),COALESCE(receipts.income,0)::text
 FROM days LEFT JOIN booked USING(day) LEFT JOIN receipts USING(day) ORDER BY days.day`, w.ID, d.AddDate(0, 0, -6).Format("2006-01-02"), date, d.AddDate(0, 0, -6), d.AddDate(0, 0, 1))
	if err != nil {
		return out, err
	}
	for rows.Next() {
		var item HomeDay
		if err = rows.Scan(&item.Date, &item.Appointments, &item.Completed, &item.Income); err != nil {
			rows.Close()
			return out, err
		}
		out.Week = append(out.Week, item)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return out, err
	}
	out.Stats.Income = out.Week[6].Income
	// Exclude fetch time from content revision; include clipping and all metrics.
	revision := out
	revision.GeneratedAt = time.Time{}
	body, err := json.Marshal(revision)
	if err != nil {
		return out, err
	}
	digest := sha256.Sum256(body)
	out.Revision = hex.EncodeToString(digest[:16])
	return out, tx.Commit(ctx)
}
func intervalMinutes(intervals []Interval) int {
	total := 0
	for _, v := range intervals {
		a, _ := minutes(v.Start)
		b, _ := minutes(v.End)
		if b > a {
			total += b - a
		}
	}
	return total
}
