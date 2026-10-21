package money

import (
	"context"
	"github.com/jackc/pgx/v5"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/postgres"
)

// BuySMS retains the original purchased-funds default for existing callers.
func (s *Store) BuySMS(ctx context.Context, actor int64, key string, quantity int64) (postgres.Result, error) {
	return s.BuySMSFrom(ctx, actor, key, quantity, "purchased")
}
func (s *Store) BuySMSFrom(ctx context.Context, actor int64, key string, quantity int64, source string) (postgres.Result, error) {
	if source == "" {
		source = "purchased"
	}
	if source != "purchased" && source != "earned" {
		return postgres.Result{}, ErrInvalid
	}
	if !s.SMSEnabled {
		return postgres.Result{}, ErrUnavailable
	}
	if quantity < 1 || quantity > 1000000 {
		return postgres.Result{}, ErrInvalid
	}
	return s.Command(ctx, "provider", actor, key, "wallet.sms", map[string]any{"quantity": quantity, "source": source}, func(tx pgx.Tx) (any, error) {
		if e := LockWallet(ctx, tx, "provider", actor); e != nil {
			return nil, e
		}
		n := quantity * SMSPrice
		account := SpendingAccount("provider", actor)
		if source == "earned" {
			account = Account("provider", actor)
		}
		id := identity.NewID("smsbuy")
		available, e := balance(ctx, tx, account)
		if e != nil {
			return nil, e
		}
		if available < n {
			return nil, ErrFunds
		}
		funding := []struct {
			id string
			n  int64
		}{}
		if source == "purchased" {
			rows, e := tx.Query(ctx, `SELECT payment_id,available FROM money_lots WHERE provider_id=$1 AND available>0 ORDER BY created_at,payment_id FOR UPDATE`, actor)
			if e != nil {
				return nil, e
			}
			type lot struct {
				id string
				n  int64
			}
			lots := []lot{}
			for rows.Next() {
				var l lot
				if e = rows.Scan(&l.id, &l.n); e != nil {
					rows.Close()
					return nil, e
				}
				lots = append(lots, l)
			}
			rows.Close()
			if e = rows.Err(); e != nil {
				return nil, e
			}
			remaining := n
			for _, l := range lots {
				take := min(remaining, l.n)
				if take == 0 {
					break
				}
				if _, e = tx.Exec(ctx, `UPDATE money_lots SET available=available-$2 WHERE payment_id=$1`, l.id, take); e != nil {
					return nil, e
				}
				funding = append(funding, struct {
					id string
					n  int64
				}{l.id, take})
				remaining -= take
			}
			if remaining != 0 {
				return nil, ErrConflict
			}

		}
		if e = Transfer(ctx, tx, id, account, "system:sms", n, "sms.purchase", id); e != nil {
			return nil, e
		}
		_, e = tx.Exec(ctx, `INSERT INTO sms_credit_entries(id,provider_id,available_delta,reserved_delta,kind,reference) VALUES($1,$2,$3,0,'purchase',$1)`, id, actor, quantity)
		if e != nil {
			return nil, e
		}
		if _, e = tx.Exec(ctx, `UPDATE sms_purchase_lots SET source=$2 WHERE id=$1`, id, "wallet_"+source); e != nil {
			return nil, e
		}
		if source == "earned" {
			funding = append(funding, struct {
				id string
				n  int64
			}{account, n})
		}
		for _, f := range funding {
			if _, e = tx.Exec(ctx, `INSERT INTO sms_purchase_funding(purchase_id,source_reference,amount_rial) VALUES($1,$2,$3)`, id, f.id, f.n); e != nil {
				return nil, e
			}
		}
		return map[string]string{"state": "paid", "id": id}, nil
	})
}
