# Route and journey specifications

Source entries below are under web/app; the second column identifies the component area to trace under web/components. All 29 unique page shells are listed. Static render or a mock response is not proof of backend entitlement, tenant rewrite or vendor behavior. Codes link to [implementation cards](Implementation-Cards.md). Across all rows: test mobile focus and overflow, keyboard, busy/offline/error, RTL title and semantic landmarks before acceptance.

| Route | Primary surface / dependency | Audience, entry → next action | Audit and target |
|---|---|---|---|
| / | marketing or provider home, realm store | guest/provider via direct → discover or Today | Preserve neutral startup before signed-in mode; tattoo Today must not be a questionnaire alias. UX-201, TEST-001. |
| /landing/ | marketing and deferred product demo | guest link → discover/login | Portfolio-led editorial hero, put real benefit above chrome; verify imagery/layout shift. UI-002, PERF-002. |
| /discover/ | public/discover, directory API/cache | guest/customer via root/tab → filter/open profile | Bind visible results to applied filter and cursor; neutral shared title, empty and offline distinct. DATA-101, RTL-002. |
| /business/ | public/business, content/availability | guests via canonical or alias → reserve/send brief | Source already branches on published studio form. Type-aware and neutral unknown first paint; one CTA, readable photos/reviews. UX-104. |
| /booking/ | booking/*, quotes, requests, identity | profile/deep link → confirmed receipt or pending request | Separate regular booking and negotiated statuses; no new checkout for typed paths; preserve legacy receipt recoverability. STATE-101, UX-102, UX-103. |
| /login/ | auth/OTP and realm transitions | provider/auth return → continue safe internal destination | Preserve challenge lifetime, paste/autofill, single verify, rate limit/cooldown and useful restart; test signed-out back/return. A11Y-005. |
| /account/ | auth/account-panel, customer session | nav → save name, switches, preferences | Explicit PATCH only; distinguish local draft and saved; protect identity transition. STATE-001, SEC-001. |
| /offers/ | offers/customer | account/deep link → eligible offer or historical status | Use capability from contract; never display new forbidden money actions; preserve valid history. UX-204. |
| /wallet/ | money/wallet and booking data | customer nav/deep link → existing appointments/history | Appointment hub is canonical target; safely retain legacy money history/recovery behind server policy. UX-101. |
| /payment/ | payment-return, realm/session, status | existing callback/deep link → verified receipt/recovery | Never infer success from URL; distinguish expired/pending/failed and subscription vs legacy return. UX-204, UX-205. |
| /pricing/ | subscription/pricing and catalogue | marketing/enrollment → inspect plan/activate | Resolve approved catalogue, cost and timing; do not imply free customer booking requires a customer subscription. UX-205. |
| /help/ | static help | footer/error recovery → question/appropriate next step | Role-appropriate examples, legible headings and correct live capability labels. RTL-002. |
| /privacy/ | static privacy | footer/brief → understand data handling | Plain Persian access/retention copy; no assumptions about retention that server policy has not approved. SEC-003. |
| /terms/ | static terms | footer/enrollment → informed continuation | Keep effective date and actual charges/restrictions accurate, preserve current legal text until owner approval. UX-205. |
| /unsubscribe/ | unsubscribe and token result | opt-out deep link → confirm result | Clear missing/expired/error states; do not leak identifiers or require irrelevant app setup. SEC-004. |
| /provider/ | provider/shell and home | provider nav/alias → follow today's work | Separate Studio Today and canonical setup; one active tab and common landmarks. UX-201. |
| /provider/account/ | auth/account-panel provider realm | workspace menu → explicit profile edit/logout | Actor/revision isolation, no writes on blur, honest logout/draft policy. STATE-001. |
| /provider/calendar/ | provider/calendar and calendar/* | Today/deep link → agenda/schedule/requests | Alternative list and keyboard move path; tattoo summary/duration, salon service; preserve conflicts and date position. UX-202, A11Y-201. |
| /provider/calendar/history/ | provider/appointment-history | agenda/menu → filter/open appointment | Accessible time/status filters, pagination scoped to filters, distinguish legacy history without collecting. DATA-002. |
| /provider/campaigns/ | money/campaigns; legacy gates | menu/old link → read appropriate history | No advertised credit initiation without allowed server policy; show read-only or recovery explanation. UX-204. |
| /provider/clients/ | provider/clients and contact import | menu/calendar → search, inspect, contact/import | Retain abort/debounce; disambiguate same-name clients, keyboard reach and consent before contacts. DATA-002, SEC-004. |
| /provider/hours/ | provider/setup hours/calendar | setup/calendar → edit hours/exception | Clear timezone and conflicts with existing sessions, stable local edit until save. UX-202, STATE-001. |
| /provider/money/ | money/wallet provider realm | menu/legacy redirect → appropriate receipt/recovery | Separate subscription from legacy balances; do not imply history erased or permit forbidden new work. UX-204. |
| /provider/offers/ | offers/provider | menu/bookmark → governed legacy state | Preserve allowed historic reads and recoverable pending operations; typed no-new actions. UX-204. |
| /provider/profile/ | provider/profile, portfolio/username | account/share → edit then public preview | Separate tattoo profile from questions; retain valid media authorizations, explicit username save. UX-201, TEST-201. |
| /provider/reports/ | provider/reports | menu → range/operations summary | Explain window and empty state, distinguish appointments/revenue history from new payment. UI-003, UX-204. |
| /provider/services/ | provider/service-catalogue and setup | salon nav → edit/publish services | Salon service details visible, duration required, null price distinct; intentional tattoo legacy destination and no service requirement. UX-201, UX-202. |
| /provider/setup/ | provider/setup, Enrollment or Studio | sign-up/old link → complete step or enroll | True draft vs publish; checklist Edit is navigation only, every primary write actionable. STATE-001, UX-203. |
| /provider/subscription/ | subscription/status/checkout | gated route/account → verified status or renewal | Preserve name/type and retry, distinguish billing error, temporarily unavailable and already active. UX-203, UX-205. |

Variants: /business/@username, tenant subdomains and generic /business/ have explicit origin/canonical and neutral fallback rules. Booking query variants include request creation/list/details, receipt, and safe auth return; provider calendar has request list/detail and date views. Filters, modals, photo crop, OTP and delivery statuses are states, not additional exported pages. app/error.tsx, app/not-found.tsx, provider/loading.tsx and service-worker offline.html are support/error paths, not page count; ensure a real focusable retry and safe link home. Do not query or mutate a production account to certify any path.

## Seven role journeys and acceptance

1. **Guest discovery:** landing → independent filters → labelled result scope → profile → safe back restoration. Show whether results are cached, never claim stale availability, and preserve real tenant context. Measure losing filters or wrong-category clicks, not inferred engagement.
2. **Salon booking:** profile → active service(s) → day/time → concise summary → OTP only when necessary → server-confirmed receipt. Duration always visible; null price is not zero. Failed validation or stolen slot preserves selections and recovers near the prior time. Exhaust nonfinancial calls in new journey tests.
3. **Studio request:** portfolio → reference + brief/questions → optional notes → verified submission → status timeline → latest offer response → confirmed receipt. Explicitly label private image before chooser. Audio-only, old form revision and failed upload are recoverable; never replay ambiguous commands or persist private blobs.
4. **Returning customer:** notification/nav → unified appointments and requests → detail → allowed reschedule/cancel → visible server status → account. Deep link, expired session and duplicate callback recover without another booking. Keep older receipt routes.
5. **Salon provider:** type/name → subscription activation → setup/first service → Today/calendar → modified time/service and optional custom queue. Explicit step commits, actor isolation and concurrent changes covered.
6. **Studio provider:** activation → questions/profile publication → Today/requests → offer review and appointment management. Route back means back, not a save; portfolio/profile and questionnaire have distinct locations. No salon catalogue dependency.
7. **Renewal/recovery:** owner direct protected link → explain closed/pending/lapsed distinctly → safe subscription return and confirmed scope → recover intended screen only when entitled. Ordinary customer permissions independent. Validate in two tabs with a controlled simulated backend and later real isolated integration.

## Screen-state gates

| Surface | Initial/refresh | Empty or closed | Mutation/recovery |
|---|---|---|---|
| Discovery/profile | Keep stable dimensions; contextual background refresh | No matches vs no results vs stale snapshot | Retry bound to exact query; restore prior scroll, no stale booking claim |
| Booking/studio | Preserve known input, await authoritative prerequisites | No slots/unpublished vs forbidden | Stale quote/form, unknown submit, declined/cancelled, verified receipt |
| Provider setup/calendar | Status skeleton consistent across roles | Empty setup vs scope denied | Local draft, stale version merge/discard, slot conflict, no double submit |
| Enrollment/payment | Brief checking state, no operational flash | Sales closed vs empty valid catalogue | Provider gateway pending/failed/verified; no retry charge without authority |
| Notification/account | Scope changes clear previous state | Empty/page stale/offline distinguish | Focus/announcement, logout/reauth, retry restrictions |
