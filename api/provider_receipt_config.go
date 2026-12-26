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

type providerReceiptRuntime struct {
	pool     *pgxpool.Pool
	identity catalogueDatabaseIdentity
}

type providerReceiptRow struct {
	ctx     context.Context
	runtime *providerReceiptRuntime
	args    []any
	allowed bool
}

func (r *providerReceiptRuntime) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	row := providerReceiptRow{ctx: ctx, runtime: r}
	if sql != subscription.CommercialProviderReceiptSQL || len(args) != 7 {
		return row
	}
	session, ok1 := args[0].(string)
	digest, ok2 := args[1].([]byte)
	key, ok3 := args[2].(string)
	hash, ok4 := args[3].([]byte)
	offer, ok5 := args[4].(string)
	variant, ok6 := args[5].(string)
	expected, ok7 := args[6].(int64)
	if !ok1 || !ok2 || !ok3 || !ok4 || !ok5 || !ok6 || !ok7 || len(session) == 0 || len(session) > 128 || len(digest) != 32 || len(hash) != 32 || !subscription.ValidProviderReceiptKey(key) || !subscription.ValidCommercialProviderOfferID(offer) || len(variant) > 128 || expected < 0 || expected > int64(subscription.MaxCommercialPriceRial) {
		return row
	}
	row.allowed = true
	row.args = []any{session, append([]byte(nil), digest...), key, append([]byte(nil), hash...), offer, variant, expected}
	return row
}

func (r providerReceiptRow) Scan(dest ...any) error {
	if !r.allowed || r.runtime == nil {
		return subscription.ErrCommercialReceiptCapability
	}
	return r.runtime.read(r.ctx, false, r.args, dest...)
}

func (r *providerReceiptRuntime) check(ctx context.Context) error {
	if r == nil {
		return nil
	}
	// No real user session, credential or private data is read at readiness.
	return r.read(ctx, true, []any{nil, nil, nil, nil, nil, nil, nil})
}

func (r *providerReceiptRuntime) read(parent context.Context, probe bool, args []any, dest ...any) error {
	ctx, cancel := context.WithTimeout(parent, 2*time.Second)
	defer cancel()
	tx, e := r.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if e != nil {
		return subscription.ErrCommercialReceiptCapability
	}
	defer func() {
		cleanup, stop := context.WithTimeout(context.WithoutCancel(ctx), 500*time.Millisecond)
		defer stop()
		_ = tx.Rollback(cleanup)
	}()
	if e = verifyProviderReceiptConnection(ctx, tx, r.identity); e != nil {
		return e
	}
	if probe {
		var raw []byte
		if e = tx.QueryRow(ctx, subscription.CommercialProviderReceiptSQL, args...).Scan(&raw); e != nil {
			return subscription.ErrCommercialReceiptCapability
		}
		var marker map[string]bool
		if json.Unmarshal(raw, &marker) != nil || len(marker) != 1 || !marker["ready"] {
			return subscription.ErrCommercialReceiptCapability
		}
	} else if e = tx.QueryRow(ctx, subscription.CommercialProviderReceiptSQL, args...).Scan(dest...); e != nil {
		return subscription.ErrCommercialReceiptCapability
	}
	if e = tx.Commit(ctx); e != nil {
		return subscription.ErrCommercialReceiptCapability
	}
	return nil
}

func verifyProviderReceiptConnection(ctx context.Context, q subscription.CommercialProjectionQuerier, want catalogueDatabaseIdentity) error {
	got, e := getCatalogueDatabaseIdentity(ctx, q)
	if e != nil || got != want {
		return subscription.ErrCommercialReceiptCapability
	}
	return subscription.VerifyCommercialReceiptReader(ctx, q, want.schema)
}

func providerReceiptConfig(ctx context.Context, core *pgxpool.Pool) (*providerReceiptRuntime, error) {
	if os.Getenv("COMMERCIAL_PROVIDER_RECEIPT_DATABASE_URL") != "" {
		return nil, errors.New("commercial provider receipt requires a private URL file")
	}
	path := os.Getenv("COMMERCIAL_PROVIDER_RECEIPT_DATABASE_URL_FILE")
	if path == "" {
		return nil, nil
	}
	raw, e := adminPrivateValue(path, 4096)
	if e != nil || len(raw) > 4096 || strings.TrimSpace(string(raw)) == "" {
		return nil, errors.New("invalid commercial provider receipt URL file")
	}
	if core == nil {
		return nil, subscription.ErrCommercialReceiptCapability
	}
	startup, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	want, e := getCatalogueDatabaseIdentity(startup, core)
	if e != nil || want.schema == "" {
		return nil, subscription.ErrCommercialReceiptCapability
	}
	cfg, e := databaseConfig(strings.TrimSpace(string(raw)), true)
	if e != nil {
		return nil, errors.New("invalid dedicated commercial provider receipt database configuration")
	}
	c := core.Config().ConnConfig
	if cfg.ConnConfig.Host != c.Host || cfg.ConnConfig.Port != c.Port || cfg.ConnConfig.Database != c.Database || cfg.ConnConfig.User == c.User {
		return nil, subscription.ErrCommercialReceiptCapability
	}
	for _, f := range cfg.ConnConfig.Fallbacks {
		if f.Host != cfg.ConnConfig.Host || f.Port != cfg.ConnConfig.Port {
			return nil, subscription.ErrCommercialReceiptCapability
		}
	}
	canonical := pgx.Identifier{want.schema}.Sanitize()
	sp := cfg.ConnConfig.RuntimeParams["search_path"]
	if sp != "" && sp != want.schema && sp != canonical {
		return nil, subscription.ErrCommercialReceiptCapability
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = canonical
	cfg.MaxConns, cfg.MinConns = 2, 0
	cfg.ConnConfig.RuntimeParams["default_transaction_read_only"] = "on"
	cfg.ConnConfig.RuntimeParams["statement_timeout"] = "1500"
	cfg.ConnConfig.RuntimeParams["idle_in_transaction_session_timeout"] = "2000"
	cfg.AfterConnect = func(ctx context.Context, c *pgx.Conn) error { return verifyProviderReceiptConnection(ctx, c, want) }
	pool, e := pgxpool.NewWithConfig(startup, cfg)
	if e != nil {
		return nil, subscription.ErrCommercialReceiptCapability
	}
	r := &providerReceiptRuntime{pool: pool, identity: want}
	if e = r.check(startup); e != nil {
		pool.Close()
		return nil, subscription.ErrCommercialReceiptCapability
	}
	return r, nil
}
