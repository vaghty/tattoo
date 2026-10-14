package main

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5/pgxpool"
	"os"
	"time"
	"vaghty.com/barbers/internal/money"
	"vaghty.com/barbers/migrations"
)

func moneyOperator(ctx context.Context, db *pgxpool.Pool, args []string) error {
	if e := migrations.Check(ctx, db); e != nil {
		return e
	}
	if len(args) == 1 && args[0] == "report" {
		return (&money.Store{DB: db}).Report(ctx, os.Stdout)
	}
	if len(args) == 3 && args[0] == "credentials-reset" {
		a, e := authConfig(db)
		if e != nil {
			return e
		}
		return a.Money.ResetCredentials(ctx, os.Getenv("VANDAR_BUSINESS"), os.Getenv("VANDAR_ACCESS_TOKEN"), os.Getenv("VANDAR_REFRESH_TOKEN"), args[1], args[2])
	}
	if len(args) == 5 && args[0] == "reconcile" {
		a, e := authConfig(db)
		if e != nil {
			return e
		}
		c, cancel := context.WithTimeout(ctx, 45*time.Second)
		defer cancel()
		return a.Money.Reconcile(c, args[1], args[2], args[3], args[4])
	}
	return errors.New("usage: money report | money reconcile payment|outgoing|kyc ID OPERATOR REASON")
}
