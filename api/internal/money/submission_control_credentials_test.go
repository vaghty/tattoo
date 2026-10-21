package money

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/identity"
)

func TestBlockedSubmissionControlPreservesCredentialRenewalAndOutgoingInquiry(t *testing.T) {
	for _, mode := range []string{"frozen", "missing"} {
		for _, kind := range []string{"refund", "payout"} {
			for _, initial := range []string{"submitting", "pending"} {
				t.Run(mode+"/"+kind+"/"+initial, func(t *testing.T) {
					s, out, payment := outgoingFixture(t, kind)
					unfrozenSubmissionControl(t, s)
					ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
					defer cancel()
					if initial == "submitting" {
						// A durable authorization without a known result is enough to
						// require inquiry. Actual process death belongs to c2.
						if err := s.authorizeOutgoing(ctx, out.ID); err != nil {
							t.Fatal(err)
						}
					} else if err := s.Process(ctx, "outgoing", out.ID); err != nil {
						t.Fatal(err)
					}
					created := additionalOutgoing(t, s, out)
					if mode == "frozen" {
						setSubmissionControl(t, s, true)
					} else {
						state, err := s.SubmissionState(ctx)
						if err != nil {
							t.Fatal(err)
						}
						if _, err = s.DB.Exec(ctx, `DELETE FROM money_submission_control WHERE singleton`); err != nil {
							t.Fatal(err)
						}
						t.Cleanup(func() {
							cleanup, cancel := context.WithTimeout(context.Background(), 5*time.Second)
							defer cancel()
							if _, err := s.DB.Exec(cleanup, `INSERT INTO money_submission_control(singleton,frozen,version,changed_at) VALUES(true,$1,$2,$3)`, state.Frozen, state.Version, state.ChangedAt); err != nil {
								t.Error(err)
							}
						})
					}
					config := s.DB.Config()
					config.MaxConns, config.MinConns = 2, 0
					db, err := pgxpool.NewWithConfig(ctx, config)
					if err != nil {
						t.Fatal(err)
					}
					t.Cleanup(db.Close)
					restarted := &Store{DB: db, Key: s.Key}
					business := identity.NewID("freeze_business")
					refreshes, inquiries, submissions := 0, 0, 0
					adapter := Vandar{Business: business, RefundAmountUnit: "rial", Client: &http.Client{Transport: transport(func(request *http.Request) (*http.Response, error) {
						if request.URL.Host != "api.vandar.io" {
							t.Errorf("unexpected vendor host: %s", request.URL.Host)
							return nil, errors.New("unexpected synthetic vendor host")
						}
						if request.Method == http.MethodPost && request.URL.Path == "/v3/refreshtoken" {
							refreshes++
							var body map[string]string
							if err := json.NewDecoder(request.Body).Decode(&body); err != nil || body["refreshtoken"] != "synthetic-seed-refresh" {
								t.Errorf("renewal lost original credentials: %v", err)
								return nil, errors.New("unexpected synthetic renewal credentials")
							}
							return reply(`{"access_token":"synthetic-fresh-access","refresh_token":"synthetic-fresh-refresh","expires_in":432000}`), nil
						}
						base := "/v4/business/" + business + "/settlement"
						if request.Method != http.MethodGet || (kind == "refund" && request.URL.Path != base) || (kind == "payout" && request.URL.Path != base+"/"+out.ID) {
							submissions++
							t.Errorf("unexpected submission or changed inquiry identity: %s %s", request.Method, request.URL.Path)
							return nil, errors.New("unexpected synthetic vendor operation")
						}
						if request.Header.Get("Authorization") != "Bearer synthetic-fresh-access" {
							t.Error("inquiry did not use renewed credentials")
							return nil, errors.New("unexpected synthetic inquiry credentials")
						}
						inquiries++
						return reply(fmt.Sprintf(`{"data":{"track_id":%q,"has_more":false,"settlements":[{"transaction_id":"child-done","iban":"IR820540102680020817909002","status":"DONE","amount":"25000","payment_number":%q,"type":"refund"},{"transaction_id":"child-returned","iban":"IR820540102680020817909002","status":"RETURNED","amount":"25000","payment_number":%q,"type":"refund"}]}}`, out.ID, out.ID, out.ID)), nil
					})}}
					adapter.TokenSource = restarted.TokenSource(business, "synthetic-seed-access", "synthetic-seed-refresh", adapter)
					restarted.Gateway = adapter
					blocked := ErrSubmissionFrozen
					if mode == "missing" {
						blocked = ErrUnavailable
					}
					if err := restarted.Process(ctx, "outgoing", created.ID); !errors.Is(err, blocked) {
						t.Fatalf("blocked created operation returned %v", err)
					}
					if refreshes != 0 || inquiries != 0 || submissions != 0 {
						t.Fatalf("unsubmitted operation reached vendor: refresh=%d inquiry=%d submit=%d", refreshes, inquiries, submissions)
					}
					for range 2 {
						if err := restarted.Process(ctx, "outgoing", out.ID); err != nil {
							t.Fatal("blocked control prevented renewal/inquiry", err)
						}
					}
					if refreshes != 1 || inquiries != 1 || submissions != 0 {
						t.Fatalf("duplicate or replacement vendor work: refresh=%d inquiry=%d submit=%d", refreshes, inquiries, submissions)
					}
					var raw []byte
					var expires time.Time
					var rotating bool
					if err := db.QueryRow(ctx, `SELECT protected_data,expires_at,rotating FROM money_credentials WHERE business=$1`, business).Scan(&raw, &expires, &rotating); err != nil {
						t.Fatal(err)
					}
					var stored credentials
					if err := restarted.open(raw, &stored); err != nil || stored.Access != "synthetic-fresh-access" || stored.Refresh != "synthetic-fresh-refresh" || rotating || !expires.After(time.Now().Add(24*time.Hour)) || strings.Contains(string(raw), "synthetic-fresh") {
						t.Fatal("replacement credentials were not safely persisted", err)
					}
					var state string
					if err := db.QueryRow(ctx, `SELECT state FROM money_outgoing WHERE id=$1`, created.ID).Scan(&state); err != nil || state != "created" {
						t.Fatalf("blocked reservation changed state: %s %v", state, err)
					}
					checkBalance(t, s, "outgoing:"+created.ID, 50000)
					checkBalance(t, s, "outgoing:"+out.ID, 0)
					var settled, returned, entries, total int64
					if err := db.QueryRow(ctx, `SELECT state,settled_rial,returned_rial FROM money_outgoing WHERE id=$1`, out.ID).Scan(&state, &settled, &returned); err != nil || state != "partial" || settled != 25000 || returned != 25000 {
						t.Fatalf("bad inquiry settlement: %s %d %d %v", state, settled, returned, err)
					}
					if err := db.QueryRow(ctx, `SELECT count(*),COALESCE(sum(amount),0) FROM money_transfers WHERE id IN ($1,$2)`, "settle:"+out.ID, "release:"+out.ID).Scan(&entries, &total); err != nil || entries != 2 || total != 50000 {
						t.Fatalf("duplicate/unbalanced inquiry effects: %d %d %v", entries, total, err)
					}
					if kind == "refund" {
						var available int64
						if err := db.QueryRow(ctx, `SELECT available FROM money_lots WHERE payment_id=$1`, payment).Scan(&available); err != nil || available != 125000 {
							t.Fatalf("original source return changed: %d %v", available, err)
						}
					}
				})
			}
		}
	}
}
