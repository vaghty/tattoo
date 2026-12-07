# Booking and reviews UI Phase A evidence

Source-confirmed control-flow risk, **not an executed browser reproduction**.
The appointment and business rating dialogs suppress outside-click/Escape during
a pending or unknown command, but the outer controlled dialog accepts any
`onOpenChange(false)` at
`web/components/booking/appointment-rating.tsx:17,38–47` and
`web/components/reviews/business-reviews.tsx:35,78–90`.
The shared close control and downward sheet gesture dispatch the same explicit
Radix Close request without invoking outside/Escape handlers at
`web/components/ui/dialog.tsx:60–66,91–118`. The unmounted child therefore
loses its in-memory retry reference (`web/components/provider/use-command.ts:8–19`).
`web/components/reviews/review-thread.tsx:18–23` has an outer close guard,
showing an existing pattern. Provider comment composition also needs an
explicit examination of enclosing dialog dismissal (`provider-reviews.tsx:13–20`).

Link G03/G05/J04. Next synthetic browser fixture: have an authorized test
rating or comment save return an uncertain response, verify X/swipe/keyboard
cannot clear its recovery intent, then verify explicit retry uses the same
command key and originally chosen method. Do not claim a duplicate charge,
extra rating, or a customer-visible incident from this source trace.
