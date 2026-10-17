package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/money"
	"vaghty.com/barbers/migrations"
)

func TestMoneyOperatorRejectsSmallPoolBeforeSchema(t *testing.T) {
	config, err := pgxpool.ParseConfig("postgres://fixture@127.0.0.1:1/fixture")
	if err != nil {
		t.Fatal(err)
	}
	config.MaxConns, config.MinConns = 1, 0
	pool, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err := moneyOperator(context.Background(), pool, []string{"reconcile", "payment", "unused", "operator", "test pool validation"}); !errors.Is(err, money.ErrWorkerCapacity) {
		t.Fatalf("operator path attempted schema/Process with pool one: %v", err)
	}
}

func captureMoneyOperator(t *testing.T, db *pgxpool.Pool, args []string) (string, error) {
	t.Helper()
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stdout
	os.Stdout = writer
	defer func() { os.Stdout = old; _ = reader.Close(); _ = writer.Close() }()
	output := make(chan []byte, 1)
	go func() { bytes, _ := io.ReadAll(reader); output <- bytes }()
	err = moneyOperator(context.Background(), db, args)
	_ = writer.Close()
	return string(<-output), err
}

func TestMoneySubmissionCLIUsesAuditedVersionedCommandsWithoutVendorConfig(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL required")
	}
	ctx := context.Background()
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	if err = migrations.Apply(ctx, db); err != nil {
		t.Fatal(err)
	}
	store := &money.Store{DB: db}
	original, err := store.SubmissionState(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		state, err := store.SubmissionState(ctx)
		if err != nil {
			t.Error(err)
			return
		}
		if state.Frozen != original.Frozen {
			if _, err = store.ChangeSubmissionFreeze(ctx, original.Frozen, state.Version, identity.NewID("freeze"), "fixture-cleanup", "Restore synthetic CLI control"); err != nil {
				t.Error(err)
			}
		}
	})
	for _, name := range []string{"AUTH_KEY_B64", "FINANCE_KEY_B64", "VANDAR_API_KEY", "VANDAR_ACCESS_TOKEN", "VANDAR_REFRESH_TOKEN"} {
		t.Setenv(name, "")
	}
	request := identity.NewID("freeze")
	args := []string{"submission-freeze", fmt.Sprint(original.Version), request, "fixture-operator", "Synthetic CLI stop command"}
	text, err := captureMoneyOperator(t, db, args)
	if err != nil {
		t.Fatal(err)
	}
	var change money.SubmissionChange
	if err = json.Unmarshal([]byte(text), &change); err != nil || !change.NewFrozen || change.NewVersion != original.Version+1 {
		t.Fatalf("bad CLI change: %s %v", text, err)
	}
	resumed, err := store.ChangeSubmissionFreeze(ctx, false, change.NewVersion, identity.NewID("freeze"), "fixture-operator", "Synthetic CLI resume command")
	if err != nil {
		t.Fatal(err)
	}
	retry, err := captureMoneyOperator(t, db, args)
	if err != nil || retry != text {
		t.Fatalf("CLI retry is not original result: %s %v", retry, err)
	}
	status, err := captureMoneyOperator(t, db, []string{"submission-status"})
	var report struct {
		Control money.SubmissionState `json:"control"`
	}
	if err != nil || json.Unmarshal([]byte(status), &report) != nil || report.Control.Frozen || report.Control.Version != resumed.NewVersion {
		t.Fatalf("CLI status confused replay/current: %s %v", status, err)
	}
	if _, err = captureMoneyOperator(t, db, []string{"submission-resume", "invalid", identity.NewID("freeze"), "fixture-operator", "Synthetic invalid command"}); !errors.Is(err, money.ErrInvalid) {
		t.Fatalf("invalid CLI version accepted: %v", err)
	}
}

type acquireDeadlineTrace struct {
	t        *testing.T
	limit    time.Duration
	observed bool
}

func (trace *acquireDeadlineTrace) TraceAcquireStart(ctx context.Context, _ *pgxpool.Pool, _ pgxpool.TraceAcquireStartData) context.Context {
	trace.observed = true
	deadline, ok := ctx.Deadline()
	if !ok || time.Until(deadline) > trace.limit || time.Until(deadline) <= 0 {
		trace.t.Error("operator/report acquired a DB connection without its deadline")
	}
	return ctx
}

func (*acquireDeadlineTrace) TraceAcquireEnd(context.Context, *pgxpool.Pool, pgxpool.TraceAcquireEndData) {
}
func (*acquireDeadlineTrace) TraceQueryStart(ctx context.Context, _ *pgx.Conn, _ pgx.TraceQueryStartData) context.Context {
	return ctx
}
func (*acquireDeadlineTrace) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {}

func TestOperatorSchemaAndDirectReportHaveDeadlines(t *testing.T) {
	for _, directReport := range []bool{false, true} {
		config, err := pgxpool.ParseConfig("postgres://fixture@127.0.0.1:1/fixture")
		if err != nil {
			t.Fatal(err)
		}
		config.MaxConns, config.MinConns = 2, 0
		trace := &acquireDeadlineTrace{t: t, limit: 45 * time.Second}
		if directReport {
			trace.limit = 30 * time.Second
		}
		config.ConnConfig.Tracer = trace
		// Connection creation uses pgxpool's background context. Observe the
		// actual caller at AcquireStart instead of confusing those lifetimes.
		config.BeforeConnect = func(context.Context, *pgx.ConnConfig) error {
			return errors.New("synthetic connection unavailable")
		}
		pool, err := pgxpool.NewWithConfig(context.Background(), config)
		if err != nil {
			t.Fatal(err)
		}
		if directReport {
			err = (&money.Store{DB: pool}).Report(context.Background(), io.Discard)
		} else {
			err = moneyOperator(context.Background(), pool, []string{"report"})
		}
		pool.Close()
		if err == nil || !trace.observed {
			t.Fatalf("database deadline fixture did not run: %v", err)
		}
	}
}

func TestServeAndMoneyCLIRejectPoolOneBeforeDependencies(t *testing.T) {
	oldArgs := os.Args
	t.Cleanup(func() { os.Args = oldArgs })
	t.Setenv("DATABASE_URL", "postgres://fixture@127.0.0.1:1/fixture")
	t.Setenv("REDIS_URL", "redis://127.0.0.1:1")
	t.Setenv("DB_POOL_MAX_CONNS", "1")
	for _, args := range [][]string{{"barbers"}, {"barbers", "money", "reconcile", "payment", "unused", "operator", "test pool validation"}} {
		os.Args = args
		if err := run(); err == nil || !strings.Contains(err.Error(), "at least 2") {
			t.Fatalf("startup did not reject worker pool one: %v", err)
		}
	}
}
