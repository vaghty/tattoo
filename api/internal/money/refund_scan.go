package money

import (
	"context"
	"encoding/json"
	"net/url"
	"strconv"
	"time"
)

func (v Vandar) RefundPage(ctx context.Context, id string, page int, from, through time.Time) ([]settlementRow, bool, error) {
	q := url.Values{"per_page": {"100"}, "page": {strconv.Itoa(page)}, "order": {"desc"}, "created_at_from": {from.Format("2006-01-02 15:04:05")}, "created_at_to": {through.Format("2006-01-02 15:04:05")}}
	var out struct {
		Data struct {
			More scalar          `json:"has_more"`
			Rows []settlementRow `json:"settlements"`
		} `json:"data"`
	}
	if e := v.call(ctx, "GET", "https://api.vandar.io/v4/business/"+url.PathEscape(v.Business)+"/settlement?"+q.Encode(), nil, &out); e != nil {
		return nil, false, e
	}
	if out.Data.More != "true" && out.Data.More != "false" && out.Data.More != "1" && out.Data.More != "0" {
		return nil, false, ErrUnavailable
	}
	more := out.Data.More == "true" || out.Data.More == "1"
	if more && len(out.Data.Rows) == 0 {
		return nil, false, ErrConflict
	}
	rows := []settlementRow{}
	seen := map[scalar]bool{}
	for _, r := range out.Data.Rows {
		if string(r.PaymentNumber) != id || r.Type != "refund" {
			continue
		}
		if r.ID == "" || r.ID == "null" || seen[r.ID] {
			return nil, false, ErrConflict
		}
		seen[r.ID] = true
		r.IBAN = ""
		rows = append(rows, r)
	}
	return rows, more, nil
}
func (s *Store) scanRefund(ctx context.Context, v Vandar, id string, n int64) (ExternalResult, error) {
	if _, e := s.DB.Exec(ctx, `INSERT INTO money_refund_scans(outgoing_id) VALUES($1) ON CONFLICT DO NOTHING`, id); e != nil {
		return ExternalResult{}, e
	}
	var page int
	var through, created time.Time
	var raw []byte
	e := s.DB.QueryRow(ctx, `SELECT x.page,x.through_at,x.matches,o.created_at FROM money_refund_scans x JOIN money_outgoing o ON o.id=x.outgoing_id WHERE x.outgoing_id=$1`, id).Scan(&page, &through, &raw, &created)
	if e != nil {
		return ExternalResult{}, e
	}
	var saved []settlementRow
	if e = json.Unmarshal(raw, &saved); e != nil {
		return ExternalResult{}, e
	}
	loc := time.FixedZone("Tehran", 12600)
	rows, more, e := v.RefundPage(ctx, id, page, created.Add(-24*time.Hour).In(loc), through.In(loc))
	if e != nil {
		return ExternalResult{}, e
	}
	byID := map[scalar]settlementRow{}
	for _, r := range saved {
		byID[r.ID] = r
	}
	for _, r := range rows {
		if previous, ok := byID[r.ID]; ok && previous.Amount != r.Amount {
			return ExternalResult{}, ErrConflict
		}
		byID[r.ID] = r
	}
	saved = make([]settlementRow, 0, len(byID))
	for _, r := range byID {
		saved = append(saved, r)
	}
	if len(saved) > 1000 {
		return ExternalResult{}, ErrConflict
	}
	if more {
		raw, e = json.Marshal(saved)
		if e != nil {
			return ExternalResult{}, e
		}
		_, e = s.DB.Exec(ctx, `UPDATE money_refund_scans SET page=page+1,matches=$2 WHERE outgoing_id=$1`, id, raw)
		return ExternalResult{State: "pending", Reference: id}, e
	}
	// No match is not evidence of failure. A new pass may observe delayed rows.
	_, e = s.DB.Exec(ctx, `UPDATE money_refund_scans SET page=1,through_at=clock_timestamp(),matches='[]' WHERE outgoing_id=$1`, id)
	if e != nil {
		return ExternalResult{}, e
	}
	if len(saved) == 0 {
		return ExternalResult{}, ErrUnavailable
	}
	result, e := settlementResult(saved, id)
	if e != nil {
		return result, e
	}
	total := int64(0)
	for _, r := range saved {
		amount, e := exactRial(r.Amount)
		if e != nil || amount > n-total {
			return result, ErrConflict
		}
		total += amount
	}
	if total < n {
		result.State = "pending"
	}
	return result, nil
}
