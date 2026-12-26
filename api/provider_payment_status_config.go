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

type providerPaymentStatusRuntime struct {
	pool     *pgxpool.Pool
	identity catalogueDatabaseIdentity
}

type providerPaymentStatusRow struct {
	ctx     context.Context
	runtime *providerPaymentStatusRuntime
	args    []any
	allowed bool
}

func (r *providerPaymentStatusRuntime) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	row := providerPaymentStatusRow{ctx: ctx, runtime: r}
	if sql != subscription.CommercialProviderPaymentStatusSQL || len(args) != 3 {
		return row
	}
	session, ok1 := args[0].(string)
	digest, ok2 := args[1].([]byte)
	payment, ok3 := args[2].(string)
	if !ok1 || !ok2 || !ok3 || len(session) == 0 || len(session) > 128 || len(digest) != 32 || !subscription.ValidProviderPaymentStatusID(payment) {
		return row
	}
	row.allowed = true
	row.args = []any{session, append([]byte(nil), digest...), payment}
	return row
}

func (r providerPaymentStatusRow) Scan(dest ...any) error {
	if !r.allowed || r.runtime == nil {
		return subscription.ErrCommercialPaymentStatusCapability
	}
	return r.runtime.read(r.ctx, false, r.args, dest...)
}

func (r *providerPaymentStatusRuntime) check(ctx context.Context) error {
	if r == nil {
		return nil
	}
	// No real user session, credential or private data is read at readiness.
	return r.read(ctx, true, []any{nil, nil, nil})
}

func (r *providerPaymentStatusRuntime) read(parent context.Context, probe bool, args []any, dest ...any) error {
	ctx, cancel := context.WithTimeout(parent, 2*time.Second)
	defer cancel()
	tx, e := r.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if e != nil {
		return subscription.ErrCommercialPaymentStatusCapability
	}
	defer func() {
		cleanup, stop := context.WithTimeout(context.WithoutCancel(ctx), 500*time.Millisecond)
		defer stop()
		_ = tx.Rollback(cleanup)
	}()
	if e = verifyProviderPaymentStatusConnection(ctx, tx, r.identity); e != nil {
		return e
	}
	if probe {
		var raw []byte
		if e = tx.QueryRow(ctx, subscription.CommercialProviderPaymentStatusSQL, args...).Scan(&raw); e != nil {
			return subscription.ErrCommercialPaymentStatusCapability
		}
		var marker map[string]bool
		if json.Unmarshal(raw, &marker) != nil || len(marker) != 1 || !marker["ready"] {
			return subscription.ErrCommercialPaymentStatusCapability
		}
	} else if e = tx.QueryRow(ctx, subscription.CommercialProviderPaymentStatusSQL, args...).Scan(dest...); e != nil {
		if errors.Is(e, pgx.ErrNoRows) {
			return pgx.ErrNoRows
		}
		return subscription.ErrCommercialPaymentStatusCapability
	}
	if e = tx.Commit(ctx); e != nil {
		return subscription.ErrCommercialPaymentStatusCapability
	}
	return nil
}

func verifyProviderPaymentStatusConnection(ctx context.Context, q subscription.CommercialProjectionQuerier, want catalogueDatabaseIdentity) error {
	got, e := getCatalogueDatabaseIdentity(ctx, q)
	if e != nil || got != want {
		return subscription.ErrCommercialPaymentStatusCapability
	}
	return subscription.VerifyCommercialPaymentStatusReader(ctx, q, want.schema)
}

func providerPaymentStatusConfig(ctx context.Context, core *pgxpool.Pool) (*providerPaymentStatusRuntime, error) {
	if os.Getenv("COMMERCIAL_PROVIDER_PAYMENT_STATUS_DATABASE_URL") != "" {
		return nil, errors.New("commercial provider payment status requires a private URL file")
	}
	path := os.Getenv("COMMERCIAL_PROVIDER_PAYMENT_STATUS_DATABASE_URL_FILE")
	if path == "" {
		return nil, nil
	}
	raw, e := adminPrivateValue(path, 4096)
	if e != nil || len(raw) > 4096 || strings.TrimSpace(string(raw)) == "" {
		return nil, errors.New("invalid commercial provider payment status URL file")
	}
	if core == nil {
		return nil, subscription.ErrCommercialPaymentStatusCapability
	}
	startup, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	want, e := getCatalogueDatabaseIdentity(startup, core)
	if e != nil || want.schema == "" {
		return nil, subscription.ErrCommercialPaymentStatusCapability
	}
	cfg, e := databaseConfig(strings.TrimSpace(string(raw)), true)
	if e != nil {
		return nil, errors.New("invalid dedicated commercial provider payment status database configuration")
	}
	c := core.Config().ConnConfig
	if cfg.ConnConfig.Host != c.Host || cfg.ConnConfig.Port != c.Port || cfg.ConnConfig.Database != c.Database || cfg.ConnConfig.User == c.User {
		return nil, subscription.ErrCommercialPaymentStatusCapability
	}
	for _, f := range cfg.ConnConfig.Fallbacks {
		if f.Host != cfg.ConnConfig.Host || f.Port != cfg.ConnConfig.Port {
			return nil, subscription.ErrCommercialPaymentStatusCapability
		}
	}
	canonical := pgx.Identifier{want.schema}.Sanitize()
	sp := cfg.ConnConfig.RuntimeParams["search_path"]
	if sp != "" && sp != want.schema && sp != canonical {
		return nil, subscription.ErrCommercialPaymentStatusCapability
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = canonical
	cfg.MaxConns, cfg.MinConns = 2, 0
	cfg.ConnConfig.RuntimeParams["default_transaction_read_only"] = "on"
	cfg.ConnConfig.RuntimeParams["statement_timeout"] = "1500"
	cfg.ConnConfig.RuntimeParams["idle_in_transaction_session_timeout"] = "2000"
	cfg.AfterConnect = func(ctx context.Context, c *pgx.Conn) error {
		return verifyProviderPaymentStatusConnection(ctx, c, want)
	}
	pool, e := pgxpool.NewWithConfig(startup, cfg)
	if e != nil {
		return nil, subscription.ErrCommercialPaymentStatusCapability
	}
	r := &providerPaymentStatusRuntime{pool: pool, identity: want}
	if e = r.check(startup); e != nil {
		pool.Close()
		return nil, subscription.ErrCommercialPaymentStatusCapability
	}
	return r, nil
}
