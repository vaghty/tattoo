package shop

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/offers"
	"vaghty.com/barbers/internal/postgres"
)

var (
	ErrQuote              = errors.New("booking.quote_changed")
	ErrExpired            = errors.New("booking.hold_expired")
	ErrPayment            = errors.New("booking.payment_unavailable")
	ErrCustomerName       = errors.New("booking.customer_name_required")
	ErrBookingUnavailable = errors.New("booking.unavailable")
)

type QuoteInput struct {
	OfferID    string   `json:"offer_id,omitempty"`
	ServiceIDs []string `json:"service_ids"`
	Date       string   `json:"date"`
	Start      string   `json:"start"`
	Prepayment string   `json:"prepayment_rial,omitempty"`
}
type BookingQuote struct {
	ApprovalRequired bool               `json:"approval_required,omitempty"`
	Original         string             `json:"original_rial,omitempty"`
	Discount         string             `json:"discount_rial,omitempty"`
	AppliedOffer     *offers.Snapshot   `json:"applied_offer,omitempty"`
	EligibleOffers   []offers.Choice    `json:"eligible_offers,omitempty"`
	PriceLines       []offers.PriceLine `json:"price_lines,omitempty"`
	CustomerKey      string             `json:"customer_binding,omitempty"`
	BusinessID       string             `json:"business_id"`
	Username         string             `json:"username"`
	BusinessName     string             `json:"business_name"`
	Address          string             `json:"address"`
	WorkspaceVersion int64              `json:"workspace_version"`
	Services         []Service          `json:"services"`
	Date             string             `json:"date"`
	Start            string             `json:"start"`
	StartsAt         time.Time          `json:"starts_at"`
	EndsAt           time.Time          `json:"ends_at"`
	Duration         int                `json:"duration_minutes"`
	Total            string             `json:"total_rial"`
	Deposit          string             `json:"deposit_rial"`
	Prepayment       string             `json:"prepayment_rial"`
	Guarantee        string             `json:"guarantee_rial"`
	DueNow           string             `json:"due_now_rial"`
	Remaining        string             `json:"remaining_rial"`
	PolicyVersion    string             `json:"policy_version"`
	ExpiresAt        time.Time          `json:"expires_at"`
	Token            string             `json:"token"`
	MockPayment      bool               `json:"mock_payment"`
}
type CheckoutInput struct {
	// ExpectedBusinessID comes only from the trusted request host, never JSON.
	ExpectedBusinessID string     `json:"-"`
	Username           string     `json:"username"`
	Quote              QuoteInput `json:"quote"`
	QuoteToken         string     `json:"quote_token"`
}
type CustomerBooking struct {
	RequestID     string       `json:"booking_request_id,omitempty"`
	ID            string       `json:"id"`
	Status        string       `json:"status"`
	Quote         BookingQuote `json:"quote"`
	HoldExpiresAt *time.Time   `json:"hold_expires_at"`
	PaymentMode   string       `json:"payment_mode"`
	PaymentStatus string       `json:"payment_status"`
	CreatedAt     time.Time    `json:"created_at"`
}
type Slots struct {
	Date     string     `json:"date"`
	Slots    []Interval `json:"slots"`
	Duration int        `json:"duration_minutes"`
}

func selectServices(w Workspace, ids []string) ([]Service, int, int64, int64, error) {
	if len(ids) == 0 || len(ids) > 10 {
		return nil, 0, 0, 0, ErrInvalid
	}
	seen := map[string]bool{}
	services := []Service{}
	duration := 0
	var total, deposit int64
	for _, id := range ids {
		if seen[id] {
			return nil, 0, 0, 0, ErrInvalid
		}
		seen[id] = true
		found := false
		for _, svc := range w.Document.Services {
			if svc.ID == id && !svc.Archived {
				price, e := strconv.ParseInt(svc.Price, 10, 64)
				if svc.Price == "" {
					e = nil
				}
				if e != nil || price < 0 || price > 100000000000 {
					return nil, 0, 0, 0, ErrInvalid
				}
				services = append(services, svc)
				duration += svc.Duration
				total += price
				// CANON.money rounding_mode half_up, quantized to the Toman display unit.
				deposit += ((price*int64(svc.Deposit) + 500) / 1000) * 10
				found = true
				break
			}
		}
		if !found {
			return nil, 0, 0, 0, ErrMissing
		}
	}
	if duration > 24*60 {
		return nil, 0, 0, 0, ErrInvalid
	}
	if deposit > total {
		deposit = total
	}
	return services, duration, total, deposit, nil
}

func (s Store) makeQuote(w Workspace, in QuoteInput, now time.Time) (BookingQuote, error) {
	q := BookingQuote{}
	services, duration, total, deposit, e := selectServices(w, in.ServiceIDs)
	if e != nil {
		return q, e
	}
	d, e := parseDate(in.Date)
	m, ok := minutes(in.Start)
	if e != nil || !ok || m%5 != 0 {
		return q, ErrInvalid
	}
	start := d.Add(time.Duration(m) * time.Minute)
	end := start.Add(time.Duration(duration) * time.Minute)
	if !start.After(now) || start.After(now.AddDate(0, 0, 180)) || !fits(w.Document, start, end) {
		return q, ErrConflict
	}
	if s.SchedulingOnly {
		if in.Prepayment != "" {
			return q, ErrQuote
		}
		deposit = 0
		for i := range services {
			services[i].Deposit = 0
		}
	}
	prepayment := deposit
	if in.Prepayment != "" {
		prepayment, e = strconv.ParseInt(in.Prepayment, 10, 64)
		if e != nil || prepayment < deposit || prepayment > total || prepayment%10 != 0 {
			return q, ErrInvalid
		}
	}
	guarantee := int64(0)

	q = BookingQuote{ApprovalRequired: approvalRequired(services), BusinessID: w.ID, Username: w.Username, BusinessName: w.Document.Name, Address: w.Document.Address, WorkspaceVersion: w.Version, Services: services, Date: in.Date, Start: in.Start, StartsAt: start, EndsAt: end, Duration: duration, Total: strconv.FormatInt(total, 10), Deposit: strconv.FormatInt(deposit, 10), Prepayment: strconv.FormatInt(prepayment, 10), Guarantee: strconv.FormatInt(guarantee, 10), DueNow: strconv.FormatInt(prepayment+guarantee, 10), Remaining: strconv.FormatInt(total-prepayment, 10), PolicyVersion: "free-wallet-v1", ExpiresAt: now.Add(10 * time.Minute), MockPayment: s.MockPayments}
	if s.SchedulingOnly {
		for _, line := range services {
			if line.Price == "" {
				q.Total = ""
				q.Remaining = ""
				break
			}
		}
		q.PolicyVersion = schedulingVersion
		q.MockPayment = false
	}
	return q, nil
}

// Expiry is tenant/customer scoped. The durable worker handles idle accounts;
// request cleanup never updates unrelated tenants or skips capacity blockers.
func (s Store) expireProviderHolds(ctx context.Context, actor int64) error {
	_, e := s.DB.Exec(ctx, `UPDATE appointments SET status='cancelled',hold_expires_at=NULL,version=version+1 WHERE business_id=(SELECT id FROM businesses WHERE owner_id=$1) AND status='held' AND hold_expires_at<=clock_timestamp()`, actor)
	return e
}
func (s Store) expireBusinessHolds(ctx context.Context, business string) error {
	_, e := s.DB.Exec(ctx, `UPDATE appointments SET status='cancelled',hold_expires_at=NULL,version=version+1 WHERE business_id=$1 AND status='held' AND hold_expires_at<=clock_timestamp()`, business)
	return e
}
func (s Store) expireCustomerHolds(ctx context.Context, customer int64) error {
	_, e := s.DB.Exec(ctx, `UPDATE appointments SET status='cancelled',hold_expires_at=NULL,version=version+1 WHERE customer_id=$1 AND status='held' AND hold_expires_at<=clock_timestamp()`, customer)
	return e
}
func (s Store) ExpireBookingJob(ctx context.Context, job *postgres.Job) error {
	var in struct {
		ID string `json:"id"`
	}
	if e := json.Unmarshal(job.Payload, &in); e != nil {
		return e
	}
	_, e := s.DB.Exec(ctx, `UPDATE appointments SET status='cancelled',hold_expires_at=NULL,version=version+1 WHERE id=$1 AND status='held' AND hold_expires_at<=clock_timestamp()`, in.ID)
	return e
}

// Public slot responses expose capacity only, never customer details.
func (s Store) Availability(ctx context.Context, username, date string, ids []string) (Slots, error) {
	out := Slots{Date: date, Slots: []Interval{}}
	w, e := s.PublicUsername(ctx, username)
	if e != nil {
		return out, e
	}
	if s.SchedulingOnly {
		if e = postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error { return schedulingAccess(ctx, tx, w, false) }); e != nil {
			return out, e
		}
	}
	_, duration, _, _, e := selectServices(w, ids)
	if e != nil {
		return out, e
	}
	out.Duration = duration
	d, e := parseDate(date)
	if e != nil {
		return out, e
	}
	var now time.Time
	if e = s.DB.QueryRow(ctx, `SELECT clock_timestamp()`).Scan(&now); e != nil {
		return out, e
	}
	if date < now.In(Tehran).Format("2006-01-02") || d.After(now.AddDate(0, 0, 180)) {
		return out, ErrInvalid
	}
	rows, e := s.DB.Query(ctx, `SELECT starts_at,ends_at FROM appointments WHERE business_id=$1 AND status IN ('held','confirmed','in_progress','completed') AND starts_at<$3 AND ends_at>$2 AND (status<>'held' OR hold_expires_at IS NULL OR hold_expires_at>$4)`, w.ID, d, d.AddDate(0, 0, 1), now)
	if e != nil {
		return out, e
	}
	defer rows.Close()
	occupied := []Appointment{}
	for rows.Next() {
		a := Appointment{Status: "confirmed"}
		if e = rows.Scan(&a.Start, &a.End); e != nil {
			return out, e
		}
		occupied = append(occupied, a)
	}
	if e = rows.Err(); e != nil {
		return out, e
	}
	for _, interval := range clipFree(free(w.Document, d, occupied), d, now) {
		a, _ := minutes(interval.Start)
		b, _ := minutes(interval.End)
		a = ((a + 4) / 5) * 5
		for m := a; m+duration <= b; m += 5 {
			out.Slots = append(out.Slots, Interval{Start: clock(m), End: clock(m + duration)})
		}
	}
	return out, nil
}
func (s Store) Quote(ctx context.Context, username string, in QuoteInput) (BookingQuote, error) {
	return s.QuoteForCustomer(ctx, username, in, 0)
}
func (s Store) QuoteForCustomer(ctx context.Context, username string, in QuoteInput, customer int64) (BookingQuote, error) {
	w, e := s.PublicUsername(ctx, username)
	if e != nil {
		return BookingQuote{}, e
	}
	var now time.Time
	if e = s.DB.QueryRow(ctx, `SELECT clock_timestamp()`).Scan(&now); e != nil {
		return BookingQuote{}, e
	}
	var q BookingQuote
	if customer > 0 {
		e = postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
			var owner int64
			if err := tx.QueryRow(ctx, `SELECT owner_id FROM businesses WHERE id=$1`, w.ID).Scan(&owner); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, fmt.Sprintf("shop:%d", owner)); err != nil {
				return err
			}
			var err error
			w, err = read(ctx, tx, owner, false)
			if err != nil {
				return err
			}
			if !w.Published {
				return ErrMissing
			}
			client, err := (offers.Store{DB: s.DB, Identity: s.Identity}).EnsureCustomerClient(ctx, tx, w.ID, customer)
			if err != nil {
				return err
			}
			q, _, err = s.offerQuote(ctx, tx, w, in, now, client, customer)
			return err
		})
	} else {
		q, e = s.makeQuote(w, in, now)
		if in.OfferID != "" {
			return q, offers.ErrChanged
		}
	}
	if e != nil {
		return q, e
	}
	slots, e := s.Availability(ctx, username, in.Date, in.ServiceIDs)
	if e != nil {
		return q, e
	}
	found := false
	for _, v := range slots.Slots {
		if v.Start == in.Start {
			found = true
			break
		}
	}
	if !found {
		return q, ErrConflict
	}
	signed := q
	signed.EligibleOffers = nil
	raw, e := json.Marshal(signed)
	if e != nil {
		return q, e
	}
	q.Token = base64.RawURLEncoding.EncodeToString(raw) + "." + s.Identity.SignBookingQuote(raw)
	return q, nil
}
func (s Store) decodeQuote(token string) (BookingQuote, error) {
	q := BookingQuote{}
	if len(token) > 32768 {
		return q, ErrQuote
	}
	parts := strings.Split(token, ".")
	if len(parts) != 2 {
		return q, ErrQuote
	}
	raw, e := base64.RawURLEncoding.DecodeString(parts[0])
	if e != nil || !s.Identity.VerifyBookingQuote(raw, parts[1]) {
		return q, ErrQuote
	}
	if json.Unmarshal(raw, &q) != nil {
		return q, ErrQuote
	}
	q.Token = token
	return q, nil
}
func customerResult(v CustomerBooking, e error) (postgres.Result, error) {
	if e != nil {
		return postgres.Result{}, e
	}
	raw, e := json.Marshal(v)
	return postgres.Result{Status: 200, Body: raw}, e
}
func overlapError(e error) error {
	var pe *pgconn.PgError
	if errors.As(e, &pe) && pe.Code == "23P01" {
		return ErrConflict
	}
	return e
}
func bookingRead(ctx context.Context, q query, customer int64, id string) (CustomerBooking, error) {
	var b CustomerBooking
	var raw []byte
	e := q.QueryRow(ctx, `SELECT id,status,checkout,hold_expires_at,payment_mode,payment_status,created_at,starts_at,ends_at,COALESCE((SELECT request_id FROM booking_request_history WHERE booking_id=$2 LIMIT 1),'') FROM appointments WHERE customer_id=$1 AND id=$2`, customer, id).Scan(&b.ID, &b.Status, &raw, &b.HoldExpiresAt, &b.PaymentMode, &b.PaymentStatus, &b.CreatedAt, &b.Quote.StartsAt, &b.Quote.EndsAt, &b.RequestID)
	if errors.Is(e, pgx.ErrNoRows) {
		return b, ErrMissing
	}
	if e != nil {
		return b, e
	}
	start, end := b.Quote.StartsAt, b.Quote.EndsAt
	e = json.Unmarshal(raw, &b.Quote)
	b.Quote.StartsAt = start
	b.Quote.EndsAt = end
	b.Quote.Date = start.In(Tehran).Format("2006-01-02")
	b.Quote.Start = start.In(Tehran).Format("15:04")
	return b, e
}
func (s Store) CustomerBooking(ctx context.Context, customer int64, id string) (CustomerBooking, error) {
	if e := s.expireCustomerHolds(ctx, customer); e != nil {
		return CustomerBooking{}, e
	}
	return bookingRead(ctx, s.DB, customer, id)
}
func customerEvent(ctx context.Context, tx pgx.Tx, customer int64, biz, kind, id string) error {
	_, e := tx.Exec(ctx, `INSERT INTO shop_events(business_id,customer_actor_id,kind,resource_id) VALUES($1,$2,$3,$4)`, biz, customer, kind, id)
	return e
}

func (s Store) CreateBooking(ctx context.Context, customer int64, key string, in CheckoutInput) (postgres.Result, error) {
	accepted, e := s.decodeQuote(in.QuoteToken)
	if e != nil {
		return postgres.Result{}, e
	}
	// Resolve aliases to their stable business before cleanup, command replay or
	// any write. A signed quote is not authorization to change request tenancy.
	username, e := NormalizeUsername(in.Username)
	if e != nil {
		return postgres.Result{}, ErrMissing
	}
	businessID, _, _, e := s.ResolveSite(ctx, username)
	if e != nil {
		return postgres.Result{}, e
	}
	if accepted.BusinessID != businessID || (in.ExpectedBusinessID != "" && accepted.BusinessID != in.ExpectedBusinessID) {
		return postgres.Result{}, ErrMissing
	}
	if e := s.expireCustomerHolds(ctx, customer); e != nil {
		return postgres.Result{}, e
	}
	if e := s.expireBusinessHolds(ctx, accepted.BusinessID); e != nil {
		return postgres.Result{}, e
	}
	body, _ := json.Marshal(in)
	return postgres.Execute(ctx, s.DB, postgres.Command{Realm: "customer", ActorID: strconv.FormatInt(customer, 10), Operation: "booking.create", Key: key, Body: body}, func(tx pgx.Tx) (postgres.Result, error) {
		if _, e := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, fmt.Sprintf("customer-booking:%d", customer)); e != nil {
			return postgres.Result{}, e
		}
		var owner int64
		if e := tx.QueryRow(ctx, `SELECT owner_id FROM businesses WHERE id=$1 AND published`, accepted.BusinessID).Scan(&owner); errors.Is(e, pgx.ErrNoRows) {
			return postgres.Result{}, ErrMissing
		} else if e != nil {
			return postgres.Result{}, e
		}
		if _, e := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, fmt.Sprintf("shop:%d", owner)); e != nil {
			return postgres.Result{}, e
		}
		w, e := read(ctx, tx, owner, true)
		if e != nil {
			return postgres.Result{}, e
		}
		if !w.Published {
			return postgres.Result{}, ErrMissing
		}
		var now time.Time
		if e = tx.QueryRow(ctx, `SELECT clock_timestamp()`).Scan(&now); e != nil {
			return postgres.Result{}, e
		}
		hash := sha256.Sum256([]byte(in.QuoteToken))
		quoteKey := hex.EncodeToString(hash[:])
		var existing string
		e = tx.QueryRow(ctx, `SELECT id FROM appointments WHERE customer_id=$1 AND quote_key=$2`, customer, quoteKey).Scan(&existing)
		if e == nil {
			b, e := bookingRead(ctx, tx, customer, existing)
			if e != nil {
				return postgres.Result{}, e
			}
			if b.Status == "cancelled" || b.Status == "pending" {
				return postgres.Result{}, ErrExpired
			}
			return customerResult(b, nil)
		}
		if !errors.Is(e, pgx.ErrNoRows) {
			return postgres.Result{}, e
		}
		// Preserve already-created receipts when branding expires, but never
		// admit a new tenant booking from a stale browser or quote.
		if in.ExpectedBusinessID != "" {
			eligible, err := activeTenantAdmission(ctx, tx, w.ID)
			if err != nil {
				return postgres.Result{}, err
			}
			if !eligible {
				return postgres.Result{}, ErrMissing
			}
		}
		if accepted.CustomerKey != "" && accepted.CustomerKey != s.Identity.SignBookingQuote([]byte(fmt.Sprintf("offers.customer:%d", customer))) {
			return postgres.Result{}, ErrQuote
		}
		clientID, e := (offers.Store{DB: s.DB, Identity: s.Identity}).EnsureCustomerClient(ctx, tx, w.ID, customer)
		if e != nil {
			return postgres.Result{}, e
		}
		fresh, pricing, e := s.offerQuote(ctx, tx, w, in.Quote, now, clientID, customer)
		if e != nil {
			return postgres.Result{}, e
		}
		if !accepted.ExpiresAt.After(now) || accepted.BusinessID != w.ID || accepted.WorkspaceVersion != w.Version || fresh.Total != accepted.Total || fresh.Prepayment != accepted.Prepayment || !sameOffer(fresh.AppliedOffer, accepted.AppliedOffer) || !fresh.StartsAt.Equal(accepted.StartsAt) || !fresh.EndsAt.Equal(accepted.EndsAt) || fresh.PolicyVersion != accepted.PolicyVersion {
			return postgres.Result{}, ErrQuote
		}
		ids := []string{}
		for _, v := range accepted.Services {
			ids = append(ids, v.ID)
		}
		if strings.Join(ids, ",") != strings.Join(in.Quote.ServiceIDs, ",") {
			return postgres.Result{}, ErrQuote
		}
		if fresh.ApprovalRequired {
			return postgres.Result{}, ErrApprovalRequired
		}
		if !s.MockPayments && !s.RealPayments && fresh.DueNow != "0" {
			return postgres.Result{}, ErrPayment
		}
		var name string
		var encrypted []byte
		if e = tx.QueryRow(ctx, `SELECT name,phone_cipher FROM customers WHERE id=$1`, customer).Scan(&name, &encrypted); e != nil {
			return postgres.Result{}, ErrMissing
		}
		if strings.TrimSpace(name) == "" {
			return postgres.Result{}, ErrCustomerName
		}
		phone, e := s.Identity.ReadContact(encrypted)
		if e != nil {
			return postgres.Result{}, e
		}
		pk, cipher, e := s.Identity.ProtectContact(phone)
		if e != nil {
			return postgres.Result{}, e
		}
		var archived bool
		e = tx.QueryRow(ctx, `SELECT id,archived FROM shop_clients WHERE business_id=$1 AND phone_key=$2`, w.ID, pk).Scan(&clientID, &archived)
		if errors.Is(e, pgx.ErrNoRows) {
			clientID = identity.NewID("cli")
			_, e = tx.Exec(ctx, `INSERT INTO shop_clients(id,business_id,name,phone_key,phone_cipher) VALUES($1,$2,$3,$4,$5)`, clientID, w.ID, name, pk, cipher)
		}
		if e != nil {
			return postgres.Result{}, e
		}
		if archived {
			return postgres.Result{}, ErrBookingUnavailable
		}
		var activeHolds int
		if e = tx.QueryRow(ctx, `SELECT count(*) FROM appointments WHERE customer_id=$1 AND status='held'`, customer).Scan(&activeHolds); e != nil {
			return postgres.Result{}, e
		}
		if activeHolds >= 3 {
			return postgres.Result{}, ErrBookingUnavailable
		}
		id, expiry, e := s.insertBookingHold(ctx, tx, customer, clientID, quoteKey, accepted, now.Add(5*time.Minute))
		if e != nil {
			return postgres.Result{}, e
		}
		if e = (offers.Store{DB: s.DB, Identity: s.Identity}).Reserve(ctx, tx, id, w.ID, clientID, pricing.Pricing, pricing.Facts); e != nil {
			return postgres.Result{}, e
		}
		if s.SchedulingOnly {
			if e = confirmSchedule(ctx, tx, w, id, accepted); e != nil {
				return postgres.Result{}, e
			}
			if e = customerEvent(ctx, tx, customer, w.ID, "booking.confirmed", id); e != nil {
				return postgres.Result{}, e
			}
			b, e := bookingRead(ctx, tx, customer, id)
			return customerResult(b, e)
		}
		if e = scheduleBookingHoldExpiry(ctx, tx, id, expiry); e != nil {
			return postgres.Result{}, e
		}
		if e = customerEvent(ctx, tx, customer, w.ID, "booking.held", id); e != nil {
			return postgres.Result{}, e
		}
		b, e := bookingRead(ctx, tx, customer, id)
		return customerResult(b, e)
	})
}

// insertBookingHold is the one capacity-write path shared by instant and
// approval booking. Its database exclusion constraints serialize both flows.
func (s Store) insertBookingHold(ctx context.Context, tx pgx.Tx, customer int64, clientID, quoteKey string, quote BookingQuote, expiry time.Time) (string, time.Time, error) {
	id := identity.NewID("apt")
	mode := "none"
	if quote.DueNow != "0" {
		mode = "mock"
		if s.RealPayments {
			mode = "wallet"
		}
	}
	names := make([]string, len(quote.Services))
	for i, v := range quote.Services {
		names[i] = v.Name
	}
	snapshot, err := json.Marshal(quote)
	if err != nil {
		return "", time.Time{}, err
	}
	services, err := json.Marshal(quote.Services)
	if err != nil {
		return "", time.Time{}, err
	}
	_, err = tx.Exec(ctx, `INSERT INTO appointments(id,business_id,client_id,customer_id,service_id,service_name,price_rial,starts_at,ends_at,status,services,checkout,quote_key,hold_expires_at,payment_mode,payment_status) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,'held',$10,$11,$12,$13,$14,'pending')`, id, quote.BusinessID, clientID, customer, quote.Services[0].ID, strings.Join(names, " + "), appointmentPrice(quote.Total), quote.StartsAt, quote.EndsAt, services, snapshot, quoteKey, expiry, mode)
	return id, expiry, overlapError(err)
}

func scheduleBookingHoldExpiry(ctx context.Context, tx pgx.Tx, id string, expiry time.Time) error {
	payload, _ := json.Marshal(map[string]string{"id": id})
	return postgres.Enqueue(ctx, tx, "booking.hold_expire", "expire:"+id, payload, expiry)
}

func (s Store) ConfirmBooking(ctx context.Context, customer int64, key, id, outcome string) (postgres.Result, error) {
	if s.SchedulingOnly {
		return postgres.Result{}, ErrQuote
	}
	if outcome != "success" && outcome != "failure" {
		return postgres.Result{}, ErrInvalid
	}
	if e := s.expireCustomerHolds(ctx, customer); e != nil {
		return postgres.Result{}, e
	}
	body, _ := json.Marshal(map[string]string{"id": id, "outcome": outcome})
	return postgres.Execute(ctx, s.DB, postgres.Command{Realm: "customer", ActorID: strconv.FormatInt(customer, 10), Operation: "booking.confirm", Key: key, Body: body}, func(tx pgx.Tx) (postgres.Result, error) {
		var owner int64
		var biz string
		if e := tx.QueryRow(ctx, `SELECT b.owner_id,b.id FROM appointments a JOIN businesses b ON b.id=a.business_id WHERE a.id=$1 AND a.customer_id=$2`, id, customer).Scan(&owner, &biz); errors.Is(e, pgx.ErrNoRows) {
			return postgres.Result{}, ErrMissing
		} else if e != nil {
			return postgres.Result{}, e
		}
		if _, e := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, fmt.Sprintf("shop:%d", owner)); e != nil {
			return postgres.Result{}, e
		}
		w, e := read(ctx, tx, owner, true)
		if e != nil {
			return postgres.Result{}, e
		}
		var locked string
		if e = tx.QueryRow(ctx, `SELECT id FROM appointments WHERE id=$1 AND customer_id=$2 FOR UPDATE`, id, customer).Scan(&locked); e != nil {
			return postgres.Result{}, ErrMissing
		}
		b, e := bookingRead(ctx, tx, customer, id)
		if e != nil {
			return postgres.Result{}, e
		}
		if b.Status == "confirmed" || b.Status == "in_progress" || b.Status == "completed" {
			return customerResult(b, nil)
		}
		var now time.Time
		if e = tx.QueryRow(ctx, `SELECT clock_timestamp()`).Scan(&now); e != nil {
			return postgres.Result{}, e
		}
		if b.Status != "held" || b.HoldExpiresAt == nil || !b.HoldExpiresAt.After(now) || !w.Published {
			return postgres.Result{}, ErrExpired
		}
		if b.PaymentMode == "wallet" {
			return postgres.Result{}, ErrPayment
		}
		if b.PaymentMode == "mock" && !s.MockPayments {
			return postgres.Result{}, ErrPayment
		}
		status, payment := "confirmed", "none"
		if b.PaymentMode == "mock" {
			payment = "simulated_succeeded"
		}
		if outcome == "failure" {
			status = "pending"
			payment = "failed"
		}
		if outcome == "success" {
			if e = (offers.Store{DB: s.DB, Identity: s.Identity}).ValidateReservation(ctx, tx, id); e != nil {
				return postgres.Result{}, e
			}
		}
		_, e = tx.Exec(ctx, `UPDATE appointments SET status=$3,payment_status=$4,hold_expires_at=NULL,version=version+1 WHERE id=$1 AND customer_id=$2`, id, customer, status, payment)
		if e != nil {
			return postgres.Result{}, e
		}
		if e = customerEvent(ctx, tx, customer, biz, "booking."+status, id); e != nil {
			return postgres.Result{}, e
		}
		b, e = bookingRead(ctx, tx, customer, id)
		return customerResult(b, e)
	})
}

// A keyed address digest provides bounded anonymous preview access without storing IPs.
func (s Store) PublicBookingRate(ctx context.Context, address string) (bool, error) {
	return s.bookingRate(ctx, "public-rate:"+address, 120)
}

func (s Store) bookingRate(ctx context.Context, scope string, limit int) (bool, error) {
	key := s.Identity.SignBookingQuote([]byte(scope))
	var count int
	e := s.DB.QueryRow(ctx, `WITH cleanup AS (DELETE FROM public_booking_rates WHERE (key,window_start) IN (SELECT key,window_start FROM public_booking_rates WHERE window_start<clock_timestamp()-interval '2 minutes' ORDER BY window_start LIMIT 100 FOR UPDATE SKIP LOCKED)) INSERT INTO public_booking_rates(key,window_start) VALUES($1,date_trunc('minute',clock_timestamp())) ON CONFLICT(key,window_start) DO UPDATE SET requests=public_booking_rates.requests+1 RETURNING requests`, []byte(key)).Scan(&count)
	return count <= limit, e
}
