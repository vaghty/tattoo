package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5/pgxpool"
	"os"
	"strconv"
	"time"
	"vaghty.com/barbers/internal/campaign"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/money"
	"vaghty.com/barbers/internal/sms"
	"vaghty.com/barbers/migrations"
)

func smsOperator(ctx context.Context, db *pgxpool.Pool, args []string) error {
	ctx, x := context.WithTimeout(ctx, 30*time.Second)
	defer x()
	if e := migrations.Check(ctx, db); e != nil {
		return e
	}
	c := &sms.Control{DB: db}
	if len(args) == 1 && args[0] == "protect-history" {
		key, e := base64.StdEncoding.DecodeString(os.Getenv("AUTH_KEY_B64"))
		if e != nil || len(key) != 32 {
			return sms.ErrUnavailable
		}
		ident, e := identity.New(db, key, sms.TestSender{})
		if e != nil {
			return e
		}
		return (&campaign.Store{Money: &money.Store{DB: db}, Identity: ident}).ProtectHistory(ctx)
	}
	if len(args) == 3 && args[0] == "redact" {
		return c.Redact(ctx, args[1], args[2])
	}
	if len(args) == 1 && args[0] == "report" {
		return c.Report(ctx, os.Stdout)
	}
	if len(args) == 5 && (args[0] == "freeze" || args[0] == "resume") {
		v, e := strconv.ParseInt(args[1], 10, 64)
		if e != nil {
			return e
		}
		return c.Change(ctx, args[0], v, args[2], args[3], args[4], 0)
	}
	if len(args) == 6 && args[0] == "tariff" {
		v, e := strconv.ParseInt(args[1], 10, 64)
		if e != nil {
			return e
		}
		n, e := strconv.ParseInt(args[5], 10, 64)
		if e != nil {
			return e
		}
		return c.Change(ctx, "tariff", v, args[2], args[3], args[4], n)
	}
	if len(args) == 6 && args[0] == "funding" {
		cash, e := strconv.ParseInt(args[4], 10, 64)
		if e != nil {
			return e
		}
		credit, e := strconv.ParseInt(args[5], 10, 64)
		if e != nil {
			return e
		}
		return c.Funding(ctx, args[1], args[2], args[3], cash, credit)
	}
	if len(args) == 7 && args[0] == "cost-refund" {
		id, e := strconv.ParseInt(args[2], 10, 64)
		if e != nil {
			return e
		}
		n, e := strconv.ParseInt(args[3], 10, 64)
		if e != nil {
			return e
		}
		return c.Adjustment(ctx, args[1], id, n, args[4], args[5], args[6])
	}
	if len(args) == 1 && (args[0] == "preflight" || args[0] == "reconcile") {
		key := os.Getenv("KAVENEGAR_API_KEY")
		if key == "" {
			return sms.ErrUnavailable
		}
		t := sms.Transport{Key: key, Control: c, Purpose: "reconciliation", AccountAlias: env("KAVENEGAR_ACCOUNT_ALIAS", "primary")}
		if args[0] == "reconcile" {
			return c.Maintenance(ctx, t)
		}
		config, e := t.Configuration(ctx)
		if e != nil {
			return e
		}
		if config["debugmode"] != "disabled" {
			return errors.New("SMS debugmode must be disabled for live acceptance")
		}
		if config["resendfailed"] != "disabled" && config["resendfailed"] != "false" {
			return errors.New("SMS automatic resend must be disabled")
		}
		legacy := os.Getenv("KAVENEGAR_OTP_TEMPLATE")
		domain := os.Getenv("KAVENEGAR_OTP_DOMAIN_TEMPLATE")
		if e = sms.ValidateDomainTemplate(legacy, domain); e != nil {
			return e
		}
		if e = t.ApprovedTemplate(ctx, legacy); e != nil {
			return errors.New("configured OTP template approval could not be confirmed")
		}
		domainApproval := "disabled"
		if domain != "" {
			if e = t.ApprovedDomainOTPTemplate(ctx, domain); e != nil {
				return errors.New("configured domain-bound OTP template approval or exact footer could not be confirmed")
			}
			domainApproval = "approved"
		}
		value, e := t.Balance(ctx)
		if e != nil {
			return e
		}
		return json.NewEncoder(os.Stdout).Encode(map[string]any{"connection": "available", "account_alias": t.Account(), "balance_rial": strconv.FormatInt(value, 10), "delivery_acceptance": "pending_handset_and_sender_certification", "domain_template": domainApproval})
	}
	return errors.New("usage: sms protect-history | redact OPERATOR REASON | report|preflight|reconcile | freeze|resume VERSION REQUEST OPERATOR REASON | tariff VERSION REQUEST OPERATOR REASON RIAL_PER_SEGMENT | funding REF OPERATOR REASON CASH_RIAL CREDITED_RIAL | cost-refund ACCOUNT MESSAGE_ID RIAL REF OPERATOR REASON")
}
