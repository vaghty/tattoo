package subscription

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"vaghty.com/barbers/internal/businesspolicy"
)

// CapabilitiesObservation is a read-only comparison with the proposed policy.
// It cannot activate access or reveal financial records and is not public data.
type CapabilitiesObservation struct {
	Version       string                       `json:"version"`
	Mode          string                       `json:"mode"`
	BusinessType  *businesspolicy.BusinessType `json:"business_type"`
	ProviderState businesspolicy.Reason        `json:"provider_state"`
}

func (s Store) ObserveCapabilities(ctx context.Context, providerID int64) (CapabilitiesObservation, error) {
	out := CapabilitiesObservation{Version: businesspolicy.Version, Mode: "observe"}
	tx, err := s.DB.BeginTx(ctx, pgx.TxOptions{AccessMode: pgx.ReadOnly})
	if err != nil {
		return out, err
	}
	defer tx.Rollback(ctx)
	out, err = observeTx(ctx, tx, providerID)
	if err != nil {
		return out, err
	}
	return out, tx.Commit(ctx)
}

// Check the authoritative term on the caller's connection. Roll back the
// savepoint to restore the previous RLS context before returning.
func PaidForScheduling(ctx context.Context, tx pgx.Tx, business string) (bool, error) {
	sub, err := tx.Begin(ctx)
	if err != nil {
		return false, err
	}
	var owner int64
	if err = sub.QueryRow(ctx, "SELECT owner_id FROM businesses WHERE id=$1 AND published", business).Scan(&owner); err != nil {
		_ = sub.Rollback(ctx)
		return false, err
	}
	out, err := observeTx(ctx, sub, owner)
	if rollback := sub.Rollback(ctx); rollback != nil {
		return false, rollback
	}
	return out.ProviderState == businesspolicy.Allowed, err
}

func observeTx(ctx context.Context, tx pgx.Tx, providerID int64) (CapabilitiesObservation, error) {
	out := CapabilitiesObservation{Version: businesspolicy.Version, Mode: "observe"}
	var err error
	if err = providerContext(ctx, tx, providerID); err != nil {
		return out, err
	}
	actor := businesspolicy.Actor{Realm: businesspolicy.Provider, ID: strconv.FormatInt(providerID, 10), Verified: true}
	in := businesspolicy.Input{Action: businesspolicy.ReadWorkspace, Actor: actor}
	var kind *businesspolicy.BusinessType
	var starts, ends *time.Time
	err = tx.QueryRow(ctx, `
SELECT b.id, b.business_type, statement_timestamp(), paid.starts_at, paid.ends_at
FROM businesses b
LEFT JOIN LATERAL (
 SELECT g.starts_at,g.ends_at
 FROM subscription_grants g
 JOIN subscription_orders o ON o.id=g.source_order_id AND o.business_id=b.id AND o.provider_id=b.owner_id
 JOIN subscription_captures c ON c.order_id=o.id AND c.payment_id=o.payment_id
 WHERE g.business_id=b.id AND g.source_kind='paid' AND g.state='active'
 AND o.state='paid' AND c.captured_rial=o.price_rial AND c.paid_at<=statement_timestamp()
 AND g.starts_at<=statement_timestamp() AND g.ends_at>statement_timestamp()
 ORDER BY g.ends_at DESC,g.id LIMIT 1
) paid ON true
WHERE b.owner_id=$1`, providerID).Scan(&in.Business.ID, &kind, &in.Now, &starts, &ends)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return out, err
	}
	if err == nil {
		in.Business.OwnerID = actor.ID
		if kind != nil && kind.Valid() {
			in.Business.Type = *kind
			out.BusinessType = kind
		}
		if starts != nil && ends != nil {
			in.PaidTerm = businesspolicy.PaidTerm{BusinessID: in.Business.ID, StartsAt: *starts, EndsAt: *ends, VerifiedPaid: true}
		}
	}
	out.ProviderState = businesspolicy.Evaluate(in).Reason
	return out, nil
}

// PaidForOwnedWorkspace verifies the current provider term on the command's
// own connection. Private calendar management is independent of publication;
// the caller supplies the authenticated owner and their persisted business ID.
func PaidForOwnedWorkspace(ctx context.Context, tx pgx.Tx, owner int64, business string) (bool, error) {
	sub, err := tx.Begin(ctx)
	if err != nil {
		return false, err
	}
	if err = providerContext(ctx, sub, owner); err != nil {
		_ = sub.Rollback(ctx)
		return false, err
	}
	var owned bool
	if err = sub.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM businesses WHERE id=$1 AND owner_id=$2)`, business, owner).Scan(&owned); err != nil {
		_ = sub.Rollback(ctx)
		return false, err
	}
	if !owned {
		return false, sub.Rollback(ctx)
	}
	out, err := observeTx(ctx, sub, owner)
	if rollback := sub.Rollback(ctx); rollback != nil {
		return false, rollback
	}
	return out.ProviderState == businesspolicy.Allowed, err
}
