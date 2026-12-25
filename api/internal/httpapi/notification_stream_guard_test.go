package httpapi

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/shop"
	"vaghty.com/barbers/internal/sms"
	"vaghty.com/barbers/migrations"
)

const notificationGuardOrigin = "https://app.test"

// This test fixture requires the caller's isolated localhost PG database. It
// never uses DATABASE_URL, a vendor sender, or a production account.
func notificationGuardFixture(t *testing.T) (*pgxpool.Pool, *identity.Service, identity.Session) {
	t.Helper()
	raw := os.Getenv("TEST_DATABASE_URL")
	if raw == "" {
		t.Skip("real PostgreSQL needs TEST_DATABASE_URL")
	}
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() != "127.0.0.1" || u.Path != "/barbers_test" || u.Port() == "" {
		t.Fatal("notification stream guard fixture requires isolated loopback barbers_test")
	}
	cfg, err := pgxpool.ParseConfig(raw)
	if err != nil {
		t.Fatal("invalid notification fixture database configuration")
	}
	cfg.MaxConns = 2
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	db, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal("could not create fixture database pool")
	}
	t.Cleanup(db.Close)
	if err := migrations.Apply(ctx, db); err != nil {
		t.Fatal(err)
	}
	svc, err := identity.New(db, bytes.Repeat([]byte{93}, 32), sms.TestSender{})
	if err != nil {
		t.Fatal(err)
	}
	svc.UseTestCode("123456")
	phone := fmt.Sprintf("+989%09d", time.Now().UnixNano()%1_000_000_000)
	challenge, err := svc.Request(ctx, "customer", phone, phone)
	if err != nil {
		t.Fatal(err)
	}
	s, err := svc.Verify(ctx, "customer", challenge.ID, "123456")
	if err != nil {
		t.Fatal(err)
	}
	return db, svc, s
}

func notificationGuardServer(t *testing.T, db *pgxpool.Pool, svc *identity.Service) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	Auth{Service: svc, Shop: &shop.Store{DB: db, Identity: svc}, Origin: notificationGuardOrigin}.RegisterNotifications(mux)
	server := httptest.NewServer(Middleware(mux))
	t.Cleanup(server.Close)
	return server
}

func guardSSE(t *testing.T, ctx context.Context, server *httptest.Server, session identity.Session, headers http.Header) *http.Response {
	t.Helper()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL+"/v1/customer/notifications/stream", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header = headers.Clone()
	req.AddCookie(&http.Cookie{Name: "customer_session", Value: session.Access})
	res, err := server.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = res.Body.Close() })
	return res
}

func TestNotificationStreamRejectsForeignOriginAndFetchSite(t *testing.T) {
	db, svc, session := notificationGuardFixture(t)
	server := notificationGuardServer(t, db, svc)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	for _, tc := range []struct {
		name   string
		header http.Header
		want   int
	}{
		{"foreign-origin", http.Header{"Origin": {"https://foreign.test"}}, 403},
		{"cross-site", http.Header{"Sec-Fetch-Site": {"cross-site"}}, 403},
		{"same-site-not-same-origin", http.Header{"Sec-Fetch-Site": {"same-site"}}, 403},
		{"duplicate-origin", http.Header{"Origin": {notificationGuardOrigin, "https://foreign.test"}}, 403},
		{"same-origin", http.Header{"Origin": {notificationGuardOrigin}, "Sec-Fetch-Site": {"same-origin"}}, 200},
		{"legacy-no-origin", http.Header{}, 200},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res := guardSSE(t, ctx, server, session, tc.header)
			defer res.Body.Close()
			if res.StatusCode != tc.want {
				t.Fatalf("got %d want %d", res.StatusCode, tc.want)
			}
		})
	}
}

func TestNotificationSocketRejectsAmbiguousOrigin(t *testing.T) {
	db, svc, session := notificationGuardFixture(t)
	server := notificationGuardServer(t, db, svc)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	header := http.Header{
		"Origin": {notificationGuardOrigin, "https://foreign.test"},
		"Cookie": {"customer_session=" + session.Access},
	}
	conn, res, err := websocket.DefaultDialer.DialContext(ctx, "ws"+strings.TrimPrefix(server.URL, "http")+"/v1/customer/notifications/stream", header)
	if conn != nil {
		_ = conn.Close()
	}
	if res != nil {
		defer res.Body.Close()
	}
	if err == nil || res == nil || res.StatusCode != 403 {
		t.Fatal("ambiguous websocket Origin admitted")
	}
}

func TestNotificationStreamPoolPressureClosesBothTransports(t *testing.T) {
	db, svc, session := notificationGuardFixture(t)
	wsServer := notificationGuardServer(t, db, svc)
	sseServer := notificationGuardServer(t, db, svc)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	header := http.Header{"Origin": {notificationGuardOrigin}, "Cookie": {"customer_session=" + session.Access}}
	ws, res, err := websocket.DefaultDialer.DialContext(ctx, "ws"+strings.TrimPrefix(wsServer.URL, "http")+"/v1/customer/notifications/stream", header)
	if err != nil {
		if res != nil && res.Body != nil {
			_ = res.Body.Close()
		}
		t.Fatal(err)
	}
	defer ws.Close()
	_ = ws.SetReadDeadline(time.Now().Add(8 * time.Second))
	var event struct {
		Event    string
		Revision string
	}
	if err := ws.ReadJSON(&event); err != nil || event.Event != "invalidate" || event.Revision == "" {
		t.Fatal("missing initial authenticated WS revision")
	}
	sse := guardSSE(t, ctx, sseServer, session, http.Header{"Origin": {notificationGuardOrigin}})
	defer sse.Body.Close()
	if sse.StatusCode != 200 {
		t.Fatalf("SSE status %d", sse.StatusCode)
	}
	scanner := bufio.NewScanner(sse.Body)
	initial := false
	for scanner.Scan() {
		if scanner.Text() == "event: invalidate" {
			initial = true
		}
		if initial && scanner.Text() == "" {
			break
		}
	}
	if !initial {
		t.Fatal("missing initial authenticated SSE revision")
	}

	// Exhaust the actual pool while leaving both already authorized streams up.
	// PostgreSQL statement_timeout is irrelevant to waiting for a pool slot.
	var acquired []*pgxpool.Conn
	defer func() {
		for _, conn := range acquired {
			conn.Release()
		}
	}()
	for i := 0; i < 2; i++ {
		conn, err := db.Acquire(ctx)
		if err != nil {
			t.Fatal(err)
		}
		acquired = append(acquired, conn)
	}
	started := time.Now()
	done := make(chan string, 2)
	go func() {
		_, _, err := ws.ReadMessage()
		if err == nil {
			done <- "ws-unexpected-frame"
			return
		}
		if e, ok := err.(net.Error); ok && e.Timeout() {
			done <- "ws-client-timeout"
			return
		}
		done <- "ws-closed"
	}()
	go func() {
		for scanner.Scan() {
			if strings.HasPrefix(scanner.Text(), "event: ") {
				done <- "sse-unexpected-frame"
				return
			}
		}
		if scanner.Err() != nil {
			done <- "sse-client-error"
			return
		}
		done <- "sse-closed"
	}()
	timer := time.NewTimer(6 * time.Second)
	defer timer.Stop()
	seen := map[string]bool{}
	for len(seen) != 2 {
		select {
		case got := <-done:
			if got != "ws-closed" && got != "sse-closed" {
				t.Fatal(got)
			}
			seen[got] = true
		case <-timer.C:
			t.Fatal("already-authorized stream did not fail closed under exhausted database pool")
		}
	}
	t.Logf("both authenticated transport streams closed during actual pool exhaustion in %s (two independently mounted server instances)", time.Since(started).Round(time.Millisecond))
}

func TestNotificationSocketParentCancellationClosesBeforeCallerStop(t *testing.T) {
	parent, cancel := context.WithCancel(context.Background())
	defer cancel()
	started, release, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
	defer close(release)
	client := testNotificationSocket(t, func(conn *websocket.Conn) {
		defer close(done)
		_, stop := startNotificationSocket(parent, conn, time.Minute)
		if stop == nil {
			t.Error("failed to start notification read pump")
			close(started)
			return
		}
		defer stop()
		close(started)
		// Model an owner stalled in another operation; cancellation should close
		// the socket independently of the caller invoking its deferred stop.
		<-release
	})
	awaitSocketStop(t, started)
	cancel()
	_ = client.SetReadDeadline(time.Now().Add(time.Second))
	_, _, err := client.ReadMessage()
	if err == nil {
		t.Fatal("cancelled socket remained readable")
	}
	if e, ok := err.(net.Error); ok && e.Timeout() {
		t.Fatal("socket waited for caller stop instead of parent cancellation")
	}
}

// A real lock barrier lets revocation commit after the first authentication
// but before the revision query returns. The new invalidation must not be sent.
func TestNotificationStreamRevokedDuringRevisionDoesNotEmitHint(t *testing.T) {
	db, svc, session := notificationGuardFixture(t)
	server := notificationGuardServer(t, db, svc)
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	tx, err := db.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, "LOCK TABLE customer_notification_revisions IN ACCESS EXCLUSIVE MODE"); err != nil {
		t.Fatal(err)
	}

	sse := guardSSE(t, ctx, server, session, http.Header{"Origin": {notificationGuardOrigin}})
	defer sse.Body.Close()
	if sse.StatusCode != 200 {
		t.Fatalf("SSE status %d", sse.StatusCode)
	}
	// Ensure the initial auth has completed and the genuine revision query is
	// blocked on the table. Don't assume a timing sleep implies this ordering.
	deadline := time.Now().Add(700 * time.Millisecond)
	for {
		if _, err := tx.Exec(ctx, "SELECT pg_stat_clear_snapshot()"); err != nil {
			t.Fatal(err)
		}
		var waiting bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM pg_stat_activity
		 WHERE datname=current_database() AND pid<>pg_backend_pid() AND wait_event_type='Lock'
		   AND query LIKE '%SELECT concat_ws%' AND query LIKE '%customer_notification_revisions%')`).Scan(&waiting); err != nil {
			t.Fatal(err)
		}
		if waiting {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("revision query did not reach actual lock barrier")
		}
		time.Sleep(5 * time.Millisecond)
	}
	if tag, err := tx.Exec(ctx, "UPDATE auth_sessions SET revoked_at=clock_timestamp() WHERE id=$1", session.ID); err != nil || tag.RowsAffected() != 1 {
		t.Fatal("fixture revocation did not update exact session")
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	scanner := bufio.NewScanner(sse.Body)
	event := ""
	for scanner.Scan() {
		if strings.HasPrefix(scanner.Text(), "event: ") {
			event = strings.TrimPrefix(scanner.Text(), "event: ")
			break
		}
	}
	if event != "session-expired" {
		t.Fatalf("after committed revocation got %q want session-expired", event)
	}
	for scanner.Scan() {
		if scanner.Text() == "event: invalidate" {
			t.Fatal("revoked stream emitted an invalidation")
		}
	}
	if scanner.Err() != nil {
		t.Fatal(scanner.Err())
	}
	t.Log("real revision lock barrier confirmed revocation committed before hint reauthorization")
}
