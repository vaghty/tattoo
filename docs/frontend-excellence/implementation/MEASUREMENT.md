# FE-P12-002 · Local measurement contract

OBS-001 remains open. The pure functions in `web/lib/measurement.ts` are available for synthetic validation only. No application imports, event listeners, tracking, transport, storage, assignment of identifiers or production sampling are enabled. Retention in this implementation is zero. Callers must discard returned samples after inspection.

## Privacy and release gate

- Product and operational samples have separate allowlists. Pass explicit current consent for the relevant purpose each time. Withheld, withdrawn or unknown consent means no sample. Invalid input is dropped silently without logging, retries or impact on the user action.
- Supply fixed route groups from the schema, never a URL. Use elapsed milliseconds from a monotonic timer. Only coarse buckets survive. No timestamps, raw responses, images, text, payment data, contacts, authentication data, device fingerprints or IDs. Locale and device are broad categories. Release labels belong to a reviewed experiment manifest outside the sample.
- Before any live collection, complete FE-P11-002 and FE-P12-001, obtain privacy and gateway approval, define an accessible opt-in and withdrawal path, verify gateway-side schema enforcement, strip request metadata and prohibit cross-purpose joins. Proposed retention for review is immediate aggregation and deletion of raw samples, with aggregate deletion after 30 days. Suppress cohorts below 20 attempts. No gateway currently enforces this policy.
- Run `node --experimental-strip-types --test web/tests/measurement.test.mjs` from the repository root before any schema change. Review every added category for potential disclosure and document who can read the aggregate.

## Proposed validation cadence

Use consented moderated sessions with synthetic data, 5–8 Persian speakers per contrasting role, including assistive technology and low-end Android. Observe backtracking, recovery and understanding of next actions. Repeat after one change. Record release, device class, locale, workflow and connectivity in the study protocol. Do not record user input or genuine references.

For a future approved study, predeclare a 30-minute attempt window and one in-memory counter per attempt. Retries and repeated receipt reads remain one attempt. Do not correlate across tabs or reloads. Count interrupted observations separately. Avoid inferring abandonment from missing callbacks.

| Measure | Numerator | Denominator |
|---|---|---|
| Discovery progression | Profiles opened from results | Started searches |
| Booking | Authoritative confirmations | Started bookings |
| Consultation | Durable submission receipts | Valid submission attempts |
| Proposal | Accepted proposals | Reviewed proposals |
| Provider activation | Server-verified entitlement | Registration starts |
| View reliability | Failed views | Started views |

Record unavailable sales separately from payment failure. Keep open, expired, unknown, conflicted and recovered attempts distinct. Report opted-in sample sizes, missingness, selection bias and uncertainty by cohort. Coarse duration buckets cannot establish exact medians or Core Web Vitals. No measured conversion or satisfaction baseline exists.
