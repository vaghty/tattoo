package shop

import (
	"errors"
	"testing"
	"time"

	"vaghty.com/barbers/internal/identity"
)

// A valid historical row may already contain an offline receipt. Subscription-
// only status updates are no-money commands, not erasure/recalculation of it.
func TestSchedulingOnlyProgressPreservesHistoricalAmounts(t *testing.T) {
	s, owner := fixture(t)
	ctx := t.Context()
	w := saveWorkspace(t, s, owner, true)
	c := client(t, s, owner)
	d := time.Now().In(Tehran).AddDate(0, 0, -1)
	start := time.Date(d.Year(), d.Month(), d.Day(), 10, 0, 0, 0, Tehran)
	apt := identity.NewID("apt")
	if _, err := s.DB.Exec(ctx, `INSERT INTO appointments(id,business_id,client_id,service_id,service_name,price_rial,starts_at,ends_at,status,offline_rial,collected_rial,payment_mode) VALUES($1,$2,$3,$4,'Historical fixture',2500000,$5,$6,'in_progress',125000,125000,'manual')`, apt, w.ID, c.ID, w.Document.Services[0].ID, start, start.Add(30*time.Minute)); err != nil {
		t.Fatal(err)
	}
	s.SchedulingOnly = true
	if _, err := s.Progress(ctx, owner, "nonzero-payment-deny", apt, 1, Progress{Status: "completed", Collected: "1"}); !errors.Is(err, ErrInvalid) {
		t.Fatal(err)
	}
	if _, err := s.Progress(ctx, owner, "status-only-complete", apt, 1, Progress{Status: "completed", Collected: "0"}); err != nil {
		t.Fatal(err)
	}
	var state string
	var offline, collected, online, version int64
	if err := s.DB.QueryRow(ctx, `SELECT status,offline_rial,collected_rial,online_rial,version FROM appointments WHERE id=$1`, apt).Scan(&state, &offline, &collected, &online, &version); err != nil || state != "completed" || offline != 125000 || collected != 125000 || online != 0 || version != 2 {
		t.Fatalf("historical amounts changed: state=%s offline=%d collected=%d online=%d version=%d err=%v", state, offline, collected, online, version, err)
	}
}
