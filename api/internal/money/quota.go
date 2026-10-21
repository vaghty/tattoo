package money

import (
	"context"
	"time"
)

// Space requests across all replicas using one small row per merchant/method.
// No network call or sleep holds a database transaction. Conservative spacing
// leaves headroom under the documented 30 POST / 100 other requests per 3s.
func (s *Store) GatewayQuota(business string) func(context.Context, string) error {
	return func(ctx context.Context, method string) error {
		spacing := int64(40)
		bucket := "read"
		if method == "POST" {
			spacing = 120
			bucket = "write"
		}
		for {
			var claimed bool
			e := s.DB.QueryRow(ctx, `WITH slot AS (
    INSERT INTO money_gateway_quota(scope,next_at) VALUES($1,clock_timestamp()+$2*interval '1 millisecond')
    ON CONFLICT(scope) DO UPDATE SET next_at=clock_timestamp()+$2*interval '1 millisecond'
    WHERE money_gateway_quota.next_at<=clock_timestamp() RETURNING 1
   ) SELECT EXISTS(SELECT 1 FROM slot)`, business+":"+bucket, spacing).Scan(&claimed)
			if e != nil {
				return e
			}
			if claimed {
				return nil
			}
			t := time.NewTimer(time.Duration(spacing) * time.Millisecond)
			select {
			case <-ctx.Done():
				t.Stop()
				return ctx.Err()
			case <-t.C:
			}
		}
	}
}
