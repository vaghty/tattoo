package shop

import (
	"context"
	"net/netip"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestNearbyDiscoveryRateScopes(t *testing.T) {
	for _, test := range []struct {
		in, want string
	}{
		{"192.0.2.2", "geo-nearby/v1:192.0.2.2"},
		{"::ffff:192.0.2.2", "geo-nearby/v1:192.0.2.2"},
		{"2001:db8:aaaa:1::1", "geo-nearby/v1:2001:db8:aaaa:1::/64"},
		{"2001:db8:aaaa:1::abcd", "geo-nearby/v1:2001:db8:aaaa:1::/64"},
		{"2001:db8:aaaa:2::1", "geo-nearby/v1:2001:db8:aaaa:2::/64"},
		{"unknown", ""},
		{"192.0.2.2, 192.0.2.3", ""},
		{"fe80::1%eth0", ""},
		{"0.0.0.0", ""},
		{"ff02::1", ""},
	} {
		if got := nearbyRateScope(test.in); got != test.want {
			t.Errorf("%q: got %q; want %q", test.in, got, test.want)
		}
	}
	if ok, err := (Store{}).NearbyDiscoveryRate(context.Background(), "192.0.2.2"); ok || err == nil {
		t.Fatalf("missing admission dependencies did not fail closed: %v %v", ok, err)
	}
}

func TestNearbyDiscoveryRateAtomicAndIsolated(t *testing.T) {
	s, _ := fixture(t)
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	if ok, err := s.NearbyDiscoveryRate(ctx, "unknown"); ok || err != nil {
		t.Fatalf("unknown peer: %v %v", ok, err)
	}

	// A fixed window can roll over mid-test. Exercise two separate networks
	// at most, checking the result only when the DB window stayed unchanged.
	for attempt := range 2 {
		base := netip.AddrFrom16([16]byte{0x20, 0x01, 0xd, 0xb8, 0x24, 0xab, 0, byte(attempt), 0, 0, 0, 0, 0, 0, 0, 1})
		peer := base.String()
		scope := nearbyRateScope(peer)
		readWindow := func() time.Time {
			t.Helper()
			var stamp time.Time
			if err := s.DB.QueryRow(ctx, `SELECT date_trunc('minute',clock_timestamp())`).Scan(&stamp); err != nil {
				t.Fatal(err)
			}
			return stamp
		}
		window := readWindow()
		start := make(chan struct{})
		outcomes := make(chan error, 24)
		var total atomic.Int32
		var group sync.WaitGroup
		for range 24 {
			group.Go(func() {
				<-start
				ok, err := s.NearbyDiscoveryRate(ctx, peer)
				if ok {
					total.Add(1)
				}
				outcomes <- err
			})
		}
		close(start)
		group.Wait()
		close(outcomes)
		for err := range outcomes {
			if err != nil {
				t.Fatal(err)
			}
		}
		if !readWindow().Equal(window) {
			continue
		}
		if total.Load() != nearbyPerMinute {
			t.Fatalf("admitted %d requests, want %d", total.Load(), nearbyPerMinute)
		}
		key := []byte(s.Identity.SignBookingQuote([]byte(scope)))
		var stored []byte
		var requests int
		if err := s.DB.QueryRow(ctx, `SELECT key,requests FROM public_booking_rates WHERE key=$1 AND window_start=$2`,
			key, window).Scan(&stored, &requests); err != nil || requests != 24 || strings.Contains(string(stored), peer) {
			t.Fatalf("counter/digest expectation: requests %d (%v)", requests, err)
		}
		ok, err := s.PublicBookingRate(ctx, peer)
		if !ok || err != nil {
			t.Fatalf("nearby budget consumed booking budget: %v %v", ok, err)
		}

		if !readWindow().Equal(window) {
			continue
		}
		bookingKey := []byte(s.Identity.SignBookingQuote([]byte("public-rate:" + peer)))
		if err := s.DB.QueryRow(ctx, `SELECT requests FROM public_booking_rates WHERE key=$1 AND window_start=$2`,
			bookingKey, window).Scan(&requests); err != nil || requests != 1 {
			t.Fatalf("isolated booking admission count=%d (%v)", requests, err)
		}

		canceled, stop := context.WithCancel(ctx)
		stop()
		if ok, err := s.NearbyDiscoveryRate(canceled, peer); ok || err == nil {
			t.Fatalf("failed DB request passed admission: %v %v", ok, err)
		}
		return
	}
	t.Fatal("two fixed-window boundaries prevented reliable rate assertions")
}
