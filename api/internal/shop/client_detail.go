package shop

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"vaghty.com/barbers/internal/postgres"
)

type ClientDetail struct {
	Client                Client           `json:"client"`
	Profile               ClientProfile    `json:"profile"`
	CreatedAt             *time.Time       `json:"created_at"`
	UpdatedAt             *time.Time       `json:"updated_at"`
	Activity              []ClientActivity `json:"activity"`
	ActivityTruncated     bool             `json:"activity_truncated"`
	PrivateNote           string           `json:"private_note"`
	NoteVersion           int64            `json:"note_version"`
	LastVisit             *time.Time       `json:"last_visit"`
	NextVisit             *time.Time       `json:"next_visit"`
	CompletedAppointments int              `json:"completed_appointments"`
	RecordedReceipts      string           `json:"recorded_receipts_rial"`
}
type ClientHistoryItem struct {
	Appointment
	Collected string `json:"collected_rial"`
}
type ClientHistory struct {
	Items []ClientHistoryItem `json:"items"`
	Next  string              `json:"next_cursor"`
}
type NoteResult struct {
	ID      string `json:"id"`
	Version int64  `json:"note_version"`
}

// Only actually confirmed appointments belong to CRM history/reporting. Expired
// or failed checkout holds retain pending payment status and are excluded.
const recordedAppointment = `(a.customer_id IS NULL OR a.payment_status IN ('none','simulated_succeeded','paid','refunded')) AND a.status IN ('confirmed','in_progress','completed','cancelled')`

// Simulated bookings remain available in labelled history, but do not describe
// actual visits or business results.
const realRecordedAppointment = `a.payment_mode<>'mock' AND ` + recordedAppointment

func (s Store) ClientDetail(ctx context.Context, actor int64, id string) (ClientDetail, error) {
	out := ClientDetail{RecordedReceipts: "0", Activity: []ClientActivity{}}
	if !validClientID(id) {
		return out, ErrInvalid
	}
	tx, err := s.DB.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return out, err
	}
	defer tx.Rollback(ctx)
	var business string
	var phone, note, profile []byte
	err = tx.QueryRow(ctx, `SELECT c.business_id,c.id,c.name,c.phone_cipher,c.version,c.archived,c.note_cipher,c.note_version,c.profile_cipher,c.contact_created_at,c.contact_updated_at FROM shop_clients c JOIN businesses b ON b.id=c.business_id WHERE b.owner_id=$1 AND c.id=$2`, actor, id).Scan(&business, &out.Client.ID, &out.Client.Name, &phone, &out.Client.Version, &out.Client.Archived, &note, &out.NoteVersion, &profile, &out.CreatedAt, &out.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return out, ErrMissing
	}
	if err != nil {
		return out, err
	}
	if out.Client.Phone, err = s.Identity.ReadContact(phone); err != nil {
		return out, err
	}
	if out.PrivateNote, err = s.Identity.ReadClientNote(business, id, note); err != nil {
		return out, err
	}
	if len(profile) > 0 {
		body, e := s.Identity.ReadClientProfile(business, id, profile)
		if e != nil {
			return out, e
		}
		if err = json.Unmarshal(body, &out.Profile); err != nil {
			return out, err
		}
	}
	err = tx.QueryRow(ctx, `SELECT max(a.starts_at) FILTER(WHERE a.status='completed'),min(a.starts_at) FILTER(WHERE a.status IN ('confirmed','in_progress') AND a.ends_at>clock_timestamp()),count(*) FILTER(WHERE a.status='completed'),COALESCE(sum(a.collected_rial) FILTER(WHERE a.status='completed'),0)::text FROM appointments a WHERE a.business_id=$1 AND a.client_id=$2 AND `+realRecordedAppointment, business, id).Scan(&out.LastVisit, &out.NextVisit, &out.CompletedAppointments, &out.RecordedReceipts)
	if err != nil {
		return out, err
	}
	rows, err := tx.Query(ctx, `SELECT kind,created_at FROM shop_events WHERE business_id=$1 AND resource_id=$2 AND kind LIKE 'client.%' ORDER BY created_at DESC,id DESC LIMIT 51`, business, id)
	if err != nil {
		return out, err
	}
	for rows.Next() {
		var item ClientActivity
		if err = rows.Scan(&item.Kind, &item.At); err != nil {
			rows.Close()
			return out, err
		}
		out.Activity = append(out.Activity, item)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return out, err
	}
	if len(out.Activity) > 50 {
		out.Activity = out.Activity[:50]
		out.ActivityTruncated = true
	}
	return out, tx.Commit(ctx)
}

func validPrivateNote(note string) bool {
	if !utf8.ValidString(note) || utf8.RuneCountInString(note) > 2000 {
		return false
	}
	for _, r := range note {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return false
		}
	}
	return true
}
func (s Store) SaveClientNote(ctx context.Context, actor int64, key, id string, version int64, note string) (postgres.Result, error) {
	if !validClientID(id) || version < 1 || !validPrivateNote(note) {
		return postgres.Result{}, ErrInvalid
	}
	return s.command(ctx, actor, key, "client.note", struct {
		ID      string
		Version int64
		Digest  string
	}{id, version, s.Identity.ClientNoteDigest(note)}, func(tx pgx.Tx) (any, error) {
		var business string
		var current int64
		err := tx.QueryRow(ctx, `SELECT c.business_id,c.note_version FROM shop_clients c JOIN businesses b ON b.id=c.business_id WHERE b.owner_id=$1 AND c.id=$2 FOR UPDATE OF c`, actor, id).Scan(&business, &current)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrMissing
		}
		if err != nil {
			return nil, err
		}
		if version != current {
			return nil, ErrStale
		}
		var encrypted []byte
		if note != "" {
			encrypted, err = s.Identity.ProtectClientNote(business, id, note)
			if err != nil {
				return nil, err
			}
		}
		_, err = tx.Exec(ctx, `UPDATE shop_clients SET note_cipher=$3,note_version=note_version+1 WHERE business_id=$1 AND id=$2`, business, id, encrypted)
		if err != nil {
			return nil, err
		}
		return NoteResult{ID: id, Version: current + 1}, event(ctx, tx, actor, business, "client.note.saved", id)
	})
}

type historyCursor struct {
	Start time.Time `json:"start"`
	ID    string    `json:"id"`
	Scope string    `json:"scope"`
}

func (s Store) historyScope(actor int64, id string) string {
	b, _ := json.Marshal([]any{actor, id})
	return s.Identity.SignBookingQuote(append([]byte("client-history-scope-v1\x00"), b...))
}
func (s Store) decodeHistoryCursor(value, scope string) (historyCursor, error) {
	var out historyCursor
	if value == "" {
		return out, nil
	}
	if len(value) > 1024 {
		return out, ErrInvalid
	}
	p := strings.Split(value, ".")
	if len(p) != 2 {
		return out, ErrInvalid
	}
	body, err := base64.RawURLEncoding.DecodeString(p[0])
	if err != nil || !s.Identity.VerifyBookingQuote(append([]byte("client-history-cursor-v1\x00"), body...), p[1]) {
		return out, ErrInvalid
	}
	d := json.NewDecoder(bytes.NewReader(body))
	d.DisallowUnknownFields()
	if d.Decode(&out) != nil || d.Decode(&struct{}{}) != io.EOF || out.Scope != scope || out.Start.IsZero() || len(out.ID) > 80 || out.ID == "" {
		return out, ErrInvalid
	}
	return out, nil
}
func (s Store) ClientAppointments(ctx context.Context, actor int64, id, cursor string) (ClientHistory, error) {
	out := ClientHistory{Items: []ClientHistoryItem{}}
	if !validClientID(id) {
		return out, ErrInvalid
	}
	scope := s.historyScope(actor, id)
	after, err := s.decodeHistoryCursor(cursor, scope)
	if err != nil {
		return out, err
	}
	tx, err := s.DB.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return out, err
	}
	defer tx.Rollback(ctx)
	var business string
	err = tx.QueryRow(ctx, `SELECT c.business_id FROM shop_clients c JOIN businesses b ON b.id=c.business_id WHERE b.owner_id=$1 AND c.id=$2`, actor, id).Scan(&business)
	if errors.Is(err, pgx.ErrNoRows) {
		return out, ErrMissing
	}
	if err != nil {
		return out, err
	}
	statement := appointmentHistorySelect + ` AND a.business_id=$1 AND a.client_id=$2`
	args := []any{business, id}
	if cursor != "" {
		statement += ` AND (a.starts_at,a.id)<($3,$4)`
		args = append(args, after.Start, after.ID)
	}
	out, err = s.readAppointmentHistory(ctx, tx, scope, statement, args)
	if err != nil {
		return out, err
	}
	return out, tx.Commit(ctx)
}

const appointmentHistorySelect = `SELECT a.id,a.client_id,c.name,a.service_id,a.service_name,COALESCE(a.price_rial::text,''),a.starts_at,a.ends_at,a.status,a.version,a.services,a.payment_mode,a.online_rial::text,a.offline_rial::text,a.collected_rial::text,a.customer_id IS NOT NULL,a.appointment_kind FROM appointments a JOIN shop_clients c ON c.business_id=a.business_id AND c.id=a.client_id WHERE ` + recordedAppointment

type appointmentHistoryQuery interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}

func (s Store) readAppointmentHistory(ctx context.Context, db appointmentHistoryQuery, scope, statement string, args []any) (ClientHistory, error) {
	const pageSize = 50
	out := ClientHistory{Items: []ClientHistoryItem{}}
	rows, err := db.Query(ctx, statement+` ORDER BY a.starts_at DESC,a.id DESC LIMIT 51`, args...)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	for rows.Next() {
		var v ClientHistoryItem
		if err = rows.Scan(&v.ID, &v.ClientID, &v.ClientName, &v.ServiceID, &v.ServiceName, &v.Price, &v.Start, &v.End, &v.Status, &v.Version, &v.Services, &v.PaymentMode, &v.Online, &v.Offline, &v.Collected, &v.CustomerBooking, &v.Kind); err != nil {
			return out, err
		}
		out.Items = append(out.Items, v)
	}
	if err = rows.Err(); err != nil {
		return out, err
	}
	if len(out.Items) > pageSize {
		out.Items = out.Items[:pageSize]
		last := out.Items[pageSize-1]
		b, _ := json.Marshal(historyCursor{Start: last.Start, ID: last.ID, Scope: scope})
		out.Next = base64.RawURLEncoding.EncodeToString(b) + "." + s.Identity.SignBookingQuote(append([]byte("client-history-cursor-v1\x00"), b...))
	}
	return out, nil
}
