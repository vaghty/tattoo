package offers

import (
	"testing"
	"time"
)

func preset(id string) Definition {
	for _, t := range Templates() {
		if t.ID == id {
			return t.Definition
		}
	}
	panic(id)
}
func selection() Selection {
	now := time.Date(2026, 10, 21, 9, 0, 0, 0, Tehran)
	return Selection{BusinessID: "biz", EmployeeID: "staff", Now: now, Start: now.Add(24 * time.Hour), End: now.Add(24*time.Hour + 30*time.Minute), Online: true, Lines: []Line{{"hair", 2_500_000, 20}, {"beard", 1_500_000, 10}, {"wash", 500_000, 0}}, Facts: Facts{Known: true, Segments: map[string]bool{}}}
}
func candidate(id, template string) Candidate {
	d := preset(template)
	d.Status = "active"
	return Candidate{Offer: Offer{ID: id, BusinessID: "biz", Version: 1, Definition: d}}
}
func TestPrivateOfferPartialPricingAndBestSelection(t *testing.T) {
	s := selection()
	private := candidate("private", "personal")
	private.Entitled = true
	private.Offer.Definition.ServiceIDs = []string{"hair"}
	first := candidate("first", "first_visit")
	first.Offer.Definition.Discount.Value = "10"
	p, e := Price([]Candidate{first, private}, s)
	if e != nil || p.Discount != "750000" || p.Total != "3750000" || p.Deposit != "500000" || p.Applied.OfferID != "private" {
		t.Fatal(p, e)
	}
	if p.Lines[0].Final != "1750000" || p.Lines[1].Discount != "0" || p.Lines[2].Discount != "0" {
		t.Fatal(p.Lines)
	}
	private.Entitled = false
	p, e = Price([]Candidate{private}, s)
	if e != nil || p.Applied != nil {
		t.Fatal("private offer leaked", p, e)
	}
	s.Facts.Known = false
	p, e = Price([]Candidate{first}, s)
	if e != nil || p.Applied != nil {
		t.Fatal("anonymous eligibility trusted", p, e)
	}
}
func TestCapsFixedAllocationBudgetAndDeterministicTies(t *testing.T) {
	s := selection()
	a := candidate("a", "first_visit")
	b := candidate("b", "first_visit")
	a.Offer.Definition.Discount = Discount{Type: "fixed", Value: "1000000", Cap: "800000", Minimum: "100000"}
	b.Offer.Definition = a.Offer.Definition
	p, e := Price([]Candidate{b, a}, s)
	if e != nil || p.Discount != "800000" || p.Applied.OfferID != "a" {
		t.Fatal(p, e)
	}
	var sum int64
	for _, l := range p.Lines {
		n, _ := Amount(l.Discount)
		net, _ := Amount(l.Final)
		gross, _ := Amount(l.Original)
		if net < 0 || gross-n != net {
			t.Fatal(l)
		}
		sum += n
	}
	if sum != 800000 {
		t.Fatal(sum)
	}
	b.Offer.Definition.Priority = 5
	p, _ = Price([]Candidate{a, b}, s)
	if p.Applied.OfferID != "b" {
		t.Fatal("unstable tie")
	}
	b.Offer.Definition.Budget = "200000"
	b.Spent = 100000
	p, _ = Price([]Candidate{b}, s)
	if p.Discount != "0" || p.Applied != nil {
		t.Fatal(p)
	}
	s.SelectedOffer = "missing"
	if _, e = Price([]Candidate{a}, s); e != ErrChanged {
		t.Fatal(e)
	}
	s = selection()
	s.Lines = []Line{{"large", 100_000_000_000, 100}, {"larger", 99_999_999_990, 100}}
	a.Offer.Definition.Discount = Discount{Type: "percentage", Value: "100", Cap: "0", Minimum: "0"}
	p, e = Price([]Candidate{a}, s)
	if e != nil || p.Total != "0" || p.Deposit != "0" {
		t.Fatal("large amount overflow", p, e)
	}
}
func TestRulesHistoryIdentityWindowsAndUsage(t *testing.T) {
	s := selection()
	c := candidate("first", "first_visit")
	if !Eligible(c, s) {
		t.Fatal("first customer denied")
	}
	s.Facts.Completed = 1
	if Eligible(c, s) {
		t.Fatal("returning got first visit")
	}
	s.Facts.Completed = 0
	s.Facts.ActiveFirstVisit = true
	if Eligible(c, s) {
		t.Fatal("first offer reused concurrently")
	}
	s.Facts.ActiveFirstVisit = false
	c.Usage = 1
	if Eligible(c, s) {
		t.Fatal("limit ignored")
	}
	c.Usage = 0
	c.Offer.Definition.EmployeeIDs = []string{"other"}
	if Eligible(c, s) {
		t.Fatal("employee ignored")
	}
	c = candidate("last", "last_minute")
	s.Start = s.Now.Add(25 * time.Hour)
	if Eligible(c, s) {
		t.Fatal("last minute window ignored")
	}
	s.Start = s.Now.Add(23 * time.Hour)
	s.End = s.Start.Add(30 * time.Minute)
	if !Eligible(c, s) {
		t.Fatal("valid last minute denied")
	}
	c = candidate("nth", "every_nth")
	c.Entitled = true
	s.Facts.Completed = 2
	if !Eligible(c, s) {
		t.Fatal("third visit denied")
	}
	s.Facts.Completed = 1
	if Eligible(c, s) {
		t.Fatal("second visit discounted")
	}
	c = candidate("first-online", "first_online")
	s.Online = false
	if Eligible(c, s) {
		t.Fatal("manual booking got online reward")
	}
	s.Online = true
	s.Facts.OnlineBookings = 1
	if Eligible(c, s) {
		t.Fatal("online history ignored")
	}
	c = candidate("birthday", "birthday")
	if Eligible(c, s) {
		t.Fatal("missing birthday accepted")
	}
	birthday := s.Now.AddDate(-25, 0, 0)
	s.Facts.Birthday = &birthday
	c.Entitled = true
	if !Eligible(c, s) {
		t.Fatal("birthday month denied")
	}
	c = candidate("expiry", "first_visit")
	expiry := s.Now
	c.Offer.Definition.Schedule.ExpiresAt = &expiry
	if Eligible(c, s) {
		t.Fatal("expiry boundary accepted")
	}
}
func TestScheduleWholeAppointmentAndORRules(t *testing.T) {
	s := selection()
	c := candidate("hours", "quiet_hours")
	c.Offer.Definition.Schedule.Weekdays = []int{int(s.Start.Weekday())}
	c.Offer.Definition.Schedule.Hours = []TimeWindow{{"09:00", "10:00"}}
	s.Start = dateOnly(s.Start).Add(9*time.Hour + 45*time.Minute)
	s.End = s.Start.Add(30 * time.Minute)
	if Eligible(c, s) {
		t.Fatal("crosses window")
	}
	s.Start = s.Start.Add(-15 * time.Minute)
	s.End = s.Start.Add(30 * time.Minute)
	if !Eligible(c, s) {
		t.Fatal("exact window end denied")
	}
	c.Offer.Definition.AnyOf = [][]Rule{{{Type: "COMPLETED_VISIT_COUNT", Count: 10}}, {{Type: "TOTAL_HISTORICAL_SPEND", Amount: "1000000"}}}
	s.Facts.Spend = 1000000
	if !Eligible(c, s) {
		t.Fatal("OR not evaluated")
	}
	s.Facts.Spend = 0
	if Eligible(c, s) {
		t.Fatal("OR bypass")
	}
}
func TestJalaliMonthBoundariesAndYearIdentity(t *testing.T) {
	cases := []struct{ date, start, end, key string }{{"2026-03-20", "2026-02-20", "2026-03-21", "1404-12"}, {"2026-03-21", "2026-03-21", "2026-04-21", "1405-01"}, {"2026-12-31", "2026-12-22", "2027-01-21", "1405-10"}, {"2027-01-01", "2026-12-22", "2027-01-21", "1405-10"}}
	for _, c := range cases {
		d, _ := time.ParseInLocation("2006-01-02", c.date, Tehran)
		a, b, k := Month(d)
		if a.Format("2006-01-02") != c.start || b.Format("2006-01-02") != c.end || k != c.key {
			t.Errorf("%s: %v %v %s", c.date, a, b, k)
		}
	}
}

func TestAnnualRewardWindowKeepsOneIssuanceAcrossNowruz(t *testing.T) {
	// Use a known Farvardin 1 birthday without assuming a Gregorian annual date.
	origin := time.Date(2025, 3, 21, 12, 0, 0, 0, Tehran)
	f := Facts{Birthday: &origin}
	d := preset("birthday")
	d.Rules[0].Mode = "week"
	for _, raw := range []string{"2026-03-20", "2026-03-21", "2026-03-24"} {
		now, _ := time.ParseInLocation("2006-01-02", raw, Tehran)
		if !annualWindow(origin, now, "week", false) || annualIssuance(d, f, now) != "annual:1405" {
			t.Fatalf("birthday week duplicated at year boundary: %s", raw)
		}
		if end := annualExpiry(d, f, now); end.Format("2006-01-02") != "2026-03-25" {
			t.Fatal("birthday-week expiry", raw, end)
		}
	}
	d.Rules[0].Mode = "month"
	now, _ := time.ParseInLocation("2006-01-02", "2026-03-21", Tehran)
	if end := annualExpiry(d, f, now); end.Format("2006-01-02") != "2026-04-21" {
		t.Fatal("birthday-month expiry", end)
	}
}
func TestStrictValidationAndTemplates(t *testing.T) {
	d := preset("personal")
	if e := d.Validate(); e != nil {
		t.Fatal(e)
	}
	for _, bad := range []string{"0", "101", "1.2", "-2", "1e2"} {
		d.Discount.Value = bad
		if d.Validate() == nil {
			t.Error("bad percent", bad)
		}
	}
	d = preset("first_visit")
	d.Rules = []Rule{{Type: "TRUST_CLIENT_VIP"}}
	if d.Validate() == nil {
		t.Fatal("unknown rule")
	}
	d = preset("first_visit")
	d.Visibility.Public = true
	d.Audience = "assigned"
	if d.Validate() == nil {
		t.Fatal("private exposure")
	}
	for _, tplate := range Templates() {
		if tplate.ID == "segment" {
			continue
		}
		if e := tplate.Definition.Validate(); e != nil {
			t.Errorf("template %s: %v", tplate.ID, e)
		}
	}
}
func TestTemplateActivationCompletenessAndTierPricing(t *testing.T) {
	now := time.Now()
	end := now.Add(7 * 24 * time.Hour)
	count := 0
	for _, tpl := range Templates() {
		if !tpl.Enabled {
			continue
		}
		d := tpl.Definition
		d.Status = "active"
		if tpl.NeedsDates || d.TemplateID == "grand_opening" {
			d.Schedule.StartsAt = &now
			d.Schedule.ExpiresAt = &end
		}
		if d.TemplateID == "empty_slot" {
			d.Schedule.AppointmentFrom = &now
			d.Schedule.AppointmentUntil = &end
		}
		if d.TemplateID == "new_service" || d.TemplateID == "service_loyalty" || d.TemplateID == "addon" {
			d.ServiceIDs = []string{"hair"}
		}
		if d.TemplateID == "bundle" || d.TemplateID == "addon" {
			d.Rules = append(d.Rules, Rule{Type: "BUNDLE_SERVICES", IDs: []string{"hair", "beard"}})
		}
		if d.Audience == "segment" {
			d.SegmentIDs = []string{"segment"}
		}
		if e := d.Validate(); e != nil {
			t.Errorf("template %s cannot publish: %v", tpl.ID, e)
		}
		count++
	}
	t.Logf("%d enabled template presets validated", count)
	s := selection()
	s.Lines = []Line{{ID: "hair", Price: 12_000_000}}
	c := candidate("tier", "spend_more")
	p, e := Price([]Candidate{c}, s)
	if e != nil || p.Discount != "1800000" {
		t.Fatal("tier threshold", p, e)
	}
}
