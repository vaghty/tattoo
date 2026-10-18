package shop

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

type ReportTotals struct {
	Appointments         int    `json:"appointments"`
	Completed            int    `json:"completed"`
	Cancelled            int    `json:"cancelled"`
	OnlineBookings       int    `json:"online_bookings"`
	ManualBookings       int    `json:"manual_bookings"`
	ScheduledMinutes     int    `json:"scheduled_minutes"`
	ScheduledValue       string `json:"scheduled_value_rial"`
	RecordedReceipts     string `json:"recorded_receipts_rial"`
	OnlineReceipts       string `json:"online_receipts_rial"`
	OfflineReceipts      string `json:"offline_receipts_rial"`
	CompletedOutstanding string `json:"completed_outstanding_rial"`
}
type ReportDay struct {
	Date string `json:"date"`
	ReportTotals
}
type ReportService struct {
	ID                  string `json:"id"`
	Name                string `json:"name"`
	CompletedSelections int    `json:"completed_selections"`
}
type BusinessReport struct {
	From              string          `json:"from"`
	To                string          `json:"to"`
	Timezone          string          `json:"timezone"`
	Basis             string          `json:"basis"`
	GeneratedAt       time.Time       `json:"generated_at"`
	Summary           ReportTotals    `json:"summary"`
	CompletedClients  int             `json:"completed_clients"`
	NewClients        int             `json:"new_clients"`
	ReturningClients  int             `json:"returning_clients"`
	Days              []ReportDay     `json:"days"`
	Services          []ReportService `json:"services"`
	ServicesTruncated bool            `json:"services_truncated"`
}

func reportRange(from, to string, now time.Time) (time.Time, time.Time, error) {
	if from == "" && to == "" {
		end, err := parseDate(now.In(Tehran).Format("2006-01-02"))
		if err != nil {
			return time.Time{}, time.Time{}, err
		}
		return end.AddDate(0, 0, -29), end.AddDate(0, 0, 1), nil
	}
	a, err := parseDate(from)
	if err != nil {
		return a, a, err
	}
	b, err := parseDate(to)
	if err != nil {
		return a, b, err
	}
	end := b.AddDate(0, 0, 1)
	if b.Before(a) || end.After(a.AddDate(0, 0, 366)) {
		return a, end, ErrInvalid
	}
	return a, end, nil
}

const reportAggregate = `count(*) FILTER(WHERE a.status<>'cancelled'),count(*) FILTER(WHERE a.status='completed'),count(*) FILTER(WHERE a.status='cancelled'),count(*) FILTER(WHERE a.status<>'cancelled' AND a.customer_id IS NOT NULL),count(*) FILTER(WHERE a.status<>'cancelled' AND a.customer_id IS NULL),COALESCE(sum(extract(epoch from (a.ends_at-a.starts_at))/60) FILTER(WHERE a.status<>'cancelled'),0)::bigint,COALESCE(sum(a.price_rial) FILTER(WHERE a.status<>'cancelled'),0)::text,COALESCE(sum(a.collected_rial) FILTER(WHERE a.status='completed'),0)::text,COALESCE(sum(a.online_rial) FILTER(WHERE a.status='completed'),0)::text,COALESCE(sum(a.offline_rial) FILTER(WHERE a.status='completed'),0)::text,COALESCE(sum(GREATEST(a.price_rial-a.collected_rial,0)) FILTER(WHERE a.status='completed'),0)::text`

func reportDest(t *ReportTotals) []any {
	return []any{&t.Appointments, &t.Completed, &t.Cancelled, &t.OnlineBookings, &t.ManualBookings, &t.ScheduledMinutes, &t.ScheduledValue, &t.RecordedReceipts, &t.OnlineReceipts, &t.OfflineReceipts, &t.CompletedOutstanding}
}
func emptyReportTotals() ReportTotals {
	return ReportTotals{ScheduledValue: "0", RecordedReceipts: "0", OnlineReceipts: "0", OfflineReceipts: "0", CompletedOutstanding: "0"}
}

// Report is an appointment-start-date cohort, using current persisted status and
// receipts at generated_at. It is not cash flow, profit, historical capacity or
// causal campaign attribution. All amounts remain exact decimal Rial strings.
func (s Store) Report(ctx context.Context, actor int64, from, to string) (BusinessReport, error) {
	out := BusinessReport{Timezone: "Asia/Tehran", Basis: "appointment_start_date", Summary: emptyReportTotals(), Days: []ReportDay{}, Services: []ReportService{}}
	tx, err := s.DB.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return out, err
	}
	defer tx.Rollback(ctx)
	if err = tx.QueryRow(ctx, `SELECT clock_timestamp()`).Scan(&out.GeneratedAt); err != nil {
		return out, err
	}
	start, end, err := reportRange(from, to, out.GeneratedAt)
	if err != nil {
		return out, err
	}
	out.From = start.Format("2006-01-02")
	out.To = end.AddDate(0, 0, -1).Format("2006-01-02")
	w, err := read(ctx, tx, actor, false)
	if err != nil {
		return out, err
	}
	if w.ID == "" {
		return out, ErrMissing
	}
	where := ` FROM appointments a WHERE a.business_id=$1 AND a.starts_at>=$2 AND a.starts_at<$3 AND ` + realRecordedAppointment
	args := []any{w.ID, start, end}
	if err = tx.QueryRow(ctx, `SELECT `+reportAggregate+where, args...).Scan(reportDest(&out.Summary)...); err != nil {
		return out, err
	}
	rows, err := tx.Query(ctx, `SELECT (a.starts_at AT TIME ZONE 'Asia/Tehran')::date::text,`+reportAggregate+where+` GROUP BY 1 ORDER BY 1`, args...)
	if err != nil {
		return out, err
	}
	days := map[string]ReportTotals{}
	for rows.Next() {
		var day string
		var totals ReportTotals
		dest := append([]any{&day}, reportDest(&totals)...)
		if err = rows.Scan(dest...); err != nil {
			rows.Close()
			return out, err
		}
		days[day] = totals
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return out, err
	}
	for d := start; d.Before(end); d = d.AddDate(0, 0, 1) {
		key := d.Format("2006-01-02")
		totals, ok := days[key]
		if !ok {
			totals = emptyReportTotals()
		}
		out.Days = append(out.Days, ReportDay{Date: key, ReportTotals: totals})
	}
	err = tx.QueryRow(ctx, `WITH cohort AS (SELECT DISTINCT a.client_id`+where+` AND a.status='completed') SELECT count(*),count(*) FILTER(WHERE NOT EXISTS(SELECT 1 FROM appointments p WHERE p.business_id=$1 AND p.client_id=c.client_id AND p.status='completed' AND p.payment_mode<>'mock' AND p.starts_at<$2)) FROM cohort c`, args...).Scan(&out.CompletedClients, &out.NewClients)
	if err != nil {
		return out, err
	}
	out.ReturningClients = out.CompletedClients - out.NewClients
	// Historical service snapshots retain their names. A renamed service can have
	// more than one row; these are selections, not separate appointments/receipts.
	rows, err = tx.Query(ctx, `SELECT item->>'id',item->>'name',count(*) FROM appointments a CROSS JOIN LATERAL jsonb_array_elements(a.services) item WHERE a.business_id=$1 AND a.starts_at>=$2 AND a.starts_at<$3 AND a.status='completed' AND `+realRecordedAppointment+` GROUP BY 1,2 ORDER BY count(*) DESC,1,2 LIMIT 101`, args...)
	if err != nil {
		return out, err
	}
	for rows.Next() {
		var v ReportService
		if err = rows.Scan(&v.ID, &v.Name, &v.CompletedSelections); err != nil {
			rows.Close()
			return out, err
		}
		out.Services = append(out.Services, v)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return out, err
	}
	if len(out.Services) > 100 {
		out.Services = out.Services[:100]
		out.ServicesTruncated = true
	}
	return out, tx.Commit(ctx)
}
