package money

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

var ErrDeclined = errors.New("money.declined")
var ErrUnavailable = errors.New("money.unavailable")
var ErrInvalid = errors.New("money.invalid")
var ErrFunds = errors.New("money.insufficient")
var ErrMissing = errors.New("money.not_found")
var ErrConflict = errors.New("money.conflict")
var ErrKYC = errors.New("money.kyc_required")
var ErrFresh = errors.New("money.fresh_auth_required")

type Identity struct {
	Mobile       string `json:"mobile,omitempty"`
	FirstName    string `json:"first_name"`
	LastName     string `json:"last_name"`
	NationalCode string `json:"national_code"`
	Birthday     string `json:"birthday"`
	IBAN         string `json:"iban"`
}
type Capture struct {
	Surplus   int64
	Fee       int64
	State     string
	Reference string
	Amount    int64
}
type ExternalResult struct {
	Destinations           []string
	Settled, Returned, Fee int64
	State                  string
	Reference              string
}
type Gateway interface {
	Request(context.Context, string, int64, string) (string, error)
	Verify(context.Context, string, string, int64) (Capture, error)
	CheckIdentity(context.Context, string, Identity) (bool, error)
	Payout(context.Context, string, int64, Identity) (ExternalResult, error)
	Refund(context.Context, string, string, int64) (ExternalResult, error)
	Inquiry(context.Context, string) (ExternalResult, error)
}

// Vandar is server-only. Errors returned to the app are deliberately generic.
type Vandar struct {
	TokenSource                   func(context.Context) (string, error)
	Wait                          func(context.Context, string) error
	APIKey, AccessToken, Business string
	MinimumAmount                 int64
	RefundAmountUnit              string
	Client                        *http.Client
}

func (v Vandar) call(ctx context.Context, method, endpoint string, body any, out any) error {
	if v.Wait != nil {
		if e := v.Wait(ctx, method); e != nil {
			return errors.Join(errGatewayNotSent, e)
		}
	}
	raw, e := json.Marshal(body)
	if e != nil {
		return e
	}
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(raw)
	}
	req, e := http.NewRequestWithContext(ctx, method, endpoint, reader)
	if e != nil {
		return ErrUnavailable
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	if strings.HasPrefix(endpoint, "https://api.vandar.io/") {
		token := v.AccessToken
		if v.TokenSource != nil {
			token, e = v.TokenSource(ctx)
			if e != nil {
				return errors.Join(errGatewayNotSent, ErrUnavailable)
			}
		}
		req.Header.Set("Authorization", "Bearer "+token)
	}
	client := v.Client
	if client == nil {
		client = &http.Client{Timeout: 12 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	}
	res, e := client.Do(req)
	if e != nil {
		return ErrUnavailable
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		var failure struct {
			Code string `json:"code"`
		}
		_ = json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&failure)
		if declinedCode(failure.Code) {
			return &GatewayError{Status: res.StatusCode, Code: failure.Code, Cause: ErrDeclined}
		}
		cause := ErrUnavailable
		if res.StatusCode == 400 && failure.Code == "UNMATCHED" {
			cause = ErrIdentityMismatch
		}
		return &GatewayError{Status: res.StatusCode, Code: failure.Code, Cause: cause}
	}
	if json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(out) != nil {
		return ErrUnavailable
	}
	return nil
}
func (v Vandar) business() string {
	return "https://api.vandar.io/v3/business/" + url.PathEscape(v.Business)
}
func (v Vandar) Request(ctx context.Context, id string, amount int64, callback string) (string, error) {
	if amount < v.MinimumPaymentRial() || amount > MaxAmount || amount%10 != 0 {
		return "", ErrInvalid
	}
	var out struct {
		Status int    `json:"status"`
		Token  string `json:"token"`
	}
	e := v.call(ctx, "POST", "https://ipg.vandar.io/api/v4/send", map[string]any{"api_key": v.APIKey, "amount": amount, "callback_url": callback, "factorNumber": id, "description": "پرداخت وقتی"}, &out)
	if e != nil || out.Status != 1 || len(out.Token) < 8 || len(out.Token) > 512 {
		return "", ErrUnavailable
	}
	return out.Token, nil
}

// Flexible scalar decoding is limited to the vendor boundary; app money is int64.
type scalar string

func (s *scalar) UnmarshalJSON(b []byte) error {
	if len(b) > 0 && b[0] == '"' {
		var v string
		if e := json.Unmarshal(b, &v); e != nil {
			return e
		}
		*s = scalar(v)
		return nil
	}
	*s = scalar(string(b))
	return nil
}
func exactRial(value scalar) (int64, error) {
	text := string(value)
	parts := strings.Split(text, ".")
	if len(parts) > 2 || len(parts[0]) == 0 {
		return 0, ErrConflict
	}
	for _, c := range parts[0] {
		if c < '0' || c > '9' {
			return 0, ErrConflict
		}
	}
	if len(parts) == 2 && (parts[1] == "" || strings.Trim(parts[1], "0") != "") {
		return 0, ErrConflict
	}
	n, e := strconv.ParseInt(parts[0], 10, 64)
	if e != nil || n < 0 {
		return 0, ErrConflict
	}
	return n, nil
}
func (v Vandar) Verify(ctx context.Context, id, token string, expected int64) (Capture, error) {
	type response struct {
		Status     int    `json:"status"`
		Code       int    `json:"code"`
		Amount     scalar `json:"amount"`
		RealAmount scalar `json:"realAmount"`
		Wage       scalar `json:"wage"`
		Shaparak   scalar `json:"shaparakWage"`
		TransID    scalar `json:"transId"`
		Factor     scalar `json:"factorNumber"`
	}
	var info response
	body := map[string]string{"api_key": v.APIKey, "token": token}
	if e := v.call(ctx, "POST", "https://ipg.vandar.io/api/v4/transaction", body, &info); e != nil {
		return Capture{}, e
	}
	if info.Status == 1 && (info.Code == 3 || info.Code == 4) {
		return Capture{State: "failed"}, nil
	}
	if info.Status != 1 || (info.Code != 1 && info.Code != 2) {
		return Capture{State: "pending"}, nil
	}
	_, _, e := collectionAmounts(info.Amount, info.RealAmount, info.Wage, info.Shaparak, expected)
	if e != nil || string(info.Factor) != id || string(info.TransID) == "" {
		return Capture{}, ErrConflict
	}
	// Inquiry code 2 recovers a crash after the one-shot verify succeeded remotely.
	if info.Code == 1 {
		var verified response
		if e = v.call(ctx, "POST", "https://ipg.vandar.io/api/v4/verify", body, &verified); e != nil {
			return Capture{}, e
		}
		if verified.Status != 1 {
			return Capture{State: "pending"}, nil
		}
		_, _, e := collectionAmounts(verified.Amount, verified.RealAmount, verified.Wage, verified.Shaparak, expected)
		if e != nil || verified.TransID != info.TransID || string(verified.Factor) != id {
			return Capture{}, ErrConflict
		}
		info = verified
	}
	fee, surplus, e := collectionAmounts(info.Amount, info.RealAmount, info.Wage, info.Shaparak, expected)
	if e != nil {
		return Capture{}, e
	}
	return Capture{State: "paid", Amount: expected, Reference: string(info.TransID), Fee: fee, Surplus: surplus}, nil
}

// Vandar may add payer-funded fees to amount. Bind the response to the stored
// token/invoice/reference separately; require enough verified proceeds for the
// invoice rather than mistaking the payer's surcharge for an invoice mismatch.
// Any excess merchant proceeds go to suspense, never silently to customer funds
// or revenue. Only merchant-funded fees are a platform expense.
func collectionAmounts(grossValue, netValue, wageValue, shaparakValue scalar, expected int64) (fee, surplus int64, err error) {
	gross, err := exactRial(grossValue)
	if err != nil || expected <= 0 || gross < expected || gross > MaxAmount {
		return 0, 0, ErrConflict
	}
	totalFee := int64(0)
	for _, value := range []scalar{wageValue, shaparakValue} {
		if value == "" {
			continue
		}
		n, e := exactRial(value)
		if e != nil || n > gross-totalFee {
			return 0, 0, ErrConflict
		}
		totalFee += n
	}
	net := gross - totalFee
	if netValue != "" {
		n, e := exactRial(netValue)
		if e != nil || n != net {
			return 0, 0, ErrConflict
		}
	}
	if gross != expected && (totalFee == 0 || net < expected) {
		return 0, 0, ErrConflict
	}
	if net < expected {
		return expected - net, 0, nil
	}
	return 0, net - expected, nil
}

func (v Vandar) CheckIdentity(ctx context.Context, id string, in Identity) (bool, error) {
	for _, check := range []string{"identity", "iban", "mobile"} {
		if check == "mobile" && in.Mobile == "" {
			continue
		}
		ok, e := v.CheckIdentityStage(ctx, id, check, in)
		if e != nil || !ok {
			return ok, e
		}
	}
	return true, nil
}
func (v Vandar) CheckIdentityStage(ctx context.Context, id, check string, in Identity) (bool, error) {
	switch check {
	case "identity":
		var out struct {
			Data struct {
				Similarity *int `json:"similarity_percentage"`
			} `json:"data"`
		}
		e := v.call(ctx, "POST", v.business()+"/customers/inquiry/kyc", map[string]string{"first_name": in.FirstName, "last_name": in.LastName, "national_code": in.NationalCode, "birthday": strings.ReplaceAll(in.Birthday, "/", ""), "track_id": id + "k"}, &out)
		if e != nil {
			return false, e
		}
		if out.Data.Similarity == nil || *out.Data.Similarity < 0 || *out.Data.Similarity > 100 {
			return false, ErrUnavailable
		}
		return *out.Data.Similarity > 80, nil
	case "iban":
		var out struct {
			Data struct {
				Result string `json:"result"`
			} `json:"data"`
		}
		e := v.call(ctx, "POST", v.business()+"/customers/inquiry/match-national-code-iban", map[string]string{"national_code": in.NationalCode, "iban": in.IBAN, "track_id": id + "b"}, &out)
		if e != nil {
			return false, e
		}
		if out.Data.Result != "MATCH" && out.Data.Result != "NOT_MATCH" {
			return false, ErrUnavailable
		}
		return out.Data.Result == "MATCH", nil
	case "mobile":
		if in.Mobile == "" {
			return false, ErrInvalid
		}
		mobile := in.Mobile
		if strings.HasPrefix(mobile, "+98") {
			mobile = "0" + strings.TrimPrefix(mobile, "+98")
		}
		var out struct {
			Data struct {
				Status string `json:"status"`
			} `json:"data"`
		}
		e := v.call(ctx, "POST", v.business()+"/customers/inquiry/shahkar", map[string]string{"national_code": in.NationalCode, "mobile": mobile, "track_id": id + "m"}, &out)
		if errors.Is(e, ErrIdentityMismatch) {
			return false, nil
		}
		if e != nil {
			return false, e
		}
		if out.Data.Status != "MATCHED" {
			return false, ErrUnavailable
		}
		return true, nil
	}
	return false, ErrInvalid
}
func (v Vandar) Payout(ctx context.Context, id string, amount int64, in Identity) (ExternalResult, error) {
	if amount < 50000 || amount > MaxAmount || amount%10 != 0 {
		return ExternalResult{}, ErrInvalid
	}
	var out struct {
		Status int    `json:"status"`
		Code   string `json:"code"`
	}
	e := v.call(ctx, "POST", v.business()+"/settlement/store", map[string]any{"amount": amount / 10, "iban": in.IBAN, "track_id": id, "is_instant": false, "source": "WALLET", "reason_code": "19", "description": "تسویه درآمد خدمات", "receiver_information": map[string]string{"national_code": in.NationalCode, "birth_date": in.Birthday}}, &out)
	if e != nil {
		return ExternalResult{}, e
	}
	if out.Status != 1 {
		if declinedCode(out.Code) {
			return ExternalResult{}, ErrDeclined
		}
		return ExternalResult{}, ErrUnavailable
	}
	return ExternalResult{State: "pending", Reference: id}, nil
}
func (v Vandar) Refund(ctx context.Context, id, ref string, amount int64) (ExternalResult, error) {
	if amount <= 0 || amount > MaxAmount || amount%10 != 0 || ref == "" {
		return ExternalResult{}, ErrInvalid
	}
	if v.RefundAmountUnit == "toman" {
		amount /= 10
	} else if v.RefundAmountUnit != "rial" {
		return ExternalResult{}, ErrUnavailable
	}
	var out struct {
		Status int `json:"status"`
		Data   struct {
			Results []struct {
				ID string `json:"id"`
			} `json:"results"`
		} `json:"data"`
	}
	e := v.call(ctx, "POST", v.business()+"/transaction/"+url.PathEscape(ref)+"/refund", map[string]any{"amount": amount, "payment_number": id, "description": "بازگشت اعتبار استفاده‌نشده"}, &out)
	if e != nil {
		// Definite declines release the reservation; unknown outcomes must keep
		// their original identity and remain reserved for reconciliation.
		return ExternalResult{}, e
	}
	if out.Status != 1 || len(out.Data.Results) == 0 {
		return ExternalResult{}, ErrUnavailable
	}
	return ExternalResult{State: "pending", Reference: out.Data.Results[0].ID}, nil
}

type settlementRow struct {
	ID            scalar `json:"transaction_id"`
	IBAN          string `json:"iban"`
	Status        string `json:"status"`
	Amount        scalar `json:"amount"`
	Wage          scalar `json:"wage"`
	PaymentNumber scalar `json:"payment_number"`
	Type          string `json:"type"`
}

func settlementResult(rows []settlementRow, id string) (ExternalResult, error) {
	result := ExternalResult{State: "pending", Reference: id}
	terminal := 0
	seen := map[scalar]bool{}
	if len(rows) == 0 {
		return result, ErrUnavailable
	}
	for _, row := range rows {
		if row.IBAN != "" {
			result.Destinations = append(result.Destinations, row.IBAN)
		}
		if row.ID != "" {
			if seen[row.ID] {
				return result, ErrConflict
			}
			seen[row.ID] = true
		}
		amount, e := exactRial(row.Amount)
		if e != nil {
			return result, e
		}
		if amount <= 0 || amount > MaxAmount || result.Settled > MaxAmount-amount || result.Returned > MaxAmount-amount {
			return result, ErrConflict
		}
		switch row.Status {
		case "DONE":
			terminal++
			result.Settled += amount
		case "CANCELED", "RETURNED":
			terminal++
			result.Returned += amount
		}
		if row.Wage != "" {
			fee, e := exactRial(row.Wage)
			if e != nil {
				return result, e
			}
			if result.Fee > math.MaxInt64-fee {
				return result, ErrConflict
			}
			result.Fee += fee
		}
	}
	if terminal == len(rows) {
		result.State = "settled"
		if result.Settled == 0 {
			result.State = "failed"
		} else if result.Returned > 0 {
			result.State = "partial"
		}
	}
	return result, nil
}
func (v Vandar) Inquiry(ctx context.Context, id string) (ExternalResult, error) {
	base := "https://api.vandar.io/v4/business/" + url.PathEscape(v.Business) + "/settlement"
	if strings.HasPrefix(id, "refund:") {
		id = strings.TrimPrefix(id, "refund:")
		matches := []settlementRow{}
		for page := 1; page <= 100; page++ {
			var out struct {
				Data struct {
					HasMore     scalar          `json:"has_more"`
					Settlements []settlementRow `json:"settlements"`
				} `json:"data"`
			}
			if e := v.call(ctx, "GET", base+"?per_page=100&page="+strconv.Itoa(page)+"&order=desc", nil, &out); e != nil {
				return ExternalResult{}, e
			}
			for _, row := range out.Data.Settlements {
				if string(row.PaymentNumber) == id && row.Type == "refund" {
					if row.ID == "" || row.ID == "null" {
						return ExternalResult{}, ErrConflict
					}
					matches = append(matches, row)
				}
			}
			if out.Data.HasMore == "false" || out.Data.HasMore == "0" || len(out.Data.Settlements) == 0 {
				return settlementResult(matches, id)
			}
		}
		return ExternalResult{}, ErrUnavailable
	}
	var out struct {
		Data struct {
			Track       string          `json:"track_id"`
			Settlements []settlementRow `json:"settlements"`
		} `json:"data"`
	}
	if e := v.call(ctx, "GET", base+"/"+url.PathEscape(id), nil, &out); e != nil {
		return ExternalResult{}, e
	}
	if out.Data.Track != id {
		return ExternalResult{}, ErrConflict
	}
	for _, row := range out.Data.Settlements {
		if row.ID == "" || row.ID == "null" || row.IBAN == "" {
			return ExternalResult{}, ErrConflict
		}
	}
	return settlementResult(out.Data.Settlements, id)
}

func declinedCode(code string) bool {
	switch code {
	case "not_enough_resource", "iban_in_black_list", "reached_iban_daily_limit", "business_inactive", "permission_denied":
		return true
	}
	return false
}

func (v Vandar) MinimumPaymentRial() int64 {
	if v.MinimumAmount >= 1000 {
		return v.MinimumAmount
	}
	return 1000
}
