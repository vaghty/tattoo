package main

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/money"
	"vaghty.com/barbers/migrations"
)

func financeMaintenance(ctx context.Context, db *pgxpool.Pool) error {
	if db.Config().MaxConns < 3 {
		return errors.New("finance maintenance needs three database connections")
	}
	startup, cancelStartup := context.WithTimeout(ctx, 10*time.Second)
	defer cancelStartup()
	if err := migrations.Check(startup, db); err != nil {
		return err
	}
	leader, err := db.Acquire(startup)
	if err != nil {
		return err
	}
	defer func() {
		closeCtx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		// Closing the pinned session releases the maintenance lock.
		_ = leader.Conn().Close(closeCtx)
		leader.Release()
	}()
	var locked bool
	if err = leader.QueryRow(startup, "SELECT pg_try_advisory_lock(82417002)").Scan(&locked); err != nil {
		return err
	}
	if !locked {
		return errors.New("finance maintenance already has an owner")
	}
	cancelStartup()
	auth, err := authConfig(db)
	if err != nil {
		return err
	}
	vendor, ok := auth.Money.Gateway.(money.Vandar)
	if !ok {
		return money.ErrUnavailable
	}
	for ctx.Err() == nil {
		cycle, cancel := context.WithTimeout(ctx, 45*time.Second)
		if err := leader.Conn().Ping(cycle); err != nil {
			cancel()
			return errors.New("finance maintenance lost its database session")
		}
		if err := auth.Money.ImportStatement(cycle, vendor, true); err != nil {
			slog.Warn("merchant statement refresh needs attention")
		}
		if err := auth.Money.Report(cycle, io.Discard); err != nil {
			slog.Warn("finance report needs operator review")
		}
		cancel()
		select {
		case <-ctx.Done():
		case <-time.After(15 * time.Minute):
		}
	}
	return nil
}
