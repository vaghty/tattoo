package money

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"strconv"
	"strings"
	"sync"
	"time"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/postgres"
	"vaghty.com/barbers/internal/subscription"
)

const MaxAmount int64 = 10000000000
const SMSPrice int64 = 10000

type Store struct {
	// Optional, explicitly provisioned dedicated execute-only public catalogue
	// reader. Never infer it from the ordinary finance DB pool. Nil preserves
	// existing legacy display; configured reader errors fail closed.
	CommercialPublicCatalogueReader subscription.CommercialProjectionQuerier
	// Independently scoped provider preview reader; never use the public or
	// ordinary finance pool as a substitute. No runtime provisioning implied.
	CommercialProviderQuoteReader         subscription.CommercialProjectionQuerier
	CommercialProviderReceiptReader       subscription.CommercialProjectionQuerier
	CommercialProviderPaymentStatusReader subscription.CommercialProjectionQuerier

	subscriptionOnly  bool
	DB                *pgxpool.Pool
	Gateway           Gateway
	ProviderPhone     func(context.Context, int64) (string, error)
	ReadBuyerPhone    func([]byte) (string, error)
	MatchesStaffPhone func(string, []byte) bool
	ProSalesEnabled   bool
	Pro24MonthEnabled bool

	Origin                                                                  string
	Key                                                                     []byte
	PaymentsEnabled, RefundsEnabled, PayoutsEnabled, KYCEnabled, SMSEnabled bool
	workerOnce                                                              sync.Once
	workerPool                                                              *pgxpool.Pool
	workerSlots                                                             chan struct{}
	workerWakeOnce                                                          sync.Once
	workerWake                                                              chan struct{}
}
type Payment struct {
	Simulated           bool      `json:"simulated"`
	ID                  string    `json:"id"`
	Purpose             string    `json:"purpose"`
	Amount              string    `json:"amount_rial"`
	State               string    `json:"state"`
	Redirect            string    `json:"redirect_url"`
	BookingID           string    `json:"booking_id"`
	SubscriptionOrderID string    `json:"subscription_order_id,omitempty"`
	CreatedAt           time.Time `json:"created_at"`
}
type Entry struct {
	ID        string    `json:"id"`
	Amount    string    `json:"amount_rial"`
	Kind      string    `json:"kind"`
	Reference string    `json:"reference"`
	CreatedAt time.Time `json:"created_at"`
}
type Outgoing struct {
	Settled        string    `json:"settled_rial"`
	Returned       string    `json:"returned_rial"`
	ID             string    `json:"id"`
	Kind           string    `json:"kind"`
	Amount         string    `json:"amount_rial"`
	State          string    `json:"state"`
	CreatedAt      time.Time `json:"created_at"`
	Expired        bool      `json:"expired,omitempty"`
	ReviewRequired bool      `json:"review_required,omitempty"`
}
type KYCStatus struct {
	State string `json:"state"`
	Last4 string `json:"iban_last4"`
	Error string `json:"error_code"`
}
type Wallet struct {
	MinimumPayment  string     `json:"minimum_payment_rial"`
	SMSEnabled      bool       `json:"sms_enabled"`
	Spending        string     `json:"spending_rial"`
	Available       string     `json:"available_rial"`
	Held            string     `json:"held_rial"`
	Transactions    []Entry    `json:"transactions"`
	Payments        []Payment  `json:"payments"`
	Outgoing        []Outgoing `json:"outgoing"`
	KYC             KYCStatus  `json:"kyc"`
	PaymentsEnabled bool       `json:"payments_enabled"`
	RefundsEnabled  bool       `json:"refunds_enabled"`
	PayoutsEnabled  bool       `json:"payouts_enabled"`
	KYCEnabled      bool       `json:"kyc_enabled"`
}

func Account(realm string, actor int64) string { return fmt.Sprintf("%s:%d", realm, actor) }

// Purchased provider funds cannot become withdrawable service income.
func SpendingAccount(realm string, actor int64) string {
	if realm == "provider" {
		return Account("provider_spending", actor)
	}
	return Account(realm, actor)
}
func Amount(s string) (int64, error) {
	n, e := strconv.ParseInt(identity.Digits(strings.TrimSpace(s)), 10, 64)
	if e != nil || n < 0 || n > MaxAmount || n%10 != 0 {
		return 0, ErrInvalid
	}
	return n, nil
}
func Result(v any) (postgres.Result, error) {
	b, e := json.Marshal(v)
	return postgres.Result{Status: 200, Body: b}, e
}

// Preserve consent and contact management, explicit legacy campaign
// cancellation, customer cancellation and provider subscriptions only.
// In particular an extensible sms.* prefix must not admit new commerce.
func subscriptionOnlyCommandAllowed(realm, op string) bool {
	switch realm {
	case "provider":
		return op == "subscription.purchase" || op == "sms.contact" ||
			strings.HasPrefix(op, "sms.consent:") || strings.HasPrefix(op, "sms.cancel:")
	case "customer":
		return strings.HasPrefix(op, "booking.cancel:")
	default:
		return false
	}
}
func (s *Store) Command(ctx context.Context, realm string, actor int64, key, op string, in any, fn func(pgx.Tx) (any, error)) (postgres.Result, error) {
	if s.subscriptionOnly && !subscriptionOnlyCommandAllowed(realm, op) {
		return postgres.Result{}, ErrUnavailable
	}
	b, e := json.Marshal(in)
	if e != nil {
		return postgres.Result{}, e
	}
	out, e := postgres.Execute(ctx, s.DB, postgres.Command{Realm: realm, ActorID: strconv.FormatInt(actor, 10), Key: key, Operation: op, Body: b}, func(tx pgx.Tx) (postgres.Result, error) {
		v, e := fn(tx)
		if e != nil {
			return postgres.Result{}, e
		}
		return Result(v)
	})
	if e == nil {
		// Execute has committed before waking the worker. Its database scan is
		// authoritative, including when an idempotent response was replayed.
		s.Wake()
	}
	return out, e
}
func Ensure(ctx context.Context, tx pgx.Tx, account string) error {
	_, e := tx.Exec(ctx, `INSERT INTO money_accounts(id) VALUES($1) ON CONFLICT DO NOTHING`, account)
	return e
}
func Transfer(ctx context.Context, tx pgx.Tx, id, from, to string, n int64, kind, ref string) error {
	if n == 0 {
		return nil
	}
	if n < 0 {
		return ErrInvalid
	}
	if e := Ensure(ctx, tx, from); e != nil {
		return e
	}
	if e := Ensure(ctx, tx, to); e != nil {
		return e
	}
	tag, e := tx.Exec(ctx, `INSERT INTO money_transfers(id,debit,credit,amount,kind,reference) VALUES($1,$2,$3,$4,$5,$6) ON CONFLICT(id) DO NOTHING`, id, from, to, n, kind, ref)
	if e != nil {
		return e
	}
	if tag.RowsAffected() == 0 {
		var same bool
		if e = tx.QueryRow(ctx, `SELECT debit=$2 AND credit=$3 AND amount=$4 AND kind=$5 AND reference=$6 FROM money_transfers WHERE id=$1`, id, from, to, n, kind, ref).Scan(&same); e != nil {
			return e
		}
		if !same {
			return ErrConflict
		}
	}
	return nil
}

// All operations involving customer funds take this lock after the business/booking lock.
func LockWallet(ctx context.Context, tx pgx.Tx, realm string, actor int64) error {
	_, e := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, "wallet:"+Account(realm, actor))
	return e
}
func balance(ctx context.Context, tx pgx.Tx, account string) (int64, error) {
	if e := Ensure(ctx, tx, account); e != nil {
		return 0, e
	}
	var n int64
	e := tx.QueryRow(ctx, `SELECT balance FROM money_accounts WHERE id=$1 FOR UPDATE`, account).Scan(&n)
	return n, e
}
func (s *Store) seal(v any) ([]byte, error) {
	b, e := json.Marshal(v)
	if e != nil {
		return nil, e
	}
	block, e := aes.NewCipher(s.Key)
	if e != nil {
		return nil, e
	}
	g, e := cipher.NewGCM(block)
	if e != nil {
		return nil, e
	}
	nonce := make([]byte, g.NonceSize())
	if _, e = rand.Read(nonce); e != nil {
		return nil, e
	}
	return g.Seal(nonce, nonce, b, []byte("barbers.finance.v1")), nil
}
func (s *Store) open(b []byte, v any) error {
	block, e := aes.NewCipher(s.Key)
	if e != nil {
		return e
	}
	g, e := cipher.NewGCM(block)
	if e != nil || len(b) < g.NonceSize() {
		return ErrInvalid
	}
	raw, e := g.Open(nil, b[:g.NonceSize()], b[g.NonceSize():], []byte("barbers.finance.v1"))
	if e != nil {
		return ErrInvalid
	}
	return json.Unmarshal(raw, v)
}
func (s *Store) Wallet(ctx context.Context, realm string, actor int64) (Wallet, error) {
	if s.subscriptionOnly {
		return Wallet{}, ErrUnavailable
	}
	w := Wallet{MinimumPayment: strconv.FormatInt(s.MinimumPaymentRial(), 10), SMSEnabled: s.SMSEnabled, Spending: "0", Available: "0", Held: "0", Transactions: []Entry{}, Payments: []Payment{}, Outgoing: []Outgoing{}, KYC: KYCStatus{State: "missing"}, PaymentsEnabled: s.PaymentsEnabled, RefundsEnabled: s.RefundsEnabled, PayoutsEnabled: s.PayoutsEnabled, KYCEnabled: s.KYCEnabled}
	e := postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		if _, e := tx.Exec(ctx, `SET TRANSACTION ISOLATION LEVEL REPEATABLE READ`); e != nil {
			return e
		}
		account := Account(realm, actor)
		spending := SpendingAccount(realm, actor)
		if e := tx.QueryRow(ctx, `SELECT COALESCE((SELECT balance FROM money_accounts WHERE id=$1),0)::text`, spending).Scan(&w.Spending); e != nil {
			return e
		}
		if e := tx.QueryRow(ctx, `SELECT COALESCE((SELECT balance FROM money_accounts WHERE id=$1),0)::text`, account).Scan(&w.Available); e != nil {
			return e
		}
		if realm == "customer" {
			if e := tx.QueryRow(ctx, `SELECT COALESCE(sum(m.balance),0)::text FROM appointments a JOIN money_accounts m ON m.id='booking:'||a.id WHERE a.customer_id=$1`, actor).Scan(&w.Held); e != nil {
				return e
			}
		} else {
			if e := tx.QueryRow(ctx, `SELECT COALESCE(sum(m.balance),0)::text FROM appointments a JOIN businesses b ON b.id=a.business_id JOIN money_accounts m ON m.id='booking:'||a.id WHERE b.owner_id=$1`, actor).Scan(&w.Held); e != nil {
				return e
			}
			e := tx.QueryRow(ctx, `SELECT state,iban_last4,error_code FROM money_kyc WHERE provider_id=$1`, actor).Scan(&w.KYC.State, &w.KYC.Last4, &w.KYC.Error)
			if e != nil && e != pgx.ErrNoRows {
				return e
			}
		}
		rows, e := tx.Query(ctx, `SELECT id,(CASE WHEN debit IN ($1,$2) THEN -amount ELSE amount END)::text,kind,reference,created_at FROM money_transfers WHERE debit IN ($1,$2) OR credit IN ($1,$2) ORDER BY created_at DESC,id DESC LIMIT 100`, account, spending)
		if e != nil {
			return e
		}
		for rows.Next() {
			var x Entry
			if e = rows.Scan(&x.ID, &x.Amount, &x.Kind, &x.Reference, &x.CreatedAt); e != nil {
				rows.Close()
				return e
			}
			w.Transactions = append(w.Transactions, x)
		}
		rows.Close()
		if e = rows.Err(); e != nil {
			return e
		}
		rows, e = tx.Query(ctx, `SELECT id,purpose,amount::text,state,COALESCE(booking_id,''),created_at FROM money_payments WHERE realm=$1 AND actor_id=$2 ORDER BY created_at DESC,id DESC LIMIT 50`, realm, actor)
		if e != nil {
			return e
		}
		for rows.Next() {
			var p Payment
			if e = rows.Scan(&p.ID, &p.Purpose, &p.Amount, &p.State, &p.BookingID, &p.CreatedAt); e != nil {
				rows.Close()
				return e
			}
			w.Payments = append(w.Payments, p)
		}
		rows.Close()
		if e = rows.Err(); e != nil {
			return e
		}
		rows, e = tx.Query(ctx, `SELECT id,kind,amount::text,state,created_at,settled_rial::text,returned_rial::text,
      error_code='refund.expired',kind='refund' AND state IN ('submitting','pending')
        AND created_at<=statement_timestamp()-make_interval(secs=>$3::int)
      FROM money_outgoing WHERE realm=$1 AND actor_id=$2 ORDER BY created_at DESC,id DESC LIMIT 100`, realm, actor, refundLifetimeSeconds)
		if e != nil {
			return e
		}
		for rows.Next() {
			var o Outgoing
			if e = rows.Scan(&o.ID, &o.Kind, &o.Amount, &o.State, &o.CreatedAt, &o.Settled, &o.Returned, &o.Expired, &o.ReviewRequired); e != nil {
				rows.Close()
				return e
			}
			w.Outgoing = append(w.Outgoing, o)
		}
		rows.Close()
		return rows.Err()
	})
	return w, e
}

// Gateway minimums are merchant configuration, not booking fees. Wallet-only
// movements and zero-deposit bookings are unaffected.
func (s *Store) MinimumPaymentRial() int64 {
	if gateway, ok := s.Gateway.(interface{ MinimumPaymentRial() int64 }); ok {
		return gateway.MinimumPaymentRial()
	}
	return 1000
}
