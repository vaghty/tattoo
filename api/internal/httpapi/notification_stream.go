package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	"vaghty.com/barbers/internal/identity"
)

// A stream's cookies still need exact-origin confinement. Browser SSE may omit
// Origin on a same-origin GET; keep that legacy path, but never accept an
// explicitly foreign or ambiguous Origin or cross-origin fetch metadata.
func notificationStreamOriginAllowed(r *http.Request, expected string, websocket bool) bool {
	if expected == "" {
		return false
	}
	origins := r.Header.Values("Origin")
	if len(origins) == 0 {
		if websocket {
			return false
		}
	} else if len(origins) != 1 || origins[0] != expected {
		return false
	}
	sites := r.Header.Values("Sec-Fetch-Site")
	return len(sites) == 0 || (len(sites) == 1 && (sites[0] == "same-origin" || sites[0] == "none"))
}

// Both transports carry hints only. Inbox contents are fetched separately under
// the current session. The caller owns per-principal and global stream limits.
func (a Auth) notificationStream(w http.ResponseWriter, r *http.Request, realm string, session identity.Session) {
	expected := effectiveOrigin(r, a.Origin)
	isWebSocket := websocket.IsWebSocketUpgrade(r)
	if !notificationStreamOriginAllowed(r, expected, isWebSocket) {
		Fail(w, r, http.StatusForbidden, "request.origin", "این درخواست از نشانی مجاز ارسال نشده است.")
		return
	}
	if isWebSocket {
		upgrade := websocket.Upgrader{
			HandshakeTimeout: 5 * time.Second,
			CheckOrigin: func(r *http.Request) bool {
				return notificationStreamOriginAllowed(r, expected, true)
			},
		}
		conn, err := upgrade.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		ctx, stop := startNotificationSocket(r.Context(), conn, notificationPongWait)
		if stop == nil {
			return
		}
		defer stop()
		a.watchNotifications(ctx, "ws", realm, cookie(r, realm+"_session"), session, func(event, revision string) bool {
			return writeNotificationSocket(conn, event, revision, 5*time.Second)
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
	a.watchNotifications(r.Context(), "sse", realm, cookie(r, realm+"_session"), session, func(event, revision string) bool {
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

// Include connection acquisition, auth, policy and revision in one bounded
// budget. PostgreSQL statement_timeout alone does not bound pool acquisition.
const notificationCheckTimeout = time.Second

func (a Auth) watchNotifications(ctx context.Context, transport, realm, token string, session identity.Session, send func(string, string) bool) {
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
	lastCheckedRevision := ""
	reason := runNotificationLoop(ctx, poll.C, heartbeat.C, func() (string, string) {
		streamChecks.Add(ctx, 1, option)
		check, cancelCheck := context.WithTimeout(ctx, notificationCheckTimeout)
		defer cancelCheck()
		if reason := a.authorizeNotificationStream(check, realm, token, session); reason != "" {
			return "", reason
		}
		revision, err := a.Shop.RealmNotificationRevision(check, realm, session.Principal)
		if err != nil {
			return "", "revision_error"
		}
		// If auth succeeded and a concurrent revocation committed during the
		// revision query, do not disclose the changed revision. Recheck only
		// on actual invalidations, not every unchanged poll.
		if revision != lastCheckedRevision {
			if reason := a.authorizeNotificationStream(check, realm, token, session); reason != "" {
				return "", reason
			}
		}
		if check.Err() != nil {
			return "", "revision_error"
		}
		lastCheckedRevision = revision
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

// Reauthorize the exact initial session, not merely an account with the
// same principal. An admitted write can still race a subsequent revocation;
// the stream carries only scoped hints and REST requires fresh authorization.
func (a Auth) authorizeNotificationStream(ctx context.Context, realm, token string, session identity.Session) string {
	current, err := a.Service.Authenticate(ctx, realm, token)
	if err != nil && !errors.Is(err, identity.ErrSession) {
		return "auth_error"
	}
	if err != nil || current.Realm != realm || current.Realm != session.Realm || current.ID != session.ID || current.Principal != session.Principal {
		return "session-expired"
	}
	if realm == "provider" && a.Money != nil && a.Money.SubscriptionOnly() {
		state, err := a.accessState(ctx, session.Principal)
		if err != nil {
			return "policy_error"
		}
		if state != "allowed" {
			return "denied"
		}
	}
	return ""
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
