package admin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"vaghty.com/barbers/internal/postgres"
	"vaghty.com/barbers/internal/subscription"
)

type CommercialPromotionDraft struct {
	Kind         subscription.CommercialPromotionKind `json:"kind"`
	AmountRial   subscription.Rial                    `json:"amount_rial"`
	BasisPoints  int64                                `json:"basis_points"`
	Audience     subscription.CommercialAudience      `json:"audience"`
	TotalLimit   int64                                `json:"total_limit"`
	AccountLimit int64                                `json:"account_limit"`
	Label        string                               `json:"label"`
	StartsAt     time.Time                            `json:"starts_at"`
	EndsAt       time.Time                            `json:"ends_at"`
}
type CommercialPromotionInput struct {
	ID            string                    `json:"id"`
	OfferID       string                    `json:"offer_id"`
	OfferRevision int64                     `json:"offer_revision"`
	Revision      int64                     `json:"revision"`
	Version       int64                     `json:"version"`
	Action        string                    `json:"action"`
	Draft         *CommercialPromotionDraft `json:"draft"`
	Confirmed     bool                      `json:"confirmed"`
	Reason        string                    `json:"reason"`
}

// All accepted mutations advance exactly one monotonic component under the
// stable logical offer lock (new revision, publication, or termination).
func promotionVersion(ctx context.Context, tx pgx.Tx, id string) (latest, version int64, e error) {
	e = tx.QueryRow(ctx, `SELECT COALESCE(max(revision),0),COALESCE(max(revision),0)+(SELECT COALESCE(sum(version),0)::bigint FROM subscription_commercial_promotion_publications WHERE promotion_id=$1) FROM subscription_commercial_promotion_revisions WHERE promotion_id=$1`, id).Scan(&latest, &version)
	return
}
func promotionSnapshot(ctx context.Context, tx pgx.Tx, id string, target int64) (json.RawMessage, error) {
	var out json.RawMessage
	e := tx.QueryRow(ctx, `SELECT jsonb_build_object('id',p.id,'offer_id',p.offer_id,'version',COALESCE((SELECT max(revision) FROM subscription_commercial_promotion_revisions WHERE promotion_id=p.id),0)+(SELECT COALESCE(sum(version),0) FROM subscription_commercial_promotion_publications WHERE promotion_id=p.id),'latest',(SELECT to_jsonb(r)||jsonb_build_object('base_price_rial',r.base_price_rial::text,'payable_rial',r.payable_rial::text,'discount_value',r.discount_value::text,'total_limit',r.total_limit::text,'per_account_limit',r.per_account_limit::text) FROM subscription_commercial_promotion_revisions r WHERE r.promotion_id=p.id ORDER BY r.revision DESC LIMIT 1),'publication',(SELECT to_jsonb(q)||jsonb_build_object('base_price_rial',q.base_price_rial::text,'payable_rial',q.payable_rial::text) FROM subscription_commercial_promotion_publications q WHERE q.promotion_id=p.id AND q.revision=$2)) FROM subscription_commercial_promotions p WHERE p.id=$1`, id, target).Scan(&out)
	return out, e
}
func nullableLimit(v int64) any {
	if v == 0 {
		return nil
	}
	return v
}
func (s *Service) ChangeCommercialPromotion(ctx context.Context, p Principal, key, requestID string, in CommercialPromotionInput) (postgres.Result, error) {
	empty := postgres.Result{}
	if !commercialOfferID.MatchString(in.ID) || !commercialOfferID.MatchString(in.OfferID) || in.OfferID == "basic-free" || in.Version < 0 || !validText(in.Reason, 8, 500) {
		return empty, ErrInvalid
	}
	switch in.Action {
	case "draft":
		if in.Draft == nil || in.Revision != 0 || in.OfferRevision <= 0 || !validText(in.Draft.Label, 1, 100) || in.Draft.TotalLimit > 1000000000 || in.Draft.AccountLimit > 1000000000 {
			return empty, ErrInvalid
		}
	case "publish":
		if in.Draft != nil || in.Version <= 0 || in.Revision <= 0 || in.OfferRevision <= 0 || !in.Confirmed {
			return empty, ErrInvalid
		}
	case "terminate":
		if in.Draft != nil || in.Version <= 0 || in.Revision <= 0 || in.OfferRevision != 0 || !in.Confirmed {
			return empty, ErrInvalid
		}
	default:
		return empty, ErrInvalid
	}
	body, e := json.Marshal(in)
	if e != nil {
		return empty, ErrInvalid
	}
	right := PermissionSubscriptionPromotionsManage
	out, e := postgres.Execute(ctx, s.DB, postgres.Command{Realm: "admin", ActorID: p.ID, Operation: "subscription.promotion.change", Key: key, Body: body, Authorize: func(tx pgx.Tx) error { return s.management(ctx, tx, p, right) }}, func(tx pgx.Tx) (postgres.Result, error) {
		var basePlan, state string
		var current, scheduled *int64
		var scheduledStart *time.Time
		e := tx.QueryRow(ctx, `SELECT plan,state,current_revision,scheduled_revision,scheduled_starts_at FROM subscription_commercial_offers WHERE id=$1 FOR UPDATE`, in.OfferID).Scan(&basePlan, &state, &current, &scheduled, &scheduledStart)
		if errors.Is(e, pgx.ErrNoRows) {
			return empty, ErrMissing
		}
		if e != nil {
			return empty, e
		}
		if basePlan != "pro" {
			return empty, ErrInvalid
		}
		if e = s.management(ctx, tx, p, right); e != nil {
			return empty, e
		}
		var now time.Time
		if e = tx.QueryRow(ctx, `SELECT clock_timestamp()`).Scan(&now); e != nil {
			return empty, e
		}
		if scheduled != nil && scheduledStart != nil && !now.Before(*scheduledStart) {
			current = scheduled
			scheduledStart = nil
		}

		var associated string
		e = tx.QueryRow(ctx, `SELECT offer_id FROM subscription_commercial_promotions WHERE id=$1`, in.ID).Scan(&associated)
		created := errors.Is(e, pgx.ErrNoRows)
		var before json.RawMessage
		if created {
			if in.Action != "draft" || in.Version != 0 {
				return empty, ErrMissing
			}
			if _, e = tx.Exec(ctx, `INSERT INTO subscription_commercial_promotions(id,offer_id) VALUES($1,$2)`, in.ID, in.OfferID); e != nil {
				return empty, e
			}
			before = json.RawMessage(`null`)
		} else if e != nil {
			return empty, e
		} else if associated != in.OfferID {
			return empty, ErrConflict
		} else {
			before, e = promotionSnapshot(ctx, tx, in.ID, in.Revision)
			if e != nil {
				return empty, e
			}
		}
		latest, version, e := promotionVersion(ctx, tx, in.ID)
		if e != nil {
			return empty, e
		}
		if version != in.Version {
			return empty, ErrConflict
		}
		if e = s.management(ctx, tx, p, right); e != nil {
			return empty, e
		}
		var target int64
		if in.Action == "terminate" {
			tag, e := tx.Exec(ctx, `UPDATE subscription_commercial_promotion_publications SET state='terminated' WHERE promotion_id=$1 AND revision=$2 AND offer_id=$3 AND state='published'`, in.ID, in.Revision, in.OfferID)
			if e != nil {
				return empty, e
			}
			if tag.RowsAffected() != 1 {
				return empty, ErrConflict
			}
			target = in.Revision
		} else {
			if state != "active" || current == nil || *current != in.OfferRevision {
				return empty, ErrConflict
			}
			b := subscription.CommercialOfferRevision{ID: in.OfferID, Revision: in.OfferRevision, CatalogueVersion: subscription.DynamicCatalogueVersion, Plan: subscription.Pro}
			var basePrice int64
			var baseVariant string
			var baseStart time.Time
			var baseEnd *time.Time
			e = tx.QueryRow(ctx, `SELECT r.paid_months,r.base_price_rial,q.variant_id,r.starts_at,r.ends_at FROM subscription_commercial_revisions r JOIN subscription_commercial_publications q USING(offer_id,revision) WHERE r.offer_id=$1 AND r.revision=$2 AND r.plan='pro'`, in.OfferID, in.OfferRevision).Scan(&b.Months, &basePrice, &baseVariant, &baseStart, &baseEnd)
			if e != nil {
				return empty, e
			}
			b.BasePrice = subscription.Rial(basePrice)
			if in.Action == "draft" {
				d := in.Draft
				target = latest + 1
				promo := subscription.CommercialPromotion{ID: in.ID, Revision: target, OfferID: in.OfferID, OfferRevision: in.OfferRevision, Published: true, StartsAt: d.StartsAt.UTC(), EndsAt: d.EndsAt.UTC(), Kind: d.Kind, AmountRial: d.AmountRial, BasisPoints: d.BasisPoints, Audience: d.Audience, TotalLimit: d.TotalLimit, AccountLimit: d.AccountLimit}
				quote, e := subscription.ResolveCommercialQuote(b, []subscription.CommercialPromotion{promo}, promo.StartsAt, subscription.CommercialEligibility{Known: true, Existing: promo.Audience == subscription.CommercialExisting}, 10)
				if e != nil || quote.PromotionID != in.ID || promo.StartsAt.Before(baseStart) || (baseEnd != nil && promo.EndsAt.After(*baseEnd)) || (scheduledStart != nil && promo.EndsAt.After(*scheduledStart)) {
					return empty, ErrInvalid
				}
				value := int64(d.AmountRial)
				if d.Kind == subscription.CommercialPercentBPS {
					value = d.BasisPoints
				}
				_, e = tx.Exec(ctx, `INSERT INTO subscription_commercial_promotion_revisions(promotion_id,revision,offer_id,offer_revision,plan,paid_months,base_price_rial,base_variant_id,kind,discount_value,payable_rial,label,starts_at,ends_at,total_limit,per_account_limit,eligibility) VALUES($1,$2,$3,$4,'pro',$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16)`, in.ID, target, in.OfferID, in.OfferRevision, b.Months, basePrice, baseVariant, string(d.Kind), value, int64(quote.Payable), d.Label, promo.StartsAt, promo.EndsAt, nullableLimit(d.TotalLimit), nullableLimit(d.AccountLimit), string(d.Audience))
				if e != nil {
					return empty, e
				}
			} else {
				if in.Revision != latest {
					return empty, ErrConflict
				}
				target = in.Revision
				var months int
				var price, payable, offerRev int64
				var starts, ends, now time.Time
				var variant string
				e = tx.QueryRow(ctx, `SELECT paid_months,base_price_rial,payable_rial,offer_revision,base_variant_id,starts_at,ends_at,clock_timestamp() FROM subscription_commercial_promotion_revisions WHERE promotion_id=$1 AND revision=$2 AND offer_id=$3`, in.ID, target, in.OfferID).Scan(&months, &price, &payable, &offerRev, &variant, &starts, &ends, &now)
				if e != nil {
					return empty, e
				}
				if offerRev != *current || months != b.Months || price != basePrice || variant != baseVariant || !ends.After(now) || starts.Before(baseStart) || (baseEnd != nil && ends.After(*baseEnd)) || (scheduledStart != nil && ends.After(*scheduledStart)) {
					return empty, ErrConflict
				}
				if s.Finance == nil || payable < s.Finance.MinimumPaymentRial() {
					return empty, &FieldError{"مبلغ از حداقل درگاه کمتر است یا تنظیمات درگاه در دسترس نیست."}
				}
				var conflict bool
				if e = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM subscription_commercial_promotion_publications WHERE offer_id=$1 AND state='published' AND starts_at<$3 AND $2<ends_at)`, in.OfferID, starts, ends).Scan(&conflict); e != nil {
					return empty, e
				}
				if conflict {
					return empty, ErrConflict
				}
				v := fmt.Sprintf("promo-%s-r%d", in.ID, target)
				if _, e = tx.Exec(ctx, `INSERT INTO subscription_offers(catalogue_version,offer_id,plan,paid_months,price_rial,potential_first_purchase_bonus_months) VALUES('dynamic-pro-v1',$1,'pro',$2,$3,0)`, v, months, payable); e != nil {
					return empty, e
				}
				if _, e = tx.Exec(ctx, `INSERT INTO subscription_commercial_promotion_publications(promotion_id,revision,offer_id,offer_revision,plan,paid_months,base_price_rial,payable_rial,starts_at,ends_at,variant_id) VALUES($1,$2,$3,$4,'pro',$5,$6,$7,$8,$9,$10)`, in.ID, target, in.OfferID, offerRev, months, price, payable, starts, ends, v); e != nil {
					return empty, e
				}
			}
		}
		after, e := promotionSnapshot(ctx, tx, in.ID, target)
		if e != nil {
			return empty, e
		}
		summary, e := json.Marshal(map[string]json.RawMessage{"before": before, "after": after})
		if e != nil {
			return empty, e
		}
		if _, e = tx.Exec(ctx, `INSERT INTO audit_entries(realm,actor_id,action,resource_id,reason,request_id,change_summary) VALUES('admin',$1,$2,$3,$4,$5,$6::jsonb)`, p.ID, "subscription.promotion."+in.Action, in.ID, in.Reason, requestID, string(summary)); e != nil {
			return empty, e
		}
		return result(after)
	})
	return out, commercialDBError(e)
}

type CommercialPromotionsList struct {
	AsOf       time.Time         `json:"as_of"`
	Items      []json.RawMessage `json:"items"`
	NextCursor string            `json:"next_cursor"`
}

func (s *Service) CommercialPromotions(ctx context.Context, p Principal, cursor, requestID string) (out CommercialPromotionsList, err error) {
	if cursor != "" && !commercialOfferID.MatchString(cursor) {
		return out, ErrInvalid
	}
	out.Items = []json.RawMessage{}
	err = postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		if e := s.authorize(ctx, tx, p, PermissionSubscriptionCatalogueRead); e != nil {
			return e
		}
		if e := tx.QueryRow(ctx, `SELECT statement_timestamp()`).Scan(&out.AsOf); e != nil {
			return e
		}
		rows, e := tx.Query(ctx, `SELECT p.id,jsonb_build_object('id',p.id,'offer_id',p.offer_id,'version',COALESCE((SELECT max(revision) FROM subscription_commercial_promotion_revisions WHERE promotion_id=p.id),0)+(SELECT COALESCE(sum(version),0) FROM subscription_commercial_promotion_publications WHERE promotion_id=p.id),'latest',(SELECT to_jsonb(r)||jsonb_build_object('base_price_rial',r.base_price_rial::text,'payable_rial',r.payable_rial::text,'discount_value',r.discount_value::text,'total_limit',r.total_limit::text,'per_account_limit',r.per_account_limit::text) FROM subscription_commercial_promotion_revisions r WHERE r.promotion_id=p.id ORDER BY r.revision DESC LIMIT 1),'publications',COALESCE((SELECT jsonb_agg(q.data ORDER BY q.revision DESC) FROM (SELECT revision,to_jsonb(a)||jsonb_build_object('base_price_rial',a.base_price_rial::text,'payable_rial',a.payable_rial::text) AS data FROM subscription_commercial_promotion_publications a WHERE a.promotion_id=p.id ORDER BY revision DESC LIMIT 20) q),'[]'::jsonb)) FROM subscription_commercial_promotions p WHERE id>$1 ORDER BY id LIMIT 21`, cursor)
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
			if len(out.Items) == 20 {
				out.NextCursor = last
				break
			}
			out.Items = append(out.Items, raw)
			last = id
		}
		rows.Close()
		if e = rows.Err(); e != nil {
			return e
		}
		return audit(ctx, tx, p, "subscription.promotions.read", "subscriptions", p.Purpose, requestID)
	})
	return
}
