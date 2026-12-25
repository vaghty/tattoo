package identity

import (
	"context"
	"errors"
	"testing"
	"time"
)

func assertOptionalPushDecision(t *testing.T, p NotificationPreferences, kind string, at time.Time, category string, disposition OptionalPushDisposition, retryAt time.Time) {
	t.Helper()
	got, err := p.EvaluateOptionalPush(kind, at)
	if err != nil || got.Category != category || got.Disposition != disposition || !got.RetryAt.Equal(retryAt) {
		t.Fatalf("kind %q at %s: got %+v err=%v, want %s/%s/%s", kind, at, got, err, category, disposition, retryAt)
	}
}

func TestOptionalPushPolicyExactKindScope(t *testing.T) {
	p := defaultNotificationPreferences()
	at := time.Date(2026, 12, 25, 16, 0, 0, 0, time.UTC)
	for _, tc := range []struct{ kind, category string }{
		{"appointment.in_progress", "appointments"},
		{"appointment.completed", "appointments"},
		{"review.comment", "reviews"},
		{"review.reply", "reviews"},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			assertOptionalPushDecision(t, p, tc.kind, at, tc.category, OptionalPushAllowed, time.Time{})
			x := p
			// Every other toggle, including settings for future categories, must
			// be independent. No one can opt into a new producer by this policy.
			x.Push = NotificationPushPreferences{}
			if tc.category == "appointments" {
				x.Push.Appointments = true
			} else {
				x.Push.Reviews = true
			}
			assertOptionalPushDecision(t, x, tc.kind, at, tc.category, OptionalPushAllowed, time.Time{})
			x.Push = NotificationPushPreferences{Appointments: true, Consultations: true, Reviews: true, Reminders: true, Subscriptions: true, Digest: true}
			if tc.category == "appointments" {
				x.Push.Appointments = false
			} else {
				x.Push.Reviews = false
			}
			assertOptionalPushDecision(t, x, tc.kind, at, tc.category, OptionalPushSuppressed, time.Time{})
			x.QuietHours.Enabled = true
			assertOptionalPushDecision(t, x, tc.kind, at.Add(8*time.Hour), tc.category, OptionalPushSuppressed, time.Time{})
		})
	}
	p.Push = NotificationPushPreferences{}
	p.QuietHours.Enabled = true
	// Recognition is exact and conservative. None of these are new remote
	// authorizations, nor may quiet hours or toggles veto their existing path.
	for _, kind := range []string{
		"auth.otp_requested", "security.new_session", "security.session_revoked", "security.revoke_others", "security.suspicious_activity",
		"appointment.confirmed", "appointment.cancelled", "appointment.rescheduled", "appointment.no_show", "appointment.payment", "appointment.settlement_requested",
		"appointment.reminder.24h", "appointment.reminder.2h", "appointment.reminder.15m", "booking_request.requested", "custom_booking_request.requested",
		"tattoo.requested", "consultation.clarification_requested", "consultation.answer_received", "booking_request.offered", "custom_booking_request.offered",
		"booking_request.offer_revised", "booking_request.offer_accepted", "booking_request.declined", "custom_booking_request.declined", "booking_request.cancelled",
		"custom_booking_request.cancelled", "booking_request.expired", "custom_booking_request.expired", "booking_request.offer_expiring", "booking_request.reopened",
		"booking_request.payment_failed_retryable", "custom_booking_request.payment_failed_retryable", "review.reminder", "subscription.activated", "subscription.renewed",
		"subscription.expiring.7d", "subscription.expiring.24h", "subscription.expired", "subscription.payment_failed", "provider.daily_agenda", "provider.pending_requests_digest",
		"system.service_disruption", "system.test", "fixture.extension", "completed", "in_progress", "Review.comment", " review.reply", "review.reply ", "review.reply.other", "appointment.completed.extra", "",
	} {
		t.Run("unchanged/"+kind, func(t *testing.T) {
			assertOptionalPushDecision(t, p, kind, at.Add(8*time.Hour), "", OptionalPushNotApplicable, time.Time{})
			assertOptionalPushDecision(t, NotificationPreferences{}, kind, time.Time{}, "", OptionalPushNotApplicable, time.Time{})
		})
	}
}

func TestOptionalPushPolicyTehranDeferralBoundaries(t *testing.T) {
	loc, err := time.LoadLocation(notificationPreferenceTimeZone)
	if err != nil {
		t.Fatal(err)
	}
	local := func(day, hour, minute, second int) time.Time {
		return time.Date(2026, time.December, day, hour, minute, second, 0, loc).UTC()
	}
	for _, tc := range []struct {
		name, start, end string
		enabled          bool
		at, retryAt      time.Time
	}{
		{"disabled", "22:00", "08:00", false, local(25, 23, 0, 0), time.Time{}},
		{"before", "22:00", "08:00", true, local(25, 21, 59, 59), time.Time{}},
		{"start", "22:00", "08:00", true, local(25, 22, 0, 0), local(26, 8, 0, 0)},
		{"near-midnight", "22:00", "08:00", true, local(25, 23, 59, 59), local(26, 8, 0, 0)},
		{"midnight", "22:00", "08:00", true, local(26, 0, 0, 0), local(26, 8, 0, 0)},
		{"near-end", "22:00", "08:00", true, local(26, 7, 59, 59).Add(987654321 * time.Nanosecond), local(26, 8, 0, 0)},
		{"end-exclusive", "22:00", "08:00", true, local(26, 8, 0, 0), time.Time{}},
		{"daytime-before", "09:15", "11:30", true, local(25, 9, 14, 59), time.Time{}},
		{"daytime-start", "09:15", "11:30", true, local(25, 9, 15, 0), local(25, 11, 30, 0)},
		{"daytime-end", "09:15", "11:30", true, local(25, 11, 30, 0), time.Time{}},
		{"end-at-midnight", "22:00", "00:00", true, local(25, 22, 30, 0), local(26, 0, 0, 0)},
		{"historical-forward-gap", "23:00", "00:30", true, time.Date(2021, 3, 21, 20, 0, 0, 0, time.UTC), time.Date(2021, 3, 21, 20, 30, 0, 0, time.UTC)},
		{"historical-backward-extension", "22:00", "00:30", true, time.Date(2021, 9, 21, 19, 0, 0, 0, time.UTC), time.Date(2021, 9, 21, 21, 0, 0, 0, time.UTC)},
		{"historical-backward-exit", "23:15", "00:30", true, time.Date(2021, 9, 21, 19, 0, 0, 0, time.UTC), time.Date(2021, 9, 21, 19, 30, 0, 0, time.UTC)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := defaultNotificationPreferences()
			p.QuietHours = NotificationQuietHours{Enabled: tc.enabled, Start: tc.start, End: tc.end, Timezone: notificationPreferenceTimeZone}
			want := OptionalPushAllowed
			if !tc.retryAt.IsZero() {
				want = OptionalPushDeferred
			}
			// Different input representations of the same instant are equivalent.
			for _, at := range []time.Time{tc.at, tc.at.In(loc), tc.at.In(time.FixedZone("Other", -3*60*60))} {
				assertOptionalPushDecision(t, p, "review.reply", at, "reviews", want, tc.retryAt)
			}
			if want == OptionalPushDeferred {
				if !tc.retryAt.After(tc.at) {
					t.Fatal("expected future deferral")
				}
				assertOptionalPushDecision(t, p, "review.reply", tc.retryAt.Add(-time.Nanosecond), "reviews", OptionalPushDeferred, tc.retryAt)
				assertOptionalPushDecision(t, p, "review.reply", tc.retryAt, "reviews", OptionalPushAllowed, time.Time{})
			}
		})
	}
}

// Check an entire modern Tehran civil day, including degenerate one-minute
// quiet/non-quiet windows. The expected clock arithmetic is independent of
// the evaluator and exercises both shapes at every possible local minute.
func TestOptionalPushPolicyEveryCivilMinute(t *testing.T) {
	loc, err := time.LoadLocation(notificationPreferenceTimeZone)
	if err != nil {
		t.Fatal(err)
	}
	base := time.Date(2026, 12, 25, 0, 0, 0, 0, loc).UTC()
	for _, limits := range [][2]int{{22 * 60, 8 * 60}, {9*60 + 15, 11*60 + 30}, {0, 1}, {1, 0}, {1439, 0}} {
		p := defaultNotificationPreferences()
		p.QuietHours = NotificationQuietHours{Enabled: true, Start: notificationClockString(limits[0]), End: notificationClockString(limits[1]), Timezone: notificationPreferenceTimeZone}
		for minute := range 1440 {
			at := base.Add(time.Duration(minute) * time.Minute)
			span := (limits[1] - limits[0] + 1440) % 1440
			position := (minute - limits[0] + 1440) % 1440
			want, until := OptionalPushAllowed, time.Time{}
			if position < span {
				want = OptionalPushDeferred
				until = at.Add(time.Duration(span-position) * time.Minute)
			}
			assertOptionalPushDecision(t, p, "appointment.in_progress", at, "appointments", want, until)
		}
	}
}

func TestOptionalPushPolicyInvalidSnapshotIsNotPermission(t *testing.T) {
	for _, mutate := range []func(*NotificationPreferences){
		func(p *NotificationPreferences) { p.SchemaVersion = 0 },
		func(p *NotificationPreferences) { p.SchemaVersion = 2 },
		func(p *NotificationPreferences) { p.Version = 0 },
		func(p *NotificationPreferences) { p.QuietHours.Start = "24:00" },
		func(p *NotificationPreferences) { p.QuietHours.End = p.QuietHours.Start },
		func(p *NotificationPreferences) { p.QuietHours.Timezone = "UTC" },
	} {
		p := defaultNotificationPreferences()
		mutate(&p)
		if got, e := p.EvaluateOptionalPush("review.reply", time.Now()); !errors.Is(e, ErrNotificationPreferences) || got != (OptionalPushDecision{}) {
			t.Fatalf("invalid snapshot was treated as successful policy: %+v %v", got, e)
		}
	}
	if got, e := defaultNotificationPreferences().EvaluateOptionalPush("review.reply", time.Time{}); !errors.Is(e, ErrNotificationPreferences) || got != (OptionalPushDecision{}) {
		t.Fatalf("zero clock was treated as successful policy: %+v %v", got, e)
	}
}

func TestOptionalPushPolicyPersistedAccountSnapshot(t *testing.T) {
	s, phone := setup(t)
	ctx := context.Background()
	first := signIn(t, s, "provider", phone)
	second := nextFamily(t, s, "provider", phone)
	customer := nextFamily(t, s, "customer", phone)
	// 23:30 Tehran on Dec 25.
	at := time.Date(2026, 12, 25, 20, 0, 0, 0, time.UTC)
	retryAt := time.Date(2026, 12, 26, 4, 30, 0, 0, time.UTC)
	def, err := s.NotificationPreferences(ctx, first)
	if err != nil || def != defaultNotificationPreferences() {
		t.Fatal("missing default preferences", def, err)
	}
	assertOptionalPushDecision(t, def, "review.comment", at, "reviews", OptionalPushAllowed, time.Time{})
	patch := preferencePatch(t, `{"push":{"reviews":false},"quiet_hours":{"enabled":true}}`)
	written, err := s.PatchNotificationPreferences(ctx, first, patch, def.Version)
	if err != nil || written.Version != 2 || written.DispatchEnforced {
		t.Fatal("preference storage semantics changed", written, err)
	}
	read, err := s.NotificationPreferences(ctx, second)
	if err != nil || read != written || read.DispatchEnforced {
		t.Fatal("same-account different device preference mismatch", read, err)
	}
	assertOptionalPushDecision(t, read, "review.comment", at, "reviews", OptionalPushSuppressed, time.Time{})
	assertOptionalPushDecision(t, read, "appointment.completed", at, "appointments", OptionalPushDeferred, retryAt)
	assertOptionalPushDecision(t, read, "appointment.confirmed", at, "", OptionalPushNotApplicable, time.Time{})
	assertOptionalPushDecision(t, read, "security.new_session", at, "", OptionalPushNotApplicable, time.Time{})
	foreign, err := s.NotificationPreferences(ctx, customer)
	if err != nil || foreign != def {
		t.Fatal("different realm inherited preferences", foreign, err)
	}
	assertOptionalPushDecision(t, foreign, "review.reply", at, "reviews", OptionalPushAllowed, time.Time{})
}
