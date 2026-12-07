package shop

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/postgres"
)

func TestMoveChecksOriginalStartAfterAppointmentLockWait(t *testing.T) {
	for _, crossCutoff := range []bool{false, true} {
		name := "release_before_start"
		if crossCutoff {
			name = "release_after_start"
		}
		t.Run(name, func(t *testing.T) {
			s, owner := fixture(t)
			w := saveWorkspace(t, s, owner, true)
			c := client(t, s, owner)
			ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
			defer cancel()
			date := moveTomorrow(t, ctx, s)
			res, err := s.Book(ctx, owner, identity.NewID("key"), Book{
				ClientID: c.ID, ServiceID: w.Document.Services[0].ID, Date: date, Start: "10:00",
			})
			appointment := decode[Appointment](t, res, err)

			// Tag the competing connection so only this move can satisfy the lock observation.
			tag := identity.NewID("move-cutoff")
			moverConfig := s.DB.Config()
			moverConfig.MaxConns = 1
			moverConfig.MinConns = 0
			moverConfig.ConnConfig.RuntimeParams["application_name"] = tag
			moverDB, err := pgxpool.NewWithConfig(ctx, moverConfig)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(moverDB.Close)
			if err := moverDB.Ping(ctx); err != nil {
				t.Fatal(err)
			}
			mover := s
			mover.DB = moverDB

			// Commit a near-future original start before taking the competing row lock.
			// The deadline is wall-clock PostgreSQL time, not the test runner's clock.
			var cutoff time.Time
			err = s.DB.QueryRow(ctx, `
				WITH cutoff AS MATERIALIZED (
					SELECT clock_timestamp() + interval '4 seconds' AS original_start
				)
				UPDATE appointments a SET
					starts_at=cutoff.original_start,
					ends_at=cutoff.original_start + (a.ends_at - a.starts_at)
				FROM cutoff WHERE a.id=$1 RETURNING a.starts_at
			`, appointment.ID).Scan(&cutoff)
			if err != nil {
				t.Fatal(err)
			}
			before := readMoveSnapshot(t, ctx, s, appointment.ID)
			blocker, err := s.DB.Begin(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer blocker.Rollback(context.Background())
			var blockerPID int32
			if err := blocker.QueryRow(ctx, `SELECT pg_backend_pid() FROM appointments WHERE id=$1 FOR UPDATE`, appointment.ID).Scan(&blockerPID); err != nil {
				t.Fatal(err)
			}

			type moveResult struct {
				reply postgres.Result
				err   error
			}
			done := make(chan moveResult, 1)
			go func() {
				reply, err := mover.Move(ctx, owner, identity.NewID("key"), appointment.ID, before.version, Move{Date: date, Start: "11:00"})
				done <- moveResult{reply, err}
			}()

			poll := time.NewTicker(20 * time.Millisecond)
			defer poll.Stop()
			waitForNextObservation := func() {
				t.Helper()
				select {
				case result := <-done:
					t.Fatalf("move completed before the row lock was released: status=%d error=%v", result.reply.Status, result.err)
				case <-ctx.Done():
					t.Fatal(ctx.Err())
				case <-poll.C:
				}
			}
			observe := func() (time.Time, bool) {
				t.Helper()
				var now time.Time
				var blocked bool
				err := s.DB.QueryRow(ctx, `
					SELECT clock_timestamp(), EXISTS (
						SELECT 1 FROM pg_stat_activity a
						WHERE a.datname=current_database() AND a.application_name=$1
						  AND a.wait_event_type='Lock' AND $2=ANY(pg_blocking_pids(a.pid))
					)
				`, tag, blockerPID).Scan(&now, &blocked)
				if err != nil {
					t.Fatal(err)
				}
				return now, blocked
			}
			for {
				now, blocked := observe()
				if !now.Before(cutoff) {
					t.Fatal("fixture did not observe the move blocked before the original start")
				}
				if blocked {
					t.Logf("PostgreSQL observed move waiting on the row holder %s before the original start", cutoff.Sub(now).Round(time.Millisecond))
					break
				}
				waitForNextObservation()
			}
			if crossCutoff {
				for {
					now, blocked := observe()
					if !blocked {
						t.Fatal("move was no longer waiting on the row holder before release")
					}
					if !now.Before(cutoff) {
						t.Logf("PostgreSQL still observed the same wait %s after the original start", now.Sub(cutoff).Round(time.Millisecond))
						break
					}
					waitForNextObservation()
				}
			}
			if err := blocker.Commit(ctx); err != nil {
				t.Fatal(err)
			}

			var result moveResult
			select {
			case result = <-done:
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			}
			after := readMoveSnapshot(t, ctx, s, appointment.ID)
			if crossCutoff {
				if !errors.Is(result.err, ErrStale) {
					t.Fatalf("move released after start: status=%d error=%v, want ErrStale", result.reply.Status, result.err)
				}
				assertMoveUnchanged(t, before, after)
				assertMoveEventCount(t, ctx, s, appointment.ID, 0)
				return
			}
			if result.err != nil || result.reply.Status != 200 {
				t.Fatalf("control released before start: status=%d error=%v", result.reply.Status, result.err)
			}
			want, err := time.ParseInLocation("2006-01-02 15:04", date+" 11:00", Tehran)
			if err != nil {
				t.Fatal(err)
			}
			if !after.start.Equal(want) || before.end.Sub(before.start) != after.end.Sub(after.start) ||
				after.version != before.version+1 || !bytes.Equal(before.unchanged, after.unchanged) {
				t.Fatal("control movement did not keep original duration and non-time fields")
			}
			assertMoveEventCount(t, ctx, s, appointment.ID, 1)
		})
	}
}
