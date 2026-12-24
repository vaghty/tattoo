package shop

import (
	"context"
	"crypto/sha256"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"strconv"
	"time"
	"vaghty.com/barbers/internal/offers"
	"vaghty.com/barbers/internal/postgres"
)

type Progress struct {
	Status    string `json:"status"`
	Collected string `json:"collected_rial"`
}
type Stats struct {
	Clients    int    `json:"clients"`
	Completed  int    `json:"completed"`
	InProgress int    `json:"in_progress"`
	Income     string `json:"income_rial"`
	Views      int    `json:"profile_views"`
}

func (s Store) Progress(ctx context.Context, actor int64, key, id string, version int64, in Progress) (postgres.Result, error) {
	if s.SchedulingOnly {
		if in.Collected != "" && in.Collected != "0" {
			return postgres.Result{}, ErrInvalid
		}
		in.Collected = "0"
	}
	amount, e := strconv.ParseInt(in.Collected, 10, 64)
	if e != nil || amount < 0 || amount > 100000000000 || (in.Status != "in_progress" && in.Status != "completed") || (in.Status != "completed" && amount != 0) {
		return postgres.Result{}, ErrInvalid
	}
	return s.authorizedCommand(ctx, actor, key, "appointment.progress", struct {
		ID      string
		Version int64
		Input   Progress
	}{id, version, in}, func(tx pgx.Tx) error {
		return s.authorizeAppointmentLifecycle(ctx, tx, actor, id)
	}, func(tx pgx.Tx) (any, error) {
		if err := setProviderSchedulingContext(ctx, tx, actor); err != nil {
			return nil, err
		}
		w, e := read(ctx, tx, actor, true)
		if e != nil {
			return nil, e
		}
		var now time.Time
		if e = tx.QueryRow(ctx, `SELECT clock_timestamp()`).Scan(&now); e != nil {
			return nil, e
		}
		// Starting/finishing is an observed operation, never allowed for a future day.
		prior := "confirmed"
		if in.Status == "completed" {
			prior = "in_progress"
		}
		var kind, client string
		e = tx.QueryRow(ctx, `SELECT appointment_kind,client_id FROM appointments WHERE business_id=$1 AND id=$2 AND version=$3 AND status=$4 FOR UPDATE`, w.ID, id, version, prior).Scan(&kind, &client)
		if e == pgx.ErrNoRows {
			return nil, ErrStale
		}
		if e != nil {
			return nil, e
		}
		if kind == tattooManualKind {
			if amount != 0 {
				return nil, ErrInvalid
			}
			if e = s.tattooManualAccess(ctx, tx, actor, w); e != nil {
				return nil, e
			}
		}
		// Scheduling-only progression is a status edit, not receipt recording.
		// Retain historical financial snapshots exactly; do not zero offline amounts.
		tag, e := tx.Exec(ctx, `UPDATE appointments SET status=$4,offline_rial=CASE WHEN $8::boolean THEN offline_rial ELSE $5 END,collected_rial=CASE WHEN $8::boolean THEN collected_rial ELSE $5+online_rial END,version=version+1,completed_at=CASE WHEN $4='completed' THEN clock_timestamp() ELSE NULL END WHERE business_id=$1 AND id=$2 AND version=$3 AND status=$6 AND (starts_at AT TIME ZONE 'Asia/Tehran')::date<=($7::timestamptz AT TIME ZONE 'Asia/Tehran')::date AND (payment_mode<>'wallet' OR (CASE WHEN $8::boolean THEN offline_rial ELSE $5 END)+online_rial<=price_rial) AND NOT EXISTS(SELECT 1 FROM money_payments p WHERE p.booking_id=appointments.id AND p.purpose='settlement' AND p.state NOT IN ('paid','failed'))`, w.ID, id, version, in.Status, amount, prior, now, s.SchedulingOnly)
		if e != nil {
			return nil, e
		}
		if tag.RowsAffected() != 1 {
			return nil, ErrStale
		}
		if in.Status == "completed" && kind != tattooManualKind {
			if e = (offers.Store{DB: s.DB, Identity: s.Identity}).IssueForClient(ctx, tx, w.ID, client); e != nil {
				return nil, e
			}
		}
		if e = event(ctx, tx, actor, w.ID, "appointment."+in.Status, id); e != nil {
			return nil, e
		}
		if kind == tattooManualKind {
			if e = s.tattooManualAccess(ctx, tx, actor, w); e != nil {
				return nil, e
			}
		}
		return map[string]string{"id": id, "status": in.Status}, nil
	})
}
func (s Store) Stats(ctx context.Context, actor int64, date string) (Stats, error) {
	var out Stats
	d, e := parseDate(date)
	if e != nil {
		return out, e
	}
	e = s.DB.QueryRow(ctx, `SELECT count(DISTINCT a.client_id) FILTER(WHERE a.status IN ('confirmed','in_progress','completed')),count(*) FILTER(WHERE a.status='completed'),count(*) FILTER(WHERE a.status='in_progress') FROM appointments a JOIN businesses b ON b.id=a.business_id WHERE b.owner_id=$1 AND a.starts_at>=$2 AND a.starts_at<$3`, actor, d, d.AddDate(0, 0, 1)).Scan(&out.Clients, &out.Completed, &out.InProgress)
	if e != nil {
		return out, e
	}
	e = s.DB.QueryRow(ctx, `SELECT COALESCE(sum(collected_rial),0)::text FROM appointments a JOIN businesses b ON b.id=a.business_id WHERE b.owner_id=$1 AND a.status='completed' AND a.completed_at>=$2 AND a.completed_at<$3`, actor, d, d.AddDate(0, 0, 1)).Scan(&out.Income)
	if e != nil {
		return out, e
	}
	e = s.DB.QueryRow(ctx, `SELECT count(*) FROM profile_views v JOIN businesses b ON b.id=v.business_id WHERE b.owner_id=$1 AND v.day=$2::date`, actor, date).Scan(&out.Views)
	return out, e
}
func (s Store) View(ctx context.Context, id, visitor string) error {
	hash := sha256.Sum256([]byte(visitor))
	_, e := s.DB.Exec(ctx, `INSERT INTO profile_views(business_id,day,visitor_key) SELECT id,(clock_timestamp() AT TIME ZONE 'Asia/Tehran')::date,$2 FROM businesses WHERE id=$1 AND published ON CONFLICT DO NOTHING`, id, hash[:])
	return e
}

type Move struct {
	Date  string `json:"date"`
	Start string `json:"start"`
}

func (s Store) Move(ctx context.Context, actor int64, key, id string, version int64, in Move) (postgres.Result, error) {
	d, e := parseDate(in.Date)
	m, ok := minutes(in.Start)
	if e != nil || !ok {
		return postgres.Result{}, ErrInvalid
	}
	start := d.Add(time.Duration(m) * time.Minute)
	return s.authorizedCommand(ctx, actor, key, "appointment.move", struct {
		ID      string
		Version int64
		Input   Move
	}{id, version, in}, func(tx pgx.Tx) error {
		return s.authorizeAppointmentLifecycle(ctx, tx, actor, id)
	}, func(tx pgx.Tx) (any, error) {
		if err := setProviderSchedulingContext(ctx, tx, actor); err != nil {
			return nil, err
		}
		w, e := read(ctx, tx, actor, true)
		if e != nil {
			return nil, e
		}
		var oldStart, oldEnd time.Time
		var kind string
		rowErr := tx.QueryRow(ctx, `SELECT starts_at,ends_at,appointment_kind FROM appointments WHERE business_id=$1 AND id=$2 AND version=$3 AND status='confirmed' FOR UPDATE`, w.ID, id, version).Scan(&oldStart, &oldEnd, &kind)
		if rowErr != nil && rowErr != pgx.ErrNoRows {
			return nil, rowErr
		}
		// Waiting for the appointment lock can carry the move past its cutoff.
		var now time.Time
		if e = tx.QueryRow(ctx, `SELECT clock_timestamp()`).Scan(&now); e != nil {
			return nil, e
		}
		if start.Before(now) || start.After(now.AddDate(0, 0, 180)) {
			return nil, ErrInvalid
		}
		if rowErr == pgx.ErrNoRows || !now.Before(oldStart) {
			return nil, ErrStale
		}
		if kind == tattooManualKind {
			if !validTattooManualMove(start, oldEnd.Sub(oldStart)) {
				return nil, ErrInvalid
			}
			if e = s.tattooManualAccess(ctx, tx, actor, w); e != nil {
				return nil, e
			}
		}
		end := start.Add(oldEnd.Sub(oldStart))
		if !fits(w.Document, start, end) {
			return nil, ErrConflict
		}
		if e = offers.ValidateMove(ctx, tx, w.ID, id, start, end); e != nil {
			return nil, e
		}
		// The original start can pass during validation even while the row is locked.
		tag, e := tx.Exec(ctx, `
			UPDATE appointments SET starts_at=$3,ends_at=$4,version=version+1
			WHERE business_id=$1 AND id=$2 AND starts_at>clock_timestamp() AND $3::timestamptz>clock_timestamp()
		`, w.ID, id, start, end)
		if e != nil {
			if pe, ok := e.(*pgconn.PgError); ok && pe.Code == "23P01" {
				return nil, ErrConflict
			}
			return nil, e
		}
		if tag.RowsAffected() != 1 {
			return nil, ErrStale
		}
		if e = event(ctx, tx, actor, w.ID, "appointment.moved", id); e != nil {
			return nil, e
		}
		if kind == tattooManualKind {
			if e = tx.QueryRow(ctx, `SELECT clock_timestamp()`).Scan(&now); e != nil {
				return nil, e
			}
			if !start.After(now) || !now.Before(oldStart) {
				return nil, ErrStale
			}
			if e = s.tattooManualAccess(ctx, tx, actor, w); e != nil {
				return nil, e
			}
		}
		return map[string]string{"id": id}, nil
	})
}
func clipFree(intervals []Interval, date, now time.Time) []Interval {
	day := date.Format("2006-01-02")
	today := now.In(Tehran).Format("2006-01-02")
	if day < today {
		return []Interval{}
	}
	if day > today {
		return intervals
	}
	local := now.In(Tehran)
	minimum := ((local.Hour()*60+local.Minute())/5 + 1) * 5
	out := []Interval{}
	for _, i := range intervals {
		a, _ := minutes(i.Start)
		b, _ := minutes(i.End)
		if a < minimum {
			a = minimum
		}
		if a < b {
			out = append(out, Interval{Start: clock(a), End: clock(b)})
		}
	}
	return out
}

func (s Store) ArchiveClient(ctx context.Context, actor int64, key, id string, version int64) (postgres.Result, error) {
	return s.command(ctx, actor, key, "client.archive", struct {
		ID      string
		Version int64
	}{id, version}, func(tx pgx.Tx) (any, error) {
		w, e := read(ctx, tx, actor, true)
		if e != nil {
			return nil, e
		}
		tag, e := tx.Exec(ctx, `UPDATE shop_clients SET archived=true,version=version+1 WHERE business_id=$1 AND id=$2 AND version=$3 AND NOT archived`, w.ID, id, version)
		if e != nil {
			return nil, e
		}
		if tag.RowsAffected() != 1 {
			return nil, ErrStale
		}
		return map[string]string{"id": id}, event(ctx, tx, actor, w.ID, "client.archived", id)
	})
}
