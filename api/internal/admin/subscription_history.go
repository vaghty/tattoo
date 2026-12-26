package admin

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"vaghty.com/barbers/internal/postgres"
	"vaghty.com/barbers/internal/subscription"
)

// A cursor is the last returned immutable revision (descending). The
// publication status and optimistic command version are a current snapshot,
// not historical facts reconstructed from mutable state.
type CommercialHistoryPage struct {
	AsOf       time.Time         `json:"as_of"`
	ID         string            `json:"id"`
	Version    int64             `json:"version"`
	Items      []json.RawMessage `json:"items"`
	NextCursor string            `json:"next_cursor"`
}

const commercialHistoryPageSize = 20

func commercialHistoryCursor(cursor string) (*int64, error) {
	if cursor == "" {
		return nil, nil
	}
	n, e := strconv.ParseInt(cursor, 10, 64)
	if e != nil || n < 1 || strconv.FormatInt(n, 10) != cursor {
		return nil, ErrInvalid
	}
	return &n, nil
}

func (s *Service) CommercialOfferHistory(ctx context.Context, p Principal, id, cursor, requestID string) (CommercialHistoryPage, error) {
	return s.commercialHistory(ctx, p, id, cursor, requestID, false)
}
func (s *Service) CommercialPromotionHistory(ctx context.Context, p Principal, id, cursor, requestID string) (CommercialHistoryPage, error) {
	return s.commercialHistory(ctx, p, id, cursor, requestID, true)
}
func (s *Service) commercialHistory(ctx context.Context, p Principal, id, cursor, requestID string, promotion bool) (out CommercialHistoryPage, err error) {
	if !commercialOfferID.MatchString(id) {
		return out, ErrInvalid
	}
	before, e := commercialHistoryCursor(cursor)
	if e != nil {
		return out, e
	}
	out.ID = id
	out.Items = []json.RawMessage{}
	err = postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		// Metadata, row version and page must be read from one snapshot. This is
		// a bounded read and audit transaction, never a financial read capability.
		if _, e := tx.Exec(ctx, `SET TRANSACTION ISOLATION LEVEL REPEATABLE READ`); e != nil {
			return e
		}
		if e := s.authorize(ctx, tx, p, PermissionSubscriptionCatalogueRead); e != nil {
			return e
		}
		head := `SELECT statement_timestamp(),version FROM subscription_commercial_offers WHERE id=$1`
		query := `SELECT r.revision,jsonb_build_object('offer_id',r.offer_id,'revision',r.revision,'plan',r.plan,'paid_months',r.paid_months,'base_price_rial',r.base_price_rial::text,'name',r.name,'description',r.description,'display_priority',r.display_priority,'recommended',r.recommended,'starts_at',r.starts_at,'ends_at',r.ends_at,'current',(CASE WHEN o.scheduled_starts_at<=$4 THEN o.scheduled_revision ELSE o.current_revision END) IS NOT DISTINCT FROM r.revision,'logical_state',o.state,'publication_state',CASE WHEN q.offer_id IS NULL THEN 'draft' ELSE 'published' END,'variant_id',q.variant_id,'published_at',q.published_at) FROM subscription_commercial_revisions r JOIN subscription_commercial_offers o ON o.id=r.offer_id LEFT JOIN subscription_commercial_publications q ON q.offer_id=r.offer_id AND q.revision=r.revision WHERE r.offer_id=$1 AND ($2::bigint IS NULL OR r.revision<$2) ORDER BY r.revision DESC LIMIT $3`
		action := "subscription.offer.history.read"
		if promotion {
			head = `SELECT statement_timestamp(),COALESCE((SELECT max(revision) FROM subscription_commercial_promotion_revisions WHERE promotion_id=p.id),0)+(SELECT COALESCE(sum(version),0) FROM subscription_commercial_promotion_publications WHERE promotion_id=p.id) FROM subscription_commercial_promotions p WHERE p.id=$1`
			query = `SELECT r.revision,jsonb_build_object('promotion_id',r.promotion_id,'revision',r.revision,'offer_id',r.offer_id,'offer_revision',r.offer_revision,'kind',r.kind,'discount_value',r.discount_value::text,'base_price_rial',r.base_price_rial::text,'payable_rial',r.payable_rial::text,'label',r.label,'starts_at',r.starts_at,'ends_at',r.ends_at,'eligibility',r.eligibility,'total_limit',r.total_limit::text,'per_account_limit',r.per_account_limit::text,'state',coalesce(q.state,'draft'),'variant_id',q.variant_id) FROM subscription_commercial_promotion_revisions r LEFT JOIN subscription_commercial_promotion_publications q ON q.promotion_id=r.promotion_id AND q.revision=r.revision WHERE r.promotion_id=$1 AND ($2::bigint IS NULL OR r.revision<$2) ORDER BY r.revision DESC LIMIT $3`
			action = "subscription.promotion.history.read"
		}
		if e := tx.QueryRow(ctx, head, id).Scan(&out.AsOf, &out.Version); errors.Is(e, pgx.ErrNoRows) {
			return ErrMissing
		} else if e != nil {
			return e
		}
		args := []any{id, before, commercialHistoryPageSize + 1}
		if !promotion {
			args = append(args, out.AsOf)
		}
		rows, e := tx.Query(ctx, query, args...)
		if e != nil {
			return e
		}
		defer rows.Close()
		var last int64
		for rows.Next() {
			var rev int64
			var raw json.RawMessage
			if e = rows.Scan(&rev, &raw); e != nil {
				return e
			}
			if len(out.Items) == commercialHistoryPageSize {
				out.NextCursor = strconv.FormatInt(last, 10)
				break
			}
			out.Items = append(out.Items, raw)
			last = rev
		}
		rows.Close()
		if e = rows.Err(); e != nil {
			return e
		}
		return audit(ctx, tx, p, action, id, p.Purpose, requestID)
	})
	return
}

type CommercialMetrics struct {
	AsOf                    time.Time                               `json:"as_of"`
	Scope                   string                                  `json:"scope"`
	TotalOffers             int64                                   `json:"total_offers"`
	ActiveOffers            int64                                   `json:"active_offers"`
	ArchivedOffers          int64                                   `json:"archived_offers"`
	ScheduledPromotions     int64                                   `json:"scheduled_promotions"`
	ActivePromotions        int64                                   `json:"active_promotions"`
	ElapsedPromotions       int64                                   `json:"elapsed_promotions"`
	TerminatedPromotions    int64                                   `json:"terminated_promotions"`
	FinancialEvidenceStatus string                                  `json:"financial_evidence_status"`
	FinancialEvidenceReason string                                  `json:"financial_evidence_reason"`
	SuccessfulSales         *int64                                  `json:"successful_sales"`
	ActiveSubscribers       *int64                                  `json:"active_subscribers"`
	GrossCapturedRial       *string                                 `json:"gross_captured_rial"`
	DiscountsRial           *string                                 `json:"discounts_rial"`
	RefundsRial             *string                                 `json:"refunds_rial"`
	NetCollectedRial        *string                                 `json:"net_collected_rial"`
	FinancialAsOf           *time.Time                              `json:"financial_as_of,omitempty"`
	BreakdownComplete       *bool                                   `json:"breakdown_complete,omitempty"`
	ByOffer                 []subscription.CommercialFinancialGroup `json:"by_offer,omitempty"`
	ByRevision              []subscription.CommercialFinancialGroup `json:"by_revision,omitempty"`
}

func (s *Service) CommercialCatalogueMetrics(ctx context.Context, p Principal, requestID string) (out CommercialMetrics, err error) {
	out.Scope = "dynamic_catalogue"
	// An ordinary admin role does NOT yet have a validated complete capture
	// projection. RLS-filtered reads must never be reported as zero revenue.
	out.FinancialEvidenceStatus = "unavailable"
	out.FinancialEvidenceReason = "authorized_complete_capture_projection_not_established"
	err = postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		if e := s.authorize(ctx, tx, p, PermissionSubscriptionCommerceMetricsRead); e != nil {
			return e
		}
		e := tx.QueryRow(ctx, `WITH clock AS (SELECT statement_timestamp() AS t), offers AS (
  SELECT count(*) total,count(*) FILTER(WHERE o.state='active' AND r.starts_at<=c.t AND (r.ends_at IS NULL OR c.t<r.ends_at)) active,count(*) FILTER(WHERE o.state='archived') archived
  FROM subscription_commercial_offers o LEFT JOIN subscription_commercial_revisions r ON r.offer_id=o.id AND r.revision=(CASE WHEN o.scheduled_starts_at<=statement_timestamp() THEN o.scheduled_revision ELSE o.current_revision END) CROSS JOIN clock c
  ), promos AS (
  SELECT count(*) FILTER(WHERE q.state='published' AND q.starts_at>c.t AND q.offer_revision=(CASE WHEN o.scheduled_starts_at<=c.t THEN o.scheduled_revision ELSE o.current_revision END) AND o.state='active') scheduled,
  count(*) FILTER(WHERE q.state='published' AND q.starts_at<=c.t AND c.t<q.ends_at AND q.offer_revision=(CASE WHEN o.scheduled_starts_at<=c.t THEN o.scheduled_revision ELSE o.current_revision END) AND o.state='active' AND r.starts_at<=c.t AND (r.ends_at IS NULL OR c.t<r.ends_at)) active,
  count(*) FILTER(WHERE q.state='published' AND q.ends_at<=c.t) elapsed,
  count(*) FILTER(WHERE q.state='terminated') terminated
  FROM subscription_commercial_promotion_publications q JOIN subscription_commercial_offers o ON o.id=q.offer_id JOIN subscription_commercial_revisions r ON r.offer_id=q.offer_id AND r.revision=q.offer_revision CROSS JOIN clock c
  ) SELECT c.t,o.total,o.active,o.archived,p.scheduled,p.active,p.elapsed,p.terminated FROM clock c CROSS JOIN offers o CROSS JOIN promos p`).Scan(&out.AsOf, &out.TotalOffers, &out.ActiveOffers, &out.ArchivedOffers, &out.ScheduledPromotions, &out.ActivePromotions, &out.ElapsedPromotions, &out.TerminatedPromotions)
		if e != nil {
			return e
		}
		// The metadata snapshot and verified financial snapshot have separate
		// clocks. Admin permission remains locked and audited by this tx.
		// No restricted reader/failure may masquerade as zero revenue.
		if s.CommercialFinanceMetricsReader != nil {
			f, e := subscription.ReadCommercialFinanceMetrics(ctx, s.CommercialFinanceMetricsReader, p.SessionID, p.financeTokenHash, p.financeDeviceHash, int64(s.Settings.Idle.Seconds()))
			if e == nil {
				out.FinancialEvidenceStatus = "partial_verified"
				out.FinancialEvidenceReason = "subscription_refund_net_evidence_not_established"
				out.SuccessfulSales = &f.SuccessfulSales
				out.ActiveSubscribers = &f.ActiveSubscribers
				out.GrossCapturedRial = &f.GrossCapturedRial
				out.DiscountsRial = &f.DiscountsRial
				out.FinancialAsOf = &f.AsOf
				out.BreakdownComplete = &f.BreakdownComplete
				out.ByOffer = f.ByOffer
				out.ByRevision = f.ByRevision
			} else {
				out.FinancialEvidenceReason = "authorized_capture_projection_unavailable"
			}
		}

		return audit(ctx, tx, p, "subscription.commerce.metrics.read", "subscriptions", p.Purpose, requestID)
	})
	return
}
