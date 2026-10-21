package offers

import (
	"fmt"
	"time"
)

// Same modern Persian-calendar conversion used by transactional notifications;
// supported booking dates are 2020–2100. Civil boundaries are Tehran midnights,
// never a fixed 30-day duration or a month number without a year.
func jalali(t time.Time) (int, int, int) {
	t = t.In(Tehran)
	gy, gm, gd := t.Year(), int(t.Month()), t.Day()
	gdm := []int{0, 31, 59, 90, 120, 151, 181, 212, 243, 273, 304, 334}
	gy2 := gy
	if gm > 2 {
		gy2++
	}
	days := 355666 + 365*gy + (gy2+3)/4 - (gy2+99)/100 + (gy2+399)/400 + gd + gdm[gm-1]
	jy := -1595 + 33*(days/12053)
	days %= 12053
	jy += 4 * (days / 1461)
	days %= 1461
	if days > 365 {
		jy += (days - 1) / 365
		days = (days - 1) % 365
	}
	jm, jd := 1+days/31, 1+days%31
	if days >= 186 {
		jm = 7 + (days-186)/30
		jd = 1 + (days-186)%30
	}
	return jy, jm, jd
}
func Month(t time.Time) (time.Time, time.Time, string) {
	t = t.In(Tehran)
	y, m, d := jalali(t)
	start := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, Tehran).AddDate(0, 0, 1-d)
	end := start.AddDate(0, 0, 29)
	for i := 0; i < 4; i++ {
		ey, em, _ := jalali(end)
		if ey != y || em != m {
			break
		}
		end = end.AddDate(0, 0, 1)
	}
	return start, end, fmt.Sprintf("%04d-%02d", y, m)
}
func dateOnly(t time.Time) time.Time {
	t = t.In(Tehran)
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, Tehran)
}
func annualWindow(origin, timeAt time.Time, mode string, anniversary bool) bool {
	oy, om, od := jalali(origin)
	cy, cm, cd := jalali(timeAt)
	if anniversary && cy <= oy {
		return false
	}
	if mode == "month" {
		return cm == om
	}
	if mode == "day" {
		return cm == om && cd == od
	}
	for n := -3; n <= 3; n++ {
		_, m, d := jalali(timeAt.AddDate(0, 0, n))
		if m == om && d == od {
			return true
		}
	}
	return false
}
func annualIssuance(d Definition, f Facts, now time.Time) string {
	y, _, _ := jalali(now)
	for _, r := range d.Rules {
		if r.Mode != "week" {
			continue
		}
		var origin *time.Time
		if r.Type == "BIRTHDAY_WINDOW" {
			origin = f.Birthday
		} else if r.Type == "ANNIVERSARY_WINDOW" {
			origin = f.FirstVisit
		}
		if origin == nil {
			continue
		}
		_, om, od := jalali(*origin)
		for n := -3; n <= 3; n++ {
			cy, cm, cd := jalali(now.AddDate(0, 0, n))
			if cm == om && cd == od {
				y = cy
				break
			}
		}
	}
	return fmt.Sprintf("annual:%d", y)
}
func annualExpiry(d Definition, f Facts, now time.Time) time.Time {
	_, end, _ := Month(now)
	for _, r := range d.Rules {
		var origin *time.Time
		if r.Type == "BIRTHDAY_WINDOW" {
			origin = f.Birthday
		} else if r.Type == "ANNIVERSARY_WINDOW" {
			origin = f.FirstVisit
		}
		if origin == nil {
			continue
		}
		if r.Mode == "day" {
			end = dateOnly(now).AddDate(0, 0, 1)
		} else if r.Mode == "week" {
			_, om, od := jalali(*origin)
			for n := -3; n <= 3; n++ {
				at := now.AddDate(0, 0, n)
				_, m, day := jalali(at)
				if m == om && day == od {
					end = dateOnly(at).AddDate(0, 0, 4)
					break
				}
			}
		}
	}
	return end
}
