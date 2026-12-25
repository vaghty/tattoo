package identity

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"vaghty.com/barbers/internal/postgres"
)

// A reviewer-only regression assertion for the ordinary expiration boundary
// on a synthetic test family. Nothing outside an isolated local database.
func TestReviewerBlockedSessionAdmissionObservesExpiration(t *testing.T) {
	s, phone := setup(t)
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	a := signIn(t, s, "provider", phone)
	if _, err := s.db.Exec(ctx, "UPDATE auth_sessions SET expires_at=clock_timestamp()+interval '2 seconds' WHERE id=$1", a.ID); err != nil {
		t.Fatal(err)
	}
	hold, err := s.db.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer hold.Rollback(context.Background())
	if _, err = hold.Exec(ctx, "SELECT id FROM auth_sessions WHERE id=$1 FOR UPDATE", a.ID); err != nil {
		t.Fatal(err)
	}
	result := make(chan error, 1)
	go func() {
		result <- postgres.InTx(ctx, s.db, func(tx pgx.Tx) error { return LockActiveSession(ctx, tx, a) })
	}()
	waitRealLock(t, ctx, hold, "SELECT revoked_at IS NULL AND expires_at>clock_timestamp()")
	var expired bool
	for !expired {
		if err = hold.QueryRow(ctx, "SELECT expires_at<=clock_timestamp() FROM auth_sessions WHERE id=$1", a.ID).Scan(&expired); err != nil {
			t.Fatal(err)
		}
		if !expired {
			time.Sleep(10 * time.Millisecond)
		}
	}
	if err = hold.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if err = <-result; !errors.Is(err, ErrSession) {
		t.Fatalf("expired session admitted: %v", err)
	}
}
