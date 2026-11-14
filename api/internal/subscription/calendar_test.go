package subscription

import (
	"errors"
	"math"
	"testing"
	"time"
)

func calendarTime(t *testing.T, s string) time.Time {
	t.Helper()
	v, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func calendarZone(t *testing.T) *time.Location {
	t.Helper()
	zone, err := time.LoadLocation("Asia/Tehran")
	if err != nil {
		t.Fatal(err)
	}
	return zone
}

// The first three vectors are published upstream tests, not values generated
// by this Go implementation. Modern leap-day vectors and renewal boundaries
// were independently checked with installed ICU 74.2's Persian calendar.
// https://github.com/jalaali/jalaali-js/blob/v1.2.8/test.js
func TestPersianConversionsAgainstPublishedAndICUFixtures(t *testing.T) {
	for _, tc := range []struct {
		gregorian string
		persian   persianDate
	}{
		{"1981-08-17", persianDate{1360, 5, 26}},
		{"2013-01-10", persianDate{1391, 10, 21}},
		{"2014-08-04", persianDate{1393, 5, 13}},
		{"2016-03-20", persianDate{1395, 1, 1}},
		{"2017-03-20", persianDate{1395, 12, 30}},
		{"2021-03-20", persianDate{1399, 12, 30}},
		{"2021-03-21", persianDate{1400, 1, 1}},
		{"2024-03-20", persianDate{1403, 1, 1}},
		{"2025-03-20", persianDate{1403, 12, 30}},
		{"2025-03-21", persianDate{1404, 1, 1}},
		{"2026-03-20", persianDate{1404, 12, 29}},
		{"2026-03-21", persianDate{1405, 1, 1}},
		{"2026-09-22", persianDate{1405, 6, 31}},
		{"2026-10-22", persianDate{1405, 7, 30}},
	} {
		t.Run(tc.gregorian, func(t *testing.T) {
			civil, err := time.Parse("2006-01-02", tc.gregorian)
			if err != nil {
				t.Fatal(err)
			}
			got, err := gregorianToPersian(civil)
			if err != nil || got != tc.persian {
				t.Fatalf("Gregorian to Persian: %+v, %v; want %+v", got, err, tc.persian)
			}
			back, err := persianToGregorian(tc.persian)
			if err != nil || !back.Equal(civil) {
				t.Fatalf("Persian to Gregorian: %s, %v; want %s", back, err, civil)
			}
		})
	}
	for _, tc := range []struct{ year, want int }{{1393, 29}, {1394, 29}, {1395, 30}, {1399, 30}, {1400, 29}, {1403, 30}, {1404, 29}} {
		if got, err := persianMonthDays(tc.year, 12); err != nil || got != tc.want {
			t.Fatalf("Esfand %d: %d, %v; want %d", tc.year, got, err, tc.want)
		}
	}
	for _, invalid := range []persianDate{{1178, 12, 29}, {1634, 1, 1}, {1404, 12, 30}, {1405, 7, 31}, {1405, 13, 1}, {1405, 0, 1}, {1405, 1, 0}} {
		if _, err := persianToGregorian(invalid); !errors.Is(err, ErrCalendarRange) {
			t.Fatalf("accepted invalid calendar date: %+v, %v", invalid, err)
		}
	}
}

func TestEarlyRenewalPreservesOriginalDay31ThroughMonthEndClamps(t *testing.T) {
	start := calendarTime(t, "2026-09-22T10:15:30.123456789+03:30") // 1405/06/31
	var current *Term
	for i, want := range []string{
		"2026-10-22T10:15:30.123456789+03:30", // 1405/07/30
		"2026-11-21T10:15:30.123456789+03:30", // 1405/08/30
		"2026-12-21T10:15:30.123456789+03:30", // 1405/09/30
		"2027-01-20T10:15:30.123456789+03:30", // 1405/10/30
		"2027-02-19T10:15:30.123456789+03:30", // 1405/11/30
		"2027-03-20T10:15:30.123456789+03:30", // 1405/12/29
		"2027-04-20T10:15:30.123456789+03:30", // 1406/01/31, restored
	} {
		paidAt := start.Add(time.Duration(i) * 24 * time.Hour)
		got, err := (PersianTermResolver{}).Resolve(paidAt, 1, 0, current)
		if err != nil || !got.StartsAt.Equal(start) || !got.AnchorAt.Equal(start) || !got.EndsAt.Equal(calendarTime(t, want)) {
			t.Fatalf("renewal %d drifted original anchor: %+v, %v; want end %s", i, got, err, want)
		}
		current = &got
	}
}

func TestPaidPlusBonusMonthsAndEsfandLeapClamp(t *testing.T) {
	start := calendarTime(t, "2026-09-22T09:00:00+03:30")
	for _, tc := range []struct {
		paid, bonus int
		end         string
	}{{1, 1, "2026-11-21T09:00:00+03:30"}, {3, 3, "2027-03-20T09:00:00+03:30"}, {12, 12, "2028-09-21T09:00:00+03:30"}} {
		got, err := (PersianTermResolver{}).Resolve(start, tc.paid, tc.bonus, nil)
		if err != nil || !got.EndsAt.Equal(calendarTime(t, tc.end)) {
			t.Fatalf("paid %d + bonus %d: %+v, %v; want %s", tc.paid, tc.bonus, got, err, tc.end)
		}
	}
	leapStart := calendarTime(t, "2025-03-20T16:42:00+03:30") // 1403/12/30
	got, err := (PersianTermResolver{}).Resolve(leapStart, 12, 0, nil)
	if err != nil || !got.EndsAt.Equal(calendarTime(t, "2026-03-20T16:42:00+03:30")) { // 1404/12/29
		t.Fatalf("Esfand leap-day clamp: %+v, %v", got, err)
	}
	got, err = (PersianTermResolver{}).Resolve(leapStart.Add(time.Hour), 1, 0, &got)
	if err != nil || !got.EndsAt.Equal(calendarTime(t, "2026-04-19T16:42:00+03:30")) { // 1405/01/30
		t.Fatalf("Esfand original day 30 was lost: %+v, %v", got, err)
	}
}

func TestExpiredRenewalUsesVerifiedProcessingInstantAndNewAnchor(t *testing.T) {
	first := calendarTime(t, "2026-09-22T10:00:00+03:30")
	current, err := (PersianTermResolver{}).Resolve(first, 1, 0, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, at := range []time.Time{current.EndsAt, calendarTime(t, "2026-11-14T23:50:15+03:30")} {
		got, err := (PersianTermResolver{}).Resolve(at, 1, 0, &current)
		if err != nil || !got.StartsAt.Equal(at) || !got.AnchorAt.Equal(at) || got.AnchorAt.Equal(first) {
			t.Fatalf("expired renewal retained old anchor or backdated: %+v, %v", got, err)
		}
	}
}

// Historical transition instants are sourced independently from IANA tzdb
// 2026b Asia/Tehran and confirmed with the host zdump output, not fixed offsets.
// https://github.com/eggert/tz/blob/2026b/asia
func TestHistoricalTehranGapAndOverlapPreserveUnshiftedAnchor(t *testing.T) {
	start := calendarTime(t, "2020-02-21T00:30:10.123456789+03:30") // 1398/12/02
	gap, err := (PersianTermResolver{}).Resolve(start, 1, 0, nil)
	if err != nil || !gap.EndsAt.Equal(calendarTime(t, "2020-03-21T01:30:10.123456789+04:30")) {
		t.Fatalf("DST gap did not shift forward compatibly: %+v, %v", gap, err)
	}
	back, err := (PersianTermResolver{}).Resolve(start.Add(time.Hour), 1, 0, &gap)
	if err != nil || !back.EndsAt.Equal(calendarTime(t, "2020-04-21T00:30:10.123456789+04:30")) || !back.AnchorAt.Equal(start) {
		t.Fatalf("DST gap permanently shifted anchor: %+v, %v", back, err)
	}
	overlapStart := calendarTime(t, "2020-08-20T23:30:00+04:30") // 1399/05/30
	overlap, err := (PersianTermResolver{}).Resolve(overlapStart, 1, 0, nil)
	if err != nil || !overlap.EndsAt.Equal(calendarTime(t, "2020-09-20T23:30:00+04:30")) {
		t.Fatalf("DST overlap did not choose earlier instant: %+v, %v", overlap, err)
	}
	// Tehran's 1935 standard-time transition skipped 4m16s, not one hour.
	minorGap, err := resolveTehranWall(1935, time.June, 13, 0, 2, 0, 0, calendarZone(t))
	if err != nil || !minorGap.Equal(calendarTime(t, "1935-06-13T00:06:16+03:30")) {
		t.Fatalf("historical nonhour gap used a hard-coded offset: %s, %v", minorGap, err)
	}
}

func TestCalendarBoundsInputsAndPolicyCannotGrantImplicitAccess(t *testing.T) {
	at := calendarTime(t, "2026-11-14T23:50:00+03:30")
	for _, args := range [][2]int{{0, 0}, {2, 0}, {-1, 0}, {1, -1}, {3, 1}, {12, 13}, {math.MaxInt, math.MaxInt}} {
		if _, err := (PersianTermResolver{}).Resolve(at, args[0], args[1], nil); !errors.Is(err, ErrTerm) {
			t.Fatalf("invalid/unbounded months accepted: %v, %v", args, err)
		}
	}
	for _, date := range []string{"1700-01-01T00:00:00Z", "2300-01-01T00:00:00Z"} {
		if _, err := (PersianTermResolver{}).Resolve(calendarTime(t, date), 1, 0, nil); !errors.Is(err, ErrCalendarRange) {
			t.Fatalf("unsupported calendar horizon accepted: %s, %v", date, err)
		}
	}
	if _, err := (PersianTermResolver{}).Resolve(time.Time{}, 1, 0, nil); !errors.Is(err, ErrTerm) {
		t.Fatalf("missing verification instant accepted: %v", err)
	}
	invalid := Term{StartsAt: at, EndsAt: at.Add(time.Hour), AnchorAt: at}
	if _, err := (PersianTermResolver{}).Resolve(at, 1, 0, &invalid); !errors.Is(err, ErrTerm) {
		t.Fatalf("noncalendar existing boundary silently changed: %v", err)
	}
	future, err := (PersianTermResolver{}).Resolve(at, 1, 0, nil)
	if err != nil {
		t.Fatal(err)
	}
	future.StartsAt = at.Add(time.Hour)
	if _, err := (PersianTermResolver{}).Resolve(at, 1, 0, &future); !errors.Is(err, ErrTerm) {
		t.Fatalf("future-start term treated as already effective: %v", err)
	}
	if _, err := ResolveApprovedTerm(PolicyGates{}, at, 1, 0, nil); !errors.Is(err, ErrPolicyPending) {
		t.Fatalf("default policy resolved an activation: %v", err)
	}
	terms := PolicyGates{MonthActivation: true, Refund: true}
	if _, err := ResolveApprovedTerm(terms, at, 1, 1, nil); !errors.Is(err, ErrPolicyPending) {
		t.Fatalf("unapproved campaign granted bonus months: %v", err)
	}
	if _, err := ResolveApprovedTerm(terms, at, 1, 0, nil); err != nil {
		t.Fatalf("approved terms failed: %v", err)
	}
}
