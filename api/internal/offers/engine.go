package offers

import (
	"math/big"
	"sort"
	"time"
)

// Eligible evaluates only authoritative facts. Schedule windows cover the whole
// appointment. Offer validity applies to confirmation time, not appointment day;
// appointment_from/until can additionally restrict the latter.
func Eligible(c Candidate, s Selection) bool {
	d, f := c.Offer.Definition, s.Facts
	if c.Offer.BusinessID != s.BusinessID || Effective(d, s.Now) != "active" || !f.Known || f.Archived {
		return false
	}
	if c.Usage >= d.PerCustomerLimit || (d.GlobalLimit > 0 && c.GlobalUsage >= d.GlobalLimit) {
		return false
	}
	if budget, _ := Amount(d.Budget); budget > 0 && c.Spent >= budget {
		return false
	}
	if len(d.EmployeeIDs) > 0 && !contains(d.EmployeeIDs, s.EmployeeID) {
		return false
	}
	if c.AssignmentExpires != nil && !s.Now.Before(*c.AssignmentExpires) {
		return false
	}
	if (d.Audience == "assigned" || d.Reward.Kind != "none" || d.Schedule.RelativeDays > 0 || nthRule(d) || d.UsagePeriod == "assignment") && !c.Entitled {
		return false
	}
	if d.Audience == "segment" {
		found := false
		for _, id := range d.SegmentIDs {
			found = found || f.Segments[id]
		}
		if !found {
			return false
		}
	}
	if !ScheduleAllows(d.Schedule, s.Start, s.End) {
		return false
	}
	for _, r := range d.Rules {
		if !ruleMatches(r, c, s) {
			return false
		}
	}
	if len(d.AnyOf) > 0 {
		some := false
		for _, g := range d.AnyOf {
			all := len(g) > 0
			for _, r := range g {
				all = all && ruleMatches(r, c, s)
			}
			some = some || all
		}
		if !some {
			return false
		}
	}
	return true
}
func ScheduleAllows(sc Schedule, start, end time.Time) bool {
	if start.IsZero() || end.IsZero() || !end.After(start) {
		return false
	}
	if sc.AppointmentFrom != nil && start.Before(*sc.AppointmentFrom) {
		return false
	}
	if sc.AppointmentUntil != nil && end.After(*sc.AppointmentUntil) {
		return false
	}
	start, end = start.In(Tehran), end.In(Tehran)
	if len(sc.Weekdays) > 0 && !contains(sc.Weekdays, int(start.Weekday())) {
		return false
	}
	if len(sc.Hours) > 0 {
		if dateOnly(start) != dateOnly(end) {
			return false
		}
		a, b := start.Hour()*60+start.Minute(), end.Hour()*60+end.Minute()
		fits := false
		for _, w := range sc.Hours {
			x, _ := clockMinutes(w.Start)
			y, _ := clockMinutes(w.End)
			fits = fits || (a >= x && b <= y)
		}
		if !fits {
			return false
		}
	}
	return true
}
func visitCount(f Facts, ids []string, monthly bool) int {
	if len(ids) == 0 {
		if monthly {
			return f.MonthCompleted
		}
		return f.Completed
	}
	// Facts contain a union count keyed by sorted service IDs as well as individual
	// counts; an appointment with two qualifying services still counts once.
	if monthly {
		return f.ServiceMonthCompleted[serviceKey(ids)]
	}
	return f.ServiceCompleted[serviceKey(ids)]
}
func serviceKey(ids []string) string {
	copyIDs := append([]string(nil), ids...)
	sort.Strings(copyIDs)
	out := ""
	for _, id := range copyIDs {
		out += id + ","
	}
	return out
}
func ruleMatches(r Rule, c Candidate, s Selection) bool {
	f := s.Facts
	switch r.Type {
	case "FIRST_COMPLETED_VISIT":
		return f.Completed == 0 && !f.ActiveFirstVisit
	case "FIRST_ONLINE_BOOKING":
		return s.Online && f.OnlineBookings == 0 && !f.ActiveFirstVisit
	case "RETURNING_CUSTOMER":
		return f.Completed > 0
	case "COMPLETED_VISIT_COUNT", "VISITS_WITHIN_PERIOD":
		n := visitCount(f, r.IDs, r.Period == "jalali_month" || r.Type == "VISITS_WITHIN_PERIOD")
		if r.Mode == "nth" {
			return (n+1)%r.Count == 0
		}
		return n >= r.Count && (r.Maximum == 0 || n <= r.Maximum)
	case "MINIMUM_SPEND":
		var n int64
		for _, l := range s.Lines {
			n += l.Price
		}
		a, _ := Amount(r.Amount)
		return n >= a
	case "TOTAL_HISTORICAL_SPEND":
		a, _ := Amount(r.Amount)
		return f.Spend >= a
	case "DAYS_SINCE_LAST_VISIT":
		return f.LastVisit != nil && !s.Now.Before(dateOnly(*f.LastVisit).AddDate(0, 0, r.Count))
	case "CUSTOMER_IN_SEGMENT":
		for _, id := range r.IDs {
			if f.Segments[id] {
				return true
			}
		}
		return false
	case "CUSTOMER_EXPLICITLY_ASSIGNED":
		return c.Entitled
	case "BIRTHDAY_WINDOW":
		return f.Birthday != nil && annualWindow(*f.Birthday, s.Now, r.Mode, false)
	case "ANNIVERSARY_WINDOW":
		return f.FirstVisit != nil && annualWindow(*f.FirstVisit, s.Now, r.Mode, true)
	case "SERVICE_INCLUDED":
		for _, l := range s.Lines {
			if contains(r.IDs, l.ID) {
				return true
			}
		}
		return false
	case "BUNDLE_SERVICES":
		for _, id := range r.IDs {
			found := false
			for _, l := range s.Lines {
				found = found || l.ID == id
			}
			if !found {
				return false
			}
		}
		return true
	case "EMPLOYEE_INCLUDED":
		return contains(r.IDs, s.EmployeeID)
	case "ADVANCE_BOOKING_DAYS":
		return !s.Start.Before(s.Now.AddDate(0, 0, r.Count))
	case "LAST_MINUTE_HOURS":
		return s.Start.After(s.Now) && !s.Start.After(s.Now.Add(time.Duration(r.Count)*time.Hour))
	case "APPOINTMENT_TOMORROW":
		return dateOnly(s.Start).Equal(dateOnly(s.Now).AddDate(0, 0, 1))
	case "ASSOCIATED_WITHIN_DAYS":
		return f.AssociatedAt != nil && s.Now.Before(f.AssociatedAt.AddDate(0, 0, r.Count))
	case "MAX_CAPACITY_PERCENT":
		return f.CapacityPercent < r.Count
	}
	return false
}
func hasRule(d Definition, typ string) bool {
	for _, g := range append([][]Rule{d.Rules}, d.AnyOf...) {
		for _, r := range g {
			if r.Type == typ {
				return true
			}
		}
	}
	return false
}
func calculate(c Candidate, s Selection) (int64, []PriceLine, int64) {
	d := c.Offer.Definition
	var subtotal int64
	eligible := map[string]bool{}
	for _, l := range s.Lines {
		if (len(d.ServiceIDs) == 0 || contains(d.ServiceIDs, l.ID)) && !contains(d.ExcludedServiceIDs, l.ID) {
			subtotal += l.Price
			eligible[l.ID] = true
		}
	}
	minimum, _ := Amount(d.Discount.Minimum)
	value, _ := Amount(d.Discount.Value)
	for _, tier := range d.Discount.Tiers {
		minimum, _ := Amount(tier.Minimum)
		if subtotal >= minimum {
			value, _ = Amount(tier.Value)
		}
	}
	cap, _ := Amount(d.Discount.Cap)
	budget, _ := Amount(d.Budget)
	if subtotal < minimum || subtotal == 0 {
		return 0, nil, 0
	}
	discount := value
	if d.Discount.Type == "percentage" {
		discount = ((subtotal*value + 500) / 1000) * 10
	}
	discount = min(discount, subtotal-subtotal%10)
	if cap > 0 {
		discount = min(discount, cap)
	}
	if budget > 0 {
		if discount > max(int64(0), budget-c.Spent) {
			return 0, nil, 0
		}
	}
	discount -= discount % 10
	if discount <= 0 {
		return 0, nil, 0
	}
	// Proportional line allocations, with stable-ID remainder distribution.
	// big.Int avoids an overflow when both price and fixed discount are large.
	allocations := map[string]int64{}
	remaining := discount
	ordered := append([]Line(nil), s.Lines...)
	sort.Slice(ordered, func(i, j int) bool { return ordered[i].ID < ordered[j].ID })
	for _, l := range ordered {
		if eligible[l.ID] {
			n := new(big.Int).Mul(big.NewInt(discount), big.NewInt(l.Price))
			n.Div(n, big.NewInt(subtotal*10))
			share := min(n.Int64()*10, l.Price-l.Price%10)
			allocations[l.ID] = share
			remaining -= share
		}
	}
	for _, l := range ordered {
		if !eligible[l.ID] {
			continue
		}
		take := min(remaining, ((l.Price-allocations[l.ID])/10)*10)
		allocations[l.ID] += take
		remaining -= take
	}
	// Sub-Toman line remainders cannot be consumed by whole-Toman discounts.
	discount -= remaining
	lines := make([]PriceLine, 0, len(s.Lines))
	var deposit int64
	for _, l := range s.Lines {
		net := l.Price - allocations[l.ID]
		lines = append(lines, PriceLine{l.ID, money(l.Price), money(allocations[l.ID]), money(net)})
		deposit += min(net, ((net*int64(l.DepositPercent)+500)/1000)*10)
	}
	return discount, lines, deposit
}
func Price(candidates []Candidate, s Selection) (Pricing, error) {
	p := Pricing{Eligible: []Choice{}, Lines: []PriceLine{}, Original: "0", Discount: "0", Total: "0", Deposit: "0"}
	var gross, deposit int64
	if len(s.Lines) == 0 || len(s.Lines) > 10 {
		return p, ErrInvalid
	}
	seen := map[string]bool{}
	for _, l := range s.Lines {
		if l.Price < 0 || l.Price > 100_000_000_000 || l.DepositPercent < 0 || l.DepositPercent > 100 || seen[l.ID] {
			return p, ErrInvalid
		}
		seen[l.ID] = true
		gross += l.Price
		deposit += min(l.Price, ((l.Price*int64(l.DepositPercent)+500)/1000)*10)
		p.Lines = append(p.Lines, PriceLine{l.ID, money(l.Price), "0", money(l.Price)})
	}
	p.Original, p.Total, p.Deposit = money(gross), money(gross), money(min(gross, deposit))
	var best *Candidate
	var bestAmount, bestDeposit int64
	var bestLines []PriceLine
	sort.Slice(candidates, func(i, j int) bool {
		a, b := candidates[i].Offer, candidates[j].Offer
		if a.Definition.Priority != b.Definition.Priority {
			return a.Definition.Priority > b.Definition.Priority
		}
		return a.ID < b.ID
	})
	for _, c := range candidates {
		if !Eligible(c, s) {
			continue
		}
		amount, lines, dep := calculate(c, s)
		if amount <= 0 {
			continue
		}
		p.Eligible = append(p.Eligible, Choice{c.Offer.ID, c.Offer.Definition.Name, money(amount)})
		chosen := s.SelectedOffer == c.Offer.ID
		if (s.SelectedOffer != "" && !chosen) || (s.SelectedOffer == "" && c.Offer.Definition.ManualSelection) {
			continue
		}
		if amount > bestAmount || chosen {
			copy := c
			best = &copy
			bestAmount, bestLines, bestDeposit = amount, lines, dep
		}
	}
	if s.SelectedOffer != "" && best == nil {
		return p, ErrChanged
	}
	if best != nil {
		p.Discount, p.Total, p.Deposit, p.Lines = money(bestAmount), money(gross-bestAmount), money(min(gross-bestAmount, bestDeposit)), bestLines
		p.Applied = &Snapshot{OfferID: best.Offer.ID, Version: best.Offer.Version, AssignmentID: best.AssignmentID, Definition: best.Offer.Definition, Discount: p.Discount, Lines: bestLines}
	}
	return p, nil
}
