package money

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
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

var (
	ErrReferral     = errors.New("subscription.referral_invalid")
	proReferralCode = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{3,39}$`)
)

type SubscriptionCheckout struct {
	OfferID           string `json:"offer_id"`
	InviteCode        string `json:"invite_code,omitempty"`
	ReferralCode      string `json:"referral_code,omitempty"`
	OfferRevision     string `json:"offer_revision,omitempty"`
	ExpectedPriceRial string `json:"expected_price_rial,omitempty"`
}

type subscriptionCheckoutReceipt struct {
	OrderID   string `json:"order_id"`
	PaymentID string `json:"payment_id"`
}

// PurchaseSubscription keeps the original operation and exact request hash so
// a committed historical Basic purchase can still replay its original receipt.
func (s *Store) PurchaseSubscription(ctx context.Context, provider int64, key, offerID string) (postgres.Result, error) {
	return s.CheckoutSubscription(ctx, provider, key, SubscriptionCheckout{OfferID: offerID})
}

func (s *Store) ProSalesConfigured() bool {
	return s != nil && s.DB != nil && s.ProSalesEnabled && s.PaymentsEnabled && s.Gateway != nil
}

func (s *Store) AvailableProOffers() []subscription.Offer {
	offers := subscription.ProCatalogue()
	if s != nil && s.Pro24MonthEnabled {
		return offers
	}
	return slices.DeleteFunc(offers, func(offer subscription.Offer) bool { return offer.PaidMonths == 24 })
}

func (s *Store) ProSubscriptionSalesOpen(ctx context.Context) (bool, error) {
	if !s.ProSalesConfigured() {
		return false, nil
	}
	return (subscription.Store{DB: s.DB}).ProSalesOpen(ctx)
}

// publicProReferral returns only checkout admission, never staff identity.
func (s *Store) ValidProReferral(ctx context.Context, raw string) (bool, error) {
	code := strings.ToLower(strings.TrimSpace(raw))
	if !proReferralCode.MatchString(code) || s == nil || s.DB == nil {
		return false, nil
	}
	var valid bool
	err := s.DB.QueryRow(ctx, `SELECT EXISTS(
 SELECT 1 FROM marketing_referral_codes r JOIN marketing_agents m ON m.staff_id=r.staff_id
 JOIN admin_staff u ON u.id=m.staff_id
 WHERE r.code=$1 AND r.active AND u.active AND u.role='marketing_agent')`, code).Scan(&valid)
	return valid, err
}

func (s *Store) CheckoutSubscription(ctx context.Context, provider int64, key string, in SubscriptionCheckout) (postgres.Result, error) {
	out, checkoutErr := s.Command(ctx, "provider", provider, key, "subscription.purchase", in, func(tx pgx.Tx) (any, error) {
		if !s.ProSalesConfigured() {
			return nil, ErrUnavailable
		}
		dynamic := in.OfferRevision != "" || in.ExpectedPriceRial != ""
		var expected int64
		var offer subscription.Offer
		var err error
		if dynamic {
			if in.OfferRevision == "" || in.ExpectedPriceRial == "" {
				return nil, ErrInvalid
			}
			expected, err = Amount(in.ExpectedPriceRial)
			if err != nil || expected <= 0 || strconv.FormatInt(expected, 10) != in.ExpectedPriceRial {
				return nil, ErrInvalid
			}
		} else {
			offer, err = subscription.ProOfferByID(in.OfferID)
			if err != nil {
				return nil, ErrInvalid
			}
		}
		if _, err = tx.Exec(ctx, `SELECT set_config('vaghty.realm','provider',true),set_config('vaghty.provider_id',$1,true)`, strconv.FormatInt(provider, 10)); err != nil {
			return nil, err
		}
		// First-time workspace creation can hold the provider row before the
		// workspace guard. Do not enter the guarded checkout path until an
		// owned workspace already exists; the locked checks below still apply.
		var exists bool
		if err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM businesses WHERE owner_id=$1)`, provider).Scan(&exists); err != nil {
			return nil, err
		}
		if !exists {
			return nil, ErrMissing
		}
		if err = lockSubscriptionOwner(ctx, tx, provider); err != nil {
			return nil, err
		}
		// Shared lock order with capture: workspace guard, buyer account,
		// business, order, payment.
		var buyerPhone []byte
		if err = tx.QueryRow(ctx, `SELECT phone_cipher FROM providers WHERE id=$1 AND account_kind='business' FOR UPDATE`, provider).Scan(&buyerPhone); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, ErrMissing
			}
			return nil, err
		}
		var business string
		if err = tx.QueryRow(ctx, `SELECT id FROM businesses WHERE owner_id=$1 FOR UPDATE`, provider).Scan(&business); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, ErrMissing
			}
			return nil, err
		}
		var open bool
		if dynamic {
			open, err = subscription.DynamicSalesOpenTx(ctx, tx)
		} else {
			open, err = subscription.ProSalesOpenTx(ctx, tx)
		}
		if err != nil {
			return nil, err
		}
		if !open {
			return nil, ErrUnavailable
		}

		// A payable purchase can be resumed rather than charging again when
		// a tab reload creates a new idempotency key. A different offer/attribution
		// must wait for definitive resolution of the original gateway invoice.
		code, source := in.ReferralCode, "code"
		if in.InviteCode != "" {
			code, source = in.InviteCode, "invite"
		}
		requested := code != ""
		code = strings.ToLower(strings.TrimSpace(code))
		var pending subscriptionCheckoutReceipt
		var pendingOffer, pendingCatalogue, pendingBusiness, pendingCode, pendingSource string
		var pendingCount, pendingPrice int64
		var pendingStable string
		// An unresolved renewal from any historical catalogue retains its
		// financial obligation. Never create a second invoice or silently
		// choose between multiple unresolved orders.
		if dynamic {
			err = tx.QueryRow(ctx, `SELECT o.id,COALESCE(o.payment_id,''),o.offer_id,o.catalogue_version,o.business_id,COALESCE(a.code,''),COALESCE(a.source,''),count(*) OVER (),o.price_rial,COALESCE(x.offer_id,'')
   FROM subscription_orders o LEFT JOIN subscription_checkout_attribution a ON a.order_id=o.id LEFT JOIN subscription_commercial_orders x ON x.order_id=o.id
   WHERE o.provider_id=$1 AND o.state IN ('awaiting_payment','review') ORDER BY o.first_sale_candidate DESC,o.created_at,o.id LIMIT 1`, provider).
				Scan(&pending.OrderID, &pending.PaymentID, &pendingOffer, &pendingCatalogue, &pendingBusiness, &pendingCode, &pendingSource, &pendingCount, &pendingPrice, &pendingStable)
		} else {
			err = tx.QueryRow(ctx, `SELECT o.id,COALESCE(o.payment_id,''),o.offer_id,o.catalogue_version,o.business_id,COALESCE(a.code,''),COALESCE(a.source,''),count(*) OVER ()
   FROM subscription_orders o LEFT JOIN subscription_checkout_attribution a ON a.order_id=o.id
   WHERE o.provider_id=$1 AND o.state IN ('awaiting_payment','review')
   ORDER BY o.first_sale_candidate DESC,o.created_at,o.id LIMIT 1`, provider).
				Scan(&pending.OrderID, &pending.PaymentID, &pendingOffer, &pendingCatalogue, &pendingBusiness, &pendingCode, &pendingSource, &pendingCount)
		}
		if err == nil {
			same := pendingCatalogue == offer.CatalogueVersion && pendingOffer == offer.ID
			if dynamic {
				same = pendingCatalogue == subscription.DynamicCatalogueVersion && pendingStable == in.OfferID && pendingOffer == in.OfferRevision && pendingPrice == expected
			}
			if pendingCount == 1 && pendingBusiness == business && pending.PaymentID != "" && same && ((!requested && pendingCode == "") || requested && pendingCode == code && pendingSource == source) {
				return pending, nil
			}
			return nil, ErrConflict
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return nil, err
		}
		if s.subscriptionOnly && requested {
			return nil, ErrReferral
		}
		var resolved subscription.CommercialResolvedQuote
		if dynamic {
			resolved, err = subscription.ResolveCommercialQuoteTx(ctx, tx, provider, in.OfferID, subscription.Rial(s.MinimumPaymentRial()))
			if errors.Is(err, subscription.ErrOffer) {
				return nil, subscription.ErrCommercialQuoteStale
			}
			if err != nil {
				return nil, err
			}
			if err = resolved.RequireExpected(in.OfferRevision, subscription.Rial(expected)); err != nil {
				return nil, err
			}
			q := resolved.Quote
			offer = subscription.Offer{ID: resolved.VariantID, CatalogueVersion: q.CatalogueVersion, Plan: q.Plan, PaidMonths: q.Months, PriceRial: q.Payable}
		}
		if offer.PaidMonths == 24 && !s.Pro24MonthEnabled {
			return nil, ErrInvalid
		}

		agent := ""
		if requested {
			if !proReferralCode.MatchString(code) {
				return nil, ErrReferral
			}
			var staffPhone, walletPhone []byte
			err = tx.QueryRow(ctx, `SELECT m.staff_id,u.phone_key,w.phone_cipher
    FROM marketing_referral_codes r JOIN marketing_agents m ON m.staff_id=r.staff_id
    JOIN admin_staff u ON u.id=m.staff_id LEFT JOIN providers w ON w.id=m.wallet_provider_id
    WHERE r.code=$1 AND r.active AND u.active AND u.role='marketing_agent' FOR SHARE OF r,u`, code).
				Scan(&agent, &staffPhone, &walletPhone)
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, ErrReferral
			}
			if err != nil {
				return nil, err
			}
			if s.ReadBuyerPhone != nil && (s.MatchesStaffPhone != nil || len(walletPhone) > 0) {
				phone, e := s.ReadBuyerPhone(buyerPhone)
				if e != nil {
					return nil, e
				}
				if s.MatchesStaffPhone != nil && s.MatchesStaffPhone(phone, staffPhone) {
					return nil, ErrReferral
				}
				if len(walletPhone) > 0 {
					walletNumber, e := s.ReadBuyerPhone(walletPhone)
					if e != nil {
						return nil, e
					}
					if walletNumber == phone {
						return nil, ErrReferral
					}
				}
			}
		}

		orderID := identity.NewID("sub")
		snapshot, err := json.Marshal(offer)
		if err != nil {
			return nil, err
		}
		if _, err = tx.Exec(ctx, `INSERT INTO subscription_orders
   (id,business_id,provider_id,catalogue_version,offer_id,offer_snapshot,price_rial,policy_version)
   VALUES($1,$2,$3,$4,$5,$6,$7,$8)`,
			orderID, business, provider, offer.CatalogueVersion, offer.ID, snapshot, int64(offer.PriceRial), subscription.ProPolicyVersion); err != nil {
			return nil, err
		}
		if dynamic {
			q := resolved.Quote
			var promotionID, promotionRevision any
			if q.PromotionID != "" {
				promotionID, promotionRevision = q.PromotionID, q.PromotionRevision
			}
			inserted, e := tx.Exec(ctx, `INSERT INTO subscription_commercial_orders(order_id,epoch,offer_id,offer_revision,plan,paid_months,base_price_rial,base_variant_id,payable_rial,variant_id,policy_version,commission_basis_points,promotion_id,promotion_revision)
			 SELECT $1,$2,$3,$4,$5,$6,$7,$8,$9,$10,id,commission_basis_points,$11,$12 FROM subscription_policy_versions WHERE id=$13`, orderID, q.CatalogueVersion, q.OfferID, q.OfferRevision, q.Plan, q.Months, int64(q.BasePrice), resolved.BaseVariantID, int64(q.Payable), resolved.VariantID, promotionID, promotionRevision, subscription.ProPolicyVersion)
			if e != nil {
				return nil, e
			}
			if inserted.RowsAffected() != 1 {
				return nil, ErrConflict
			}
			if q.PromotionID != "" {
				inserted, e = tx.Exec(ctx, `INSERT INTO subscription_promotion_reservations(order_id,promotion_id,promotion_revision,provider_id) VALUES($1,$2,$3,$4)`, orderID, q.PromotionID, q.PromotionRevision, provider)
				if e != nil {
					return nil, e
				}
				if inserted.RowsAffected() != 1 {
					return nil, ErrConflict
				}
			}
		}
		if agent != "" {
			if _, err = tx.Exec(ctx, `INSERT INTO subscription_checkout_attribution(order_id,staff_id,code,source) VALUES($1,$2,$3,$4)`, orderID, agent, code, source); err != nil {
				return nil, err
			}
		}
		payment, err := s.createPayment(ctx, tx, "provider", provider, "subscription", "", int64(offer.PriceRial), 0)
		if err != nil {
			return nil, err
		}
		if _, err = tx.Exec(ctx, `UPDATE subscription_orders SET payment_id=$2 WHERE id=$1`, orderID, payment.ID); err != nil {
			return nil, err
		}
		return subscriptionCheckoutReceipt{OrderID: orderID, PaymentID: payment.ID}, nil
	})
	if in.OfferRevision != "" || in.ExpectedPriceRial != "" {
		checkoutErr = mapDynamicCheckoutError(checkoutErr)
	}
	return out, checkoutErr
}

// Translate only the named, authoritative admission guard outcomes. Other
// database failures remain observable errors, never fabricated stale quotes.
func mapDynamicCheckoutError(err error) error {
	var pgerr *pgconn.PgError
	if !errors.As(err, &pgerr) || pgerr.Code != "23514" {
		return err
	}
	switch pgerr.Message {
	case "commercial offer stale", "commercial price stale", "promotion reservation stale", "promotion capacity exhausted":
		return subscription.ErrCommercialQuoteStale
	case "dynamic subscription admission closed":
		return ErrUnavailable
	case "subscription unresolved order exists":
		return ErrConflict
	default:
		return err
	}
}

// Match the workspace-owner guard used by profile writes before taking any
// owner/business row locks. Do not hold it across provider network calls.
func lockSubscriptionOwner(ctx context.Context, tx pgx.Tx, provider int64) error {
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, "shop:"+strconv.FormatInt(provider, 10))
	return err
}

// Called before locking payment/accounts, matching the order used at checkout.
func lockSubscription(ctx context.Context, tx pgx.Tx, paymentID string) error {
	var business string
	var provider int64
	if e := tx.QueryRow(ctx, `SELECT business_id,provider_id FROM subscription_orders WHERE payment_id=$1`, paymentID).Scan(&business, &provider); e != nil {
		return e
	}
	if e := lockSubscriptionOwner(ctx, tx, provider); e != nil {
		return e
	}
	if _, e := tx.Exec(ctx, `SELECT id FROM providers WHERE id=$1 FOR UPDATE`, provider); e != nil {
		return e
	}
	if _, e := tx.Exec(ctx, `SELECT id FROM businesses WHERE id=$1 FOR UPDATE`, business); e != nil {
		return e
	}
	_, e := tx.Exec(ctx, `SELECT id FROM subscription_orders WHERE payment_id=$1 FOR UPDATE`, paymentID)
	return e
}
func captureSubscription(ctx context.Context, tx pgx.Tx, paymentID string, amount int64, reference string, subscriptionOnly bool) error {
	var id, business, policyVersion, plan, catalogue string
	var provider int64
	var months int
	var first bool
	var gates []byte
	e := tx.QueryRow(ctx, `SELECT o.id,o.business_id,o.provider_id,o.offer_snapshot->>'plan',(o.offer_snapshot->>'paid_months')::integer,o.policy_version,o.first_sale_candidate,p.approved_gates,o.catalogue_version FROM subscription_orders o JOIN subscription_policy_versions p ON p.id=o.policy_version WHERE o.payment_id=$1`, paymentID).Scan(&id, &business, &provider, &plan, &months, &policyVersion, &first, &gates, &catalogue)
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
	if subscription.Plan(plan) == subscription.Pro {
		e = tx.QueryRow(ctx, `WITH RECURSIVE chain(starts_at,ends_at,anchor_at) AS (
   SELECT g.starts_at,g.ends_at,g.anchor_at FROM subscription_grants g JOIN subscription_orders o ON o.id=g.source_order_id
   WHERE g.business_id=$1 AND g.state='active' AND g.source_kind='paid' AND o.offer_snapshot->>'plan'='pro'
    AND g.starts_at<=$2 AND g.ends_at>$2
   UNION
   SELECT c.starts_at,g.ends_at,c.anchor_at FROM chain c JOIN subscription_grants g
    ON g.business_id=$1 AND g.starts_at=c.ends_at AND g.anchor_at=c.anchor_at
   JOIN subscription_orders o ON o.id=g.source_order_id
   WHERE g.state='active' AND g.source_kind='paid' AND o.offer_snapshot->>'plan'='pro'
  ) SELECT starts_at,ends_at,anchor_at FROM chain ORDER BY ends_at DESC LIMIT 1`, business, now).
			Scan(&current.StartsAt, &current.EndsAt, &current.AnchorAt)
	} else {
		// Preserve the archived Basic term projection (including campaign bonuses).
		e = tx.QueryRow(ctx, `SELECT min(starts_at),max(ends_at),anchor_at FROM subscription_grants
   WHERE business_id=$1 AND state='active' GROUP BY anchor_at
   HAVING min(starts_at)<=$2 AND max(ends_at)>$2 ORDER BY max(ends_at) DESC LIMIT 1`, business, now).
			Scan(&current.StartsAt, &current.EndsAt, &current.AnchorAt)
	}
	var previous *subscription.Term
	if e == nil {
		previous = &current
	} else if !errors.Is(e, pgx.ErrNoRows) {
		return e
	}
	var term subscription.Term
	if subscription.Plan(plan) == subscription.Pro && catalogue == subscription.DynamicCatalogueVersion {
		if e = subscription.ValidateDynamicOrderTx(ctx, tx, id); e != nil {
			return e
		}
		term, e = subscription.ResolveCommercialProTerm(policy, now, months, previous)
	} else if subscription.Plan(plan) == subscription.Pro {
		term, e = subscription.ResolveProTerm(policy, now, months, previous)
	} else {
		term, e = subscription.ResolveApprovedTerm(policy, now, months, 0, previous)
	}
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
	var agent string
	var wallet *int64
	isPro := subscription.Plan(plan) == subscription.Pro
	if isPro {
		// Consider legacy invoices settled since the migration backfill as well.
		var firstOrder string
		err := tx.QueryRow(ctx, `INSERT INTO subscription_account_first_sales(provider_id,order_id)
   VALUES($1,COALESCE((SELECT c.order_id FROM subscription_captures c JOIN subscription_orders o ON o.id=c.order_id
     WHERE o.provider_id=$1 AND o.state='paid' AND o.id<>$2 ORDER BY c.paid_at,o.id LIMIT 1),$2))
   ON CONFLICT(provider_id) DO NOTHING RETURNING order_id`, provider, id).Scan(&firstOrder)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if firstOrder == id && policy.Commission {
			agent, wallet, e = recordProCommission(ctx, tx, id, amount)
			if e != nil {
				return e
			}
		}
	} else if first && policy.Commission {
		e = tx.QueryRow(ctx, `SELECT m.staff_id,m.wallet_provider_id FROM marketing_agent_businesses b JOIN marketing_agents m ON m.staff_id=b.staff_id JOIN admin_staff u ON u.id=m.staff_id WHERE b.business_id=$1 AND u.active FOR UPDATE OF m`, business).Scan(&agent, &wallet)
		if e != nil && !errors.Is(e, pgx.ErrNoRows) {
			return e
		}
		if agent != "" && wallet == nil {
			// Legacy commissions have no accrual-only representation. Keep the
			// accepted invoice recoverable rather than discard an earned share.
			return ErrUnavailable
		}
	}
	// Keep earned Pro accruals for reconciliation without crediting a wallet.
	if subscriptionOnly && wallet != nil {
		if !isPro {
			return ErrUnavailable
		}
		wallet = nil
	}
	if wallet != nil {
		// Match agent provisioning: marketer row, wallet lock, then journal.
		if e = LockWallet(ctx, tx, "provider", *wallet); e != nil {
			return e
		}
	}
	if e = Transfer(ctx, tx, "capture:"+paymentID, "system:clearing", "system:subscriptions", amount, "subscription.capture", id); e != nil {
		return e
	}
	if wallet == nil {
		return nil
	}
	if isPro {
		return PostPendingProCommissions(ctx, tx, agent, *wallet)
	}
	commission, e := subscription.FirstSubscriptionCommission(subscription.Rial(amount))
	if e != nil {
		return e
	}
	if e = Transfer(ctx, tx, "commission:"+id, "system:subscriptions", Account("provider", *wallet), int64(commission), "subscription.commission", id); e != nil {
		return e
	}
	_, e = tx.Exec(ctx, `INSERT INTO marketing_commissions(order_id,staff_id,wallet_provider_id,amount_rial) VALUES($1,$2,$3,$4)`, id, agent, *wallet, int64(commission))
	return e
}

// recordProCommission freezes the checkout attribution even if the code later
// goes inactive. Deactivation can prevent payout via staff-auth policy, not
// erase a valid charge or the corresponding payable.
func recordProCommission(ctx context.Context, tx pgx.Tx, orderID string, amount int64) (string, *int64, error) {
	var agent string
	var wallet *int64
	err := tx.QueryRow(ctx, `SELECT a.staff_id,m.wallet_provider_id FROM subscription_checkout_attribution a
  JOIN marketing_agents m ON m.staff_id=a.staff_id WHERE a.order_id=$1 FOR UPDATE OF m`, orderID).Scan(&agent, &wallet)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil, nil
	}
	if err != nil {
		return "", nil, err
	}
	commission, err := subscription.FirstSubscriptionCommission(subscription.Rial(amount))
	if err != nil {
		return "", nil, err
	}
	if _, err = tx.Exec(ctx, `INSERT INTO marketing_pro_commission_accruals(order_id,staff_id,amount_rial) VALUES($1,$2,$3)`, orderID, agent, int64(commission)); err != nil {
		return "", nil, err
	}
	return agent, wallet, nil
}

// PostPendingProCommissions moves previously earned payables to the existing
// internal wallet ledger once the marketer has a wallet. Callers hold the
// marketing_agents row lock. No gateway call or payout is performed.
func PostPendingProCommissions(ctx context.Context, tx pgx.Tx, agent string, wallet int64) error {
	if err := LockWallet(ctx, tx, "provider", wallet); err != nil {
		return err
	}
	rows, err := tx.Query(ctx, `SELECT a.order_id,a.amount_rial FROM marketing_pro_commission_accruals a
  WHERE a.staff_id=$1 AND NOT EXISTS(SELECT 1 FROM marketing_commissions c WHERE c.order_id=a.order_id)
  ORDER BY a.created_at,a.order_id`, agent)
	if err != nil {
		return err
	}
	type payable struct {
		id     string
		amount int64
	}
	list, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (payable, error) {
		var p payable
		e := row.Scan(&p.id, &p.amount)
		return p, e
	})
	if err != nil {
		return err
	}
	for _, p := range list {
		if err = Transfer(ctx, tx, "commission:"+p.id, "system:subscriptions", Account("provider", wallet), p.amount, "subscription.commission", p.id); err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, `INSERT INTO marketing_commissions(order_id,staff_id,wallet_provider_id,amount_rial) VALUES($1,$2,$3,$4)`, p.id, agent, wallet, p.amount); err != nil {
			return err
		}
	}
	return nil
}
