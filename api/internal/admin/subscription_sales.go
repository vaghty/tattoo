package admin

import (
	"context"
	"encoding/json"
	"github.com/jackc/pgx/v5"
	"vaghty.com/barbers/internal/postgres"
)

type CommercialSalesPauseInput struct {
	Action    string `json:"action"`
	Version   int64  `json:"version"`
	Confirmed bool   `json:"confirmed"`
	Reason    string `json:"reason"`
}
type CommercialSalesState struct {
	DynamicAdmission bool  `json:"dynamic_admission"`
	Version          int64 `json:"version"`
}

// PauseCommercialSales stops only NEW dynamic admissions. Existing approved
// orders/receipts/captures, legacy catalogue controls and publication survive.
// Re-enabling requires a separate future verified operational capability.
func (s *Service) PauseCommercialSales(ctx context.Context, p Principal, key, requestID string, in CommercialSalesPauseInput) (postgres.Result, error) {
	empty := postgres.Result{}
	if in.Action != "pause" || in.Version < 1 || !in.Confirmed || !validText(in.Reason, 8, 500) {
		return empty, ErrInvalid
	}
	body, e := json.Marshal(in)
	if e != nil {
		return empty, ErrInvalid
	}
	auth := func(tx pgx.Tx) error { return s.management(ctx, tx, p, PermissionSubscriptionSalesManage) }
	return postgres.Execute(ctx, s.DB, postgres.Command{Realm: "admin", ActorID: p.ID, Operation: "subscription.sales.pause", Key: key, Body: body, Authorize: auth}, func(tx pgx.Tx) (postgres.Result, error) {
		var before CommercialSalesState
		// Checkout holds a SHARE lock on exactly this switch through admission.
		// Stop waits for admitted transactions, then later admission observes false.
		if e := tx.QueryRow(ctx, `SELECT enabled,version FROM subscription_dynamic_admission WHERE singleton FOR UPDATE`).Scan(&before.DynamicAdmission, &before.Version); e != nil {
			return empty, e
		}
		if e := auth(tx); e != nil {
			return empty, e
		}
		if before.Version != in.Version {
			return empty, ErrConflict
		}
		after := before
		if before.DynamicAdmission {
			if e := tx.QueryRow(ctx, `UPDATE subscription_dynamic_admission SET enabled=false WHERE singleton RETURNING enabled,version`).Scan(&after.DynamicAdmission, &after.Version); e != nil {
				return empty, e
			}
			if after.DynamicAdmission || after.Version != before.Version+1 {
				return empty, ErrConflict
			}
		}
		summary, e := json.Marshal(map[string]CommercialSalesState{"before": before, "after": after})
		if e != nil {
			return empty, e
		}
		if _, e = tx.Exec(ctx, `INSERT INTO audit_entries(realm,actor_id,action,resource_id,reason,request_id,change_summary) VALUES('admin',$1,'subscription.sales.pause','dynamic_admission',$2,$3,$4::jsonb)`, p.ID, in.Reason, requestID, string(summary)); e != nil {
			return empty, e
		}
		return result(after)
	})
}
