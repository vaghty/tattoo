package shop

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"vaghty.com/barbers/internal/identity"
)

func TestVerifiedDeviceBindingAcrossRealmsAndGenerations(t *testing.T) {
	s, actor := fixture(t)
	ctx := context.Background()
	var providerID string
	if err := s.DB.QueryRow(ctx, `SELECT id FROM auth_sessions WHERE provider_id=$1`, actor).Scan(&providerID); err != nil {
		t.Fatal(err)
	}
	a := identity.Session{ID: providerID, Realm: "provider", Principal: actor}
	phone := fmt.Sprintf("+989%09d", time.Now().UnixNano()%1000000000)
	otp, err := s.Identity.Request(ctx, "customer", phone, phone)
	if err != nil {
		t.Fatal(err)
	}
	b, err := s.Identity.Verify(ctx, "customer", otp.ID, "123456")
	if err != nil {
		t.Fatal(err)
	}
	in := NotificationDevice{InstallationID: identity.NewID("device"), Transport: "fcm", Token: identity.NewID("fake-token"), Permission: "granted"}
	if err = s.RegisterNotificationDevice(ctx, a, in); err != nil {
		t.Fatal(err)
	}
	list, err := s.NotificationDevices(ctx, a)
	if err != nil || len(list) != 1 || list[0].BindingGeneration < 1 {
		t.Fatal("registered state", len(list), err)
	}
	first := list[0].BindingGeneration
	if err = s.RegisterNotificationDevice(ctx, a, in); err != nil {
		t.Fatal("same family renew", err)
	}
	list, err = s.NotificationDevices(ctx, a)
	if err != nil || len(list) != 1 || list[0].BindingGeneration != first {
		t.Fatal("renew changed generation", err)
	}
	if err = s.RegisterNotificationDevice(ctx, b, in); !errors.Is(err, identity.ErrBindingConflict) {
		t.Fatal("cross-realm installation collision accepted", err)
	}
	otherInstall := in
	otherInstall.InstallationID = identity.NewID("device")
	if err = s.RegisterNotificationDevice(ctx, b, otherInstall); !errors.Is(err, identity.ErrBindingConflict) {
		t.Fatal("cross-realm token collision accepted", err)
	}
	otherToken := in
	otherToken.Token = identity.NewID("fake-token")
	if err = s.RegisterNotificationDevice(ctx, b, otherToken); !errors.Is(err, identity.ErrBindingConflict) {
		t.Fatal("cross-realm same installation different token collision accepted", err)
	}
	if err = s.DeleteNotificationDevice(ctx, b, in.InstallationID); err != nil {
		t.Fatal(err)
	}
	list, err = s.NotificationDevices(ctx, a)
	if err != nil || len(list) != 1 || list[0].BindingGeneration != first {
		t.Fatal("foreign delete mutated registration", err)
	}
	in.Token = identity.NewID("fake-token")
	if err = s.RegisterNotificationDevice(ctx, a, in); err != nil {
		t.Fatal(err)
	}
	list, err = s.NotificationDevices(ctx, a)
	if err != nil || list[0].BindingGeneration <= first {
		t.Fatal("token change without fresh generation", err)
	}
	second := list[0].BindingGeneration
	if err = s.DeleteNotificationDevice(ctx, a, in.InstallationID); err != nil {
		t.Fatal(err)
	}
	if err = s.RegisterNotificationDevice(ctx, b, in); err != nil {
		t.Fatal("explicit release did not allow rebind", err)
	}
	list, err = s.NotificationDevices(ctx, b)
	if err != nil || len(list) != 1 || list[0].BindingGeneration <= second {
		t.Fatal("ABA generation reused", err)
	}
	third := list[0].BindingGeneration
	if err = s.DeleteNotificationDevice(ctx, a, in.InstallationID); err != nil {
		t.Fatal(err)
	}
	list, err = s.NotificationDevices(ctx, b)
	if err != nil || len(list) != 1 || list[0].BindingGeneration != third {
		t.Fatal("replaced binding deleted by previous owner", err)
	}
	// Simulate older SQL update without generation/verified changes: trigger must
	// fence the endpoint and deny future verified admission, not mutate by owner inference.
	if _, err = s.DB.Exec(ctx, `UPDATE notification_devices SET token=$1 WHERE session_id=$2`, identity.NewID("fake-token"), b.ID); err != nil {
		t.Fatal(err)
	}
	var verified bool
	var gen int64
	if err = s.DB.QueryRow(ctx, `SELECT binding_verified,generation FROM notification_devices WHERE session_id=$1`, b.ID).Scan(&verified, &gen); err != nil || verified || gen <= third {
		t.Fatal("legacy update retained verification", verified, gen, err)
	}
	list, err = s.NotificationDevices(ctx, b)
	if err != nil || len(list) != 0 {
		t.Fatal("legacy endpoint presented as registered", err)
	}
}
func TestRegistrationAndLogoutRaceNeverLeavesLiveBinding(t *testing.T) {
	s, actor := fixture(t)
	ctx := context.Background()
	var sessionID string
	if err := s.DB.QueryRow(ctx, `SELECT id FROM auth_sessions WHERE provider_id=$1`, actor).Scan(&sessionID); err != nil {
		t.Fatal(err)
	}
	// Fixture's authentic family has real opaque refresh but not returned from
	// fixture; construct another through actual OTP to use Logout rather than SQL revoke.
	phone := fmt.Sprintf("+989%09d", time.Now().UnixNano()%1000000000)
	otp, err := s.Identity.Request(ctx, "customer", phone, phone)
	if err != nil {
		t.Fatal(err)
	}
	a, err := s.Identity.Verify(ctx, "customer", otp.ID, "123456")
	if err != nil {
		t.Fatal(err)
	}
	in := NotificationDevice{InstallationID: identity.NewID("device"), Transport: "fcm", Token: identity.NewID("fake-token"), Permission: "granted"}
	var regErr, logErr error
	start := make(chan struct{})
	var group sync.WaitGroup
	group.Add(2)
	go func() { defer group.Done(); <-start; regErr = s.RegisterNotificationDevice(ctx, a, in) }()
	go func() { defer group.Done(); <-start; logErr = s.Identity.Logout(ctx, a.Realm, a.Refresh, a.CSRF) }()
	close(start)
	group.Wait()
	if logErr != nil || regErr != nil && !errors.Is(regErr, identity.ErrSession) {
		t.Fatal("race outcome", logErr, regErr)
	}
	if err = s.RegisterNotificationDevice(ctx, a, in); !errors.Is(err, identity.ErrSession) {
		t.Fatal("revoked registration revived", err)
	}
	var count int
	if err = s.DB.QueryRow(ctx, `SELECT count(*) FROM notification_devices WHERE session_id=$1`, a.ID).Scan(&count); err != nil || count != 0 {
		t.Fatal("revoked registration survived", count, err)
	}
}

func TestRegistrationExpiryAfterBindingAdvisoryLock(t *testing.T) {
	s, actor := fixture(t)
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	var sessionID string
	if err := s.DB.QueryRow(ctx, `SELECT id FROM auth_sessions WHERE provider_id=$1`, actor).Scan(&sessionID); err != nil {
		t.Fatal(err)
	}
	a := identity.Session{ID: sessionID, Realm: "provider", Principal: actor}
	if _, err := s.DB.Exec(ctx, `UPDATE auth_sessions SET expires_at=clock_timestamp()+interval '2 seconds' WHERE id=$1`, a.ID); err != nil {
		t.Fatal(err)
	}
	in := NotificationDevice{InstallationID: identity.NewID("device"), Transport: "fcm", Token: identity.NewID("fake-token"), Permission: "granted"}
	hold, err := s.DB.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer hold.Rollback(context.Background())
	if _, err = hold.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, "notification-installation:"+in.InstallationID); err != nil {
		t.Fatal(err)
	}
	out := make(chan error, 1)
	go func() { out <- s.RegisterNotificationDevice(ctx, a, in) }()
	deadline := time.Now().Add(3 * time.Second)
	for {
		if _, err = hold.Exec(ctx, `SELECT pg_stat_clear_snapshot()`); err != nil {
			t.Fatal(err)
		}
		var waiting bool
		if err = hold.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM pg_stat_activity WHERE datname=current_database() AND pid<>pg_backend_pid() AND wait_event_type='Lock' AND strpos(query,'pg_advisory_xact_lock')>0)`).Scan(&waiting); err != nil {
			t.Fatal(err)
		}
		if waiting {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("binding lock wait not observed")
		}
		time.Sleep(5 * time.Millisecond)
	}
	for {
		var expired bool
		if err = hold.QueryRow(ctx, `SELECT expires_at<=clock_timestamp() FROM auth_sessions WHERE id=$1`, a.ID).Scan(&expired); err != nil {
			t.Fatal(err)
		}
		if expired {
			break
		}
		select {
		case <-ctx.Done():
			t.Fatal("expiry not observed")
		case <-time.After(5 * time.Millisecond):
		}
	}
	if err = hold.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	select {
	case e := <-out:
		if !errors.Is(e, identity.ErrSession) {
			t.Fatal("expired registration admitted", e)
		}
	case <-ctx.Done():
		t.Fatal("registration timed out")
	}
	var count int
	if err = s.DB.QueryRow(ctx, `SELECT count(*) FROM notification_devices WHERE session_id=$1`, a.ID).Scan(&count); err != nil || count != 0 {
		t.Fatal("expired registration persisted", count, err)
	}
}
