package money

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"testing"
	"time"

	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/shop"
	"vaghty.com/barbers/internal/sms"
)

// Exercise the real wallet path: cancellation changes payment_status to refunded
// through migration 012, not through a fabricated appointment/payment fixture.
func TestPaidCancellationProviderHistory(t *testing.T) {
	for _, by := range []string{"customer", "provider"} {
		t.Run(by, func(t *testing.T) {
			s, customer, provider, business := fixture(t)
			_, otherCustomer, otherProvider, _ := fixture(t)
			ctx := context.Background()
			identityService, err := identity.New(s.DB, bytes.Repeat([]byte{71}, 32), sms.TestSender{})
			if err != nil {
				t.Fatal(err)
			}
			_, phoneCipher, err := identityService.ProtectContact("+989123456789")
			if err != nil {
				t.Fatal(err)
			}
			if _, err = s.DB.Exec(ctx, `UPDATE customers SET phone_cipher=$2 WHERE id=$1`, customer, phoneCipher); err != nil {
				t.Fatal(err)
			}
			providerStore := shop.Store{DB: s.DB, Identity: identityService}
			date := time.Now().In(shop.Tehran).AddDate(0, 0, 1).Format("2006-01-02")
			doc := shop.Document{Name: "History test", Services: []shop.Service{{ID: "s", Name: "test", Price: "1000000", Duration: 30}}}
			for i := 0; i < 7; i++ {
				doc.Week = append(doc.Week, shop.Day{Day: i, Intervals: []shop.Interval{{Start: "09:00", End: "18:00"}}})
			}
			body, err := json.Marshal(doc)
			if err != nil {
				t.Fatal(err)
			}
			var username string
			if err = s.DB.QueryRow(ctx, `UPDATE businesses SET document=$2 WHERE id=$1 RETURNING username`, business, body).Scan(&username); err != nil {
				t.Fatal(err)
			}
			sources := []Payment{topup(t, s, customer, 120000), topup(t, s, customer, 380000)}
			id := booking(t, s, customer, business)
			if _, err = s.DB.Exec(ctx, `UPDATE appointments SET starts_at=$2::timestamptz,ends_at=$2::timestamptz+interval '30 minutes' WHERE id=$1`, id, date+"T10:00:00+03:30"); err != nil {
				t.Fatal(err)
			}
			r, err := s.Fund(ctx, customer, identity.NewID("key"), id, FundInput{Wallet: "200000", Topup: "0"})
			if funding := decode[Funding](t, r, err); funding.State != "confirmed" {
				t.Fatal(funding)
			}
			checkBalance(t, s, Account("customer", customer), 300000)
			checkBalance(t, s, "booking:"+id, 200000)
			if _, err = s.Cancel(ctx, otherCustomer, identity.NewID("key"), id); !errors.Is(err, ErrMissing) {
				t.Fatalf("foreign customer cancelled booking: %v", err)
			}
			var version int64
			if err = s.DB.QueryRow(ctx, `SELECT version FROM appointments WHERE id=$1`, id).Scan(&version); err != nil {
				t.Fatal(err)
			}
			if _, err = providerStore.Cancel(ctx, otherProvider, identity.NewID("key"), id, version); !errors.Is(err, shop.ErrStale) {
				t.Fatalf("foreign provider cancelled booking: %v", err)
			}
			key := identity.NewID("key")
			for attempt := 0; attempt < 2; attempt++ {
				if by == "customer" {
					_, err = s.Cancel(ctx, customer, key, id)
				} else {
					_, err = providerStore.Cancel(ctx, provider, key, id, version)
				}
				if err != nil {
					t.Fatal(err)
				}
			}
			// A new customer command against an already-cancelled booking is also safe.
			if _, err = s.Cancel(ctx, customer, identity.NewID("key"), id); err != nil {
				t.Fatal(err)
			}
			checkBalance(t, s, Account("customer", customer), 500000)
			checkBalance(t, s, "booking:"+id, 0)
			var releases int
			var released int64
			if err = s.DB.QueryRow(ctx, `SELECT count(*),COALESCE(sum(amount),0) FROM money_transfers WHERE reference=$1 AND kind='booking.released'`, id).Scan(&releases, &released); err != nil || releases != 1 || released != 200000 {
				t.Fatalf("release is not exactly once: %d %d %v", releases, released, err)
			}
			for _, source := range sources {
				var amount, available int64
				var returned bool
				if err = s.DB.QueryRow(ctx, `SELECT l.amount,l.available,b.returned FROM money_lots l JOIN money_booking_lots b ON b.payment_id=l.payment_id WHERE l.payment_id=$1 AND b.booking_id=$2`, source.ID, id).Scan(&amount, &available, &returned); err != nil || amount != available || !returned {
					t.Fatalf("original source not restored: %d %d %t %v", amount, available, returned, err)
				}
			}
			var status, payment, online string
			if err = s.DB.QueryRow(ctx, `SELECT status,payment_status,online_rial::text FROM appointments WHERE id=$1`, id).Scan(&status, &payment, &online); err != nil || status != "cancelled" || payment != "refunded" || online != "0" {
				t.Fatalf("refund fixture: %s %s %s %v", status, payment, online, err)
			}
			home, err := providerStore.Home(ctx, provider, date)
			if err != nil {
				t.Fatal(err)
			}
			if home.Summary.Cancelled != 1 || home.Summary.Total != 0 || home.Summary.BookedMinutes != 0 || home.Summary.FreeMinutes != 540 || home.Stats.Income != "0" || len(home.Calendar.Appointments) != 1 {
				t.Errorf("refunded cancellation missing from home history/counts: %+v", home)
			}
			calendar, err := providerStore.Calendar(ctx, provider, date)
			if err != nil || len(calendar.Appointments) != 1 || calendar.Appointments[0].Status != "cancelled" {
				t.Errorf("refunded cancellation missing from day history: %+v %v", calendar, err)
			}
			notices, err := providerStore.Notifications(ctx, provider, 0, false)
			if err != nil {
				t.Fatal(err)
			}
			cancelled := 0
			for _, notice := range notices.Items {
				if notice.Kind != "appointment.cancelled" {
					continue
				}
				cancelled++
				href, err := url.Parse(notice.Href)
				if err != nil || notice.Href != "/booking/?realm=provider&id="+id {
					t.Fatalf("unreadable cancellation deep link: %+v %v", notice, err)
				}
				detail, err := providerStore.BookingDetails(ctx, href.Query().Get("realm"), provider, href.Query().Get("id"))
				if err != nil || detail.ID != id || detail.Realm != "provider" || detail.Status != "cancelled" || detail.ManageHref != notice.Href {
					t.Fatalf("provider cancellation notice cannot resolve owned detail: %+v %v", detail, err)
				}
				customerDetail, err := providerStore.BookingDetails(ctx, "customer", customer, id)
				if err != nil || customerDetail.ID != id || customerDetail.Realm != "customer" || customerDetail.Status != "cancelled" || customerDetail.ManageHref != "/booking/?realm=customer&id="+id {
					t.Fatalf("customer cancellation receipt lost its independent realm: %+v %v", customerDetail, err)
				}
				for _, foreign := range []struct {
					realm string
					actor int64
				}{{"provider", otherProvider}, {"customer", otherCustomer}} {
					if _, err = providerStore.BookingDetails(ctx, foreign.realm, foreign.actor, id); !errors.Is(err, shop.ErrMissing) {
						t.Fatalf("cancelled detail escaped %s ownership: %v", foreign.realm, err)
					}
				}
				rangeRead, err := providerStore.Schedule(ctx, provider, "", date, date)
				if err != nil || len(rangeRead.Days) != 1 || len(rangeRead.Days[0].Appointments) != 1 || rangeRead.Days[0].Appointments[0].ID != id || rangeRead.Days[0].Appointments[0].Status != "cancelled" {
					t.Errorf("cancellation notice cannot resolve history: %+v %v", rangeRead, err)
				}
			}
			if cancelled != 1 {
				t.Errorf("cancellation notices duplicated/missing: %d", cancelled)
			}
			customerNotices, err := providerStore.RealmNotifications(ctx, "customer", customer, 0, false)
			if err != nil {
				t.Fatal(err)
			}
			customerCancelled := 0
			for _, notice := range customerNotices.Items {
				if notice.Kind == "appointment.cancelled" {
					customerCancelled++
					if notice.Href != "/booking/?realm=customer&id="+id {
						t.Fatal("customer cancellation notice lost its independent realm", notice.Href)
					}
				}
			}
			if customerCancelled != 1 {
				t.Errorf("customer cancellation notices duplicated/missing: %d", customerCancelled)
			}
			public, err := providerStore.Schedule(ctx, 0, username, date, date)
			if err != nil {
				t.Fatal(err)
			}
			for _, span := range public.Days[0].Spans {
				if span.State == "booked" || span.State == "locked" {
					t.Errorf("cancelled appointment still occupies public time: %+v", span)
				}
			}
			for _, foreign := range []bool{false, true} {
				actor := provider
				if foreign {
					actor = otherProvider
				}
				read, err := providerStore.Schedule(ctx, actor, "", date, date)
				if err != nil {
					t.Fatal(err)
				}
				for _, day := range read.Days {
					if foreign && len(day.Appointments) != 0 {
						t.Errorf("cross-owner history leak: %+v", day.Appointments)
					}
					for _, span := range day.Spans {
						if span.State == "booked" || span.State == "locked" {
							t.Errorf("cancelled appointment occupies provider time: %+v", span)
						}
					}
				}
			}
			otherHome, err := providerStore.Home(ctx, otherProvider, date)
			if err != nil || len(otherHome.Calendar.Appointments) != 0 || otherHome.Summary.Cancelled != 0 {
				t.Errorf("foreign home leak: %+v %v", otherHome, err)
			}
			otherDay, err := providerStore.Calendar(ctx, otherProvider, date)
			if err != nil || len(otherDay.Appointments) != 0 {
				t.Errorf("foreign day history leak: %+v %v", otherDay, err)
			}
			var clientID string
			if err = s.DB.QueryRow(ctx, `SELECT client_id FROM appointments WHERE id=$1`, id).Scan(&clientID); err != nil {
				t.Fatal(err)
			}
			// The database exclusion constraint must allow a new appointment in the
			// exact released slot, independently of the visible history and spans.
			if _, err = providerStore.Book(ctx, provider, identity.NewID("key"), shop.Book{ClientID: clientID, ServiceID: "s", Date: date, Start: "10:00"}); err != nil {
				t.Errorf("cancelled slot could not be booked again: %v", err)
			}
		})
	}
}
