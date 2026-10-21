# Minimal provider workspace

The public login page is provider-only. Customer authentication remains a separate backend realm.
Opaque HttpOnly access/refresh cookies keep the session; profile names, business
records and photos are fetched from the API, never stored as browser credentials.
The landing profile menu supports hover, click, keyboard focus and Escape.

## Screens

- `/` (also `/provider/`): today's appointments with explicit start/completion, actual recorded
  receipts, clients with appointments, deduplicated profile views and simple
  recommendations based on the shop's saved state.
- `/provider/calendar/`: shared day/week/Persian-month hourly calendar, manual
  booking with inline walk-in contacts, range closures, movement, cancellation and
  service progress. Dates display in Persian; API dates remain Gregorian ISO and
  all schedule arithmetic uses Asia/Tehran. See [calendar](calendar.md).
- `/provider/services/`: editable name, integer Rial price, five-minute duration
  increments, deposit percentage, archive and restore. Archived services cannot
  be selected for new appointments. Existing appointment snapshots do not change.
- `/provider/hours/`: weekly opening intervals, breaks represented by gaps, dated
  overrides and closures. Save refuses changes that strand an existing future
  appointment. Exceptions replace the weekly day; no hidden holiday suppression.
- `/provider/clients/`: encrypted phone contacts, name/phone edit, archive/restore,
  bounded cursor pagination. Archiving preserves appointment history and blocks
  new appointment selection. Contacts are not authenticated customer accounts.
- `/provider/setup/`: resumable details → services → hours → publication. One
  location and practitioner are created transactionally for the owner.
- `/provider/profile/`: profile photo, public information/settings links, post and
  story creation/edit/archive/delete, portfolio grid. Stories expire after 24h.
- `/business/?id=…` and `/discover/`: published profiles, active services, public
  portfolio and real neighborhood results. Unpublished pages and media are hidden.

## Domain and recovery

One owner-scoped business document stores the small editable catalog and schedule.
Stable service IDs plus immutable appointment snapshots allow later extension
without copying the parent multi-module architecture. Owner/location/practitioner,
clients, appointments, media, views and audit events are relational records.
Business writes use optimistic version checks and scoped idempotency records.
Same-tenant locks serialize configuration and appointment writes; a PostgreSQL
exclusion constraint is the final overlap guard. Media and business records share
Postgres backup/transaction boundaries. See `media.md` for quotas and sanitization.

Unknown mutation outcomes retain the exact body/key in the mounted editor.
Switching tabs hides private content and revalidates the session on return without
throwing away the draft or command. Logout/account changes clear private state.
A browser reload can lose an unsaved draft; the UI states which changes remain
unsaved. After a full reload inspect saved state before repeating an unknown
command. Version conflicts never silently overwrite a newer record.

Appointments support both manual entry and customer online checkout, sharing the
same PostgreSQL occupancy constraint. Online holds block availability for five
minutes; confirmation adds the appointment to the provider calendar. Provider-entered
receipts remain operational records, not verified bank transactions or payouts.
Mock checkout never increases collected income. See [customer booking](customer-booking.md).

## Privacy and statistics

Public DTOs contain only published shop information and visible content. Clients,
phones, sessions and private calendar details never appear in public responses.
Profile views count one random browser token per business/day, not verified people;
there is no IP fingerprinting. Recommendations use saved state, not invented data.
Collected amounts use integer Rial strings throughout. No real SMS is sent by tests.

## Provider home and entry

`/login/` accepts provider phone OTP only. The default destination after login
is `/`, which shows the provider home after session verification. Signed-out
visitors see the landing page at `/`; `/landing/` always opens the marketing
page. Existing `/provider/` bookmarks still open the dashboard.

Home shows Tehran today, total non-cancelled appointments, remaining confirmed
and in-progress appointments, completed appointments, detailed appointment
cards, recorded receipts, profile views, and shortcuts. Booking, moving,
cancelling, and starting/completing services use the existing provider API.
Customer authentication remains isolated in the backend; this login UI does
not offer customer sign-in.

### Contact import and richer client records — 2026-10-21

Providers can import phone contacts or UTF-8 CSV/vCard files, including people
without accounts. Imports preserve existing aliases/notes/archive/consent and
recover partial requests without creating duplicates. The details popup now
edits provider-owned contact fields and descriptions, alongside private notes,
appointment history and recent record activity. See [client contacts](client-contacts.md)
for supported formats, limits, migration 034 and verification.
