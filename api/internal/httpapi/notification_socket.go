package httpapi

import (
	"context"
	"time"

	"github.com/gorilla/websocket"
)

const notificationPongWait = 60 * time.Second

// startNotificationSocket owns the one read pump for the lifetime of a hint
// stream. Only control frames are permitted; an application message or a
// missed pong closes the logical subscription. Closing the connection before
// joining the read pump guarantees that no reader outlives the stream budget.
func startNotificationSocket(parent context.Context, conn *websocket.Conn, pongWait time.Duration) (context.Context, func()) {
	ctx, cancel := context.WithCancel(parent)
	conn.SetReadLimit(256)
	if err := conn.SetReadDeadline(time.Now().Add(pongWait)); err != nil {
		cancel()
		_ = conn.Close()
		return ctx, nil
	}
	conn.SetPongHandler(func(string) error {
		return conn.SetReadDeadline(time.Now().Add(pongWait))
	})
	// A stalled watch/write must not keep the transport alive after request
	// cancellation. Closing is safe concurrently with reads/writes; the same
	// cleanup barrier joins both the reader and any cancellation callback.
	closeDone := make(chan struct{})
	stopClose := context.AfterFunc(ctx, func() {
		_ = conn.Close()
		close(closeDone)
	})
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer cancel()
		// ReadMessage handles ping/pong/close control frames internally.
		// Any application frame, read deadline or disconnect ends the stream.
		_, _, _ = conn.ReadMessage()
	}()
	return ctx, func() {
		stopped := stopClose()
		cancel()
		_ = conn.Close()
		<-done
		if !stopped {
			<-closeDone
		}
	}
}

// Keep the existing application-level heartbeat and invalidation protocol.
// A WS ping at the heartbeat interval detects half-open connections even when
// the application sends no requests. The sole writer has a bounded deadline.
func writeNotificationSocket(conn *websocket.Conn, event, revision string, writeWait time.Duration) bool {
	deadline := time.Now().Add(writeWait)
	if event == "heartbeat" {
		if err := conn.WriteControl(websocket.PingMessage, nil, deadline); err != nil {
			return false
		}
	}
	if err := conn.SetWriteDeadline(deadline); err != nil {
		return false
	}
	return conn.WriteJSON(struct {
		Event    string `json:"event"`
		Revision string `json:"revision,omitempty"`
	}{event, revision}) == nil
}
