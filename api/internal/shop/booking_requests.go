package shop

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/offers"
	"vaghty.com/barbers/internal/postgres"
)

var (
	ErrApprovalRequired  = errors.New("booking.approval_required")
	ErrApprovalPromotion = errors.New("booking.approval_promotion")
	ErrRequestClosed     = errors.New("booking_request.closed")
	ErrRequestRevision   = errors.New("booking_request.revision_changed")
	ErrRequestLimit      = errors.New("booking_request.limit")
)

type RequestRevisionError struct{ Version, Revision int64 }

func (e RequestRevisionError) Error() string { return ErrRequestRevision.Error() }
func (e RequestRevisionError) Unwrap() error { return ErrRequestRevision }

type BookingRequestInput struct {
	CheckoutInput
	Note string `json:"note,omitempty"`
}
type BookingRequestAction struct {
	Action   string `json:"action"`
	Version  int64  `json:"version"`
	Revision int64  `json:"revision,omitempty"`
	Date     string `json:"date,omitempty"`
	Start    string `json:"start,omitempty"`
	Total    string `json:"total_rial,omitempty"`
	Duration int    `json:"duration_minutes,omitempty"`
	Deposit  string `json:"deposit_rial,omitempty"`
}
type BookingRequestCommand struct {
	ID        string `json:"id"`
	Version   int64  `json:"version"`
	BookingID string `json:"booking_id,omitempty"`
}
type BookingRequestEvent struct {
	State     string    `json:"state"`
	Version   int64     `json:"version"`
	Revision  int64     `json:"revision"`
	Actor     string    `json:"actor"`
	Created   time.Time `json:"created_at"`
	BookingID string    `json:"booking_id,omitempty"`
}
type BookingRequest struct {
	BookingRequestCommand
	Kind         string                     `json:"kind,omitempty"`
	State        string                     `json:"state"`
	Attachments  []BookingRequestAttachment `json:"attachments,omitempty"`
	Revision     int64                      `json:"revision"`
	Expires      time.Time                  `json:"expires_at"`
	Quote        BookingQuote               `json:"quote"`
	Proposal     *BookingQuote              `json:"proposal,omitempty"`
	CustomerName string                     `json:"customer_name,omitempty"`
	Note         string                     `json:"note,omitempty"`
	Timeline     []BookingRequestEvent      `json:"timeline"`
}
type BookingRequestPage struct {
	Items []BookingRequest `json:"items"`
	Next  string           `json:"next_cursor"`
}
type requestRow struct {
	BookingRequest
	Customer int64
	Owner    int64
	Business string
	Answers  []byte
	Cipher   []byte
	Now      time.Time
}

func approvalRequired(services []Service) bool {
	for _, service := range services {
		if service.ApprovalRequired {
			return true
		}
	}
	return false
}

func (s Store) requestDeadline(now, start time.Time) time.Time {
	ttl := s.BookingRequestTTL
	if ttl == 0 {
		ttl = 24 * time.Hour
	}
	return minTime(now.Add(ttl), start)
}

func minTime(a, b time.Time) time.Time {
	if a.Before(b) {
		return a
	}
	return b
}

func serviceIDs(q BookingQuote) []string {
	ids := make([]string, len(q.Services))
	for i, service := range q.Services {
		ids[i] = service.ID
	}
	return ids
}

func bookingRequestResult(r BookingRequestCommand) (postgres.Result, error) {
	raw, e := json.Marshal(r)
	return postgres.Result{Status: 200, Body: raw}, e
}

func bookingRequestSchedule(ctx context.Context, tx pgx.Tx, id string, version int64, deadline time.Time) error {
	payload, _ := json.Marshal(BookingRequestCommand{ID: id, Version: version})
	return postgres.Enqueue(ctx, tx, "booking.request_expire", fmt.Sprintf("booking:request:%s:%d", id, version), payload, deadline)
}

func (s Store) ExpireBookingRequestJob(ctx context.Context, job *postgres.Job) error {
	var in BookingRequestCommand
	if err := json.Unmarshal(job.Payload, &in); err != nil {
		return err
	}
	_, err := s.DB.Exec(ctx, `UPDATE booking_requests
   SET state='expired',version=version+1
   WHERE id=$1 AND version=$2 AND state IN ('requested','offered','payment_failed_retryable') AND expires_at<=clock_timestamp()`, in.ID, in.Version)
	return err
}

func readBookingRequest(ctx context.Context, q query, realm string, actor int64, business, id string, lock bool) (requestRow, error) {
	var out requestRow
	var proposal []byte
	suffix := ""
	if lock {
		suffix = " FOR UPDATE OF r"
	}
	e := q.QueryRow(ctx, `SELECT r.id,r.version,r.kind,r.state,r.revision,r.expires_at,r.requested_quote,
 p.quote,COALESCE(r.booking_id,''),r.note_cipher,r.tattoo_answers_cipher,r.business_id,r.customer_id,b.owner_id,
 CASE WHEN $2='provider' THEN c.name ELSE '' END,clock_timestamp()
 FROM booking_requests r JOIN businesses b ON b.id=r.business_id JOIN customers c ON c.id=r.customer_id
 LEFT JOIN booking_request_proposals p ON p.request_id=r.id AND p.revision=r.revision
 WHERE r.id=$1 AND ($4='' OR r.business_id=$4)
 AND (($2='customer' AND r.customer_id=$3) OR ($2='provider' AND b.owner_id=$3))`+suffix, id, realm, actor, business).Scan(
		&out.ID, &out.Version, &out.Kind, &out.State, &out.Revision, &out.Expires, &out.Quote,
		&proposal, &out.BookingID, &out.Cipher, &out.Answers, &out.Business, &out.Customer, &out.Owner, &out.CustomerName, &out.Now)
	if errors.Is(e, pgx.ErrNoRows) {
		return out, ErrMissing
	}
	if e != nil {
		return out, e
	}
	if len(proposal) > 0 {
		out.Proposal = &BookingQuote{}
		e = json.Unmarshal(proposal, out.Proposal)
	}
	return out, e
}

func projectRequestState(r *requestRow) {
	if (r.State == "requested" || r.State == "offered" || r.State == "payment_failed_retryable") && !r.Expires.After(r.Now) {
		r.State = "expired"
	}
}

func (s Store) GetBookingRequest(ctx context.Context, realm string, actor int64, business, id string) (BookingRequest, error) {
	// Read-path cleanup is scoped to the very attempt this actor can see.
	_, err := s.DB.Exec(ctx, `UPDATE appointments a SET status='cancelled',hold_expires_at=NULL,version=a.version+1
    FROM booking_requests r JOIN businesses b ON b.id=r.business_id
    WHERE a.id=r.booking_id AND r.id=$1 AND ($4='' OR r.business_id=$4)
      AND (($2='customer' AND r.customer_id=$3) OR ($2='provider' AND b.owner_id=$3))
      AND a.status='held' AND a.hold_expires_at<=clock_timestamp()`, id, realm, actor, business)
	if err != nil {
		return BookingRequest{}, err
	}
	tx, e := s.DB.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if e != nil {
		return BookingRequest{}, e
	}
	defer tx.Rollback(ctx)
	r, e := readBookingRequest(ctx, tx, realm, actor, business, id, false)
	if e != nil {
		return r.BookingRequest, e
	}
	projectRequestState(&r)
	if len(r.Cipher) > 0 {
		r.Note, e = s.Identity.ReadClientNote(r.Business, r.ID, r.Cipher)
		if e != nil {
			return BookingRequest{}, e
		}
	}
	if len(r.Answers) > 0 {
		data, err := s.Identity.ReadClientNote(r.Business, "studio:"+r.ID, r.Answers)
		if err != nil {
			return BookingRequest{}, err
		}
		var snap StudioSnapshot
		if err = json.Unmarshal([]byte(data), &snap); err != nil {
			return BookingRequest{}, err
		}
		for _, q := range snap.Form.Questions {
			if v := snap.Submission.Answers[q.ID]; v != "" {
				r.Note += "\n" + q.Label + " — " + v
			}
		}
	}
	r.Timeline = []BookingRequestEvent{}
	rows, e := tx.Query(ctx, `SELECT state,version,revision,actor,created_at,COALESCE(booking_id,'')
 FROM booking_request_history WHERE request_id=$1 ORDER BY version`, id)
	if e != nil {
		return BookingRequest{}, e
	}
	defer rows.Close()
	for rows.Next() {
		var item BookingRequestEvent
		if e = rows.Scan(&item.State, &item.Version, &item.Revision, &item.Actor, &item.Created, &item.BookingID); e != nil {
			return BookingRequest{}, e
		}
		r.Timeline = append(r.Timeline, item)
	}
	if e = rows.Err(); e != nil {
		return BookingRequest{}, e
	}
	rows.Close()
	if r.Kind == CustomBookingKind {
		attachments, err := tx.Query(ctx, `SELECT id,mime,size_bytes FROM booking_request_attachments WHERE request_id=$1 ORDER BY position`, r.ID)
		if err != nil {
			return BookingRequest{}, err
		}
		values, err := pgx.CollectRows(attachments, pgx.RowToStructByPos[BookingRequestAttachment])
		if err != nil {
			return BookingRequest{}, err
		}
		r.Attachments = values
	}
	if e = tx.Commit(ctx); e != nil {
		return BookingRequest{}, e
	}
	return r.BookingRequest, nil
}

// List omits private notes and timeline details; use an owner-scoped detail read.
func (s Store) ListBookingRequests(ctx context.Context, realm string, actor int64, after string) (BookingRequestPage, error) {
	return s.listBookingRequests(ctx, realm, actor, after, false)
}

func (s Store) ListPendingCustomBookingRequests(ctx context.Context, provider int64) (BookingRequestPage, error) {
	return s.listBookingRequests(ctx, "provider", provider, "", true)
}

func (s Store) listBookingRequests(ctx context.Context, realm string, actor int64, after string, pendingCustom bool) (BookingRequestPage, error) {
	out := BookingRequestPage{Items: []BookingRequest{}}
	if len(after) > 128 {
		return out, ErrInvalid
	}
	var e error
	if !pendingCustom {
		if realm == "provider" {
			e = s.expireProviderHolds(ctx, actor)
		} else {
			e = s.expireCustomerHolds(ctx, actor)
		}
	}
	if e != nil {
		return out, e
	}
	rows, e := s.DB.Query(ctx, `SELECT r.id,r.version,r.kind,r.state,r.revision,r.expires_at,r.requested_quote,p.quote,
 COALESCE(r.booking_id,''),CASE WHEN $1='provider' THEN c.name ELSE '' END,clock_timestamp()
 FROM booking_requests r JOIN businesses b ON b.id=r.business_id JOIN customers c ON c.id=r.customer_id
 LEFT JOIN booking_request_proposals p ON p.request_id=r.id AND p.revision=r.revision
 WHERE (($1='customer' AND r.customer_id=$2) OR ($1='provider' AND b.owner_id=$2))
 AND (NOT $4 OR (r.kind='custom' AND r.state='requested' AND r.expires_at>clock_timestamp()))
 AND ($3='' OR EXISTS(SELECT 1 FROM booking_requests cursor WHERE cursor.id=$3 AND
 (($1='customer' AND cursor.customer_id=$2) OR ($1='provider' AND cursor.business_id=r.business_id))
 AND (r.created_at,r.id)<(cursor.created_at,cursor.id)))
 ORDER BY r.created_at DESC,r.id DESC LIMIT 21`, realm, actor, after, pendingCustom)
	if e != nil {
		return out, e
	}
	defer rows.Close()
	for rows.Next() {
		var r requestRow
		var proposal []byte
		if e = rows.Scan(&r.ID, &r.Version, &r.Kind, &r.State, &r.Revision, &r.Expires, &r.Quote, &proposal, &r.BookingID, &r.CustomerName, &r.Now); e != nil {
			return out, e
		}
		projectRequestState(&r)
		if len(proposal) > 0 {
			r.Proposal = &BookingQuote{}
			if e = json.Unmarshal(proposal, r.Proposal); e != nil {
				return out, e
			}
		}
		r.Timeline = []BookingRequestEvent{}
		out.Items = append(out.Items, r.BookingRequest)
	}
	if len(out.Items) > 20 {
		out.Items = out.Items[:20]
		out.Next = out.Items[19].ID
	}
	return out, rows.Err()
}

func lockShop(ctx context.Context, tx pgx.Tx, owner int64) error {
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, fmt.Sprintf("shop:%d", owner))
	return err
}
func lockCustomerBookings(ctx context.Context, tx pgx.Tx, customer int64) error {
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, fmt.Sprintf("customer-booking:%d", customer))
	return err
}

func ensureOpenRequestSlot(ctx context.Context, tx pgx.Tx, customer int64, q BookingQuote) error {
	var unavailable bool
	e := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM appointments
 WHERE (business_id=$1 OR customer_id=$2) AND starts_at<$4 AND ends_at>$3
 AND status IN ('held','confirmed','in_progress','completed')
 AND (status<>'held' OR hold_expires_at>clock_timestamp()))`, q.BusinessID, customer, q.StartsAt, q.EndsAt).Scan(&unavailable)
	if e == nil && unavailable {
		return ErrConflict
	}
	return e
}

func (s Store) CreateBookingRequest(ctx context.Context, customer int64, key string, in BookingRequestInput) (postgres.Result, error) {
	note := strings.TrimSpace(in.Note)
	if !validText(note, 300, false) {
		return postgres.Result{}, ErrInvalid
	}
	if in.Quote.OfferID != "" || in.Quote.Prepayment != "" {
		return postgres.Result{}, ErrApprovalPromotion
	}
	accepted, e := s.decodeQuote(in.QuoteToken)
	if e != nil {
		return postgres.Result{}, e
	}
	business, _, _, e := s.ResolveSite(ctx, in.Username)
	if e != nil {
		return postgres.Result{}, e
	}
	if accepted.BusinessID != business || (in.ExpectedBusinessID != "" && business != in.ExpectedBusinessID) {
		return postgres.Result{}, ErrMissing
	}
	body, _ := json.Marshal(struct {
		Input      CheckoutInput
		Business   string
		NoteDigest string
	}{in.CheckoutInput, business, s.Identity.ClientNoteDigest(note)})
	return postgres.Execute(ctx, s.DB, postgres.Command{Realm: "customer", ActorID: strconv.FormatInt(customer, 10), Operation: "booking.request.create", Key: key, Body: body}, func(tx pgx.Tx) (postgres.Result, error) {
		if e = lockCustomerBookings(ctx, tx, customer); e != nil {
			return postgres.Result{}, e
		}
		var owner int64
		e = tx.QueryRow(ctx, `SELECT owner_id FROM businesses WHERE id=$1 AND published`, business).Scan(&owner)
		if errors.Is(e, pgx.ErrNoRows) {
			return postgres.Result{}, ErrMissing
		}
		if e != nil {
			return postgres.Result{}, e
		}
		if e = lockShop(ctx, tx, owner); e != nil {
			return postgres.Result{}, e
		}
		w, e := read(ctx, tx, owner, true)
		if e != nil {
			return postgres.Result{}, e
		}
		if !w.Published {
			return postgres.Result{}, ErrMissing
		}
		if in.ExpectedBusinessID != "" {
			ok, e := activeTenantAdmission(ctx, tx, business)
			if e != nil {
				return postgres.Result{}, e
			}
			if !ok {
				return postgres.Result{}, ErrMissing
			}
		}
		var now time.Time
		if e = tx.QueryRow(ctx, "SELECT clock_timestamp()").Scan(&now); e != nil {
			return postgres.Result{}, e
		}
		if s.SchedulingOnly {
			if e = schedulingAccess(ctx, tx, w, false); e != nil {
				return postgres.Result{}, e
			}
		}
		fresh, e := s.makeQuote(w, in.Quote, now)
		if e != nil {
			return postgres.Result{}, e
		}
		if !fresh.ApprovalRequired || !accepted.ApprovalRequired || !accepted.ExpiresAt.After(now) ||
			!reflect.DeepEqual(fresh.Services, accepted.Services) || fresh.Total != accepted.Total || fresh.Deposit != accepted.Deposit ||
			!fresh.StartsAt.Equal(accepted.StartsAt) || !fresh.EndsAt.Equal(accepted.EndsAt) || fresh.PolicyVersion != accepted.PolicyVersion ||
			accepted.AppliedOffer != nil || (accepted.CustomerKey != "" && accepted.CustomerKey != s.Identity.SignBookingQuote([]byte(fmt.Sprintf("offers.customer:%d", customer)))) {
			return postgres.Result{}, ErrQuote
		}
		var name string
		if e = tx.QueryRow(ctx, `SELECT name FROM customers WHERE id=$1`, customer).Scan(&name); e != nil {
			return postgres.Result{}, e
		}
		if strings.TrimSpace(name) == "" {
			return postgres.Result{}, ErrCustomerName
		}
		if _, e = (offers.Store{DB: s.DB, Identity: s.Identity}).EnsureCustomerClient(ctx, tx, business, customer); e != nil {
			return postgres.Result{}, e
		}
		if e = ensureOpenRequestSlot(ctx, tx, customer, fresh); e != nil {
			return postgres.Result{}, e
		}
		// Serialize under the customer lock. Existing nonterminal requests at a
		// business are returned instead of multiplying the same request on repair.
		var existing BookingRequestCommand
		e = tx.QueryRow(ctx, `SELECT id,version FROM booking_requests WHERE business_id=$1 AND customer_id=$2
  AND state IN ('requested','offered') AND expires_at>clock_timestamp()
  AND requested_quote->'services'=$3::jsonb AND requested_quote->>'date'=$4 AND requested_quote->>'start'=$5 LIMIT 1`,
			business, customer, fresh.Services, fresh.Date, fresh.Start).Scan(&existing.ID, &existing.Version)
		if e == nil {
			return bookingRequestResult(existing)
		}
		if !errors.Is(e, pgx.ErrNoRows) {
			return postgres.Result{}, e
		}
		var count int
		if e = tx.QueryRow(ctx, `SELECT COUNT(*) FROM booking_requests WHERE customer_id=$1 AND created_at>clock_timestamp()-interval '1 hour'`, customer).Scan(&count); e != nil {
			return postgres.Result{}, e
		}
		if count >= 10 {
			return postgres.Result{}, ErrRequestLimit
		}
		id := identity.NewID("breq")
		var cipher []byte
		if note != "" {
			cipher, e = s.Identity.ProtectClientNote(business, id, note)
			if e != nil {
				return postgres.Result{}, e
			}
		}
		deadline := s.requestDeadline(now, fresh.StartsAt)
		fresh.ExpiresAt = deadline
		if _, e = tx.Exec(ctx, `INSERT INTO booking_requests(id,business_id,customer_id,requested_quote,note_cipher,expires_at) VALUES($1,$2,$3,$4,$5,$6)`, id, business, customer, fresh, cipher, deadline); e != nil {
			return postgres.Result{}, e
		}
		if e = bookingRequestSchedule(ctx, tx, id, 1, deadline); e != nil {
			return postgres.Result{}, e
		}
		return bookingRequestResult(BookingRequestCommand{ID: id, Version: 1})
	})
}

func (s Store) RespondBookingRequest(ctx context.Context, realm string, actor int64, business, id, key string, in BookingRequestAction) (postgres.Result, error) {
	if in.Version <= 0 || in.Revision < 0 ||
		(in.Action != "offer" && (in.Total != "" || in.Duration != 0 || in.Deposit != "")) ||
		(in.Action != "offer" && in.Action != "accept" && (in.Date != "" || in.Start != "")) {
		return postgres.Result{}, ErrInvalid
	}
	switch realm {
	case "provider":
		if in.Action != "offer" && in.Action != "decline" {
			return postgres.Result{}, ErrInvalid
		}
	case "customer":
		if in.Action != "accept" && in.Action != "decline" && in.Action != "cancel" {
			return postgres.Result{}, ErrInvalid
		}
	default:
		return postgres.Result{}, ErrInvalid
	}
	// Avoid request->appointment locks while expiry/capture uses
	// appointment->request. A new accepted attempt only inserts a new booking.
	initial, e := readBookingRequest(ctx, s.DB, realm, actor, business, id, false)
	if e != nil {
		return postgres.Result{}, e
	}
	if initial.Kind != CustomBookingKind && (in.Duration != 0 || in.Deposit != "" || (in.Action == "accept" && (in.Date != "" || in.Start != ""))) {
		return postgres.Result{}, ErrInvalid
	}
	if in.Action == "accept" {
		if e = s.expireCustomerHolds(ctx, actor); e != nil {
			return postgres.Result{}, e
		}
		if e = s.expireBusinessHolds(ctx, initial.Business); e != nil {
			return postgres.Result{}, e
		}
	}
	body, _ := json.Marshal(struct {
		ID, Business string
		Action       BookingRequestAction
	}{id, initial.Business, in})
	c := postgres.Command{Realm: realm, ActorID: strconv.FormatInt(actor, 10), Operation: "booking.request.respond", Key: key, Body: body}
	// Re-check the current authorized relationship even on cached replay.
	c.Authorize = func(tx pgx.Tx) error {
		_, e := readBookingRequest(ctx, tx, realm, actor, business, id, false)
		return e
	}
	return postgres.Execute(ctx, s.DB, c, func(tx pgx.Tx) (postgres.Result, error) {
		if realm == "customer" {
			if e := lockCustomerBookings(ctx, tx, actor); e != nil {
				return postgres.Result{}, e
			}
		}
		if e := lockShop(ctx, tx, initial.Owner); e != nil {
			return postgres.Result{}, e
		}
		w, e := read(ctx, tx, initial.Owner, true)
		if e != nil {
			return postgres.Result{}, e
		}
		r, e := readBookingRequest(ctx, tx, realm, actor, business, id, true)
		if e != nil {
			return postgres.Result{}, e
		}
		if w.ID != r.Business || r.Owner != initial.Owner {
			return postgres.Result{}, ErrMissing
		}
		if r.Version != in.Version || (realm == "customer" && (in.Action == "accept" || in.Action == "decline") && r.Revision != in.Revision) {
			return postgres.Result{}, RequestRevisionError{r.Version, r.Revision}
		}
		projectRequestState(&r)
		if w.BusinessType == "tattoo" && (in.Action == "offer" || in.Action == "accept") && len(r.Answers) == 0 {
			return postgres.Result{}, ErrBookingUnavailable
		}
		switch in.Action {
		case "offer":
			if s.SchedulingOnly {
				if e = schedulingAccess(ctx, tx, w, false); e != nil {
					return postgres.Result{}, e
				}
			}
			if (r.State != "requested" && r.State != "offered" && r.State != "payment_failed_retryable") || !w.Published {
				return postgres.Result{}, ErrRequestClosed
			}
			return s.offerBookingRequest(ctx, tx, r, w, in)
		case "accept":
			if r.State != "offered" || r.Proposal == nil || !w.Published {
				return postgres.Result{}, ErrRequestClosed
			}
			if business != "" {
				ok, e := activeTenantAdmission(ctx, tx, business)
				if e != nil {
					return postgres.Result{}, e
				}
				if !ok {
					return postgres.Result{}, ErrMissing
				}
			}
			return s.acceptBookingRequest(ctx, tx, r, w, in)
		case "cancel":
			if r.State != "requested" && r.State != "offered" && r.State != "payment_failed_retryable" {
				return postgres.Result{}, ErrRequestClosed
			}
			return finishBookingRequest(ctx, tx, r, "cancelled")
		case "decline":
			if r.State != "offered" && (realm != "provider" || (r.State != "requested" && r.State != "payment_failed_retryable")) {
				return postgres.Result{}, ErrRequestClosed
			}
			return finishBookingRequest(ctx, tx, r, "declined")
		}
		return postgres.Result{}, ErrInvalid
	})
}

func finishBookingRequest(ctx context.Context, tx pgx.Tx, r requestRow, state string) (postgres.Result, error) {
	if _, e := tx.Exec(ctx, `UPDATE booking_requests SET state=$2,version=version+1 WHERE id=$1`, r.ID, state); e != nil {
		return postgres.Result{}, e
	}
	r.Version++
	return bookingRequestResult(r.BookingRequestCommand)
}

func (s Store) offerBookingRequest(ctx context.Context, tx pgx.Tx, r requestRow, w Workspace, in BookingRequestAction) (postgres.Result, error) {
	if r.Revision >= 20 {
		return postgres.Result{}, ErrRequestLimit
	}
	if r.Kind == CustomBookingKind {
		quote, err := s.customProposal(ctx, tx, r, w, in)
		if err != nil {
			return postgres.Result{}, err
		}
		return persistBookingProposal(ctx, tx, r, quote)
	}
	previous := r.Quote
	if r.Proposal != nil {
		previous = *r.Proposal
	}
	date, start := in.Date, in.Start
	if date == "" {
		date = previous.Date
	}
	if start == "" {
		start = previous.Start
	}
	quote, e := s.makeQuote(w, QuoteInput{ServiceIDs: serviceIDs(r.Quote), Date: date, Start: start}, r.Now)
	if e != nil {
		return postgres.Result{}, e
	}
	if e = ensureOpenRequestSlot(ctx, tx, r.Customer, quote); e != nil {
		return postgres.Result{}, e
	}
	if in.Total == "" && previous.Original != "" && reflect.DeepEqual(previous.Services, quote.Services) {
		in.Total = previous.Total
	}
	if in.Total != "" {
		total, e := strconv.ParseInt(in.Total, 10, 64)
		listed, _ := strconv.ParseInt(quote.Total, 10, 64)
		if e != nil || total < 0 || total > listed || total%10 != 0 || strconv.FormatInt(total, 10) != in.Total {
			return postgres.Result{}, ErrInvalid
		}
		dep, _ := strconv.ParseInt(quote.Deposit, 10, 64)
		quote.Original = quote.Total
		quote.Total = in.Total
		quote.Discount = strconv.FormatInt(listed-total, 10)
		deposit := min(dep, total)
		quote.Deposit = strconv.FormatInt(deposit, 10)
		quote.Prepayment = quote.Deposit
		quote.DueNow = quote.Deposit
		quote.Remaining = strconv.FormatInt(total-deposit, 10)
	}
	if quote.DueNow != "0" && !s.RealPayments && !s.MockPayments {
		return postgres.Result{}, ErrPayment
	}
	deadline := s.requestDeadline(r.Now, quote.StartsAt)
	quote.ExpiresAt = deadline
	return persistBookingProposal(ctx, tx, r, quote)
}

func persistBookingProposal(ctx context.Context, tx pgx.Tx, r requestRow, quote BookingQuote) (postgres.Result, error) {
	deadline := quote.ExpiresAt
	revision := r.Revision + 1
	var e error
	if _, e = tx.Exec(ctx, `INSERT INTO booking_request_proposals(request_id,revision,quote,expires_at) VALUES($1,$2,$3,$4)`, r.ID, revision, quote, deadline); e != nil {
		return postgres.Result{}, e
	}
	if _, e = tx.Exec(ctx, `UPDATE booking_requests SET state='offered',expires_at=$2,version=version+1,revision=$3,booking_id=NULL WHERE id=$1`, r.ID, deadline, revision); e != nil {
		return postgres.Result{}, e
	}
	r.Version++
	r.BookingID = ""
	if e = bookingRequestSchedule(ctx, tx, r.ID, r.Version, deadline); e != nil {
		return postgres.Result{}, e
	}
	return bookingRequestResult(r.BookingRequestCommand)
}

func (s Store) acceptBookingRequest(ctx context.Context, tx pgx.Tx, r requestRow, w Workspace, in BookingRequestAction) (postgres.Result, error) {
	offer := *r.Proposal
	if s.SchedulingOnly && (offer.PolicyVersion != schedulingVersion || offer.DueNow != "0") {
		return postgres.Result{}, ErrQuote
	}
	if !offer.ExpiresAt.After(r.Now) {
		return postgres.Result{}, ErrRequestClosed
	}
	if r.Kind == CustomBookingKind {
		if w.Document.Address != offer.Address || w.ID != offer.BusinessID {
			return postgres.Result{}, ErrQuote
		}
		if offer.Date == "" {
			if err := customSelectTime(&offer, w, in.Date, in.Start, r.Now); err != nil {
				return postgres.Result{}, err
			}
		} else {
			if in.Date != "" || in.Start != "" {
				return postgres.Result{}, ErrInvalid
			}
			frozenEnd := offer.EndsAt
			if err := customSelectTime(&offer, w, offer.Date, offer.Start, r.Now); err != nil {
				return postgres.Result{}, err
			}
			if !offer.EndsAt.Equal(frozenEnd) {
				return postgres.Result{}, ErrQuote
			}
		}
	} else {
		fresh, err := s.makeQuote(w, QuoteInput{ServiceIDs: serviceIDs(offer), Date: offer.Date, Start: offer.Start}, r.Now)
		if err != nil {
			return postgres.Result{}, err
		}
		if !reflect.DeepEqual(fresh.Services, offer.Services) || !fresh.EndsAt.Equal(offer.EndsAt) || fresh.PolicyVersion != offer.PolicyVersion || fresh.Address != offer.Address {
			return postgres.Result{}, ErrQuote
		}
	}
	var e error
	if e = ensureOpenRequestSlot(ctx, tx, r.Customer, offer); e != nil {
		return postgres.Result{}, e
	}
	var holds int
	if e = tx.QueryRow(ctx, `SELECT COUNT(*) FROM appointments WHERE customer_id=$1 AND status='held' AND hold_expires_at>clock_timestamp()`, r.Customer).Scan(&holds); e != nil {
		return postgres.Result{}, e
	}
	if holds >= 3 {
		return postgres.Result{}, ErrBookingUnavailable
	}
	client, e := (offers.Store{DB: s.DB, Identity: s.Identity}).EnsureCustomerClient(ctx, tx, r.Business, r.Customer)
	if e != nil {
		return postgres.Result{}, e
	}
	if offer.DueNow != "0" && !s.RealPayments && !s.MockPayments {
		return postgres.Result{}, ErrPayment
	}
	// Lock the time for no longer than the ordinary short checkout lease or
	// the originally offered acceptance deadline, whichever comes first.
	expiry := minTime(minTime(r.Now.Add(5*time.Minute), r.Expires), offer.StartsAt)
	booking, _, e := s.insertBookingHold(ctx, tx, r.Customer, client, fmt.Sprintf("booking-request:%s:%d", r.ID, r.Revision), offer, expiry)
	if e != nil {
		return postgres.Result{}, e
	}
	state := "payment_pending"
	if offer.DueNow == "0" {
		state = "accepted"
	}
	if _, e = tx.Exec(ctx, `UPDATE booking_requests SET state=$3,booking_id=$2,version=version+1 WHERE id=$1`, r.ID, booking, state); e != nil {
		return postgres.Result{}, e
	}
	r.Version++
	if offer.DueNow == "0" {
		// The acceptance itself was an explicit confirmation of these exact terms.
		if s.SchedulingOnly {
			if e = confirmSchedule(ctx, tx, w, booking, offer); e != nil {
				return postgres.Result{}, e
			}
		} else if _, e = tx.Exec(ctx, `UPDATE appointments SET status='confirmed',payment_status='none',hold_expires_at=NULL,version=version+1 WHERE id=$1`, booking); e != nil {
			return postgres.Result{}, e
		}
		r.Version++ // the appointment trigger advanced the request in this transaction
	} else if e = scheduleBookingHoldExpiry(ctx, tx, booking, expiry); e != nil {
		return postgres.Result{}, e
	}
	if e = customerEvent(ctx, tx, r.Customer, r.Business, "booking.request_accepted", booking); e != nil {
		return postgres.Result{}, e
	}
	r.BookingID = booking
	return bookingRequestResult(r.BookingRequestCommand)
}
