package money

import (
	"strconv"
	"strings"
	"time"
)

// ValidBirthday validates the Jalali calendar, including Esfand and future
// dates. The integer break-year calculation covers the accepted 1300–1499 range.
func ValidBirthday(value string, now time.Time) bool {
	p := strings.Split(value, "/")
	if len(p) != 3 || len(p[0]) != 4 || len(p[1]) != 2 || len(p[2]) != 2 {
		return false
	}
	y, e := strconv.Atoi(p[0])
	if e != nil || y < 1300 || y > 1499 {
		return false
	}
	m, e := strconv.Atoi(p[1])
	if e != nil || m < 1 || m > 12 {
		return false
	}
	d, e := strconv.Atoi(p[2])
	if e != nil || d < 1 {
		return false
	}
	breaks := []int{-61, 9, 38, 199, 426, 686, 756, 818, 1111, 1181, 1210, 1635}
	leapJ, jp, jump := -14, breaks[0], 0
	for _, jm := range breaks[1:] {
		jump = jm - jp
		if y < jm {
			break
		}
		leapJ += jump/33*8 + (jump%33)/4
		jp = jm
	}
	n := y - jp
	leapJ += n/33*8 + ((n%33)+3)/4
	if jump%33 == 4 && jump-n == 4 {
		leapJ++
	}
	gy := y + 621
	leapG := gy/4 - ((gy/100+1)*3)/4 - 150
	march := 20 + leapJ - leapG
	if jump-n < 6 {
		n = n - jump + ((jump+4)/33)*33
	}
	leap := ((n+1)%33 - 1) % 4
	if leap == -1 {
		leap = 4
	}
	days := 31
	if m > 6 {
		days = 30
	}
	if m == 12 && leap != 0 {
		days = 29
	}
	if d > days {
		return false
	}
	offset := (m - 1) * 31
	if m > 6 {
		offset = 186 + (m-7)*30
	}
	loc := time.FixedZone("Tehran", 12600)
	birth := time.Date(gy, time.March, march, 0, 0, 0, 0, loc).AddDate(0, 0, offset+d-1)
	return !birth.After(now)
}
