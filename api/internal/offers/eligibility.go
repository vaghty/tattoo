package offers

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"vaghty.com/barbers/internal/identity"
)

// CustomerContact uses verified account data, never a caller-supplied phone or
// CRM identity. Contact keys and realm login keys have different HMAC purposes.
func (s Store) CustomerContact(ctx context.Context, q Query, customer int64) ([]byte, error) {
	var encrypted []byte
	if e := q.QueryRow(ctx, `SELECT phone_cipher FROM customers WHERE id=$1`, customer).Scan(&encrypted); e == pgx.ErrNoRows {
		return nil, ErrMissing
	} else if e != nil {
		return nil, e
	}
	phone, e := s.Identity.ReadContact(encrypted)
	if e != nil {
		return nil, e
	}
	key, _, e := s.Identity.ProtectContact(phone)
	return key, e
}
func (s Store) ClientForCustomer(ctx context.Context, q Query, biz string, customer int64) (string, error) {
	key, e := s.CustomerContact(ctx, q, customer)
	if e != nil {
		return "", e
	}
	var id string
	e = q.QueryRow(ctx, `SELECT id FROM shop_clients WHERE business_id=$1 AND phone_key=$2 AND NOT archived`, biz, key).Scan(&id)
	if e == pgx.ErrNoRows {
		return "", nil
	}
	return id, e
}
func loadOffers(ctx context.Context, q Query, biz string, now time.Time) ([]Offer, error) {
	controls, e := Configuration(ctx, q)
	if e != nil {
		return nil, e
	}
	rows, e := q.Query(ctx, `SELECT `+offerColumns+` FROM offers WHERE business_id=$1 AND status='active' AND (starts_at IS NULL OR starts_at<=$2) AND (expires_at IS NULL OR expires_at>$2) AND EXISTS(SELECT 1 FROM offer_controls WHERE singleton AND enabled) AND COALESCE((SELECT enabled FROM offer_template_settings t WHERE t.template_id=offers.template_id),true) ORDER BY id LIMIT 200`, biz, now)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []Offer{}
	for rows.Next() {
		o, e := scanOffer(rows)
		if e != nil {
			return nil, e
		}
		value, _ := Amount(o.Definition.Discount.Value)
		allowed := controls.Enabled && (o.Definition.Discount.Type != "fixed" || controls.FixedEnabled) && (o.Definition.Discount.Type != "percentage" || value <= int64(controls.MaxPercentage))
		if o.Definition.Discount.Type == "percentage" {
			for _, tier := range o.Definition.Discount.Tiers {
				v, _ := Amount(tier.Value)
				allowed = allowed && v <= int64(controls.MaxPercentage)
			}
		}
		if !allowed {
			continue
		}
		out = append(out, o)
	}
	return out, rows.Err()
}
func (s Store) Facts(ctx context.Context, q Query, biz, client string, customer int64, now time.Time, exclude string, offers []Offer) (Facts, error) {
	f := Facts{Known: customer > 0 || client != "", ClientID: client, CustomerID: customer, Segments: map[string]bool{}, ServiceCompleted: map[string]int{}, ServiceMonthCompleted: map[string]int{}}
	if !f.Known {
		return f, nil
	}
	begin, end, _ := Month(now)
	e := q.QueryRow(ctx, `SELECT count(*) FILTER(WHERE status='completed'),count(*) FILTER(WHERE status='completed' AND completed_at>=$3 AND completed_at<$4),COALESCE(sum(collected_rial) FILTER(WHERE status='completed'),0)::bigint,min(starts_at) FILTER(WHERE status='completed'),max(starts_at) FILTER(WHERE status='completed'),count(*) FILTER(WHERE customer_id IS NOT NULL AND status IN ('confirmed','in_progress','completed')) FROM appointments WHERE business_id=$1 AND (client_id=$2 OR ($6::bigint>0 AND customer_id=$6)) AND payment_mode<>'mock' AND id<>$5`, biz, client, begin, end, exclude, customer).Scan(&f.Completed, &f.MonthCompleted, &f.Spend, &f.FirstVisit, &f.LastVisit, &f.OnlineBookings)
	if e != nil {
		return f, e
	}
	if client != "" {
		if e = q.QueryRow(ctx, `SELECT contact_created_at,archived FROM shop_clients WHERE business_id=$1 AND id=$2`, biz, client).Scan(&f.AssociatedAt, &f.Archived); e == pgx.ErrNoRows {
			return f, ErrUnavailable
		} else if e != nil {
			return f, e
		}
	}
	if customer > 0 {
		e = q.QueryRow(ctx, `SELECT birthday FROM offer_customer_preferences WHERE customer_id=$1`, customer).Scan(&f.Birthday)
		if e != nil && e != pgx.ErrNoRows {
			return f, e
		}
		if client == "" {
			var created time.Time
			if e = q.QueryRow(ctx, `SELECT created_at FROM customers WHERE id=$1`, customer).Scan(&created); e != nil {
				return f, e
			}
			f.AssociatedAt = &created
		}
	}
	rows, e := q.Query(ctx, `SELECT segment_id FROM offer_segment_members WHERE business_id=$1 AND client_id=$2`, biz, client)
	if e != nil {
		return f, e
	}
	for rows.Next() {
		var id string
		if e = rows.Scan(&id); e != nil {
			rows.Close()
			return f, e
		}
		f.Segments[id] = true
	}
	e = rows.Err()
	rows.Close()
	if e != nil {
		return f, e
	}
	e = q.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM offer_redemptions r JOIN appointments a ON a.id=r.booking_id WHERE r.business_id=$1 AND r.client_id=$2 AND a.id<>$3 AND r.state IN ('reserved','redeemed','completed','cancelled') AND (a.status<>'held' OR a.hold_expires_at>clock_timestamp()) AND (r.snapshot->'definition'->'rules' @> '[{"type":"FIRST_COMPLETED_VISIT"}]'::jsonb OR r.snapshot->'definition'->'rules' @> '[{"type":"FIRST_ONLINE_BOOKING"}]'::jsonb))`, biz, client, exclude).Scan(&f.ActiveFirstVisit)
	if e != nil {
		return f, e
	}
	groups := map[string][]string{}
	for _, o := range offers {
		d := o.Definition
		if len(d.ServiceIDs) > 0 {
			groups[serviceKey(d.ServiceIDs)] = d.ServiceIDs
		}
		for _, g := range append([][]Rule{d.Rules}, d.AnyOf...) {
			for _, r := range g {
				if (r.Type == "COMPLETED_VISIT_COUNT" || r.Type == "VISITS_WITHIN_PERIOD") && len(r.IDs) > 0 {
					groups[serviceKey(r.IDs)] = r.IDs
				}
			}
		}
	}
	if len(groups) > 0 {
		raw, _ := json.Marshal(groups)
		rows, e = q.Query(ctx, `SELECT g.key,count(a.id),count(a.id) FILTER(WHERE a.completed_at>=$3 AND a.completed_at<$4) FROM jsonb_each($5::jsonb) g LEFT JOIN appointments a ON a.business_id=$1 AND (a.client_id=$2 OR ($7::bigint>0 AND a.customer_id=$7)) AND a.status='completed' AND a.payment_mode<>'mock' AND a.id<>$6 AND EXISTS(SELECT 1 FROM jsonb_array_elements(a.services) svc WHERE g.value ? (svc->>'id')) GROUP BY g.key`, biz, client, begin, end, raw, exclude, customer)
		if e != nil {
			return f, e
		}
		for rows.Next() {
			var key string
			var total, month int
			if e = rows.Scan(&key, &total, &month); e != nil {
				rows.Close()
				return f, e
			}
			f.ServiceCompleted[key] = total
			f.ServiceMonthCompleted[key] = month
		}
		e = rows.Err()
		rows.Close()
		if e != nil {
			return f, e
		}
	}
	return f, nil
}

type usage struct {
	client, global, monthly int
	spent                   int64
}

func candidates(ctx context.Context, q Query, biz, client string, now time.Time, exclude string, list []Offer, customerIDs ...int64) ([]Candidate, error) {
	customer := int64(0)
	if len(customerIDs) > 0 {
		customer = customerIDs[0]
	}
	monthStart, monthEnd, _ := Month(now)
	// One aggregate for all offers, ignoring abandoned holds even before cleanup.
	rows, e := q.Query(ctx, `SELECT r.offer_id,count(*) FILTER(WHERE r.client_id=$2 OR ($6::bigint>0 AND a.customer_id=$6)),count(*),COALESCE(sum(r.discount_rial),0)::bigint,count(*) FILTER(WHERE (r.client_id=$2 OR ($6::bigint>0 AND a.customer_id=$6)) AND r.created_at>=$4 AND r.created_at<$5) FROM offer_redemptions r JOIN appointments a ON a.id=r.booking_id WHERE r.business_id=$1 AND r.booking_id<>$3 AND r.state IN ('reserved','redeemed','completed','cancelled') AND (a.status<>'held' OR a.hold_expires_at>clock_timestamp()) GROUP BY r.offer_id`, biz, client, exclude, monthStart, monthEnd, customer)
	if e != nil {
		return nil, e
	}
	usageByID := map[string]usage{}
	for rows.Next() {
		var id string
		var u usage
		if e = rows.Scan(&id, &u.client, &u.global, &u.spent, &u.monthly); e != nil {
			rows.Close()
			return nil, e
		}
		usageByID[id] = u
	}
	e = rows.Err()
	rows.Close()
	if e != nil {
		return nil, e
	}
	type entitlement struct {
		id      string
		expires *time.Time
		used    int
	}
	entitlements := map[string]entitlement{}
	rows, e = q.Query(ctx, `SELECT a.offer_id,a.id,a.expires_at,(SELECT count(*) FROM offer_redemptions r JOIN appointments b ON b.id=r.booking_id WHERE r.assignment_id=a.id AND r.booking_id<>$4 AND r.state IN ('reserved','redeemed','completed','cancelled') AND (b.status<>'held' OR b.hold_expires_at>clock_timestamp())) FROM offer_assignments a WHERE a.business_id=$1 AND a.client_id=$2 AND a.contact_key=(SELECT phone_key FROM shop_clients WHERE business_id=$1 AND id=$2) AND a.revoked_at IS NULL AND a.available_at<=$3 AND (a.expires_at IS NULL OR a.expires_at>$3) AND (a.kind<>'reward' OR NOT EXISTS(SELECT 1 FROM offer_redemptions r JOIN appointments b ON b.id=r.booking_id WHERE r.assignment_id=a.id AND r.booking_id<>$4 AND r.state IN ('reserved','redeemed','completed','cancelled') AND (b.status<>'held' OR b.hold_expires_at>clock_timestamp()))) ORDER BY a.expires_at ASC NULLS LAST,a.id`, biz, client, now, exclude)
	if e != nil {
		return nil, e
	}
	for rows.Next() {
		var id string
		var ent entitlement
		if e = rows.Scan(&id, &ent.id, &ent.expires, &ent.used); e != nil {
			rows.Close()
			return nil, e
		}
		if _, ok := entitlements[id]; !ok {
			entitlements[id] = ent
		}
	}
	e = rows.Err()
	rows.Close()
	if e != nil {
		return nil, e
	}
	out := make([]Candidate, 0, len(list))
	for _, o := range list {
		u := usageByID[o.ID]
		ent, ok := entitlements[o.ID]
		used := u.client
		if o.Definition.UsagePeriod == "jalali_month" {
			used = u.monthly
		}
		if o.Definition.UsagePeriod == "assignment" {
			used = ent.used
		}
		if o.Definition.Reward.Kind != "none" {
			used = 0
		}
		out = append(out, Candidate{Offer: o, AssignmentID: ent.id, AssignmentExpires: ent.expires, Entitled: ok, Usage: used, GlobalUsage: u.global, Spent: u.spent})
	}
	return out, nil
}

// Synchronize entitlements from actual completions. Stable issuance keys make
// completion replay, several devices and periodic jobs converge to one reward.
func syncEntitlements(ctx context.Context, q Query, biz, client string, f Facts, list []Offer, now time.Time) error {
	if client == "" || f.Archived {
		return nil
	}
	_, monthEnd, period := Month(now)
	for _, o := range list {
		d := o.Definition
		if d.Audience == "assigned" {
			continue
		}
		kind, key := "automatic", "automatic"
		qualified := true
		n := visitCount(f, d.ServiceIDs, d.Reward.Kind == "monthly")
		switch d.Reward.Kind {
		case "monthly", "visits":
			if n < d.Reward.Count {
				continue
			}
			threshold := 1
			if d.Reward.Repeat {
				threshold = n / d.Reward.Count
			}
			kind = "reward"
			key = fmt.Sprintf("visits:%d", threshold)
			if d.Reward.Kind == "monthly" {
				key = fmt.Sprintf("month:%s:%d", period, threshold)
			}
		case "spend":
			amount, _ := Amount(d.Reward.Amount)
			if f.Spend < amount {
				continue
			}
			threshold := int64(1)
			if d.Reward.Repeat {
				threshold = f.Spend / amount
			}
			kind = "reward"
			key = fmt.Sprintf("spend:%d", threshold)
		case "follow_up":
			if f.LastVisit == nil {
				continue
			}
			kind = "reward"
			key = "follow:" + f.LastVisit.UTC().Format(time.RFC3339Nano)
		default:
			if d.Visibility.Public && d.Schedule.RelativeDays == 0 && !nthRule(d) && !d.Notify {
				continue
			}
			// Target-only conditions are evaluated without inventing a selected service
			// or time. Selection-dependent conditions remain checked at quote time.
			for _, r := range d.Rules {
				switch r.Type {
				case "BIRTHDAY_WINDOW", "ANNIVERSARY_WINDOW", "DAYS_SINCE_LAST_VISIT", "COMPLETED_VISIT_COUNT", "TOTAL_HISTORICAL_SPEND", "ASSOCIATED_WITHIN_DAYS", "RETURNING_CUSTOMER", "FIRST_COMPLETED_VISIT", "FIRST_ONLINE_BOOKING", "CUSTOMER_IN_SEGMENT":
					qualified = qualified && ruleMatches(r, Candidate{Entitled: true}, Selection{Now: now, Facts: f})
				case "CUSTOMER_EXPLICITLY_ASSIGNED":
					qualified = false
				}
			}
			if !qualified {
				continue
			}
			if nthRule(d) {
				kind = "reward"
				key = "nth"
				for i, r := range d.Rules {
					if r.Type == "COMPLETED_VISIT_COUNT" && r.Mode == "nth" {
						key += fmt.Sprintf(":%d:%d", i, visitCount(f, r.IDs, r.Period == "jalali_month")+1)
						if r.Period == "jalali_month" {
							key += ":" + period
						}
					}
				}
			}
			if hasRule(d, "BIRTHDAY_WINDOW") || hasRule(d, "ANNIVERSARY_WINDOW") {
				key = annualIssuance(d, f, now)
				end := annualExpiry(d, f, now)
				if d.Schedule.ExpiresAt == nil || end.Before(*d.Schedule.ExpiresAt) {
					d.Schedule.ExpiresAt = &end
				}
			}
			if hasRule(d, "DAYS_SINCE_LAST_VISIT") && f.LastVisit != nil {
				key = "inactive:" + f.LastVisit.UTC().Format(time.RFC3339Nano)
			}
		}
		if !audienceMatches(Candidate{Offer: o, Entitled: true}, f, now) {
			continue
		}
		if d.Audience == "segment" {
			ok := false
			for _, id := range d.SegmentIDs {
				ok = ok || f.Segments[id]
			}
			if !ok {
				continue
			}
		}
		if d.TemplateID == "comeback" {
			if d.Schedule.ExpiresAt == nil || monthEnd.Before(*d.Schedule.ExpiresAt) {
				d.Schedule.ExpiresAt = &monthEnd
			}
			key = "comeback:" + period
		}
		if e := assign(ctx, q, biz, o.ID, d, []string{client}, now, kind, key); e != nil {
			return e
		}
	}
	return nil
}
func (s Store) Evaluate(ctx context.Context, q Query, sel Selection, client string, customer int64, exclude string) (Pricing, Facts, error) {
	list, e := loadOffers(ctx, q, sel.BusinessID, sel.Now)
	if e != nil {
		return Pricing{}, Facts{}, e
	}
	if client == "" && customer > 0 {
		client, e = s.ClientForCustomer(ctx, q, sel.BusinessID, customer)
		if e != nil {
			return Pricing{}, Facts{}, e
		}
	}
	f, e := s.Facts(ctx, q, sel.BusinessID, client, customer, sel.Now, exclude, list)
	if e != nil {
		return Pricing{}, f, e
	}
	if e = syncEntitlements(ctx, q, sel.BusinessID, client, f, list, sel.Now); e != nil {
		return Pricing{}, f, e
	}
	cs, e := candidates(ctx, q, sel.BusinessID, client, sel.Now, exclude, list, customer)
	if e != nil {
		return Pricing{}, f, e
	}
	sel.Facts = f
	needsCapacity := false
	for _, o := range list {
		needsCapacity = needsCapacity || hasRule(o.Definition, "MAX_CAPACITY_PERCENT")
	}
	if needsCapacity {
		var occupied, working int
		day := dateOnly(sel.Start)
		e = q.QueryRow(ctx, `SELECT COALESCE(sum(EXTRACT(epoch FROM (LEAST(ends_at,$3)-GREATEST(starts_at,$2)))/60),0)::int FROM appointments WHERE business_id=$1 AND starts_at<$3 AND ends_at>$2 AND id<>$4 AND status IN ('held','confirmed','in_progress','completed') AND (status<>'held' OR hold_expires_at>clock_timestamp())`, sel.BusinessID, day, day.AddDate(0, 0, 1), exclude).Scan(&occupied)
		if e != nil {
			return Pricing{}, f, e
		}
		var raw []byte
		if e = q.QueryRow(ctx, `SELECT document FROM businesses WHERE id=$1`, sel.BusinessID).Scan(&raw); e != nil {
			return Pricing{}, f, e
		}
		var doc struct {
			Week []struct {
				Day       int          `json:"day"`
				Intervals []TimeWindow `json:"intervals"`
			} `json:"week"`
			Exceptions []struct {
				Date      string       `json:"date"`
				Intervals []TimeWindow `json:"intervals"`
			} `json:"exceptions"`
		}
		if e = json.Unmarshal(raw, &doc); e != nil {
			return Pricing{}, f, e
		}
		var intervals []TimeWindow
		for _, d := range doc.Week {
			if d.Day == int(day.Weekday()) {
				intervals = d.Intervals
			}
		}
		for _, d := range doc.Exceptions {
			if d.Date == day.Format("2006-01-02") {
				intervals = d.Intervals
			}
		}
		for _, w := range intervals {
			a, _ := clockMinutes(w.Start)
			b, _ := clockMinutes(w.End)
			working += b - a
		}
		sel.Facts.CapacityPercent = 100
		if working > 0 {
			sel.Facts.CapacityPercent = min(100, occupied*100/working)
		}
	}
	p, e := Price(cs, sel)
	return p, f, e
}

// IssueForClient is called inside the appointment completion transaction.
func (s Store) IssueForClient(ctx context.Context, q Query, biz, client string) error {
	var now time.Time
	if e := q.QueryRow(ctx, `SELECT clock_timestamp()`).Scan(&now); e != nil {
		return e
	}
	list, e := loadOffers(ctx, q, biz, now)
	if e != nil {
		return e
	}
	f, e := s.Facts(ctx, q, biz, client, 0, now, "", list)
	if e != nil {
		return e
	}
	return syncEntitlements(ctx, q, biz, client, f, list, now)
}

// ensureCustomerClient associates the verified phone with this provider before
// personalized quoting. Archived contacts keep the existing booking restriction.
func (s Store) EnsureCustomerClient(ctx context.Context, q Query, biz string, customer int64) (string, error) {
	key, e := s.CustomerContact(ctx, q, customer)
	if e != nil {
		return "", e
	}
	var existing string
	var archived bool
	e = q.QueryRow(ctx, `SELECT id,archived FROM shop_clients WHERE business_id=$1 AND phone_key=$2`, biz, key).Scan(&existing, &archived)
	if e == nil {
		if archived {
			return "", ErrUnavailable
		}
		return existing, nil
	}
	if e != pgx.ErrNoRows {
		return "", e
	}
	var name string
	var encrypted []byte
	if e = q.QueryRow(ctx, `SELECT name,phone_cipher FROM customers WHERE id=$1`, customer).Scan(&name, &encrypted); e != nil {
		return "", e
	}
	if name == "" {
		name = "مشتری"
	}
	id := identity.NewID("cli")
	e = q.QueryRow(ctx, `INSERT INTO shop_clients(id,business_id,name,phone_key,phone_cipher) VALUES($1,$2,$3,$4,$5) ON CONFLICT(business_id,phone_key) DO NOTHING RETURNING id`, id, biz, name, key, encrypted).Scan(&id)
	if e == pgx.ErrNoRows {
		e = q.QueryRow(ctx, `SELECT id FROM shop_clients WHERE business_id=$1 AND phone_key=$2`, biz, key).Scan(&id)
	}
	if e != nil {
		return "", e
	}
	if e = q.QueryRow(ctx, `SELECT archived FROM shop_clients WHERE business_id=$1 AND id=$2`, biz, id).Scan(&archived); e != nil {
		return "", e
	}
	if archived {
		return "", ErrUnavailable
	}
	return id, nil
}
