package money

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"strconv"
	"strings"
	"time"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/postgres"
)

// Refunds may expire locally until authorization for the external submission.
const refundLifetimeSeconds = 24 * 60 * 60
const refundExpiredCode = "refund.expired"

func NationalCode(s string) bool {
	if len(s) != 10 {
		return false
	}
	same := true
	sum := 0
	for i, c := range s {
		if c < '0' || c > '9' {
			return false
		}
		if byte(c) != s[0] {
			same = false
		}
		if i < 9 {
			sum += int(c-'0') * (10 - i)
		}
	}
	if same {
		return false
	}
	r := sum % 11
	if r >= 2 {
		r = 11 - r
	}
	return r == int(s[9]-'0')
}
func IBAN(s string) bool {
	if len(s) != 26 || !strings.HasPrefix(s, "IR") {
		return false
	}
	digits := s[4:] + "1827" + s[2:4]
	r := 0
	for _, c := range digits {
		if c < '0' || c > '9' {
			return false
		}
		r = (r*10 + int(c-'0')) % 97
	}
	return r == 1
}

func (s *Store) SubmitKYC(ctx context.Context, actor int64, key string, in Identity) (postgres.Result, error) {
	in.FirstName = strings.TrimSpace(in.FirstName)
	in.LastName = strings.TrimSpace(in.LastName)
	in.NationalCode = identity.Digits(strings.TrimSpace(in.NationalCode))
	in.IBAN = strings.ToUpper(strings.ReplaceAll(identity.Digits(in.IBAN), " ", ""))
	in.Birthday = identity.Digits(in.Birthday)
	if !s.KYCEnabled {
		return postgres.Result{}, ErrUnavailable
	}
	if in.FirstName == "" || in.LastName == "" || len([]rune(in.FirstName)) > 100 || len([]rune(in.LastName)) > 100 || !NationalCode(in.NationalCode) || !IBAN(in.IBAN) || !ValidBirthday(in.Birthday, time.Now()) {
		return postgres.Result{}, ErrInvalid
	}
	// Always source the mobile from the authenticated provider identity.
	if s.ProviderPhone != nil {
		phone, e := s.ProviderPhone(ctx, actor)
		if e != nil {
			return postgres.Result{}, e
		}
		in.Mobile = phone
	}
	protected, e := s.seal(in)
	if e != nil {
		return postgres.Result{}, e
	}
	return s.Command(ctx, "provider", actor, key, "kyc.submit", in, func(tx pgx.Tx) (any, error) {
		if e := LockWallet(ctx, tx, "provider", actor); e != nil {
			return nil, e
		}
		var count int
		if e := tx.QueryRow(ctx, `SELECT count(*) FROM command_results WHERE realm='provider' AND actor_id=$1 AND operation='kyc.submit' AND created_at>clock_timestamp()-interval '1 day'`, fmt.Sprint(actor)).Scan(&count); e != nil {
			return nil, e
		}
		// Execute has inserted this in-flight command; allow five daily submissions.
		if count > 5 {
			return nil, ErrConflict
		}
		var recent bool
		if e := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM money_kyc WHERE provider_id=$1 AND updated_at>clock_timestamp()-interval '1 minute')`, actor).Scan(&recent); e != nil {
			return nil, e
		}
		if recent {
			return nil, ErrConflict
		}
		_, e := tx.Exec(ctx, `INSERT INTO money_kyc(provider_id,protected_data,iban_last4) VALUES($1,$2,$3) ON CONFLICT(provider_id) DO UPDATE SET protected_data=EXCLUDED.protected_data,iban_last4=EXCLUDED.iban_last4,state='pending',checks='{}',attempts=0,next_attempt_at=clock_timestamp(),error_code='',version=money_kyc.version+1,updated_at=clock_timestamp()`, actor, protected, in.IBAN[len(in.IBAN)-4:])
		return KYCStatus{State: "pending", Last4: in.IBAN[len(in.IBAN)-4:]}, e
	})
}
func (s *Store) Withdraw(ctx context.Context, actor int64, key, amount string) (postgres.Result, error) {
	n, e := Amount(amount)
	if e != nil || n < 50000 {
		return postgres.Result{}, ErrInvalid
	}
	if !s.PayoutsEnabled {
		return postgres.Result{}, ErrUnavailable
	}
	return s.Command(ctx, "provider", actor, key, "wallet.withdraw", map[string]string{"amount_rial": amount}, func(tx pgx.Tx) (any, error) {
		if e := LockWallet(ctx, tx, "provider", actor); e != nil {
			return nil, e
		}
		var protected []byte
		var state string
		if e := tx.QueryRow(ctx, `SELECT protected_data,state FROM money_kyc WHERE provider_id=$1 FOR UPDATE`, actor).Scan(&protected, &state); e != nil || state != "verified" {
			return nil, ErrKYC
		}
		available, e := balance(ctx, tx, Account("provider", actor))
		if e != nil {
			return nil, e
		}
		if available < n {
			return nil, ErrFunds
		}
		id := identity.NewID("out")
		if e = Transfer(ctx, tx, "reserve:"+id, Account("provider", actor), "outgoing:"+id, n, "payout.reserved", id); e != nil {
			return nil, e
		}
		var at time.Time
		e = tx.QueryRow(ctx, `INSERT INTO money_outgoing(id,realm,actor_id,kind,amount,protected_destination) VALUES($1,'provider',$2,'payout',$3,$4) RETURNING created_at`, id, actor, n, protected).Scan(&at)
		return Outgoing{ID: id, Kind: "payout", Amount: amount, State: "created", CreatedAt: at}, e
	})
}
func (s *Store) Refund(ctx context.Context, customer int64, key, amount string) (postgres.Result, error) {
	return s.RefundWallet(ctx, "customer", customer, key, amount)
}
func (s *Store) RefundWallet(ctx context.Context, realm string, customer int64, key, amount string) (postgres.Result, error) {
	n, e := Amount(amount)
	if realm != "customer" && realm != "provider" {
		return postgres.Result{}, ErrInvalid
	}
	if e != nil || n <= 0 {
		return postgres.Result{}, ErrInvalid
	}
	if !s.RefundsEnabled {
		return postgres.Result{}, ErrUnavailable
	}
	return s.Command(ctx, realm, customer, key, "wallet.refund", map[string]string{"amount_rial": amount}, func(tx pgx.Tx) (any, error) {
		if e := LockWallet(ctx, tx, realm, customer); e != nil {
			return nil, e
		}
		available, e := balance(ctx, tx, SpendingAccount(realm, customer))
		if e != nil {
			return nil, e
		}
		if available < n {
			return nil, ErrFunds
		}
		rows, e := tx.Query(ctx, `SELECT payment_id,available FROM money_lots WHERE (($2='customer' AND customer_id=$1) OR ($2='provider' AND provider_id=$1)) AND available>0 ORDER BY created_at,payment_id FOR UPDATE`, customer, realm)
		if e != nil {
			return nil, e
		}
		type lot struct {
			id string
			n  int64
		}
		lots := []lot{}
		for rows.Next() {
			var l lot
			if e = rows.Scan(&l.id, &l.n); e != nil {
				rows.Close()
				return nil, e
			}
			lots = append(lots, l)
		}
		rows.Close()
		if e = rows.Err(); e != nil {
			return nil, e
		}
		out := []Outgoing{}
		remaining := n
		for _, l := range lots {
			take := min(l.n, remaining)
			if take == 0 {
				break
			}
			id := identity.NewID("out")
			if _, e = tx.Exec(ctx, `UPDATE money_lots SET available=available-$2 WHERE payment_id=$1`, l.id, take); e != nil {
				return nil, e
			}
			if e = Transfer(ctx, tx, "reserve:"+id, SpendingAccount(realm, customer), "outgoing:"+id, take, "refund.reserved", id); e != nil {
				return nil, e
			}
			var at time.Time
			if e = tx.QueryRow(ctx, `INSERT INTO money_outgoing(id,realm,actor_id,kind,payment_id,amount) VALUES($1,$5,$2,'refund',$3,$4) RETURNING created_at`, id, customer, l.id, take, realm).Scan(&at); e != nil {
				return nil, e
			}
			out = append(out, Outgoing{ID: id, Kind: "refund", Amount: strconv.FormatInt(take, 10), State: "created", CreatedAt: at})
			remaining -= take
		}
		if remaining != 0 {
			return nil, ErrFunds
		}
		return map[string]any{"items": out}, nil
	})
}
func (s *Store) processKYC(ctx context.Context, actor int64) error {
	var raw []byte
	var version int64
	var state string
	if e := s.DB.QueryRow(ctx, `SELECT protected_data,version,state FROM money_kyc WHERE provider_id=$1`, actor).Scan(&raw, &version, &state); e != nil {
		return e
	}
	if state != "pending" {
		return nil
	}
	var in Identity
	if e := s.open(raw, &in); e != nil {
		return e
	}
	match := true
	var e error
	if staged, ok := s.Gateway.(interface {
		CheckIdentityStage(context.Context, string, string, Identity) (bool, error)
	}); ok {
		var rawChecks []byte
		if e = s.DB.QueryRow(ctx, `SELECT checks FROM money_kyc WHERE provider_id=$1 AND version=$2`, actor, version).Scan(&rawChecks); e != nil {
			return e
		}
		checks := map[string]string{}
		if e = json.Unmarshal(rawChecks, &checks); e != nil {
			return e
		}
		for _, check := range []string{"identity", "iban", "mobile"} {
			if checks[check] == "matched" {
				continue
			}
			if checks[check] == "mismatch" {
				match = false
				break
			}
			if checks[check] == "requesting" {
				_, e = s.DB.Exec(ctx, `UPDATE money_kyc SET state='review',error_code='identity.unknown',updated_at=clock_timestamp() WHERE provider_id=$1 AND version=$2`, actor, version)
				return e
			}
			tag, err := s.DB.Exec(ctx, `UPDATE money_kyc SET checks=checks||jsonb_build_object($3::text,'requesting') WHERE provider_id=$1 AND version=$2 AND state='pending'`, actor, version, check)
			if err != nil {
				return err
			}
			if tag.RowsAffected() != 1 {
				return nil
			}
			match, e = staged.CheckIdentityStage(ctx, fmt.Sprintf("kyc%dv%d", actor, version), check, in)
			if errors.Is(e, ErrIdentityMismatch) {
				match, e = false, nil
			}
			if e != nil {
				var upstream *GatewayError
				if errors.Is(e, errGatewayNotSent) ||
					(errors.As(e, &upstream) && (upstream.Status == 502 || upstream.Status == 429)) {
					// Cancellation of the vendor request must not prevent recording a known safe retry.
					save, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
					_, saveErr := s.DB.Exec(save, `UPDATE money_kyc SET checks=checks-$3::text WHERE provider_id=$1 AND version=$2 AND state='pending'`, actor, version, check)
					cancel()
					return errors.Join(e, saveErr)
				}
				code := "identity.unknown"
				if upstream != nil && (upstream.Status == 401 || upstream.Status == 403) {
					code = "identity.gateway_attention"
				}
				save, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
				_, saveErr := s.DB.Exec(save, `UPDATE money_kyc SET state='review',error_code=$3,updated_at=clock_timestamp() WHERE provider_id=$1 AND version=$2 AND state='pending'`, actor, version, code)
				cancel()
				return errors.Join(e, saveErr)
			}
			status := "matched"
			if !match {
				status = "mismatch"
			}
			if _, e = s.DB.Exec(ctx, `UPDATE money_kyc SET checks=checks||jsonb_build_object($3::text,$4::text) WHERE provider_id=$1 AND version=$2`, actor, version, check, status); e != nil {
				return e
			}
			if !match {
				break
			}
		}
	} else {
		match, e = s.Gateway.CheckIdentity(ctx, fmt.Sprintf("kyc%dv%d", actor, version), in)
		if e != nil {
			return e
		}
	}
	state = "rejected"
	code := "identity_mismatch"
	if match {
		state = "verified"
		code = ""
	}
	_, e = s.DB.Exec(ctx, `UPDATE money_kyc SET state=$3,error_code=$4,updated_at=clock_timestamp() WHERE provider_id=$1 AND version=$2`, actor, version, state, code)
	return e
}
func (s *Store) processOutgoing(ctx context.Context, id string) error {
	var kind, realm, state, payment string
	var actor, n int64
	var raw []byte
	var queuedRefundExpired bool
	e := s.DB.QueryRow(ctx, `SELECT kind,realm,state,actor_id,amount,COALESCE(payment_id,''),protected_destination,
      kind='refund' AND state='created' AND created_at<=clock_timestamp()-make_interval(secs=>$2::int)
      FROM money_outgoing WHERE id=$1`, id, refundLifetimeSeconds).Scan(&kind, &realm, &state, &actor, &n, &payment, &raw, &queuedRefundExpired)
	if e != nil {
		return e
	}
	if state == "settled" || state == "partial" || state == "failed" || state == "review" {
		return nil
	}
	var result ExternalResult
	if state == "created" {
		if queuedRefundExpired {
			return s.expireQueuedRefund(ctx, realm, actor, id)
		}
		// Validate local data before the durable unknown-outcome boundary. Once
		// authorization commits, recovery only inquires using this original ID.
		var in Identity
		var ref string
		if kind == "payout" {
			if e = s.open(raw, &in); e != nil {
				return e
			}
		} else {
			if e = s.DB.QueryRow(ctx, `SELECT external_id FROM money_payments WHERE id=$1 AND state='paid'`, payment).Scan(&ref); e != nil {
				return e
			}
		}
		if e = s.authorizeOutgoing(ctx, id); e != nil {
			if errors.Is(e, errQueuedRefundExpired) {
				return s.expireQueuedRefund(ctx, realm, actor, id)
			}
			return e
		}
		if kind == "payout" {
			result, e = s.Gateway.Payout(ctx, id, n, in)
		} else {
			result, e = s.Gateway.Refund(ctx, id, ref, n)
		}
	} else {
		inquiry := id
		if kind == "refund" {
			inquiry = "refund:" + id
		}
		if v, ok := s.Gateway.(Vandar); ok && kind == "refund" {
			result, e = s.scanRefund(ctx, v, id, n)
		} else {
			result, e = s.Gateway.Inquiry(ctx, inquiry)
		}
	}
	if errors.Is(e, ErrDeclined) && state == "created" {
		result = ExternalResult{State: "failed", Returned: n}
		e = nil
	}
	if e != nil {
		return e
	}
	if kind == "payout" && len(result.Destinations) > 0 {
		var destination Identity
		if err := s.open(raw, &destination); err != nil {
			return err
		}
		for _, iban := range result.Destinations {
			if iban != destination.IBAN {
				return ErrConflict
			}
		}
	}
	if result.State != "settled" && result.State != "failed" && result.State != "partial" {
		_, e = s.DB.Exec(ctx, `UPDATE money_outgoing SET state='pending',external_id=COALESCE(NULLIF($2,''),external_id),updated_at=clock_timestamp() WHERE id=$1`, id, result.Reference)
		return e
	}
	return postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		if e := LockWallet(ctx, tx, realm, actor); e != nil {
			return e
		}
		var current string
		if e := tx.QueryRow(ctx, `SELECT state FROM money_outgoing WHERE id=$1 FOR UPDATE`, id).Scan(&current); e != nil {
			return e
		}
		if current == "settled" || current == "partial" || current == "failed" {
			return nil
		}
		if result.Settled < 0 || result.Returned < 0 || result.Fee < 0 || result.Settled > n || result.Returned != n-result.Settled {
			return ErrConflict
		}
		if result.Returned > 0 && kind == "refund" {
			if _, e := tx.Exec(ctx, `UPDATE money_lots SET available=available+$2 WHERE payment_id=$1`, payment, result.Returned); e != nil {
				return e
			}
		}
		if e := Transfer(ctx, tx, "settle:"+id, "outgoing:"+id, "system:clearing", result.Settled, kind+".settled", id); e != nil {
			return e
		}
		destination := Account(realm, actor)
		if kind == "refund" {
			destination = SpendingAccount(realm, actor)
		}
		if e := Transfer(ctx, tx, "release:"+id, "outgoing:"+id, destination, result.Returned, kind+".released", id); e != nil {
			return e
		}
		if result.Fee > 0 {
			if e := Transfer(ctx, tx, "fee:"+id, "system:expenses", "system:clearing", result.Fee, kind+".fee", id); e != nil {
				return e
			}
		}
		_, e := tx.Exec(ctx, `UPDATE money_outgoing SET state=$2,settled_rial=$3,returned_rial=$4,updated_at=clock_timestamp(),error_code='' WHERE id=$1`, id, result.State, result.Settled, result.Returned)
		return e
	})
}

// Freshness is tied to original OTP login, never extended by token refresh.
func (s *Store) Fresh(ctx context.Context, session string) error {
	var ok bool
	e := s.DB.QueryRow(ctx, `SELECT created_at>clock_timestamp()-interval '10 minutes' AND revoked_at IS NULL FROM auth_sessions WHERE id=$1`, session).Scan(&ok)
	if e != nil || !ok {
		return ErrFresh
	}
	return nil
}

// CancelOutgoing only releases a locally queued request. The same row lock
// decides the race with authorization; submitted/unknown transfers stay held.
func (s *Store) CancelOutgoing(ctx context.Context, realm string, actor int64, key, id string) (postgres.Result, error) {
	return s.Command(ctx, realm, actor, key, "outgoing.cancel:"+id, map[string]string{"id": id}, func(tx pgx.Tx) (any, error) {
		released, err := releaseQueuedOutgoing(ctx, tx, realm, actor, id, "cancelled.locally")
		if err != nil {
			return nil, err
		}
		if !released {
			return nil, ErrConflict
		}
		return map[string]string{"id": id, "state": "failed"}, nil
	})
}

func (s *Store) expireQueuedRefund(ctx context.Context, realm string, actor int64, id string) error {
	return postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		_, err := releaseQueuedOutgoing(ctx, tx, realm, actor, id, refundExpiredCode)
		return err
	})
}

func releaseQueuedOutgoing(ctx context.Context, tx pgx.Tx, realm string, actor int64, id, reason string) (bool, error) {
	if err := LockWallet(ctx, tx, realm, actor); err != nil {
		return false, err
	}
	var state, kind, payment string
	var amount int64
	var pastDeadline bool
	err := tx.QueryRow(ctx, `SELECT state,kind,COALESCE(payment_id,''),amount,
      created_at<=clock_timestamp()-make_interval(secs=>$4::int)
      FROM money_outgoing WHERE id=$1 AND realm=$2 AND actor_id=$3 FOR UPDATE`, id, realm, actor, refundLifetimeSeconds).
		Scan(&state, &kind, &payment, &amount, &pastDeadline)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, ErrMissing
	}
	if err != nil {
		return false, err
	}
	if state != "created" || (reason == refundExpiredCode && (kind != "refund" || !pastDeadline)) {
		return false, nil
	}
	destination := Account(realm, actor)
	if kind == "refund" {
		destination = SpendingAccount(realm, actor)
		if _, err = tx.Exec(ctx, `UPDATE money_lots SET available=available+$2 WHERE payment_id=$1`, payment, amount); err != nil {
			return false, err
		}
	}
	if err = Transfer(ctx, tx, "release:"+id, "outgoing:"+id, destination, amount, kind+".released", id); err != nil {
		return false, err
	}
	_, err = tx.Exec(ctx, `UPDATE money_outgoing SET state='failed',returned_rial=amount,error_code=$2,updated_at=clock_timestamp() WHERE id=$1`, id, reason)
	return err == nil, err
}
