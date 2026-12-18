package shop

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"strconv"
	"time"

	"vaghty.com/barbers/internal/offers"
)

type offerPrice struct {
	offers.Pricing
	Facts offers.Facts
}

func (s Store) offerQuote(ctx context.Context, tx offers.Query, w Workspace, in QuoteInput, now time.Time, client string, customer int64) (BookingQuote, offerPrice, error) {
	if s.SchedulingOnly && in.Prepayment != "" {
		return BookingQuote{}, offerPrice{}, ErrQuote
	}
	base := in
	base.Prepayment = ""
	q, e := s.makeQuote(w, base, now)
	if e != nil {
		return q, offerPrice{}, e
	}
	if s.SchedulingOnly && q.Total == "" {
		if in.OfferID != "" {
			return q, offerPrice{}, ErrInvalid
		}
		if customer > 0 {
			q.CustomerKey = s.Identity.SignBookingQuote([]byte(fmt.Sprintf("offers.customer:%d", customer)))
		}
		return q, offerPrice{}, nil
	}
	if q.ApprovalRequired {
		if in.OfferID != "" || in.Prepayment != "" {
			return q, offerPrice{}, ErrApprovalPromotion
		}
		return q, offerPrice{}, nil
	}
	lines := make([]offers.Line, 0, len(q.Services))
	for _, svc := range q.Services {
		n, e := strconv.ParseInt(svc.Price, 10, 64)
		if e != nil {
			return q, offerPrice{}, ErrInvalid
		}
		lines = append(lines, offers.Line{ID: svc.ID, Price: n, DepositPercent: svc.Deposit})
	}
	var employee string
	if e = tx.QueryRow(ctx, `SELECT id FROM practitioners WHERE business_id=$1`, w.ID).Scan(&employee); e != nil && !errors.Is(e, pgx.ErrNoRows) {
		return q, offerPrice{}, e
	}
	p, f, e := (offers.Store{DB: s.DB, Identity: s.Identity}).Evaluate(ctx, tx, offers.Selection{BusinessID: w.ID, EmployeeID: employee, Now: now, Start: q.StartsAt, End: q.EndsAt, Lines: lines, SelectedOffer: in.OfferID, Online: customer > 0}, client, customer, "")
	if e != nil {
		return q, offerPrice{}, e
	}
	total, _ := offers.Amount(p.Total)
	deposit, _ := offers.Amount(p.Deposit)
	prepay := deposit
	if in.Prepayment != "" {
		prepay, e = strconv.ParseInt(in.Prepayment, 10, 64)
		if e != nil || prepay < deposit || prepay > total || prepay%10 != 0 {
			return q, offerPrice{}, ErrInvalid
		}
	}
	q.Original, q.Discount, q.Total, q.Deposit, q.Prepayment, q.DueNow, q.Remaining = p.Original, p.Discount, p.Total, p.Deposit, strconv.FormatInt(prepay, 10), strconv.FormatInt(prepay, 10), strconv.FormatInt(total-prepay, 10)
	q.AppliedOffer, q.EligibleOffers, q.PriceLines = p.Applied, p.Eligible, p.Lines
	if customer > 0 {
		q.CustomerKey = s.Identity.SignBookingQuote([]byte(fmt.Sprintf("offers.customer:%d", customer)))
	}
	if p.Applied != nil && p.Applied.Definition.Schedule.ExpiresAt != nil && p.Applied.Definition.Schedule.ExpiresAt.Before(q.ExpiresAt) {
		q.ExpiresAt = *p.Applied.Definition.Schedule.ExpiresAt
	}
	return q, offerPrice{p, f}, nil
}
func sameOffer(a, b *offers.Snapshot) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)
	return string(x) == string(y)
}
