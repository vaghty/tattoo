package shop

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/postgres"
)

const (
	CustomBookingKind         = "custom"
	CustomBookingLabel        = "سرویس اختصاصی"
	MaxRequestAttachments     = 5
	MaxRequestAttachmentBytes = 5 << 20 // aggregate, normalized and original
)

type CustomAttachmentInput struct {
	MIME   string
	Data   []byte
	Source [32]byte // hash of the authorized upload before media normalization
}

type BookingRequestAttachment struct {
	ID   string `json:"id"`
	MIME string `json:"mime"`
	Size int    `json:"size_bytes"`
}

type CustomBookingRequestInput struct {
	Brief              string
	Username, Note     string
	ExpectedBusinessID string // trusted host, not request payload
	Attachments        []CustomAttachmentInput
}

func customSnapshot(w Workspace, deadline time.Time) BookingQuote {
	return BookingQuote{BusinessID: w.ID, Username: w.Username, BusinessName: w.Document.Name, Address: w.Document.Address, WorkspaceVersion: w.Version, ExpiresAt: deadline, Services: []Service{}, PolicyVersion: "free-wallet-v1"}
}

func (s Store) CreateCustomBookingRequest(ctx context.Context, customer int64, key string, in CustomBookingRequestInput) (postgres.Result, error) {
	// Keep multiline descriptions but reject other control characters.
	note := strings.TrimSpace(strings.ReplaceAll(in.Note, "\r\n", "\n"))
	if !utf8.ValidString(note) || !validText(strings.ReplaceAll(note, "\n", " "), 2000, true) || len(in.Attachments) > MaxRequestAttachments {
		return postgres.Result{}, ErrInvalid
	}
	var size int
	type commitment struct {
		MIME   string
		Source [32]byte
	}
	files := make([]commitment, 0, len(in.Attachments))
	for _, a := range in.Attachments {
		size += len(a.Data)
		if len(a.Data) == 0 || size > MaxRequestAttachmentBytes || (a.MIME != "image/jpeg" && a.MIME != "image/png" && a.MIME != "video/mp4" && a.MIME != "audio/mp4") {
			return postgres.Result{}, ErrInvalid
		}
		if a.Source == ([32]byte{}) {
			a.Source = sha256.Sum256(a.Data)
		}
		files = append(files, commitment{a.MIME, a.Source})
	}
	business, _, _, err := s.ResolveSite(ctx, in.Username)
	if err != nil {
		return postgres.Result{}, err
	}
	if in.ExpectedBusinessID != "" && business != in.ExpectedBusinessID {
		return postgres.Result{}, ErrMissing
	}
	body, _ := json.Marshal(struct {
		Business, NoteDigest string
		Files                []commitment
	}{business, s.Identity.ClientNoteDigest(note + "\x00" + in.Brief), files})
	var owner int64
	c := postgres.Command{Realm: "customer", ActorID: strconv.FormatInt(customer, 10), Operation: "booking.request.custom", Key: key, Body: body}
	c.Authorize = func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `SELECT owner_id FROM businesses WHERE id=$1 AND published`, business).Scan(&owner)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrMissing
		}
		if err != nil {
			return err
		}
		if in.ExpectedBusinessID != "" {
			ok, err := activeTenantAdmission(ctx, tx, business)
			if err != nil {
				return err
			}
			if !ok {
				return ErrMissing
			}
		}
		return nil
	}
	return postgres.Execute(ctx, s.DB, c, func(tx pgx.Tx) (postgres.Result, error) {
		if err := lockCustomerBookings(ctx, tx, customer); err != nil {
			return postgres.Result{}, err
		}
		if err := lockShop(ctx, tx, owner); err != nil {
			return postgres.Result{}, err
		}
		w, err := read(ctx, tx, owner, true)
		if err != nil {
			return postgres.Result{}, err
		}
		var snapshot []byte
		if w.BusinessType == "tattoo" {
			var brief StudioSubmission
			if json.Unmarshal([]byte(in.Brief), &brief) != nil || w.Document.Studio == nil {
				return postgres.Result{}, ErrInvalid
			}
			if brief.Version != w.Document.Studio.Version {
				return postgres.Result{}, ErrStale
			}
			if !w.Document.Studio.accepts(brief, in.Attachments) {
				return postgres.Result{}, ErrInvalid
			}
			snapshot, err = json.Marshal(StudioSnapshot{*w.Document.Studio, brief})
			if err != nil {
				return postgres.Result{}, err
			}
		} else if in.Brief != "" {
			return postgres.Result{}, ErrInvalid
		}
		if s.SchedulingOnly {
			if err = schedulingAccess(ctx, tx, w, true); err != nil {
				return postgres.Result{}, err
			}
		}
		if w.ID != business || !w.Published {
			return postgres.Result{}, ErrMissing
		}
		if in.ExpectedBusinessID != "" {
			ok, err := activeTenantAdmission(ctx, tx, business)
			if err != nil {
				return postgres.Result{}, err
			}
			if !ok {
				return postgres.Result{}, ErrMissing
			}
		}
		var name string
		if err = tx.QueryRow(ctx, `SELECT name FROM customers WHERE id=$1`, customer).Scan(&name); err != nil {
			return postgres.Result{}, err
		}
		if strings.TrimSpace(name) == "" {
			return postgres.Result{}, ErrCustomerName
		}
		// Serialize under the same customer lock as fixed requests. Keep upload
		// volume bounded independently of ordinary booking requests.
		var count int
		if err = tx.QueryRow(ctx, `SELECT COUNT(*) FROM booking_requests WHERE customer_id=$1 AND kind='custom' AND created_at>clock_timestamp()-interval '1 hour'`, customer).Scan(&count); err != nil {
			return postgres.Result{}, err
		}
		if count >= 5 {
			return postgres.Result{}, ErrRequestLimit
		}
		var now time.Time
		if err = tx.QueryRow(ctx, "SELECT clock_timestamp()").Scan(&now); err != nil {
			return postgres.Result{}, err
		}
		deadline := s.customDeadline(now)
		id := identity.NewID("breq")
		noteCipher, err := s.Identity.ProtectClientNote(business, id, note)
		if err != nil {
			return postgres.Result{}, err
		}
		var answers []byte
		if snapshot != nil {
			answers, err = s.Identity.ProtectClientNote(business, "studio:"+id, string(snapshot))
			if err != nil {
				return postgres.Result{}, err
			}
		}
		if _, err = tx.Exec(ctx, `INSERT INTO booking_requests(id,business_id,customer_id,requested_quote,note_cipher,expires_at,kind,tattoo_answers_cipher) VALUES($1,$2,$3,$4,$5,$6,'custom',$7)`, id, business, customer, customSnapshot(w, deadline), noteCipher, deadline, answers); err != nil {
			return postgres.Result{}, err
		}
		for i, a := range in.Attachments {
			aid := identity.NewID("batt")
			protected, err := s.Identity.ProtectBookingAttachment(business, id, aid, a.MIME, a.Data)
			if err != nil {
				return postgres.Result{}, err
			}
			if _, err = tx.Exec(ctx, `INSERT INTO booking_request_attachments(request_id,id,position,mime,size_bytes,payload) VALUES($1,$2,$3,$4,$5,$6)`, id, aid, i, a.MIME, len(a.Data), protected); err != nil {
				return postgres.Result{}, err
			}
		}
		if err = bookingRequestSchedule(ctx, tx, id, 1, deadline); err != nil {
			return postgres.Result{}, err
		}
		return bookingRequestResult(BookingRequestCommand{ID: id, Version: 1})
	})
}

func (s Store) customDeadline(now time.Time) time.Time {
	ttl := s.BookingRequestTTL
	if ttl == 0 {
		ttl = 24 * time.Hour
	}
	return now.Add(ttl)
}

func (s Store) ReadBookingRequestAttachment(ctx context.Context, realm string, actor int64, business, request, file string) (mime string, data []byte, err error) {
	var protected []byte
	var tenant string
	err = s.DB.QueryRow(ctx, `SELECT a.mime,a.payload,r.business_id
 FROM booking_request_attachments a JOIN booking_requests r ON r.id=a.request_id
 JOIN businesses b ON b.id=r.business_id
 WHERE r.id=$1 AND a.id=$2 AND ($5='' OR r.business_id=$5)
 AND (($3='customer' AND r.customer_id=$4) OR ($3='provider' AND b.owner_id=$4))`, request, file, realm, actor, business).Scan(&mime, &protected, &tenant)
	if errors.Is(err, pgx.ErrNoRows) {
		err = ErrMissing
	}
	if err != nil {
		return
	}
	data, err = s.Identity.ReadBookingAttachment(tenant, request, file, mime, protected)
	return
}

func customOfferAmount(raw string) (int64, bool) {
	n, err := strconv.ParseInt(raw, 10, 64)
	return n, err == nil && n >= 0 && n <= 100000000000 && n%10 == 0 && strconv.FormatInt(n, 10) == raw
}

func customSelectTime(q *BookingQuote, w Workspace, date, start string, now time.Time) error {
	d, err := parseDate(date)
	m, ok := minutes(start)
	if err != nil || !ok || m%5 != 0 || q.Duration < 5 || q.Duration > 480 || q.Duration%5 != 0 {
		return ErrInvalid
	}
	from := d.Add(time.Duration(m) * time.Minute)
	to := from.Add(time.Duration(q.Duration) * time.Minute)
	if !from.After(now) || from.After(now.AddDate(0, 0, 180)) || !fits(w.Document, from, to) {
		return ErrConflict
	}
	q.Date, q.Start, q.StartsAt, q.EndsAt = date, start, from, to
	return nil
}

func (s Store) customProposal(ctx context.Context, tx pgx.Tx, r requestRow, w Workspace, in BookingRequestAction) (BookingQuote, error) {
	total, ok := customOfferAmount(in.Total)
	if s.SchedulingOnly {
		ok = in.Total == "" || (ok && total > 0)
	}
	dep := int64(0)
	if !ok || in.Duration < 5 || in.Duration > 480 || in.Duration%5 != 0 {
		return BookingQuote{}, ErrInvalid
	}
	if in.Deposit != "" {
		dep, ok = customOfferAmount(in.Deposit)
		if !ok || dep > total {
			return BookingQuote{}, ErrInvalid
		}
	}
	if dep > 0 && !s.RealPayments && !s.MockPayments {
		return BookingQuote{}, ErrPayment
	}
	q := customSnapshot(w, s.customDeadline(r.Now))
	if s.SchedulingOnly {
		if dep != 0 {
			return BookingQuote{}, ErrInvalid
		}
		q.PolicyVersion = schedulingVersion
	}
	q.Duration = in.Duration
	q.Total = in.Total
	q.Deposit = strconv.FormatInt(dep, 10)
	q.Prepayment, q.DueNow, q.Guarantee = q.Deposit, q.Deposit, "0"
	q.Remaining = strconv.FormatInt(total-dep, 10)
	if q.Total == "" {
		q.Remaining = ""
	}
	q.MockPayment = s.MockPayments
	q.ApprovalRequired = true
	// A snapshot line for accounting and receipts; it is not in the catalogue.
	q.Services = []Service{{ID: r.ID, Name: CustomBookingLabel, Price: q.Total, Duration: q.Duration}}
	if (in.Date == "") != (in.Start == "") {
		return BookingQuote{}, ErrInvalid
	}
	if in.Date != "" {
		if err := customSelectTime(&q, w, in.Date, in.Start, r.Now); err != nil {
			return BookingQuote{}, err
		}
		if err := ensureOpenRequestSlot(ctx, tx, r.Customer, q); err != nil {
			return BookingQuote{}, err
		}
		q.ExpiresAt = minTime(q.ExpiresAt, q.StartsAt)
	}
	return q, nil
}

func (s Store) CustomBookingRequestSlots(ctx context.Context, customer int64, business, id, date string, version, revision int64) (Slots, error) {
	out := Slots{Date: date, Slots: []Interval{}}
	tx, err := s.DB.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return out, err
	}
	defer tx.Rollback(ctx)
	r, err := readBookingRequest(ctx, tx, "customer", customer, business, id, false)
	if err != nil {
		return out, err
	}
	if r.Version != version || r.Revision != revision {
		return out, RequestRevisionError{r.Version, r.Revision}
	}
	if r.Kind != CustomBookingKind || r.State != "offered" || r.Proposal == nil || r.Proposal.Date != "" || !r.Expires.After(r.Now) {
		return out, ErrRequestClosed
	}
	w, err := read(ctx, tx, r.Owner, false)
	if err != nil {
		return out, err
	}
	if w.ID != r.Business || !w.Published {
		return out, ErrMissing
	}
	if w.Document.Address != r.Proposal.Address {
		return out, ErrQuote
	}
	if business != "" {
		ok, e := activeTenantAdmission(ctx, tx, business)
		if e != nil {
			return out, e
		}
		if !ok {
			return out, ErrMissing
		}
	}
	d, err := parseDate(date)
	if err != nil || date < r.Now.In(Tehran).Format("2006-01-02") || d.After(r.Now.AddDate(0, 0, 180)) {
		return out, ErrInvalid
	}
	out.Duration = r.Proposal.Duration
	if out.Duration < 5 || out.Duration > 480 || out.Duration%5 != 0 {
		return out, ErrQuote
	}
	rows, err := tx.Query(ctx, `SELECT starts_at,ends_at FROM appointments
  WHERE (business_id=$1 OR customer_id=$2) AND starts_at<$4 AND ends_at>$3
    AND status IN ('held','confirmed','in_progress','completed')
    AND (status<>'held' OR hold_expires_at>$5)`, r.Business, customer, d, d.AddDate(0, 0, 1), r.Now)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	occupied := []Appointment{}
	for rows.Next() {
		a := Appointment{Status: "confirmed"}
		if err = rows.Scan(&a.Start, &a.End); err != nil {
			return out, err
		}
		occupied = append(occupied, a)
	}
	if err = rows.Err(); err != nil {
		return out, err
	}
	for _, span := range clipFree(free(w.Document, d, occupied), d, r.Now) {
		start, _ := minutes(span.Start)
		end, _ := minutes(span.End)
		for m := ((start + 4) / 5) * 5; m+out.Duration <= end; m += 5 {
			if d.Add(time.Duration(m) * time.Minute).After(r.Now) {
				out.Slots = append(out.Slots, Interval{Start: clock(m), End: clock(m + out.Duration)})
			}
		}
	}
	return out, tx.Commit(ctx)
}
