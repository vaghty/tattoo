package offers

import (
	"context"
)

type ServicePerformance struct {
	ID        string `json:"service_id"`
	Name      string `json:"name"`
	Completed int    `json:"completed"`
	Discount  string `json:"discount_rial"`
	Gross     string `json:"gross_rial"`
	Net       string `json:"net_rial"`
}
type Insights struct {
	Totals             Performance          `json:"totals"`
	Services           []ServicePerformance `json:"services"`
	CompletedCustomers int                  `json:"completed_customers"`
	CustomersReturned  int                  `json:"customers_returned"`
	ViewsMeasured      bool                 `json:"views_measured"`
	Attribution        string               `json:"attribution"`
}

func (s Store) Insights(ctx context.Context, actor int64, id string) (Insights, error) {
	out := Insights{Services: []ServicePerformance{}, ViewsMeasured: true, Attribution: "observed_booking_history_not_causal"}
	biz, e := business(ctx, s.DB, actor)
	if e != nil {
		return out, e
	}
	if _, e = readOffer(ctx, s.DB, biz, id); e != nil {
		return out, e
	}
	out.Totals, e = s.Performance(ctx, s.DB, biz, id)
	if e != nil {
		return out, e
	}
	rows, e := s.DB.Query(ctx, `SELECT l->>'service_id',max(s->>'name'),count(*),sum((l->>'discount_rial')::bigint)::text,sum((l->>'original_rial')::bigint)::text,sum((l->>'final_rial')::bigint)::text FROM offer_redemptions r JOIN appointments a ON a.id=r.booking_id CROSS JOIN LATERAL jsonb_array_elements(r.snapshot->'lines') l CROSS JOIN LATERAL jsonb_array_elements(a.services) s WHERE r.business_id=$1 AND r.offer_id=$2 AND r.state='completed' AND a.payment_mode<>'mock' AND s->>'id'=l->>'service_id' AND (l->>'discount_rial')::bigint>0 GROUP BY l->>'service_id' ORDER BY l->>'service_id'`, biz, id)
	if e != nil {
		return out, e
	}
	for rows.Next() {
		var p ServicePerformance
		if e = rows.Scan(&p.ID, &p.Name, &p.Completed, &p.Discount, &p.Gross, &p.Net); e != nil {
			rows.Close()
			return out, e
		}
		out.Services = append(out.Services, p)
	}
	e = rows.Err()
	rows.Close()
	if e != nil {
		return out, e
	}
	e = s.DB.QueryRow(ctx, `SELECT count(DISTINCT r.client_id),count(DISTINCT r.client_id) FILTER(WHERE EXISTS(SELECT 1 FROM appointments later WHERE later.business_id=r.business_id AND later.client_id=r.client_id AND later.status='completed' AND later.payment_mode<>'mock' AND later.starts_at>a.starts_at AND later.id<>a.id)) FROM offer_redemptions r JOIN appointments a ON a.id=r.booking_id WHERE r.business_id=$1 AND r.offer_id=$2 AND r.state='completed' AND a.payment_mode<>'mock'`, biz, id).Scan(&out.CompletedCustomers, &out.CustomersReturned)
	return out, e
}
