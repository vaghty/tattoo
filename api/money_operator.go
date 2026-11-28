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
	if len(args) == 1 && args[0] == "maintain" {
		return financeMaintenance(ctx, db)
	}
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	if e := money.ValidateWorkerPool(db); e != nil {
		return e
	}
	if e := migrations.Check(ctx, db); e != nil {
		return e
	}
	if len(args) == 1 && (args[0] == "statement-import" || args[0] == "statement-refresh") {
		a, e := authConfig(db)
		if e != nil {
			return e
		}
		v, ok := a.Money.Gateway.(money.Vandar)
		if !ok {
			return money.ErrUnavailable
		}
		return a.Money.ImportStatement(ctx, v, args[0] == "statement-refresh")
	}
	if len(args) == 4 && args[0] == "attach-token" {
		a, e := authConfig(db)
		if e != nil {
			return e
		}
		// Token comes from an environment variable, never shell history/arguments.
		return a.Money.AttachToken(ctx, args[1], os.Getenv("FINANCE_RECOVERED_TOKEN"), args[2], args[3])
	}
	if len(args) == 1 && args[0] == "preflight" {
		a, e := authConfig(db)
		if e != nil {
			return e
		}
		if a.Money.Gateway == nil {
			return money.ErrUnavailable
		}
		// Read/decrypt all protected finance records without contacting the vendor.
		for _, query := range []string{`SELECT protected_data FROM money_kyc`, `SELECT protected_data FROM money_credentials`, `SELECT protected_destination FROM money_outgoing WHERE protected_destination IS NOT NULL`} {
			if e = a.Money.CheckEncryption(ctx, query); e != nil {
				return e
			}
		}
		return json.NewEncoder(os.Stdout).Encode(map[string]any{"configuration": "valid", "encryption": "readable", "provider": os.Getenv("PAYMENT_PROVIDER"), "payments": a.Money.PaymentsEnabled, "refunds": a.Money.RefundsEnabled, "payouts": a.Money.PayoutsEnabled, "kyc": a.Money.KYCEnabled, "vendor_acceptance": "not_checked"})
	}
	if len(args) == 3 && args[0] == "simulator-control" {
		a, e := authConfig(db)
		if e != nil {
			return e
		}
		v, ok := a.Money.Gateway.(money.Simulator)
		if !ok {
			return money.ErrUnavailable
		}
		return v.Control(ctx, args[1], args[2])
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
	return errors.New("usage: money preflight | statement-import | statement-refresh | maintain | simulator-control ID STATE | attach-token ID OPERATOR REASON | report | submission-status | submission-freeze|submission-resume EXPECTED_VERSION REQUEST_ID OPERATOR_LABEL REASON | reconcile payment|outgoing|kyc ID OPERATOR REASON | credentials-reset OPERATOR REASON")
}
