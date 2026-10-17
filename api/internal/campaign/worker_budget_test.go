package campaign

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/money"
)

func TestCampaignSharesMoneyWorkerAdmissionBeforeDatabase(t *testing.T) {
	config, err := pgxpool.ParseConfig("postgres://fixture@127.0.0.1:1/fixture")
	if err != nil {
		t.Fatal(err)
	}
	config.MaxConns, config.MinConns = 2, 0
	var connects atomic.Int32
	config.BeforeConnect = func(context.Context, *pgx.ConnConfig) error {
		connects.Add(1)
		return errors.New("unexpected database connection")
	}
	pool, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	finance := &money.Store{DB: pool}
	release, err := finance.AcquireWorker(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	store := &Store{Money: finance, Sender: &fakeSender{}}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Millisecond)
	defer cancel()
	if err := store.Process(ctx, 1); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("campaign bypassed the shared money guard: %v", err)
	}
	if connects.Load() != 0 {
		t.Fatal("campaign acquired a DB connection before worker admission")
	}
}
