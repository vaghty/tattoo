package campaign

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/money"
	"vaghty.com/barbers/internal/sms"
)

// Observe PostgreSQL's actual wait graph instead of using sleeps to guess
// whether a worker read an old row before the owner's cancellation commits.
func waitForCampaignBlocker(t *testing.T, ctx context.Context, observer *pgx.Conn, blocker uint32, description string) uint32 {
	t.Helper()
	ticker := time.NewTicker(5 * time.Millisecond)
	defer ticker.Stop()
	for {
		var waiter uint32
		err := observer.QueryRow(ctx, `SELECT COALESCE(min(pid),0)::int
			FROM pg_stat_activity WHERE datname=current_database() AND $1::int=ANY(pg_blocking_pids(pid))`, blocker).Scan(&waiter)
		if err != nil {
			t.Fatalf("wait for %s: %v", description, err)
		}
		if waiter != 0 {
			return waiter
		}
		select {
		case <-ctx.Done():
			t.Fatalf("never observed %s: %v", description, ctx.Err())
		case <-ticker.C:
		}
	}
}

func campaignClaimResult(t *testing.T, ctx context.Context, task <-chan error, description string) error {
	t.Helper()
	select {
	case err := <-task:
		return err
	case <-ctx.Done():
		t.Fatalf("%s did not finish: %v", description, ctx.Err())
		return ctx.Err()
	}
}

func TestCampaignCancelWinsBeforeSingleSubmissionClaim(t *testing.T) {
	s, actor, _, clients := fixture(t)
	campaignID, ids, credits := queuedCampaign(t, s, actor, clients[:1])
	id := ids[0]
	ctx, done := context.WithTimeout(context.Background(), 10*time.Second)
	defer done()
	db := s.Money.DB

	// Exercise the controlled single-adapter compatibility path without any
	// network. The old implementation must reach the fake if it loses the claim.
	if _, err := db.Exec(ctx, `UPDATE sms_controls SET balance_rial=1000000,balance_at=clock_timestamp(),
		estimate_per_segment_rial=1,tariff_at=clock_timestamp() WHERE singleton`); err != nil {
		t.Fatal(err)
	}
	var calls atomic.Int32
	s.Sender = Kavenegar{Line: "fixture", Control: &sms.Control{DB: db}, Client: &http.Client{
		Transport: batchHTTP(func(r *http.Request) (*http.Response, error) {
			calls.Add(1)
			if !strings.HasSuffix(r.URL.Path, "/send.json") {
				return nil, errors.New("unexpected local fixture adapter method")
			}
			if err := r.ParseForm(); err != nil {
				t.Fatal(err)
			}
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(
				`{"return":{"status":200},"entries":[{"messageid":9876543,"status":10,"receptor":` + strconv.Quote(r.Form.Get("receptor")) + `}]}`))}, nil
		}),
	}}

	observer, err := pgx.ConnectConfig(ctx, db.Config().ConnConfig.Copy())
	if err != nil {
		t.Fatal(err)
	}
	defer observer.Close(context.Background())
	gate, err := db.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer gate.Rollback(context.Background())
	var gatePID uint32
	if err := gate.QueryRow(ctx, `SELECT pg_backend_pid() FROM sms_balances WHERE provider_id=$1 FOR UPDATE`, actor).Scan(&gatePID); err != nil {
		t.Fatal(err)
	}

	cancelKey := identity.NewID("key")
	cancelled := make(chan error, 1)
	go func() {
		_, err := s.Cancel(ctx, actor, cancelKey, campaignID)
		cancelled <- err
	}()
	// Cancel has locked the recipient; its normal credit trigger is waiting on
	// the fixture balance row. Process can still read the previous MVCC state.
	cancelPID := waitForCampaignBlocker(t, ctx, observer, gatePID, "cancel blocked on credit balance")

	processed := make(chan error, 1)
	go func() { processed <- s.Process(ctx, id) }()
	waitForCampaignBlocker(t, ctx, observer, cancelPID, "worker blocked on cancellation's recipient lock")
	if err := gate.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	if err := campaignClaimResult(t, ctx, cancelled, "cancel"); err != nil {
		t.Fatal(err)
	}
	if err := campaignClaimResult(t, ctx, processed, "single worker"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Cancel(ctx, actor, cancelKey, campaignID); err != nil {
		t.Fatal("cancellation replay failed", err)
	}

	var state, code string
	var submitted bool
	var authorizations, costs int
	err = db.QueryRow(ctx, `SELECT state,error_code,submitted_at IS NOT NULL,
		(SELECT count(*) FROM sms_authorizations WHERE local_id=$1),
		(SELECT count(*) FROM sms_costs WHERE local_id=$1)
		FROM sms_recipients WHERE id=$1`, id).Scan(&state, &code, &submitted, &authorizations, &costs)
	if err != nil || state != "rejected" || code != "cancelled" || submitted || authorizations != 0 || costs != 0 || calls.Load() != 0 {
		t.Fatalf("lost claim authorized or submitted: state=%s code=%s submitted=%t authorizations=%d costs=%d adapter-calls=%d err=%v",
			state, code, submitted, authorizations, costs, calls.Load(), err)
	}
	var posts int
	var available, reserved int64
	err = db.QueryRow(ctx, `SELECT count(*),COALESCE(sum(available_delta),0),COALESCE(sum(reserved_delta),0)
		FROM sms_credit_entries WHERE provider_id=$1 AND id=$2 AND kind='rejected'`,
		actor, fmt.Sprintf("dispatch:%d", id)).Scan(&posts, &available, &reserved)
	if err != nil || posts != 1 || available != int64(credits) || reserved != -int64(credits) {
		t.Fatalf("cancel did not restore the hold exactly once: posts=%d available=%d reserved=%d err=%v", posts, available, reserved, err)
	}
	summary, err := s.Summary(ctx, actor)
	if err != nil || len(summary.Items) != 1 || summary.Items[0].State != "complete" || summary.PaidAvailable != 100 || summary.Reserved != 0 {
		t.Fatalf("campaign did not end without a hold: available=%d reserved=%d err=%v", summary.PaidAvailable, summary.Reserved, err)
	}
}

type cancelClaimSender struct {
	id             int64
	entered        chan struct{}
	release        chan struct{}
	sends, lookups atomic.Int32
}

func (f *cancelClaimSender) Send(ctx context.Context, id int64, _, _ string) (Delivery, error) {
	if id != f.id || f.sends.Add(1) != 1 {
		return Delivery{}, errors.New("unexpected second fixture send")
	}
	close(f.entered)
	select {
	case <-f.release:
		return Delivery{}, money.ErrUnavailable // simulated loss after durable claim
	case <-ctx.Done():
		return Delivery{}, ctx.Err()
	}
}

func (f *cancelClaimSender) Status(_ context.Context, local, external int64) (Delivery, error) {
	if local != f.id || external != 0 || f.lookups.Add(1) != 1 {
		return Delivery{}, errors.New("inquiry did not use the single original local ID")
	}
	return Delivery{ID: f.id + 8000000, State: "delivered"}, nil
}

func TestCampaignSingleClaimWinsBeforeCancelAndKeepsInquiry(t *testing.T) {
	s, actor, _, clients := fixture(t)
	campaignID, ids, credits := queuedCampaign(t, s, actor, clients[:1])
	ctx, done := context.WithTimeout(context.Background(), 10*time.Second)
	defer done()
	sender := &cancelClaimSender{id: ids[0], entered: make(chan struct{}), release: make(chan struct{})}
	s.Sender = sender
	processed := make(chan error, 1)
	go func() { processed <- s.Process(ctx, ids[0]) }()
	select {
	case <-sender.entered:
	case <-ctx.Done():
		t.Fatal("fixture adapter did not receive the durable claim")
	}

	cancelKey := identity.NewID("key")
	if _, err := s.Cancel(ctx, actor, cancelKey, campaignID); err != nil {
		t.Fatal(err)
	}
	var state string
	var submitted bool
	var cancelled bool
	err := s.Money.DB.QueryRow(ctx, `SELECT r.state,r.submitted_at IS NOT NULL,c.cancelled
		FROM sms_recipients r JOIN sms_campaigns c ON c.id=r.campaign_id WHERE r.id=$1`, ids[0]).Scan(&state, &submitted, &cancelled)
	summary, summErr := s.Summary(ctx, actor)
	if err != nil || summErr != nil || state != "submitting" || !submitted || !cancelled ||
		summary.Reserved != int64(credits) || summary.PaidAvailable != 100-int64(credits) {
		t.Fatalf("cancellation disturbed a prior claim: state=%s submitted=%t cancelled=%t available=%d reserved=%d err=%v summaryErr=%v",
			state, submitted, cancelled, summary.PaidAvailable, summary.Reserved, err, summErr)
	}
	close(sender.release)
	if err := campaignClaimResult(t, ctx, processed, "single worker"); !errors.Is(err, money.ErrUnavailable) {
		t.Fatalf("fixture should have a lost result, got %v", err)
	}
	for range 2 {
		if err := s.Process(ctx, ids[0]); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.Cancel(ctx, actor, cancelKey, campaignID); err != nil {
		t.Fatal("cancellation replay failed", err)
	}
	var posts int
	var available, reserved int64
	err = s.Money.DB.QueryRow(ctx, `SELECT count(*),COALESCE(sum(available_delta),0),COALESCE(sum(reserved_delta),0)
		FROM sms_credit_entries WHERE provider_id=$1 AND id=$2 AND kind='delivered'`,
		actor, fmt.Sprintf("dispatch:%d", ids[0])).Scan(&posts, &available, &reserved)
	summary, summErr = s.Summary(ctx, actor)
	if err != nil || summErr != nil || len(summary.Items) != 1 || summary.Items[0].State != "complete" ||
		summary.Reserved != 0 || summary.PaidAvailable != 100-int64(credits) || posts != 1 || available != 0 ||
		reserved != -int64(credits) || sender.sends.Load() != 1 || sender.lookups.Load() != 1 {
		t.Fatalf("the winning claim did not settle once: posts=%d availableDelta=%d reservedDelta=%d sends=%d lookups=%d err=%v summaryErr=%v",
			posts, available, reserved, sender.sends.Load(), sender.lookups.Load(), err, summErr)
	}
}
