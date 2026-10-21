// Package offers owns deterministic promotion rules, entitlements and pricing.
// It depends on neither shop nor money; callers supply authoritative selections.
package offers

import (
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5/pgconn"
	"strconv"
	"strings"
	"time"
	"unicode"
)

var (
	ErrInvalid     = errors.New("offers.invalid")
	ErrMissing     = errors.New("offers.not_found")
	ErrStale       = errors.New("offers.version_conflict")
	ErrUnavailable = errors.New("offers.unavailable")
	ErrChanged     = errors.New("offers.quote_changed")
)

func IsChanged(e error) bool {
	var pe *pgconn.PgError
	return errors.Is(e, ErrChanged) || (errors.As(e, &pe) && pe.Code == "P0OFR")
}

var Tehran = func() *time.Location {
	l, e := time.LoadLocation("Asia/Tehran")
	if e != nil {
		panic(e)
	}
	return l
}()

type Discount struct {
	Tiers   []DiscountTier `json:"tiers,omitempty"`
	Type    string         `json:"type"`
	Value   string         `json:"value"`
	Cap     string         `json:"cap_rial"`
	Minimum string         `json:"minimum_rial"`
}
type DiscountTier struct {
	Minimum string `json:"minimum_rial"`
	Value   string `json:"value"`
}
type TimeWindow struct {
	Start string `json:"start"`
	End   string `json:"end"`
}
type Schedule struct {
	StartsAt         *time.Time   `json:"starts_at"`
	ExpiresAt        *time.Time   `json:"expires_at"`
	AppointmentFrom  *time.Time   `json:"appointment_from"`
	AppointmentUntil *time.Time   `json:"appointment_until"`
	Weekdays         []int        `json:"weekdays"`
	Hours            []TimeWindow `json:"hours"`
	RelativeDays     int          `json:"relative_days"`
	Timezone         string       `json:"timezone"`
}

// Rules in Rules are ANDed. AnyOf contains OR alternatives, each itself an AND
// group. There is no arbitrary executable expression or unbounded recursion.
type Rule struct {
	Type    string   `json:"type"`
	Count   int      `json:"count,omitempty"`
	Maximum int      `json:"maximum,omitempty"`
	Amount  string   `json:"amount_rial,omitempty"`
	IDs     []string `json:"ids,omitempty"`
	Period  string   `json:"period,omitempty"`
	Mode    string   `json:"mode,omitempty"`
}
type Reward struct {
	Kind      string `json:"kind"`
	Count     int    `json:"count"`
	Amount    string `json:"amount_rial"`
	ValidDays int    `json:"valid_days"`
	Repeat    bool   `json:"repeat"`
}
type Visibility struct {
	Public    bool   `json:"public"`
	Profile   bool   `json:"profile"`
	Badge     bool   `json:"badge"`
	Featured  bool   `json:"featured"`
	Services  bool   `json:"services"`
	Booking   bool   `json:"booking"`
	Customer  bool   `json:"customer"`
	BadgeText string `json:"badge_text"`
	Style     string `json:"style"`
}
type Definition struct {
	Name               string     `json:"name"`
	Description        string     `json:"description"`
	Message            string     `json:"message"`
	Category           string     `json:"category"`
	TemplateID         string     `json:"template_id"`
	Status             string     `json:"status"`
	Discount           Discount   `json:"discount"`
	ServiceIDs         []string   `json:"service_ids"`
	ExcludedServiceIDs []string   `json:"excluded_service_ids"`
	EmployeeIDs        []string   `json:"employee_ids"`
	Audience           string     `json:"audience"`
	SegmentIDs         []string   `json:"segment_ids"`
	Rules              []Rule     `json:"rules"`
	AnyOf              [][]Rule   `json:"any_of"`
	Schedule           Schedule   `json:"schedule"`
	PerCustomerLimit   int        `json:"per_customer_limit"`
	UsagePeriod        string     `json:"usage_period"`
	GlobalLimit        int        `json:"global_limit"`
	Budget             string     `json:"budget_rial"`
	ManualSelection    bool       `json:"manual_selection"`
	Priority           int        `json:"priority"`
	Stacking           string     `json:"stacking"`
	CancellationPolicy string     `json:"cancellation_policy"`
	Reward             Reward     `json:"reward"`
	Visibility         Visibility `json:"visibility"`
	Notify             bool       `json:"notify"`
}
type Offer struct {
	ID              string      `json:"id"`
	BusinessID      string      `json:"business_id"`
	Version         int64       `json:"version"`
	Definition      Definition  `json:"definition"`
	EffectiveStatus string      `json:"effective_status"`
	CreatedAt       time.Time   `json:"created_at"`
	UpdatedAt       time.Time   `json:"updated_at"`
	Performance     Performance `json:"performance"`
}
type Performance struct {
	Views        int    `json:"views"`
	Assignments  int    `json:"assignments"`
	Reservations int    `json:"reservations"`
	Bookings     int    `json:"bookings"`
	Completed    int    `json:"completed"`
	Cancelled    int    `json:"cancelled"`
	NewCustomers int    `json:"new_customers"`
	Reactivated  int    `json:"reactivated"`
	Discount     string `json:"discount_rial"`
	Gross        string `json:"gross_rial"`
	Net          string `json:"net_rial"`
}
type Line struct {
	ID             string `json:"service_id"`
	Price          int64  `json:"-"`
	DepositPercent int    `json:"-"`
}
type PriceLine struct {
	ServiceID string `json:"service_id"`
	Original  string `json:"original_rial"`
	Discount  string `json:"discount_rial"`
	Final     string `json:"final_rial"`
}
type Snapshot struct {
	OfferID      string      `json:"offer_id"`
	Version      int64       `json:"version"`
	AssignmentID string      `json:"assignment_id,omitempty"`
	Definition   Definition  `json:"definition"`
	Discount     string      `json:"discount_rial"`
	Lines        []PriceLine `json:"lines"`
}
type Pricing struct {
	Original string      `json:"original_rial"`
	Discount string      `json:"discount_rial"`
	Total    string      `json:"total_rial"`
	Deposit  string      `json:"deposit_rial"`
	Applied  *Snapshot   `json:"applied_offer,omitempty"`
	Eligible []Choice    `json:"eligible_offers"`
	Lines    []PriceLine `json:"price_lines"`
}
type Choice struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Discount string `json:"discount_rial"`
}
type Candidate struct {
	Offer             Offer
	AssignmentID      string
	AssignmentExpires *time.Time
	Usage             int
	GlobalUsage       int
	Spent             int64
	Entitled          bool
}
type Facts struct {
	Archived              bool
	Known                 bool
	ClientID              string
	CustomerID            int64
	Completed             int
	MonthCompleted        int
	ServiceCompleted      map[string]int
	ServiceMonthCompleted map[string]int
	OnlineBookings        int
	Spend                 int64
	FirstVisit            *time.Time
	LastVisit             *time.Time
	AssociatedAt          *time.Time
	Birthday              *time.Time
	Segments              map[string]bool
	ActiveFirstVisit      bool
	CapacityPercent       int
}
type Selection struct {
	Online        bool
	BusinessID    string
	EmployeeID    string
	Now           time.Time
	Start         time.Time
	End           time.Time
	Lines         []Line
	SelectedOffer string
	Facts         Facts
}

func Amount(s string) (int64, error) {
	if s == "" {
		return 0, nil
	}
	if len(s) > 14 {
		return 0, ErrInvalid
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0, ErrInvalid
		}
	}
	n, e := strconv.ParseInt(s, 10, 64)
	if e != nil || n < 0 || n > 1_000_000_000_000 {
		return 0, ErrInvalid
	}
	return n, nil
}
func money(n int64) string { return strconv.FormatInt(n, 10) }
func textOK(s string, max int, required bool) bool {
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
func idsOK(ids []string, max int) bool {
	if len(ids) > max {
		return false
	}
	seen := map[string]bool{}
	for _, s := range ids {
		if !textOK(s, 80, true) || seen[s] {
			return false
		}
		seen[s] = true
	}
	return true
}
func clockMinutes(s string) (int, bool) {
	if len(s) != 5 || s[2] != ':' {
		return 0, false
	}
	h, e := strconv.Atoi(s[:2])
	m, e2 := strconv.Atoi(s[3:])
	return h*60 + m, e == nil && e2 == nil && h >= 0 && h < 24 && m >= 0 && m < 60
}
func (d *Definition) Defaults() {
	if d.Status == "" {
		d.Status = "draft"
	}
	if d.Category == "" {
		d.Category = "promotion"
	}
	if d.Audience == "" {
		d.Audience = "everyone"
	}
	if d.Discount.Type == "" {
		d.Discount.Type = "percentage"
	}
	if d.Discount.Cap == "" {
		d.Discount.Cap = "0"
	}
	if d.Discount.Minimum == "" {
		d.Discount.Minimum = "0"
	}
	if d.Budget == "" {
		d.Budget = "0"
	}
	if d.PerCustomerLimit == 0 {
		d.PerCustomerLimit = 1
	}
	if d.UsagePeriod == "" {
		d.UsagePeriod = "lifetime"
	}
	if d.Stacking == "" {
		d.Stacking = "single"
	}
	if d.CancellationPolicy == "" {
		d.CancellationPolicy = "restore"
	}
	if d.Schedule.Timezone == "" {
		d.Schedule.Timezone = "Asia/Tehran"
	}
	if d.Reward.Kind == "" {
		d.Reward.Kind = "none"
	}
	if d.Reward.Amount == "" {
		d.Reward.Amount = "0"
	}
	if d.Reward.ValidDays == 0 {
		d.Reward.ValidDays = 30
	}
	if d.Visibility.Style == "" {
		d.Visibility.Style = "gift"
	}
	if d.ServiceIDs == nil {
		d.ServiceIDs = []string{}
	}
	if d.ExcludedServiceIDs == nil {
		d.ExcludedServiceIDs = []string{}
	}
	if d.EmployeeIDs == nil {
		d.EmployeeIDs = []string{}
	}
	if d.SegmentIDs == nil {
		d.SegmentIDs = []string{}
	}
	if d.Rules == nil {
		d.Rules = []Rule{}
	}
	if d.AnyOf == nil {
		d.AnyOf = [][]Rule{}
	}
	if d.Schedule.Weekdays == nil {
		d.Schedule.Weekdays = []int{}
	}
	if d.Schedule.Hours == nil {
		d.Schedule.Hours = []TimeWindow{}
	}
}
func (d Definition) Validate() error {
	if raw, e := json.Marshal(d); e != nil || len(raw) > 12000 {
		return ErrInvalid
	}
	if !contains([]string{"lifetime", "jalali_month", "assignment"}, d.UsagePeriod) {
		return ErrInvalid
	}
	if !textOK(d.Name, 100, true) || !textOK(d.Description, 500, false) || !textOK(d.Message, 500, false) || !textOK(d.TemplateID, 80, false) || !textOK(d.Visibility.BadgeText, 60, false) {
		return ErrInvalid
	}
	if !contains([]string{"personal", "promotion", "acquisition", "loyalty", "reactivation", "scheduling", "seasonal", "creative"}, d.Category) || !contains([]string{"draft", "active", "paused", "archived"}, d.Status) || !contains([]string{"everyone", "assigned", "segment", "rules"}, d.Audience) {
		return ErrInvalid
	}
	value, e := Amount(d.Discount.Value)
	cap, e2 := Amount(d.Discount.Cap)
	minimum, e3 := Amount(d.Discount.Minimum)
	budget, e4 := Amount(d.Budget)
	if e != nil || e2 != nil || e3 != nil || e4 != nil || value <= 0 || cap%10 != 0 || minimum%10 != 0 || budget%10 != 0 {
		return ErrInvalid
	}
	if (d.Discount.Type == "percentage" && value > 100) || (d.Discount.Type == "fixed" && value%10 != 0) || !contains([]string{"percentage", "fixed"}, d.Discount.Type) {
		return ErrInvalid
	}
	if len(d.Discount.Tiers) > 10 {
		return ErrInvalid
	}
	var previous int64 = -1
	for _, tier := range d.Discount.Tiers {
		m, e := Amount(tier.Minimum)
		v, e2 := Amount(tier.Value)
		if e != nil || e2 != nil || m <= previous || m%10 != 0 || v <= 0 || (d.Discount.Type == "percentage" && v > 100) || (d.Discount.Type == "fixed" && v%10 != 0) {
			return ErrInvalid
		}
		previous = m
	}
	if !idsOK(d.ServiceIDs, 50) || !idsOK(d.ExcludedServiceIDs, 50) || !idsOK(d.EmployeeIDs, 1) || !idsOK(d.SegmentIDs, 20) || d.PerCustomerLimit < 1 || d.PerCustomerLimit > 10000 || d.GlobalLimit < 0 || d.GlobalLimit > 1000000 || d.Priority < 0 || d.Priority > 100 || d.Stacking != "single" || !contains([]string{"restore", "consume"}, d.CancellationPolicy) {
		return ErrInvalid
	}
	for _, id := range d.ServiceIDs {
		if contains(d.ExcludedServiceIDs, id) {
			return ErrInvalid
		}
	}
	if (d.Audience == "assigned" && d.Visibility.Public) || (d.Category == "personal" && (d.Audience != "assigned" || d.Visibility.Public)) || (d.Audience == "segment" && len(d.SegmentIDs) == 0) {
		return ErrInvalid
	}
	if len(d.Rules) > 20 || len(d.AnyOf) > 4 {
		return ErrInvalid
	}
	for _, g := range append([][]Rule{d.Rules}, d.AnyOf...) {
		if len(g) > 20 {
			return ErrInvalid
		}
		for _, r := range g {
			if !validRule(r) {
				return ErrInvalid
			}
		}
	}
	if d.Audience == "rules" && len(d.Rules) == 0 && len(d.AnyOf) == 0 && d.Reward.Kind == "none" {
		return ErrInvalid
	}
	s := d.Schedule
	if s.Timezone != "Asia/Tehran" || s.RelativeDays < 0 || s.RelativeDays > 365 || len(s.Weekdays) > 7 || len(s.Hours) > 4 {
		return ErrInvalid
	}
	if s.StartsAt != nil && s.ExpiresAt != nil && !s.ExpiresAt.After(*s.StartsAt) {
		return ErrInvalid
	}
	if s.AppointmentFrom != nil && s.AppointmentUntil != nil && !s.AppointmentUntil.After(*s.AppointmentFrom) {
		return ErrInvalid
	}
	seen := map[int]bool{}
	for _, day := range s.Weekdays {
		if day < 0 || day > 6 || seen[day] {
			return ErrInvalid
		}
		seen[day] = true
	}
	last := -1
	for _, w := range s.Hours {
		a, ok := clockMinutes(w.Start)
		b, ok2 := clockMinutes(w.End)
		if !ok || !ok2 || a >= b || a < last {
			return ErrInvalid
		}
		last = b
	}
	if !contains([]string{"none", "visits", "monthly", "spend", "follow_up"}, d.Reward.Kind) || d.Reward.ValidDays < 1 || d.Reward.ValidDays > 365 || d.Reward.Count < 0 || d.Reward.Count > 10000 {
		return ErrInvalid
	}
	a, e := Amount(d.Reward.Amount)
	if e != nil || (d.Reward.Kind == "spend" && a <= 0) || ((d.Reward.Kind == "visits" || d.Reward.Kind == "monthly") && d.Reward.Count < 1) {
		return ErrInvalid
	}
	if !contains([]string{"gift", "seasonal", "clock"}, d.Visibility.Style) {
		return ErrInvalid
	}
	if d.Status == "active" {
		if contains([]string{"nowruz", "yalda", "chaharshanbe_suri", "black_friday", "valentine", "eid", "summer", "winter", "business_anniversary", "custom_event", "flash", "grand_opening"}, d.TemplateID) && (d.Schedule.StartsAt == nil || d.Schedule.ExpiresAt == nil) {
			return ErrInvalid
		}
		if contains([]string{"new_service", "service_loyalty"}, d.TemplateID) && len(d.ServiceIDs) == 0 {
			return ErrInvalid
		}
		if d.TemplateID == "empty_slot" && (d.Schedule.AppointmentFrom == nil || d.Schedule.AppointmentUntil == nil) {
			return ErrInvalid
		}
		if d.TemplateID == "addon" && len(d.ServiceIDs) == 0 {
			return ErrInvalid
		}
		if d.TemplateID == "bundle" || d.TemplateID == "addon" {
			found := false
			for _, r := range d.Rules {
				found = found || (r.Type == "BUNDLE_SERVICES" && len(r.IDs) >= 2)
			}
			if !found {
				return ErrInvalid
			}
		}
	}
	return nil
}
func validRule(r Rule) bool {
	if r.Count < 0 || r.Count > 100000 || r.Maximum < 0 || r.Maximum > 100000 || !idsOK(r.IDs, 50) {
		return false
	}
	if r.Period != "" && r.Period != "jalali_month" && r.Period != "lifetime" {
		return false
	}
	if r.Mode != "" && !contains([]string{"day", "week", "month", "nth", "after", "tomorrow", "before_month_end"}, r.Mode) {
		return false
	}
	if _, e := Amount(r.Amount); e != nil {
		return false
	}
	switch r.Type {
	case "FIRST_COMPLETED_VISIT", "FIRST_ONLINE_BOOKING", "CUSTOMER_EXPLICITLY_ASSIGNED", "RETURNING_CUSTOMER":
		return true
	case "COMPLETED_VISIT_COUNT", "VISITS_WITHIN_PERIOD", "DAYS_SINCE_LAST_VISIT", "ADVANCE_BOOKING_DAYS", "LAST_MINUTE_HOURS", "ASSOCIATED_WITHIN_DAYS", "MAX_CAPACITY_PERCENT":
		return r.Count > 0 && (r.Type != "MAX_CAPACITY_PERCENT" || r.Count <= 100)
	case "MINIMUM_SPEND", "TOTAL_HISTORICAL_SPEND":
		a, _ := Amount(r.Amount)
		return a > 0
	case "CUSTOMER_IN_SEGMENT", "SERVICE_INCLUDED", "EMPLOYEE_INCLUDED", "BUNDLE_SERVICES":
		return len(r.IDs) > 0
	case "BIRTHDAY_WINDOW", "ANNIVERSARY_WINDOW":
		return contains([]string{"day", "week", "month"}, r.Mode)
	case "APPOINTMENT_TOMORROW":
		return true
	default:
		return false
	}
}
func contains[T comparable](values []T, v T) bool {
	for _, x := range values {
		if x == v {
			return true
		}
	}
	return false
}
func Effective(d Definition, now time.Time) string {
	if d.Status != "active" {
		return d.Status
	}
	if d.Schedule.ExpiresAt != nil && !now.Before(*d.Schedule.ExpiresAt) {
		return "expired"
	}
	if d.Schedule.StartsAt != nil && now.Before(*d.Schedule.StartsAt) {
		return "scheduled"
	}
	return "active"
}
