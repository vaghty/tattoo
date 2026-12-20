package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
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
		a.watchNotifications(ctx, "ws", realm, cookie(r, realm+"_session"), session.Principal, func(event, revision string) bool {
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
	a.watchNotifications(r.Context(), "sse", realm, cookie(r, realm+"_session"), session.Principal, func(event, revision string) bool {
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

var (
	streamMeter     = otel.Meter("vaghty.stream")
	streamActive, _ = streamMeter.Int64UpDownCounter("vaghty.stream.active")
	streamChecks, _ = streamMeter.Int64Counter("vaghty.stream.checks")
	streamHints, _  = streamMeter.Int64Counter("vaghty.stream.hints")
	streamClosed, _ = streamMeter.Int64Counter("vaghty.stream.closed")
)

func (a Auth) watchNotifications(ctx context.Context, transport, realm, token string, principal int64, send func(string, string) bool) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	poll := time.NewTicker(3 * time.Second)
	defer poll.Stop()
	heartbeat := time.NewTicker(15 * time.Second)
	defer heartbeat.Stop()

	// Only server-defined dimensions. Never export session or revision values.
	labels := attribute.NewSet(attribute.String("transport", transport), attribute.String("realm", realm))
	option := metric.WithAttributeSet(labels)
	streamActive.Add(ctx, 1, option)
	defer streamActive.Add(context.WithoutCancel(ctx), -1, option)
	reason := runNotificationLoop(ctx, poll.C, heartbeat.C, func() (string, string) {
		streamChecks.Add(ctx, 1, option)
		current, err := a.Service.Authenticate(ctx, realm, token)
		if err != nil && err != identity.ErrSession {
			return "", "auth_error"
		}
		if err != nil || current.Principal != principal {
			return "", "session-expired"
		}
		if realm == "provider" && a.Money != nil && a.Money.SubscriptionOnly() {
			state, e := a.accessState(ctx, principal)
			if e != nil {
				return "", "policy_error"
			}
			if state != "allowed" {
				return "", "denied"
			}
		}
		revision, err := a.Shop.RealmNotificationRevision(ctx, realm, principal)
		if err != nil {
			return "", "revision_error"
		}
		return revision, ""
	}, func(event, revision string) bool {
		ok := send(event, revision)
		if ok && event == "invalidate" {
			streamHints.Add(ctx, 1, option)
		}
		return ok
	})
	streamClosed.Add(context.WithoutCancel(ctx), 1, option, metric.WithAttributes(attribute.String("reason", reason)))
}

// Heartbeats only keep the connection live. Do not start a second database
// check when the 15 second heartbeat coincides with the 3 second poll.
func runNotificationLoop(ctx context.Context, poll, heartbeat <-chan time.Time, check func() (revision, reason string), send func(string, string) bool) string {
	last := ""
	for {
		if ctx.Err() != nil {
			return "cancelled"
		}
		revision, reason := check()
		if ctx.Err() != nil {
			return "cancelled"
		}
		if reason != "" {
			if reason == "session-expired" {
				send("session-expired", "")
			}
			return reason
		}
		if revision != last && !send("invalidate", revision) {
			return "write_error"
		}
		last = revision
		if !waitForNotificationPoll(ctx, poll, heartbeat, send) {
			if ctx.Err() != nil {
				return "cancelled"
			}
			return "write_error"
		}
	}
}

func waitForNotificationPoll(ctx context.Context, poll, heartbeat <-chan time.Time, send func(string, string) bool) bool {
	for {
		select {
		case <-ctx.Done():
			return false
		case <-poll:
			return true
		case <-heartbeat:
			if !send("heartbeat", "") {
				return false
			}
		}
	}
}
