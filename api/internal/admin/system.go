package admin

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5"
	"vaghty.com/barbers/internal/postgres"
)

// IntegrationEvidence reports persisted processing facts, never vendor uptime.
// Amounts, destinations, message copy and personal records are not selected.
func (s *Service) IntegrationEvidence(ctx context.Context, p Principal, requestID string) (out json.RawMessage, err error) {
	err = postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		if e := s.authorize(ctx, tx, p, "system.read"); e != nil {
			return e
		}
		if e := tx.QueryRow(ctx, `SELECT jsonb_build_object('as_of',statement_timestamp(),
'sms',jsonb_build_object('queued',(SELECT count(*) FROM sms_notices WHERE state='queued'),'review',(SELECT count(*) FROM sms_notices WHERE state='review'),'undelivered',(SELECT count(*) FROM sms_notices WHERE state='undelivered'),'last_accepted_at',(SELECT max(accepted_at) FROM sms_notices)),
'payments',jsonb_build_object('review',(SELECT count(*) FROM money_payments WHERE state='review'),'last_paid_at',(SELECT max(updated_at) FROM money_payments WHERE state='paid')),
'outgoing',jsonb_build_object('review',(SELECT count(*) FROM money_outgoing WHERE state='review'),'last_settled_at',(SELECT max(updated_at) FROM money_outgoing WHERE state='settled')))`).Scan(&out); e != nil {
			return e
		}
		return audit(ctx, tx, p, "system.read", "integration-evidence", p.Purpose, requestID)
	})
	return
}
