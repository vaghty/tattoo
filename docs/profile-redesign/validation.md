# Mobile profile implementation validation

## Implemented
- Compact semantic-token mobile shell, two-column portfolio, existing viewer/story interactions retained.
- Controlled multi-service selection; cumulative published base price and duration, final offers resolved by booking.
- Service-aware availability-only public component: seven-day windows, three active reads, 60-day horizon, cancellation, 30-second cache, focus refresh and pre-handoff revalidation.
- Existing booking URL parameters retained; quote conflict returns to time selection and refreshes availability.
- Hash history, RTL tab keys, address search with destination confirmation, Saturday-first recurring hours and Tehran today highlight.

## Evidence
Evidence and logs: `/tmp/vbp` (local artifacts, not committed).
- Baseline: 40 screenshots, 320/360/390/430/767, light/dark, all four tabs.
- Baseline source is local deployment; direct production Chromium navigation timed out. Production/source parity not established.
- Unit suite: 59 tests passed, 0 failed (`unit-final.log`).
- TypeScript: passed (`typecheck-final.log`).
- Next production build: passed (`build.log`).
- Browser: no availability calls before service selection; seven window reads plus one revalidation; booking received business/services/date/start (`flow.log`). Availability responses mocked; no booking commands issued.
- Final screenshot matrix checks document horizontal overflow while capturing (`after.log`, `after-*.png`).

## Remaining release gates
- Full existing calendar/customer booking E2E suites and expanded fixtures (split shifts, holds, exceptions, long text, 100 posts, network failures, reduced motion) were not run in this pass.
- No automated accessibility audit or performance metric baseline; focus/touch styles implemented, full audit remains.
- Image delivery still uses existing media endpoint; no new responsive image backend.
- Existing offer panel and viewer visual details remain; services remain in business.tsx rather than fully extracted modules.
- Calendar is intentionally windowed; it does not claim the entire horizon is empty after checking one window.
- No backend data additions, provider Schedule edits, deployment or merge.
