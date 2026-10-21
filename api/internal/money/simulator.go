package money

import (
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
	"strings"
)

// Simulator uses durable vendor state separate from the application's journal.
// Production configuration rejects this adapter. It never contacts a bank.
// A timeout_after_accept fault commits remotely then loses the local response.
type Simulator struct{ DB *pgxpool.Pool }

func (v Simulator) submit(ctx context.Context, kind, id, ref string, n int64) (ExternalResult, error) {
	var fault string
	e := v.DB.QueryRow(ctx, `INSERT INTO money_simulator(id,kind,amount,reference) VALUES($1,$2,$3,$4)
 ON CONFLICT(id) DO UPDATE SET calls=money_simulator.calls+1
 WHERE money_simulator.kind=EXCLUDED.kind AND money_simulator.amount=EXCLUDED.amount AND money_simulator.reference=EXCLUDED.reference RETURNING fault`, id, kind, n, ref).Scan(&fault)
	if e != nil {
		return ExternalResult{}, ErrConflict
	}
	if fault == "timeout_after_accept" {
		return ExternalResult{}, ErrUnavailable
	}
	return ExternalResult{State: "pending", Reference: id}, nil
}
func (v Simulator) Request(ctx context.Context, id string, n int64, callback string) (string, error) {
	_, e := v.submit(ctx, "payment", id, "sim:"+id, n)
	return "sim:" + id, e
}
func (v Simulator) Verify(ctx context.Context, id, token string, n int64) (Capture, error) {
	var state, ref string
	var amount int64
	e := v.DB.QueryRow(ctx, `SELECT state,reference,amount FROM money_simulator WHERE id=$1 AND kind='payment'`, id).Scan(&state, &ref, &amount)
	if e != nil {
		return Capture{}, e
	}
	if ref != token || amount != n {
		return Capture{}, ErrConflict
	}
	if state == "settled" {
		state = "paid"
	}
	if state == "returned" {
		state = "failed"
	}
	return Capture{State: state, Reference: ref, Amount: amount}, nil
}
func (v Simulator) CheckIdentity(ctx context.Context, id string, in Identity) (bool, error) {
	return v.CheckIdentityStage(ctx, id, "identity", in)
}
func (v Simulator) CheckIdentityStage(ctx context.Context, id, stage string, in Identity) (bool, error) {
	// Identity mismatches/failures can be injected with simulator-control before retry.
	_, e := v.submit(ctx, "kyc", id+":"+stage, id, 0)
	if e != nil {
		return false, e
	}
	var state string
	e = v.DB.QueryRow(ctx, `SELECT state FROM money_simulator WHERE id=$1`, id+":"+stage).Scan(&state)
	return state != "failed", e
}
func (v Simulator) Payout(ctx context.Context, id string, n int64, in Identity) (ExternalResult, error) {
	return v.submit(ctx, "payout", id, id, n)
}
func (v Simulator) Refund(ctx context.Context, id, ref string, n int64) (ExternalResult, error) {
	return v.submit(ctx, "refund", id, ref, n)
}
func (v Simulator) Inquiry(ctx context.Context, id string) (ExternalResult, error) {
	id = strings.TrimPrefix(id, "refund:")
	var state string
	var n int64
	e := v.DB.QueryRow(ctx, `SELECT state,amount FROM money_simulator WHERE id=$1 AND kind IN ('payout','refund')`, id).Scan(&state, &n)
	if e != nil {
		return ExternalResult{}, e
	}
	out := ExternalResult{State: state, Reference: id}
	switch state {
	case "settled":
		out.Settled = n
	case "failed", "returned":
		out.State = "failed"
		out.Returned = n
	case "partial":
		out.Settled = n / 20 * 10
		out.Returned = n - out.Settled
	}
	return out, nil
}
func (v Simulator) Control(ctx context.Context, id, state string) error {
	switch state {
	case "pending", "settled", "failed", "returned", "partial", "timeout_after_accept":
	default:
		return ErrInvalid
	}
	query := `UPDATE money_simulator SET state=$2 WHERE id=$1`
	if state == "timeout_after_accept" {
		query = `UPDATE money_simulator SET fault=$2 WHERE id=$1`
	}
	tag, e := v.DB.Exec(ctx, query, id, state)
	if e != nil {
		return e
	}
	if tag.RowsAffected() != 1 {
		return ErrMissing
	}
	return nil
}
