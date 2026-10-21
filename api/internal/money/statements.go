package money

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"github.com/jackc/pgx/v5"
	"math"
	"net/url"
	"strings"
	"vaghty.com/barbers/internal/postgres"
)

// Statement projections deliberately discard names, cards, mobiles, tokens and
// descriptions. They are evidence for reconciliation, never authority to mint.
type StatementItem struct {
	ID            scalar `json:"id"`
	Amount        scalar `json:"amount"`
	Fee           scalar `json:"wage"`
	Status        int    `json:"status"`
	Factor        scalar `json:"factorNumber"`
	PaymentNumber scalar `json:"payment_number"`
}

func tomanRial(value scalar) (int64, error) {
	parts := strings.Split(string(value), ".")
	if len(parts) > 2 {
		return 0, ErrConflict
	}
	n, e := exactRial(scalar(parts[0]))
	if e != nil || n > math.MaxInt64/10 {
		return 0, ErrConflict
	}
	fraction := int64(0)
	if len(parts) == 2 {
		if len(parts[1]) == 0 || parts[1][0] < '0' || parts[1][0] > '9' || strings.Trim(parts[1][1:], "0") != "" {
			return 0, ErrConflict
		}
		fraction = int64(parts[1][0] - '0')
	}
	if n*10 > math.MaxInt64-fraction {
		return 0, ErrConflict
	}
	return n*10 + fraction, nil
}
func (v Vandar) Statement(ctx context.Context, cursor string) ([]StatementItem, bool, error) {
	q := url.Values{"per_page": {"100"}, "order": {"ASC"}}
	if cursor != "" {
		q.Set("start_after", cursor)
	}
	var out struct {
		Status int             `json:"status"`
		More   *bool           `json:"has_more"`
		Data   json.RawMessage `json:"data"`
	}
	if e := v.call(ctx, "GET", v.business()+"/transaction?"+q.Encode(), nil, &out); e != nil {
		return nil, false, e
	}
	if out.Status != 1 || out.More == nil {
		return nil, false, ErrUnavailable
	}
	var items []StatementItem
	if len(out.Data) > 0 && out.Data[0] == '[' {
		if e := json.Unmarshal(out.Data, &items); e != nil {
			return nil, false, ErrUnavailable
		}
	} else {
		var item StatementItem
		if e := json.Unmarshal(out.Data, &item); e != nil {
			return nil, false, ErrUnavailable
		}
		if item.ID != "" {
			items = append(items, item)
		}
	}
	if *out.More && len(items) == 0 {
		return nil, false, ErrConflict
	}
	return items, *out.More, nil
}

// ImportStatement commits one bounded page atomically with its cursor. Re-run to
// drain history. A full refresh (cursor "") also observes changes to old rows.
func (s *Store) ImportStatement(ctx context.Context, v Vandar, refresh bool) error {
	cursorKey := v.Business
	if refresh {
		cursorKey += ":refresh"
	}
	var cursor string
	{
		e := s.DB.QueryRow(ctx, `SELECT cursor_id FROM money_statement_cursor WHERE business=$1`, cursorKey).Scan(&cursor)
		if e != nil && e != pgx.ErrNoRows {
			return e
		}
	}
	items, more, e := v.Statement(ctx, cursor)
	if e != nil {
		return e
	}
	return postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		if _, e := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, "statement:"+v.Business); e != nil {
			return e
		}
		var current string
		e := tx.QueryRow(ctx, `SELECT cursor_id FROM money_statement_cursor WHERE business=$1`, cursorKey).Scan(&current)
		if e != nil && e != pgx.ErrNoRows {
			return e
		}
		if current != cursor {
			return ErrConflict
		}
		next := cursor
		seen := map[string]bool{}
		for _, item := range items {
			id := string(item.ID)
			if id == "" || id == "null" || id == cursor || seen[id] {
				return ErrConflict
			}
			seen[id] = true
			n, e := tomanRial(item.Amount)
			if e != nil {
				return e
			}
			fee, e := tomanRial(item.Fee)
			if e != nil {
				return e
			}
			factor, payment := string(item.Factor), string(item.PaymentNumber)
			if factor == "null" {
				factor = ""
			}
			if payment == "null" {
				payment = ""
			}
			safe := map[string]any{"id": id, "amount_rial": n, "fee_rial": fee, "status": item.Status, "factor_number": factor, "payment_number": payment}
			raw, e := json.Marshal(safe)
			if e != nil {
				return e
			}
			digest := fmt.Sprintf("%x", sha256.Sum256(raw))
			if _, e = tx.Exec(ctx, `INSERT INTO money_statement_evidence(business,external_id,digest,observation) VALUES($1,$2,$3,$4) ON CONFLICT DO NOTHING`, v.Business, id, digest, raw); e != nil {
				return e
			}
			if _, e = tx.Exec(ctx, `INSERT INTO money_statement_items(business,external_id,amount_rial,fee_rial,status,factor_number,payment_number) VALUES($1,$2,$3,$4,$5,$6,$7) ON CONFLICT(business,external_id) DO UPDATE SET amount_rial=EXCLUDED.amount_rial,fee_rial=EXCLUDED.fee_rial,status=EXCLUDED.status,factor_number=EXCLUDED.factor_number,payment_number=EXCLUDED.payment_number,observed_at=clock_timestamp()`, v.Business, id, n, fee, item.Status, factor, payment); e != nil {
				return e
			}
			next = id
		}
		if refresh && !more {
			next = ""
		}
		{
			_, e = tx.Exec(ctx, `INSERT INTO money_statement_cursor(business,cursor_id) VALUES($1,$2) ON CONFLICT(business) DO UPDATE SET cursor_id=EXCLUDED.cursor_id,updated_at=clock_timestamp()`, cursorKey, next)
		}
		return e
	})
}
