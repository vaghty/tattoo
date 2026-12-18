package money

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/jackc/pgx/v5"
	"io"
	"strings"
	"time"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/postgres"
)

// Report exposes IDs and totals only, never financial identity or vendor tokens.
func (s *Store) Report(ctx context.Context, w io.Writer) error {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	out := map[string]any{}
	submission, e := s.submissionReport(ctx)
	if e != nil {
		return e
	}
	out["submission"] = submission
	var mismatches, sum, pendingPayments, pendingOutgoing, review, smsPending int64
	if e := s.DB.QueryRow(ctx, `SELECT COALESCE(sum(balance),0) FROM money_accounts`).Scan(&sum); e != nil {
		return e
	}
	if e := s.DB.QueryRow(ctx, `SELECT count(*) FROM money_accounts a WHERE a.balance<>COALESCE((SELECT sum(CASE WHEN t.credit=a.id THEN t.amount ELSE -t.amount END) FROM money_transfers t WHERE t.credit=a.id OR t.debit=a.id),0)`).Scan(&mismatches); e != nil {
		return e
	}
	if e := s.DB.QueryRow(ctx, `SELECT count(*) FROM money_payments WHERE state NOT IN ('paid','failed') AND created_at<clock_timestamp()-interval '30 minutes'`).Scan(&pendingPayments); e != nil {
		return e
	}
	if e := s.DB.QueryRow(ctx, `SELECT count(*) FILTER(WHERE state IN ('created','submitting','pending') AND created_at<clock_timestamp()-interval '24 hours'),count(*) FILTER(WHERE state='review') FROM money_outgoing`).Scan(&pendingOutgoing, &review); e != nil {
		return e
	}
	if e := s.DB.QueryRow(ctx, `SELECT count(*) FROM sms_recipients WHERE state IN ('queued','submitting','accepted','review') AND COALESCE(accepted_at,submitted_at,created_at)<clock_timestamp()-interval '30 minutes'`).Scan(&smsPending); e != nil {
		return e
	}
	var rotating int64
	if e := s.DB.QueryRow(ctx, `SELECT count(*) FROM money_credentials WHERE rotating OR expires_at<clock_timestamp()`).Scan(&rotating); e != nil {
		return e
	}
	out["credentials_attention"] = rotating
	out["journal_sum_rial"] = sum
	out["balance_mismatches"] = mismatches
	out["stale_payments"] = pendingPayments
	out["stale_outgoing"] = pendingOutgoing
	out["review_outgoing"] = review
	out["stale_sms"] = smsPending
	rows, e := s.DB.Query(ctx, `SELECT 'payment',id,state,error_code FROM money_payments WHERE state NOT IN ('paid','failed') UNION ALL SELECT kind,id,state,error_code FROM money_outgoing WHERE state NOT IN ('settled','partial','failed') LIMIT 100`)
	if e != nil {
		return e
	}
	items := []map[string]string{}
	for rows.Next() {
		var kind, id, state, code string
		if e = rows.Scan(&kind, &id, &state, &code); e != nil {
			rows.Close()
			return e
		}
		items = append(items, map[string]string{"kind": kind, "id": id, "state": state, "code": code})
	}
	rows.Close()
	if e = rows.Err(); e != nil {
		return e
	}
	var statementMismatches int64
	if e = s.DB.QueryRow(ctx, `SELECT count(*) FROM money_statement_items x LEFT JOIN money_payments p ON p.external_id=x.external_id OR (x.factor_number<>'' AND p.id=x.factor_number) WHERE x.status=1 AND (p.id IS NULL OR p.state<>'paid' OR p.amount<>x.amount_rial)`).Scan(&statementMismatches); e != nil {
		return e
	}
	out["statement_collection_mismatches"] = statementMismatches
	var observed *time.Time
	if e = s.DB.QueryRow(ctx, `SELECT max(observed_at) FROM money_statement_items`).Scan(&observed); e != nil {
		return e
	}
	out["statement_last_observed_at"] = observed
	// This explicit coverage assessment does not change the legacy heuristic,
	// exit status or alert policy, nor treat its observation time as coverage.
	out["statement_reconciliation"] = newStatementReconciliationReport(observed != nil)
	out["operations"] = items
	if e = json.NewEncoder(w).Encode(out); e != nil {
		return e
	}
	if statementMismatches > 0 || rotating > 0 || sum != 0 || mismatches > 0 || pendingPayments > 0 || pendingOutgoing > 0 || review > 0 || smsPending > 0 {
		return fmt.Errorf("financial operations require attention")
	}
	return nil
}
func (s *Store) Reconcile(ctx context.Context, kind, id, operator, reason string) error {

	if err := s.admitOperation(ctx, kind, id); err != nil {
		return err
	}
	if err := ValidateWorkerPool(s.DB); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	if operator == "" || len(strings.TrimSpace(reason)) < 8 || len(reason) > 500 {
		return ErrInvalid
	}
	if kind != "payment" && kind != "outgoing" && kind != "kyc" {
		return ErrInvalid
	}
	e := postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		_, e := tx.Exec(ctx, `INSERT INTO audit_entries(realm,actor_id,action,resource_id,reason,request_id) VALUES('admin',$1,$2,$3,$4,$5)`, operator, "money.reconcile."+kind, id, reason, identity.NewID("audit"))
		if e != nil {
			return e
		}
		// Explicit audited rechecks preserve the original external identity. They
		// only re-enable inquiry, never submission or a paid identity check.
		switch kind {
		case "payment":
			_, e = tx.Exec(ctx, `UPDATE money_payments SET state='verifying',next_attempt_at=clock_timestamp() WHERE id=$1 AND state='review' AND token IS NOT NULL`, id)
		case "outgoing":
			_, e = tx.Exec(ctx, `UPDATE money_outgoing SET state='pending',next_attempt_at=clock_timestamp() WHERE id=$1 AND state='review'`, id)
		}
		return e
	})
	if e != nil {
		return e
	}
	return s.Process(ctx, kind, id)
}

// CheckEncryption is an operator preflight; fixed queries supplied by the CLI.
func (s *Store) CheckEncryption(ctx context.Context, query string) error {
	rows, e := s.DB.Query(ctx, query)
	if e != nil {
		return e
	}
	defer rows.Close()
	for rows.Next() {
		var raw []byte
		var data map[string]any
		if e = rows.Scan(&raw); e != nil {
			return e
		}
		if e = s.open(raw, &data); e != nil {
			return ErrInvalid
		}
	}
	return rows.Err()
}

// AttachToken accepts a recovered merchant token, never a success assertion.
// Normal server-to-server inquiry must validate amount, invoice and reference.
func (s *Store) AttachToken(ctx context.Context, id, token, operator, reason string) error {

	if err := s.admitOperation(ctx, "payment", id); err != nil {
		return err
	}
	if len(token) < 8 || len(token) > 512 || operator == "" || len(strings.TrimSpace(reason)) < 8 {
		return ErrInvalid
	}
	return postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		tag, e := tx.Exec(ctx, `UPDATE money_payments SET token=$2,state='verifying',next_attempt_at=clock_timestamp(),updated_at=clock_timestamp()-interval '1 minute' WHERE id=$1 AND token IS NULL AND state IN ('requesting','review')`, id, token)
		if e != nil {
			return e
		}
		if tag.RowsAffected() != 1 {
			return ErrConflict
		}
		_, e = tx.Exec(ctx, `INSERT INTO audit_entries(realm,actor_id,action,resource_id,reason,request_id) VALUES('admin',$1,'money.payment.attach_token',$2,$3,$4)`, operator, id, reason, identity.NewID("audit"))
		return e
	})
}
