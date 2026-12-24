package httpapi

import (
	"context"
	"testing"
	"time"
)

func TestHeartbeatDoesNotPoll(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	poll, beat := make(chan time.Time, 1), make(chan time.Time, 1)
	beat <- time.Time{}
	checks := 0
	var events string
	reason := runNotificationLoop(ctx, poll, beat, func() (string, string) {
		checks++
		switch checks {
		case 1:
			return "rev", ""
		case 2:
			return "", "session-expired"
		default:
			t.Fatal("unexpected poll")
			return "", ""
		}
	}, func(event, rev string) bool {
		events += event + ";"
		if event == "heartbeat" {
			if rev != "" {
				t.Fatal("heartbeat exposed revision")
			}
			if events == "invalidate;heartbeat;" {
				beat <- time.Time{}
			} else {
				poll <- time.Time{}
			}
		}
		return true
	})
	if reason != "session-expired" || checks != 2 || events != "invalidate;heartbeat;heartbeat;session-expired;" {
		t.Fatalf("%s %d %s", reason, checks, events)
	}
}

func TestStreamStopsOnFailedWriteOrRevocation(t *testing.T) {
	for _, failure := range []string{"write_error", "denied", "revision_error", "auth_error", "policy_error", "cancelled"} {
		t.Run(failure, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			sends := 0
			got := runNotificationLoop(ctx, nil, nil, func() (string, string) {
				if failure == "cancelled" {
					cancel()
					return "private", ""
				}
				if failure == "write_error" {
					return "rev", ""
				}
				return "", failure
			}, func(string, string) bool { sends++; return false })
			if got != failure || (sends == 1) != (failure == "write_error") {
				t.Fatalf("reason %s, sends %d", got, sends)
			}
		})
	}
}
