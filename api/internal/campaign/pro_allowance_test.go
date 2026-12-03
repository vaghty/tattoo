package campaign

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/money"
	"vaghty.com/barbers/internal/postgres"
)

func grantSMSPro(t *testing.T, s *Store, biz string, start, end time.Time) {
	t.Helper()
	id := identity.NewID("grant")
	if _, err := s.Money.DB.Exec(context.Background(), `INSERT INTO subscription_grants
 (id,business_id,source_kind,source_reference,reason,recorded_by,policy_version,state,starts_at,ends_at,anchor_at)
 VALUES($1,$2,'manual',$1,'monthly test','fixture','admin-pro-grant-v1','active',$3,$4,$3)`, id, biz, start, end); err != nil {
		t.Fatal(err)
	}
}

func createSMSQuote(t *testing.T, s *Store, actor int64, client string) (string, int64, Estimate) {
	t.Helper()
	ctx := context.Background()
	if _, err := s.Consent(ctx, actor, identity.NewID("key"), client, true, "اجازه حضوری"); err != nil {
		t.Fatal(err)
	}
	r, err := s.Save(ctx, actor, identity.NewID("key"), "", Draft{Title: "Pro campaign", Message: "سلام", Clients: []string{client}})
	if err != nil {
		t.Fatal(err)
	}
	var draft struct {
		ID      string `json:"id"`
		Version int64  `json:"version"`
	}
	if err = json.Unmarshal(r.Body, &draft); err != nil {
		t.Fatal(err)
	}
	estimate, err := s.Estimate(ctx, actor, draft.ID)
	if err != nil || estimate.Recipients != 1 || estimate.Credits < 2 {
		t.Fatal(estimate, err)
	}
	return draft.ID, draft.Version, estimate
}

// Preload already accepted recipient allocations without running the vendor,
// keeping each row within the actual per-recipient segment limit.
func useSMSAllowance(t *testing.T, s *Store, actor int64, biz, client string, period time.Time, count int) {
	t.Helper()
	ctx := context.Background()
	for count > 0 {
		n := min(count, 30)
		campaignID, token := identity.NewID("cmp"), identity.NewID("un")
		if _, err := s.Money.DB.Exec(ctx, `INSERT INTO sms_campaigns(id,business_id,provider_id,title,message,client_ids,state) VALUES($1,$2,$3,'history','history','[]','complete')`, campaignID, biz, actor); err != nil {
			t.Fatal(err)
		}
		var recipient int64
		if err := s.Money.DB.QueryRow(ctx, `INSERT INTO sms_recipients(campaign_id,client_id,phone_key,phone_cipher,message,segments,unsubscribe_token,state,accepted_at)
 SELECT $1,id,phone_key,phone_cipher,'',$3,$4,'delivered',clock_timestamp() FROM shop_clients WHERE id=$2 RETURNING id`, campaignID, client, n, token).Scan(&recipient); err != nil {
			t.Fatal(err)
		}
		if _, err := s.Money.DB.Exec(ctx, `INSERT INTO sms_pro_allocations(recipient_id,provider_id,period_start,segments) VALUES($1,$2,$3,$4)`, recipient, actor, period, n); err != nil {
			t.Fatal(err)
		}
		count -= n
	}
}

func allowanceAt(t *testing.T, s *Store, actor int64, at time.Time) *MonthlyAllowance {
	t.Helper()
	ctx := context.Background()
	var out *MonthlyAllowance
	if err := postgres.InTx(ctx, s.Money.DB, func(tx pgx.Tx) error {
		var err error
		out, err = proAllowanceAt(ctx, tx, actor, at)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestProSMSRolloverMixedFundingAndCancellation(t *testing.T) {
	s, actor, business, clients := fixture(t)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Microsecond)
	start, expiry := now.Add(-time.Hour), now.AddDate(0, 3, 0)
	if a := allowanceAt(t, s, actor, now); a != nil {
		t.Fatalf("Basic has a monthly allowance: %+v", a)
	}
	grantSMSPro(t, s, business, start, expiry)
	// Overlapping manual grant must not duplicate or reset the allocation.
	grantSMSPro(t, s, business, now.Add(-time.Minute), now.AddDate(0, 1, 0))
	first := allowanceAt(t, s, actor, now)
	if first == nil || first.Available != 100 || !first.startsAt.Equal(start) || !first.EndsAt.Before(expiry) {
		t.Fatalf("multi-month grant did not yield only the first 100: %+v", first)
	}
	useSMSAllowance(t, s, actor, business, clients[0], first.startsAt, 99)
	before, err := s.Summary(ctx, actor)
	if err != nil || before.Available != 1 || before.PaidAvailable != 0 {
		t.Fatal(before, err)
	}
	if _, err = s.Money.DB.Exec(ctx, `INSERT INTO sms_credit_entries(id,provider_id,available_delta,reserved_delta,kind,reference) VALUES($1,$2,100,0,'purchase','fixture')`, identity.NewID("credit"), actor); err != nil {
		t.Fatal(err)
	}
	id, version, estimate := createSMSQuote(t, s, actor, clients[0])
	if estimate.IncludedCredits != 1 || estimate.PaidCredits != estimate.Credits-1 {
		t.Fatalf("spend plan ignored the last complimentary segment: %+v", estimate)
	}
	sendKey := identity.NewID("key")
	for range 2 {
		if _, err = s.Send(ctx, actor, sendKey, id, version, estimate.Token); err != nil {
			t.Fatal(err)
		}
	}
	reserved, err := s.Summary(ctx, actor)
	if err != nil || reserved.MonthlyAllowance == nil || reserved.MonthlyAllowance.Available != 0 || reserved.PaidAvailable != int64(100-estimate.PaidCredits) || reserved.Reserved != int64(estimate.Credits) {
		t.Fatal(reserved, err)
	}
	if next := allowanceAt(t, s, actor, first.EndsAt); next == nil || next.Available != 100 {
		t.Fatalf("queued allocation from an old period affected the new period: %+v", next)
	}
	if _, err = s.Cancel(ctx, actor, identity.NewID("key"), id); err != nil {
		t.Fatal(err)
	}
	cancelled, err := s.Summary(ctx, actor)
	if err != nil || cancelled.MonthlyAllowance == nil || cancelled.MonthlyAllowance.Available != 1 || cancelled.PaidAvailable != 100 || cancelled.Reserved != 0 {
		t.Fatal(cancelled, err)
	}
	next := allowanceAt(t, s, actor, first.EndsAt)
	if next == nil || next.Available != 100 || !next.startsAt.Equal(first.EndsAt) || !next.EndsAt.After(first.EndsAt) {
		t.Fatalf("month boundary did not replenish exactly 100: %+v", next)
	}
	if a := allowanceAt(t, s, actor, expiry); a != nil {
		t.Fatalf("expired term still offers a monthly allowance: %+v", a)
	}
	if a := allowanceAt(t, s, actor+1000000, now); a != nil {
		t.Fatalf("cross-provider monthly allowance: %+v", a)
	}
}

func TestProSMSConcurrentQuotesDoNotSpendUnapprovedPaidCredits(t *testing.T) {
	s, actor, business, clients := fixture(t)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Microsecond)
	grantSMSPro(t, s, business, now.Add(-time.Hour), now.AddDate(0, 1, 0))
	start := allowanceAt(t, s, actor, now).startsAt
	useSMSAllowance(t, s, actor, business, clients[0], start, 99)
	if _, err := s.Money.DB.Exec(ctx, `INSERT INTO sms_credit_entries(id,provider_id,available_delta,reserved_delta,kind,reference) VALUES($1,$2,100,0,'purchase','fixture')`, identity.NewID("credit"), actor); err != nil {
		t.Fatal(err)
	}
	type quoted struct {
		id      string
		version int64
		proof   Estimate
	}
	quotes := make([]quoted, 2)
	for i, client := range clients {
		quotes[i].id, quotes[i].version, quotes[i].proof = createSMSQuote(t, s, actor, client)
		if quotes[i].proof.IncludedCredits != 1 {
			t.Fatal(quotes[i])
		}
	}
	var wg sync.WaitGroup
	results := make([]error, len(quotes))
	for i, q := range quotes {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, results[i] = s.Send(ctx, actor, identity.NewID("key"), q.id, q.version, q.proof.Token)
		}()
	}
	wg.Wait()
	won, stale := 0, 0
	for i, err := range results {
		switch {
		case err == nil:
			won++
			var recipient int64
			if err = s.Money.DB.QueryRow(ctx, `SELECT id FROM sms_recipients WHERE campaign_id=$1`, quotes[i].id).Scan(&recipient); err != nil {
				t.Fatal(err)
			}
			if err = s.Process(ctx, recipient); err != nil {
				t.Fatal(err)
			}
			if err = s.Process(ctx, recipient); err != nil {
				t.Fatal(err)
			}
		case errors.Is(err, money.ErrConflict):
			stale++
		default:
			t.Fatal(err)
		}
	}
	after, err := s.Summary(ctx, actor)
	if err != nil || won != 1 || stale != 1 || after.MonthlyAllowance == nil || after.MonthlyAllowance.Available != 0 || after.Reserved != 0 || s.Sender.(*fakeSender).calls != 1 {
		t.Fatalf("concurrent quote or accepted consumption drifted: %+v %v results=%v", after, err, results)
	}
	var consumed int
	if err = s.Money.DB.QueryRow(ctx, `SELECT COALESCE(sum(c.quantity),0) FROM sms_consumption c JOIN sms_purchase_lots l ON l.id=c.lot_id WHERE l.provider_id=$1`, actor).Scan(&consumed); err != nil || consumed != 100-int(after.PaidAvailable) {
		t.Fatalf("complimentary credit contaminated paid FIFO: consumed=%d paid=%d %v", consumed, after.PaidAvailable, err)
	}
}
