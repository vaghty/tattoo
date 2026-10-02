package postgres

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrLeaseLost = errors.New("job.lease_lost")

type Job struct {
	ID       int64
	Kind     string
	Payload  json.RawMessage
	Attempts int
	Token    string
}

// Enqueue is the outbox: call with the same transaction as the domain mutation.
func Enqueue(ctx context.Context, tx pgx.Tx, kind, key string, payload json.RawMessage, at time.Time) error {
	if kind == "" || key == "" || !json.Valid(payload) {
		return errors.New("invalid job")
	}
	_, err := tx.Exec(ctx, `INSERT INTO jobs(kind,dedupe_key,payload,available_at) VALUES($1,$2,$3,$4) ON CONFLICT(dedupe_key) DO NOTHING`, kind, key, payload, at)
	return err
}

func Claim(ctx context.Context, pool *pgxpool.Pool, kinds []string, lease time.Duration) (*Job, error) {
	if lease < time.Second || lease > 5*time.Minute || len(kinds) == 0 {
		return nil, errors.New("invalid worker configuration")
	}
	token := make([]byte, 32)
	if _, err := rand.Read(token); err != nil {
		return nil, err
	}
	job := &Job{Token: hex.EncodeToString(token)}
	err := InTx(ctx, pool, func(tx pgx.Tx) error {
		// A crash on the final attempt must eventually become observable dead work.
		if _, err := tx.Exec(ctx, `UPDATE jobs SET state='dead',lease_until=NULL,lease_token=NULL,last_error_code='job.lease_expired' WHERE state='running' AND lease_until<=clock_timestamp() AND attempts>=max_attempts AND kind=ANY($1)`, kinds); err != nil {
			return err
		}
		err := tx.QueryRow(ctx, `WITH next AS (
    SELECT id FROM jobs WHERE kind=ANY($1) AND attempts<max_attempts AND
    ((state='queued' AND available_at<=clock_timestamp()) OR (state='running' AND lease_until<=clock_timestamp()))
    ORDER BY available_at,id FOR UPDATE SKIP LOCKED LIMIT 1
   ) UPDATE jobs SET state='running', attempts=attempts+1, lease_token=$2,
     lease_until=clock_timestamp()+make_interval(secs=>$3)
   FROM next WHERE jobs.id=next.id RETURNING jobs.id,kind,payload,attempts`, kinds, job.Token, lease.Seconds()).Scan(&job.ID, &job.Kind, &job.Payload, &job.Attempts)
		if errors.Is(err, pgx.ErrNoRows) {
			job = nil
			return nil
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	return job, nil
}

// A fencing token prevents an old worker from completing a reclaimed lease.
func Finish(ctx context.Context, pool *pgxpool.Pool, job *Job, code string) error {
	// code is an allowlisted diagnostic, never an upstream error or response body.
	switch code {
	case "", "job.delivery_failed", "job.timeout", "job.handler_failed":
	default:
		return errors.New("invalid job error code")
	}
	tag, err := pool.Exec(ctx, `UPDATE jobs SET
   state=CASE WHEN $3='' THEN 'complete' WHEN attempts>=max_attempts THEN 'dead' ELSE 'queued' END,
   completed_at=CASE WHEN $3='' THEN clock_timestamp() ELSE NULL END,
   available_at=clock_timestamp()+make_interval(secs=>LEAST(300, power(2,attempts)::integer)),
   last_error_code=NULLIF($3,''),lease_token=NULL,lease_until=NULL
   WHERE id=$1 AND state='running' AND lease_token=$2 AND lease_until>clock_timestamp()`, job.ID, job.Token, code)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return ErrLeaseLost
	}
	return nil
}

// Replay is an operator use case. No public HTTP route is registered for it.
func Replay(ctx context.Context, pool *pgxpool.Pool, id int64, actor, reason, requestID string) error {
	if actor == "" || reason == "" || requestID == "" {
		return errors.New("replay requires audit context")
	}
	return InTx(ctx, pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE jobs SET state='queued',attempts=0,available_at=clock_timestamp(),last_error_code=NULL WHERE id=$1 AND state='dead'`, id)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return errors.New("job.not_dead")
		}
		_, err = tx.Exec(ctx, `INSERT INTO audit_entries(realm,actor_id,action,resource_id,reason,request_id) VALUES('admin',$1,'job.replay',$2,$3,$4)`, actor, fmtID(id), reason, requestID)
		return err
	})
}

func fmtID(id int64) string { return strconv.FormatInt(id, 10) }
