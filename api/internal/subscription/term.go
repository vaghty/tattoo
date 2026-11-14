package subscription

import "time"

// Term is an externally resolved access interval. AnchorAt retains the original
// activation day/time for a Persian-month resolver; clamping a short month must
// not replace that original anchor. Intervals are start-inclusive/end-exclusive.
type Term struct {
	StartsAt time.Time `json:"starts_at"`
	EndsAt   time.Time `json:"ends_at"`
	AnchorAt time.Time `json:"anchor_at"`
}

func (t Term) Valid() bool {
	return !t.StartsAt.IsZero() && !t.EndsAt.IsZero() && !t.AnchorAt.IsZero() && t.EndsAt.After(t.StartsAt) && !t.AnchorAt.After(t.StartsAt)
}

func (t Term) ActiveAt(now time.Time) bool {
	return !now.IsZero() && t.Valid() && !now.Before(t.StartsAt) && now.Before(t.EndsAt)
}

// TermResolver is implemented by the policy-gated PersianTermResolver. It uses
// proposed Asia/Tehran Persian calendar months, clamps absent month-end days,
// preserves the original activation anchor on early renewal, and starts an
// expired renewal at the authoritative verified processing instant.
// Gregorian AddDate, fixed day counts and client-computed expiry are unsuitable.
// Calling a resolver requires PolicyGates.MonthActivation; a paid receipt alone
// does not establish an access interval. There is no automatic renewal/debit.
// Bonus months are separate integer duration, admitted only after campaign and
// reversal approval; a pending bonus must never be represented as money.
type TermResolver interface {
	Resolve(verifiedPaymentAt time.Time, paidMonths, bonusMonths int, current *Term) (Term, error)
}
