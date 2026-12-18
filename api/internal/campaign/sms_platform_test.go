package campaign

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"io"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/money"
	"vaghty.com/barbers/internal/sms"
)

func TestAllAudienceReplayDoesNotExpandAfterClientCreation(t *testing.T) {
	s, actor, biz, clients := fixture(t)
	ctx := context.Background()
	for _, c := range clients {
		if _, e := s.Consent(ctx, actor, identity.NewID("key"), c, true, "test permission"); e != nil {
			t.Fatal(e)
		}
	}
	key := identity.NewID("key")
	in := Draft{Title: "all", Message: "سلام", All: true}
	first, e := s.Save(ctx, actor, key, "", in)
	if e != nil {
		t.Fatal(e)
	}
	k, p, e := s.Identity.ProtectContact("09123456999")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.Money.DB.Exec(ctx, `INSERT INTO shop_clients(id,business_id,name,phone_key,phone_cipher) VALUES($1,$2,'تازه',$3,$4)`, identity.NewID("cli"), biz, k, p); e != nil {
		t.Fatal(e)
	}
	second, e := s.Save(ctx, actor, key, "", in)
	var before, after map[string]any
	_ = json.Unmarshal(first.Body, &before)
	_ = json.Unmarshal(second.Body, &after)
	if e != nil || before["id"] != after["id"] {
		t.Fatal("replay changed saved audience", e)
	}
	var draft struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(first.Body, &draft)
	var count int
	if e = s.Money.DB.QueryRow(ctx, `SELECT jsonb_array_length(client_ids) FROM sms_campaigns WHERE id=$1`, draft.ID).Scan(&count); e != nil || count != len(clients) {
		t.Fatal(count, e)
	}
}
func TestEarnedWalletPurchaseHasFundingAndConsumptionProvenance(t *testing.T) {
	s, actor, _, clients := fixture(t)
	s.Money.SMSEnabled = true
	ctx := context.Background()
	account := money.Account("provider", actor)
	if _, e := s.Money.DB.Exec(ctx, `INSERT INTO money_accounts(id) VALUES($1)`, account); e != nil {
		t.Fatal(e)
	}
	if _, e := s.Money.DB.Exec(ctx, `INSERT INTO money_transfers(id,debit,credit,amount,kind,reference) VALUES($1,'system:clearing',$2,1000000,'test','fixture')`, identity.NewID("seed"), account); e != nil {
		t.Fatal(e)
	}
	key := identity.NewID("key")
	r, e := s.Money.BuySMSFrom(ctx, actor, key, 50, "earned")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.Money.BuySMSFrom(ctx, actor, key, 50, "earned"); e != nil {
		t.Fatal(e)
	}
	var balance int64
	if e = s.Money.DB.QueryRow(ctx, `SELECT balance FROM money_accounts WHERE id=$1`, account).Scan(&balance); e != nil || balance != 500000 {
		t.Fatal(balance, e)
	}
	var order struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(r.Body, &order)
	var source string
	if e = s.Money.DB.QueryRow(ctx, `SELECT source FROM sms_purchase_lots WHERE id=$1`, order.ID).Scan(&source); e != nil || source != "wallet_earned" {
		t.Fatal(source, e)
	}
	_, ids, _ := queuedCampaign(t, s, actor, clients[:1])
	if e = s.Process(ctx, ids[0]); e != nil {
		t.Fatal(e)
	}
	var consumed int
	if e = s.Money.DB.QueryRow(ctx, `SELECT COALESCE(sum(quantity),0)::int FROM sms_consumption WHERE entry_id=$1`, "dispatch:"+strconv.FormatInt(ids[0], 10)).Scan(&consumed); e != nil || consumed == 0 {
		t.Fatal(consumed, e)
	}
}
func TestCancellationRestoresOnlyQueuedCredits(t *testing.T) {
	s, actor, _, clients := fixture(t)
	id, ids, credits := queuedCampaign(t, s, actor, clients)
	ctx := context.Background()
	if e := s.Process(ctx, ids[0]); e != nil {
		t.Fatal(e)
	}
	if _, e := s.Cancel(ctx, actor, identity.NewID("key"), id); e != nil {
		t.Fatal(e)
	}
	summary, e := s.Summary(ctx, actor)
	if e != nil || summary.Reserved != 0 || summary.Available != 100-int64(credits/2) {
		t.Fatal(summary, e)
	}
	if _, e = s.Recipients(ctx, actor+1000000, id, ""); e != nil {
		t.Fatal(e)
	}
}

type batchHTTP func(*http.Request) (*http.Response, error)

func (f batchHTTP) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestBatchUnknownAcceptanceRecoversOriginalIDsAndChargesOnce(t *testing.T) {
	s, actor, _, clients := fixture(t)
	_, ids, credits := queuedCampaign(t, s, actor, clients)
	ctx := context.Background()
	calls := 0
	s.Sender = Kavenegar{Key: "batch-fixture", Line: "1000", Client: &http.Client{Transport: batchHTTP(func(r *http.Request) (*http.Response, error) {
		_ = r.ParseForm()
		entries := []map[string]any{}
		if strings.HasSuffix(r.URL.Path, "/sms/send.json") {
			calls++
			return nil, errors.New("simulated response loss after acceptance")
		}
		if !strings.HasSuffix(r.URL.Path, "/statuslocalmessageid.json") {
			t.Fatal("unexpected recovery method")
		}
		for _, raw := range strings.Split(r.Form.Get("localid"), ",") {
			id, _ := strconv.ParseInt(raw, 10, 64)
			entries = append(entries, map[string]any{"messageid": id + 900000, "localid": raw, "status": 10})
		}
		body, _ := json.Marshal(map[string]any{"return": map[string]any{"status": 200}, "entries": entries})
		return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(body))}, nil
	})}}
	if e := s.DispatchBatch(ctx, ids); e == nil {
		t.Fatal("expected response loss")
	}
	if e := s.DispatchBatch(ctx, ids); e != nil {
		t.Fatal(e)
	}
	if e := s.RecoverBatch(ctx, ids); e != nil {
		t.Fatal(e)
	}
	if e := s.RecoverBatch(ctx, ids); e != nil {
		t.Fatal(e)
	}
	summary, e := s.Summary(ctx, actor)
	if e != nil || calls != len(ids) || summary.Reserved != 0 || summary.Available != 100-int64(credits) || summary.Items[0].Delivered != 2 {
		t.Fatal(summary, calls, e)
	}
}

func TestAudiencePaginationAndAllSnapshotBeyondThousandClients(t *testing.T) {
	s, actor, biz, _ := fixture(t)
	ctx := context.Background()
	rows := [][]any{}
	for i := 0; i < 1005; i++ {
		phone := fmt.Sprintf("09123%06d", i)
		key, cipher, e := s.Identity.ProtectContact(phone)
		if e != nil {
			t.Fatal(e)
		}
		rows = append(rows, []any{identity.NewID("cli"), biz, "مشتری", key, cipher})
	}
	if _, e := s.Money.DB.CopyFrom(ctx, pgx.Identifier{"shop_clients"}, []string{"id", "business_id", "name", "phone_key", "phone_cipher"}, pgx.CopyFromRows(rows)); e != nil {
		t.Fatal(e)
	}
	if _, e := s.Money.DB.Exec(ctx, `INSERT INTO sms_permissions(business_id,phone_key,consent,source) SELECT business_id,phone_key,true,'explicit fixture' FROM shop_clients WHERE business_id=$1`, biz); e != nil {
		t.Fatal(e)
	}
	total := 0
	cursor := ""
	for {
		page, e := s.AudiencePage(ctx, actor, cursor, "")
		if e != nil {
			t.Fatal(e)
		}
		if len(page.Items) > 200 {
			t.Fatal("unbounded page")
		}
		total += len(page.Items)
		cursor = page.Next
		if cursor == "" {
			break
		}
	}
	if total != 1007 {
		t.Fatal("audience truncated", total)
	}
	r, e := s.Save(ctx, actor, identity.NewID("key"), "", Draft{Title: "all", Message: "سلام", All: true})
	if e != nil {
		t.Fatal(e)
	}
	var d struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(r.Body, &d)
	var selected int
	if e = s.Money.DB.QueryRow(ctx, `SELECT jsonb_array_length(client_ids) FROM sms_campaigns WHERE id=$1`, d.ID).Scan(&selected); e != nil || selected != total {
		t.Fatal(selected, e)
	}
}

func TestSMSReportDoesNotTreatUnusedCreditSalesAsProfit(t *testing.T) {
	s, actor, _, _ := fixture(t)
	ctx := context.Background()
	s.Money.SMSEnabled = true
	account := money.Account("provider", actor)
	if _, e := s.Money.DB.Exec(ctx, `INSERT INTO money_accounts(id) VALUES($1)`, account); e != nil {
		t.Fatal(e)
	}
	if _, e := s.Money.DB.Exec(ctx, `INSERT INTO money_transfers(id,debit,credit,amount,kind,reference) VALUES($1,'system:clearing',$2,100000,'test','fixture')`, identity.NewID("seed"), account); e != nil {
		t.Fatal(e)
	}
	if _, e := s.Money.BuySMSFrom(ctx, actor, identity.NewID("key"), 10, "earned"); e != nil {
		t.Fatal(e)
	}
	var output bytes.Buffer
	_ = (&sms.Control{DB: s.Money.DB}).Report(ctx, &output)
	var report map[string]json.RawMessage
	if e := json.Unmarshal(output.Bytes(), &report); e != nil {
		t.Fatal(e)
	}
	var purchases []map[string]string
	if e := json.Unmarshal(report["purchases"], &purchases); e != nil {
		t.Fatal(e)
	}
	found := false
	for _, p := range purchases {
		if p["provider_id"] == strconv.FormatInt(actor, 10) {
			found = true
			if p["remaining_obligation_rial"] != "100000" {
				t.Fatal("unused sale was not an obligation", p)
			}
		}
	}
	if !found {
		t.Fatal("purchase attribution missing")
	}
}
func TestSMSAuthorizationFreezeIsAtomic(t *testing.T) {
	s, actor, _, _ := fixture(t)
	ctx := context.Background()
	tx, e := s.Money.DB.Begin(ctx)
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback(ctx)
	if _, e = tx.Exec(ctx, `UPDATE sms_controls SET frozen=true WHERE singleton`); e != nil {
		t.Fatal(e)
	}
	if e = (&sms.Control{DB: s.Money.DB}).Authorize(ctx, tx, "campaign", 900000000000, actor, 1); e != sms.ErrUnavailable {
		t.Fatal("frozen send was authorized", e)
	}
}

func TestOTPHasReservedHTTPAdmissionDuringCampaignSend(t *testing.T) {
	s, _, _, _ := fixture(t)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	control := &sms.Control{DB: s.Money.DB}
	release, e := control.Acquire(ctx, "campaign")
	if e != nil {
		t.Fatal(e)
	}
	defer release()
	otpRelease, e := control.Acquire(ctx, "otp")
	if e != nil {
		t.Fatal("campaign blocked OTP reserved capacity", e)
	}
	defer otpRelease()
	short, stop := context.WithTimeout(ctx, 20*time.Millisecond)
	defer stop()
	if r, e := control.Acquire(short, "campaign"); e == nil {
		r()
		t.Fatal("campaign used reserved OTP slot")
	}
}

func TestEarnedCreditPurchaseCompetesWithPayoutReservation(t *testing.T) {
	s, actor, _, _ := fixture(t)
	s.Money.SMSEnabled = true
	ctx := context.Background()
	account := money.Account("provider", actor)
	if _, e := s.Money.DB.Exec(ctx, `INSERT INTO money_accounts(id) VALUES($1)`, account); e != nil {
		t.Fatal(e)
	}
	if _, e := s.Money.DB.Exec(ctx, `INSERT INTO money_transfers(id,debit,credit,amount,kind,reference) VALUES($1,'system:clearing',$2,100000,'test','fixture')`, identity.NewID("seed"), account); e != nil {
		t.Fatal(e)
	}
	result := make(chan error, 2)
	go func() { _, e := s.Money.BuySMSFrom(ctx, actor, identity.NewID("key"), 10, "earned"); result <- e }()
	go func() {
		_, e := s.Money.Command(ctx, "provider", actor, identity.NewID("key"), "test.payout", struct{}{}, func(tx pgx.Tx) (any, error) {
			if e := money.LockWallet(ctx, tx, "provider", actor); e != nil {
				return nil, e
			}
			var available int64
			if e := tx.QueryRow(ctx, `SELECT balance FROM money_accounts WHERE id=$1`, account).Scan(&available); e != nil {
				return nil, e
			}
			if available < 100000 {
				return nil, money.ErrFunds
			}
			e := money.Transfer(ctx, tx, identity.NewID("reserve"), account, "system:clearing", 100000, "test.payout", "fixture")
			return map[string]bool{"reserved": true}, e
		})
		result <- e
	}()
	successes := 0
	for i := 0; i < 2; i++ {
		e := <-result
		if e == nil {
			successes++
		} else if !errors.Is(e, money.ErrFunds) {
			t.Fatal(e)
		}
	}
	if successes != 1 {
		t.Fatal("same earnings spent twice", successes)
	}
	var balance int64
	if e := s.Money.DB.QueryRow(ctx, `SELECT balance FROM money_accounts WHERE id=$1`, account).Scan(&balance); e != nil || balance != 0 {
		t.Fatal(balance, e)
	}
}

func TestKnownUnsubmittedRetryCountsInNewDailyBudget(t *testing.T) {
	s, actor, _, _ := fixture(t)
	ctx := context.Background()
	var local int64
	if e := s.Money.DB.QueryRow(ctx, `SELECT nextval(pg_get_serial_sequence('sms_recipients','id'))`).Scan(&local); e != nil {
		t.Fatal(e)
	}
	if _, e := s.Money.DB.Exec(ctx, `INSERT INTO sms_authorizations(local_id,purpose,provider_id,segments,created_at) VALUES($1,'campaign',$2,1,clock_timestamp()-interval '1 day')`, local, actor); e != nil {
		t.Fatal(e)
	}
	tx, e := s.Money.DB.Begin(ctx)
	if e != nil {
		t.Fatal(e)
	}
	if e = (&sms.Control{DB: s.Money.DB}).Authorize(ctx, tx, "campaign", local, actor, 1); e != nil {
		_ = tx.Rollback(ctx)
		t.Fatal(e)
	}
	if e = tx.Commit(ctx); e != nil {
		t.Fatal(e)
	}
	var count int
	if e = s.Money.DB.QueryRow(ctx, `SELECT count(*) FROM sms_authorizations WHERE local_id=$1`, local).Scan(&count); e != nil || count != 2 {
		t.Fatal("new day did not reserve budget", count, e)
	}
}

func TestCancellingEntireUnsentCampaignClosesItsLifecycle(t *testing.T) {
	s, actor, _, clients := fixture(t)
	id, _, _ := queuedCampaign(t, s, actor, clients)
	if _, e := s.Cancel(context.Background(), actor, identity.NewID("key"), id); e != nil {
		t.Fatal(e)
	}
	summary, e := s.Summary(context.Background(), actor)
	if e != nil || summary.Items[0].State != "complete" || summary.Reserved != 0 || summary.Available != 100 {
		t.Fatal(summary, e)
	}
}
