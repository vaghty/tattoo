// Package notify expands committed appointment facts into encrypted SMS notices.
package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/jackc/pgx/v5"
	"log/slog"

	"strconv"
	"strings"
	"time"
	"unicode"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/money"
	"vaghty.com/barbers/internal/postgres"
	"vaghty.com/barbers/internal/sms"
)

type Store struct {
	Money       *money.Store
	Identity    *identity.Service
	Transport   sms.Transport
	Enabled     bool
	BookingOnly bool
}
type facts struct {
	Address      string     `json:"address"`
	ProviderName string     `json:"provider_name"`
	Actor        string     `json:"actor"`
	Business     string     `json:"business"`
	Service      string     `json:"service"`
	Start        time.Time  `json:"start"`
	OldStart     *time.Time `json:"old_start"`
	Price        int64      `json:"price"`
	Paid         int64      `json:"paid"`
	Offline      int64      `json:"offline"`
	Delta        int64      `json:"delta"`
	Refund       bool       `json:"refund"`
	First        bool       `json:"first_payment"`
}

func clean(s string, max int) string {
	r := []rune(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, s))
	if len(r) > max {
		r = r[:max]
	}
	return string(r)
}

var tehran = func() *time.Location { l, _ := time.LoadLocation("Asia/Tehran"); return l }()

// Gregorian to the modern Persian calendar, valid for the app's 2020–2100 range.
func date(t time.Time) string {
	t = t.In(tehran)
	gy, gm, gd := t.Year(), int(t.Month()), t.Day()
	gdm := []int{0, 31, 59, 90, 120, 151, 181, 212, 243, 273, 304, 334}
	gy2 := gy
	if gm > 2 {
		gy2++
	}
	days := 355666 + 365*gy + (gy2+3)/4 - (gy2+99)/100 + (gy2+399)/400 + gd + gdm[gm-1]
	jy := -1595 + 33*(days/12053)
	days %= 12053
	jy += 4 * (days / 1461)
	days %= 1461
	if days > 365 {
		jy += (days - 1) / 365
		days = (days - 1) % 365
	}
	jm, jd := 1+days/31, 1+days%31
	if days >= 186 {
		jm = 7 + (days-186)/30
		jd = 1 + (days-186)%30
	}
	return fmt.Sprintf("%04d/%02d/%02d ساعت %02d:%02d", jy, jm, jd, t.Hour(), t.Minute())
}
func render(kind, role, ref, name, contact string, f facts) string {
	head := "وقتی | " + clean(f.Business, 60) + "\n"
	details := clean(f.Service, 60) + "، " + date(f.Start) + "\nکد نوبت: " + ref
	switch kind {
	case "confirmed":
		if role == "provider" {
			return head + "نوبت تازه برای " + clean(name, 40) + "\n" + details
		}
		return head + "نوبت شما ثبت شد.\n" + details
	case "cancelled":
		actor := "سامانه"
		if f.Actor == "provider" {
			actor = "ارائه‌دهنده"
		} else if f.Actor == "customer" {
			actor = "مشتری"
		}
		s := head + "نوبت توسط " + actor + " لغو شد.\n" + details
		if f.Refund {
			s += "\nمبلغ به کیف پول مشتری برگشت."
		}
		return s
	case "rescheduled":
		old := ""
		if f.OldStart != nil {
			old = date(*f.OldStart)
		}
		return head + "زمان نوبت تغییر کرد.\nقبلی: " + old + "\nجدید: " + date(f.Start) + "\nکد نوبت: " + ref
	case "in_progress":
		return head + "انجام خدمت آغاز شد.\n" + details
	case "completed":
		return head + "نوبت انجام شد. از همراهی شما ممنونیم.\n" + details + fmt.Sprintf("\nمانده: %d تومان", max(0, f.Price-f.Paid-f.Offline)/10)
	case "payment":
		s := head + fmt.Sprintf("%d تومان برای نوبت پرداخت شد.\n", f.Delta/10) + details
		if role == "provider" || role == "both" {
			s += "\n" + clean(name, 40)
		}
		if f.First && contact != "" {
			s += "\nتماس: " + contact
		}
		if f.First && role == "customer" && f.Address != "" {
			s += "\nآدرس: " + clean(f.Address, 100)
		}
		return s + fmt.Sprintf("\nمانده: %d تومان", max(0, f.Price-f.Paid-f.Offline)/10)
	}
	return ""
}
func (s *Store) Expand(ctx context.Context, id int64) error {
	return postgres.InTx(ctx, s.Money.DB, func(tx pgx.Tx) error {
		var state, kind, business, appointment, name, current string
		var provider, transaction int64
		var raw, customerPhone, providerPhone, currentCustomer, currentProvider []byte
		e := tx.QueryRow(ctx, `SELECT e.state,e.kind,e.business_id,e.appointment_id,e.provider_id,e.transaction_id,e.facts,e.customer_phone,e.provider_phone,COALESCE(NULLIF(cu.name,''),c.name),a.status,COALESCE(cu.phone_cipher,c.phone_cipher),p.phone_cipher FROM sms_notification_events e JOIN appointments a ON a.id=e.appointment_id JOIN shop_clients c ON c.id=a.client_id JOIN providers p ON p.id=e.provider_id LEFT JOIN customers cu ON cu.id=a.customer_id WHERE e.id=$1 FOR UPDATE OF e`, id).Scan(&state, &kind, &business, &appointment, &provider, &transaction, &raw, &customerPhone, &providerPhone, &name, &current, &currentCustomer, &currentProvider)
		if e != nil {
			return e
		}
		if state != "pending" {
			return nil
		}
		suppress := func() error {
			_, e := tx.Exec(ctx, `UPDATE sms_notification_events SET state='suppressed' WHERE id=$1`, id)
			return e
		}
		if kind == "payment" && s.Transport.Purpose == "transactional" {
			return suppress()
		}
		if kind == "reminder" {
			var due, valid bool
			if err := tx.QueryRow(ctx, `SELECT e.due_at<=now(),a.version=e.appointment_version AND a.status='confirmed' AND a.starts_at>now() AND now()<e.due_at+interval '30 minutes' FROM sms_notification_events e JOIN appointments a ON a.id=e.appointment_id WHERE e.id=$1`, id).Scan(&due, &valid); err != nil {
				return err
			}
			if !valid {
				return suppress()
			}
			if !due {
				return nil
			}
		}
		if kind == "payment" && current == "held" {
			return nil
		}
		if (kind == "confirmed" || kind == "payment") && current == "cancelled" {
			return suppress()
		}
		if !bytes.Equal(customerPhone, currentCustomer) || !bytes.Equal(providerPhone, currentProvider) {
			_, e = tx.Exec(ctx, `UPDATE sms_notification_events SET state='review' WHERE id=$1`, id)
			return e
		}
		var f facts
		if e = json.Unmarshal(raw, &f); e != nil {
			return e
		}
		var combined bool
		if kind == "payment" {
			if e = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM sms_notification_events WHERE appointment_id=$1 AND transaction_id=$2 AND kind='confirmed')`, appointment, transaction).Scan(&combined); e != nil {
				return e
			}
			if combined {
				return suppress()
			}
		}
		var payment facts
		if kind == "confirmed" {
			var p []byte
			e = tx.QueryRow(ctx, `SELECT facts FROM sms_notification_events WHERE appointment_id=$1 AND transaction_id=$2 AND kind='payment' ORDER BY id DESC LIMIT 1`, appointment, transaction).Scan(&p)
			if e != nil && e != pgx.ErrNoRows {
				return e
			}
			if e == nil {
				if e = json.Unmarshal(p, &payment); e != nil {
					return e
				}
				combined = true
			}
		}
		cp, e := s.Identity.ReadContact(customerPhone)
		if e != nil {
			return e
		}
		pp, e := s.Identity.ReadContact(providerPhone)
		if e != nil {
			return e
		}
		var public []byte
		businessPhone := ""
		e = tx.QueryRow(ctx, `SELECT phone_cipher FROM sms_contacts WHERE provider_id=$1`, provider).Scan(&public)
		if e != nil && e != pgx.ErrNoRows {
			return e
		}
		if e == nil {
			businessPhone, e = s.Identity.ReadContact(public)
			if e != nil {
				return e
			}
		}
		ref := appointment
		if len(ref) > 8 {
			ref = ref[len(ref)-8:]
		}
		roles := []string{"provider", "customer"}
		if cp == pp {
			roles = []string{"both"}
		}
		if kind == "reminder" {
			roles = []string{"customer"}
		}
		if kind == "confirmed" || kind == "rescheduled" {
			_, err := tx.Exec(ctx, `INSERT INTO sms_notification_events(event_key,appointment_id,business_id,provider_id,kind,appointment_version,facts,customer_phone,provider_phone,customer_key,provider_key,due_at)
 SELECT e.event_key||':reminder:'||h,e.appointment_id,e.business_id,e.provider_id,'reminder',e.appointment_version,jsonb_build_object('business',e.facts->>'business','start',a.starts_at),e.customer_phone,e.provider_phone,e.customer_key,e.provider_key,a.starts_at-h*interval '1 hour'
 FROM sms_notification_events e JOIN appointments a ON a.id=e.appointment_id CROSS JOIN unnest(ARRAY[24,2]) h
 WHERE e.id=$1 AND a.version=e.appointment_version AND a.status='confirmed' AND a.starts_at-h*interval '1 hour'>now()
 ON CONFLICT(event_key) DO NOTHING`, id)
			if err != nil {
				return err
			}
		}
		for _, role := range roles {
			destination := customerPhone
			phone := cp
			contact := businessPhone
			if role == "provider" || role == "both" {
				destination = providerPhone
				phone = pp
				contact = cp
			}
			body := render(kind, role, ref, name, contact, f)
			if combined {
				body += "\n" + render("payment", role, ref, name, contact, payment)
			}
			if role == "both" && combined && businessPhone != "" && businessPhone != cp {
				body += "\nتماس کسب‌وکار: " + businessPhone
			}
			// Booking confirmation itself authorizes counterpart contact sharing,
			// including zero-deposit appointments. Never use the provider login
			// phone as the business contact, and never add bearer credentials.
			counterpart := clean(f.ProviderName, 60)
			if counterpart == "" {
				counterpart = clean(f.Business, 60)
			}
			if role == "provider" {
				counterpart = clean(name, 40)
			}
			body += "\n" + counterpart
			if contact != "" {
				body += "\nتماس: " + contact
			} else if role == "customer" {
				body += "\nتماس مجموعه هنوز ثبت نشده است."
			}
			linkRole := role
			if linkRole == "both" {
				linkRole = "provider"
			}
			if kind == "confirmed" || kind == "reminder" || s.Transport.Purpose == "transactional" {
				label := map[string]string{"confirmed": "نوبت ثبت شد", "reminder": "یادآوری نوبت", "cancelled": "نوبت لغو شد", "rescheduled": "زمان نوبت تغییر کرد", "completed": "نوبت انجام شد", "in_progress": "نوبت آغاز شد"}[kind]
				if label == "" {
					return suppress()
				}
				body = "وقتی | " + clean(f.Business, 40) + "\n" + label + "\n" + date(f.Start)
			}
			body += "\nجزئیات خصوصی: " + s.Money.Origin + "/booking/?realm=" + linkRole + "&id=" + appointment
			key, _, e := s.Identity.ProtectContact(phone)
			if e != nil {
				return e
			}
			scope := fmt.Sprintf("event:%d:%s", id, role)
			cipher, e := s.Identity.ProtectSMS(scope, body)
			if e != nil {
				return e
			}
			_, e = tx.Exec(ctx, `INSERT INTO sms_notices(event_id,role,phone_cipher,body_cipher,phone_key,segments,renderer_version) VALUES($1,$2,$3,$4,$5,$6,2) ON CONFLICT DO NOTHING`, id, role, destination, cipher, key, sms.Segments(body))
			if e != nil {
				return e
			}
		}
		_, e = tx.Exec(ctx, `UPDATE sms_notification_events SET state='expanded' WHERE id=$1`, id)
		return e
	})
}
func (s *Store) Process(ctx context.Context, id int64) error {
	return s.process(ctx, id, false)
}
func (s *Store) process(ctx context.Context, id int64, queuedOnly bool) error {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	release, e := s.Money.AcquireWorker(ctx)
	if e != nil {
		return e
	}
	defer release()
	conn, e := s.Money.DB.Acquire(ctx)
	if e != nil {
		return e
	}
	defer conn.Release()
	lock := "sms-notice:" + strconv.FormatInt(id, 10)
	var locked bool
	if e = conn.QueryRow(ctx, `SELECT pg_try_advisory_lock(hashtextextended($1,0))`, lock).Scan(&locked); e != nil || !locked {
		return e
	}
	defer func() {
		c, x := context.WithTimeout(context.Background(), time.Second)
		defer x()
		if _, e := conn.Exec(c, `SELECT pg_advisory_unlock(hashtextextended($1,0))`, lock); e != nil {
			_ = conn.Conn().Close(c)
		}
	}()
	var state, role, kind, current string
	var phone, body, snapshot, currentPhone []byte
	var event, external, provider int64
	var submitted *time.Time
	var segments, attempts, renderer int
	e = s.Money.DB.QueryRow(ctx, `SELECT n.state,n.role,n.phone_cipher,n.body_cipher,n.event_id,COALESCE(n.external_id,0),n.submitted_at,n.segments,n.attempts,COALESCE(n.renderer_version,0),e.kind,a.status,e.provider_id,
 CASE WHEN n.role='customer' THEN e.customer_phone ELSE e.provider_phone END,CASE WHEN n.role='customer' THEN COALESCE(cu.phone_cipher,c.phone_cipher) ELSE p.phone_cipher END
 FROM sms_notices n JOIN sms_notification_events e ON e.id=n.event_id JOIN appointments a ON a.id=e.appointment_id JOIN shop_clients c ON c.id=a.client_id JOIN providers p ON p.id=e.provider_id LEFT JOIN customers cu ON cu.id=a.customer_id WHERE n.id=$1`, id).Scan(&state, &role, &phone, &body, &event, &external, &submitted, &segments, &attempts, &renderer, &kind, &current, &provider, &snapshot, &currentPhone)
	if e != nil {
		return e
	}
	if state != "queued" && (queuedOnly || state != "submitting" && state != "accepted") {
		return nil
	}
	var result sms.Delivery
	if state == "queued" {
		if !s.Enabled || s.BookingOnly && kind != "confirmed" && kind != "reminder" {
			return nil
		}
		if renderer != 2 || attempts >= 6 {
			_, err := conn.Exec(ctx, `UPDATE sms_notices SET state='review',error_code=CASE WHEN renderer_version IS DISTINCT FROM 2 THEN 'legacy_renderer' ELSE 'retry_limit' END WHERE id=$1 AND state='queued'`, id)
			return err
		}
		if !bytes.Equal(snapshot, currentPhone) || (kind == "confirmed" && current == "cancelled") || kind == "payment" {
			_, e = s.Money.DB.Exec(ctx, `UPDATE sms_notices SET state='suppressed' WHERE id=$1`, id)
			return e
		}
		if s.Transport.Control != nil {
			if e = s.Transport.Control.CanSend(ctx, "transactional", segments); e != nil {
				return e
			}
		}
		p, e := s.Identity.ReadContact(phone)
		if e != nil {
			return e
		}
		text, e := s.Identity.ReadSMS(fmt.Sprintf("event:%d:%s", event, role), body)
		if e != nil {
			return e
		}
		claimed := false
		if e = postgres.InTx(ctx, s.Money.DB, func(tx pgx.Tx) error {
			var valid bool
			err := tx.QueryRow(ctx, `SELECT NOT EXISTS(SELECT 1 FROM sms_blocks b WHERE b.phone_key=n.phone_key)
 AND CASE WHEN e.kind='reminder' THEN e.appointment_version=a.version AND now() BETWEEN e.due_at AND e.due_at+interval '30 minutes'
 ELSE e.created_at>now()-interval '24 hours' END
 AND CASE WHEN e.kind IN ('confirmed','reminder','rescheduled') THEN a.status='confirmed' AND a.starts_at=(e.facts->>'start')::timestamptz AND a.starts_at>now()
 WHEN e.kind IN ('cancelled','in_progress','completed') THEN a.status=e.kind ELSE false END
 FROM sms_notices n JOIN sms_notification_events e ON e.id=n.event_id JOIN appointments a ON a.id=e.appointment_id
 WHERE n.id=$1 AND n.state='queued' FOR UPDATE OF n`, id).Scan(&valid)
			if err == pgx.ErrNoRows {
				return nil
			}
			if err != nil {
				return err
			}
			if !valid {
				_, err = tx.Exec(ctx, `UPDATE sms_notices SET state='suppressed',error_code='blocked_or_superseded' WHERE id=$1`, id)
				return err
			}
			if s.Transport.Control != nil {
				if err = s.Transport.Control.Authorize(ctx, tx, "transactional", id, provider, segments); err != nil {
					return err
				}
			}
			_, err = tx.Exec(ctx, `UPDATE sms_notices SET state='submitting',submitted_at=clock_timestamp(),attempts=attempts+1,next_at=clock_timestamp()+interval '1 minute' WHERE id=$1`, id)
			claimed = err == nil
			return err
		}); e != nil || !claimed {
			return e
		}
		result, e = s.Transport.Send(ctx, id, p, text)
		if e != nil {
			return e
		}
	} else {
		if submitted != nil && (external == 0 && time.Since(*submitted) > 11*time.Hour || external > 0 && time.Since(*submitted) > 47*time.Hour) {
			_, e = s.Money.DB.Exec(ctx, `UPDATE sms_notices SET state='review',error_code='inquiry_window' WHERE id=$1`, id)
			return e
		}
		result, e = s.Transport.Status(ctx, id, external)
	}
	if e != nil {
		return e
	}
	if result.State == "unknown" {
		return sms.ErrUnavailable
	}
	return postgres.InTx(ctx, s.Money.DB, func(tx pgx.Tx) error {
		nextState := result.State
		if nextState == "retry" {
			nextState = "queued"
		}
		delay := min(3600, 15*(1<<min(attempts, 8)))
		_, e := tx.Exec(ctx, `UPDATE sms_notices SET submitted_at=CASE WHEN $2='queued' THEN NULL ELSE submitted_at END,state=$2,external_id=COALESCE(NULLIF($3::bigint,0),external_id),raw_status=$4,error_code=$5,next_at=clock_timestamp()+($6::integer+floor(random()*5))*interval '1 second',accepted_at=CASE WHEN $2 IN ('accepted','delivered','undelivered') THEN COALESCE(accepted_at,clock_timestamp()) ELSE accepted_at END WHERE id=$1`, id, nextState, result.ID, result.Status, strconv.Itoa(result.Code), delay)
		if e != nil {
			return e
		}
		return sms.Record(ctx, tx, s.Transport.Account(), "transactional", id, provider, "", result)
	})
}
func (s *Store) RunWorker(claims, attempts context.Context) {
	maintenanceAt := time.Time{}
	timer := time.NewTicker(time.Second)
	defer timer.Stop()
	for {
		select {
		case <-claims.Done():
			return
		case <-timer.C:
			cleanup, cancelCleanup := context.WithTimeout(attempts, 2*time.Second)
			_, _ = s.Money.DB.Exec(cleanup, `UPDATE sms_notification_events SET state='suppressed' WHERE state='pending' AND COALESCE(due_at,created_at)<clock_timestamp()-interval '24 hours'`)
			_, _ = s.Money.DB.Exec(cleanup, `UPDATE sms_notices SET state='suppressed',error_code='expired' WHERE state='queued' AND created_at<clock_timestamp()-interval '24 hours'`)
			cancelCleanup()
			if s.Transport.Control != nil && s.Transport.Key != "" && time.Since(maintenanceAt) > time.Minute {
				maintenanceAt = time.Now()
				c, x := context.WithTimeout(attempts, 5*time.Second)
				_ = s.Transport.Control.Maintenance(c, s.Transport)
				x()
			}
			var ids []int64
			rows, e := s.Money.DB.Query(claims, `SELECT id FROM sms_notification_events WHERE state='pending' AND (due_at IS NULL OR due_at<=now()) ORDER BY id LIMIT 50`)
			if e != nil {
				continue
			}
			for rows.Next() {
				var id int64
				if rows.Scan(&id) == nil {
					ids = append(ids, id)
				}
			}
			rows.Close()
			for _, id := range ids {
				if claims.Err() != nil {
					return
				}
				c, x := context.WithTimeout(attempts, 5*time.Second)
				if e := s.Expand(c, id); e != nil {
					slog.Warn("SMS event expansion deferred", "event_id", id)
				}
				x()
			}
			if s.Transport.Key == "" {
				continue
			} // render durable notices without vendor credentials
			ids = nil
			rows, e = s.Money.DB.Query(claims, `SELECT n.id FROM sms_notices n JOIN sms_notification_events e ON e.id=n.event_id WHERE n.state IN ('queued','submitting','accepted') AND (NOT $1 OR n.state<>'queued' OR e.kind IN ('confirmed','reminder')) AND n.next_at<=clock_timestamp() ORDER BY CASE WHEN n.state='queued' THEN 1 ELSE 0 END,n.next_at,n.id LIMIT 20`, s.BookingOnly)
			if e != nil {
				continue
			}
			for rows.Next() {
				var id int64
				if rows.Scan(&id) == nil {
					ids = append(ids, id)
				}
			}
			rows.Close()
			if claims.Err() != nil {
				return
			}
			c, x := context.WithTimeout(attempts, 20*time.Second)
			if e := s.Recover(c, ids); e != nil {
				slog.Warn("SMS status inquiry deferred", "recipients", len(ids))
			}
			x()
			if claims.Err() != nil {
				return
			}
			if e := s.Batch(attempts, ids); e != nil {
				slog.Warn("SMS notification submission deferred", "recipients", len(ids))
				c, x := context.WithTimeout(attempts, time.Second)
				_, _ = s.Money.DB.Exec(c, `UPDATE sms_notices SET next_at=clock_timestamp()+interval '30 seconds',error_code='route_unavailable' WHERE id=ANY($1) AND state='queued'`, ids)
				x()
			}
		}
	}
}
