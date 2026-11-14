# Admin startup, installable PWA, and default SMS sender

The owner confirmed marketing commission applies only to the first Basic sale, never renewals. The existing capture/commission integration already enforces that rule; no commission rate or renewal accounting changed in this release.

Kavenegar's official REST documentation lists `sender` as optional for `sms/send` and says omission selects the account default. The transactional SMS adapter now omits an unset sender parameter, retaining the original recipient, local ID and retry/recovery behavior. Startup requires real SMS and a valid API-key configuration but no longer requires an explicit sender override. Batch/campaign sending retains its separate sender contract. Source: https://kavenegar.com/rest.html#Send (checked 2026-11-15).

Admin initial session inquiry begins in the document head while deferred scripts download. Startup, visibility, focus, and framework checks share a pending request, bounded to five seconds; errors expose retry instead of an endless spinner. Returning from a hidden tab still hides private content until revalidated, and stale responses cannot restore a replaced session. Dashboard/page and QR libraries load when needed; nginx compresses public static assets. The Vaghty SVG is the favicon.

The admin origin has its own standalone PWA manifest, Vaghty icons, install control and public offline fallback. The service worker stores only offline HTML and public logo/icon assets. API responses, staff HTML, session state and versioned dashboard scripts are excluded from Cache Storage. Offline navigation shows a connection screen and reconnect revalidates access. It does not expose a cached staff dashboard.

Validation covers unit tests for shared access requests and default-sender omission; PostgreSQL-backed booking-notification tests; browser tests for delayed session recovery, hidden-tab privacy, QR enrollment, agent management, install metadata and offline-cache boundaries. Real handset delivery is reported separately from vendor acceptance.
