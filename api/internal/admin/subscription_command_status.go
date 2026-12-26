package admin

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"vaghty.com/barbers/internal/postgres"
)

type CommercialCommandStatusInput struct {
	Operation string `json:"operation"`
	Key       string `json:"key"`
}
type CommercialCommandStatus struct {
	AsOf  time.Time `json:"as_of"`
	State string    `json:"state"`
}

// Receipt inquiry returns only a committed-success bit for one's own named
// commerce command. Absence and in-flight both mean unknown, never permission
// to generate a replacement command. It does not disclose body, hash, actor,
// key, financial data, or response from the command ledger.
func (s *Service) CommercialCommandReceipt(ctx context.Context, p Principal, in CommercialCommandStatusInput, requestID string) (out CommercialCommandStatus, err error) {
	op := ""
	switch in.Operation {
	case "offer":
		op = "subscription.offer.change"
	case "promotion":
		op = "subscription.promotion.change"
	case "sales":
		op = "subscription.sales.pause"
	default:
		return out, ErrInvalid
	}
	if len(in.Key) < 8 || len(in.Key) > 128 {
		return out, ErrInvalid
	}
	for _, ch := range in.Key {
		if ch < 33 || ch > 126 {
			return out, ErrInvalid
		}
	}
	out.State = "unknown"
	err = postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		if e := s.authorize(ctx, tx, p, PermissionSubscriptionCatalogueRead); e != nil {
			return e
		}
		if e := tx.QueryRow(ctx, `SELECT statement_timestamp()`).Scan(&out.AsOf); e != nil {
			return e
		}
		var state string
		var status *int
		e := tx.QueryRow(ctx, `SELECT state,status_code FROM command_results WHERE realm='admin' AND actor_id=$1 AND operation=$2 AND logical_key=$3`, p.ID, op, in.Key).Scan(&state, &status)
		if e != nil && !errors.Is(e, pgx.ErrNoRows) {
			return e
		}
		if e == nil && state == "complete" && status != nil && *status >= 200 && *status < 300 {
			out.State = "committed"
		}
		return audit(ctx, tx, p, "subscription.command.receipt.read", "subscriptions", p.Purpose, requestID)
	})
	return
}
