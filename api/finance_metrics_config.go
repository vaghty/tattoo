package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/subscription"
)

type financeMetricsRuntime struct {
	pool     *pgxpool.Pool
	identity catalogueDatabaseIdentity
}

type financeMetricsRow struct {
	ctx     context.Context
	runtime *financeMetricsRuntime
	args    []any
	allowed bool
}

func (r *financeMetricsRuntime) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	row := financeMetricsRow{ctx: ctx, runtime: r}
	if sql != subscription.CommercialFinanceMetricsSQL || len(args) != 4 {
		return row
	}
	session, ok1 := args[0].(string)
	token, ok2 := args[1].([]byte)
	device, ok3 := args[2].([]byte)
	idle, ok4 := args[3].(int64)
	if !ok1 || !ok2 || !ok3 || !ok4 || len(session) == 0 || len(session) > 128 || len(token) != 32 || len(device) != 32 || idle < 1 || idle > 3600 {
		return row
	}
	row.allowed = true
	row.args = []any{session, append([]byte(nil), token...), append([]byte(nil), device...), idle}
	return row
}

func (r financeMetricsRow) Scan(dest ...any) error {
	if !r.allowed || r.runtime == nil {
		return subscription.ErrCommercialFinanceMetricsCapability
	}
	return r.runtime.read(r.ctx, false, r.args, dest...)
}

func (r *financeMetricsRuntime) check(ctx context.Context) error {
	if r == nil {
		return nil
	}
	// No real user session, credential or private data is read at readiness.
	return r.read(ctx, true, []any{nil, nil, nil, nil})
}

func (r *financeMetricsRuntime) read(parent context.Context, probe bool, args []any, dest ...any) error {
	ctx, cancel := context.WithTimeout(parent, 2*time.Second)
	defer cancel()
	tx, e := r.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if e != nil {
		return subscription.ErrCommercialFinanceMetricsCapability
	}
	defer func() {
		cleanup, stop := context.WithTimeout(context.WithoutCancel(ctx), 500*time.Millisecond)
		defer stop()
		_ = tx.Rollback(cleanup)
	}()
	if e = verifyFinanceMetricsConnection(ctx, tx, r.identity); e != nil {
		return e
	}
	if probe {
		var raw []byte
		if e = tx.QueryRow(ctx, subscription.CommercialFinanceMetricsSQL, args...).Scan(&raw); e != nil {
			return subscription.ErrCommercialFinanceMetricsCapability
		}
		var marker map[string]bool
		if json.Unmarshal(raw, &marker) != nil || len(marker) != 1 || !marker["ready"] {
			return subscription.ErrCommercialFinanceMetricsCapability
		}
	} else if e = tx.QueryRow(ctx, subscription.CommercialFinanceMetricsSQL, args...).Scan(dest...); e != nil {
		return subscription.ErrCommercialFinanceMetricsCapability
	}
	if e = tx.Commit(ctx); e != nil {
		return subscription.ErrCommercialFinanceMetricsCapability
	}
	return nil
}

func verifyFinanceMetricsConnection(ctx context.Context, q subscription.CommercialProjectionQuerier, want catalogueDatabaseIdentity) error {
	got, e := getCatalogueDatabaseIdentity(ctx, q)
	if e != nil || got != want {
		return subscription.ErrCommercialFinanceMetricsCapability
	}
	return subscription.VerifyCommercialFinanceMetricsReader(ctx, q, want.schema)
}

func financeMetricsConfig(ctx context.Context, core *pgxpool.Pool) (*financeMetricsRuntime, error) {
	if os.Getenv("COMMERCIAL_FINANCE_METRICS_DATABASE_URL") != "" {
		return nil, errors.New("commercial finance metrics requires a private URL file")
	}
	path := os.Getenv("COMMERCIAL_FINANCE_METRICS_DATABASE_URL_FILE")
	if path == "" {
		return nil, nil
	}
	raw, e := adminPrivateValue(path, 4096)
	if e != nil || len(raw) > 4096 || strings.TrimSpace(string(raw)) == "" {
		return nil, errors.New("invalid commercial finance metrics URL file")
	}
	if core == nil {
		return nil, subscription.ErrCommercialFinanceMetricsCapability
	}
	startup, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	want, e := getCatalogueDatabaseIdentity(startup, core)
	if e != nil || want.schema == "" {
		return nil, subscription.ErrCommercialFinanceMetricsCapability
	}
	cfg, e := databaseConfig(strings.TrimSpace(string(raw)), true)
	if e != nil {
		return nil, errors.New("invalid dedicated commercial finance metrics database configuration")
	}
	c := core.Config().ConnConfig
	if cfg.ConnConfig.Host != c.Host || cfg.ConnConfig.Port != c.Port || cfg.ConnConfig.Database != c.Database || cfg.ConnConfig.User == c.User {
		return nil, subscription.ErrCommercialFinanceMetricsCapability
	}
	for _, f := range cfg.ConnConfig.Fallbacks {
		if f.Host != cfg.ConnConfig.Host || f.Port != cfg.ConnConfig.Port {
			return nil, subscription.ErrCommercialFinanceMetricsCapability
		}
	}
	canonical := pgx.Identifier{want.schema}.Sanitize()
	sp := cfg.ConnConfig.RuntimeParams["search_path"]
	if sp != "" && sp != want.schema && sp != canonical {
		return nil, subscription.ErrCommercialFinanceMetricsCapability
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = canonical
	cfg.MaxConns, cfg.MinConns = 2, 0
	cfg.ConnConfig.RuntimeParams["default_transaction_read_only"] = "on"
	cfg.ConnConfig.RuntimeParams["statement_timeout"] = "1500"
	cfg.ConnConfig.RuntimeParams["idle_in_transaction_session_timeout"] = "2000"
	cfg.AfterConnect = func(ctx context.Context, c *pgx.Conn) error { return verifyFinanceMetricsConnection(ctx, c, want) }
	pool, e := pgxpool.NewWithConfig(startup, cfg)
	if e != nil {
		return nil, subscription.ErrCommercialFinanceMetricsCapability
	}
	r := &financeMetricsRuntime{pool: pool, identity: want}
	if e = r.check(startup); e != nil {
		pool.Close()
		return nil, subscription.ErrCommercialFinanceMetricsCapability
	}
	return r, nil
}
