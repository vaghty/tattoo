# Provider setup refinement

## Scope and plan

Keep the standalone MVP: one provider, fixed-price services, four open intervals
per day, weekly closure days and up to 90 dated overrides. Reuse workspace writes,
version checks, idempotency, publication and username APIs. No payment rail,
notification, database migration, or new financial onboarding step.

1. Make the five decisions explicit: business details → services → hours → page
   address → review/publication. Allow incomplete drafts to be saved, but explain
   missing required fields before continuing.
2. Format integer Rial input with literal commas; accept Persian/Arabic/English
   digits; preview exact Toman values in digits and Persian words. Match the
   canonical 200,000 Rial floor and existing 100,000,000,000 Rial API ceiling.
3. Use duration presets plus an accessible exact selector, and a keyboard/touch
   deposit slider with zero/25/50/100% shortcuts. Deposit preview matches server
   half-up rounding to a whole Toman; stored money stays integer Rial.
4. Apply a common daily schedule to explicitly selected weekdays. Unselected days
   retain existing settings. Each day can be closed or independently edited;
   splitting an open interval creates a visible, editable rest gap. All time
   outside open intervals is closed. Reject reversed/overlapping intervals.
5. Select and edit full-day closures or custom dated hours with a shared Persian
   calendar. Reuse it in provider appointments and customer booking.
6. Move the username form out of the profile page into a separate setup step.
   Preserve daily rename limits and old-link aliases. Availability is checked
   when saving, not guessed client-side. Block step changes while a username edit
   or uncertain write is unresolved; the user may keep the existing address.
7. Review mobile, keyboard, retry/error handling, timezone behavior, static export
   and initial asset budgets.

## UI / date contracts

- Reuse Fire/neutral brand tokens, Vazirmatn, RTL layout and existing Radix
  primitives. The new selectors use `radix-ui/select`; deposit uses
  `radix-ui/slider`; the calendar popup uses `radix-ui/popover`.
- React DayPicker 9.14 provides the Persian calendar and keyboard calendar grid.
  The popup and calendar load on first use; service and hours editors are split
  into separate chunks. No raw date/time input remains in app components.
- API dates remain Gregorian `YYYY-MM-DD` civil dates. UI calendar dates are
  Persian, with Saturday-first weeks and Persian digits. Both rendering and
  conversion of selected dates explicitly use `Asia/Tehran`. Never read native
  local date fields from DayPicker selection callbacks; use `dateKey` for
  explicit Tehran conversion. Cross-timezone browser tests select a real Nowruz
  grid cell without replacing the native Date constructor (clock mocks can
  break the TZDate subclass used by the calendar).
- Calendar bounds follow the API (2020–2100); customer booking retains its narrower
  today-through-60-days range. All clock selections are 24-hour Tehran time;
  minute precision preserves existing schedules, including 23:59 endpoints.
- Unsaved data remains in memory; no private draft goes to localStorage. Existing
  appointment conflicts remain authoritative API errors; no appointment is
  silently moved or cancelled by editing business hours.

## Verification

`web/tests/setup-fields.test.mjs` covers digit conversion, exact money/words,
service limits, overlapping/reversed hours and timezone-independent display.
`web/e2e/setup.spec.ts` exercises saved setup through publication, weekday
exclusions and independent edits, slider keyboard control, username navigation
blocking, invalid input and dated-closure editing in Honolulu and Kiritimati.
Screenshots cover 320px/390px controls. Tests use intercepted exported HTML and
fixture APIs; no app process, real SMS, payment or deployment is started.

Final checks: production static build, TypeScript, all five unit-test files,
generated-contract/export verification and 17 server-free browser tests passed
(setup, customer booking and dashboard). Browser coverage includes 320px, 390px
and 1280px, Persian Nowruz selection in two extreme device timezones, Escape focus
return, username conflict preservation and idempotent retry. Export byte-budget
changes and on-demand loading measurements are recorded in
`docs/performance-frontend.md`. Existing live-API provider tests were updated for
the new controls but were not run because they start application processes.
