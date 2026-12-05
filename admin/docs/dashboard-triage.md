# Dashboard triage — read-only admin home

Target: `vaghty/barbers` at `237206a07f7e975e38d3fb777e204b40a8fcd4aa`. This is a client-only change to the staff home (`/`); the marketing agent dashboard and existing directories, write forms, authentication and authorization contracts are unchanged.

## Operator use

1. Start with **صف پیگیری پرونده‌ها** (if your role can read cases). It shows the first five matching cases in the backend's priority order, and the total matching your authorized scope. The four choices are active, urgent, assigned to you, and unassigned. Before this change, urgent/personal/unassigned triage required entering the inbox and applying a second control.
2. Open a case to investigate or go to **باز کردن کارتابل کامل** for the complete active inbox. The full inbox does not inherit the dashboard's selected preview filter.
3. The next-actions area links only to destinations authorized for you. Payment, outgoing and SMS shortcuts open the directory with its existing `review` status. The dashboard neither requests those financial/SMS lists nor claims how many items need attention.
4. The market panel gives independent counts and permission-checked drill-through. Booking links use the Tehran calendar day belonging to the source report, even when it is old. Headings say “report day”, not “today” on an old snapshot.

## Evidence contract

| Dashboard fact | Authority and guard |
| --- | --- |
| Cases, order and total | Existing audited `GET /v1/admin/cases?limit=5&status=active` with `cases.read`. `priority=urgent` and `owner=<authenticated staff ID>` or `owner=unassigned` are already accepted. Category, creator and owner visibility remains a server decision. “Active” means not resolved, including paused cases. |
| Deadline label | Compare valid `due_at` to that response's `as_of`, not to the device's current time. A null deadline or owner is distinct from a missing/invalid value. |
| Market numbers | Existing audited `GET /v1/admin/overview` with `overview.read`. The count must be a nonnegative safe integer; missing/invalid is not zero. Business and booking links additionally require their own read rights. |
| Snapshot age | Report `as_of` is shown in Tehran. The view labels an observation five minutes or more old as stale (a display threshold, not an SLA), and missing/invalid/future-skewed time as unknown. Report age is local display work, not additional API polling. |
| Partial/unavailable data | The reads are independent. An outage, 403 or incoherent items/total cannot produce a reassuring empty list. Refresh is explicit and retains keyboard focus; an obsolete request cannot replace the selected filter. No snapshot survives a filter change as current data. |
| Policy and health | Policy links point to the existing policy view and each booking's saved terms remain authoritative for that booking. No blanket free-plan claim, live-incident indicator, inferred urgency, attendance rate, availability or invented financial aggregate is added. |

Authorization is still enforced by destinations and their backend, including monitoring step-up. Financial execution and moderation remain outside this read-only dashboard. No permissions, session handling, API endpoints, job schedule, payment processing, or production configuration change.

## Verification

Run this against the static production export with the repository's existing dependencies:

```sh
cd admin
corepack yarn install --immutable
corepack yarn test
NEXT_TELEMETRY_DISABLED=1 corepack yarn build
corepack yarn verify
corepack yarn typecheck
corepack yarn playwright test e2e/dashboard-triage.spec.ts
```

The new traceable fixtures intercept a static export and same-origin API responses, not a local service. Cases and access are synthetic. They cover server-scoped filtering and prior-response cancellation, report boundaries, verified zero versus missing, both permission/route boundaries, malformed/denied/empty/failed response states, and keyboard and responsive RTL behavior. They do not prove installed-PWA, real operator or production acceptance.

### Isolated evidence

- Build closure: 111 admin, shared browser and verification/contract blobs validated by Git blob hash against the pinned tree before editing. The exact immutable lockfile resolved Next.js 16.5.0 and Playwright 1.62.1.
- Production static build, TypeScript, changed-file ESLint, 20-route export verification and all 15 admin unit tests passed (five dashboard units).
- Eight dashboard Playwright scenarios passed on Chromium 158.0.8127.0 using interception of the local export. The pinned Chromium CDN returned 403; a separately installed npm headless Chromium runner was used solely for QA, without modifying dependencies or repository test configuration.
- In the synthetic seven-case scope, the entry view rendered five rows and preserved the actual total. Urgent, personal and unassigned each required one dashboard selection and one case GET rather than opening the full inbox and setting a filter there. Drilling into a finance review verified that the destination received `status=review`; there was no finance request on the dashboard.
- Keyboard native radio navigation, retry focus and visible focus ring passed; the radio touch target was at least 44 CSS px. RTL dark/reduced-motion fixtures had no page-width overflow at 320, 768 and 1440 CSS px.
