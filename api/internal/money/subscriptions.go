package money

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5"
	"strings"
	"time"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/postgres"
	"vaghty.com/barbers/internal/subscription"
)

func (s *Store) ClaimReferral(ctx context.Context, provider int64, key, code string) (postgres.Result, error) {
	code = strings.ToLower(strings.TrimSpace(code))
	return s.Command(ctx, "provider", provider, key, "referral.claim", map[string]string{"code": code}, func(tx pgx.Tx) (any, error) {
		if _, e := tx.Exec(ctx, `SELECT id FROM providers WHERE id=$1 FOR UPDATE`, provider); e != nil {
			return nil, e
		}
		var existing string
		e := tx.QueryRow(ctx, `SELECT code FROM marketing_referral_claims WHERE provider_id=$1`, provider).Scan(&existing)
		if e == nil {
			if existing != code {
				return nil, ErrConflict
			}
			return map[string]string{"code": code}, nil
		}
		if !errors.Is(e, pgx.ErrNoRows) {
			return nil, e
		}
		var hasBusiness bool
		if e = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM businesses WHERE owner_id=$1)`, provider).Scan(&hasBusiness); e != nil {
			return nil, e
		}
		if hasBusiness {
			return nil, ErrConflict
		}
		var agent string
		if e = tx.QueryRow(ctx, `SELECT r.staff_id FROM marketing_referral_codes r JOIN admin_staff u ON u.id=r.staff_id WHERE r.code=$1 AND r.active AND u.active`, code).Scan(&agent); e != nil {
			return nil, ErrInvalid
		}
		_, e = tx.Exec(ctx, `INSERT INTO marketing_referral_claims(provider_id,code,staff_id) VALUES($1,$2,$3)`, provider, code, agent)
		return map[string]string{"code": code}, e
	})
}
func (s *Store) PurchaseSubscription(ctx context.Context, provider int64, key, offerID string) (postgres.Result, error) {
	offer, e := subscription.OfferByID(offerID)
	if e != nil {
		return postgres.Result{}, ErrInvalid
	}
	return s.Command(ctx, "provider", provider, key, "subscription.purchase", map[string]string{"offer_id": offerID}, func(tx pgx.Tx) (any, error) {
		var business string
		if e := tx.QueryRow(ctx, `SELECT id FROM businesses WHERE owner_id=$1 FOR UPDATE`, provider).Scan(&business); e != nil {
			return nil, ErrMissing
		}
		var enabled bool
		var policyVersion, catalogue string
		var gates []byte
		if e := tx.QueryRow(ctx, `SELECT c.sales_enabled,c.active_catalogue_version,COALESCE(c.policy_version,''),COALESCE(p.approved_gates,'{}'::jsonb) FROM subscription_controls c LEFT JOIN subscription_policy_versions p ON p.id=c.policy_version WHERE c.singleton`).Scan(&enabled, &catalogue, &policyVersion, &gates); e != nil {
			return nil, e
		}
		var policy subscription.PolicyGates
		if e := json.Unmarshal(gates, &policy); e != nil {
			return nil, e
		}
		if !s.PaymentsEnabled || catalogue != subscription.CatalogueVersion || policyVersion == "" || policy.AdmitPurchase(enabled) != nil {
			return nil, ErrUnavailable
		}
		// A reload/retry must reuse the outstanding invoice, never create another charge.
		var pending string
		e := tx.QueryRow(ctx, `SELECT payment_id FROM subscription_orders WHERE business_id=$1 AND state IN ('awaiting_payment','review') AND payment_id IS NOT NULL ORDER BY created_at LIMIT 1`, business).Scan(&pending)
		if e == nil {
			return map[string]string{"payment_id": pending}, nil
		}
		if !errors.Is(e, pgx.ErrNoRows) {
			return nil, e
		}
		id := identity.NewID("sub")
		snapshot, e := json.Marshal(offer)
		if e != nil {
			return nil, e
		}
		if _, e = tx.Exec(ctx, `INSERT INTO subscription_orders(id,business_id,provider_id,catalogue_version,offer_id,offer_snapshot,price_rial,policy_version) VALUES($1,$2,$3,$4,$5,$6,$7,$8)`, id, business, provider, offer.CatalogueVersion, offer.ID, snapshot, int64(offer.PriceRial), policyVersion); e != nil {
			return nil, e
		}
		p, e := s.createPayment(ctx, tx, "provider", provider, "subscription", "", int64(offer.PriceRial), 0)
		if e != nil {
			return nil, e
		}
		if _, e = tx.Exec(ctx, `UPDATE subscription_orders SET payment_id=$2 WHERE id=$1`, id, p.ID); e != nil {
			return nil, e
		}
		return map[string]string{"order_id": id, "payment_id": p.ID}, nil
	})
}

// Called before locking payment/accounts, matching the order used at checkout.
func lockSubscription(ctx context.Context, tx pgx.Tx, paymentID string) error {
	var business string
	if e := tx.QueryRow(ctx, `SELECT business_id FROM subscription_orders WHERE payment_id=$1`, paymentID).Scan(&business); e != nil {
		return e
	}
	if _, e := tx.Exec(ctx, `SELECT id FROM businesses WHERE id=$1 FOR UPDATE`, business); e != nil {
		return e
	}
	_, e := tx.Exec(ctx, `SELECT id FROM subscription_orders WHERE payment_id=$1 FOR UPDATE`, paymentID)
	return e
}
func captureSubscription(ctx context.Context, tx pgx.Tx, paymentID string, amount int64, reference string) error {
	var id, business, policyVersion string
	var months int
	var first bool
	var gates []byte
	e := tx.QueryRow(ctx, `SELECT o.id,o.business_id,(o.offer_snapshot->>'paid_months')::integer,o.policy_version,o.first_sale_candidate,p.approved_gates FROM subscription_orders o JOIN subscription_policy_versions p ON p.id=o.policy_version WHERE o.payment_id=$1`, paymentID).Scan(&id, &business, &months, &policyVersion, &first, &gates)
	if e != nil {
		return e
	}
	var policy subscription.PolicyGates
	if e = json.Unmarshal(gates, &policy); e != nil {
		return e
	}
	var now time.Time
	if e = tx.QueryRow(ctx, `SELECT clock_timestamp()`).Scan(&now); e != nil {
		return e
	}
	var current subscription.Term
	e = tx.QueryRow(ctx, `SELECT min(starts_at),max(ends_at),anchor_at FROM subscription_grants WHERE business_id=$1 AND state='active' GROUP BY anchor_at HAVING min(starts_at)<=clock_timestamp() AND max(ends_at)>clock_timestamp() ORDER BY max(ends_at) DESC LIMIT 1`, business).Scan(&current.StartsAt, &current.EndsAt, &current.AnchorAt)
	var previous *subscription.Term
	if e == nil {
		previous = &current
	} else if !errors.Is(e, pgx.ErrNoRows) {
		return e
	}
	term, e := subscription.ResolveApprovedTerm(policy, now, months, 0, previous)
	if e != nil {
		return e
	}
	start := term.StartsAt
	if previous != nil {
		start = previous.EndsAt
	}
	if _, e = tx.Exec(ctx, `INSERT INTO subscription_captures(order_id,payment_id,source_reference,captured_rial,paid_at) VALUES($1,$2,$3,$4,$5)`, id, paymentID, reference, amount, now); e != nil {
		return e
	}
	if first {
		if _, e = tx.Exec(ctx, `INSERT INTO subscription_first_sales(business_id,order_id) VALUES($1,$2)`, business, id); e != nil {
			return e
		}
	}
	if _, e = tx.Exec(ctx, `UPDATE subscription_orders SET state='paid' WHERE id=$1`, id); e != nil {
		return e
	}
	if _, e = tx.Exec(ctx, `INSERT INTO subscription_grants(id,business_id,source_order_id,source_kind,source_reference,months,recorded_by,policy_version,state,starts_at,ends_at,anchor_at) VALUES($1,$2,$3,'paid',$4,$5,'verified-gateway',$6,'active',$7,$8,$9)`, identity.NewID("grant"), business, id, "capture:"+paymentID, months, policyVersion, start, term.EndsAt, term.AnchorAt); e != nil {
		return e
	}
	if e = Transfer(ctx, tx, "capture:"+paymentID, "system:clearing", "system:subscriptions", amount, "subscription.capture", id); e != nil {
		return e
	}
	if first && policy.Commission {
		var agent string
		var wallet int64
		e = tx.QueryRow(ctx, `SELECT m.staff_id,m.wallet_provider_id FROM marketing_agent_businesses b JOIN marketing_agents m ON m.staff_id=b.staff_id JOIN admin_staff u ON u.id=m.staff_id WHERE b.business_id=$1 AND u.active`, business).Scan(&agent, &wallet)
		if errors.Is(e, pgx.ErrNoRows) {
			return nil
		}
		if e != nil {
			return e
		}
		commission, e := subscription.FirstSubscriptionCommission(subscription.Rial(amount))
		if e != nil {
			return e
		}
		if e = LockWallet(ctx, tx, "provider", wallet); e != nil {
			return e
		}
		if e = Transfer(ctx, tx, "commission:"+id, "system:subscriptions", Account("provider", wallet), int64(commission), "subscription.commission", id); e != nil {
			return e
		}
		_, e = tx.Exec(ctx, `INSERT INTO marketing_commissions(order_id,staff_id,wallet_provider_id,amount_rial) VALUES($1,$2,$3,$4)`, id, agent, wallet, int64(commission))
		return e
	}
	return nil
}
