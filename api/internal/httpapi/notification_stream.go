package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/publicsite"
)

// Both transports carry hints only. Inbox contents are fetched separately under
// the current session. The caller owns per-principal and global stream limits.
func (a Auth) notificationStream(w http.ResponseWriter, r *http.Request, realm string, session identity.Session) {
	if websocket.IsWebSocketUpgrade(r) {
		expected := a.Origin
		if site := publicsite.From(r.Context()); site.RequestOrigin != "" {
			expected = site.RequestOrigin
		}
		upgrade := websocket.Upgrader{
			HandshakeTimeout: 5 * time.Second,
			CheckOrigin: func(r *http.Request) bool {
				return expected != "" && r.Header.Get("Origin") == expected
			},
		}
		conn, err := upgrade.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()
		ctx, cancel := context.WithCancel(r.Context())
		defer cancel()
		conn.SetReadLimit(256)
		go func() {
			// Only control frames are expected. Disconnect or an application
			// frame ends the subscription, releasing its budget promptly.
			_, _, _ = conn.ReadMessage()
			cancel()
		}()
		a.watchNotifications(ctx, realm, cookie(r, realm+"_session"), session.Principal, func(event, revision string) bool {
			if conn.SetWriteDeadline(time.Now().Add(5*time.Second)) != nil {
				return false
			}
			return conn.WriteJSON(struct {
				Event    string `json:"event"`
				Revision string `json:"revision,omitempty"`
			}{event, revision}) == nil
		})
		return
	}

	rc := http.NewResponseController(w)
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("X-Accel-Buffering", "no")
	write := func(message string) bool {
		if rc.SetWriteDeadline(time.Now().Add(10*time.Second)) != nil {
			return false
		}
		if _, err := fmt.Fprint(w, message); err != nil || rc.Flush() != nil {
			return false
		}
		return rc.SetWriteDeadline(time.Time{}) == nil
	}
	if !write("retry: 5000\n\n") {
		return
	}
	a.watchNotifications(r.Context(), realm, cookie(r, realm+"_session"), session.Principal, func(event, revision string) bool {
		switch event {
		case "heartbeat":
			return write(": heartbeat\n\n")
		case "session-expired":
			return write("event: session-expired\ndata: {}\n\n")
		default:
			payload, _ := json.Marshal(map[string]string{"revision": revision})
			return write("event: invalidate\ndata: " + string(payload) + "\n\n")
		}
	})
}

func (a Auth) watchNotifications(ctx context.Context, realm, token string, principal int64, send func(string, string) bool) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	poll := time.NewTicker(3 * time.Second)
	defer poll.Stop()
	heartbeat := time.NewTicker(15 * time.Second)
	defer heartbeat.Stop()
	last := ""
	for {
		current, err := a.Service.Authenticate(ctx, realm, token)
		if err != nil || current.Principal != principal {
			if ctx.Err() == nil && (err == nil || err == identity.ErrSession) {
				send("session-expired", "")
			}
			return
		}
		if realm == "provider" && a.Money != nil && a.Money.SubscriptionOnly() {
			if state, e := a.accessState(ctx, principal); e != nil || state != "allowed" {
				return
			}
		}
		revision, err := a.Shop.RealmNotificationRevision(ctx, realm, principal)
		if err != nil {
			return
		}
		if revision != last && !send("invalidate", revision) {
			return
		}
		last = revision
		select {
		case <-ctx.Done():
			return
		case <-poll.C:
		case <-heartbeat.C:
			if !send("heartbeat", "") {
				return
			}
		}
	}
}
