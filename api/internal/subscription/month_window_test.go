package subscription

import (
	"testing"
	"time"
)

func TestPersianMonthWindowRespectsClampAndExactRollover(t *testing.T) {
	anchor := calendarTime(t, "2026-09-22T10:15:30.123456+03:30")    // 1405/06/31
	firstEnd := calendarTime(t, "2026-10-22T10:15:30.123456+03:30")  // 1405/07/30
	secondEnd := calendarTime(t, "2026-11-21T10:15:30.123456+03:30") // 1405/08/30
	for _, tc := range []struct {
		now, start, end time.Time
	}{
		{anchor, anchor, firstEnd},
		{firstEnd.Add(-time.Microsecond), anchor, firstEnd},
		{firstEnd, firstEnd, secondEnd},
		{calendarTime(t, "2027-03-20T10:15:30.123456+03:30"),
			calendarTime(t, "2027-03-20T10:15:30.123456+03:30"),  // 1405/12/29
			calendarTime(t, "2027-04-20T10:15:30.123456+03:30")}, // 1406/01/31
	} {
		start, end, err := PersianMonthWindow(anchor, tc.now)
		if err != nil || !start.Equal(tc.start) || !end.Equal(tc.end) {
			t.Fatalf("month at %v is [%v,%v): %v; want [%v,%v)", tc.now, start, end, err, tc.start, tc.end)
		}
	}
	leap := calendarTime(t, "2025-03-20T16:42:00+03:30") // Esfand 30 in a leap year
	now := calendarTime(t, "2026-03-20T16:42:00+03:30")  // Esfand 29 in a common year
	start, end, err := PersianMonthWindow(leap, now)
	if err != nil || !start.Equal(now) || !end.Equal(calendarTime(t, "2026-04-19T16:42:00+03:30")) {
		t.Fatalf("leap day clamp lost the original anchor: %v %v %v", start, end, err)
	}
	if _, _, err := PersianMonthWindow(anchor, anchor.Add(-time.Nanosecond)); err != ErrTerm {
		t.Fatalf("time before activation was allowed: %v", err)
	}
}
