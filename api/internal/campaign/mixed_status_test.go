package campaign

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"testing"

	"vaghty.com/barbers/internal/money"
)

func campaignTestResult(t *testing.T, entries ...map[string]any) *http.Response {
	t.Helper()
	body, err := json.Marshal(map[string]any{
		"return": map[string]int{"status": 200}, "entries": entries,
	})
	if err != nil {
		t.Fatal(err)
	}
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(bytes.NewReader(body))}
}

func TestBatchMixedUnknownStatusPreservesHoldAndFinalizesKnownRecipient(t *testing.T) {
	s, actor, _, clients := fixture(t)
	ctx := context.Background()
	campaignID, ids, credits := queuedCampaign(t, s, actor, clients)
	if len(ids) != 2 {
		t.Fatalf("expected two fixture recipients, got %d", len(ids))
	}
	uncertain, healthy := ids[0], ids[1]
	external := func(local int64) int64 { return 9000000 + local }
	sends, inquiries := 0, 0
	s.Sender = Kavenegar{Line: "fixture", Client: &http.Client{Transport: batchHTTP(func(r *http.Request) (*http.Response, error) {
		if err := r.ParseForm(); err != nil {
			t.Fatal(err)
		}
		switch {
		case strings.HasSuffix(r.URL.Path, "/sendarray.json"):
			sends++
			var locals []int64
			var receptors []string
			if err := json.Unmarshal([]byte(r.Form.Get("localmessageids")), &locals); err != nil || !slices.Equal(locals, ids) {
				t.Fatal("send did not keep its original local correlation", err)
			}
			if err := json.Unmarshal([]byte(r.Form.Get("receptor")), &receptors); err != nil || len(receptors) != 2 {
				t.Fatal("expected two synthetic recipients", err)
			}
			return campaignTestResult(t,
				map[string]any{"messageid": external(uncertain), "receptor": receptors[0], "status": 100},
				map[string]any{"messageid": external(healthy), "receptor": receptors[1], "status": 10},
			), nil
		case strings.HasSuffix(r.URL.Path, "/statuslocalmessageid.json"):
			inquiries++
			if r.Form.Get("localid") != strconv.FormatInt(uncertain, 10) {
				t.Fatal("recovery must inquire only the original unresolved local ID")
			}
			status := 100
			if inquiries > 1 {
				status = 10
			}
			return campaignTestResult(t, map[string]any{"messageid": external(uncertain), "localid": uncertain, "status": status}), nil
		default:
			t.Fatal("unexpected method on fake transport")
			return nil, errors.New("unexpected fixture method")
		}
	})}}

	if err := s.DispatchBatch(ctx, ids); err != nil {
		t.Fatalf("mixed response must not block later known outcomes: %v", err)
	}

	db := s.Money.DB
	var uncertainSegments int
	assertOpen := func() {
		t.Helper()
		var state string
		var submitted bool
		var attempts int
		var vendorID int64
		err := db.QueryRow(ctx, `SELECT state,submitted_at IS NOT NULL,attempts,COALESCE(external_id,0),segments
			FROM sms_recipients WHERE id=$1`, uncertain).Scan(&state, &submitted, &attempts, &vendorID, &uncertainSegments)
		if err != nil || state != "submitting" || !submitted || attempts != 1 || vendorID != 0 {
			t.Fatalf("unclassified result changed durable submission: state=%s submitted=%t attempts=%d reference=%d err=%v",
				state, submitted, attempts, vendorID, err)
		}
		err = db.QueryRow(ctx, `SELECT state,COALESCE(external_id,0) FROM sms_recipients WHERE id=$1`, healthy).Scan(&state, &vendorID)
		if err != nil || state != "delivered" || vendorID != external(healthy) {
			t.Fatalf("healthy response did not finalize: state=%s reference=%d err=%v", state, vendorID, err)
		}
		summary, err := s.Summary(ctx, actor)
		if err != nil || len(summary.Items) != 1 || summary.Items[0].State != "sending" || summary.PaidAvailable != 100-int64(credits) ||
			summary.Reserved != int64(uncertainSegments) || summary.Items[0].Delivered != 1 || summary.Items[0].Unresolved != 1 {
			t.Fatalf("mixed response did not preserve exactly the uncertain hold: available=%d reserved=%d err=%v", summary.PaidAvailable, summary.Reserved, err)
		}
		var entries, results int
		err = db.QueryRow(ctx, `SELECT
			(SELECT count(*) FROM sms_credit_entries WHERE provider_id=$1 AND id=$2),
			(SELECT count(*) FROM sms_costs WHERE provider_id=$1 AND local_id=$3)`,
			actor, fmt.Sprintf("dispatch:%d", uncertain), uncertain).Scan(&entries, &results)
		if err != nil || entries != 0 || results != 0 {
			t.Fatalf("unclassified delivery affected accounting: ledger=%d cost-results=%d err=%v", entries, results, err)
		}
	}
	assertOpen()
	var batches int
	if err := db.QueryRow(ctx, `SELECT count(*) FROM sms_batches WHERE purpose='campaign' AND local_ids=$1`, ids).Scan(&batches); err != nil || batches != 1 {
		t.Fatalf("original batch correlation was not retained once: batches=%d err=%v", batches, err)
	}

	if err := s.DispatchBatch(ctx, ids); err != nil {
		t.Fatal(err)
	}
	if err := s.RecoverBatch(ctx, ids); err != nil {
		t.Fatal(err)
	}
	assertOpen()
	for range 2 {
		if err := s.RecoverBatch(ctx, ids); err != nil {
			t.Fatal(err)
		}
		if err := s.DispatchBatch(ctx, ids); err != nil {
			t.Fatal(err)
		}
	}
	var posted int
	var reservedDelta, availableDelta int64
	err := db.QueryRow(ctx, `SELECT count(*),sum(reserved_delta),sum(available_delta)
		FROM sms_credit_entries WHERE provider_id=$1 AND reference=$2 AND kind='delivered'`,
		actor, campaignID).Scan(&posted, &reservedDelta, &availableDelta)
	if err != nil || posted != 2 || reservedDelta != -int64(credits) || availableDelta != 0 || sends != 1 || inquiries != 2 {
		t.Fatalf("settlement did not follow one send and two inquiries: entries=%d reserved=%d available=%d sends=%d inquiries=%d err=%v",
			posted, reservedDelta, availableDelta, sends, inquiries, err)
	}
	summary, err := s.Summary(ctx, actor)
	if err != nil || len(summary.Items) != 1 || summary.Items[0].State != "complete" || summary.PaidAvailable != 100-int64(credits) ||
		summary.Reserved != 0 || summary.Items[0].Delivered != 2 {
		t.Fatalf("recovered batch did not complete: available=%d reserved=%d err=%v", summary.PaidAvailable, summary.Reserved, err)
	}
}

func TestSingleUnknownStatusDefersWithOriginalLocalID(t *testing.T) {
	s, actor, _, clients := fixture(t)
	ctx := context.Background()
	_, ids, credits := queuedCampaign(t, s, actor, clients[:1])
	local := strconv.FormatInt(ids[0], 10)
	sends, inquiries := 0, 0
	s.Sender = Kavenegar{Line: "fixture", Client: &http.Client{Transport: batchHTTP(func(r *http.Request) (*http.Response, error) {
		if err := r.ParseForm(); err != nil || r.Form.Get("localid") != local {
			t.Fatal("single submit/inquiry must keep its original local ID", err)
		}
		switch {
		case strings.HasSuffix(r.URL.Path, "/send.json"):
			sends++
			return campaignTestResult(t, map[string]any{"messageid": ids[0] + 9000000, "status": 100}), nil
		case strings.HasSuffix(r.URL.Path, "/statuslocalmessageid.json"):
			inquiries++
			return campaignTestResult(t, map[string]any{"messageid": ids[0] + 9000000, "status": 10}), nil
		default:
			t.Fatal("unexpected method on fake transport")
			return nil, errors.New("unexpected fixture method")
		}
	})}}
	if err := s.Process(ctx, ids[0]); !errors.Is(err, money.ErrUnavailable) {
		t.Fatalf("unknown result must use the existing inquiry deferral, got %v", err)
	}
	summary, err := s.Summary(ctx, actor)
	if err != nil || summary.Reserved != int64(credits) || summary.PaidAvailable != 100-int64(credits) {
		t.Fatalf("single unclassified result consumed or released its hold: available=%d reserved=%d err=%v", summary.PaidAvailable, summary.Reserved, err)
	}
	for range 2 {
		if err := s.Process(ctx, ids[0]); err != nil {
			t.Fatal(err)
		}
	}
	summary, err = s.Summary(ctx, actor)
	if err != nil || len(summary.Items) != 1 || summary.Items[0].Delivered != 1 || summary.Reserved != 0 ||
		summary.PaidAvailable != 100-int64(credits) || sends != 1 || inquiries != 1 {
		t.Fatalf("single recovery did not settle once: available=%d reserved=%d sends=%d inquiries=%d err=%v",
			summary.PaidAvailable, summary.Reserved, sends, inquiries, err)
	}
}
