package shop

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/identity"
)

// This verifies the database invariant across separate store/pool instances in
// one Go process. It is not a test of multiple HTTP replicas or their latency.
func TestOneBookingFromHundredContendersAcrossPools(t *testing.T) {
	const attempts = 100
	setup, owner := fixture(t)
	setup.MockPayments = true
	ctx, cancel := context.WithTimeout(t.Context(), 60*time.Second)
	defer cancel()
	var stores [2]Store
	for i := range stores {
		cfg := setup.DB.Config()
		cfg.MaxConns = 8
		cfg.MinConns = 0
		pool, err := pgxpool.NewWithConfig(ctx, cfg)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(pool.Close)
		stores[i] = setup
		stores[i].DB = pool
	}
	workspace := saveWorkspace(t, setup, owner, true)
	input := bookingInput(t, workspace, "10:00")
	customers := make([]int64, attempts)
	cmd := make([]CheckoutInput, attempts)
	for i := range customers {
		customers[i] = bookingCustomer(t, setup)
		quote, err := setup.QuoteForCustomer(ctx, workspace.Username, input, customers[i])
		if err != nil {
			t.Fatal(err)
		}
		cmd[i] = checkoutInput(t, workspace.Username, input, quote)
	}

	barrier := make(chan struct{})
	outcomes := make(chan error, attempts)
	var contenders sync.WaitGroup
	for i := range customers {
		contenders.Add(1)
		go func() {
			defer contenders.Done()
			<-barrier
			_, err := stores[i%len(stores)].CreateBooking(ctx, customers[i], identity.NewID("capacity"), cmd[i])
			outcomes <- err
		}()
	}
	began := time.Now()
	close(barrier)
	contenders.Wait()
	close(outcomes)

	var wins, conflicts int
	for err := range outcomes {
		switch {
		case err == nil:
			wins++
		case errors.Is(err, ErrConflict):
			conflicts++
		default:
			t.Errorf("unexpected booking outcome: %v", err)
		}
	}
	var persisted int
	err := setup.DB.QueryRow(ctx, `SELECT count(*) FROM appointments
		WHERE business_id=$1 AND status IN ('held','confirmed','in_progress','completed')`, workspace.ID).Scan(&persisted)
	if err != nil || wins != 1 || conflicts != attempts-1 || persisted != 1 {
		t.Fatalf("expected one winner and one persisted reservation; wins=%d conflicts=%d persisted=%d database=%v", wins, conflicts, persisted, err)
	}
	t.Logf("%d booking attempts across two independent pools: one winner in %s", attempts, time.Since(began))

	// A touching half-open interval does not overlap the winning reservation.
	adjacent := bookingInput(t, workspace, "10:30")
	neighbor := bookingCustomer(t, setup)
	quote, err := stores[1].QuoteForCustomer(ctx, workspace.Username, adjacent, neighbor)
	if err != nil {
		t.Fatalf("adjacent quote: %v", err)
	}
	res, err := stores[1].CreateBooking(ctx, neighbor, identity.NewID("capacity"), checkoutInput(t, workspace.Username, adjacent, quote))
	decode[CustomerBooking](t, res, err)
}
