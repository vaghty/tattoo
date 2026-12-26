package subscription

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/postgres"
)

var (
	ErrMissing  = errors.New("subscription.not_found")
	ErrConflict = errors.New("subscription.conflict")
)

// Store reads historical subscription orders, grants and catalogue facts.
type Store struct {
	DB                 *pgxpool.Pool
	CheckoutConfigured bool
}

type OrderSummary struct {
	ID                 string        `json:"id"`
	PaymentID          string        `json:"payment_id,omitempty"`
	Plan               Plan          `json:"plan"`
	PaidMonths         int           `json:"paid_months"`
	PriceRial          Rial          `json:"price_rial"`
	GrantedBonusMonths int           `json:"granted_bonus_months"`
	State              PurchaseState `json:"state"`
	Version            int64         `json:"version"`
	CreatedAt          time.Time     `json:"created_at"`
}

type GrantSummary struct {
	ID         string     `json:"id"`
	SourceKind string     `json:"source_kind"`
	State      string     `json:"state"`
	Months     *int       `json:"months"`
	StartsAt   *time.Time `json:"starts_at"`
	EndsAt     *time.Time `json:"ends_at"`
	AnchorAt   *time.Time `json:"anchor_at"`
	Version    int64      `json:"version"`
}

type OwnerStatus struct {
	Plan            Plan           `json:"plan"`
	ProUntil        *time.Time     `json:"pro_until"`
	ServerNow       time.Time      `json:"server_now"`
	BusinessID      string         `json:"business_id"`
	Status          string         `json:"status"`
	SalesEnabled    bool           `json:"sales_enabled"`
	CheckoutEnabled bool           `json:"checkout_enabled"`
	AdmissionReason string         `json:"admission_reason"`
	PolicyVersion   string         `json:"policy_version"`
	PolicyPending   []Gate         `json:"policy_pending"`
	Effective       bool           `json:"effective"`
	EffectiveUntil  *time.Time     `json:"effective_until"`
	Orders          []OrderSummary `json:"orders"`
	Grants          []GrantSummary `json:"grants"`
}

// OrderRecord is an internal owner-scoped snapshot, not the provider UI payload.
// Campaign metadata stays out of OwnerStatus's deliberately bounded summaries.
type OrderRecord struct {
	Purchase
	PolicyVersion      string    `json:"policy_version"`
	FirstSaleCandidate bool      `json:"first_sale_candidate"`
	Version            int64     `json:"version"`
	CreatedAt          time.Time `json:"created_at"`
}

func providerContext(ctx context.Context, tx pgx.Tx, providerID int64) error {
	if providerID < 1 {
		return ErrPurchase
	}
	_, err := tx.Exec(ctx, `SELECT set_config('vaghty.realm','provider',true),set_config('vaghty.provider_id',$1,true)`, strconv.FormatInt(providerID, 10))
	return err
}

// Catalogue is a public read of the binary-supported immutable catalogue. It
// reveals no private controls, policy recorder, business or financial records.
func (s Store) Catalogue(ctx context.Context) ([]Offer, error) {
	rows, err := s.DB.Query(ctx, `SELECT offer_id,catalogue_version,plan,paid_months,price_rial,potential_first_purchase_bonus_months FROM subscription_offers WHERE catalogue_version=$1 ORDER BY paid_months`, CatalogueVersion)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Offer{}
	for rows.Next() {
		var offer Offer
		var price int64
		if err = rows.Scan(&offer.ID, &offer.CatalogueVersion, &offer.Plan, &offer.PaidMonths, &price, &offer.PotentialFirstPurchaseBonusMonths); err != nil {
			return nil, err
		}
		offer.PriceRial = Rial(price)
		if err = ValidateOfferSnapshot(offer); err != nil {
			return nil, err
		}
		out = append(out, offer)
	}
	return out, rows.Err()
}

func readControls(ctx context.Context, tx pgx.Tx) (bool, string, string, PolicyGates, error) {
	var enabled bool
	var catalogue, policyVersion string
	var gates []byte
	var policy PolicyGates
	err := tx.QueryRow(ctx, `SELECT c.sales_enabled,c.active_catalogue_version,COALESCE(c.policy_version,''),COALESCE(p.approved_gates,'{}'::jsonb) FROM subscription_controls c LEFT JOIN subscription_policy_versions p ON p.id=c.policy_version WHERE c.singleton`).Scan(&enabled, &catalogue, &policyVersion, &gates)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, "", "", policy, nil
	}
	if err != nil {
		return false, "", "", policy, err
	}
	if err = json.Unmarshal(gates, &policy); err != nil {
		return false, "", "", policy, err
	}
	return enabled, catalogue, policyVersion, policy, nil
}

// ProSalesOpenTx checks private intake controls without returning any policy
// or financial data. The caller also checks local gateway configuration.
func ProSalesOpenTx(ctx context.Context, tx pgx.Tx) (bool, error) {
	enabled, catalogue, version, policy, err := readControls(ctx, tx)
	return proSaleAllowed(enabled, catalogue, version, policy), err
}

func (s Store) ProSalesOpen(ctx context.Context) (open bool, err error) {
	err = postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		var e error
		open, e = ProSalesOpenTx(ctx, tx)
		return e
	})
	return
}

func proSaleAllowed(enabled bool, catalogue, version string, policy PolicyGates) bool {
	return enabled && catalogue == ProCatalogueVersion && version == ProPolicyVersion &&
		policy.AdmitPurchase(true) == nil && policy.Commission && policy.VisualRelease
}

// EffectiveAt evaluates access at statement time under the caller's reviewed
// transaction/RLS context. No anonymous policy exposes raw grants. A future
// public-intake adapter must establish its own explicit evaluator role/context.
func EffectiveAt(ctx context.Context, tx pgx.Tx, businessID string) (bool, error) {
	var effective bool
	err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM subscription_grants WHERE business_id=$1 AND state='active' AND starts_at<=statement_timestamp() AND ends_at>statement_timestamp())`, businessID).Scan(&effective)
	return effective, err
}

func (s Store) Owner(ctx context.Context, providerID int64) (OwnerStatus, error) {
	out := OwnerStatus{Plan: Basic, Status: "no_business", AdmissionReason: "no_business", PolicyPending: (PolicyGates{}).Pending(), Orders: []OrderSummary{}, Grants: []GrantSummary{}}
	err := postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SET TRANSACTION ISOLATION LEVEL REPEATABLE READ READ ONLY`); err != nil {
			return err
		}
		if err := providerContext(ctx, tx, providerID); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT statement_timestamp()`).Scan(&out.ServerNow); err != nil {
			return err
		}
		err := tx.QueryRow(ctx, `SELECT id FROM businesses WHERE owner_id=$1`, providerID).Scan(&out.BusinessID)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		out.Status, out.AdmissionReason = "inactive", "sales_disabled"
		enabled, catalogue, version, policy, err := readControls(ctx, tx)
		if err != nil {
			return err
		}
		out.PolicyVersion = version
		out.PolicyPending = policy.Pending()
		out.SalesEnabled = s.CheckoutConfigured && proSaleAllowed(enabled, catalogue, version, policy)
		out.CheckoutEnabled = out.SalesEnabled
		if out.CheckoutEnabled {
			out.AdmissionReason = "ready"
		}
		// Include only future extensions connected to access effective now.
		// A disconnected future grant does not imply uninterrupted access.
		err = tx.QueryRow(ctx, `WITH RECURSIVE at AS MATERIALIZED(SELECT statement_timestamp() AS now), reachable(ends_at) AS (
 SELECT g.ends_at FROM subscription_grants g,at WHERE g.business_id=$1 AND g.state='active' AND g.starts_at<=at.now AND g.ends_at>at.now
 UNION SELECT g.ends_at FROM subscription_grants g JOIN reachable r ON g.starts_at<=r.ends_at AND g.ends_at>r.ends_at WHERE g.business_id=$1 AND g.state='active')
 SELECT at.now,(SELECT max(ends_at) FROM reachable) FROM at`, out.BusinessID).Scan(&out.ServerNow, &out.EffectiveUntil)
		if err != nil {
			return err
		}
		err = tx.QueryRow(ctx, `WITH RECURSIVE pro AS MATERIALIZED(
 SELECT g.starts_at,g.ends_at FROM subscription_grants g
 LEFT JOIN subscription_orders o ON o.id=g.source_order_id AND o.business_id=g.business_id
 WHERE g.business_id=$1 AND g.state='active' AND g.ends_at>$2
 AND ((g.source_kind='manual' AND g.policy_version='admin-pro-grant-v1') OR
 (g.source_kind='paid' AND o.state='paid' AND o.offer_snapshot->>'plan'='pro'))),
 reachable(ends_at) AS (
  SELECT ends_at FROM pro WHERE starts_at<=$2
  UNION SELECT p.ends_at FROM pro p JOIN reachable r ON p.starts_at<=r.ends_at AND p.ends_at>r.ends_at
 )
 SELECT max(ends_at) FROM reachable`, out.BusinessID, out.ServerNow).Scan(&out.ProUntil)
		if err != nil {
			return err
		}
		if out.ProUntil != nil {
			out.Plan = Pro
		}
		out.Effective = out.EffectiveUntil != nil
		if out.Effective {
			out.Status = "active"
		}
		rows, err := tx.Query(ctx, `SELECT id,COALESCE(payment_id,''),offer_snapshot->>'plan',(offer_snapshot->>'paid_months')::integer,price_rial,granted_bonus_months,state,version,created_at FROM subscription_orders WHERE provider_id=$1 AND business_id=$2 ORDER BY created_at DESC,id DESC LIMIT 25`, providerID, out.BusinessID)
		if err != nil {
			return err
		}
		for rows.Next() {
			var order OrderSummary
			var price int64
			if err = rows.Scan(&order.ID, &order.PaymentID, &order.Plan, &order.PaidMonths, &price, &order.GrantedBonusMonths, &order.State, &order.Version, &order.CreatedAt); err != nil {
				rows.Close()
				return err
			}
			order.PriceRial = Rial(price)
			out.Orders = append(out.Orders, order)
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return err
		}
		rows, err = tx.Query(ctx, `SELECT id,source_kind,state,months,starts_at,ends_at,anchor_at,version FROM subscription_grants WHERE business_id=$1 ORDER BY created_at DESC,id DESC LIMIT 50`, out.BusinessID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var grant GrantSummary
			if err = rows.Scan(&grant.ID, &grant.SourceKind, &grant.State, &grant.Months, &grant.StartsAt, &grant.EndsAt, &grant.AnchorAt, &grant.Version); err != nil {
				return err
			}
			out.Grants = append(out.Grants, grant)
		}
		return rows.Err()
	})
	return out, err
}

func readOrder(ctx context.Context, tx pgx.Tx, providerID int64, id string) (OrderRecord, error) {
	var out OrderRecord
	var offer, campaign []byte
	var paidAt *time.Time
	var captured int64
	err := tx.QueryRow(ctx, `SELECT o.id,o.business_id,o.provider_id,o.offer_snapshot,o.state,COALESCE(c.source_reference,''),c.paid_at,COALESCE(c.captured_rial,0),o.granted_bonus_months,o.campaign_snapshot,o.policy_version,o.first_sale_candidate,o.version,o.created_at FROM subscription_orders o LEFT JOIN subscription_captures c ON c.order_id=o.id JOIN businesses b ON b.id=o.business_id AND b.owner_id=o.provider_id WHERE o.id=$1 AND o.provider_id=$2`, id, providerID).Scan(
		&out.ID, &out.BusinessID, &out.ProviderID, &offer, &out.State, &out.Reference, &paidAt, &captured, &out.GrantedBonusMonths, &campaign, &out.PolicyVersion, &out.FirstSaleCandidate, &out.Version, &out.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return out, ErrMissing
	}
	if err != nil {
		return out, err
	}
	if err = json.Unmarshal(offer, &out.Offer); err != nil {
		return out, err
	}
	if err = json.Unmarshal(campaign, &out.Campaign); err != nil {
		return out, err
	}
	out.CapturedRial = Rial(captured)
	if paidAt != nil {
		out.PaidAt = *paidAt
	}
	if out.Offer.CatalogueVersion == DynamicCatalogueVersion {
		if err = ValidateDynamicOrderTx(ctx, tx, out.ID); err != nil {
			return out, err
		}
		if out.Offer.Plan != Pro || out.Offer.PaidMonths < 1 || out.Offer.PaidMonths > MaxMonthsPerPurchase || !validCommercialPrice(out.Offer.PriceRial, 10) || out.GrantedBonusMonths != 0 || out.Offer.PotentialFirstPurchaseBonusMonths != 0 || !out.Purchase.validState() {
			return out, ErrPurchase
		}
	} else if !out.Purchase.valid() {
		return out, ErrPurchase
	}
	return out, nil
}

func (s Store) Order(ctx context.Context, providerID int64, id string) (OrderRecord, error) {
	var out OrderRecord
	err := postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		if err := providerContext(ctx, tx, providerID); err != nil {
			return err
		}
		var err error
		out, err = readOrder(ctx, tx, providerID, id)
		return err
	})
	return out, err
}
