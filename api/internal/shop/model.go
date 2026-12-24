// Package shop owns one-practitioner provider workspaces and their schedule.
package shop

import (
	"errors"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
)

var (
	ErrInvalid    = errors.New("shop.invalid")
	ErrMissing    = errors.New("shop.not_found")
	ErrStale      = errors.New("shop.version_conflict")
	ErrIncomplete = errors.New("shop.incomplete")
	ErrConflict   = errors.New("shop.schedule_conflict")
	ErrContact    = errors.New("shop.contact_exists")
)
var Tehran = func() *time.Location {
	l, e := time.LoadLocation("Asia/Tehran")
	if e != nil {
		panic(e)
	}
	return l
}()

type Interval struct {
	Start string `json:"start"`
	End   string `json:"end"`
}
type Day struct {
	Day       int        `json:"day"`
	Intervals []Interval `json:"intervals"`
}
type Exception struct {
	Date      string     `json:"date"`
	Intervals []Interval `json:"intervals"`
}
type Service struct {
	ID               string `json:"id"`
	Name             string `json:"name"`
	Price            string `json:"price_rial"`
	Duration         int    `json:"duration_minutes"`
	Deposit          int    `json:"deposit_percent"`
	Archived         bool   `json:"archived"`
	ApprovalRequired bool   `json:"approval_required,omitempty"`
}
type Document struct {
	Studio                *StudioForm `json:"studio_form,omitempty"`
	CustomRequestsEnabled *bool       `json:"custom_requests_enabled,omitempty"`
	Bio                   string      `json:"bio,omitempty"`
	Name                  string      `json:"name"`
	OwnerName             string      `json:"owner_name"`
	Address               string      `json:"address"`
	Neighborhood          string      `json:"neighborhood"`
	Services              []Service   `json:"services"`
	Week                  []Day       `json:"week"`
	Exceptions            []Exception `json:"exceptions"`
}
type Workspace struct {
	BusinessType string `json:"business_type,omitempty"`
	// PublicURL is set at the HTTP boundary from the current site entitlement.
	PublicURL       string   `json:"public_url,omitempty"`
	PublicSubdomain string   `json:"public_subdomain,omitempty"`
	Username        string   `json:"username"`
	ID              string   `json:"id"`
	Version         int64    `json:"version"`
	Published       bool     `json:"published"`
	Document        Document `json:"document"`
}
type Save struct {
	Document  Document `json:"document"`
	Published bool     `json:"published"`
}
type Client struct {
	Archived bool   `json:"archived"`
	ID       string `json:"id"`
	Name     string `json:"name"`
	Phone    string `json:"phone"`
	Version  int64  `json:"version"`
}
type ClientList struct {
	Items []Client `json:"items"`
	Next  string   `json:"next_cursor"`
}
type Appointment struct {
	Kind            string    `json:"kind,omitempty"`
	Services        []Service `json:"services"`
	Online          string    `json:"online_rial"`
	Offline         string    `json:"offline_rial"`
	CustomerBooking bool      `json:"customer_booking"`
	PaymentMode     string    `json:"payment_mode"`
	ID              string    `json:"id"`
	ClientID        string    `json:"client_id"`
	ClientName      string    `json:"client_name"`
	ServiceID       string    `json:"service_id"`
	ServiceName     string    `json:"service_name"`
	Price           string    `json:"price_rial"`
	Start           time.Time `json:"starts_at"`
	End             time.Time `json:"ends_at"`
	Status          string    `json:"status"`
	Version         int64     `json:"version"`
}
type Calendar struct {
	Date         string        `json:"date"`
	Appointments []Appointment `json:"appointments"`
	Free         []Interval    `json:"free"`
}
type BookingContact struct {
	Name  string `json:"name"`
	Phone string `json:"phone"`
}
type Book struct {
	NewClient *BookingContact `json:"new_client,omitempty"`
	End       string          `json:"end,omitempty"`
	ClientID  string          `json:"client_id"`
	ServiceID string          `json:"service_id"`
	Date      string          `json:"date"`
	Start     string          `json:"start"`
	// Omit the discriminator and duration for existing service-backed commands.
	Kind     string `json:"kind,omitempty"`
	Duration int    `json:"duration_minutes,omitempty"`
}

func empty() Workspace {
	return Workspace{Version: 1, Document: Document{Services: []Service{}, Week: []Day{}, Exceptions: []Exception{}}}
}
func validText(s string, max int, required bool) bool {
	if len([]rune(s)) > max || (required && strings.TrimSpace(s) == "") {
		return false
	}
	for _, r := range s {
		if unicode.IsControl(r) {
			return false
		}
	}
	return true
}
func minutes(s string) (int, bool) {
	if len(s) != 5 || s[2] != ':' {
		return 0, false
	}
	h, e := strconv.Atoi(s[:2])
	m, e2 := strconv.Atoi(s[3:])
	return h*60 + m, e == nil && e2 == nil && h >= 0 && h < 24 && m >= 0 && m < 60
}
func clock(m int) string { return pad(m/60) + ":" + pad(m%60) }
func pad(n int) string {
	if n < 10 {
		return "0" + strconv.Itoa(n)
	}
	return strconv.Itoa(n)
}
func validIntervals(in []Interval) bool {
	if len(in) > 4 {
		return false
	}
	last := -1
	for _, x := range in {
		a, ok := minutes(x.Start)
		b, ok2 := minutes(x.End)
		if !ok || !ok2 || a >= b || a < last {
			return false
		}
		last = b
	}
	return true
}
func parseDate(date string) (time.Time, error) {
	d, e := time.ParseInLocation("2006-01-02", date, Tehran)
	if e != nil || d.Year() < 2020 || d.Year() > 2100 {
		return d, ErrInvalid
	}
	return d, nil
}
func validate(d Document) error {
	if ValidateProfileField("bio", d.Bio, false) != nil || ValidateProfileField("name", d.Name, false) != nil || !validText(d.OwnerName, 100, false) || ValidateProfileField("address", d.Address, false) != nil || ValidateProfileField("neighborhood", d.Neighborhood, false) != nil || len(d.Services) > 50 || len(d.Week) > 7 || len(d.Exceptions) > 90 {
		return ErrInvalid
	}
	ids := map[string]bool{}
	for _, s := range d.Services {
		p, e := strconv.ParseInt(s.Price, 10, 64)
		if s.Price == "" {
			e = nil
		}
		if !validText(s.Name, 100, true) || e != nil || p < 0 || p > 100000000000 || s.Duration < 5 || s.Duration > 480 || s.Duration%5 != 0 || s.Deposit < 0 || s.Deposit > 100 || len(s.ID) > 80 || ids[s.ID] && s.ID != "" {
			return ErrInvalid
		}
		ids[s.ID] = true
	}
	days := map[int]bool{}
	for _, d := range d.Week {
		if d.Day < 0 || d.Day > 6 || days[d.Day] || !validIntervals(d.Intervals) {
			return ErrInvalid
		}
		days[d.Day] = true
	}
	dates := map[string]bool{}
	for _, d := range d.Exceptions {
		if _, e := parseDate(d.Date); e != nil || dates[d.Date] || !validIntervals(d.Intervals) {
			return ErrInvalid
		}
		dates[d.Date] = true
	}
	return nil
}
func complete(d Document) bool {
	if strings.TrimSpace(d.Name) == "" || strings.TrimSpace(d.OwnerName) == "" || strings.TrimSpace(d.Address) == "" || strings.TrimSpace(d.Neighborhood) == "" {
		return false
	}
	if d.Studio != nil {
		if !d.Studio.valid() || !d.Studio.Confirmed || len(d.Services) > 0 {
			return false
		}
		for _, day := range d.Week {
			if len(day.Intervals) > 0 {
				return true
			}
		}
		return false
	}
	for _, s := range d.Services {
		if s.Archived {
			continue
		}
		for _, day := range d.Week {
			for _, i := range day.Intervals {
				a, _ := minutes(i.Start)
				b, _ := minutes(i.End)
				if b-a >= s.Duration {
					return true
				}
			}
		}
	}
	return false
}
func effective(d Document, date time.Time) []Interval {
	for _, e := range d.Exceptions {
		if e.Date == date.Format("2006-01-02") {
			return e.Intervals
		}
	}
	for _, day := range d.Week {
		if day.Day == int(date.Weekday()) {
			return day.Intervals
		}
	}
	return []Interval{}
}
func fits(d Document, start, end time.Time) bool {
	if start.In(Tehran).Format("2006-01-02") != end.In(Tehran).Format("2006-01-02") {
		return false
	}
	for _, i := range effective(d, start.In(Tehran)) {
		a, _ := minutes(i.Start)
		b, _ := minutes(i.End)
		local := start.In(Tehran)
		m := local.Hour()*60 + local.Minute()
		if m >= a && m+int(end.Sub(start).Minutes()) <= b {
			return true
		}
	}
	return false
}
func free(d Document, date time.Time, appointments []Appointment) []Interval {
	out := []Interval{}
	sort.Slice(appointments, func(i, j int) bool { return appointments[i].Start.Before(appointments[j].Start) })
	for _, i := range effective(d, date) {
		a, _ := minutes(i.Start)
		b, _ := minutes(i.End)
		for _, v := range appointments {
			if v.Status == "cancelled" || v.Status == "pending" {
				continue
			}
			start, end := v.Start.In(Tehran), v.End.In(Tehran)
			s, e := start.Hour()*60+start.Minute(), end.Hour()*60+end.Minute()
			if e <= a || s >= b {
				continue
			}
			if s > a {
				out = append(out, Interval{clock(a), clock(s)})
			}
			if e > a {
				a = e
			}
			if a >= b {
				break
			}
		}
		if a < b {
			out = append(out, Interval{clock(a), clock(b)})
		}
	}
	return out
}

func validSchedulePrice(raw string) bool {
	if raw == "" {
		return true
	}
	value, err := strconv.ParseInt(raw, 10, 64)
	return err == nil && value >= 200000 && value <= 100000000000 && value%10 == 0 && strconv.FormatInt(value, 10) == raw
}
func appointmentPrice(raw string) any {
	if raw == "" {
		return nil
	}
	return raw
}
