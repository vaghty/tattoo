package main

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5/pgxpool"
	"os"
	"strconv"
	"time"
	"vaghty.com/barbers/internal/money"
	"vaghty.com/barbers/migrations"
)

func moneyOperator(ctx context.Context, db *pgxpool.Pool, args []string) error {
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	if e := money.ValidateWorkerPool(db); e != nil {
		return e
	}
	if e := migrations.Check(ctx, db); e != nil {
		return e
	}
	if len(args) == 1 && args[0] == "report" {
		return (&money.Store{DB: db}).Report(ctx, os.Stdout)
	}
	if len(args) == 1 && args[0] == "submission-status" {
		return (&money.Store{DB: db}).ReportSubmission(ctx, os.Stdout)
	}
	if len(args) == 5 && (args[0] == "submission-freeze" || args[0] == "submission-resume") {
		version, e := strconv.ParseInt(args[1], 10, 64)
		if e != nil {
			return money.ErrInvalid
		}
		// OPERATOR is an audit label. Host authorization remains the boundary;
		// this CLI does not authenticate or grant permission to its caller.
		change, e := (&money.Store{DB: db}).ChangeSubmissionFreeze(ctx, args[0] == "submission-freeze", version, args[2], args[3], args[4])
		if e != nil {
			return e
		}
		return json.NewEncoder(os.Stdout).Encode(change)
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
	return errors.New("usage: money report | submission-status | submission-freeze|submission-resume EXPECTED_VERSION REQUEST_ID OPERATOR_LABEL REASON | reconcile payment|outgoing|kyc ID OPERATOR REASON | credentials-reset OPERATOR REASON")
}
