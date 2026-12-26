package admin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"vaghty.com/barbers/internal/postgres"
	"vaghty.com/barbers/internal/subscription"
)

var commercialOfferID = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,63}$`)

type CommercialDraftInput struct {
	PaidMonths  int               `json:"paid_months"`
	PriceRial   subscription.Rial `json:"price_rial"`
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Priority    int32             `json:"display_priority"`
	Recommended bool              `json:"recommended"`
	StartsAt    time.Time         `json:"starts_at"`
	EndsAt      *time.Time        `json:"ends_at"`
}
type CommercialOfferInput struct {
	ID        string                `json:"id"`
	Action    string                `json:"action"`
	Version   int64                 `json:"version"`
	Revision  int64                 `json:"revision"`
	Draft     *CommercialDraftInput `json:"draft"`
	Confirmed bool                  `json:"confirmed"`
	Reason    string                `json:"reason"`
}

func validCommercialDraft(d *CommercialDraftInput) bool {
	return d != nil && d.PaidMonths >= 1 && d.PaidMonths <= 24 && d.PriceRial >= 10 && d.PriceRial <= subscription.MaxCommercialPriceRial && d.PriceRial%10 == 0 && validText(d.Name, 1, 100) && validText(d.Description, 0, 2000) && d.Priority >= 0 && d.Priority <= 1000000 && !d.StartsAt.IsZero() && (d.EndsAt == nil || d.EndsAt.After(d.StartsAt))
}
func commercialDBError(e error) error {
	var pe *pgconn.PgError
	if errors.As(e, &pe) {
		switch pe.Code {
		case "23505", "23P01":
			return ErrConflict
		case "23514", "22003":
			return ErrInvalid
		}
	}
	return e
}

// Commercial snapshots contain only catalogue data, never personal/payment data.
func commercialOfferSnapshot(ctx context.Context, tx pgx.Tx, id string) (json.RawMessage, error) {
	var v json.RawMessage
	e := tx.QueryRow(ctx, `SELECT jsonb_build_object('id',o.id,'plan',o.plan,'version',o.version,'state',o.state,'current_revision',(CASE WHEN o.scheduled_starts_at<=statement_timestamp() THEN o.scheduled_revision ELSE o.current_revision END),'current',(SELECT to_jsonb(r)||jsonb_build_object('base_price_rial',r.base_price_rial::text) FROM subscription_commercial_revisions r WHERE r.offer_id=o.id AND r.revision=(CASE WHEN o.scheduled_starts_at<=statement_timestamp() THEN o.scheduled_revision ELSE o.current_revision END)),'scheduled_revision',CASE WHEN o.scheduled_starts_at>statement_timestamp() THEN o.scheduled_revision ELSE NULL END,'scheduled',(SELECT to_jsonb(r)||jsonb_build_object('base_price_rial',r.base_price_rial::text) FROM subscription_commercial_revisions r WHERE r.offer_id=o.id AND r.revision=o.scheduled_revision AND o.scheduled_starts_at>statement_timestamp()),'latest',(SELECT to_jsonb(r)||jsonb_build_object('base_price_rial',r.base_price_rial::text) FROM subscription_commercial_revisions r WHERE r.offer_id=o.id ORDER BY r.revision DESC LIMIT 1)) FROM subscription_commercial_offers o WHERE o.id=$1`, id).Scan(&v)
	return v, e
}
func (s *Service) ChangeCommercialOffer(ctx context.Context, p Principal, key, requestID string, in CommercialOfferInput) (postgres.Result, error) {
	empty := postgres.Result{}
	if !commercialOfferID.MatchString(in.ID) || strings.HasPrefix(in.ID, "promo-") || in.ID == "basic-free" || in.Version < 0 || !validText(in.Reason, 8, 500) {
		return empty, ErrInvalid
	}
	right := PermissionSubscriptionCatalogueManage
	switch in.Action {
	case "draft":
		if !validCommercialDraft(in.Draft) || in.Revision != 0 {
			return empty, ErrInvalid
		}
	case "publish", "activate":
		right = PermissionSubscriptionCataloguePublish
		if in.Version == 0 || in.Revision <= 0 || in.Draft != nil || !in.Confirmed {
			return empty, ErrInvalid
		}
	case "deactivate", "archive", "cancel_schedule":
		right = PermissionSubscriptionCataloguePublish
		if in.Version == 0 || in.Revision != 0 || in.Draft != nil || !in.Confirmed {
			return empty, ErrInvalid
		}
	default:
		return empty, ErrInvalid
	}
	body, e := json.Marshal(in)
	if e != nil {
		return empty, ErrInvalid
	}
	cmd := postgres.Command{Realm: "admin", ActorID: p.ID, Operation: "subscription.offer.change", Key: key, Body: body, Authorize: func(tx pgx.Tx) error { return s.management(ctx, tx, p, right) }}
	out, e := postgres.Execute(ctx, s.DB, cmd, func(tx pgx.Tx) (postgres.Result, error) {
		var version int64
		var state string
		var current, scheduled *int64
		var scheduledStart *time.Time
		var plan string
		var before json.RawMessage
		e := tx.QueryRow(ctx, `SELECT version,state,current_revision,plan,scheduled_revision,scheduled_starts_at FROM subscription_commercial_offers WHERE id=$1 FOR UPDATE`, in.ID).Scan(&version, &state, &current, &plan, &scheduled, &scheduledStart)
		created := errors.Is(e, pgx.ErrNoRows)
		if created {
			if in.Action != "draft" || in.Version != 0 {
				return empty, ErrMissing
			}
			if _, e = tx.Exec(ctx, `INSERT INTO subscription_commercial_offers(id,plan) VALUES($1,'pro')`, in.ID); e != nil {
				return empty, e
			}
			version = 1
			state = "draft"
			plan = "pro"
			before = json.RawMessage(`null`)
		} else if e != nil {
			return empty, e
		} else {
			if in.Version != version || state == "archived" || plan != "pro" {
				return empty, ErrConflict
			}
			before, e = commercialOfferSnapshot(ctx, tx, in.ID)
			if e != nil {
				return empty, e
			}
		}
		// Recheck freshness following the logical lock or concurrent create wait.
		if e = s.management(ctx, tx, p, right); e != nil {
			return empty, e
		}
		// Read after the logical lock; due selection is time-based even if
		// no worker or admin has materialized the stored pointer yet.
		var lockedNow time.Time
		if e = tx.QueryRow(ctx, `SELECT clock_timestamp()`).Scan(&lockedNow); e != nil {
			return empty, e
		}
		if scheduled != nil && scheduledStart != nil && !lockedNow.Before(*scheduledStart) {
			if in.Action == "cancel_schedule" {
				return empty, ErrConflict
			}
			if _, e = tx.Exec(ctx, `UPDATE subscription_commercial_offers SET current_revision=scheduled_revision,scheduled_revision=NULL,scheduled_starts_at=NULL WHERE id=$1`, in.ID); e != nil {
				return empty, e
			}
			current = scheduled
			scheduled = nil
			scheduledStart = nil
		}

		var latest int64
		if e = tx.QueryRow(ctx, `SELECT COALESCE(max(revision),0) FROM subscription_commercial_revisions WHERE offer_id=$1`, in.ID).Scan(&latest); e != nil {
			return empty, e
		}
		switch in.Action {
		case "draft":
			d := in.Draft
			_, e = tx.Exec(ctx, `INSERT INTO subscription_commercial_revisions(offer_id,revision,plan,paid_months,base_price_rial,name,description,display_priority,recommended,starts_at,ends_at) VALUES($1,$2,'pro',$3,$4,$5,$6,$7,$8,$9,$10)`, in.ID, latest+1, d.PaidMonths, int64(d.PriceRial), d.Name, d.Description, d.Priority, d.Recommended, d.StartsAt.UTC(), d.EndsAt)
			if e != nil {
				return empty, e
			}
			if !created {
				_, e = tx.Exec(ctx, `UPDATE subscription_commercial_offers SET state=state WHERE id=$1`, in.ID)
				if e != nil {
					return empty, e
				}
			}
		case "activate":
			// Explicitly re-enable the last published revision, without promoting
			// a newer draft or creating a new price variant.
			if state != "inactive" || current == nil || *current != in.Revision {
				return empty, ErrConflict
			}
			var price int64
			var expired bool
			e = tx.QueryRow(ctx, `SELECT q.base_price_rial,COALESCE(r.ends_at<=clock_timestamp(),false) FROM subscription_commercial_publications q JOIN subscription_commercial_revisions r ON r.offer_id=q.offer_id AND r.revision=q.revision WHERE q.offer_id=$1 AND q.revision=$2 AND q.plan='pro'`, in.ID, in.Revision).Scan(&price, &expired)
			if e != nil {
				return empty, e
			}
			if expired {
				return empty, ErrInvalid
			}
			if s.Finance == nil || price < s.Finance.MinimumPaymentRial() {
				return empty, &FieldError{"مبلغ از حداقل درگاه کمتر است یا تنظیمات درگاه در دسترس نیست."}
			}
			if _, e = tx.Exec(ctx, `UPDATE subscription_commercial_offers SET state='active' WHERE id=$1`, in.ID); e != nil {
				return empty, e
			}
		case "publish":
			if scheduled != nil || latest != in.Revision || latest == 0 || (current != nil && *current > in.Revision) || (state == "active" && current != nil && *current == in.Revision) {
				return empty, ErrConflict
			}
			var months int
			var price int64
			var expired, future bool
			var startsAt time.Time
			e = tx.QueryRow(ctx, `SELECT paid_months,base_price_rial,COALESCE(ends_at<=$3,false),starts_at>$3,starts_at FROM subscription_commercial_revisions WHERE offer_id=$1 AND revision=$2 AND plan='pro'`, in.ID, in.Revision, lockedNow).Scan(&months, &price, &expired, &future, &startsAt)
			if e != nil {
				return empty, e
			}
			if expired {
				return empty, ErrInvalid
			}
			schedule := future && state == "active"
			if schedule {
				var covered bool
				if current == nil {
					return empty, ErrConflict
				}
				if e = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM subscription_commercial_revisions WHERE offer_id=$1 AND revision=$2 AND starts_at<=$3 AND (ends_at IS NULL OR ends_at>=$4))`, in.ID, *current, lockedNow, startsAt).Scan(&covered); e != nil {
					return empty, e
				}
				if !covered {
					return empty, ErrConflict
				}
			}
			if s.Finance == nil || price < s.Finance.MinimumPaymentRial() {
				return empty, &FieldError{"مبلغ از حداقل درگاه کمتر است یا تنظیمات درگاه در دسترس نیست."}
			}
			if current != nil && *current != in.Revision {
				var tied bool
				cutover := lockedNow
				if schedule {
					cutover = startsAt
				}
				if e = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM subscription_commercial_promotion_publications WHERE offer_id=$1 AND offer_revision=$2 AND state='published' AND ends_at>$3)`, in.ID, *current, cutover).Scan(&tied); e != nil {
					return empty, e
				}
				if tied {
					return empty, ErrConflict
				}
			}
			variant := fmt.Sprintf("%s-r%d", in.ID, in.Revision)
			var published bool
			if e = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM subscription_commercial_publications WHERE offer_id=$1 AND revision=$2 AND plan='pro' AND paid_months=$3 AND base_price_rial=$4 AND variant_id=$5)`, in.ID, in.Revision, months, price, variant).Scan(&published); e != nil {
				return empty, e
			}
			if !published {
				if _, e = tx.Exec(ctx, `INSERT INTO subscription_offers(catalogue_version,offer_id,plan,paid_months,price_rial,potential_first_purchase_bonus_months) VALUES('dynamic-pro-v1',$1,'pro',$2,$3,0)`, variant, months, price); e != nil {
					return empty, e
				}
				if _, e = tx.Exec(ctx, `INSERT INTO subscription_commercial_publications(offer_id,revision,plan,paid_months,base_price_rial,variant_id) VALUES($1,$2,'pro',$3,$4,$5)`, in.ID, in.Revision, months, price, variant); e != nil {
					return empty, e
				}
			}
			if schedule {
				_, e = tx.Exec(ctx, `UPDATE subscription_commercial_offers SET scheduled_revision=$2,scheduled_starts_at=$3 WHERE id=$1`, in.ID, in.Revision, startsAt)
			} else {
				_, e = tx.Exec(ctx, `UPDATE subscription_commercial_offers SET current_revision=$2,state='active' WHERE id=$1`, in.ID, in.Revision)
			}
			if e != nil {
				return empty, e
			}
		case "cancel_schedule":
			if scheduled == nil {
				return empty, ErrConflict
			}
			if _, e = tx.Exec(ctx, `UPDATE subscription_commercial_offers SET scheduled_revision=NULL,scheduled_starts_at=NULL WHERE id=$1`, in.ID); e != nil {
				return empty, e
			}
		case "deactivate", "archive":
			if in.Action == "deactivate" && (current == nil || state != "active") {
				return empty, ErrConflict
			}
			next := "inactive"
			if in.Action == "archive" {
				next = "archived"
			}
			if _, e = tx.Exec(ctx, `UPDATE subscription_commercial_offers SET state=$2,scheduled_revision=CASE WHEN $2='archived' THEN NULL ELSE scheduled_revision END,scheduled_starts_at=CASE WHEN $2='archived' THEN NULL ELSE scheduled_starts_at END WHERE id=$1`, in.ID, next); e != nil {
				return empty, e
			}
		}
		after, e := commercialOfferSnapshot(ctx, tx, in.ID)
		if e != nil {
			return empty, e
		}
		summary, e := json.Marshal(map[string]json.RawMessage{"before": before, "after": after})
		if e != nil {
			return empty, e
		}
		if _, e = tx.Exec(ctx, `INSERT INTO audit_entries(realm,actor_id,action,resource_id,reason,request_id,change_summary) VALUES('admin',$1,$2,$3,$4,$5,$6::jsonb)`, p.ID, "subscription.offer."+in.Action, in.ID, in.Reason, requestID, string(summary)); e != nil {
			return empty, e
		}
		return result(after)
	})
	return out, commercialDBError(e)
}

type CommercialOverview struct {
	AsOf                    time.Time         `json:"as_of"`
	DynamicAdmission        bool              `json:"dynamic_admission"`
	DynamicAdmissionVersion int64             `json:"dynamic_admission_version"`
	Offers                  []json.RawMessage `json:"offers"`
	NextCursor              string            `json:"next_cursor"`
	Total                   int64             `json:"total"`
	Active                  int64             `json:"active"`
	Archived                int64             `json:"archived"`
}

func (s *Service) CommercialCatalogueOverview(ctx context.Context, p Principal, cursor, requestID string) (out CommercialOverview, err error) {
	if cursor != "" && !commercialOfferID.MatchString(cursor) {
		return out, ErrInvalid
	}
	out.Offers = []json.RawMessage{}
	err = postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		if e := s.authorize(ctx, tx, p, PermissionSubscriptionCatalogueRead); e != nil {
			return e
		}
		if e := tx.QueryRow(ctx, `SELECT statement_timestamp(),enabled,version FROM subscription_dynamic_admission WHERE singleton`).Scan(&out.AsOf, &out.DynamicAdmission, &out.DynamicAdmissionVersion); e != nil {
			return e
		}
		if e := tx.QueryRow(ctx, `SELECT count(*),count(*) FILTER(WHERE o.state='active' AND r.starts_at<=$1 AND (r.ends_at IS NULL OR r.ends_at>$1)),count(*) FILTER(WHERE o.state='archived') FROM subscription_commercial_offers o LEFT JOIN subscription_commercial_revisions r ON r.offer_id=o.id AND r.revision=(CASE WHEN o.scheduled_starts_at<=$1 THEN o.scheduled_revision ELSE o.current_revision END)`, out.AsOf).Scan(&out.Total, &out.Active, &out.Archived); e != nil {
			return e
		}
		rows, e := tx.Query(ctx, `SELECT o.id,jsonb_build_object('id',o.id,'plan',o.plan,'version',o.version,'state',o.state,'current_revision',(CASE WHEN o.scheduled_starts_at<=$2 THEN o.scheduled_revision ELSE o.current_revision END),'current',(SELECT to_jsonb(r)||jsonb_build_object('base_price_rial',r.base_price_rial::text) FROM subscription_commercial_revisions r WHERE r.offer_id=o.id AND r.revision=(CASE WHEN o.scheduled_starts_at<=$2 THEN o.scheduled_revision ELSE o.current_revision END)),'scheduled_revision',CASE WHEN o.scheduled_starts_at>$2 THEN o.scheduled_revision ELSE NULL END,'scheduled',(SELECT to_jsonb(r)||jsonb_build_object('base_price_rial',r.base_price_rial::text) FROM subscription_commercial_revisions r WHERE r.offer_id=o.id AND r.revision=o.scheduled_revision AND o.scheduled_starts_at>$2),'latest',(SELECT to_jsonb(r)||jsonb_build_object('base_price_rial',r.base_price_rial::text) FROM subscription_commercial_revisions r WHERE r.offer_id=o.id ORDER BY r.revision DESC LIMIT 1)) FROM subscription_commercial_offers o WHERE o.id>$1 ORDER BY o.id LIMIT 21`, cursor, out.AsOf)
		if e != nil {
			return e
		}
		defer rows.Close()
		last := ""
		for rows.Next() {
			var id string
			var raw json.RawMessage
			if e = rows.Scan(&id, &raw); e != nil {
				return e
			}
			if len(out.Offers) == 20 {
				out.NextCursor = last
				break
			}
			out.Offers = append(out.Offers, raw)
			last = id
		}
		rows.Close()
		if e = rows.Err(); e != nil {
			return e
		}
		return audit(ctx, tx, p, "subscription.catalogue.read", "subscriptions", p.Purpose, requestID)
	})
	return
}
