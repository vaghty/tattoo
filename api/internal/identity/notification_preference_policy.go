package identity

import "time"

// OptionalPushDisposition is a preference result only. It never grants remote
// channel permission, enables a producer, or changes in-app/SMS handling.
type OptionalPushDisposition string

const (
	// No recognized optional kind. Leave its existing policy unchanged; this
	// must not be interpreted as affirmative authorization to send push.
	OptionalPushNotApplicable OptionalPushDisposition = "not_applicable"
	OptionalPushAllowed       OptionalPushDisposition = "allowed_by_preferences"
	OptionalPushSuppressed    OptionalPushDisposition = "disabled_by_preferences"
	OptionalPushDeferred      OptionalPushDisposition = "quiet_hours"
)

// OptionalPushDecision contains no recipient, message, or vendor information.
// RetryAt is set only for a quiet-hours deferral; it is the next instant for
// re-evaluation, NOT a send deadline or instruction to enqueue. A caller must
// still recheck current owner and preferences, relevance/expiry, receipts,
// binding, flags and delivery constraints. An error yields a zero decision,
// never permission. The dispatcher calls this only for the bounded kinds.
type OptionalPushDecision struct {
	Category    string
	Disposition OptionalPushDisposition
	RetryAt     time.Time
}

// OptionalPushPreferenceCategory is the exact current-kind recognition shared
// by the dispatcher and pure evaluator. Empty is not applicable.
func OptionalPushPreferenceCategory(kind string) string {
	switch kind {
	case "appointment.in_progress", "appointment.completed":
		return "appointments"
	case "review.comment", "review.reply":
		return "reviews"
	default:
		return ""
	}
}

// EvaluateOptionalPush applies a trusted, current account preference snapshot
// to the exact, bounded set of existing optional inbox event kinds:
// appointment status hints (042) and P2 review conversation hints (062).
// Not enough is established to classify consultation state outcomes, other
// commitments, future reminder or digest producers, or subscription/security
// events. All are not applicable here. In-app, transactional SMS, unknown kind
// handling and existing remote policy are independent; DispatchEnforced is
// deliberately unchanged. Input must use the actual inbox kind, not SMS facts
// such as the bare status "completed".
func (p NotificationPreferences) EvaluateOptionalPush(kind string, at time.Time) (OptionalPushDecision, error) {
	category := OptionalPushPreferenceCategory(kind)
	var enabled bool
	switch category {
	case "appointments":
		enabled = p.Push.Appointments
	case "reviews":
		enabled = p.Push.Reviews
	default:
		return OptionalPushDecision{Disposition: OptionalPushNotApplicable}, nil
	}
	if p.SchemaVersion != 1 || p.Version < 1 {
		return OptionalPushDecision{}, ErrNotificationPreferences
	}
	quiet, err := p.QuietHours.Contains(at)
	if err != nil {
		return OptionalPushDecision{}, err
	}
	result := OptionalPushDecision{Category: category, Disposition: OptionalPushAllowed}
	if !enabled {
		result.Disposition = OptionalPushSuppressed
		return result, nil
	}
	if !quiet {
		return result, nil
	}
	until, err := nextQuietHoursExit(p.QuietHours, at)
	if err != nil {
		return OptionalPushDecision{}, err
	}
	result.Disposition, result.RetryAt = OptionalPushDeferred, until
	return result, nil
}

// nextQuietHoursExit finds the earliest non-quiet instant in the fixed Tehran
// zone, rather than assuming a day is always exactly 24 elapsed hours. Work is
// bounded by zone transitions, not individual minutes. Historically Tehran's
// wall clock jumped forward/back; reevaluate at those actual instants so a
// skipped end minute or repeated hour does not defer incorrectly.
// Called only for an already validated instant inside an enabled window.
func nextQuietHoursExit(q NotificationQuietHours, at time.Time) (time.Time, error) {
	_, end, err := q.minutes()
	if err != nil {
		return time.Time{}, err
	}
	location, err := time.LoadLocation(notificationPreferenceTimeZone)
	if err != nil {
		return time.Time{}, err
	}
	startAt := at
	for range 4 { // Tehran has at most one transition in a civil day.
		quiet, err := q.Contains(at)
		if err != nil {
			return time.Time{}, err
		}
		if !quiet {
			if !at.After(startAt) {
				return time.Time{}, ErrNotificationPreferences
			}
			return at.UTC(), nil
		}
		local := at.In(location)
		elapsed := time.Duration(local.Hour()*60+local.Minute())*time.Minute + time.Duration(local.Second())*time.Second + time.Duration(local.Nanosecond())
		remain := time.Duration(end)*time.Minute - elapsed
		if remain <= 0 {
			remain += 24 * time.Hour
		}
		candidate := at.Add(remain)
		_, transition := local.ZoneBounds()
		if transition.IsZero() || candidate.Before(transition) {
			return candidate.UTC(), nil
		}
		// If the transition is exactly at the nominal end, the local clock
		// may still be quiet after the offset changes. Check the actual time.
		if !transition.After(at) {
			return time.Time{}, ErrNotificationPreferences
		}
		at = transition
	}
	return time.Time{}, ErrNotificationPreferences
}
