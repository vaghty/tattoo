package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func testNotificationSocket(t *testing.T, run func(*websocket.Conn)) *websocket.Conn {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer conn.Close()
		run(conn)
	}))
	t.Cleanup(server.Close)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	conn, resp, err := websocket.DefaultDialer.DialContext(ctx, "ws"+strings.TrimPrefix(server.URL, "http"), nil)
	if err != nil {
		if resp != nil && resp.Body != nil {
			resp.Body.Close()
		}
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

func awaitSocketStop(t *testing.T, done <-chan struct{}) {
	t.Helper()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("notification reader did not terminate")
	}
}

func TestNotificationSocketApplicationFrameCancels(t *testing.T) {
	done := make(chan struct{})
	client := testNotificationSocket(t, func(conn *websocket.Conn) {
		defer close(done)
		ctx, stop := startNotificationSocket(context.Background(), conn, time.Second)
		if stop == nil {
			t.Error("failed to start notification read pump")
			return
		}
		defer stop()
		<-ctx.Done()
	})
	if err := client.WriteMessage(websocket.TextMessage, []byte("unexpected application message")); err != nil {
		t.Fatal(err)
	}
	awaitSocketStop(t, done)
}

func TestNotificationSocketStopJoinsBlockedReader(t *testing.T) {
	started := make(chan struct{})
	stopNow := make(chan struct{})
	done := make(chan struct{})
	testNotificationSocket(t, func(conn *websocket.Conn) {
		defer close(done)
		_, stop := startNotificationSocket(context.Background(), conn, time.Minute)
		if stop == nil {
			t.Error("failed to start notification read pump")
			close(started)
			return
		}
		close(started)
		<-stopNow
		stop()
	})
	awaitSocketStop(t, started)
	close(stopNow)
	awaitSocketStop(t, done)
}

func TestNotificationSocketSilentPeerTimesOut(t *testing.T) {
	done := make(chan struct{})
	testNotificationSocket(t, func(conn *websocket.Conn) {
		defer close(done)
		ctx, stop := startNotificationSocket(context.Background(), conn, 100*time.Millisecond)
		if stop == nil {
			t.Error("failed to start notification read pump")
			return
		}
		defer stop()
		<-ctx.Done()
	})
	// A silent peer never reads control frames or sends a pong.
	awaitSocketStop(t, done)
}

func TestNotificationSocketHeartbeatPreservesHintAndPings(t *testing.T) {
	done := make(chan struct{})
	heartbeatReady := make(chan struct{})
	client := testNotificationSocket(t, func(conn *websocket.Conn) {
		defer close(done)
		_, stop := startNotificationSocket(context.Background(), conn, time.Second)
		if stop == nil {
			t.Error("failed to start notification read pump")
			return
		}
		defer stop()
		<-heartbeatReady
		if !writeNotificationSocket(conn, "heartbeat", "", time.Second) {
			t.Error("failed to write notification heartbeat")
		}
	})
	pings := 0
	client.SetPingHandler(func(data string) error {
		pings++
		return client.WriteControl(websocket.PongMessage, []byte(data), time.Now().Add(time.Second))
	})
	close(heartbeatReady)
	_ = client.SetReadDeadline(time.Now().Add(2 * time.Second))
	var frame struct {
		Event    string `json:"event"`
		Revision string `json:"revision"`
	}
	if err := client.ReadJSON(&frame); err != nil {
		t.Fatal(err)
	}
	if pings != 1 || frame.Event != "heartbeat" || frame.Revision != "" {
		t.Fatalf("unexpected heartbeat: ping=%d frame=%+v", pings, frame)
	}
	awaitSocketStop(t, done)
}
