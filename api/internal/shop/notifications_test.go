package shop

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"testing"
	"time"
	"vaghty.com/barbers/internal/identity"
)

func TestNotificationLifecycleIsolationAndPagination(t *testing.T) {
	s, actor := fixture(t)
	_, other := fixture(t)
	ctx := context.Background()
	w := saveWorkspace(t, s, actor, true)
	c := client(t, s, actor)
	result, e := s.Book(ctx, actor, identity.NewID("key"), Book{ClientID: c.ID, ServiceID: w.Document.Services[0].ID, Date: time.Now().In(Tehran).AddDate(0, 0, 1).Format("2006-01-02"), Start: "10:00"})
	a := decode[Appointment](t, result, e)
	page, e := s.Notifications(ctx, actor, 0, false)
	if e != nil || len(page.Items) != 2 || page.UnreadCount != 2 {
		t.Fatalf("page %#v %v", page, e)
	}
	// The genuine OTP family contributes one ordinary security inbox fact.
	// Preserve exact booking counts by explicitly asserting that extra row.
	security := page.Items[1]
	if security.Kind != "security.new_session" || security.Href != "/provider/account/" || security.ReadAt != nil {
		t.Fatal("own security baseline missing")
	}
	n := page.Items[0]
	if n.Kind != "appointment.confirmed" || n.Href != "/booking/?realm=provider&id="+a.ID {
		t.Fatal(n)
	}
	detail, e := s.BookingDetails(ctx, "provider", actor, a.ID)
	if e != nil || detail.ID != a.ID || detail.Realm != "provider" || detail.Status != "confirmed" || detail.ManageHref != n.Href {
		t.Fatal("provider notification does not resolve its owned detail", detail, e)
	}
	if _, e = s.BookingDetails(ctx, "provider", other, a.ID); !errors.Is(e, ErrMissing) {
		t.Fatal("notification detail escaped provider ownership", e)
	}
	if _, e = s.BookingDetails(ctx, "customer", actor, a.ID); !errors.Is(e, ErrMissing) {
		t.Fatal("manual provider booking became a customer receipt", e)
	}
	revision, _ := s.NotificationRevision(ctx, actor)
	if count, e := s.ReadNotifications(ctx, other, []string{n.ID}, false); e != nil || count != 1 {
		t.Fatal(count, e)
	}
	otherPage, e := s.Notifications(ctx, other, 0, true)
	if e != nil || len(otherPage.Items) != 1 || otherPage.UnreadCount != 1 || otherPage.Items[0].Kind != "security.new_session" || otherPage.Items[0].ID == security.ID || otherPage.Items[0].ReadAt != nil {
		t.Fatal("foreign read changed unrelated security inbox", e)
	}
	page, _ = s.Notifications(ctx, actor, 0, true)
	if page.UnreadCount != 2 || len(page.Items) != 2 || page.Items[0].ID != n.ID || page.Items[1].ID != security.ID {
		t.Fatal("other actor changed read state")
	}
	if _, e = s.ReadNotifications(ctx, actor, []string{n.ID}, false); e != nil {
		t.Fatal(e)
	}
	next, _ := s.NotificationRevision(ctx, actor)
	if next == revision {
		t.Fatal("read state did not invalidate")
	}
	if _, e = s.ReadNotifications(ctx, actor, []string{n.ID}, false); e != nil {
		t.Fatal(e)
	}
	again, _ := s.NotificationRevision(ctx, actor)
	if next != again {
		t.Fatal("repeated read changed revision")
	}
	_, e = s.DB.Exec(ctx, `UPDATE appointments SET starts_at=starts_at+interval '1 hour',ends_at=ends_at+interval '1 hour',version=version+1 WHERE id=$1`, a.ID)
	if e != nil {
		t.Fatal(e)
	}
	_, e = s.DB.Exec(ctx, `UPDATE appointments SET status='cancelled',version=version+1 WHERE id=$1`, a.ID)
	if e != nil {
		t.Fatal(e)
	}
	page, _ = s.Notifications(ctx, actor, 0, false)
	if len(page.Items) != 4 || page.Items[0].Kind != "appointment.cancelled" || page.Items[1].Kind != "appointment.rescheduled" || page.Items[2].ID != n.ID || page.Items[3].ID != security.ID {
		t.Fatal(page)
	}
	_, e = s.DB.Exec(ctx, `INSERT INTO provider_notifications(provider_id,kind,title,body,href,event_key) SELECT $1,'system.test','test','test','/', $2||g FROM generate_series(1,35) g`, actor, identity.NewID("page"))
	if e != nil {
		t.Fatal(e)
	}
	page, e = s.Notifications(ctx, actor, 0, false)
	if e != nil || len(page.Items) != 30 || page.NextCursor == "" {
		t.Fatal(page, e)
	}
	if _, e = s.ReadNotifications(ctx, actor, nil, true); e != nil {
		t.Fatal(e)
	}
	page, _ = s.Notifications(ctx, actor, 0, true)
	if len(page.Items) != 0 || page.UnreadCount != 0 {
		t.Fatal(page)
	}
}
func TestNotificationHoldsArePrivateUntilConfirmed(t *testing.T) {
	s, actor := fixture(t)
	s.MockPayments = true
	ctx := context.Background()
	w := saveWorkspace(t, s, actor, true)
	customer := bookingCustomer(t, s)
	in := bookingInput(t, w, "10:00")
	q, e := s.Quote(ctx, w.Username, in)
	if e != nil {
		t.Fatal(e)
	}
	r, e := s.CreateBooking(ctx, customer, identity.NewID("key"), checkoutInput(t, w.Username, in, q))
	booking := decode[CustomerBooking](t, r, e)
	page, _ := s.Notifications(ctx, actor, 0, false)
	if len(page.Items) != 1 || page.Items[0].Kind != "security.new_session" || page.Items[0].Href != "/provider/account/" {
		t.Fatal("hold leaked into inbox beyond own security notice")
	}
	securityID := page.Items[0].ID
	_, e = s.DB.Exec(ctx, `UPDATE appointments SET status='cancelled',version=version+1 WHERE id=$1`, booking.ID)
	if e != nil {
		t.Fatal(e)
	}
	page, _ = s.Notifications(ctx, actor, 0, false)
	if len(page.Items) != 1 || page.Items[0].ID != securityID || page.Items[0].Kind != "security.new_session" {
		t.Fatal("expired unconfirmed hold notified beyond unchanged security notice")
	}
}
func TestMockNotificationFanoutAndRevocation(t *testing.T) {
	s, actor := fixture(t)
	s.NotificationMock = true
	ctx := context.Background()
	var sessionID string
	if e := s.DB.QueryRow(ctx, `SELECT id FROM auth_sessions WHERE provider_id=$1`, actor).Scan(&sessionID); e != nil {
		t.Fatal(e)
	}
	session := identity.Session{ID: sessionID, Realm: "provider", Principal: actor}
	for _, id := range []string{"device-one", "device-two"} {
		if e := s.RegisterNotificationDevice(ctx, session, NotificationDevice{id, "mock", "mock-token", "granted"}); e != nil {
			t.Fatal(e)
		}
	}
	key := identity.NewID("key")
	r, e := s.MockNotification(ctx, actor, key)
	if e != nil {
		t.Fatal(e)
	}
	var out struct {
		Notification Notification `json:"notification"`
		Devices      int          `json:"devices"`
	}
	json.Unmarshal(r.Body, &out)
	if out.Devices != 2 {
		t.Fatal(string(r.Body))
	}
	repeated, e := s.MockNotification(ctx, actor, key)
	var firstBody, secondBody any
	json.Unmarshal(r.Body, &firstBody)
	json.Unmarshal(repeated.Body, &secondBody)
	if e != nil || !reflect.DeepEqual(firstBody, secondBody) {
		t.Fatal("test retry was not idempotent", e)
	}
	if _, e = s.DB.Exec(ctx, `UPDATE auth_sessions SET revoked_at=clock_timestamp() WHERE id=$1`, sessionID); e != nil {
		t.Fatal(e)
	}
	r, e = s.MockNotification(ctx, actor, identity.NewID("key"))
	if e != nil {
		t.Fatal(e)
	}
	json.Unmarshal(r.Body, &out)
	if out.Devices != 0 {
		t.Fatal("revoked device received delivery")
	}
	s.NotificationMock = false
	if _, e = s.MockNotification(ctx, actor, identity.NewID("key")); e != ErrMissing {
		t.Fatal("production mock enabled", e)
	}
}

func TestDeviceRegistrationRebindsAndDeduplicates(t *testing.T) {
	s, actor := fixture(t)
	_, other := fixture(t)
	s.NotificationMock = true
	ctx := context.Background()
	session := func(actor int64) identity.Session {
		var id string
		if e := s.DB.QueryRow(ctx, `SELECT id FROM auth_sessions WHERE provider_id=$1`, actor).Scan(&id); e != nil {
			t.Fatal(e)
		}
		return identity.Session{ID: id, Realm: "provider", Principal: actor}
	}
	one, two := session(actor), session(other)
	device := NotificationDevice{InstallationID: "shared-installation", Transport: "mock", Permission: "granted"}
	if e := s.RegisterNotificationDevice(ctx, one, device); e != nil {
		t.Fatal(e)
	}
	if e := s.RegisterNotificationDevice(ctx, two, device); !errors.Is(e, identity.ErrBindingConflict) {
		t.Fatal("active foreign installation transferred", e)
	}
	if e := s.DeleteNotificationDevice(ctx, one, device.InstallationID); e != nil {
		t.Fatal(e)
	}
	if e := s.RegisterNotificationDevice(ctx, two, device); e != nil {
		t.Fatal(e)
	}
	list, e := s.NotificationDevices(ctx, one)
	if e != nil || len(list) != 0 {
		t.Fatal("previous owner retained device", list, e)
	}
	if e = s.DeleteNotificationDevice(ctx, one, device.InstallationID); e != nil {
		t.Fatal(e)
	}
	list, e = s.NotificationDevices(ctx, two)
	if e != nil || len(list) != 1 {
		t.Fatal("previous owner deleted rebound device", list, e)
	}
	device.Transport = "fcm"
	device.Token = "same-fcm-token"
	device.InstallationID = "fcm-installation-one"
	if e = s.RegisterNotificationDevice(ctx, one, device); e != nil {
		t.Fatal(e)
	}
	device.InstallationID = "fcm-installation-two"
	if e = s.RegisterNotificationDevice(ctx, two, device); !errors.Is(e, identity.ErrBindingConflict) {
		t.Fatal("active foreign token transferred", e)
	}
	if e = s.DeleteNotificationDevice(ctx, one, "fcm-installation-one"); e != nil {
		t.Fatal(e)
	}
	if e = s.RegisterNotificationDevice(ctx, two, device); e != nil {
		t.Fatal(e)
	}
	list, _ = s.NotificationDevices(ctx, one)
	if len(list) != 0 {
		t.Fatal("duplicated fcm token retained prior registration")
	}
	if _, e = s.DB.Exec(ctx, `UPDATE auth_sessions SET expires_at=clock_timestamp()-interval '1 second' WHERE id=$1`, two.ID); e != nil {
		t.Fatal(e)
	}
	device.InstallationID = "expired-session-device"
	if e = s.RegisterNotificationDevice(ctx, two, device); e != identity.ErrSession {
		t.Fatal("expired session registered", e)
	}
}
