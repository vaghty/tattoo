package campaign

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/money"
)

func TestSubscriptionOnlyRejectsCampaignDraftBeforeEffects(t *testing.T) {
	finance := &money.Store{}
	finance.RestrictToSubscriptions()
	// Model a stale legacy admission/config switch. Neither DB nor real
	// sender is available: the policy check must precede all processing.
	s := &Store{Money: finance, Enabled: true}
	if _, err := s.Save(context.Background(), 1, "fixture", "", Draft{}); !errors.Is(err, money.ErrUnavailable) {
		t.Fatalf("restricted campaign draft: %v; want unavailable", err)
	}
}

func TestSubscriptionOnlyDoesNotRefreshExistingCampaignQuote(t *testing.T) {
	s, actor, _, clients := fixture(t)
	ctx := context.Background()
	if _, err := s.Consent(ctx, actor, identity.NewID("key"), clients[0], true, "fixture consent"); err != nil {
		t.Fatal(err)
	}
	saved, err := s.Save(ctx, actor, identity.NewID("key"), "", Draft{Title: "legacy", Message: "سلام", Clients: clients[:1]})
	if err != nil {
		t.Fatal(err)
	}
	var draft struct {
		ID string `json:"id"`
	}
	if err = json.Unmarshal(saved.Body, &draft); err != nil {
		t.Fatal(err)
	}
	quote, err := s.Estimate(ctx, actor, draft.ID)
	if err != nil || quote.Token == "" {
		t.Fatal("invalid baseline quote", err)
	}
	var before, after string
	if err = s.Money.DB.QueryRow(ctx, `SELECT quote_expires_at::text FROM sms_campaigns WHERE id=$1`, draft.ID).Scan(&before); err != nil {
		t.Fatal(err)
	}
	s.Money.RestrictToSubscriptions()
	disabled, err := s.Estimate(ctx, actor, draft.ID)
	if !errors.Is(err, money.ErrUnavailable) || disabled.Token != "" || disabled.Preview != "" {
		t.Error("disabled estimate produced a new quote/preview", err)
	}
	if err = s.Money.DB.QueryRow(ctx, `SELECT quote_expires_at::text FROM sms_campaigns WHERE id=$1`, draft.ID).Scan(&after); err != nil || after != before {
		t.Fatal("disabled estimate mutated quote expiry", err)
	}
}

func TestSubscriptionOnlyPausesCampaignAdmissionAndDispatch(t *testing.T) {
	s, actor, _, clients := fixture(t)
	ctx := context.Background()
	campaignID, ids, credits := queuedCampaign(t, s, actor, clients)
	sender := s.Sender.(*fakeSender)
	sender.unknown = true
	if err := s.Process(ctx, ids[0]); err == nil {
		t.Fatal("expected historical uncertain submission")
	}
	// A genuine eligible draft and quote from before the restriction are
	// retained, not erased nor grandfathered into fresh admission.
	saved, err := s.Save(ctx, actor, identity.NewID("key"), "", Draft{Title: "legacy draft", Message: "سلام", Clients: clients[:1]})
	if err != nil {
		t.Fatal(err)
	}
	var draft struct {
		ID      string `json:"id"`
		Version int64  `json:"version"`
	}
	if err = json.Unmarshal(saved.Body, &draft); err != nil {
		t.Fatal(err)
	}
	quote, err := s.Estimate(ctx, actor, draft.ID)
	if err != nil || quote.Recipients != 1 {
		t.Fatal("invalid baseline quote", quote, err)
	}
	s.Money.RestrictToSubscriptions() // Enabled intentionally remains true.
	if _, err = s.Send(ctx, actor, identity.NewID("key"), draft.ID, draft.Version, quote.Token); !errors.Is(err, money.ErrUnavailable) {
		t.Fatal("legacy quote admitted fresh promotion", err)
	}
	if _, err = s.Save(ctx, actor, identity.NewID("key"), "", Draft{Title: "new", Message: "سلام", Clients: clients[:1]}); !errors.Is(err, money.ErrUnavailable) {
		t.Fatal("new campaign draft admitted", err)
	}
	if _, err = s.Money.DB.Exec(ctx, `UPDATE sms_recipients SET updated_at=clock_timestamp()-interval '100 years' WHERE campaign_id=$1`, campaignID); err != nil {
		t.Fatal(err)
	}
	work, err := s.pendingRecipients(ctx)
	if err != nil {
		t.Fatal(err)
	}
	hasInquiry := false
	for _, id := range work {
		if id == ids[1] {
			t.Fatal("paused queued SMS selected")
		}
		hasInquiry = hasInquiry || id == ids[0]
	}
	if !hasInquiry {
		t.Fatal("historical submitted SMS not selected for inquiry")
	}
	if err = s.Process(ctx, ids[1]); err != nil {
		t.Fatal("old queued SMS should pause", err)
	}
	if err = s.Process(ctx, ids[0]); err != nil {
		t.Fatal("historical inquiry failed", err)
	}
	if sender.calls != 1 || len(sender.lookups) != 1 || sender.lookups[0] != [2]int64{ids[0], 0} {
		t.Fatalf("send count %d lookup identities %v", sender.calls, sender.lookups)
	}
	var queuedState, draftState string
	if err = s.Money.DB.QueryRow(ctx, `SELECT state FROM sms_recipients WHERE id=$1`, ids[1]).Scan(&queuedState); err != nil || queuedState != "queued" {
		t.Fatal("queued evidence changed", queuedState, err)
	}
	if err = s.Money.DB.QueryRow(ctx, `SELECT state FROM sms_campaigns WHERE id=$1`, draft.ID).Scan(&draftState); err != nil || draftState != "draft" {
		t.Fatal("draft evidence changed", draftState, err)
	}
	summary, err := s.Summary(ctx, actor)
	if err != nil || summary.Enabled || summary.SalesEnabled || !summary.RecoveryEnabled || summary.Reserved != int64(credits/2) || summary.Available != 100-int64(credits) {
		t.Fatal("historical ledger or reported policy changed", summary, err)
	}
	if _, err = s.Cancel(ctx, actor+1000000, identity.NewID("key"), campaignID); !errors.Is(err, money.ErrMissing) {
		t.Fatal("foreign owner cancellation not denied", err)
	}
	if _, err = s.Cancel(ctx, actor, identity.NewID("key"), campaignID); err != nil {
		t.Fatal("historical queued cancellation blocked", err)
	}
	summary, err = s.Summary(ctx, actor)
	if err != nil || summary.Reserved != 0 || summary.Available != 100-int64(credits/2) {
		t.Fatal("historical cancellation failed to restore only unsent hold", summary, err)
	}
}

func TestSubscriptionOnlyPausesBothBatchEntryPoints(t *testing.T) {
	s, actor, _, clients := fixture(t)
	ctx := context.Background()
	_, ids, credits := queuedCampaign(t, s, actor, clients[:1])
	calls := 0
	k := Kavenegar{Line: "fixture", Client: &http.Client{Transport: batchHTTP(func(*http.Request) (*http.Response, error) {
		calls++
		return nil, errors.New("no campaign transport is authorized in this test")
	})}}
	s.Sender = k
	s.Money.RestrictToSubscriptions()
	if err := s.DispatchBatch(ctx, ids); err != nil {
		t.Fatal("restricted batch should pause", err)
	}
	if err := s.dispatchRecipient(ctx, k, ids[0]); err != nil {
		t.Fatal("restricted individual batch claim should pause", err)
	}
	if err := s.RecoverBatch(ctx, ids); err != nil {
		t.Fatal("queued recipient is not a recovery target", err)
	}
	if calls != 0 {
		t.Fatal("restricted worker attempted transport", calls)
	}
	var state string
	if err := s.Money.DB.QueryRow(ctx, `SELECT state FROM sms_recipients WHERE id=$1`, ids[0]).Scan(&state); err != nil || state != "queued" {
		t.Fatal("queued evidence changed", state, err)
	}
	summary, err := s.Summary(ctx, actor)
	if err != nil || summary.Enabled || summary.Reserved != int64(credits) || summary.Available != 100-int64(credits) {
		t.Fatal("historical hold changed", summary, err)
	}
}
