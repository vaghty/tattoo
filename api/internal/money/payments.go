package money

import (
	"context"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"net/url"
	"strconv"
	"time"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/offers"
	"vaghty.com/barbers/internal/postgres"
	"vaghty.com/barbers/internal/publicsite"
)

type PurchaseInput struct {
	Amount   string `json:"amount_rial"`
	Quantity int64  `json:"quantity"`
}
type FundInput struct {
	Wallet     string `json:"wallet_rial"`
	Topup      string `json:"topup_rial"`
	Settlement bool   `json:"settlement"`
}
type Funding struct {
	BookingID string `json:"booking_id"`
	State     string `json:"state"`
	PaymentID string `json:"payment_id"`
}

func (s *Store) createPayment(ctx context.Context, tx pgx.Tx, realm string, actor int64, purpose, booking string, amount, quantity int64) (Payment, error) {
	var p Payment
	if !supportedPaymentPurpose(purpose) {
		return p, ErrInvalid
	}
	if s.subscriptionOnly && (purpose != "subscription" || realm != "provider" || booking != "" || quantity != 0) {
		return p, ErrUnavailable
	}
	if !s.PaymentsEnabled || s.Gateway == nil {
		return p, ErrUnavailable
	}
	if amount < s.MinimumPaymentRial() || amount > MaxAmount || amount%10 != 0 {
		return p, ErrInvalid
	}
	var count int
	if e := tx.QueryRow(ctx, `SELECT count(*) FROM money_payments WHERE realm=$1 AND actor_id=$2 AND created_at>clock_timestamp()-interval '1 hour'`, realm, actor).Scan(&count); e != nil {
		return p, e
	}
	if count >= 20 {
		return p, ErrConflict
	}
	p = Payment{ID: identity.NewID("pay"), Purpose: purpose, Amount: strconv.FormatInt(amount, 10), State: "created", BookingID: booking}
	site := publicsite.From(ctx)
	returnHost, returnBusiness := "", ""
	if site.Tenant {
		var valid bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM appointments WHERE id=$1 AND business_id=$2 AND customer_id=$3)`, booking, site.BusinessID, actor).Scan(&valid); err != nil {
			return p, err
		}
		if realm != "customer" || !valid {
			return p, ErrMissing
		}
		u, err := url.Parse(site.RequestOrigin)
		if err != nil || u.Host == "" {
			return p, ErrInvalid
		}
		returnHost, returnBusiness = u.Host, site.BusinessID
	}
	e := tx.QueryRow(ctx, `INSERT INTO money_payments(id,realm,actor_id,purpose,booking_id,amount,quantity,return_host,return_business_id) VALUES($1,$2,$3,$4,NULLIF($5,''),$6,$7,$8,NULLIF($9,'')) RETURNING created_at`, p.ID, realm, actor, purpose, booking, amount, quantity, returnHost, returnBusiness).Scan(&p.CreatedAt)
	return p, e
}
func (s *Store) Purchase(ctx context.Context, realm string, actor int64, key string, in PurchaseInput) (postgres.Result, error) {
	return s.Command(ctx, realm, actor, key, "money.purchase", in, func(tx pgx.Tx) (any, error) {
		if e := LockWallet(ctx, tx, realm, actor); e != nil {
			return nil, e
		}
		n, e := Amount(in.Amount)
		if realm == "provider" && in.Quantity != 0 {
			if !s.SMSEnabled {
				return nil, ErrUnavailable
			}
			if in.Quantity < 1 || in.Quantity > 1000000 {
				return nil, ErrInvalid
			}
			return s.createPayment(ctx, tx, realm, actor, "sms", "", in.Quantity*SMSPrice, in.Quantity)
		}
		if e != nil || n < s.MinimumPaymentRial() || in.Quantity != 0 {
			return nil, ErrInvalid
		}
		if !s.RefundsEnabled {
			return nil, ErrUnavailable
		}
		return s.createPayment(ctx, tx, realm, actor, "topup", "", n, 0)
	})
}

// SchedulePaymentVerification treats the browser return only as a hint. The
// worker still verifies amount, invoice and capture with the gateway before any
// credit. A hint never resets terminal or uncertain token-request states.
func (s *Store) SchedulePaymentVerification(ctx context.Context, id string) error {
	tag, err := s.DB.Exec(ctx, `UPDATE money_payments SET next_attempt_at=clock_timestamp(),updated_at=clock_timestamp()-interval '1 minute' WHERE id=$1 AND state='ready' AND (NOT $2 OR purpose='subscription')`, id, s.subscriptionOnly)
	if err == nil && tag.RowsAffected() > 0 {
		s.Wake()
	}
	return err
}

func (s *Store) Payment(ctx context.Context, realm string, actor int64, id string) (Payment, error) {
	var p Payment
	var token string
	e := s.DB.QueryRow(ctx, `SELECT p.id,p.purpose,p.amount::text,p.state,COALESCE(p.booking_id,''),COALESCE(p.token,''),p.created_at,COALESCE(o.id,'')
 FROM money_payments p LEFT JOIN subscription_orders o ON p.purpose='subscription' AND o.payment_id=p.id AND o.provider_id=p.actor_id
 WHERE p.id=$1 AND p.realm=$2 AND p.actor_id=$3`, id, realm, actor).Scan(&p.ID, &p.Purpose, &p.Amount, &p.State, &p.BookingID, &token, &p.CreatedAt, &p.SubscriptionOrderID)
	if e == pgx.ErrNoRows {
		return p, ErrMissing
	}
	if s.subscriptionOnly && e == nil && (p.Purpose != "subscription" || realm != "provider" || p.SubscriptionOrderID == "") {
		return Payment{}, ErrMissing
	}
	if p.State == "review" && token != "" {
		p.State = "verifying"
	}
	if p.State == "ready" && token != "" {
		p.Redirect = "https://ipg.vandar.io/v4/" + url.PathEscape(token)
		if _, ok := s.Gateway.(Simulator); ok {
			p.Redirect = ""
			p.Simulated = true
		}
	}
	return p, e
}

// lockBooking shares the existing shop lock ordering used by calendar operations.
func lockBooking(ctx context.Context, tx pgx.Tx, customer int64, id string) (owner int64, status string, total, paid, offline int64, expires *time.Time, requested bool, err error) {
	err = tx.QueryRow(ctx, `SELECT b.owner_id FROM appointments a JOIN businesses b ON b.id=a.business_id WHERE a.id=$1 AND a.customer_id=$2 AND a.payment_mode<>'mock'`, id, customer).Scan(&owner)
	if err == pgx.ErrNoRows {
		err = ErrMissing
	}
	if err != nil {
		return
	}
	_, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, fmt.Sprintf("shop:%d", owner))
	if err != nil {
		return
	}
	err = tx.QueryRow(ctx, `SELECT status,COALESCE(price_rial,0),online_rial,offline_rial,hold_expires_at,settlement_requested FROM appointments WHERE id=$1 FOR UPDATE`, id).Scan(&status, &total, &paid, &offline, &expires, &requested)
	return
}
func allocate(ctx context.Context, tx pgx.Tx, customer int64, booking string, n int64) error {
	if n == 0 {
		return nil
	}
	available, e := balance(ctx, tx, Account("customer", customer))
	if e != nil {
		return e
	}
	if available < n {
		return ErrFunds
	}
	rows, e := tx.Query(ctx, `SELECT payment_id,available FROM money_lots WHERE customer_id=$1 AND available>0 ORDER BY created_at,payment_id FOR UPDATE`, customer)
	if e != nil {
		return e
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
			return e
		}
		lots = append(lots, l)
	}
	rows.Close()
	if e = rows.Err(); e != nil {
		return e
	}
	remaining := n
	for _, l := range lots {
		take := min(l.n, remaining)
		if take == 0 {
			break
		}
		if _, e = tx.Exec(ctx, `UPDATE money_lots SET available=available-$2 WHERE payment_id=$1`, l.id, take); e != nil {
			return e
		}
		if _, e = tx.Exec(ctx, `INSERT INTO money_booking_lots(booking_id,payment_id,amount) VALUES($1,$2,$3) ON CONFLICT(booking_id,payment_id) DO UPDATE SET amount=money_booking_lots.amount+EXCLUDED.amount`, booking, l.id, take); e != nil {
			return e
		}
		remaining -= take
	}
	if remaining != 0 {
		return ErrFunds
	}
	return nil
}
func payBooking(ctx context.Context, tx pgx.Tx, customer, owner int64, id, status string, n int64, reference string) error {
	if e := allocate(ctx, tx, customer, id, n); e != nil {
		return e
	}
	destination := "booking:" + id
	if status == "completed" {
		destination = Account("provider", owner)
	}
	if e := Transfer(ctx, tx, reference, Account("customer", customer), destination, n, "booking.payment", id); e != nil {
		return e
	}
	_, e := tx.Exec(ctx, `UPDATE appointments SET online_rial=online_rial+$2,payment_mode='wallet',version=version+1,collected_rial=CASE WHEN status='completed' THEN online_rial+$2+offline_rial ELSE collected_rial END WHERE id=$1`, id, n)
	return e
}
func (s *Store) Fund(ctx context.Context, customer int64, key, id string, in FundInput) (postgres.Result, error) {
	wallet, e := Amount(in.Wallet)
	if e != nil {
		return postgres.Result{}, e
	}
	topup, e := Amount(in.Topup)
	if e != nil {
		return postgres.Result{}, e
	}
	return s.Command(ctx, "customer", customer, key, "booking.fund:"+id, in, func(tx pgx.Tx) (any, error) {
		owner, status, total, paid, offline, expiry, requested, e := lockBooking(ctx, tx, customer, id)
		if e != nil {
			return nil, e
		}
		var now time.Time
		if e = tx.QueryRow(ctx, `SELECT clock_timestamp()`).Scan(&now); e != nil {
			return nil, e
		}
		due := total - paid - offline
		if !in.Settlement {
			if status != "held" || expiry == nil || !expiry.After(now) {
				return nil, ErrConflict
			}
			if e = (offers.Store{DB: s.DB}).ValidateReservation(ctx, tx, id); e != nil {
				return nil, e
			}
			var pre int64
			if e = tx.QueryRow(ctx, `SELECT (checkout->>'prepayment_rial')::bigint FROM appointments WHERE id=$1`, id).Scan(&pre); e != nil {
				return nil, e
			}
			due = pre - paid
		} else if !requested || (status != "confirmed" && status != "in_progress" && status != "completed") {
			return nil, ErrConflict
		}
		if wallet > due || wallet+topup < due || due < 0 {
			return nil, ErrInvalid
		}
		if topup > 0 && (!s.RefundsEnabled || !s.PaymentsEnabled) {
			return nil, ErrUnavailable
		}
		var active bool
		if e = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM money_payments WHERE booking_id=$1 AND state NOT IN ('paid','failed'))`, id).Scan(&active); e != nil {
			return nil, e
		}
		if active {
			return nil, ErrConflict
		}
		if e = LockWallet(ctx, tx, "customer", customer); e != nil {
			return nil, e
		}
		if e = payBooking(ctx, tx, customer, owner, id, status, wallet, "fund:"+id+":"+key); e != nil {
			return nil, e
		}
		out := Funding{BookingID: id, State: "confirmed"}
		if topup > 0 {
			purpose := "booking"
			if in.Settlement {
				purpose = "settlement"
			}
			p, e := s.createPayment(ctx, tx, "customer", customer, purpose, id, topup, 0)
			if e != nil {
				return nil, e
			}
			out.PaymentID = p.ID
			out.State = "pending"
		} else {
			if !in.Settlement {
				_, e = tx.Exec(ctx, `UPDATE appointments SET status='confirmed',hold_expires_at=NULL,payment_status=CASE WHEN online_rial>0 THEN 'paid' ELSE 'none' END,version=version+1 WHERE id=$1`, id)
			} else {
				_, e = tx.Exec(ctx, `UPDATE appointments SET settlement_requested=false,payment_status='paid' WHERE id=$1`, id)
			}
		}
		return out, e
	})
}
func (s *Store) processPayment(ctx context.Context, id string) error {
	var realm, purpose, state, token, booking string
	var actor, n, qty int64
	e := s.DB.QueryRow(ctx, `SELECT realm,actor_id,purpose,state,COALESCE(token,''),COALESCE(booking_id,''),amount,quantity FROM money_payments WHERE id=$1`, id).Scan(&realm, &actor, &purpose, &state, &token, &booking, &n, &qty)
	if e != nil {
		return e
	}
	if state == "paid" || state == "failed" || (state == "review" && token == "") {
		return nil
	}
	// A compatible worker must never interpret a new commercial purpose as a
	// wallet top-up. Keep the original payment recoverable for the owning worker;
	// do not request or verify a remote payment this binary cannot account for.
	if !supportedPaymentPurpose(purpose) {
		return ErrUnavailable
	}
	if s.subscriptionOnly && (purpose != "subscription" || qty != 0) {
		return ErrUnavailable
	}
	if purpose == "subscription" {
		var valid bool
		if e := s.DB.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM subscription_orders WHERE payment_id=$1 AND provider_id=$2 AND price_rial=$3 AND state IN ('awaiting_payment','review'))`, id, actor, n).Scan(&valid); e != nil {
			return e
		}
		if realm != "provider" || booking != "" || !valid {
			return ErrUnavailable
		}
	}
	if token == "" {
		// A lost token response is not evidence that send failed. Never mint a
		// second payable token for the same invoice after a crash/timeout.
		if state != "created" {
			_, e = s.DB.Exec(ctx, `UPDATE money_payments SET state='review',error_code='request.unknown' WHERE id=$1 AND token IS NULL`, id)
			return e
		}
		tag, err := s.DB.Exec(ctx, `UPDATE money_payments SET state='requesting',updated_at=clock_timestamp() WHERE id=$1 AND state='created'`, id)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return ErrConflict
		}
		token, e = s.Gateway.Request(ctx, id, n, s.Origin+"/v1/payments/return?id="+url.QueryEscape(id))
		if e != nil {
			return e
		}
		_, e = s.DB.Exec(ctx, `UPDATE money_payments SET token=$2,state='ready',updated_at=clock_timestamp() WHERE id=$1 AND token IS NULL`, id, token)
		return e
	}
	result, e := s.Gateway.Verify(ctx, id, token, n)
	if e != nil {
		return e
	}
	if result.State == "failed" {
		return postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
			if purpose == "subscription" {
				if e := lockSubscription(ctx, tx, id); e != nil {
					return e
				}
				if _, e := tx.Exec(ctx, `UPDATE subscription_orders SET state='failed' WHERE payment_id=$1 AND state<>'paid'`, id); e != nil {
					return e
				}
			}
			if booking != "" {
				_, status, _, _, _, _, _, e := lockBooking(ctx, tx, actor, booking)
				if e != nil {
					return e
				}
				if status == "held" {
					if _, e = tx.Exec(ctx, `UPDATE appointments SET status='pending',hold_expires_at=NULL,version=version+1 WHERE id=$1`, booking); e != nil {
						return e
					}
				}
			}
			_, e := tx.Exec(ctx, `UPDATE money_payments SET state='failed',error_code='gateway.failed',updated_at=clock_timestamp() WHERE id=$1 AND state<>'paid'`, id)
			return e
		})
	}
	if result.State != "paid" {
		return ErrUnavailable
	}
	if result.Amount != n || result.Reference == "" {
		return ErrConflict
	}
	return postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		if purpose == "subscription" {
			if e := lockSubscription(ctx, tx, id); e != nil {
				return e
			}
		}
		var owner int64
		var status string
		var total, paid, offline int64
		var expiry *time.Time
		var requested bool
		if booking != "" {
			owner, status, total, paid, offline, expiry, requested, e = lockBooking(ctx, tx, actor, booking)
			if e != nil {
				return e
			}
		}
		if e = LockWallet(ctx, tx, realm, actor); e != nil {
			return e
		}
		if e = tx.QueryRow(ctx, `SELECT state FROM money_payments WHERE id=$1 FOR UPDATE`, id).Scan(&state); e != nil {
			return e
		}
		if state == "paid" {
			return nil
		}
		if purpose == "subscription" {
			if e = captureSubscription(ctx, tx, id, n, result.Reference, s.subscriptionOnly); e != nil {
				return e
			}
		} else if purpose == "sms" {
			if _, e = tx.Exec(ctx, `INSERT INTO sms_credit_entries(id,provider_id,available_delta,reserved_delta,kind,reference) VALUES($1,$2,$3,0,'purchase',$1) ON CONFLICT DO NOTHING`, id, actor, qty); e != nil {
				return e
			}
			if e = Transfer(ctx, tx, "capture:"+id, "system:clearing", "system:sms", n, "sms.purchase", id); e != nil {
				return e
			}
			if _, e = tx.Exec(ctx, `UPDATE sms_purchase_lots SET source='gateway' WHERE id=$1`, id); e != nil {
				return e
			}
			if _, e = tx.Exec(ctx, `INSERT INTO sms_purchase_funding(purchase_id,source_reference,amount_rial) VALUES($1,$1,$2) ON CONFLICT DO NOTHING`, id, n); e != nil {
				return e
			}
		} else {
			if e = Transfer(ctx, tx, "capture:"+id, "system:clearing", SpendingAccount(realm, actor), n, "wallet.topup", id); e != nil {
				return e
			}
			var customerID, providerID any
			if realm == "provider" {
				providerID = actor
			} else {
				customerID = actor
			}
			if _, e = tx.Exec(ctx, `INSERT INTO money_lots(payment_id,customer_id,provider_id,amount,available) VALUES($1,$2,$3,$4,$4)`, id, customerID, providerID, n); e != nil {
				return e
			}
			if booking != "" {
				var now time.Time
				if e = tx.QueryRow(ctx, `SELECT clock_timestamp()`).Scan(&now); e != nil {
					return e
				}
				eligible := purpose == "booking" && status == "held" && expiry != nil && expiry.After(now)
				promotionInvalid := false
				if eligible {
					if e = (offers.Store{DB: s.DB}).ValidateReservation(ctx, tx, booking); e != nil {
						if errors.Is(e, offers.ErrChanged) || errors.Is(e, offers.ErrUnavailable) || errors.Is(e, offers.ErrMissing) {
							eligible = false
							promotionInvalid = true
						} else {
							return e
						}
					}
				}
				if purpose == "settlement" {
					eligible = requested && (status == "confirmed" || status == "in_progress" || status == "completed")
				}
				if eligible {
					due := total - paid - offline
					if purpose == "booking" {
						var pre int64
						if e = tx.QueryRow(ctx, `SELECT (checkout->>'prepayment_rial')::bigint FROM appointments WHERE id=$1`, booking).Scan(&pre); e != nil {
							return e
						}
						due = pre - paid
					}
					if due < 0 || due > n {
						return ErrConflict
					}
					if e = payBooking(ctx, tx, actor, owner, booking, status, due, "apply:"+id); e != nil {
						return e
					}
					if purpose == "booking" {
						_, e = tx.Exec(ctx, `UPDATE appointments SET status='confirmed',hold_expires_at=NULL,payment_status='paid',version=version+1 WHERE id=$1`, booking)
					} else {
						_, e = tx.Exec(ctx, `UPDATE appointments SET payment_status='paid',settlement_requested=false WHERE id=$1`, booking)
					}
					if e != nil {
						return e
					}
				} else if status == "held" && ((expiry != nil && !expiry.After(now)) || promotionInvalid) {
					if _, e = tx.Exec(ctx, `UPDATE appointments SET status='cancelled',hold_expires_at=NULL,version=version+1 WHERE id=$1`, booking); e != nil {
						return e
					}
				}
			}
		}
		if result.Surplus > 0 {
			if e = Transfer(ctx, tx, "surplus:"+id, "system:clearing", "system:gateway_suspense", result.Surplus, "gateway.surplus", id); e != nil {
				return e
			}
		}
		if result.Fee > 0 {
			if e = Transfer(ctx, tx, "fee:"+id, "system:expenses", "system:clearing", result.Fee, "gateway.fee", id); e != nil {
				return e
			}
		}
		_, e = tx.Exec(ctx, `UPDATE money_payments SET state='paid',external_id=$2,updated_at=clock_timestamp(),error_code='' WHERE id=$1`, id, result.Reference)
		return e
	})
}
func (s *Store) Cancel(ctx context.Context, customer int64, key, id string) (postgres.Result, error) {
	return s.Command(ctx, "customer", customer, key, "booking.cancel:"+id, map[string]string{"id": id}, func(tx pgx.Tx) (any, error) {
		_, status, _, _, _, _, _, e := lockBooking(ctx, tx, customer, id)
		if e != nil {
			return nil, e
		}
		if status == "cancelled" {
			return map[string]string{"state": "cancelled"}, nil
		}
		if status != "held" && status != "confirmed" {
			return nil, ErrConflict
		}
		if e = LockWallet(ctx, tx, "customer", customer); e != nil {
			return nil, e
		}
		var future bool
		if e = tx.QueryRow(ctx, `SELECT starts_at>clock_timestamp() FROM appointments WHERE id=$1`, id).Scan(&future); e != nil {
			return nil, e
		}
		if status == "confirmed" && !future {
			return nil, ErrConflict
		}
		_, e = tx.Exec(ctx, `UPDATE appointments SET status='cancelled',hold_expires_at=NULL,version=version+1 WHERE id=$1`, id)
		return map[string]string{"state": "cancelled"}, e
	})
}

type BookingMoney struct {
	MinimumPayment      string   `json:"minimum_payment_rial"`
	Total               string   `json:"total_rial"`
	Online              string   `json:"online_rial"`
	Offline             string   `json:"offline_rial"`
	SettlementRequested bool     `json:"settlement_requested"`
	Available           string   `json:"available_rial"`
	PaymentsEnabled     bool     `json:"payments_enabled"`
	RefundsEnabled      bool     `json:"refunds_enabled"`
	PendingPayment      *Payment `json:"pending_payment"`
}

// BookingMoney exposes only the account balance and this booking's payment.
// It never embeds global payment, refund or other-business history.
func (s *Store) BookingMoney(ctx context.Context, customer int64, id string) (BookingMoney, error) {
	if s.subscriptionOnly {
		return BookingMoney{}, ErrUnavailable
	}
	out := BookingMoney{MinimumPayment: strconv.FormatInt(s.MinimumPaymentRial(), 10), Available: "0", PaymentsEnabled: s.PaymentsEnabled, RefundsEnabled: s.RefundsEnabled}
	tx, e := s.DB.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if e != nil {
		return out, e
	}
	defer tx.Rollback(ctx)
	e = tx.QueryRow(ctx, `SELECT price_rial::text,online_rial::text,offline_rial::text,settlement_requested FROM appointments WHERE id=$1 AND customer_id=$2 AND ($3='' OR business_id=$3)`, id, customer, publicsite.From(ctx).BusinessID).Scan(&out.Total, &out.Online, &out.Offline, &out.SettlementRequested)
	if e == pgx.ErrNoRows {
		return out, ErrMissing
	}
	if e != nil {
		return out, e
	}
	e = tx.QueryRow(ctx, `SELECT COALESCE((SELECT balance FROM money_accounts WHERE id=$1),0)::text`, Account("customer", customer)).Scan(&out.Available)
	if e != nil {
		return out, e
	}
	var p Payment
	var token string
	e = tx.QueryRow(ctx, `SELECT id,purpose,amount::text,state,booking_id,created_at,COALESCE(token,'') FROM money_payments WHERE realm='customer' AND actor_id=$1 AND booking_id=$2 AND state NOT IN ('paid','failed') ORDER BY created_at DESC,id DESC LIMIT 1`, customer, id).Scan(&p.ID, &p.Purpose, &p.Amount, &p.State, &p.BookingID, &p.CreatedAt, &token)
	if e != nil && e != pgx.ErrNoRows {
		return out, e
	}
	if e == nil {
		if p.State == "review" && token != "" {
			p.State = "verifying"
		}
		if p.State == "ready" && token != "" {
			p.Redirect = "https://ipg.vandar.io/v4/" + url.PathEscape(token)
			if _, ok := s.Gateway.(Simulator); ok {
				p.Redirect = ""
				p.Simulated = true
			}
		}
		out.PendingPayment = &p
	}
	return out, tx.Commit(ctx)
}
func (s *Store) RequestSettlement(ctx context.Context, provider int64, key, id string) (postgres.Result, error) {
	return s.Command(ctx, "provider", provider, key, "settlement.request:"+id, map[string]string{"id": id}, func(tx pgx.Tx) (any, error) {
		if _, e := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, fmt.Sprintf("shop:%d", provider)); e != nil {
			return nil, e
		}
		tag, e := tx.Exec(ctx, `UPDATE appointments a SET settlement_requested=true,version=a.version+1 FROM businesses b WHERE a.business_id=b.id AND b.owner_id=$1 AND a.id=$2 AND a.customer_id IS NOT NULL AND a.payment_mode<>'mock' AND a.status IN ('confirmed','in_progress','completed') AND a.online_rial+a.offline_rial<a.price_rial`, provider, id)
		if e != nil {
			return nil, e
		}
		if tag.RowsAffected() != 1 {
			return nil, ErrConflict
		}
		return map[string]string{"booking_id": id, "href": "/booking/?id=" + id}, nil
	})
}
func (s *Store) Bookings(ctx context.Context, customer int64) ([]map[string]any, error) {
	rows, e := s.DB.Query(ctx, `SELECT id,status,starts_at,service_name,COALESCE(price_rial::text,''),online_rial::text,offline_rial::text,settlement_requested FROM appointments WHERE customer_id=$1 ORDER BY starts_at DESC LIMIT 100`, customer)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, state, name, total, online, offline string
		var at time.Time
		var requested bool
		if e = rows.Scan(&id, &state, &at, &name, &total, &online, &offline, &requested); e != nil {
			return nil, e
		}
		out = append(out, map[string]any{"id": id, "status": state, "starts_at": at, "service_name": name, "total_rial": total, "online_rial": online, "offline_rial": offline, "settlement_requested": requested})
	}
	return out, rows.Err()
}

// RecordCash closes an outstanding balance without ever creating wallet funds.
func (s *Store) RecordCash(ctx context.Context, provider int64, key, id, amount string) (postgres.Result, error) {
	n, e := Amount(amount)
	if e != nil || n <= 0 {
		return postgres.Result{}, ErrInvalid
	}
	return s.Command(ctx, "provider", provider, key, "settlement.cash:"+id, map[string]string{"amount_rial": amount}, func(tx pgx.Tx) (any, error) {
		if _, e := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, fmt.Sprintf("shop:%d", provider)); e != nil {
			return nil, e
		}
		var exists bool
		if e := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM money_payments WHERE booking_id=$1 AND purpose='settlement' AND state NOT IN ('paid','failed'))`, id).Scan(&exists); e != nil {
			return nil, e
		}
		if exists {
			return nil, ErrConflict
		}
		tag, e := tx.Exec(ctx, `UPDATE appointments a SET offline_rial=offline_rial+$3,collected_rial=online_rial+offline_rial+$3,settlement_requested=false,version=a.version+1 FROM businesses b WHERE a.business_id=b.id AND b.owner_id=$1 AND a.id=$2 AND a.status='completed' AND a.payment_mode<>'mock' AND online_rial+offline_rial+$3<=price_rial`, provider, id, n)
		if e != nil {
			return nil, e
		}
		if tag.RowsAffected() != 1 {
			return nil, ErrConflict
		}
		return map[string]string{"booking_id": id, "state": "recorded"}, nil
	})
}
