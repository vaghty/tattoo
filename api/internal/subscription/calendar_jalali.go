package subscription

import "time"

// The Nowruz calculation below is adapted from jalaali-js v1.2.8's jalCal,
// based on Kazimierz M. Borkowski's published Persian calendar algorithm:
// https://github.com/jalaali/jalaali-js/blob/v1.2.8/index.js
// https://www.astro.uni.torun.pl/~kb/Papers/EMP/PersianC-EMP.htm
//
// MIT License
// Copyright (c) 2020 Behrang Norouzinia
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

func persianYearStart(year int) (time.Time, error) {
	breaks := [...]int{-61, 9, 38, 199, 426, 686, 756, 818, 1111, 1181, 1210, 1635, 2060, 2097, 2192, 2262, 2324, 2394, 2456, 3178}
	if year < breaks[0] || year >= breaks[len(breaks)-1] {
		return time.Time{}, ErrCalendarRange
	}
	gregorianYear := year + 621
	leapJ, previous, jump := -14, breaks[0], 0
	for _, next := range breaks[1:] {
		jump = next - previous
		if year < next {
			break
		}
		leapJ += jump/33*8 + (jump%33)/4
		previous = next
	}
	n := year - previous
	leapJ += n/33*8 + (n%33+3)/4
	if jump%33 == 4 && jump-n == 4 {
		leapJ++
	}
	leapG := gregorianYear/4 - (gregorianYear/100+1)*3/4 - 150
	march := 20 + leapJ - leapG
	return time.Date(gregorianYear, time.March, march, 0, 0, 0, 0, time.UTC), nil
}

type persianDate struct{ year, month, day int }

func persianMonthDays(year, month int) (int, error) {
	if year < MinPersianTermYear || year > MaxPersianTermYear || month < 1 || month > 12 {
		return 0, ErrCalendarRange
	}
	if month <= 6 {
		return 31, nil
	}
	if month <= 11 {
		return 30, nil
	}
	first, err := persianYearStart(year)
	if err != nil {
		return 0, err
	}
	next, err := persianYearStart(year + 1)
	if err != nil {
		return 0, err
	}
	if next.Sub(first) == 366*24*time.Hour {
		return 30, nil
	}
	return 29, nil
}

func persianToGregorian(p persianDate) (time.Time, error) {
	days, err := persianMonthDays(p.year, p.month)
	if err != nil || p.day < 1 || p.day > days {
		return time.Time{}, ErrCalendarRange
	}
	first, err := persianYearStart(p.year)
	if err != nil {
		return time.Time{}, err
	}
	offset := (p.month - 1) * 31
	if p.month > 6 {
		offset = 186 + (p.month-7)*30
	}
	// UTC civil-day normalization is unrelated to Persian month arithmetic.
	return time.Date(first.Year(), first.Month(), first.Day()+offset+p.day-1, 0, 0, 0, 0, time.UTC), nil
}

func gregorianToPersian(civil time.Time) (persianDate, error) {
	year, month, day := civil.Date()
	if year < MinPersianTermYear+621 || year > MaxPersianTermYear+622 {
		return persianDate{}, ErrCalendarRange
	}
	date := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	jy := year - 621
	first, err := persianYearStart(jy)
	if err != nil {
		return persianDate{}, err
	}
	if date.Before(first) {
		jy--
		first, err = persianYearStart(jy)
		if err != nil {
			return persianDate{}, err
		}
	}
	if jy < MinPersianTermYear || jy > MaxPersianTermYear {
		return persianDate{}, ErrCalendarRange
	}
	days := int(date.Sub(first) / (24 * time.Hour))
	if days < 186 {
		return persianDate{jy, days/31 + 1, days%31 + 1}, nil
	}
	days -= 186
	return persianDate{jy, days/30 + 7, days%30 + 1}, nil
}
