// Package postgres owns the shared transaction boundary and durable work.
package postgres

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrKeyReused = errors.New("idempotency.key_reused")
var ErrInFlight = errors.New("idempotency.in_flight")
var ErrInvalidKey = errors.New("idempotency.invalid_key")

type Command struct {
	Realm, ActorID, Operation, Key string
	Body                           []byte
	Authorize                      func(pgx.Tx) error // Run before reading cached responses and before executing.
}
type Result struct {
	Status int
	Body   json.RawMessage
}

func InTx(ctx context.Context, pool *pgxpool.Pool, fn func(pgx.Tx) error) error {
	tx, err := pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	if err = fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// Execute commits the business write, response and outbox in one transaction.
// fn must use this tx for all writes and must never perform external I/O.
// Scope is derived by authenticated transport, never from request JSON.
func Execute(ctx context.Context, pool *pgxpool.Pool, c Command, fn func(pgx.Tx) (Result, error)) (result Result, err error) {
	if (c.Realm != "customer" && c.Realm != "provider" && c.Realm != "admin") || c.ActorID == "" || c.Operation == "" || len(c.Key) < 8 || len(c.Key) > 128 {
		return result, ErrInvalidKey
	}
	for _, ch := range c.Key {
		if ch < 33 || ch > 126 {
			return result, ErrInvalidKey
		}
	}
	hash := sha256.Sum256(c.Body)
	err = InTx(ctx, pool, func(tx pgx.Tx) error {
		if c.Authorize != nil {
			if err := c.Authorize(tx); err != nil {
				return err
			}
		}
		// The transaction lock makes in-flight behavior immediate. Hash collisions
		// can only cause a harmless retry; durable identity is the composite PK.
		lockID := fmt.Sprintf("%q/%q/%q/%q", c.Realm, c.ActorID, c.Operation, c.Key)
		var locked bool
		if err := tx.QueryRow(ctx, "SELECT pg_try_advisory_xact_lock(hashtextextended($1, 0))", lockID).Scan(&locked); err != nil {
			return err
		}
		if !locked {
			return ErrInFlight
		}
		var previous []byte
		var state string
		var status *int
		var body []byte
		err := tx.QueryRow(ctx, `SELECT request_hash,state,status_code,response FROM command_results WHERE realm=$1 AND actor_id=$2 AND operation=$3 AND logical_key=$4`, c.Realm, c.ActorID, c.Operation, c.Key).Scan(&previous, &state, &status, &body)
		if err == nil {
			if !bytes.Equal(previous, hash[:]) {
				return ErrKeyReused
			}
			if state != "complete" {
				return ErrInFlight
			}
			result = Result{Status: *status, Body: body}
			return nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		_, err = tx.Exec(ctx, `INSERT INTO command_results(realm,actor_id,operation,logical_key,request_hash,state) VALUES($1,$2,$3,$4,$5,'in_flight')`, c.Realm, c.ActorID, c.Operation, c.Key, hash[:])
		if err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, `SELECT set_config('barbers.actor',$1,true)`, c.Realm); err != nil {
			return err
		}
		result, err = fn(tx)
		if err != nil {
			return err
		}
		if result.Status < 200 || result.Status > 299 || !json.Valid(result.Body) {
			return errors.New("invalid command result")
		}
		_, err = tx.Exec(ctx, `UPDATE command_results SET state='complete',status_code=$5,response=$6 WHERE realm=$1 AND actor_id=$2 AND operation=$3 AND logical_key=$4`, c.Realm, c.ActorID, c.Operation, c.Key, result.Status, result.Body)
		return err
	})
	return result, err
}
