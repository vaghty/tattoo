package shop

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"maps"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/postgres"
)

// A durable typed lifecycle receipt is not a permanent entitlement. Replay the
// exact stale-version/status intent while paid, then exercise a real revocation
// transaction acquiring the same per-owner lock. The cached result must wait
// behind that revocation and must not be returned after it commits.
func TestTattooManualLifecycleReplayRequiresPaidTerm(t *testing.T) {
	for _, operation := range []string{"move", "start", "complete"} {
		t.Run(operation, func(t *testing.T) {
			s, owner, w := studioManualFixture(t)
			ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
			defer cancel()
			settleManualFixtureTerm(t, s, owner)
			c := client(t, s, owner)
			var now time.Time
			if err := s.DB.QueryRow(ctx, `SELECT clock_timestamp()`).Scan(&now); err != nil {
				t.Fatal(err)
			}
			date := now.In(Tehran).AddDate(0, 0, 2).Format("2006-01-02")
			start := "10:00"
			duration := 30
			if operation != "move" {
				// Existing progress policy is civil-day based. Arrange a genuine future
				// same-day session; no clock override/backdated write/disabled constraint.
				local := now.In(Tehran)
				m := ((local.Hour()*60+local.Minute())/5 + 2) * 5
				if m+5 >= 23*60+55 {
					t.Skip("no future same-day five-minute session near Tehran midnight")
				}
				date = local.Format("2006-01-02")
				start = fmt.Sprintf("%02d:%02d", m/60, m%60)
				duration = 5
				for i := range w.Document.Week {
					w.Document.Week[i].Intervals = []Interval{{Start: "00:00", End: "23:55"}}
				}
				res, err := s.Save(ctx, owner, "replay-studio-hours", w.Version, Save{Document: w.Document})
				w = decode[Workspace](t, res, err)
			}
			res, err := s.Book(ctx, owner, "prepare-lifecycle", Book{Kind: tattooManualKind, Date: date, Start: start, Duration: duration, ClientID: c.ID})
			ap := decode[Appointment](t, res, err)
			version := ap.Version
			key := "typed-lifecycle-" + operation
			op := "appointment.progress"
			var run func(Store, int64, string, string) (postgres.Result, error)
			var changed func() (postgres.Result, error)
			if operation == "move" {
				op = "appointment.move"
				in := Move{Date: date, Start: "11:00"}
				run = func(store Store, actor int64, key, id string) (postgres.Result, error) {
					return store.Move(ctx, actor, key, id, version, in)
				}
				changed = func() (postgres.Result, error) {
					return s.Move(ctx, owner, key, ap.ID, version, Move{Date: date, Start: "13:00"})
				}
			} else {
				status := "in_progress"
				if operation == "complete" {
					if _, err = s.Progress(ctx, owner, "prepare-in-progress", ap.ID, version, Progress{Status: "in_progress", Collected: "0"}); err != nil {
						t.Fatal(err)
					}
					version++
					status = "completed"
				}
				in := Progress{Status: status, Collected: "0"}
				run = func(store Store, actor int64, key, id string) (postgres.Result, error) {
					return store.Progress(ctx, actor, key, id, version, in)
				}
				changed = func() (postgres.Result, error) { return s.Progress(ctx, owner, key, ap.ID, version+1, in) }
			}
			first, err := run(s, owner, key, ap.ID)
			expected := decode[map[string]string](t, first, err)
			replay, err := run(s, owner, key, ap.ID)
			if got := decode[map[string]string](t, replay, err); !maps.Equal(got, expected) {
				t.Fatal("cache receipt mismatch", got, expected)
			}
			// The durable result is JSONB. Match its exact readback bytes (not
			// the first pre-storage marshal, whose whitespace may differ).
			var storedReceipt []byte
			if err = s.DB.QueryRow(ctx, `SELECT response FROM command_results WHERE actor_id=$1 AND operation=$2 AND logical_key=$3`, fmt.Sprint(owner), op, key).Scan(&storedReceipt); err != nil || !bytes.Equal(storedReceipt, replay.Body) {
				t.Fatal("durable receipt bytes changed", err)
			}
			if _, err = changed(); !errors.Is(err, postgres.ErrKeyReused) {
				t.Fatal("changed body reused receipt", err)
			}
			_, otherOwner := fixture(t)
			if foreign, err := run(s, otherOwner, key, ap.ID); !errors.Is(err, ErrStale) || len(foreign.Body) != 0 {
				t.Fatal("foreign lifecycle receipt", err)
			}
			snapshot := func() string {
				t.Helper()
				var out string
				if err := s.DB.QueryRow(ctx, `SELECT jsonb_build_array(to_jsonb(a),(SELECT count(*) FROM shop_events WHERE resource_id=a.id),(SELECT count(*) FROM sms_notification_events WHERE appointment_id=a.id),(SELECT count(*) FROM money_payments WHERE purpose<>'subscription'),(SELECT jsonb_agg(to_jsonb(r)) FROM command_results r WHERE actor_id=$2 AND operation=$3 AND logical_key=$4))::text FROM appointments a WHERE id=$1`, ap.ID, fmt.Sprint(owner), op, key).Scan(&out); err != nil {
					t.Fatal(err)
				}
				return out
			}
			before := snapshot()
			retiredMode := s
			retiredMode.SchedulingOnly = false
			if r, err := run(retiredMode, owner, key, ap.ID); !errors.Is(err, ErrBookingUnavailable) || len(r.Body) != 0 {
				t.Fatal("typed replay under retired scheduling mode", err)
			}
			if after := snapshot(); after != before {
				t.Fatal("mode rejection changed durable state")
			}
			// Separate named pool lets the test observe the actual replay query, not an
			// unrelated package test that happens to wait for an advisory lock.
			cfg := s.DB.Config()
			cfg.ConnConfig.RuntimeParams["application_name"] = identity.NewID("lifecycle_replay")
			pool, err := pgxpool.NewWithConfig(ctx, cfg)
			if err != nil {
				t.Fatal(err)
			}
			defer pool.Close()
			replayStore := s
			replayStore.DB = pool
			revoke, err := s.DB.Begin(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer revoke.Rollback(context.Background())
			if _, err = revoke.Exec(ctx, `UPDATE subscription_grants SET state='revoked', reversal_reference='lifecycle-replay-reversal', reversal_reason='synthetic revoke' WHERE business_id=$1 AND source_kind='paid' AND state='active'`, w.ID); err != nil {
				t.Fatal(err)
			}
			type outcome struct {
				result postgres.Result
				err    error
			}
			returned := make(chan outcome, 1)
			go func() { r, err := run(replayStore, owner, key, ap.ID); returned <- outcome{r, err} }()
			waiting := false
			for !waiting {
				select {
				case result := <-returned:
					t.Fatalf("cached typed lifecycle escaped uncommitted revocation: status=%d err=%v", result.result.Status, result.err)
				default:
				}
				if err = s.DB.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM pg_stat_activity WHERE application_name=$1 AND wait_event_type='Lock' AND query LIKE 'SELECT pg_advisory_xact_lock(hashtextextended%')`, cfg.ConnConfig.RuntimeParams["application_name"]).Scan(&waiting); err != nil {
					t.Fatal(err)
				}
				if !waiting {
					select {
					case <-ctx.Done():
						t.Fatal("replay did not serialize with revoke", ctx.Err())
					case <-time.After(15 * time.Millisecond):
					}
				}
			}
			if err = revoke.Commit(ctx); err != nil {
				t.Fatal(err)
			}
			result := <-returned
			if !errors.Is(result.err, ErrBookingUnavailable) || len(result.result.Body) != 0 {
				t.Fatal("replay after revocation", result.err)
			}
			for _, k := range []string{key, "new-lifecycle-attempt"} {
				if r, err := run(s, owner, k, ap.ID); !errors.Is(err, ErrBookingUnavailable) || len(r.Body) != 0 {
					t.Fatalf("revoked %s: %v", k, err)
				}
			}
			if after := snapshot(); after != before {
				t.Fatal("denied replay changed appointment, outbox, money or durable command count")
			}
			if operation == "move" {
				if _, err = s.Cancel(ctx, owner, "cancel-preserved-after-revoke", ap.ID, version+1); err != nil {
					t.Fatal("existing cancellation policy regressed", err)
				}
			}
		})
	}
}

// Service-backed historical status/move receipts keep their established
// idempotency behavior, including the zero-collection scheduling-only mode.
func TestLifecycleReplayLegacyCompatibility(t *testing.T) {
	s, owner := fixture(t)
	ctx := t.Context()
	w := saveWorkspace(t, s, owner, true)
	c := client(t, s, owner)
	date := moveTomorrow(t, ctx, s)
	r, err := s.Book(ctx, owner, "legacy-replay-book", Book{ClientID: c.ID, ServiceID: w.Document.Services[0].ID, Date: date, Start: "10:00"})
	ap := decode[Appointment](t, r, err)
	s.SchedulingOnly = true
	m := Move{Date: date, Start: "11:00"}
	first, err := s.Move(ctx, owner, "legacy-replay-move", ap.ID, 1, m)
	want := decode[map[string]string](t, first, err)
	again, err := s.Move(ctx, owner, "legacy-replay-move", ap.ID, 1, m)
	if got := decode[map[string]string](t, again, err); !maps.Equal(got, want) {
		t.Fatal(got, want)
	}
	if _, err = s.Move(ctx, owner, "legacy-replay-move", ap.ID, 1, Move{Date: date, Start: "13:00"}); !errors.Is(err, postgres.ErrKeyReused) {
		t.Fatal(err)
	}
	assertMoveEventCount(t, ctx, s, ap.ID, 1)
	d := time.Now().In(Tehran).AddDate(0, 0, -1)
	old := time.Date(d.Year(), d.Month(), d.Day(), 10, 0, 0, 0, Tehran)
	prior := identity.NewID("apt")
	if _, err = s.DB.Exec(ctx, `INSERT INTO appointments(id,business_id,client_id,service_id,service_name,price_rial,starts_at,ends_at,status,offline_rial,collected_rial,payment_mode) VALUES($1,$2,$3,$4,'Historical fixture',2500000,$5,$6,'in_progress',125000,125000,'manual')`, prior, w.ID, c.ID, w.Document.Services[0].ID, old, old.Add(30*time.Minute)); err != nil {
		t.Fatal(err)
	}
	progress := Progress{Status: "completed", Collected: "0"}
	first, err = s.Progress(ctx, owner, "legacy-replay-progress", prior, 1, progress)
	want = decode[map[string]string](t, first, err)
	again, err = s.Progress(ctx, owner, "legacy-replay-progress", prior, 1, progress)
	if got := decode[map[string]string](t, again, err); !maps.Equal(got, want) {
		t.Fatal(got, want)
	}
	var offline, collected, version int64
	if err = s.DB.QueryRow(ctx, `SELECT offline_rial,collected_rial,version FROM appointments WHERE id=$1`, prior).Scan(&offline, &collected, &version); err != nil || offline != 125000 || collected != 125000 || version != 2 {
		t.Fatal(offline, collected, version, err)
	}
	if _, err = s.Cancel(ctx, owner, "legacy-replay-cancel", ap.ID, 2); err != nil {
		t.Fatal(err)
	}
}
