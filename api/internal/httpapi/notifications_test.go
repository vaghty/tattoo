package httpapi

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"github.com/gorilla/websocket"
	"github.com/jackc/pgx/v5/pgxpool"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/shop"
	"vaghty.com/barbers/internal/sms"
	"vaghty.com/barbers/migrations"
)

func TestNotificationsRequireProviderRealm(t *testing.T) {
	service, e := identity.New(nil, bytes.Repeat([]byte{61}, 32), sms.TestSender{})
	if e != nil {
		t.Fatal(e)
	}
	mux := http.NewServeMux()
	Auth{Service: service, Shop: &shop.Store{}, Origin: "https://app.test"}.RegisterNotifications(mux)
	for _, test := range []struct{ method, path string }{{"GET", "notifications"}, {"GET", "notifications/stream"}, {"POST", "notifications/read"}, {"POST", "notifications/test"}, {"GET", "notification-devices"}, {"POST", "notification-devices"}, {"DELETE", "notification-devices"}} {
		r := httptest.NewRequest(test.method, "/v1/provider/"+test.path, strings.NewReader(`{}`))
		r.Header.Set("Origin", "https://app.test")
		r.AddCookie(&http.Cookie{Name: "customer_session", Value: strings.Repeat("a", 64)})
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, r)
		if rec.Code != 401 {
			t.Fatalf("%s: %d", test.path, rec.Code)
		}
		if rec.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("missing privacy cache control")
		}
	}
	r := httptest.NewRequest("POST", "/v1/provider/notifications/read", strings.NewReader(`{}`))
	r.Header.Set("Origin", "https://evil.test")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, r)
	if rec.Code != 403 {
		t.Fatal(rec.Code)
	}
}

func TestNotificationStreamFanoutReadAndRevocation(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("real PostgreSQL needs TEST_DATABASE_URL")
	}
	ctx := context.Background()
	db, e := pgxpool.New(ctx, url)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if e = migrations.Apply(ctx, db); e != nil {
		t.Fatal(e)
	}
	service, e := identity.New(db, bytes.Repeat([]byte{81}, 32), sms.TestSender{})
	if e != nil {
		t.Fatal(e)
	}
	service.UseTestCode("123456")
	login := func() identity.Session {
		phone := fmt.Sprintf("+989%09d", time.Now().UnixNano()%1000000000)
		c, e := service.Request(ctx, "provider", phone, phone)
		if e != nil {
			t.Fatal(e)
		}
		s, e := service.Verify(ctx, "provider", c.ID, "123456")
		if e != nil {
			t.Fatal(e)
		}
		return s
	}
	first, second := login(), login()
	if _, e = db.Exec(ctx, `UPDATE auth_sessions SET provider_id=$1 WHERE id=$2`, first.Principal, second.ID); e != nil {
		t.Fatal(e)
	}
	store := shop.Store{DB: db, Identity: service, NotificationMock: true}
	mux := http.NewServeMux()
	Auth{Service: service, Shop: &store, Origin: "https://app.test"}.RegisterNotifications(mux)
	server := httptest.NewUnstartedServer(Middleware(mux))
	server.Config.WriteTimeout = 15 * time.Second
	server.Start()
	defer server.Close()
	open := func(s identity.Session) <-chan string {
		req, _ := http.NewRequest("GET", server.URL+"/v1/provider/notifications/stream", nil)
		req.AddCookie(&http.Cookie{Name: "provider_session", Value: s.Access})
		res, e := server.Client().Do(req)
		if e != nil {
			t.Fatal(e)
		}
		if res.StatusCode != 200 {
			t.Fatal(res.StatusCode)
		}
		t.Cleanup(func() { res.Body.Close() })
		events := make(chan string, 8)
		go func() {
			defer close(events)
			scanner := bufio.NewScanner(res.Body)
			for scanner.Scan() {
				line := scanner.Text()
				if strings.HasPrefix(line, "event: ") {
					events <- strings.TrimPrefix(line, "event: ")
				}
			}
		}()
		return events
	}
	// Body closures must precede Server.Close, including fatal paths.
	socketURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/v1/provider/notifications/stream"
	headers := http.Header{"Origin": {"https://app.test"}, "Cookie": {"provider_session=" + first.Access}}
	ws, _, err := websocket.DefaultDialer.Dial(socketURL, headers)
	if err != nil {
		t.Fatal(err)
	}
	defer ws.Close()
	expectSocket := func(want string) {
		t.Helper()
		var message struct{ Event string }
		_ = ws.SetReadDeadline(time.Now().Add(8 * time.Second))
		if err := ws.ReadJSON(&message); err != nil || message.Event != want {
			t.Fatalf("socket event %q, wanted %q: %v", message.Event, want, err)
		}
	}
	events1 := open(first)
	events2 := open(second)
	defer server.CloseClientConnections()
	expect := func(events <-chan string, want string) {
		t.Helper()
		select {
		case got := <-events:
			if got != want {
				t.Fatalf("event got %q want %q", got, want)
			}
		case <-time.After(8 * time.Second):
			t.Fatalf("timed out waiting for %s", want)
		}
	}
	expectSocket("invalidate")
	expect(events1, "invalidate")
	expect(events2, "invalidate")
	if _, e = store.MockNotification(ctx, first.Principal, identity.NewID("key")); e != nil {
		t.Fatal(e)
	}
	expectSocket("invalidate")
	expect(events1, "invalidate")
	expect(events2, "invalidate")
	if _, e = store.ReadNotifications(ctx, first.Principal, nil, true); e != nil {
		t.Fatal(e)
	}
	expectSocket("invalidate")
	expect(events1, "invalidate")
	expect(events2, "invalidate")
	if _, e = db.Exec(ctx, `UPDATE auth_sessions SET revoked_at=clock_timestamp() WHERE id=$1`, first.ID); e != nil {
		t.Fatal(e)
	}
	expectSocket("session-expired")
	expect(events1, "session-expired")
	// A revoked session also cannot write or register devices on a new request.
	req, _ := http.NewRequest("POST", server.URL+"/v1/provider/notifications/read", strings.NewReader(`{"all":true}`))
	req.Header.Set("Origin", "https://app.test")
	req.Header.Set("X-CSRF-Token", second.CSRF)
	req.AddCookie(&http.Cookie{Name: "provider_session", Value: first.Access})
	res, e := server.Client().Do(req)
	if e != nil {
		t.Fatal(e)
	}
	res.Body.Close()
	if res.StatusCode != 401 {
		t.Fatal("revoked session accepted", res.StatusCode)
	}
	req, _ = http.NewRequest("POST", server.URL+"/v1/provider/notifications/read", strings.NewReader(`{"all":true}`))
	req.Header.Set("Origin", "https://app.test")
	req.AddCookie(&http.Cookie{Name: "provider_session", Value: second.Access})
	res, e = server.Client().Do(req)
	if e != nil {
		t.Fatal(e)
	}
	res.Body.Close()
	if res.StatusCode != 403 {
		t.Fatal("CSRF missing accepted", res.StatusCode)
	}
}
