package campaign

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type admittedCampaignSender struct {
	Sender
	entered chan context.Context
	finish  <-chan struct{}
	calls   atomic.Int32
}

func (sender *admittedCampaignSender) Send(ctx context.Context, id int64, phone, message string) (Delivery, error) {
	sender.calls.Add(1)
	select {
	case sender.entered <- ctx:
	default:
	}
	select {
	case <-sender.finish:
		return sender.Sender.Send(ctx, id, phone, message)
	case <-ctx.Done():
		return Delivery{}, ctx.Err()
	}
}

func TestRunWorkerStopsClaimsAndPersistsAdmittedSMS(t *testing.T) {
	s, actor, _, clients := fixture(t)
	_, ids, _ := queuedCampaign(t, s, actor, clients)
	ctx := context.Background()
	var first time.Time
	if err := s.Money.DB.QueryRow(ctx, `SELECT min(updated_at)-interval '2 days' FROM sms_recipients`).Scan(&first); err != nil {
		t.Fatal(err)
	}
	for index, id := range ids {
		if _, err := s.Money.DB.Exec(ctx, `UPDATE sms_recipients SET updated_at=$2 WHERE id=$1`, id, first.AddDate(0, 0, index)); err != nil {
			t.Fatal(err)
		}
	}
	claims, stopClaims := context.WithCancel(ctx)
	attempts, cancelAttempts := context.WithTimeout(ctx, 8*time.Second)
	finish := make(chan struct{})
	var once sync.Once
	sender := &admittedCampaignSender{Sender: s.Sender, entered: make(chan context.Context, 2), finish: finish}
	s.Sender = sender
	done := make(chan struct{})
	go func() { defer close(done); s.RunWorker(claims, attempts) }()
	t.Cleanup(func() {
		stopClaims()
		once.Do(func() { close(finish) })
		cancelAttempts()
		<-done
		cleanup, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		if _, err := s.Money.DB.Exec(cleanup, `UPDATE sms_recipients SET updated_at=clock_timestamp() WHERE id=ANY($1)`, ids); err != nil {
			t.Error(err)
		}
	})
	var admitted context.Context
	select {
	case admitted = <-sender.entered:
	case <-attempts.Done():
		t.Fatal("worker did not admit the fixture SMS")
	}
	stopClaims()
	if admitted.Err() != nil {
		t.Fatal("claim cancellation killed the admitted SMS attempt")
	}
	once.Do(func() { close(finish) })
	select {
	case <-done:
	case <-attempts.Done():
		t.Fatal("campaign worker did not drain and stop")
	}
	var firstState, secondState string
	if err := s.Money.DB.QueryRow(ctx, `SELECT state FROM sms_recipients WHERE id=$1`, ids[0]).Scan(&firstState); err != nil {
		t.Fatal(err)
	}
	if err := s.Money.DB.QueryRow(ctx, `SELECT state FROM sms_recipients WHERE id=$1`, ids[1]).Scan(&secondState); err != nil {
		t.Fatal(err)
	}
	if firstState != "accepted" || secondState != "queued" || sender.calls.Load() != 1 {
		t.Fatalf("drain lost acceptance or claimed another SMS: %s %s calls=%d", firstState, secondState, sender.calls.Load())
	}
}
