# A02 staff and marketing-agent export journey map

Baseline b7e59107a5308ea25e8ea3ec4e5bdfac1f4fa3e1. This is a source/fixture cross-reference, not a deployed journey execution. Every ordinary page is represented. API paths below are relative to /v1/admin; per-method authority/source lines are in routes-contract.jsonl.

| Exported page(s) | UI and API flow | Guard or boundary; open evidence |
| --- | --- | --- |
| / before login | app/page.tsx, staff shell, auth password/verify or OTP request/verify, then TOTP verify and session | Exact ingress origin/network, dedicated device/session, no core identity or cookie swap; live operator allowlist/MFA not verified. |
| / authenticated staff | app/page.tsx, dashboard components; GET overview and cases plus allowed inquiry links | Staff dashboard only; cases retain function/ownership scope and measured read-model limits. |
| / authenticated marketing agent | agent-commerce.tsx and agent dashboard; own overview/referrals/wallet; create referral; submit identity and withdrawal | Server-derived agent and wallet identity; no global operators or payment client authorization from displayed permissions. GET wallet posting and time-policy disagreements tracked API-ADM-02/03; vendor settlement untested. |
| /account | app/account/page.tsx and account settings; session, activity, step-up, password change, logout | Session realm, unknown completion handled separately from stale password, absolute expiry; physical-device handoff not verified. |
| /businesses, /businesses/show | generated Directory and Detail; GET businesses and businesses/{id}; correction, linked grant history where permission permits | Businesses read/list safe projection; super-admin fresh, reasoned and versioned public-profile correction. No subdomain mutation from this view. |
| /customers, /customers/show | generated Directory and Detail; GET customers and customers/{id}; linked bookings if permitted | Customers.read; independent account projection with masked phone, not private provider CRM. Contact term in global-search URL tracked separately. |
| /bookings, /bookings/show | generated Directory and Detail; GET bookings and bookings/{id}; historical terms/timeline/detail | Bookings.read; no slot edits, force-confirm, refund, data deletion or private customer notes from this view. |
| /inbox, /cases, /cases/show | Directory, Detail and workflows; GET cases/cases/{id}, POST cases and cases/{id}/actions | Function/category/read-owner rules, rights, reason/version/command; case transition is not financial, booking, or outbound notification authority. |
| /activity | generated Directory; GET activity | Activity.read plus function-scoped case/booking-event projection with no case note body. Staff OpenAPI omission tracked. |
| /audit | generated Directory; GET audit | Audit.read, immutable evidence; no delete button or edit API. No legal/export-retention inference. |
| /staff | generated Directory; GET staff, POST staff/{id}/revoke | Staff.read and distinct revoke permission with fresh purpose; not arbitrary role-grant or full staff credential administration. |
| /notifications | generated Directory; GET notifications | Notifications.read, persisted SMS attempt/delivery state, no replay/send or vendor-health guarantee. |
| /transactions, /outgoing | generated Directory; GET transactions, GET outgoing | Finance.read, string Rial amounts, task edges/failures are observational and cannot move funds. |
| /manage | app/manage/page.tsx and management component; stats, agent list/create/update, business preparation/workspace and Pro grants, customer prepare/change | Staff management capabilities per endpoint, role revalidation, OTP-continuity/account source boundaries. Short first customer page (API-ADM-13), retained pending inputs (API-ADM-12), no assumed deployment. |
| /monitoring | app/monitoring/page.tsx, GET monitoring/overview | Observability.read plus fresh step-up; fixed aggregate queries and explicit missing state; local sample fixture, no real collector query. |
| /system | app/system/page.tsx; GET system | System.read; runtime and persisted integration evidence segregate unknown vendor availability; no “healthy” inference from readiness alone. |
| /offers | app/offers/page.tsx; GET offers/configuration and offers/{id}; POST offers/controls | Offers.read versus offers.manage; reason and step-up, existing reservations not retroactively repriced; retry gap noted. |
| /reviews | app/reviews/page.tsx; GET/POST reviews/blocklist; GET reviews/{id}; POST reviews/{id}/hide | Reviews.manage; minimized lookup, reason, reauthorization before replay, row version and auditable hide; not a full appeals system. |
| /search | app/search/page.tsx; GET search; click authorized result destinations | Search is authenticated, narrowed by group, disabled globally for marketing agents; application audit records the route and resource scopes rather than raw search terms, but browser history issue flagged API-ADM-11. |
| /policies | app/policies/page.tsx; GET policies | Policies.read; explanation only. Historical booking terms remain authoritative. |

## Shared browser boundary

The shell/session check protects the static route contents rather than treating HTML delivery as authorization. Browser application requests enforce same-origin/cookie mode, no-store, bounded deadlines and session-generation invalidation. The staff service worker only caches allowlisted public assets and a generic offline screen. Browser evidence: 32 fixture tests passed on substitute Chromium; no production login, WebKit/Firefox, or physical-device checks. See phase-a-findings.md for precise fixture mode and remaining gates.
