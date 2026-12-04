# Verification record: Booking, portfolios, and business reviews

The [proposal](proposal.fa.md) defines the requirements and order. The
[verification gates](verification.md) describe what the test results prove.
Implementation was serial: the portfolio stage did not open until booking
passed, and the review stage did not open until portfolio passed. The release
branch is separate from main. All database, object storage, users, OTP and
payment evidence below are from isolated fixtures.

## 1. Approval bookings

Revision [1c265b5](https://github.com/vaghty/barbers/commit/1c265b59a944b36f8d79ce915fed801ea5fccdab).

- Go 1.26.9, PostgreSQL 17 and a local Redis fixture: complete race suite and
  vet green. Domain fixtures verify mixed service modes, immutable revisions,
  expiry, concurrent acceptance including manual bookings, and owned access.
- Simulated PSP capture tests verify an eligible hold confirms once and an
  expired hold is not confirmed or credited to its booking account.
- Web export, TypeScript, 69 units, generated contracts and 29 route budgets
  passed. The 235 static Chromium scenarios passed. The development-only
  profile effect replay ran separately and passed.
- Real app plus PostgreSQL in Chromium and WebKit: customer and provider
  use separate sessions; request/offer leave the slot free, the direct-booking
  shortcut rejects the approval service, a stale revision is rejected, and
  customer's acceptance alone creates an owned confirmed appointment.

## 2. Service portfolios

Revision [456814c](https://github.com/vaghty/barbers/commit/456814c54e3c68b85257c8b3b964f4e6ae0bdacb).

- Complete Go race suite and vet passed. PostgreSQL verifies independent
  ordering/cover per service, shared post identity, visibility, archive
  fallback, authorization, idempotency, and concurrent edit behavior.
- Web export, TypeScript, 69 units, contract checks and 29 route budgets
  passed. 238 static Chromium scenarios (including three new gallery scenarios)
  passed, plus the development-only replay in a separate run.
- Real app in Chromium and WebKit: save one upload and one post, attach it to
  two services, verify each gallery and global posts, detach one relation,
  archive/hide the asset, and restore the remaining relation. The test read
  actual uploaded bytes through the app and an isolated S3 emulator.
- Existing object migration and video/ACL test also passed with the emulator.
  The pinned Silo binary could not start in this sandbox because host address
  enumeration was denied; native Silo/MinIO on the deployment host was not
  certified. No production object, storage migration or bucket was changed.

## 3. Business reviews: initial tested checkpoint

- PostgreSQL 17/Redis, complete Go race suite and vet passed. The dedicated
  non-superuser admin role proved scoped calls, lack of direct private-column
  access, and rejection of stale MFA even on a replay.
- 69 web units, TypeScript, 158 registered public-app contract operations,
  and 29 web static asset budgets passed. 240 Chromium static scenarios
  passed (the separate dev-only replay had already passed after stage 2).
- Admin: 10 units, lint/types, 20-route export/security header checks and all
  24 Chromium scenarios passed.
- Real app plus PostgreSQL, separate local admin origin, restricted admin DB
  and test password/TOTP in Chromium and WebKit verified all three original
  paths: approval booking, multi-service media, and reviews. The admin UI
  activated a block rule; a normalized equivalent was rejected on both
  submit and edit. Owner text hiding preserved the star average, and
  author withdrawal was verified. No live messaging or financial rails.
- This checkpoint predates the follow-up requirements that detach all
  comments from ratings and add discussion threads and per-booking ratings.
  It is not the final product design.

## 4. Final product model: separate ratings, comments, and threads

- [Reply threads, comment moderation and backfill](reply-threads.md).
- [Individual rating for an owned confirmed appointment](appointment-ratings.md).
- Migrations 059–060 preserve the prior review data, copy eligible legacy
  comments into their independent stream, keep removed comments private, and
  add an independent, versioned vote for each individual appointment.
- The full Go race/vet suite and PostgreSQL migration replay passed. The
  protected route inventory covered 145 owner/realm-bound routes and 83
  mutations, including real sessions, wrong realm, CSRF, rule normalization,
  independent comment writes, author/provider reply permissions, stale
  versions, concurrent replay, and the per-appointment rating boundary.
- Web export, 69 units, TypeScript, 176 contract operations and 29 route asset
  budgets passed. Dedicated Chromium comments/thread and mobile profile
  fixtures passed. Admin: 10 units, lint/types, the 20-route export, and
  24 Chromium cases passed.
- Four end-to-end Chromium journeys passed against the actual local app,
  PostgreSQL and S3 emulator. They include adding a blocked phrase through the
  actual admin UI running with a non-superuser DB role and authenticated TOTP;
  rejecting normalized text during both comment creation and editing; two
  comments before any stars; replies from a second customer and the owner;
  comment hiding without changing stars; one independent vote from the
  receipt of an owned confirmed booking; and regression of the original
  handshake and shared service galleries.
- A green fixture is not approval for production. No live PSP transaction,
  message, storage migration or deployment occurred. Previously known GitHub
  advisory and some browser-specific admin PWA gates are tracked separately.
