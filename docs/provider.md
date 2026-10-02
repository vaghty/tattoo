# Minimal provider workspace

Barber is the default login realm. Customer sign-in remains explicit and separate.
Opaque HttpOnly access/refresh cookies keep the session; profile names, business
records and photos are fetched from the API, never stored as browser credentials.
The landing profile menu supports hover, click, keyboard focus and Escape.

## Screens

- `/provider/`: today's appointments with explicit start/completion, actual recorded
  receipts, clients with appointments, deduplicated profile views and simple
  recommendations based on the shop's saved state.
- `/provider/calendar/`: day selection, appointment list, free intervals, manual
  creation, movement and cancellation. Dates display in Persian; all schedule
  arithmetic uses Asia/Tehran. Native date fields transport Gregorian ISO dates.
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

Appointments in this slice are manual, with no SMS, payment initiation or PSP
reconciliation. Provider-entered received amounts are operational receipts, not
verified bank transactions, custodial balances, platform commission or payouts.
The future online booking implementation must reuse the same occupancy constraint;
do not build a second conflicting calendar. Deposits are stored as catalog policy
but no gateway is enabled. Customer login/booking/payment integration remains a
separate next slice.

## Privacy and statistics

Public DTOs contain only published shop information and visible content. Clients,
phones, sessions and private calendar details never appear in public responses.
Profile views count one random browser token per business/day, not verified people;
there is no IP fingerprinting. Recommendations use saved state, not invented data.
Collected amounts use integer Rial strings throughout. No real SMS is sent by tests.
