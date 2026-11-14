package money

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func reply(body string) *http.Response {
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Header: http.Header{"Content-Type": []string{"application/json"}}}
}
func TestVerifyRecoversOneShotAndRejectsWrongAmountOrInvoice(t *testing.T) {
	for _, tc := range []struct {
		name           string
		code           int
		amount, factor string
		wantError      bool
		verify         int
	}{{"new", 1, "100000.00", "payment", false, 1}, {"already", 2, "100000", "payment", false, 0}, {"wrong amount", 2, "100010", "payment", true, 0}, {"wrong invoice", 2, "100000", "other", true, 0}, {"fraction", 2, "100000.10", "payment", true, 0}} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			v := Vandar{Client: &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
				if strings.HasSuffix(r.URL.Path, "/verify") {
					calls++
					return reply(`{"status":1,"amount":"100000.00","factorNumber":"payment","transId":123,"wage":"501","shaparakWage":"1000"}`), nil
				}
				if r.URL.Path != "/api/v4/transaction" {
					t.Fatal(r.URL.Path)
				}
				return reply(fmt.Sprintf(`{"status":1,"code":%d,"amount":%q,"factorNumber":%q,"transId":123}`, tc.code, tc.amount, tc.factor)), nil
			})}}
			out, e := v.Verify(context.Background(), "payment", "token", 100000)
			if (e != nil) != tc.wantError || calls != tc.verify {
				t.Fatal(out, e, calls)
			}
			if !tc.wantError && (out.State != "paid" || out.Amount != 100000) {
				t.Fatal(out)
			}
		})
	}
}
func TestPaymentFailureDoesNotVerify(t *testing.T) {
	for _, code := range []int{3, 4} {
		t.Run(fmt.Sprint(code), func(t *testing.T) {
			v := Vandar{Client: &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
				if strings.HasSuffix(r.URL.Path, "/verify") {
					t.Fatal("verified failed or expired payment")
				}
				return reply(fmt.Sprintf(`{"status":1,"code":%d}`, code)), nil
			})}}
			out, err := v.Verify(context.Background(), "payment", "token", 100000)
			if err != nil || out.State != "failed" {
				t.Fatal(out, err)
			}
		})
	}
}

func TestUncertifiedTransactionStatusRemainsPending(t *testing.T) {
	for _, body := range []string{`{"status":0,"code":3}`, `{"status":1,"code":0}`, `{"status":1,"code":99}`} {
		v := Vandar{Client: &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
			if r.URL.Path != "/api/v4/transaction" {
				t.Fatal("verified without successful payment evidence")
			}
			return reply(body), nil
		})}}
		out, err := v.Verify(context.Background(), "payment", "token", 100000)
		if err != nil || out.State != "pending" {
			t.Fatal("uncertain obligation was closed", out, err)
		}
	}
}

func TestIdentityRequiresExplicitMatch(t *testing.T) {
	v := Vandar{Client: &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		if strings.HasSuffix(r.URL.Path, "/kyc") {
			return reply(`{"data":{"similarity_percentage":95}}`), nil
		}
		return reply(`{"data":{"result":"NOT_MATCH"}}`), nil
	})}}
	match, e := v.CheckIdentity(context.Background(), "k", Identity{})
	if e != nil || match {
		t.Fatal(match, e)
	}
}
func TestPayoutSplitAndBankReturn(t *testing.T) {
	out, e := settlementResult([]settlementRow{{Status: "DONE", Amount: "50000", Wage: "101"}, {Status: "RETURNED", Amount: "50000", Wage: "0"}}, "track")
	if e != nil || out.State != "partial" || out.Settled != 50000 || out.Returned != 50000 || out.Fee != 101 {
		t.Fatal(out, e)
	}
}
func TestRefundUsesOriginalPaymentAndStableCorrelation(t *testing.T) {
	v := Vandar{RefundAmountUnit: "rial", Business: "test", Client: &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		raw, _ := io.ReadAll(r.Body)
		if !strings.Contains(string(raw), `"payment_number":"refund-id"`) || !strings.Contains(string(raw), `"amount":100000`) || !strings.HasSuffix(r.URL.Path, "/transaction/original/refund") {
			t.Fatal(r.URL, string(raw))
		}
		return reply(`{"status":1,"data":{"results":[{"id":"external"}]}}`), nil
	})}}
	_, e := v.Refund(context.Background(), "refund-id", "original", 100000)
	if e != nil {
		t.Fatal(e)
	}
}

func TestCredentialRotationSurvivesNewProcess(t *testing.T) {
	s, _, _, _ := fixture(t)
	business := "credentials-" + fmt.Sprint(time.Now().UnixNano())
	calls := 0
	adapter := Vandar{Client: &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.URL.Path != "/v3/refreshtoken" {
			t.Fatal(r.URL.Path)
		}
		return reply(`{"access_token":"new-access","refresh_token":"new-refresh","expires_in":432000}`), nil
	})}}
	source := s.TokenSource(business, "seed-access", "seed-refresh", adapter)
	token, e := source(context.Background())
	if e != nil || token != "new-access" {
		t.Fatal(token, e)
	}
	again := s.TokenSource(business, "stale-seed", "stale-seed", adapter)
	token, e = again(context.Background())
	if e != nil || token != "new-access" || calls != 1 {
		t.Fatal(token, e, calls)
	}
	var raw []byte
	if e = s.DB.QueryRow(context.Background(), `SELECT protected_data FROM money_credentials WHERE business=$1`, business).Scan(&raw); e != nil {
		t.Fatal(e)
	}
	if strings.Contains(string(raw), "new-access") || strings.Contains(string(raw), "new-refresh") {
		t.Fatal("plaintext credentials")
	}
}

func TestRefundPreservesTypedGatewayFailures(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		code   string
		cause  error
	}{
		{"definite decline", http.StatusUnprocessableEntity, "not_enough_resource", ErrDeclined},
		{"permission decline", http.StatusForbidden, "permission_denied", ErrDeclined},
		{"unknown rejection", http.StatusUnprocessableEntity, "unknown", ErrUnavailable},
		{"rate limit", http.StatusTooManyRequests, "rate_limit", ErrUnavailable},
		{"outage", http.StatusBadGateway, "unavailable", ErrUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := Vandar{Business: "fixture", RefundAmountUnit: "rial", Client: &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
				response := reply(fmt.Sprintf(`{"code":%q,"message":"private vendor message"}`, tc.code))
				response.StatusCode = tc.status
				return response, nil
			})}}
			_, err := v.Refund(context.Background(), "refund-id", "original", 50000)
			var upstream *GatewayError
			if !errors.Is(err, tc.cause) || !errors.As(err, &upstream) || upstream.Status != tc.status || upstream.Code != tc.code {
				t.Fatalf("lost gateway classification: %v (%+v)", err, upstream)
			}
			if err.Error() != "money.gateway_error" {
				t.Fatal("unsafe vendor error", err)
			}
		})
	}
}

func TestCollectionPayerFeesAndMerchantProceeds(t *testing.T) {
	for _, tc := range []struct {
		name                       string
		gross, net, wage, shaparak scalar
		fee, surplus               int64
		bad                        bool
	}{
		{"payer fees", "116500", "100000", "16500", "0", 0, 0, false},
		{"production surcharge", "118500.00", "102000", "16500", "0", 0, 2000, false},
		{"merchant fees", "100000", "83500", "16500", "0", 16500, 0, false},
		{"short payment", "99990", "99990", "0", "0", 0, 0, true},
		{"unexplained higher amount", "100010", "100010", "0", "0", 0, 0, true},
		{"inconsistent proceeds", "118500", "110000", "16500", "0", 0, 0, true},
		{"fees exceed proceeds", "118500", "0", "120000", "0", 0, 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fee, surplus, err := collectionAmounts(tc.gross, tc.net, tc.wage, tc.shaparak, 100000)
			if (err != nil) != tc.bad || fee != tc.fee || surplus != tc.surplus {
				t.Fatal(fee, surplus, err)
			}
		})
	}
	for _, code := range []int{1, 2} {
		v := Vandar{Client: &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
			return reply(fmt.Sprintf(`{"status":1,"code":%d,"amount":"118500.00","realAmount":102000,"wage":"16500","shaparakWage":0,"factorNumber":"payment","transId":123}`, code)), nil
		})}}
		got, err := v.Verify(context.Background(), "payment", "token", 100000)
		if err != nil || got.State != "paid" || got.Amount != 100000 || got.Surplus != 2000 || got.Fee != 0 {
			t.Fatal(got, err)
		}
	}
}
