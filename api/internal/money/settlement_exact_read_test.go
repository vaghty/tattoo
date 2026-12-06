package money

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"

	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/postgres"
	"vaghty.com/barbers/internal/publicsite"
)

func TestPreviewExactSettlementPostgres(t *testing.T) {
	s, customer, owner, business := fixture(t)
	ctx := context.Background()
	id := booking(t, s, customer, business)
	if _, err := s.DB.Exec(ctx, `UPDATE appointments SET status='completed',
	           hold_expires_at=NULL,completed_at=clock_timestamp(),version=5,
	           settlement_requested=true WHERE id=$1`, id); err != nil {
		t.Fatal(err)
	}
	cfg, err := publicsite.New("https://vaghty.test", "vaghty.test")
	if err != nil {
		t.Fatal(err)
	}
	tenant := publicsite.With(ctx, cfg.Site("same.vaghty.test", business, "same", true))
	t.Run("full no deposit applied", func(t *testing.T) {
		got, err := s.PreviewExactSettlement(tenant, customer, id)
		want := ExactSettlementQuote{Version: 5, Total: 1000000, Due: 1000000, CanUseGateway: true}
		if err != nil || got != want {
			t.Fatalf("got %+v (%v), want %+v", got, err, want)
		}
	})
	t.Run("another customer or business has no quote", func(t *testing.T) {
		_, other, _, foreign := fixture(t)
		cases := []struct {
			ctx      context.Context
			customer int64
		}{
			{ctx, other},
			{publicsite.With(ctx, cfg.Site("other.vaghty.test", foreign, "other", true)), customer},
			{publicsite.With(ctx, publicsite.Site{Tenant: true}), customer},
		}
		for _, test := range cases {
			if got, err := s.PreviewExactSettlement(test.ctx, test.customer, id); !errors.Is(err, ErrMissing) || got != (ExactSettlementQuote{}) {
				t.Fatalf("got %+v (%v), want missing", got, err)
			}
		}
	})
	t.Run("partial applied and cash, backed wallet, no writes from repeated quote", func(t *testing.T) {
		topup(t, s, customer, 700000)
		_, err := s.DB.Exec(ctx, `UPDATE appointments SET online_rial=200000,offline_rial=100000,
		                         collected_rial=300000,version=6 WHERE id=$1`, id)
		if err != nil {
			t.Fatal(err)
		}
		before := exactReadCounters(t, s, id, customer)
		for range 2 {
			got, err := s.PreviewExactSettlement(tenant, customer, id)
			want := ExactSettlementQuote{Version: 6, Total: 1000000, Online: 200000, Cash: 100000,
				Due: 700000, CanUseWallet: true, CanUseGateway: true}
			if err != nil || got != want {
				t.Fatalf("got %+v (%v), want %+v", got, err, want)
			}
		}
		if after := exactReadCounters(t, s, id, customer); after != before {
			t.Fatalf("preview changed booking or financial counts: %v -> %v", before, after)
		}
		checkBalance(t, s, Account("customer", customer), 700000)
		checkBalance(t, s, Account("provider", owner), 0)
	})
	t.Run("uncertain collection blocks offer, terminal failure permits a new quote", func(t *testing.T) {
		payment := identity.NewID("pay")
		_, err := s.DB.Exec(ctx, `INSERT INTO money_payments(id,realm,actor_id,purpose,booking_id,amount,state)
		                          VALUES($1,'customer',$2,'settlement',$3,700000,'review')`, payment, customer, id)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.PreviewExactSettlement(ctx, customer, id); !errors.Is(err, ErrConflict) {
			t.Fatalf("uncertain collection must block: %v", err)
		}
		if _, err := s.DB.Exec(ctx, `UPDATE money_payments SET state='failed' WHERE id=$1`, payment); err != nil {
			t.Fatal(err)
		}
		if got, err := s.PreviewExactSettlement(ctx, customer, id); err != nil || got.Due != 700000 {
			t.Fatalf("terminal fixture: got %+v (%v)", got, err)
		}
	})
	t.Run("unbacked ledger balance cannot advertise wallet", func(t *testing.T) {
		if err := postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
			return Transfer(ctx, tx, "preview-test:"+id, "system:clearing", Account("customer", customer), 1000, "wallet.topup", id)
		}); err != nil {
			t.Fatal(err)
		}
		if _, err := s.DB.Exec(ctx, `UPDATE appointments SET offline_rial=99000,version=7 WHERE id=$1`, id); err != nil {
			t.Fatal(err)
		}
		if got, err := s.PreviewExactSettlement(ctx, customer, id); err != nil || got.CanUseWallet || !got.CanUseGateway || got.Due != 701000 {
			t.Fatalf("wallet availability must respect lots: got %+v (%v)", got, err)
		}
	})
}

func exactReadCounters(t *testing.T, s *Store, id string, customer int64) (counts [4]int64) {
	t.Helper()
	err := s.DB.QueryRow(context.Background(), `
		SELECT a.version,
		       (SELECT COUNT(*) FROM money_payments WHERE booking_id=a.id),
		       (SELECT COUNT(*) FROM money_transfers WHERE reference=a.id),
		       (SELECT COALESCE(SUM(available),0) FROM money_lots WHERE customer_id=$2)
		FROM appointments a WHERE a.id=$1`, id, customer).Scan(&counts[0], &counts[1], &counts[2], &counts[3])
	if err != nil {
		t.Fatal(err)
	}
	return
}
