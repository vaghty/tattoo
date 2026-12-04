# Independent appointment ratings

The latest founder requirement keeps three separate objects:

- General business score: one editable row per verified customer account
  and business. No booking is required. Only these rows supply the public
  general business average.
- Comments and discussion: no rating or booking is required; verified
  customers can publish multiple independent comments and reply, and the
  business responds under its separate owner identity. Removing a comment
  never alters stars.
- Specific appointment rating: an authenticated customer can rate an owned,
  confirmed, in-progress or completed appointment through its receipt. No
  other customer, provider realm, unaccepted request, or held/cancelled
  appointment can create a rating. The same appointment has at most one
  editable star vote. The vote is private to the booking customer in this
  release and is not included in the public overall business score.

An additive 060 migration adds a versioned booking vote relation. All mutations
use the same realm, CSRF, ownership and idempotency guards as the existing
booking API. A withdrawal keeps the monotonically increasing version so a
stale tab cannot restore a rating. The appointment row lock serializes voting
against appointment state changes. No money or attendance data is changed.
