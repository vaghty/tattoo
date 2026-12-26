package subscription

import (
	"errors"
	"time"
)

var (
	ErrTerm          = errors.New("subscription.invalid_term")
	ErrCalendarRange = errors.New("subscription.calendar_range")
)

// The upstream algorithm and ICU agree in the operational horizon selected
// here. Reject distant unsupported dates instead of guessing official future
// Persian leap years. These inclusive bounds cover March 1800 to March 2255.
const MinPersianTermYear = 1179
const MaxPersianTermYear = 1633
const MaxMonthsPerPurchase = 24

// PersianTermResolver performs deterministic arithmetic only. Its proposed
// month/activation and historical DST behavior still requires policy approval;
// no invocation writes an entitlement, initiates payment, or renews a purchase.
type PersianTermResolver struct{}

var _ TermResolver = PersianTermResolver{}

// ResolveApprovedTerm exposes the policy boundary for integrating activation.
// The caller must pass the authoritative verified processing instant, admit
// bonus eligibility separately, and persist each capture/grant exactly once.
func ResolveApprovedTerm(policy PolicyGates, verifiedAt time.Time, paidMonths, bonusMonths int, current *Term) (Term, error) {
	if !policy.MonthActivation || !policy.Refund || (bonusMonths > 0 && !policy.Campaign) {
		return Term{}, ErrPolicyPending
	}
	return (PersianTermResolver{}).Resolve(verifiedAt, paidMonths, bonusMonths, current)
}

// Resolve adds paid plus admitted bonus Persian months. Early renewal extends
// the existing end while retaining its original activation day/time anchor.
// An expired term starts afresh at the verified processing instant, including
// the exact prior expiry boundary. It never uses a vendor-supplied backdate.
func (PersianTermResolver) Resolve(verifiedAt time.Time, paidMonths, bonusMonths int, current *Term) (Term, error) {
	if bonusMonths != 0 && bonusMonths != paidMonths {
		return Term{}, ErrTerm
	}
	if _, err := FindOffer(Basic, paidMonths); err != nil {
		return Term{}, ErrTerm
	}
	return resolvePersianTerm(verifiedAt, paidMonths+bonusMonths, current)
}

// ResolveProTerm applies the same Jalali arithmetic without admitting retired
// Basic offers or silently converting a complimentary grant into paid tenure.
func ResolveProTerm(policy PolicyGates, verifiedAt time.Time, months int, current *Term) (Term, error) {
	if !policy.MonthActivation || !policy.Refund {
		return Term{}, ErrPolicyPending
	}
	if !allowedProMonths(months) {
		return Term{}, ErrTerm
	}
	return resolvePersianTerm(verifiedAt, months, current)
}

func resolvePersianTerm(verifiedAt time.Time, months int, current *Term) (Term, error) {
	if verifiedAt.IsZero() {
		return Term{}, ErrTerm
	}
	if months < 1 || months > MaxMonthsPerPurchase {
		return Term{}, ErrTerm
	}
	zone, err := time.LoadLocation("Asia/Tehran")
	if err != nil {
		return Term{}, err
	}
	if _, err := gregorianToPersian(verifiedAt.In(zone)); err != nil {
		return Term{}, err
	}
	start, anchor, from := verifiedAt.UTC(), verifiedAt.UTC(), verifiedAt.In(zone)
	if current != nil {
		if !current.Valid() {
			return Term{}, ErrTerm
		}
		if verifiedAt.Before(current.AnchorAt) || verifiedAt.Before(current.StartsAt) {
			return Term{}, ErrTerm
		}
		if verifiedAt.Before(current.EndsAt) {
			start, anchor, from = current.StartsAt.UTC(), current.AnchorAt.UTC(), current.EndsAt.In(zone)
			// Reject corrupted/noncalendar prior terms rather than silently moving
			// their boundary. Short-month and DST normalization are reproducible.
			endDate, err := gregorianToPersian(from)
			if err != nil {
				return Term{}, err
			}
			original, err := gregorianToPersian(anchor.In(zone))
			if err != nil {
				return Term{}, err
			}
			if endDate.year*12+endDate.month <= original.year*12+original.month {
				return Term{}, ErrTerm
			}
			expected, err := anchoredMonthEnd(anchor.In(zone), endDate.year, endDate.month, zone)
			if err != nil {
				return Term{}, err
			}
			if !expected.Equal(current.EndsAt) {
				return Term{}, ErrTerm
			}
		}
	}
	base, err := gregorianToPersian(from)
	if err != nil {
		return Term{}, err
	}
	index := base.year*12 + base.month - 1 + months
	targetYear, targetMonth := index/12, index%12+1
	end, err := anchoredMonthEnd(anchor.In(zone), targetYear, targetMonth, zone)
	if err != nil {
		return Term{}, err
	}
	result := Term{StartsAt: start, EndsAt: end.UTC(), AnchorAt: anchor}
	if !result.Valid() || !result.EndsAt.After(from) {
		return Term{}, ErrTerm
	}
	return result, nil
}

func anchoredMonthEnd(anchor time.Time, year, month int, zone *time.Location) (time.Time, error) {
	original, err := gregorianToPersian(anchor)
	if err != nil {
		return time.Time{}, err
	}
	last, err := persianMonthDays(year, month)
	if err != nil {
		return time.Time{}, err
	}
	day := original.day
	if day > last {
		day = last
	}
	civil, err := persianToGregorian(persianDate{year, month, day})
	if err != nil {
		return time.Time{}, err
	}
	hour, minute, second := anchor.Clock()
	return resolveTehranWall(civil.Year(), civil.Month(), civil.Day(), hour, minute, second, anchor.Nanosecond(), zone)
}

// resolveTehranWall implements compatible disambiguation explicitly rather than
// relying on time.Date's unspecified choice around transitions. Repeated wall
// times select the earliest instant. Missing times move forward by the gap,
// preserving minutes/seconds/nanoseconds and the original unshifted anchor.
func resolveTehranWall(year int, month time.Month, day, hour, minute, second, nano int, zone *time.Location) (time.Time, error) {
	wall := time.Date(year, month, day, hour, minute, second, nano, time.UTC)
	offsets := map[int]bool{}
	limit := wall.Add(48 * time.Hour)
	for probe := wall.Add(-48 * time.Hour); !probe.After(limit); {
		local := probe.In(zone)
		_, offset := local.Zone()
		offsets[offset] = true
		_, next := local.ZoneBounds()
		if next.IsZero() || next.After(limit) {
			break
		}
		if !next.After(probe) {
			return time.Time{}, ErrTerm
		}
		probe = next
	}
	var exact, after time.Time
	var forward time.Duration
	for offset := range offsets {
		candidate := wall.Add(-time.Duration(offset) * time.Second)
		local := candidate.In(zone)
		civil := time.Date(local.Year(), local.Month(), local.Day(), local.Hour(), local.Minute(), local.Second(), local.Nanosecond(), time.UTC)
		if civil.Equal(wall) {
			if exact.IsZero() || candidate.Before(exact) {
				exact = candidate
			}
		} else if delta := civil.Sub(wall); delta > 0 && delta <= 24*time.Hour && (after.IsZero() || delta < forward || (delta == forward && candidate.Before(after))) {
			after, forward = candidate, delta
		}
	}
	if !exact.IsZero() {
		return exact, nil
	}
	if !after.IsZero() {
		return after, nil
	}
	return time.Time{}, ErrTerm
}

// ResolveCommercialProTerm is used only after validation of dynamic immutable
// order evidence. Preserve the historical fixed-term validation separately.
func ResolveCommercialProTerm(policy PolicyGates, verifiedAt time.Time, months int, current *Term) (Term, error) {
	if !policy.MonthActivation || !policy.Refund {
		return Term{}, ErrPolicyPending
	}
	if months < 1 || months > MaxMonthsPerPurchase {
		return Term{}, ErrTerm
	}
	return resolvePersianTerm(verifiedAt, months, current)
}
