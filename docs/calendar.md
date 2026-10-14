# Shared appointment calendar

`web/components/calendar/schedule.tsx` is the shared Persian RTL calendar for
`/provider/calendar/` and every published `/business/@username` profile. The
profile calendar replaces the textual weekly-hours and exception lists. It stays
visible below the profile tabs, so availability is not hidden behind information.

## Interaction and visual language

Day and Saturday-first week views use a scrollable 24-hour grid, half-hour rules,
Tehran timestamps and a current-time marker. The month view follows actual Persian
month boundaries; selecting a date opens its hourly view. On small screens the
week scrolls horizontally inside the calendar, keeping the page within the viewport.
Green means free, gray means closed (including elapsed time), amber means a temporary
checkout hold, and blue means booked. Icons and labels supplement color.

Providers click a free interval, or drag within it with a mouse in five-minute
increments, then choose a duration before manual booking or closing the range. A precise,
five-minute-snapped hover preview outlines the default thirty-minute selection
(or the remaining free time if shorter), with a time label and soft shadow.
Arrow keys adjust a focused range by five minutes; Enter opens the duration
chooser. Presets and custom minutes remain editable before confirmation. Touch users tap and
edit the start and duration controls without interfering with scroll. Appointment details open
with click, keyboard activation, or context menu; touch hold begins dragging. Their dialog offers
rescheduling, cancellation, and the existing start/complete workflow as appropriate.
Cancellation releases capacity and retains history; it is not a hard deletion.

Manual booking selects an existing contact or creates a name/phone contact in the
same database transaction as the appointment. A contact does not need an authenticated
customer account. An optional end time overrides the service duration (5–480 minutes,
in five-minute increments), retaining the chosen service price. The provider UI defaults to thirty minutes and asks for the desired duration.
API consumers omitting end retain the existing service-duration behavior. No SMS or money transfer is added.

Closing a range subtracts it from that date's effective opening intervals and saves
an exception through the existing workspace command. Other dates and split shifts
are preserved. Existing limits of four daily intervals and ninety exceptions apply.
The server rejects closures that strand an appointment or active hold. Providers can select a future closed range and reopen it directly in the calendar;
adjacent intervals merge without changing other dates. Editing recurring hours
remains on `/provider/hours/`.

Public free-time selection carries the Gregorian date and Tehran start time to the
booking journey. The customer still chooses services, and the availability/quote
APIs validate the complete service duration before checkout. The calendar itself
never promises or holds a slot.

## API and privacy

- `GET /v1/provider/calendar/range?from=YYYY-MM-DD&to=YYYY-MM-DD`: authenticated,
  owner-scoped spans plus visible appointment details.
- `GET /v1/public/businesses/{username}/calendar?from=…&to=…`: published businesses
  only; anonymous `start`, `end`, `state` spans and dates. No contact, appointment ID,
  service, price, or customer fields are serialized.
- Both ranges are inclusive, limited to 42 days and read from one repeatable-read
  database snapshot. Expired holds are excluded even before the expiry job runs.
- `POST /v1/provider/appointments`: existing command adds optional `new_client`
  (`name`, `phone`) instead of `client_id`, and optional `end`. The same owner lock,
  occupancy exclusion constraint, CSRF, idempotency, encryption and audit apply.

No migration is required. Applied migrations are unchanged. Range reads are
`no-store`; refresh occurs every thirty visible seconds and on tab return.
The calendar preserves scroll position during refresh, cancels superseded reads,
and the provider session gate hides private dialogs during revalidation. Unknown
mutation outcomes retry the exact original key/body through `useCommand`.

## Validation

`web/tests/calendar.test.mjs` covers Persian date boundaries, selection boundaries,
split-shift subtraction/reopening, and destination capacity for appointment movement. `api/internal/shop/calendar_test.go` exercises public
privacy, tenant isolation, unpublished records, bounded ranges, atomic walk-in
rollback/replay, and booking-conflicting closures with real isolated Postgres.
The existing hold test also checks visible locks and expired lock removal.
`web/e2e/calendar.spec.ts` runs without an app server using export interception:
three viewport sizes, all views, new contacts, range closure, appointment movement
and cancellation, drag selection, uncertain-command retry, public booking links, hover accuracy, duration presets, reopening closures, mouse/touch rescheduling, live invalidation, and the 24-hour clock.

The broader database run also exposed text ordering of numeric notification IDs;
`Notifications` now explicitly orders by the underlying numeric table column.

## Drag-to-reschedule and live updates

Confirmed appointments can be dragged in day/week view, including to another day
in the visible week. The preview keeps the original duration, snaps to five-minute
starts, accounts for the grab offset, and checks the complete destination against
free time plus the appointment's own occupied interval. Closed/held/booked or past
destinations do not submit a command. Escape cancels a drag. Touch uses a short
hold before dragging; a tap or keyboard activation still opens the details dialog.

Dropping on valid time automatically invokes the existing versioned `/time` PATCH.
The saving preview remains until the authoritative range is reread. Conflicts leave
the original record intact and show an error; ambiguous results block further edits
and retry the same idempotent command. The calendar connects to the existing
provider notification SSE (server checks revisions every three seconds), with
thirty-second polling fallback. Workspace version also participates in that revision,
so changes to open/closed hours invalidate other connected calendars.

## Shared 24-hour time input

All working-hours, dated-exception, booking, and rescheduling inputs now use the
shared `TimePicker` with a lazily loaded two-ring clock dial, based on the
[MUI Time Clock 24-hour interaction](https://mui.com/x/react-date-pickers/time-clock/).
There is no AM/PM mode: outer ring 01–12, inner ring 13–23 and 00. Selecting an hour
advances to minutes; selecting minutes commits. Arrow keys adjust values, and
optional direct `HH:mm` entry accepts Persian/Arabic digits and validates 00:00–23:59.
This uses the existing Radix popover and project styles without another UI framework.

## Full-page provider workspace

The provider calendar uses a viewport-height shell with a compact desktop rail and
mobile bottom navigation. Its day/week timeline is the scroll container; the main
page does not scroll. Month cells share the remaining height and scroll only when
needed on short screens. Date navigation, view selection, working hours and manual
booking remain visible above the grid. Help expands above the footer. Styling is
scoped in `web/components/provider/calendar-workspace.css`; public calendars retain
their embedded sizing. Day remains the default for predictable mobile use.
