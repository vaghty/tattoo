# Public profile UI contract

Baseline: working tree main at 9f9e480, with unrelated admin/API edits preserved. Production Chromium navigation timed out; baseline captures use running deployment on 127.0.0.1:8080, same @navid profile. Deployment/source parity is not established. Evidence directory: /tmp/vbp.

Profile owns validated active service IDs. Services use explicit multi-selection; calendar requires at least one. Changing IDs invalidates day/start. Public calendar reads only service-aware availability, 7 days per window, concurrency 3, bounded 60-day horizon, cancellation and revalidation. Empty dates and expired starts never become options. Continuing rechecks the start and uses existing publicBookingURL with services/date/start; booking retains quote, authentication, hold and confirmation authority.

Tabs retain posts/services/calendar/info hashes, RTL keyboard navigation and history. No new backend fields, cover, category, contact or verification data. Portfolio retains existing modal and story interactions. Info uses published address and recurring hours, with no inferred open status. Provider Schedule remains untouched.

Implementation is review-only: no deployment or merge. Baseline evidence is local deployment, not verified production. Full acceptance requires final visual and functional checks.
