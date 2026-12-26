package main

import (
	"context"
	"errors"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/subscription"
)

type catalogueDatabaseIdentity struct {
	database, schema, address string
	port                      int
}

func getCatalogueDatabaseIdentity(ctx context.Context, q subscription.CommercialProjectionQuerier) (out catalogueDatabaseIdentity, e error) {
	e = q.QueryRow(ctx, `SELECT current_database(),current_schema(),COALESCE(inet_server_addr()::text,''),COALESCE(inet_server_port(),0)`).Scan(&out.database, &out.schema, &out.address, &out.port)
	return
}

type publicCatalogueRuntime struct {
	pool     *pgxpool.Pool
	identity catalogueDatabaseIdentity
	floor    subscription.Rial
}

func (public *publicCatalogueRuntime) check(ctx context.Context) error {
	if public == nil {
		return nil
	}
	if _, _, e := subscription.ReadCommercialPublicProjection(ctx, public, public.floor); e != nil {
		return subscription.ErrCommercialPublicCapability
	}
	return nil
}

// The serving adapter accepts exactly the fixed projection query. Verify role,
// RLS policies and function body on the same bounded read-only transaction as
// the projection, so permission/policy drift does not substitute a base price.
type catalogueRuntimeRow struct {
	ctx     context.Context
	runtime *publicCatalogueRuntime
	allowed bool
}

func (public *publicCatalogueRuntime) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	return catalogueRuntimeRow{ctx: ctx, runtime: public, allowed: sql == subscription.CommercialPublicProjectionSQL && len(args) == 0}
}
func (r catalogueRuntimeRow) Scan(dest ...any) error {
	if !r.allowed || r.runtime == nil {
		return subscription.ErrCommercialPublicCapability
	}
	ctx, cancel := context.WithTimeout(r.ctx, 2*time.Second)
	defer cancel()
	tx, e := r.runtime.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if e != nil {
		return subscription.ErrCommercialPublicCapability
	}
	defer func() {
		cleanup, stop := context.WithTimeout(context.WithoutCancel(ctx), 500*time.Millisecond)
		defer stop()
		_ = tx.Rollback(cleanup)
	}()
	if e = verifyCatalogueConnection(ctx, tx, r.runtime.identity); e != nil {
		return e
	}
	if e = tx.QueryRow(ctx, subscription.CommercialPublicProjectionSQL).Scan(dest...); e != nil {
		return subscription.ErrCommercialPublicCapability
	}
	if e = tx.Commit(ctx); e != nil {
		return subscription.ErrCommercialPublicCapability
	}
	return nil
}
func verifyCatalogueConnection(ctx context.Context, q subscription.CommercialProjectionQuerier, want catalogueDatabaseIdentity) error {
	got, e := getCatalogueDatabaseIdentity(ctx, q)
	if e != nil || got != want {
		return subscription.ErrCommercialPublicCapability
	}
	return subscription.VerifyCommercialPublicReader(ctx, q, want.schema)
}

// Only the named separate private file is accepted. An absent configuration
// preserves the existing runtime; an explicitly invalid one never falls back
// to the core DB or legacy prices. This serves HTTP, not worker/operator roles.
func publicCatalogueConfig(ctx context.Context, core *pgxpool.Pool, floor subscription.Rial) (*publicCatalogueRuntime, error) {
	if os.Getenv("COMMERCIAL_PUBLIC_CATALOGUE_DATABASE_URL") != "" {
		return nil, errors.New("commercial public catalogue requires a private URL file")
	}
	path := os.Getenv("COMMERCIAL_PUBLIC_CATALOGUE_DATABASE_URL_FILE")
	if path == "" {
		return nil, nil
	}
	raw, e := adminPrivateValue(path, 4096)
	if e != nil || len(raw) > 4096 || strings.TrimSpace(string(raw)) == "" {
		return nil, errors.New("invalid commercial public catalogue URL file")
	}
	if core == nil {
		return nil, subscription.ErrCommercialPublicCapability
	}
	startup, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	want, e := getCatalogueDatabaseIdentity(startup, core)
	if e != nil || want.schema == "" {
		return nil, subscription.ErrCommercialPublicCapability
	}
	cfg, e := databaseConfig(strings.TrimSpace(string(raw)), true)
	if e != nil {
		return nil, errors.New("invalid dedicated commercial public catalogue database configuration")
	}
	coreConfig := core.Config().ConnConfig
	if cfg.ConnConfig.Host != coreConfig.Host || cfg.ConnConfig.Port != coreConfig.Port || cfg.ConnConfig.Database != coreConfig.Database || cfg.ConnConfig.User == coreConfig.User {
		return nil, subscription.ErrCommercialPublicCapability
	}
	for _, fallback := range cfg.ConnConfig.Fallbacks {
		if fallback.Host != cfg.ConnConfig.Host || fallback.Port != cfg.ConnConfig.Port {
			return nil, subscription.ErrCommercialPublicCapability
		}
	}
	pathSetting := cfg.ConnConfig.RuntimeParams["search_path"]
	canonical := pgx.Identifier{want.schema}.Sanitize()
	if pathSetting != "" && pathSetting != want.schema && pathSetting != canonical {
		return nil, subscription.ErrCommercialPublicCapability
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = canonical
	cfg.MaxConns = 2
	cfg.MinConns = 0
	cfg.ConnConfig.RuntimeParams["default_transaction_read_only"] = "on"
	cfg.ConnConfig.RuntimeParams["statement_timeout"] = "1500"
	cfg.ConnConfig.RuntimeParams["idle_in_transaction_session_timeout"] = "2000"
	cfg.AfterConnect = func(ctx context.Context, c *pgx.Conn) error { return verifyCatalogueConnection(ctx, c, want) }
	pool, e := pgxpool.NewWithConfig(startup, cfg)
	if e != nil {
		return nil, subscription.ErrCommercialPublicCapability
	}
	runtime := &publicCatalogueRuntime{pool: pool, identity: want, floor: floor}
	if e = runtime.check(startup); e != nil {
		pool.Close()
		return nil, subscription.ErrCommercialPublicCapability
	}
	return runtime, nil
}
