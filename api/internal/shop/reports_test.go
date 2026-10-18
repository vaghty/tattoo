package shop

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"vaghty.com/barbers/internal/identity"
)

func insertReportAppointment(t *testing.T, s Store, business, client string, start time.Time, status, price, online, offline string, customer *int64, payment string) string {
	t.Helper()
	id := identity.NewID("apt")
	services, _ := json.Marshal([]Service{{ID: "service-report", Name: "کوتاهی", Price: price, Duration: 30}})
	_, err := s.DB.Exec(context.Background(), `INSERT INTO appointments(id,business_id,client_id,service_id,service_name,price_rial,starts_at,ends_at,status,services,online_rial,offline_rial,collected_rial,customer_id,payment_status,completed_at) VALUES($1,$2,$3,'service-report','کوتاهی',$4,$5,$6,$7,$8,$9,$10,$9::bigint+$10::bigint,$11,$12,CASE WHEN $7='completed' THEN $6::timestamptz ELSE NULL END)`, id, business, client, price, start, start.Add(30*time.Minute), status, services, online, offline, customer, payment)
	if err != nil {
		t.Fatal(err)
	}
	return id
}
func TestReportRange(t *testing.T) {
	now := time.Date(2026, 10, 17, 21, 0, 0, 0, time.UTC)
	start, end, err := reportRange("", "", now)
	if err != nil || start.Format("2006-01-02") != "2026-09-19" || end.Format("2006-01-02") != "2026-10-19" {
		t.Fatal(start, end, err)
	}
	for _, pair := range [][2]string{{"2026-01-01", "2027-01-01"}, {"2026-04-01", "2026-04-01"}} {
		if _, _, err := reportRange(pair[0], pair[1], now); err != nil {
			t.Fatal(pair, err)
		}
	}
	for _, pair := range [][2]string{{"2026-01-01", "2027-01-02"}, {"2026-02-30", "2026-03-01"}, {"2026-02-02", "2026-02-01"}, {"", "2026-01-01"}, {"2026-01-01", ""}} {
		if _, _, err := reportRange(pair[0], pair[1], now); err == nil {
			t.Fatal("invalid range accepted", pair)
		}
	}
}
func TestBusinessReportCohortsExactReceiptsAndIsolation(t *testing.T) {
	s, actor := fixture(t)
	_, other := fixture(t)
	w := saveWorkspace(t, s, actor, false)
	otherW := saveWorkspace(t, s, other, false)
	c := client(t, s, actor)
	otherC := client(t, s, other)
	ctx := context.Background()
	result, err := s.SaveClient(ctx, actor, identity.NewID("key"), Client{Name: "مشتری دوم", Phone: "09121234568"})
	c2 := decode[map[string]string](t, result, err)["id"]
	phone := fmt.Sprintf("+989%09d", time.Now().UnixNano()%1000000000)
	challenge, err := s.Identity.Request(ctx, "customer", phone, phone)
	if err != nil {
		t.Fatal(err)
	}
	customer, err := s.Identity.Verify(ctx, "customer", challenge.ID, "123456")
	if err != nil {
		t.Fatal(err)
	}
	start := time.Date(2026, 9, 1, 0, 0, 0, 0, Tehran)
	insertReportAppointment(t, s, w.ID, c.ID, start.Add(-time.Hour), "completed", "1000000", "0", "1000000", nil, "none")
	insertReportAppointment(t, s, w.ID, c.ID, start, "completed", "1000000", "100000", "300000", &customer.Principal, "paid")
	insertReportAppointment(t, s, w.ID, c2, start.Add(time.Hour), "completed", "2000000", "0", "1500000", nil, "none")
	insertReportAppointment(t, s, w.ID, c.ID, start.Add(2*time.Hour), "confirmed", "3000000", "0", "0", nil, "none")
	insertReportAppointment(t, s, w.ID, c.ID, start.Add(3*time.Hour), "cancelled", "9000000", "100000", "0", &customer.Principal, "paid")
	insertReportAppointment(t, s, w.ID, c.ID, start.Add(4*time.Hour), "cancelled", "8000000", "0", "0", &customer.Principal, "pending")
	insertReportAppointment(t, s, w.ID, c.ID, start.AddDate(0, 0, 2), "completed", "1000000", "0", "1000000", nil, "none")
	insertReportAppointment(t, s, otherW.ID, otherC.ID, start, "completed", "99000000", "0", "99000000", nil, "none")
	// Neither a prior simulated visit nor an in-range simulated receipt may
	// change real counts, service selections, money or new/returning cohorts.
	for _, at := range []time.Time{start.Add(-2 * time.Hour), start.Add(5 * time.Hour)} {
		id := insertReportAppointment(t, s, w.ID, c2, at, "completed", "7000000", "0", "7000000", nil, "simulated_succeeded")
		if _, err = s.DB.Exec(ctx, `UPDATE appointments SET payment_mode='mock' WHERE id=$1`, id); err != nil {
			t.Fatal(err)
		}
	}
	report, err := s.Report(ctx, actor, "2026-09-01", "2026-09-02")
	if err != nil {
		t.Fatal(err)
	}
	want := ReportTotals{Appointments: 3, Completed: 2, Cancelled: 1, OnlineBookings: 1, ManualBookings: 2, ScheduledMinutes: 90, ScheduledValue: "6000000", RecordedReceipts: "1900000", OnlineReceipts: "100000", OfflineReceipts: "1800000", CompletedOutstanding: "1100000"}
	if report.Summary != want {
		t.Fatalf("totals %+v want %+v", report.Summary, want)
	}
	if report.CompletedClients != 2 || report.NewClients != 1 || report.ReturningClients != 1 || len(report.Days) != 2 || report.Days[1].RecordedReceipts != "0" || report.Days[0].ReportTotals != want {
		t.Fatal("cohorts/day zero filling", report)
	}
	if len(report.Services) != 1 || report.Services[0].CompletedSelections != 2 || report.Timezone != "Asia/Tehran" || report.Basis != "appointment_start_date" {
		t.Fatal(report)
	}
	detail, err := s.ClientDetail(ctx, actor, c2)
	if err != nil || detail.CompletedAppointments != 1 || detail.RecordedReceipts != "1500000" || detail.LastVisit == nil || !detail.LastVisit.Equal(start.Add(time.Hour)) {
		t.Fatal("mock inflated client summary", detail, err)
	}
	history, err := s.ClientAppointments(ctx, actor, c2, "")
	if err != nil || len(history.Items) != 3 || history.Items[0].PaymentMode != "mock" {
		t.Fatal("labelled mock history disappeared", history, err)
	}
	empty, err := s.Report(ctx, actor, "2025-01-01", "2025-01-03")
	if err != nil || len(empty.Days) != 3 || empty.Summary != emptyReportTotals() || len(empty.Services) != 0 {
		t.Fatal(empty, err)
	}
}

func TestBusinessReportLateCollectionsAndArchivedServiceSnapshots(t *testing.T) {
	s, actor := fixture(t)
	w := saveWorkspace(t, s, actor, false)
	c := client(t, s, actor)
	ctx := context.Background()
	start := time.Date(2026, 9, 1, 9, 0, 0, 0, Tehran)
	id := insertReportAppointment(t, s, w.ID, c.ID, start, "completed", "3000000", "0", "1000000", nil, "none")
	services, _ := json.Marshal([]Service{{ID: "retired-service", Name: "نام قدیمی خدمت بایگانی", Price: "1000000", Duration: 10, Archived: true}, {ID: "second-service", Name: "خدمت دوم", Price: "2000000", Duration: 20}})
	if _, err := s.DB.Exec(ctx, `UPDATE appointments SET services=$2 WHERE id=$1`, id, services); err != nil {
		t.Fatal(err)
	}
	before, err := s.Report(ctx, actor, "2026-09-01", "2026-09-01")
	if err != nil || before.Summary.RecordedReceipts != "1000000" || before.Summary.Completed != 1 || len(before.Services) != 2 {
		t.Fatal(before, err)
	}
	for _, service := range before.Services {
		if service.CompletedSelections != 1 {
			t.Fatal("multiple selected services duplicated appointments", before)
		}
	}
	if before.Services[0].ID != "retired-service" || before.Services[0].Name != "نام قدیمی خدمت بایگانی" {
		t.Fatal("historical archived service name lost", before.Services)
	}
	// A collection recorded later changes the original service-date cohort,
	// without moving the receipt into the day on which the report was refreshed.
	if _, err = s.DB.Exec(ctx, `UPDATE appointments SET offline_rial=2500000,collected_rial=2500000 WHERE id=$1`, id); err != nil {
		t.Fatal(err)
	}
	after, err := s.Report(ctx, actor, "2026-09-01", "2026-09-01")
	if err != nil || after.Summary.RecordedReceipts != "2500000" || after.Summary.CompletedOutstanding != "500000" || after.Summary.Appointments != 1 || after.Days[0].RecordedReceipts != "2500000" {
		t.Fatal("late collection arithmetic", after, err)
	}
	later, err := s.Report(ctx, actor, "2026-10-01", "2026-10-31")
	if err != nil || later.Summary.RecordedReceipts != "0" {
		t.Fatal("service cohort became cashflow", later, err)
	}
}
