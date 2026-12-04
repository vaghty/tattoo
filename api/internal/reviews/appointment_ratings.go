package reviews

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"vaghty.com/barbers/internal/postgres"
)

var ErrRatingIneligible = errors.New("reviews.appointment_ineligible")

type AppointmentRatingInput struct {
	Stars int `json:"stars"`
}
type AppointmentVote struct {
	Stars   int   `json:"stars"`
	Version int64 `json:"version"`
}
type AppointmentVoteState struct {
	Rating   *AppointmentVote `json:"rating"`
	Version  int64            `json:"version"`
	Eligible bool             `json:"eligible"`
}
type appointmentQuery interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

func validAppointmentID(id string) bool { return len(id) < 49 && strings.HasPrefix(id, "apt_") }

func lookupAppointmentVote(ctx context.Context, q appointmentQuery, customer int64, id string, lock bool) (AppointmentVoteState, error) {
	out := AppointmentVoteState{Version: 1}
	if !validAppointmentID(id) {
		return out, ErrMissing
	}
	var status string
	var stars *int
	sql := `SELECT a.status,r.stars,COALESCE(r.version,1)
  FROM appointments a LEFT JOIN appointment_ratings r ON r.appointment_id=a.id
  WHERE a.id=$1 AND a.customer_id=$2`
	if lock {
		sql += " FOR UPDATE OF a"
	}
	if err := q.QueryRow(ctx, sql, id, customer).Scan(&status, &stars, &out.Version); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			err = ErrMissing
		}
		return out, err
	}
	out.Eligible = status == "confirmed" || status == "in_progress" || status == "completed"
	if stars != nil {
		out.Rating = &AppointmentVote{Stars: *stars, Version: out.Version}
	}
	return out, nil
}

func (s Store) AppointmentRating(ctx context.Context, customer int64, id string) (AppointmentVoteState, error) {
	return lookupAppointmentVote(ctx, s.DB, customer, id, false)
}

func (s Store) ChangeAppointmentRating(ctx context.Context, customer int64, id, key string, version int64, input *AppointmentRatingInput) (postgres.Result, error) {
	if version < 1 || input != nil && (input.Stars < 1 || input.Stars > 5) {
		return postgres.Result{}, ErrInvalid
	}
	body, _ := json.Marshal(struct {
		ID      string
		Version int64
		Input   *AppointmentRatingInput
	}{id, version, input})
	cmd := postgres.Command{Realm: "customer", ActorID: strconv.FormatInt(customer, 10), Operation: "review.appointment", Key: key, Body: body, Authorize: func(tx pgx.Tx) error {
		_, err := lookupAppointmentVote(ctx, tx, customer, id, false)
		return err
	}}
	return postgres.Execute(ctx, s.DB, cmd, func(tx pgx.Tx) (postgres.Result, error) {
		// The legacy schedule/finance commands also serialize on the appointment
		// row. Lock before reading its eligibility and then read the vote from a
		// new statement so a concurrent insertion cannot yield a stale snapshot.
		if _, err := lookupAppointmentVote(ctx, tx, customer, id, true); err != nil {
			return postgres.Result{}, err
		}
		state, err := lookupAppointmentVote(ctx, tx, customer, id, false)
		if err != nil {
			return postgres.Result{}, err
		}
		if state.Version != version {
			return postgres.Result{}, ErrConflict
		}
		var stars *int
		if input != nil {
			if !state.Eligible {
				return postgres.Result{}, ErrRatingIneligible
			}
			stars = &input.Stars
		} else if state.Rating == nil {
			return postgres.Result{}, ErrMissing
		}
		if _, err = tx.Exec(ctx, `INSERT INTO appointment_ratings(appointment_id,stars) VALUES($1,$2)
   ON CONFLICT(appointment_id) DO UPDATE SET stars=excluded.stars,version=appointment_ratings.version+1,updated_at=clock_timestamp()`, id, stars); err != nil {
			return postgres.Result{}, err
		}
		state.Version++
		state.Rating = nil
		if stars != nil {
			state.Rating = &AppointmentVote{Stars: *stars, Version: state.Version}
		}
		raw, err := json.Marshal(state)
		return postgres.Result{Status: 200, Body: raw}, err
	})
}
