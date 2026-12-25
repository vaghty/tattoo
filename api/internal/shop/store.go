package shop

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/offers"
	"vaghty.com/barbers/internal/postgres"
)

type Store struct {
	SchedulingOnly    bool
	BookingRequestTTL time.Duration
	DB                *pgxpool.Pool
	RealPayments      bool
	MockPayments      bool
	NotificationMock  bool
	Identity          *identity.Service
}
type query interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

func read(ctx context.Context, q query, actor int64, lock bool) (Workspace, error) {
	w := empty()
	var doc []byte
	suffix := ""
	if lock {
		suffix = " FOR UPDATE"
	}
	e := q.QueryRow(ctx, `SELECT id,version,published,document,username,CASE WHEN business_type='salon' THEN custom_requests_enabled END,COALESCE(business_type,'') FROM businesses WHERE owner_id=$1`+suffix, actor).Scan(&w.ID, &w.Version, &w.Published, &doc, &w.Username, &w.Document.CustomRequestsEnabled, &w.BusinessType)
	if errors.Is(e, pgx.ErrNoRows) {
		return empty(), nil
	}
	if e != nil {
		return w, e
	}
	e = json.Unmarshal(doc, &w.Document)
	return w, e
}
func (s Store) Get(ctx context.Context, actor int64) (Workspace, error) {
	return read(ctx, s.DB, actor, false)
}

// GetAuthenticatedWorkspace reads the ordinary provider's own workspace after
// transport authentication. The Session must come from the trusted provider
// adapter (not request data). Existing owner RLS and the query predicate both
// apply; the scope ends with this single read-only transaction. This is not a
// replacement for the separate authentication or entitlement checks.
func (s Store) GetAuthenticatedWorkspace(ctx context.Context, session identity.Session) (Workspace, error) {
	if session.Realm != "provider" || session.ID == "" || session.Principal < 1 {
		return Workspace{}, identity.ErrSession
	}
	tx, err := s.DB.BeginTx(ctx, pgx.TxOptions{AccessMode: pgx.ReadOnly})
	if err != nil {
		return Workspace{}, err
	}
	defer tx.Rollback(context.Background())
	if err = setProviderSchedulingContext(ctx, tx, session.Principal); err != nil {
		return Workspace{}, err
	}
	out, err := read(ctx, tx, session.Principal, false)
	if err != nil {
		return Workspace{}, err
	}
	if err = tx.Commit(ctx); err != nil {
		return Workspace{}, err
	}
	return out, nil
}
func (s Store) command(ctx context.Context, actor int64, key, op string, input any, fn func(pgx.Tx) (any, error)) (postgres.Result, error) {
	return s.authorizedCommand(ctx, actor, key, op, input, nil, fn)
}

func (s Store) authorizedCommand(ctx context.Context, actor int64, key, op string, input any, authorize func(pgx.Tx) error, fn func(pgx.Tx) (any, error)) (postgres.Result, error) {
	if e := s.expireProviderHolds(ctx, actor); e != nil {
		return postgres.Result{}, e
	}
	body, e := json.Marshal(input)
	if e != nil {
		return postgres.Result{}, e
	}
	result, e := postgres.Execute(ctx, s.DB, postgres.Command{Realm: "provider", ActorID: strconv.FormatInt(actor, 10), Operation: op, Key: key, Body: body, Authorize: authorize}, func(tx pgx.Tx) (postgres.Result, error) {
		// Serialize one business's schedule and configuration, including first creation.
		if _, e := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, fmt.Sprintf("shop:%d", actor)); e != nil {
			return postgres.Result{}, e
		}
		result, e := fn(tx)
		if e != nil {
			return postgres.Result{}, e
		}
		b, e := json.Marshal(result)
		return postgres.Result{Status: 200, Body: b}, e
	})
	var pgErr *pgconn.PgError
	if errors.As(e, &pgErr) {
		switch pgErr.Code {
		case "P0TAT":
			return postgres.Result{}, ErrBookingUnavailable
		case "P0TME":
			return postgres.Result{}, ErrStale
		}
	}
	return result, e
}
func event(ctx context.Context, tx pgx.Tx, actor int64, business, kind, id string) error {
	_, e := tx.Exec(ctx, `INSERT INTO shop_events(business_id,actor_id,kind,resource_id) VALUES($1,$2,$3,$4)`, business, actor, kind, id)
	return e
}
func (s Store) Save(ctx context.Context, actor int64, key string, version int64, in Save) (postgres.Result, error) {
	// Assign server IDs on a private copy; retries must retain the original request.
	in.Document.Services = append([]Service(nil), in.Document.Services...)
	if e := validate(in.Document); e != nil {
		return postgres.Result{}, e
	}
	if in.Published && !complete(in.Document) {
		return postgres.Result{}, ErrIncomplete
	}
	return s.command(ctx, actor, key, "workspace.save", struct {
		Version int64
		Input   Save
	}{version, in}, func(tx pgx.Tx) (any, error) {
		return s.SaveInTransaction(ctx, tx, actor, version, in)

	})
}

// SaveInTransaction shares canonical validation, scheduling and history rules with
// explicitly authorized administrative commands. The caller owns authorization and audit.
func (s Store) SaveInTransaction(ctx context.Context, tx pgx.Tx, actor, version int64, in Save) (any, error) {
	in.Document.Services = append([]Service(nil), in.Document.Services...)
	if s.SchedulingOnly {
		for i, svc := range in.Document.Services {
			if !validSchedulePrice(svc.Price) {
				return nil, ErrInvalid
			}
			in.Document.Services[i].Deposit = 0
		}
	}
	if e := validate(in.Document); e != nil {
		return nil, e
	}
	if in.Published && !complete(in.Document) {
		return nil, ErrIncomplete
	}
	if _, e := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, fmt.Sprintf("shop:%d", actor)); e != nil {
		return nil, e
	}
	w, e := read(ctx, tx, actor, true)
	if e != nil {
		return nil, e
	}
	if version != w.Version {
		return nil, ErrStale
	}
	if w.ID == "" {
		w.ID = identity.NewID("biz")
		doc, _ := json.Marshal(empty().Document)
		if e = tx.QueryRow(ctx, `INSERT INTO businesses(id,owner_id,document) VALUES($1,$2,$3) RETURNING username`, w.ID, actor, doc).Scan(&w.Username); e != nil {
			return nil, e
		}
		if _, e = tx.Exec(ctx, `INSERT INTO locations(id,business_id) VALUES($1,$2)`, identity.NewID("loc"), w.ID); e != nil {
			return nil, e
		}
		if _, e = tx.Exec(ctx, `INSERT INTO practitioners(id,business_id,provider_id) VALUES($1,$2,$3)`, identity.NewID("staff"), w.ID, actor); e != nil {
			return nil, e
		}
	}
	form := in.Document.Studio
	if w.BusinessType == "tattoo" {
		if len(in.Document.Services) > 0 {
			return nil, ErrInvalid
		}
		if form != nil {
			if !form.valid() {
				return nil, ErrInvalid
			}
			if w.Document.Studio != nil && form.Version != w.Document.Studio.Version {
				return nil, ErrStale
			}
			// Keep a displayed brief valid across unrelated profile edits. Only
			// reuse a version backed by the same immutable published definition.
			unchanged := false
			if previous := w.Document.Studio; previous != nil && previous.Version > 0 {
				if e = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM studio_forms WHERE business_id=$1 AND version=$2 AND definition=$3::jsonb)`, w.ID, previous.Version, form).Scan(&unchanged); e != nil {
					return nil, e
				}
			}
			if !unchanged {
				next := *form
				next.Version = w.Version + 1
				form = &next
				in.Document.Studio = form
			}
			if in.Published && !unchanged {
				if _, e = tx.Exec(ctx, "INSERT INTO studio_forms(business_id,version,definition) VALUES($1,$2,$3)", w.ID, form.Version, form); e != nil {
					return nil, e
				}
			}
		} else if in.Published {
			return nil, ErrIncomplete
		}
	} else if form != nil {
		return nil, ErrInvalid
	}
	if !in.Published {
		if _, e = tx.Exec(ctx, `UPDATE appointments SET status='cancelled',hold_expires_at=NULL,version=version+1 WHERE business_id=$1 AND status IN ('pending','held')`, w.ID); e != nil {
			return nil, e
		}
	}
	known := map[string]bool{}
	for _, v := range w.Document.Services {
		known[v.ID] = true
	}
	for i := range in.Document.Services {
		id := in.Document.Services[i].ID
		if id == "" {
			in.Document.Services[i].ID = identity.NewID("svc")
		} else if !known[id] {
			return nil, ErrInvalid
		}
		delete(known, id)
	}
	// Existing services are archived, never silently deleted (bookings keep snapshots).
	if len(known) > 0 {
		return nil, ErrInvalid
	}
	rows, e := tx.Query(ctx, `SELECT starts_at,ends_at FROM appointments WHERE business_id=$1 AND status IN ('held','confirmed','in_progress') AND ends_at>clock_timestamp()`, w.ID)
	if e != nil {
		return nil, e
	}
	conflict := false
	for rows.Next() {
		var a, b time.Time
		if e = rows.Scan(&a, &b); e != nil {
			rows.Close()
			return nil, e
		}
		if !fits(in.Document, a, b) {
			conflict = true
		}
	}
	e = rows.Err()
	rows.Close()
	if e != nil {
		return nil, e
	}
	if conflict {
		return nil, ErrConflict
	}
	if in.Document.Services == nil {
		in.Document.Services = []Service{}
	}
	if in.Document.Week == nil {
		in.Document.Week = []Day{}
	}
	if in.Document.Exceptions == nil {
		in.Document.Exceptions = []Exception{}
	}
	custom := in.Document.CustomRequestsEnabled
	if custom == nil {
		custom = w.Document.CustomRequestsEnabled
	}
	if custom != nil && w.Document.CustomRequestsEnabled == nil {
		return nil, ErrInvalid
	}
	// Keep the flag on the business row, never inside the stored document.
	in.Document.CustomRequestsEnabled = nil
	doc, _ := json.Marshal(in.Document)
	w.Document = in.Document
	w.Document.CustomRequestsEnabled = custom
	w.Published = in.Published
	w.Version++
	_, e = tx.Exec(ctx, `UPDATE businesses SET document=$2,published=$3,version=$4,custom_requests_enabled=COALESCE($5,custom_requests_enabled) WHERE id=$1`, w.ID, doc, w.Published, w.Version, custom)
	if e != nil {
		return nil, e
	}
	if in.Document.OwnerName != "" {
		_, e = tx.Exec(ctx, `UPDATE providers SET name=$2,version=version+1 WHERE id=$1 AND name<>$2`, actor, in.Document.OwnerName)
		if e != nil {
			return nil, e
		}
	}
	if w.Published {
		if _, e = tx.Exec(ctx, `INSERT INTO jobs(kind,dedupe_key,payload,available_at) SELECT 'offers.tick',$2,jsonb_build_object('business_id',$1::text),clock_timestamp() WHERE EXISTS(SELECT 1 FROM offers WHERE business_id=$1 AND status='active') ON CONFLICT(dedupe_key) DO NOTHING`, w.ID, fmt.Sprintf("offers:workspace:%s:%d", w.ID, w.Version)); e != nil {
			return nil, e
		}
	}
	return w, event(ctx, tx, actor, w.ID, "workspace.saved", w.ID)
}

func (s Store) Clients(ctx context.Context, actor int64, cursor string) (ClientList, error) {
	return s.SearchClients(ctx, actor, ClientSearch{Cursor: cursor, Archived: "all"})
}
func (s Store) SaveClient(ctx context.Context, actor int64, key string, in Client) (postgres.Result, error) {
	if !validText(in.Name, 100, true) {
		return postgres.Result{}, ErrInvalid
	}
	pk, encrypted, e := s.Identity.ProtectContact(in.Phone)
	if e != nil {
		return postgres.Result{}, ErrInvalid
	}
	return s.command(ctx, actor, key, "client.save", in, func(tx pgx.Tx) (any, error) {
		w, e := read(ctx, tx, actor, true)
		if e != nil {
			return nil, e
		}
		if w.ID == "" {
			return nil, ErrIncomplete
		}
		if in.ID == "" {
			in.ID = identity.NewID("cli")
			in.Version = 1
			_, e = tx.Exec(ctx, `INSERT INTO shop_clients(id,business_id,name,phone_key,phone_cipher) VALUES($1,$2,$3,$4,$5)`, in.ID, w.ID, in.Name, pk, encrypted)
		} else {
			var tag pgconn.CommandTag
			tag, e = tx.Exec(ctx, `UPDATE shop_clients SET name=$3,phone_key=$4,phone_cipher=$5,archived=$7,version=version+1 WHERE business_id=$1 AND id=$2 AND version=$6`, w.ID, in.ID, in.Name, pk, encrypted, in.Version, in.Archived)
			if e == nil && tag.RowsAffected() != 1 {
				return nil, ErrStale
			}
			in.Version++
		}
		var pe *pgconn.PgError
		if errors.As(e, &pe) && pe.Code == "23505" {
			return nil, ErrContact
		}
		if e != nil {
			return nil, e
		}
		in.Phone, _ = identity.Phone(in.Phone)
		return map[string]string{"id": in.ID}, event(ctx, tx, actor, w.ID, "client.saved", in.ID)
	})
}
func (s Store) Calendar(ctx context.Context, actor int64, date string) (Calendar, error) {
	if e := s.expireProviderHolds(ctx, actor); e != nil {
		return Calendar{}, e
	}
	d, e := parseDate(date)
	out := Calendar{Date: date, Appointments: []Appointment{}, Free: []Interval{}}
	if e != nil {
		return out, e
	}
	// One repeatable snapshot avoids combining a new schedule with old appointments.
	tx, e := s.DB.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if e != nil {
		return out, e
	}
	defer tx.Rollback(ctx)
	w, e := read(ctx, tx, actor, false)
	if e != nil {
		return out, e
	}
	if w.ID == "" {
		return out, nil
	}
	rows, e := tx.Query(ctx, `SELECT a.id,a.client_id,c.name,a.service_id,a.service_name,COALESCE(a.price_rial::text,''),a.starts_at,a.ends_at,a.status,a.version,a.services,a.payment_mode,a.online_rial::text,a.offline_rial::text,a.customer_id IS NOT NULL,a.appointment_kind FROM appointments a JOIN shop_clients c ON c.business_id=a.business_id AND c.id=a.client_id WHERE a.business_id=$1 AND a.starts_at>=$2 AND a.starts_at<$3 AND (a.customer_id IS NULL OR a.status='held' OR a.payment_status IN ('none','simulated_succeeded','paid','refunded')) ORDER BY a.starts_at`, w.ID, d, d.AddDate(0, 0, 1))
	if e != nil {
		return out, e
	}
	for rows.Next() {
		var a Appointment
		if e = rows.Scan(&a.ID, &a.ClientID, &a.ClientName, &a.ServiceID, &a.ServiceName, &a.Price, &a.Start, &a.End, &a.Status, &a.Version, &a.Services, &a.PaymentMode, &a.Online, &a.Offline, &a.CustomerBooking, &a.Kind); e != nil {
			rows.Close()
			return out, e
		}
		out.Appointments = append(out.Appointments, a)
	}
	e = rows.Err()
	rows.Close()
	if e != nil {
		return out, e
	}
	var now time.Time
	if e = tx.QueryRow(ctx, `SELECT clock_timestamp()`).Scan(&now); e != nil {
		return out, e
	}
	out.Free = clipFree(free(w.Document, d, out.Appointments), d, now)
	visible := []Appointment{}
	for _, a := range out.Appointments {
		if a.Status != "held" && a.Status != "pending" {
			visible = append(visible, a)
		}
	}
	out.Appointments = visible
	return out, tx.Commit(ctx)
}
func (s Store) Book(ctx context.Context, actor int64, key string, in Book) (postgres.Result, error) {
	if in.Kind == tattooManualKind {
		return s.bookTattooManual(ctx, actor, key, in)
	}
	if in.Kind != "" || in.Duration != 0 {
		return postgres.Result{}, ErrInvalid
	}
	d, e := parseDate(in.Date)
	m, ok := minutes(in.Start)
	if e != nil || !ok {
		return postgres.Result{}, ErrInvalid
	}
	start := d.Add(time.Duration(m) * time.Minute)
	return s.command(ctx, actor, key, "appointment.create", in, func(tx pgx.Tx) (any, error) {
		w, e := read(ctx, tx, actor, true)
		if e != nil {
			return nil, e
		}
		if w.ID == "" {
			return nil, ErrIncomplete
		}
		if w.BusinessType == "tattoo" {
			return nil, ErrInvalid
		}
		var now time.Time
		if e = tx.QueryRow(ctx, `SELECT clock_timestamp()`).Scan(&now); e != nil {
			return nil, e
		}
		if start.Before(now) || start.After(now.AddDate(0, 0, 180)) {
			return nil, ErrInvalid
		}
		var svc *Service
		for i := range w.Document.Services {
			v := &w.Document.Services[i]
			if v.ID == in.ServiceID && !v.Archived {
				svc = v
			}
		}
		if svc == nil {
			return nil, ErrMissing
		}
		end := start.Add(time.Duration(svc.Duration) * time.Minute)
		if in.End != "" {
			endMinute, valid := minutes(in.End)
			if !valid || endMinute-m < 5 || endMinute-m > 480 || (endMinute-m)%5 != 0 {
				return nil, ErrInvalid
			}
			end = d.Add(time.Duration(endMinute) * time.Minute)
		}

		if !fits(w.Document, start, end) {
			return nil, ErrConflict
		}

		clientID, clientName, e := s.manualAppointmentClient(ctx, tx, actor, w, in)
		if e != nil {
			return nil, e
		}
		a := Appointment{ID: identity.NewID("apt"), ClientID: clientID, ClientName: clientName, ServiceID: svc.ID, ServiceName: svc.Name, Price: svc.Price, Start: start, End: end, Status: "confirmed", Version: 1, Services: []Service{*svc}, PaymentMode: "manual"}
		lineItems, _ := json.Marshal(a.Services)
		var employee string
		if e = tx.QueryRow(ctx, `SELECT id FROM practitioners WHERE business_id=$1`, w.ID).Scan(&employee); e != nil && !errors.Is(e, pgx.ErrNoRows) {
			return nil, e
		}
		price, _ := strconv.ParseInt(svc.Price, 10, 64)
		pricing, facts, e := (offers.Store{DB: s.DB, Identity: s.Identity}).Evaluate(ctx, tx, offers.Selection{BusinessID: w.ID, EmployeeID: employee, Now: now, Start: start, End: end, Lines: []offers.Line{{ID: svc.ID, Price: price, DepositPercent: svc.Deposit}}}, clientID, 0, "")
		if e != nil {
			return nil, e
		}
		if svc.Price != "" {
			a.Price = pricing.Total
		} else {
			pricing = offers.Pricing{}
		}
		checkout, _ := json.Marshal(pricing)
		_, e = tx.Exec(ctx, `INSERT INTO appointments(id,business_id,client_id,service_id,service_name,price_rial,starts_at,ends_at,services,checkout) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`, a.ID, w.ID, a.ClientID, a.ServiceID, a.ServiceName, appointmentPrice(a.Price), a.Start, a.End, lineItems, checkout)
		var pe *pgconn.PgError
		if errors.As(e, &pe) && pe.Code == "23P01" {
			return nil, ErrConflict
		}
		if e != nil {
			return nil, e
		}
		if e = (offers.Store{DB: s.DB, Identity: s.Identity}).Reserve(ctx, tx, a.ID, w.ID, clientID, pricing, facts); e != nil {
			return nil, e
		}
		return a, event(ctx, tx, actor, w.ID, "appointment.created", a.ID)
	})
}

// Resolve the explicit existing/new-contact choice inside the appointment command.
// The business predicate and composite foreign key enforce tenant ownership.
func (s Store) manualAppointmentClient(ctx context.Context, tx pgx.Tx, actor int64, w Workspace, in Book) (string, string, error) {
	clientID := in.ClientID
	if in.NewClient != nil {
		if clientID != "" || !validText(in.NewClient.Name, 100, true) {
			return "", "", ErrInvalid
		}
		pk, encrypted, err := s.Identity.ProtectContact(in.NewClient.Phone)
		if err != nil {
			return "", "", ErrInvalid
		}
		clientID = identity.NewID("cli")
		_, err = tx.Exec(ctx, `INSERT INTO shop_clients(id,business_id,name,phone_key,phone_cipher) VALUES($1,$2,$3,$4,$5)`, clientID, w.ID, in.NewClient.Name, pk, encrypted)
		var pe *pgconn.PgError
		if errors.As(err, &pe) && pe.Code == "23505" {
			return "", "", ErrContact
		}
		if err != nil {
			return "", "", err
		}
		if err = event(ctx, tx, actor, w.ID, "client.saved", clientID); err != nil {
			return "", "", err
		}
	}
	var name string
	if err := tx.QueryRow(ctx, `SELECT name FROM shop_clients WHERE business_id=$1 AND id=$2 AND NOT archived`, w.ID, clientID).Scan(&name); errors.Is(err, pgx.ErrNoRows) {
		return "", "", ErrMissing
	} else if err != nil {
		return "", "", err
	}
	return clientID, name, nil
}

func (s Store) Cancel(ctx context.Context, actor int64, key, id string, version int64) (postgres.Result, error) {
	return s.command(ctx, actor, key, "appointment.cancel", struct {
		ID      string
		Version int64
	}{id, version}, func(tx pgx.Tx) (any, error) {
		if err := setProviderSchedulingContext(ctx, tx, actor); err != nil {
			return nil, err
		}
		w, e := read(ctx, tx, actor, true)
		if e != nil {
			return nil, e
		}
		tag, e := tx.Exec(ctx, `UPDATE appointments SET status='cancelled',version=version+1 WHERE business_id=$1 AND id=$2 AND version=$3 AND status IN ('confirmed','in_progress')`, w.ID, id, version)
		if e != nil {
			return nil, e
		}
		if tag.RowsAffected() != 1 {
			return nil, ErrStale
		}
		return map[string]string{"id": id, "status": "cancelled"}, event(ctx, tx, actor, w.ID, "appointment.cancelled", id)
	})
}

// Public catalog contains only published shop details; it never includes contact/session data.
func (s Store) Public(ctx context.Context, id string) (Workspace, error) {
	return publicWorkspaceRow(s.DB.QueryRow(ctx, `SELECT id,version,document,username,CASE WHEN business_type='salon' THEN custom_requests_enabled END,COALESCE(business_type,'') FROM businesses WHERE id=$1 AND published`, id))
}

func publicWorkspaceRow(row pgx.Row, extra ...any) (Workspace, error) {
	w := empty()
	var doc []byte
	e := row.Scan(append([]any{&w.ID, &w.Version, &doc, &w.Username, &w.Document.CustomRequestsEnabled, &w.BusinessType}, extra...)...)
	if errors.Is(e, pgx.ErrNoRows) {
		return w, ErrMissing
	}
	if e != nil {
		return w, e
	}
	if e = json.Unmarshal(doc, &w.Document); e != nil {
		return w, e
	}
	w.Published = true
	active := make([]Service, 0, len(w.Document.Services))
	for _, v := range w.Document.Services {
		if !v.Archived {
			active = append(active, v)
		}
	}
	w.Document.Services = active
	return w, nil
}
