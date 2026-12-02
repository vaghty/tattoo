package shop

import (
	"context"
	"encoding/json"
	"strconv"
	"time"
)

type AppointmentHistoryFilter struct {
	Query  string
	Status string
	From   string
	To     string
	Cursor string
}

// AppointmentHistory lists the owner's recorded bookings before applying the
// page boundary. Pending and abandoned holds use the existing CRM definition.
func (s Store) AppointmentHistory(ctx context.Context, actor int64, in AppointmentHistoryFilter) (ClientHistory, error) {
	out := ClientHistory{Items: []ClientHistoryItem{}}
	if !validText(in.Query, 100, false) {
		return out, ErrInvalid
	}
	switch in.Status {
	case "", "confirmed", "in_progress", "completed", "cancelled":
	default:
		return out, ErrInvalid
	}
	from, err := historyDate(in.From)
	if err != nil {
		return out, err
	}
	to, err := historyDate(in.To)
	if err != nil || from != nil && to != nil && to.Before(*from) {
		return out, ErrInvalid
	}
	query := normalizeClientQuery(in.Query)
	filter, _ := json.Marshal([]string{query, in.Status, in.From, in.To})
	scope := s.historyScope(actor, "appointments:"+string(filter))
	after, err := s.decodeHistoryCursor(in.Cursor, scope)
	if err != nil {
		return out, err
	}
	statement := appointmentHistorySelect + ` AND a.business_id=(SELECT id FROM businesses WHERE owner_id=$1)`
	args := []any{actor}
	bind := func(value any) string {
		args = append(args, value)
		return "$" + strconv.Itoa(len(args))
	}
	if in.Status != "" {
		statement += " AND a.status=" + bind(in.Status)
	}
	if from != nil {
		statement += " AND a.starts_at>=" + bind(*from)
	}
	if to != nil {
		// During Tehran's historic spring time change the selected day began at
		// 01:00. Construct the following midnight from its civil date.
		nextDay := time.Date(to.Year(), to.Month(), to.Day()+1, 0, 0, 0, 0, Tehran)
		statement += " AND a.starts_at<" + bind(nextDay)
	}
	if query != "" {
		needle, foldFrom, foldTo := bind(query), bind(clientFoldFrom), bind(clientFoldTo)
		match := func(field string) string {
			return "strpos(lower(regexp_replace(translate(" + field + ", " + foldFrom + ", " + foldTo + "), '[[:space:]]+', ' ', 'g')), " + needle + ")>0"
		}
		statement += " AND (" + match("c.name") + " OR " + match("a.service_name") + " OR lower(a.id)=" + needle +
			" OR EXISTS (SELECT 1 FROM jsonb_array_elements(a.services) service WHERE " + match("service->>'name'") + "))"
	}
	if in.Cursor != "" {
		statement += " AND (a.starts_at,a.id)<(" + bind(after.Start) + "," + bind(after.ID) + ")"
	}
	return s.readAppointmentHistory(ctx, s.DB, scope, statement, args)
}

func historyDate(value string) (*time.Time, error) {
	if value == "" {
		return nil, nil
	}
	date, err := parseDate(value)
	return &date, err
}
