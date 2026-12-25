package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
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

// This is an ordinary authenticated domain event through HTTP, the real
// PostgreSQL migration and WebSocket upgrade. No mock frames or live accounts.
func TestNotificationDomainEventReachesAuthenticatedWebSocket(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("real PostgreSQL needs TEST_DATABASE_URL")
	}
	if !strings.Contains(dsn, "barbers_test") {
		t.Fatal("isolated test database required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := migrations.Apply(ctx, db); err != nil {
		t.Fatal(err)
	}
	service, err := identity.New(db, bytes.Repeat([]byte{86}, 32), sms.TestSender{})
	if err != nil {
		t.Fatal(err)
	}
	service.UseTestCode("123456")
	login := func(realm string, offset int64) identity.Session {
		t.Helper()
		phone := fmt.Sprintf("+989%09d", (time.Now().UnixNano()+offset)%1_000_000_000)
		challenge, err := service.Request(ctx, realm, phone, phone)
		if err != nil {
			t.Fatal(err)
		}
		session, err := service.Verify(ctx, realm, challenge.ID, "123456")
		if err != nil {
			t.Fatal(err)
		}
		return session
	}
	owner, customer, unrelated := login("provider", 1), login("customer", 2), login("provider", 3)
	var handle string
	if err := db.QueryRow(ctx, `INSERT INTO businesses(id,owner_id,document,published)
	  VALUES($1,$2,'{}',true) RETURNING username`, identity.NewID("biz"), owner.Principal).Scan(&handle); err != nil {
		t.Fatal(err)
	}

	const origin = "http://app.test"
	auth := Auth{Service: service, Shop: &shop.Store{DB: db, Identity: service}, Origin: origin}
	mux := http.NewServeMux()
	auth.RegisterNotifications(mux)
	auth.RegisterReviewComments(mux)
	auth.RegisterReviewThreads(mux)
	server := httptest.NewServer(Middleware(mux))
	defer server.Close()
	httpRequest := func(method, path, body string, session identity.Session, out any) {
		t.Helper()
		request, err := http.NewRequestWithContext(ctx, method, server.URL+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		request.Header.Set("Origin", origin)
		request.AddCookie(&http.Cookie{Name: session.Realm + "_session", Value: session.Access})
		if method != http.MethodGet {
			request.Header.Set("Content-Type", "application/json")
			request.Header.Set("X-CSRF-Token", session.CSRF)
			request.Header.Set("Idempotency-Key", identity.NewID("cmd"))
		}
		res, err := server.Client().Do(request)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		if res.StatusCode != 200 {
			t.Fatalf("%s %s: got status %d", method, path, res.StatusCode)
		}
		if err = json.NewDecoder(res.Body).Decode(out); err != nil {
			t.Fatal(err)
		}
	}
	type hint struct {
		Event    string `json:"event"`
		Revision string `json:"revision"`
	}
	next := func(ws *websocket.Conn) hint {
		t.Helper()
		_ = ws.SetReadDeadline(time.Now().Add(8 * time.Second))
		_, payload, readErr := ws.ReadMessage()
		if readErr != nil {
			t.Fatalf("expected a fresh invalidation hint: %v", readErr)
		}
		var event hint
		decoder := json.NewDecoder(bytes.NewReader(payload))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&event); err != nil || event.Event != "invalidate" || event.Revision == "" {
			t.Fatal("expected an event-and-revision-only frame")
		}
		return event
	}
	socket := func(session identity.Session) *websocket.Conn {
		t.Helper()
		url := "ws" + strings.TrimPrefix(server.URL, "http") + "/v1/" + session.Realm + "/notifications/stream"
		headers := http.Header{"Origin": {origin}, "Cookie": {session.Realm + "_session=" + session.Access}}
		ws, _, err := websocket.DefaultDialer.DialContext(ctx, url, headers)
		if err != nil {
			t.Fatal(err)
		}
		return ws
	}

	providerSocket := socket(owner)
	defer providerSocket.Close()
	before := next(providerSocket)
	var created struct{ ID string }
	const private = "synthetic comment content"
	postedAt := time.Now()
	httpRequest("POST", "/v1/customer/businesses/"+handle+"/comments", `{"comment":"`+private+`"}`, customer, &created)
	if !strings.HasPrefix(created.ID, "cmt_") {
		t.Fatal("comment did not commit")
	}
	after := next(providerSocket)
	commentHintAfter := time.Since(postedAt).Round(time.Millisecond)
	if after.Revision == before.Revision || strings.Contains(after.Revision, private) {
		t.Fatal("hint did not change independently of private payload")
	}
	var ownerInbox, unrelatedInbox shop.NotificationPage
	httpRequest("GET", "/v1/provider/notifications?unread=0", "", owner, &ownerInbox)
	httpRequest("GET", "/v1/provider/notifications?unread=0", "", unrelated, &unrelatedInbox)
	if len(ownerInbox.Items) != 2 || ownerInbox.Items[0].Kind != "review.comment" ||
		ownerInbox.Items[0].Href != "/provider/profile/?review="+created.ID ||
		strings.Contains(ownerInbox.Items[0].Body, private) || ownerInbox.Items[1].Kind != "security.new_session" ||
		ownerInbox.Items[1].Href != "/provider/account/" || len(unrelatedInbox.Items) != 1 ||
		unrelatedInbox.Items[0].Kind != "security.new_session" || unrelatedInbox.Items[0].Href != "/provider/account/" ||
		unrelatedInbox.Items[0].ID == ownerInbox.Items[1].ID {
		t.Fatal("inbox scope, route, or presentation is incorrect")
	}
	t.Logf("EVIDENCE: synthetic customer comment HTTP 200; provider A actual WS %q with changed revision in %s; provider A has exactly 1 matching review row plus own security notice, unrelated provider B has 0 matching review rows and only its own security notice; frame contains event + revision only.", after.Event, commentHintAfter)

	customerSocket := socket(customer)
	defer customerSocket.Close()
	customerBefore := next(customerSocket)
	var replied struct{ ID string }
	repliedAt := time.Now()
	httpRequest("POST", "/v1/provider/comments/"+created.ID+"/replies", `{"comment":"synthetic official reply"}`, owner, &replied)
	customerAfter := next(customerSocket)
	replyHintAfter := time.Since(repliedAt).Round(time.Millisecond)
	if replied.ID == "" || customerAfter.Revision == customerBefore.Revision {
		t.Fatal("customer did not receive the committed reply event")
	}
	var customerInbox shop.NotificationPage
	httpRequest("GET", "/v1/customer/notifications?unread=0", "", customer, &customerInbox)
	if len(customerInbox.Items) != 2 || customerInbox.Items[0].Kind != "review.reply" ||
		customerInbox.Items[0].Href != "/business/@"+handle+"?review="+created.ID ||
		customerInbox.Items[1].Kind != "security.new_session" || customerInbox.Items[1].Href != "/account/" {
		t.Fatal("customer reply route is incorrect")
	}
	t.Logf("EVIDENCE: provider reply HTTP 200; customer actual WS %q with changed revision in %s; authenticated inbox contains exactly 1 reply with matching business thread link and 1 own security notice.", customerAfter.Event, replyHintAfter)
}
