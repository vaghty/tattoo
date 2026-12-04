# Booking approval: developer and release handoff

The implementation follows [F02 in the PRD](../../Vaghty_Production_Completion_PRD_2026-11-21.md#f02--complete-provider-approval--handshake-bookings-p0) with the later commercial policy: it does not add a Pro-only rule to existing service deposits or wallet operations. A provider enables approval per service in the standard workspace editor; missing/false means instant. A mixed selection needs approval if one service needs it.

## States and boundaries

| State | Owner and action | Capacity / funds |
| --- | --- | --- |
| Requested | Customer submits signed service/price/time preview. Business may offer or decline; customer may cancel. | No appointment or charge. |
| Offered | Business may send a replacement with an available time and optionally discount the frozen service price. Customer must accept the latest revision or can reject/cancel. | No appointment or charge. |
| Accepted / awaiting payment | Customer accepts the exact current revision. PostgreSQL exclusion constraints prevent overlap with ordinary customer holds, confirmed bookings and manual appointments. | An ordinary hold lasts up to five minutes, never past the offer deadline. With no deposit, confirmation is part of the acceptance transaction. With a deposit, the ordinary money page and provider apply, never the request endpoint. |
| Payment incomplete | A definitive failed payment qualifies for a replacement offer. The old attempt remains recoverable from history but is no longer payable as a reservation. | No old hold or new charge until the customer agrees to the replacement. |
| Confirmed / declined / canceled / expired | Closed. For confirmed bookings, the ordinary cancellation, history and financial rules still apply. | Late money follows the existing wallet recovery path; it cannot confirm an expired booking. |

Responses copy the same ownership boundaries as existing OTP/CSRF. Public quote output exposes only a capability flag. Request notes are encrypted and never returned by list, idempotency response, notification payload or public APIs. An authorised detail read shows the note and transition timeline. Direct booking checkout independently checks the selected services and cannot bypass approval. API paths and generated web types come from the canonical OpenAPI. On a branded tenant, new intake is bound to the tenant and its current eligibility. Review and financial recovery keep their same-origin owned receipt paths; a customer can open the same request through their account on the main domain.

The response window defaults to 24 hours, with an earlier selected appointment producing an earlier deadline. Configure `BOOKING_REQUEST_RESPONSE_HOURS` (1–72) identically on every API/worker replica. The worker stores one expiry job per version; an older job cannot close a replacement offer. Row-level transition history and generic inbox notifications commit with the state. Booking/payment notifications are inherited once the ordinary appointment exists. Approval proposal revisions use standard single-customer pricing, not coupon/redemption offers or elective deposit changes. Price adjustments cannot exceed the current listed total. No new marketing message, external payment integration or automatic settlement is introduced.

## Verification to run for each candidate

- Disposable PostgreSQL and Redis: `cd api && go test -p 1 -race -count=1 ./...` plus `go vet ./...`. These exercise upgrade/replay, protected data, conflicting acceptance, owner blocks, stale revisions, unchanged instant booking and simulated gateway recovery.
- Export, TypeScript, unit and asset budgets: `cd web && yarn build && yarn typecheck && yarn test && yarn verify`.
- On the isolated app, run `cd web && yarn playwright test handshake-real.spec.ts`. Use test OTP / synthetic accounts and no external payment or SMS credentials. Confirm from customer and business views with separate sessions and then reload both pages.
- A green fixture run is not proof of real PSP callbacks, carrier delivery, physical devices or production topology. Record those tests separately if they are authorised. Preserve additive migration history during a rollback. A binary without approval enforcement cannot serve enabled approval services; before reverting it, freeze new traffic or reconcile active requests and disable provider approval configuration under approved operator change control.
