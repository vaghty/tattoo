package campaign

import (
	"context"
	"github.com/jackc/pgx/v5"
	"strconv"
	"time"
	"vaghty.com/barbers/internal/money"
	"vaghty.com/barbers/internal/postgres"
)

type AudiencePage struct {
	Items []Audience `json:"items"`
	Next  string     `json:"next_cursor"`
}

func (s *Store) AudiencePage(ctx context.Context, actor int64, cursor, search string) (AudiencePage, error) {
	out := AudiencePage{Items: []Audience{}}
	if len(cursor) > 100 || len([]rune(search)) > 100 {
		return out, money.ErrInvalid
	}
	rows, e := s.Money.DB.Query(ctx, `SELECT c.id,c.name,COALESCE(p.consent,false),COALESCE(p.opted_out,false) OR EXISTS(SELECT 1 FROM sms_blocks x WHERE x.phone_key=c.phone_key) FROM shop_clients c JOIN businesses b ON b.id=c.business_id LEFT JOIN sms_permissions p ON p.business_id=c.business_id AND p.phone_key=c.phone_key WHERE b.owner_id=$1 AND NOT c.archived AND c.id>$2 AND ($3='' OR strpos(c.name,$3)>0) ORDER BY c.id LIMIT 201`, actor, cursor, search)
	if e != nil {
		return out, e
	}
	defer rows.Close()
	for rows.Next() {
		var a Audience
		if e = rows.Scan(&a.ID, &a.Name, &a.Consent, &a.OptedOut); e != nil {
			return out, e
		}
		out.Items = append(out.Items, a)
	}
	if len(out.Items) > 200 {
		out.Items = out.Items[:200]
		out.Next = out.Items[199].ID
	}
	return out, rows.Err()
}

type RecipientStatus struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	State     string     `json:"state"`
	Segments  int        `json:"segments"`
	Code      string     `json:"error_code"`
	Status    *int       `json:"vendor_status"`
	Submitted *time.Time `json:"submitted_at"`
	Accepted  *time.Time `json:"accepted_at"`
}
type RecipientPage struct {
	Items []RecipientStatus `json:"items"`
	Next  string            `json:"next_cursor"`
}

func (s *Store) Recipients(ctx context.Context, actor int64, campaign, cursor string) (RecipientPage, error) {
	out := RecipientPage{Items: []RecipientStatus{}}
	after := int64(0)
	if cursor != "" {
		var e error
		after, e = strconv.ParseInt(cursor, 10, 64)
		if e != nil {
			return out, money.ErrInvalid
		}
	}
	rows, e := s.Money.DB.Query(ctx, `SELECT r.id::text,c.name,r.state,r.segments,r.error_code,r.raw_status,r.submitted_at,r.accepted_at FROM sms_recipients r JOIN sms_campaigns x ON x.id=r.campaign_id JOIN shop_clients c ON c.id=r.client_id WHERE x.provider_id=$1 AND x.id=$2 AND r.id>$3 ORDER BY r.id LIMIT 101`, actor, campaign, after)
	if e != nil {
		return out, e
	}
	defer rows.Close()
	for rows.Next() {
		var r RecipientStatus
		if e = rows.Scan(&r.ID, &r.Name, &r.State, &r.Segments, &r.Code, &r.Status, &r.Submitted, &r.Accepted); e != nil {
			return out, e
		}
		out.Items = append(out.Items, r)
	}
	if len(out.Items) > 100 {
		out.Items = out.Items[:100]
		out.Next = out.Items[99].ID
	}
	return out, rows.Err()
}
func (s *Store) Cancel(ctx context.Context, actor int64, key, campaign string) (postgres.Result, error) {
	return s.Money.Command(ctx, "provider", actor, key, "sms.cancel:"+campaign, map[string]string{"id": campaign}, func(tx pgx.Tx) (any, error) {
		tag, e := tx.Exec(ctx, `UPDATE sms_campaigns SET cancelled=true,version=version+1 WHERE id=$1 AND provider_id=$2`, campaign, actor)
		if e != nil {
			return nil, e
		}
		if tag.RowsAffected() != 1 {
			return nil, money.ErrMissing
		}
		// Row locks serialize cancellation against batch authorization. Only queued
		// reservations are released; submitted messages remain under inquiry.
		rows, e := tx.Query(ctx, `SELECT r.id,r.segments-COALESCE(p.segments,0) FROM sms_recipients r LEFT JOIN sms_pro_allocations p ON p.recipient_id=r.id WHERE r.campaign_id=$1 AND r.state='queued' ORDER BY r.id FOR UPDATE OF r`, campaign)
		if e != nil {
			return nil, e
		}
		ids := []int64{}
		segs := []int{}
		for rows.Next() {
			var id int64
			var n int
			if e = rows.Scan(&id, &n); e != nil {
				rows.Close()
				return nil, e
			}
			ids = append(ids, id)
			segs = append(segs, n)
		}
		rows.Close()
		if e = rows.Err(); e != nil {
			return nil, e
		}
		for i, id := range ids {
			if segs[i] == 0 {
				continue
			}
			if _, e = tx.Exec(ctx, `INSERT INTO sms_credit_entries(id,provider_id,available_delta,reserved_delta,kind,reference) VALUES($1,$2,$3,-$3::bigint,'rejected',$4) ON CONFLICT DO NOTHING`, "dispatch:"+strconv.FormatInt(id, 10), actor, segs[i], campaign); e != nil {
				return nil, e
			}
		}
		if _, e = tx.Exec(ctx, `UPDATE sms_recipients SET state='rejected',error_code='cancelled' WHERE id=ANY($1)`, ids); e != nil {
			return nil, e
		}
		_, e = tx.Exec(ctx, `UPDATE sms_campaigns SET state='complete' WHERE id=$1 AND NOT EXISTS(SELECT 1 FROM sms_recipients WHERE campaign_id=$1 AND state IN ('queued','submitting','accepted','review'))`, campaign)
		return map[string]bool{"cancelled": true}, e
	})
}

type CreditEntry struct {
	ID        string    `json:"id"`
	Available int64     `json:"available_delta"`
	Reserved  int64     `json:"reserved_delta"`
	Kind      string    `json:"kind"`
	Reference string    `json:"reference"`
	Created   time.Time `json:"created_at"`
}
type CreditPage struct {
	Items []CreditEntry `json:"items"`
	Next  string        `json:"next_cursor"`
}

func (s *Store) CreditHistory(ctx context.Context, actor int64, cursor string) (CreditPage, error) {
	out := CreditPage{Items: []CreditEntry{}}
	if len(cursor) > 150 {
		return out, money.ErrInvalid
	}
	rows, e := s.Money.DB.Query(ctx, `SELECT id,available_delta,reserved_delta,kind,reference,created_at FROM sms_credit_entries WHERE provider_id=$1 AND ($2='' OR (created_at,id)<(SELECT created_at,id FROM sms_credit_entries WHERE id=$2 AND provider_id=$1)) ORDER BY created_at DESC,id DESC LIMIT 101`, actor, cursor)
	if e != nil {
		return out, e
	}
	defer rows.Close()
	for rows.Next() {
		var x CreditEntry
		if e = rows.Scan(&x.ID, &x.Available, &x.Reserved, &x.Kind, &x.Reference, &x.Created); e != nil {
			return out, e
		}
		out.Items = append(out.Items, x)
	}
	if len(out.Items) > 100 {
		out.Items = out.Items[:100]
		out.Next = out.Items[99].ID
	}
	return out, rows.Err()
}

type Contact struct {
	Phone string `json:"phone"`
}

func (s *Store) Contact(ctx context.Context, actor int64) (Contact, error) {
	var raw []byte
	e := s.Money.DB.QueryRow(ctx, `SELECT phone_cipher FROM sms_contacts WHERE provider_id=$1`, actor).Scan(&raw)
	if e == pgx.ErrNoRows {
		return Contact{}, nil
	}
	if e != nil {
		return Contact{}, e
	}
	phone, e := s.Identity.ReadContact(raw)
	return Contact{phone}, e
}
func (s *Store) SetContact(ctx context.Context, actor int64, key, phone string) (postgres.Result, error) {
	_, cipher, e := s.Identity.ProtectContact(phone)
	if e != nil {
		return postgres.Result{}, money.ErrInvalid
	}
	return s.Money.Command(ctx, "provider", actor, key, "sms.contact", map[string]string{"phone_digest": s.Identity.ClientNoteDigest(phone)}, func(tx pgx.Tx) (any, error) {
		_, e := tx.Exec(ctx, `INSERT INTO sms_contacts(provider_id,phone_cipher) VALUES($1,$2) ON CONFLICT(provider_id) DO UPDATE SET phone_cipher=EXCLUDED.phone_cipher,updated_at=clock_timestamp()`, actor, cipher)
		return map[string]bool{"saved": true}, e
	})
}

type AppointmentNotice struct {
	ID      string    `json:"id"`
	Kind    string    `json:"kind"`
	Role    string    `json:"role"`
	State   string    `json:"state"`
	Created time.Time `json:"created_at"`
	Code    string    `json:"error_code"`
}

func (s *Store) AppointmentHistory(ctx context.Context, actor int64, id string) ([]AppointmentNotice, error) {
	out := []AppointmentNotice{}
	rows, e := s.Money.DB.Query(ctx, `SELECT n.id::text,e.kind,n.role,n.state,n.created_at,n.error_code FROM sms_notices n JOIN sms_notification_events e ON e.id=n.event_id WHERE e.provider_id=$1 AND e.appointment_id=$2 ORDER BY n.id DESC LIMIT 100`, actor, id)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	for rows.Next() {
		var x AppointmentNotice
		if e = rows.Scan(&x.ID, &x.Kind, &x.Role, &x.State, &x.Created, &x.Code); e != nil {
			return nil, e
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

func (s *Store) SyncBlocks(ctx context.Context, k Kavenegar) error {
	var page int
	var due bool
	if e := s.Money.DB.QueryRow(ctx, `SELECT blocks_page,blocks_at IS NULL OR blocks_at<clock_timestamp()-interval '1 minute' FROM sms_controls WHERE singleton`).Scan(&page, &due); e != nil {
		return e
	}
	if !due || k.Line == "" {
		return nil
	}
	numbers, more, e := k.Transport().Blocked(ctx, page)
	if e != nil {
		return e
	}
	return postgres.InTx(ctx, s.Money.DB, func(tx pgx.Tx) error {
		for _, n := range numbers {
			key, _, e := s.Identity.ProtectContact(n)
			if e != nil {
				continue
			}
			if _, e = tx.Exec(ctx, `INSERT INTO sms_blocks(phone_key,source) VALUES($1,'vendor_line') ON CONFLICT(phone_key) DO NOTHING`, key); e != nil {
				return e
			}
		}
		next := 1
		if more {
			next = page + 1
		}
		_, e := tx.Exec(ctx, `UPDATE sms_controls SET blocks_page=$1,blocks_at=clock_timestamp() WHERE singleton`, next)
		return e
	})
}
