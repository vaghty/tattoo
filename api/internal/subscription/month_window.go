package subscription

import "time"

// PersianMonthWindow returns the subscription month containing now. The
// window is start-inclusive and end-exclusive, measured from the original
// Asia/Tehran activation day/time (including clamped short months).
func PersianMonthWindow(anchor, now time.Time) (time.Time, time.Time, error) {
	if anchor.IsZero() || now.Before(anchor) {
		return time.Time{}, time.Time{}, ErrTerm
	}
	zone, err := time.LoadLocation("Asia/Tehran")
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	anchor = anchor.In(zone)
	current, err := gregorianToPersian(now.In(zone))
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	start, err := anchoredMonthEnd(anchor, current.year, current.month, zone)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	index := current.year*12 + current.month - 1
	if now.Before(start) {
		index--
		start, err = anchoredMonthEnd(anchor, index/12, index%12+1, zone)
		if err != nil {
			return time.Time{}, time.Time{}, err
		}
	}
	// The first window starts at the exact recorded activation instant.
	if start.Before(anchor) {
		start = anchor
	}
	index++
	end, err := anchoredMonthEnd(anchor, index/12, index%12+1, zone)
	return start.UTC(), end.UTC(), err
}
