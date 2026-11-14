package money

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"vaghty.com/barbers/internal/identity"
)

type admittedRequestGateway struct {
	Gateway
	entered    chan context.Context
	requestIDs chan string
	finish     <-chan struct{}
	calls      atomic.Int32
}

func (gateway *admittedRequestGateway) Request(ctx context.Context, id string, amount int64, callback string) (string, error) {
	gateway.calls.Add(1)
	if gateway.requestIDs != nil {
		select {
		case gateway.requestIDs <- id:
		default:
		}
	}
	select {
	case gateway.entered <- ctx:
	default:
	}
	select {
	case <-gateway.finish:
		return gateway.Gateway.Request(ctx, id, amount, callback)
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func TestRunWorkerStopsClaimsAndFinishesAdmittedPayment(t *testing.T) {
	s, customer, _, _ := fixture(t)
	ctx := context.Background()
	ids := []string{}
	for range 2 {
		r, err := s.Purchase(ctx, "customer", customer, identity.NewID("key"), PurchaseInput{Amount: "100000"})
		ids = append(ids, decode[Payment](t, r, err).ID)
	}
	var first time.Time
	if err := s.DB.QueryRow(ctx, `SELECT min(updated_at)-interval '2 days' FROM money_payments`).Scan(&first); err != nil {
		t.Fatal(err)
	}
	for index, id := range ids {
		if _, err := s.DB.Exec(ctx, `UPDATE money_payments SET updated_at=$2 WHERE id=$1`, id, first.AddDate(0, 0, index)); err != nil {
			t.Fatal(err)
		}
	}
	claims, stopClaims := context.WithCancel(ctx)
	attempts, cancelAttempts := context.WithTimeout(ctx, 8*time.Second)
	finish := make(chan struct{})
	var once sync.Once
	gateway := &admittedRequestGateway{Gateway: s.Gateway, entered: make(chan context.Context, 2), finish: finish}
	s.Gateway = gateway
	done := make(chan struct{})
	go func() { defer close(done); s.RunWorker(claims, attempts) }()
	t.Cleanup(func() {
		stopClaims()
		once.Do(func() { close(finish) })
		cancelAttempts()
		<-done
		cleanup, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		if _, err := s.DB.Exec(cleanup, `UPDATE money_payments SET updated_at=clock_timestamp() WHERE id=ANY($1)`, ids); err != nil {
			t.Error(err)
		}
	})
	var admitted context.Context
	select {
	case admitted = <-gateway.entered:
	case <-attempts.Done():
		t.Fatal("worker did not admit the fixture payment")
	}
	stopClaims()
	if admitted.Err() != nil {
		t.Fatal("claim cancellation killed the admitted payment attempt")
	}
	once.Do(func() { close(finish) })
	select {
	case <-done:
	case <-attempts.Done():
		t.Fatal("worker did not finish its admitted attempt and stop")
	}
	var firstState, secondState string
	if err := s.DB.QueryRow(ctx, `SELECT state FROM money_payments WHERE id=$1`, ids[0]).Scan(&firstState); err != nil {
		t.Fatal(err)
	}
	if err := s.DB.QueryRow(ctx, `SELECT state FROM money_payments WHERE id=$1`, ids[1]).Scan(&secondState); err != nil {
		t.Fatal(err)
	}
	if firstState != "ready" || secondState != "created" || gateway.calls.Load() != 1 {
		t.Fatalf("drain lost work or claimed another payment: %s %s calls=%d", firstState, secondState, gateway.calls.Load())
	}
}
