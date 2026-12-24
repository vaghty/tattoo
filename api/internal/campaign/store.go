package campaign

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/jackc/pgx/v5"
	"log/slog"
	"strconv"
	"strings"
	"time"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/money"
	"vaghty.com/barbers/internal/postgres"
	"vaghty.com/barbers/internal/sms"
)

type Store struct {
	Money    *money.Store
	Identity *identity.Service
	Sender   Sender
	Enabled  bool
}

// New promotional work is paused in subscription-only operation, even if a
// legacy configuration or caller enables campaigns. Submitted recipients must
// still be reconciled, queued credit holds preserved, and opt-outs honored.
func (s *Store) canSubmit() bool {
	return s.Enabled && s.Money != nil && !s.Money.SubscriptionOnly()
}

type Draft struct {
	Title   string   `json:"title"`
	Message string   `json:"message"`
	Clients []string `json:"client_ids"`
	Version int64    `json:"version"`
	All     bool     `json:"all_clients,omitempty"`
	Search  string   `json:"search,omitempty"`
}
type Campaign struct {
	ID         string   `json:"id"`
	Title      string   `json:"title"`
	Message    string   `json:"message"`
	Clients    []string `json:"client_ids"`
	State      string   `json:"state"`
	Version    int64    `json:"version"`
	Recipients int64    `json:"recipients"`
	Accepted   int64    `json:"accepted"`
	Delivered  int64    `json:"delivered"`
	Failed     int64    `json:"failed"`
	Unresolved int64    `json:"unresolved"`
	Credits    int64    `json:"credits"`
}
type Summary struct {
	Available        int64             `json:"available"`
	PaidAvailable    int64             `json:"paid_available"`
	MonthlyAllowance *MonthlyAllowance `json:"monthly_allowance,omitempty"`
	Reserved         int64             `json:"reserved"`
	Price            string            `json:"price_rial"`
	Enabled          bool              `json:"enabled"`
	RecoveryEnabled  bool              `json:"recovery_enabled"`
	SalesEnabled     bool              `json:"sales_enabled"`
	Items            []Campaign        `json:"items"`
}
type Audience struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Consent  bool   `json:"consent"`
	OptedOut bool   `json:"opted_out"`
}
type Estimate struct {
	Token           string `json:"token"`
	Recipients      int    `json:"recipients"`
	Excluded        int    `json:"excluded"`
	Credits         int    `json:"credits"`
	IncludedCredits int    `json:"included_credits"`
	PaidCredits     int    `json:"paid_credits"`
	Preview         string `json:"preview"`
	allowanceStart  time.Time
	paidAvailable   int64
}

func (s *Store) Summary(ctx context.Context, actor int64) (Summary, error) {
	out := Summary{Price: "10000", Enabled: s.canSubmit(), RecoveryEnabled: s.Sender != nil, SalesEnabled: s.Money.SMSEnabled && !s.Money.SubscriptionOnly(), Items: []Campaign{}}
	e := postgres.InTx(ctx, s.Money.DB, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SET TRANSACTION ISOLATION LEVEL REPEATABLE READ READ ONLY`); err != nil {
			return err
		}
		var now time.Time
		if err := tx.QueryRow(ctx, `SELECT clock_timestamp(),
 COALESCE((SELECT available FROM sms_balances WHERE provider_id=$1),0),
 COALESCE((SELECT reserved FROM sms_balances WHERE provider_id=$1),0) +
 (SELECT COALESCE(sum(p.segments),0) FROM sms_pro_allocations p JOIN sms_recipients r ON r.id=p.recipient_id
  WHERE p.provider_id=$1 AND r.state IN ('queued','submitting','review'))`, actor).Scan(&now, &out.PaidAvailable, &out.Reserved); err != nil {
			return err
		}
		var err error
		out.MonthlyAllowance, err = proAllowanceAt(ctx, tx, actor, now)
		out.Available = out.PaidAvailable
		if out.MonthlyAllowance != nil {
			out.Available += int64(out.MonthlyAllowance.Available)
		}
		return err
	})
	if e != nil {
		return out, e
	}
	rows, e := s.Money.DB.Query(ctx, `SELECT c.id,c.title,c.message,c.message_cipher,c.client_ids,CASE WHEN count(r.id) FILTER(WHERE r.state='review')>0 THEN 'review' ELSE c.state END,c.version,count(r.id),count(r.id) FILTER(WHERE r.state IN ('accepted','delivered','undelivered')),count(r.id) FILTER(WHERE r.state='delivered'),count(r.id) FILTER(WHERE r.state IN ('rejected','undelivered')),count(r.id) FILTER(WHERE r.state IN ('queued','submitting','review')),COALESCE(sum(r.segments),0) FROM sms_campaigns c LEFT JOIN sms_recipients r ON r.campaign_id=c.id WHERE c.provider_id=$1 GROUP BY c.id ORDER BY c.created_at DESC LIMIT 100`, actor)
	if e != nil {
		return out, e
	}
	defer rows.Close()
	for rows.Next() {
		var c Campaign
		var raw, encrypted []byte
		if e = rows.Scan(&c.ID, &c.Title, &c.Message, &encrypted, &raw, &c.State, &c.Version, &c.Recipients, &c.Accepted, &c.Delivered, &c.Failed, &c.Unresolved, &c.Credits); e != nil {
			return out, e
		}
		if e = json.Unmarshal(raw, &c.Clients); e != nil {
			return out, e
		}
		if len(encrypted) > 0 {
			c.Message, e = s.Identity.ReadSMS("draft:"+c.ID, encrypted)
			if e != nil {
				return out, e
			}
		}
		out.Items = append(out.Items, c)
	}
	return out, rows.Err()
}
func (s *Store) Audience(ctx context.Context, actor int64) ([]Audience, error) {
	rows, e := s.Money.DB.Query(ctx, `SELECT c.id,c.name,COALESCE(p.consent,false),COALESCE(p.opted_out,false) FROM shop_clients c JOIN businesses b ON b.id=c.business_id LEFT JOIN sms_permissions p ON p.business_id=c.business_id AND p.phone_key=c.phone_key WHERE b.owner_id=$1 AND NOT c.archived ORDER BY c.id LIMIT 1000`, actor)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []Audience{}
	for rows.Next() {
		var a Audience
		if e = rows.Scan(&a.ID, &a.Name, &a.Consent, &a.OptedOut); e != nil {
			return nil, e
		}
		out = append(out, a)
	}
	return out, rows.Err()
}
func (s *Store) Consent(ctx context.Context, actor int64, key, id string, consent bool, source string) (postgres.Result, error) {
	if consent && (len([]rune(strings.TrimSpace(source))) < 3 || len([]rune(source)) > 200) {
		return postgres.Result{}, money.ErrInvalid
	}
	return s.Money.Command(ctx, "provider", actor, key, "sms.consent:"+id, map[string]any{"consent": consent, "source": source}, func(tx pgx.Tx) (any, error) {
		tag, e := tx.Exec(ctx, `INSERT INTO sms_permissions(business_id,phone_key,consent,source) SELECT c.business_id,c.phone_key,$3,$4 FROM shop_clients c JOIN businesses b ON b.id=c.business_id WHERE c.id=$2 AND b.owner_id=$1 AND NOT c.archived ON CONFLICT(business_id,phone_key) DO UPDATE SET consent=EXCLUDED.consent,source=EXCLUDED.source,recorded_at=clock_timestamp() WHERE NOT sms_permissions.opted_out`, actor, id, consent, source)
		if e != nil {
			return nil, e
		}
		if tag.RowsAffected() != 1 {
			return nil, money.ErrConflict
		}
		return map[string]bool{"consent": consent}, nil
	})
}
func (s *Store) Save(ctx context.Context, actor int64, key, id string, in Draft) (postgres.Result, error) {
	if !s.canSubmit() {
		return postgres.Result{}, money.ErrUnavailable
	}
	in.Title = strings.TrimSpace(in.Title)
	in.Message = strings.TrimSpace(in.Message)
	if len([]rune(in.Search)) > 100 {
		return postgres.Result{}, money.ErrInvalid
	}
	if len([]rune(in.Title)) < 1 || len([]rune(in.Title)) > 100 || len([]rune(in.Message)) < 1 || len([]rune(in.Message)) > 1000 || (!in.All && len(in.Clients) < 1) || len(in.Clients) > 10000 {
		return postgres.Result{}, money.ErrInvalid
	}
	return s.Money.Command(ctx, "provider", actor, key, "sms.draft:"+id, map[string]any{"digest": s.Identity.ClientNoteDigest(fmt.Sprintf("%+v", in))}, func(tx pgx.Tx) (any, error) {
		if in.All {
			rows, e := tx.Query(ctx, `SELECT c.id FROM shop_clients c JOIN businesses b ON b.id=c.business_id JOIN sms_permissions p ON p.business_id=c.business_id AND p.phone_key=c.phone_key WHERE b.owner_id=$1 AND NOT c.archived AND p.consent AND NOT p.opted_out AND NOT EXISTS(SELECT 1 FROM sms_blocks x WHERE x.phone_key=c.phone_key) AND ($2='' OR strpos(c.name,$2)>0) ORDER BY c.id LIMIT 10001`, actor, strings.TrimSpace(in.Search))
			if e != nil {
				return nil, e
			}
			in.Clients = []string{}
			for rows.Next() {
				var id string
				if e = rows.Scan(&id); e != nil {
					rows.Close()
					return nil, e
				}
				in.Clients = append(in.Clients, id)
			}
			rows.Close()
			if e = rows.Err(); e != nil {
				return nil, e
			}
		}
		if len(in.Clients) == 0 || len(in.Clients) > 10000 {
			return nil, money.ErrInvalid
		}
		var business string
		if e := tx.QueryRow(ctx, `SELECT id FROM businesses WHERE owner_id=$1`, actor).Scan(&business); e != nil {
			return nil, money.ErrMissing
		}
		raw, _ := json.Marshal(in.Clients)
		if id == "" {
			id = identity.NewID("cmp")
			cipher, e := s.Identity.ProtectSMS("draft:"+id, in.Message)
			if e != nil {
				return nil, e
			}
			_, e = tx.Exec(ctx, `INSERT INTO sms_campaigns(id,business_id,provider_id,title,message,client_ids,message_cipher,audience_all,audience_search) VALUES($1,$2,$3,$4,'',$5,$6,$7,$8)`, id, business, actor, in.Title, raw, cipher, in.All, in.Search)
			return map[string]any{"id": id, "version": 1}, e
		}
		cipher, e := s.Identity.ProtectSMS("draft:"+id, in.Message)
		if e != nil {
			return nil, e
		}
		tag, e := tx.Exec(ctx, `UPDATE sms_campaigns SET title=$3,message='',message_cipher=$4,client_ids=$5,quote_expires_at=NULL,audience_all=$7,audience_search=$8,version=version+1,updated_at=clock_timestamp() WHERE id=$1 AND provider_id=$2 AND state='draft' AND version=$6`, id, actor, in.Title, cipher, raw, in.Version, in.All, in.Search)
		if e != nil {
			return nil, e
		}
		if tag.RowsAffected() != 1 {
			return nil, money.ErrConflict
		}
		return map[string]any{"id": id, "version": in.Version + 1}, nil
	})
}

type recipient struct {
	id              string
	phoneKey, phone []byte
	text, token     string
	segments        int
}

func (s *Store) audienceTx(ctx context.Context, tx pgx.Tx, actor int64, id string, reserve bool) (Estimate, []recipient, error) {
	var business, name, message, state string
	var raw, encrypted []byte
	var expiry *time.Time
	e := tx.QueryRow(ctx, `SELECT c.business_id,b.document->>'name',c.message,c.client_ids,c.state,c.quote_expires_at,c.message_cipher FROM sms_campaigns c JOIN businesses b ON b.id=c.business_id WHERE c.id=$1 AND c.provider_id=$2 FOR UPDATE OF c`, id, actor).Scan(&business, &name, &message, &raw, &state, &expiry, &encrypted)
	if e != nil {
		return Estimate{}, nil, money.ErrMissing
	}
	if len(encrypted) > 0 {
		message, e = s.Identity.ReadSMS("draft:"+id, encrypted)
		if e != nil {
			return Estimate{}, nil, e
		}
	}
	if state != "draft" {
		return Estimate{}, nil, money.ErrConflict
	}
	var ids []string
	if e = json.Unmarshal(raw, &ids); e != nil {
		return Estimate{}, nil, e
	}
	rows, e := tx.Query(ctx, `SELECT c.id,c.phone_key,c.phone_cipher FROM shop_clients c JOIN sms_permissions p ON p.business_id=c.business_id AND p.phone_key=c.phone_key WHERE c.business_id=$1 AND c.id=ANY($2) AND NOT c.archived AND p.consent AND NOT p.opted_out AND NOT EXISTS(SELECT 1 FROM sms_blocks x WHERE x.phone_key=c.phone_key) ORDER BY c.id`, business, ids)
	if e != nil {
		return Estimate{}, nil, e
	}
	defer rows.Close()
	out := Estimate{}
	recipients := []recipient{}
	for rows.Next() {
		var r recipient
		if e = rows.Scan(&r.id, &r.phoneKey, &r.phone); e != nil {
			return out, nil, e
		}
		r.token = identity.NewID("un")
		r.text = name + "\n" + message + "\nلغو: " + s.Money.Origin + "/unsubscribe/?token=" + r.token
		if len([]rune(r.text)) > 1800 {
			return out, nil, money.ErrInvalid
		}
		r.segments = Segments(r.text)
		out.Credits += r.segments
		out.Recipients++
		if out.Preview == "" {
			out.Preview = r.text
		}
		recipients = append(recipients, r)
	}
	rows.Close()
	if e = rows.Err(); e != nil {
		return out, nil, e
	}
	if reserve {
		out.paidAvailable, e = lockSMSFunds(ctx, tx, actor)
		if e != nil {
			return out, nil, e
		}
	}
	var now time.Time
	if e = tx.QueryRow(ctx, `SELECT clock_timestamp()`).Scan(&now); e != nil {
		return out, nil, e
	}
	allowance, e := proAllowanceAt(ctx, tx, actor, now)
	if e != nil {
		return out, nil, e
	}
	if allowance != nil {
		out.IncludedCredits = min(allowance.Available, out.Credits)
		out.allowanceStart = allowance.startsAt
	}
	out.PaidCredits = out.Credits - out.IncludedCredits
	out.Excluded = len(ids) - out.Recipients
	fingerprint := []any{id, name, message, ids, out.Credits, expiry}
	for _, r := range recipients {
		fingerprint = append(fingerprint, []any{r.id, r.phoneKey, r.segments})
	}
	// Keep old paid-only quotes valid while binding any included segments to
	// their exact window and amount. A balance or calendar change requires a
	// fresh preview rather than silently spending more purchased credit.
	if out.IncludedCredits > 0 {
		fingerprint = append(fingerprint, []any{out.allowanceStart, out.IncludedCredits})
	}
	proof, _ := json.Marshal(fingerprint)
	out.Token = s.Identity.SignBookingQuote(proof)
	return out, recipients, nil
}
func (s *Store) Estimate(ctx context.Context, actor int64, id string) (Estimate, error) {
	// An estimate refreshes quote expiry and creates a new signed preview.
	// Retired promotional work must not be re-admitted via this GET path.
	if !s.canSubmit() {
		return Estimate{}, money.ErrUnavailable
	}
	var out Estimate
	e := postgres.InTx(ctx, s.Money.DB, func(tx pgx.Tx) error {
		if _, e := tx.Exec(ctx, `UPDATE sms_campaigns SET quote_expires_at=clock_timestamp()+interval '10 minutes' WHERE id=$1 AND provider_id=$2 AND state='draft'`, id, actor); e != nil {
			return e
		}
		var e error
		out, _, e = s.audienceTx(ctx, tx, actor, id, false)
		return e
	})
	return out, e
}
func (s *Store) Send(ctx context.Context, actor int64, key, id string, version int64, token string) (postgres.Result, error) {
	if !s.canSubmit() {
		return postgres.Result{}, money.ErrUnavailable
	}
	return s.Money.Command(ctx, "provider", actor, key, "sms.send:"+id, map[string]any{"version": version, "token": token}, func(tx pgx.Tx) (any, error) {
		var live bool
		if e := tx.QueryRow(ctx, `SELECT quote_expires_at>clock_timestamp() FROM sms_campaigns WHERE id=$1 AND provider_id=$2`, id, actor).Scan(&live); e != nil || !live {
			return nil, money.ErrConflict
		}
		estimate, recipients, e := s.audienceTx(ctx, tx, actor, id, true)
		if e != nil {
			return nil, e
		}
		if estimate.Token != token {
			return nil, money.ErrConflict
		}
		if estimate.Recipients == 0 {
			return nil, money.ErrInvalid
		}
		var v int64
		if e = tx.QueryRow(ctx, `SELECT version FROM sms_campaigns WHERE id=$1`, id).Scan(&v); e != nil {
			return nil, e
		}
		if v != version {
			return nil, money.ErrConflict
		}
		if estimate.paidAvailable < int64(estimate.PaidCredits) {
			return nil, money.ErrFunds
		}
		if estimate.PaidCredits > 0 {
			if _, e = tx.Exec(ctx, `INSERT INTO sms_credit_entries(id,provider_id,available_delta,reserved_delta,kind,reference) VALUES($1,$2,-$3::bigint,$3::bigint,'reserve',$4)`, "reserve:"+id, actor, estimate.PaidCredits, id); e != nil {
				return nil, e
			}
		}
		includedLeft := estimate.IncludedCredits
		for _, r := range recipients {
			cipher, e := s.Identity.ProtectSMS("campaign:"+id+":"+r.id, r.text)
			if e != nil {
				return nil, e
			}
			const insertRecipient = `INSERT INTO sms_recipients(campaign_id,client_id,phone_key,phone_cipher,message,segments,unsubscribe_token,body_cipher) VALUES($1,$2,$3,$4,'',$5,$6,$7)`
			if included := min(includedLeft, r.segments); included > 0 {
				const insertWithAllowance = `WITH recipient AS (` + insertRecipient + ` RETURNING id)
 INSERT INTO sms_pro_allocations(recipient_id,provider_id,period_start,segments) SELECT id,$8,$9,$10 FROM recipient`
				if _, e = tx.Exec(ctx, insertWithAllowance, id, r.id, r.phoneKey, r.phone, r.segments, r.token, cipher, actor, estimate.allowanceStart, included); e != nil {
					return nil, e
				}
				includedLeft -= included
			} else if _, e = tx.Exec(ctx, insertRecipient, id, r.id, r.phoneKey, r.phone, r.segments, r.token, cipher); e != nil {
				return nil, e
			}
		}
		_, e = tx.Exec(ctx, `UPDATE sms_campaigns SET state='sending',version=version+1,updated_at=clock_timestamp() WHERE id=$1`, id)
		return map[string]any{"id": id, "state": "sending", "credits": estimate.Credits}, e
	})
}
func (s *Store) Unsubscribe(ctx context.Context, token string) error {
	if len(token) != 29 || !strings.HasPrefix(token, "un_") {
		return money.ErrInvalid
	}
	tag, e := s.Money.DB.Exec(ctx, `INSERT INTO sms_permissions(business_id,phone_key,consent,opted_out,source) SELECT c.business_id,r.phone_key,false,true,'recipient' FROM sms_recipients r JOIN sms_campaigns c ON c.id=r.campaign_id WHERE r.unsubscribe_token=$1 ON CONFLICT(business_id,phone_key) DO UPDATE SET consent=false,opted_out=true,source='recipient',recorded_at=clock_timestamp()`, token)
	if e != nil {
		return e
	}
	if tag.RowsAffected() == 0 {
		return money.ErrMissing
	}
	return nil
}
func (s *Store) Process(ctx context.Context, id int64) error {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	release, e := s.Money.AcquireWorker(ctx)
	if e != nil {
		return e
	}
	defer release()
	if s.Sender == nil {
		return money.ErrUnavailable
	}
	conn, e := s.Money.DB.Acquire(ctx)
	if e != nil {
		return e
	}
	defer conn.Release()
	key := fmt.Sprintf("sms-worker:%d", id)
	var locked bool
	if e = conn.QueryRow(ctx, `SELECT pg_try_advisory_lock(hashtextextended($1,0))`, key).Scan(&locked); e != nil || !locked {
		return e
	}
	defer func() {
		c, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		if _, e := conn.Exec(c, `SELECT pg_advisory_unlock(hashtextextended($1,0))`, key); e != nil {
			_ = conn.Conn().Close(c)
		}
	}()
	var state, text, campaignID string
	var phone, body []byte
	var external, actor int64
	var segments int
	var submitted time.Time
	var eligible bool
	e = s.Money.DB.QueryRow(ctx, `SELECT r.state,r.message,r.phone_cipher,r.body_cipher,COALESCE(r.external_id,0),c.provider_id,r.segments,COALESCE(r.submitted_at,r.created_at),r.campaign_id,COALESCE(p.consent AND NOT p.opted_out AND NOT sc.archived AND sc.phone_key=r.phone_key AND NOT c.cancelled AND NOT EXISTS(SELECT 1 FROM sms_blocks x WHERE x.phone_key=r.phone_key),false) FROM sms_recipients r JOIN sms_campaigns c ON c.id=r.campaign_id JOIN shop_clients sc ON sc.id=r.client_id LEFT JOIN sms_permissions p ON p.business_id=c.business_id AND p.phone_key=r.phone_key WHERE r.id=$1`, id).Scan(&state, &text, &phone, &body, &external, &actor, &segments, &submitted, &campaignID, &eligible)
	if e != nil {
		return e
	}
	if state != "queued" && state != "submitting" && state != "accepted" {
		return nil
	}
	// A disabled admission switch pauses unsent recipients without consuming or
	// releasing their reserved credits. Submitted work must still be inquired.
	if state == "queued" && !s.canSubmit() {
		return nil
	}
	result := Delivery{State: "rejected"}
	if state == "queued" && eligible {
		plain, e := s.Identity.ReadContact(phone)
		if e != nil {
			return e
		}
		var claimed bool
		if e = postgres.InTx(ctx, s.Money.DB, func(tx pgx.Tx) error {
			tag, e := tx.Exec(ctx, `UPDATE sms_recipients SET state='submitting',submitted_at=clock_timestamp(),updated_at=clock_timestamp() WHERE id=$1 AND state='queued'`, id)
			if e != nil {
				return e
			}
			claimed = tag.RowsAffected() == 1
			if !claimed {
				return nil
			}
			if k, ok := s.Sender.(Kavenegar); ok && k.Control != nil {
				return k.Control.Authorize(ctx, tx, "campaign", id, actor, segments)
			}
			return nil
		}); e != nil {
			return e
		}
		if !claimed {
			// Cancellation already owns the row and its credit disposition.
			return nil
		}
		if len(body) > 0 {
			var client string
			if e = s.Money.DB.QueryRow(ctx, `SELECT client_id FROM sms_recipients WHERE id=$1`, id).Scan(&client); e != nil {
				return e
			}
			text, e = s.Identity.ReadSMS("campaign:"+campaignID+":"+client, body)
			if e != nil {
				return e
			}
		}
		if k, ok := s.Sender.(Kavenegar); ok && k.Control != nil {
			if e = k.Control.CanSend(ctx, "campaign", segments); e != nil {
				_, _ = s.Money.DB.Exec(ctx, `UPDATE sms_recipients SET state='queued',submitted_at=NULL WHERE id=$1`, id)
				return e
			}
		}
		result, e = s.Sender.Send(ctx, id, plain, text)
		if e != nil {
			return e
		}
	} else if state != "queued" {
		if external == 0 && time.Since(submitted) > 11*time.Hour || external > 0 && time.Since(submitted) > 47*time.Hour {
			_, e = s.Money.DB.Exec(ctx, `UPDATE sms_recipients SET state='review',updated_at=clock_timestamp() WHERE id=$1`, id)
			return e
		}
		result, e = s.Sender.Status(ctx, id, external)
		if e != nil {
			return e
		}
	}
	if result.State == "unknown" {
		// Defer the single-recipient worker without changing the existing
		// submission or its credit hold. Its next attempt is an inquiry.
		return money.ErrUnavailable
	}
	return s.finalize(ctx, id, actor, segments, campaignID, result)
}
func (s *Store) finalize(ctx context.Context, id, actor int64, segments int, campaignID string, result Delivery) error {
	if result.State == "unknown" {
		// An unclassified response is not a delivery outcome. Keep the
		// original submission for inquiry and let other batch items finish.
		return nil
	}
	if result.State == "retry" {
		_, e := s.Money.DB.Exec(ctx, `UPDATE sms_recipients SET state='queued',submitted_at=NULL,error_code=$2,next_at=clock_timestamp()+interval '1 minute' WHERE id=$1 AND state='submitting'`, id, strconv.Itoa(result.Code))
		return e
	}
	return postgres.InTx(ctx, s.Money.DB, func(tx pgx.Tx) error {
		var current string
		var included int
		var e error
		if e := tx.QueryRow(ctx, `SELECT r.state,COALESCE(p.segments,0) FROM sms_recipients r LEFT JOIN sms_pro_allocations p ON p.recipient_id=r.id WHERE r.id=$1 FOR UPDATE OF r`, id).Scan(&current, &included); e != nil {
			return e
		}
		if current != "queued" && current != "submitting" && current != "accepted" {
			return nil
		}
		if paid := segments - included; current != "accepted" && paid > 0 {
			restore := 0
			if result.State == "rejected" {
				restore = paid
			}
			if _, e = tx.Exec(ctx, `INSERT INTO sms_credit_entries(id,provider_id,available_delta,reserved_delta,kind,reference) VALUES($1,$2,$3,-$4::bigint,$5,$6) ON CONFLICT DO NOTHING`, fmt.Sprintf("dispatch:%d", id), actor, restore, paid, result.State, campaignID); e != nil {
				return e
			}
		}
		if result.Status == 14 {
			if _, e := tx.Exec(ctx, `INSERT INTO sms_blocks(phone_key,source) SELECT phone_key,'vendor_delivery' FROM sms_recipients WHERE id=$1 ON CONFLICT DO NOTHING`, id); e != nil {
				return e
			}
		}
		if k, ok := s.Sender.(Kavenegar); ok {
			if e := sms.Record(ctx, tx, k.Transport().Account(), "campaign", id, actor, campaignID, result); e != nil {
				return e
			}
		}
		if _, e = tx.Exec(ctx, `UPDATE sms_recipients SET raw_status=$4,error_code=$5,next_at=clock_timestamp()+interval '5 minutes',state=$2,external_id=COALESCE(NULLIF($3::bigint,0),external_id),updated_at=clock_timestamp(),accepted_at=CASE WHEN $2 IN ('accepted','delivered','undelivered') THEN COALESCE(accepted_at,clock_timestamp()) ELSE accepted_at END WHERE id=$1`, id, result.State, result.ID, result.Status, strconv.Itoa(result.Code)); e != nil {
			return e
		}
		_, e = tx.Exec(ctx, `UPDATE sms_campaigns SET state='complete',updated_at=clock_timestamp() WHERE id=$1 AND NOT EXISTS(SELECT 1 FROM sms_recipients WHERE campaign_id=$1 AND state IN ('queued','submitting','accepted','review'))`, campaignID)
		return e
	})
}

func (s *Store) pendingRecipients(ctx context.Context) ([]int64, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	// Do not let a long paused queue consume the batch limit and starve inquiry.
	rows, err := s.Money.DB.Query(ctx, `SELECT id FROM sms_recipients WHERE (state IN ('submitting','accepted') OR ($1 AND state='queued')) AND next_at<=clock_timestamp() AND updated_at<clock_timestamp()-interval '10 seconds' ORDER BY updated_at,id LIMIT 200`, s.canSubmit())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := []int64{}
	for rows.Next() {
		var id int64
		if err = rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (s *Store) Run(ctx context.Context) {
	s.RunWorker(ctx, ctx)
}

func (s *Store) RunWorker(claims, attempts context.Context) {
	maintenanceAt := time.Time{}
	timer := time.NewTicker(3 * time.Second)
	defer timer.Stop()
	for {
		select {
		case <-claims.Done():
			return
		case <-timer.C:
			if s.Sender == nil {
				continue
			}
			ids, e := s.pendingRecipients(claims)
			if e != nil {
				continue
			}
			if k, ok := s.Sender.(Kavenegar); ok {
				if k.Control != nil && time.Since(maintenanceAt) > time.Minute {
					maintenanceAt = time.Now()
					c, x := context.WithTimeout(attempts, 10*time.Second)
					_ = k.Control.Maintenance(c, k.Transport())
					_ = s.SyncBlocks(c, k)
					x()
				}
				if claims.Err() != nil {
					return
				}
				if e := s.RecoverBatch(attempts, ids); e != nil {
					slog.Warn("SMS campaign inquiry deferred", "recipients", len(ids))
				}
				if claims.Err() != nil {
					return
				}
				if e := s.DispatchBatch(attempts, ids); e != nil {
					slog.Warn("SMS campaign submission deferred", "recipients", len(ids))
					c, x := context.WithTimeout(attempts, time.Second)
					_, _ = s.Money.DB.Exec(c, `UPDATE sms_recipients SET next_at=clock_timestamp()+interval '30 seconds',error_code='route_unavailable' WHERE id=ANY($1) AND state='queued'`, ids)
					x()
				}
				continue
			}
			for _, id := range ids {
				if claims.Err() != nil {
					return
				}
				c, cancel := context.WithTimeout(attempts, 15*time.Second)
				e = s.Process(c, id)
				cancel()
				if e != nil {
					ack, cancelAck := context.WithTimeout(attempts, 5*time.Second)
					_, _ = s.Money.DB.Exec(ack, `UPDATE sms_recipients SET updated_at=clock_timestamp(),next_at=clock_timestamp()+interval '30 seconds' WHERE id=$1`, id)
					cancelAck()
				}
			}
		}
	}
}
