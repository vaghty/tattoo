package money

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"vaghty.com/barbers/internal/postgres"
)

var ErrSubmissionFrozen = errors.New("money.submission_frozen")
var errQueuedRefundExpired = errors.New(refundExpiredCode)

// Keep rollback bounded even when the command deadline has already expired.
func (s *Store) submissionTx(ctx context.Context, fn func(pgx.Tx) error) error {
	tx, err := s.DB.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer func() {
		cleanup, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		_ = tx.Rollback(cleanup)
	}()
	if err = fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

type SubmissionState struct {
	Frozen    bool      `json:"frozen"`
	Version   int64     `json:"version"`
	ChangedAt time.Time `json:"changed_at"`
}

// SubmissionChange is the immutable result of one command, not current status.
// OperatorLabel records caller input; trusted host access must authorize the CLI.
type SubmissionChange struct {
	RequestID    string    `json:"request_id"`
	PriorFrozen  bool      `json:"prior_frozen"`
	NewFrozen    bool      `json:"new_frozen"`
	PriorVersion int64     `json:"prior_version"`
	NewVersion   int64     `json:"new_version"`
	ChangedAt    time.Time `json:"changed_at"`
}

func validSubmissionCommand(expected int64, requestID, operator, reason string) bool {
	operatorLength, reasonLength := utf8.RuneCountInString(operator), utf8.RuneCountInString(reason)
	if expected < 0 || len(requestID) < 8 || len(requestID) > 128 || !utf8.ValidString(operator) || !utf8.ValidString(reason) || operatorLength == 0 || operatorLength > 128 || reasonLength < 8 || reasonLength > 500 || strings.TrimSpace(operator) != operator || strings.TrimSpace(reason) != reason {
		return false
	}
	for _, c := range requestID {
		if c < 33 || c > 126 {
			return false
		}
	}
	for _, text := range []string{operator, reason} {
		for _, c := range text {
			if unicode.IsControl(c) {
				return false
			}
		}
	}
	return true
}

func (s *Store) SubmissionState(ctx context.Context) (state SubmissionState, err error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	err = s.DB.QueryRow(ctx, `SELECT frozen,version,changed_at FROM money_submission_control WHERE singleton`).Scan(&state.Frozen, &state.Version, &state.ChangedAt)
	if err != nil {
		return SubmissionState{}, ErrUnavailable
	}
	return state, nil
}

// ChangeSubmissionFreeze atomically commits control, structured history and audit.
// Exact request retries return the original historical result before checking the
// current version; they never apply the change again after another command.
func (s *Store) ChangeSubmissionFreeze(ctx context.Context, frozen bool, expected int64, requestID, operator, reason string) (change SubmissionChange, err error) {
	if !validSubmissionCommand(expected, requestID, operator, reason) {
		return change, ErrInvalid
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	err = s.submissionTx(ctx, func(tx pgx.Tx) error {
		var current SubmissionState
		if err := tx.QueryRow(ctx, `SELECT frozen,version,changed_at FROM money_submission_control WHERE singleton FOR UPDATE`).Scan(&current.Frozen, &current.Version, &current.ChangedAt); err != nil {
			return ErrUnavailable
		}
		var previousOperator, previousReason string
		previous := SubmissionChange{RequestID: requestID}
		err := tx.QueryRow(ctx, `SELECT operator_label,reason,prior_frozen,new_frozen,prior_version,new_version,changed_at FROM money_submission_changes WHERE request_id=$1`, requestID).Scan(&previousOperator, &previousReason, &previous.PriorFrozen, &previous.NewFrozen, &previous.PriorVersion, &previous.NewVersion, &previous.ChangedAt)
		if err == nil {
			if previousOperator != operator || previousReason != reason || previous.NewFrozen != frozen || previous.PriorVersion != expected {
				return postgres.ErrKeyReused
			}
			change = previous
			return nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return ErrUnavailable
		}
		if current.Version != expected {
			return ErrConflict
		}
		change = SubmissionChange{RequestID: requestID, PriorFrozen: current.Frozen, NewFrozen: frozen, PriorVersion: current.Version}
		if err = tx.QueryRow(ctx, `UPDATE money_submission_control SET frozen=$1,version=version+1,changed_at=clock_timestamp() WHERE singleton AND version=$2 RETURNING version,changed_at`, frozen, expected).Scan(&change.NewVersion, &change.ChangedAt); err != nil {
			return ErrUnavailable
		}
		action := "money.submission.resume"
		if frozen {
			action = "money.submission.freeze"
		}
		var auditID int64
		if err = tx.QueryRow(ctx, `INSERT INTO audit_entries(realm,actor_id,action,resource_id,reason,request_id) VALUES('admin',$1,$2,'money_submission_control',$3,$4) RETURNING id`, operator, action, reason, requestID).Scan(&auditID); err != nil {
			return ErrUnavailable
		}
		_, err = tx.Exec(ctx, `INSERT INTO money_submission_changes(request_id,audit_id,operator_label,reason,prior_frozen,new_frozen,prior_version,new_version,changed_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9)`, requestID, auditID, operator, reason, change.PriorFrozen, change.NewFrozen, change.PriorVersion, change.NewVersion, change.ChangedAt)
		if err != nil {
			return ErrUnavailable
		}
		return nil
	})
	if err != nil {
		return SubmissionChange{}, err
	}
	return change, nil
}

// authorizeOutgoingTx holds the same row as the setter until the conditional
// authorization commits. Never call the vendor before this transaction commits.
func authorizeOutgoingTx(ctx context.Context, tx pgx.Tx, id string) error {
	var frozen bool
	if err := tx.QueryRow(ctx, `SELECT frozen FROM money_submission_control WHERE singleton FOR UPDATE`).Scan(&frozen); err != nil {
		return ErrUnavailable
	}
	if frozen {
		return ErrSubmissionFrozen
	}
	// Hold the row before evaluating the deadline so a lock wait cannot
	// authorize a refund using a pre-deadline timestamp.
	var lockedID string
	if err := tx.QueryRow(ctx, `SELECT id FROM money_outgoing WHERE id=$1 AND state='created' FOR UPDATE`, id).Scan(&lockedID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrConflict
		}
		return ErrUnavailable
	}
	result, err := tx.Exec(ctx, `UPDATE money_outgoing SET state='submitting',updated_at=clock_timestamp()
      WHERE id=$1 AND (kind<>'refund' OR created_at>clock_timestamp()-make_interval(secs=>$2::int))`, lockedID, refundLifetimeSeconds)
	if err != nil {
		return ErrUnavailable
	}
	if result.RowsAffected() != 1 {
		return errQueuedRefundExpired
	}
	return nil
}

func (s *Store) authorizeOutgoing(ctx context.Context, id string) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return s.submissionTx(ctx, func(tx pgx.Tx) error { return authorizeOutgoingTx(ctx, tx, id) })
}

type submissionOperation struct {
	ID    string `json:"id"`
	Kind  string `json:"kind"`
	State string `json:"state"`
}
type submissionReport struct {
	Control                  SubmissionState       `json:"control"`
	PotentiallyInFlightCount int64                 `json:"potentially_in_flight_count"`
	PotentiallyInFlight      []submissionOperation `json:"potentially_in_flight"`
	Truncated                bool                  `json:"truncated"`
}

func (s *Store) submissionReport(ctx context.Context) (out submissionReport, err error) {
	out.Control, err = s.SubmissionState(ctx)
	if err != nil {
		return out, err
	}
	if err = s.DB.QueryRow(ctx, `SELECT count(*) FROM money_outgoing WHERE state IN ('submitting','pending','review')`).Scan(&out.PotentiallyInFlightCount); err != nil {
		return out, ErrUnavailable
	}
	rows, err := s.DB.Query(ctx, `SELECT id,kind,state FROM money_outgoing WHERE state IN ('submitting','pending','review') ORDER BY created_at,id LIMIT 100`)
	if err != nil {
		return out, ErrUnavailable
	}
	defer rows.Close()
	out.PotentiallyInFlight = make([]submissionOperation, 0)
	for rows.Next() {
		var operation submissionOperation
		if err = rows.Scan(&operation.ID, &operation.Kind, &operation.State); err != nil {
			return out, ErrUnavailable
		}
		out.PotentiallyInFlight = append(out.PotentiallyInFlight, operation)
	}
	if rows.Err() != nil {
		return out, ErrUnavailable
	}
	out.Truncated = out.PotentiallyInFlightCount > int64(len(out.PotentiallyInFlight))
	return out, nil
}

func (s *Store) ReportSubmission(ctx context.Context, w io.Writer) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	out, err := s.submissionReport(ctx)
	if err != nil {
		return err
	}
	return json.NewEncoder(w).Encode(out)
}
