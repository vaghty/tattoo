# V1.0 frontend and product completion audit

Audit date: 2026-10-17. Source revision: `ef1de56a61db6e9f7ae8ac80c53554389b691e98`. This is a source-backed implementation handoff, not a claim of production acceptance. No app process, SMS, payment, campaign or deployment was started for this audit. Paths below are relative to the repository root; line numbers refer to this revision and must be rediscovered after edits.

## Product boundary and context

V1.0 should complete the existing single-owner, single-scheduling-resource product: publication, customer acquisition, reliable appointments, customer booking and cancellation, money settlement, permission-based campaigns, and production support. A feature is complete only when its API, UI, failure recovery, privacy and acceptance evidence agree. Multiple staff, branches, payroll, inventory, loyalty, chat, AI assistants and native app-store wrappers belong to later explicitly scoped releases.

Local `.agent/CONTEXT.md`, `.agent/MEMORY.md`, source, and `docs/free-wallet-sms.md` describe this standalone application. The October 14 fee-free policy supersedes the parent workspace's old commission/guarantee/cancellation model. Parent frontend context still contains obsolete dark/azure statements; the local implemented Fire palette and supplied logo are authoritative here. Do not import the sibling MVP's theme system, chat, architecture or old business rules.

The October 8 `mvp-readiness.md` is historical: customer cancellation and history, wallets, KYC/payouts, campaigns, inline customer account authentication, Toman inputs and install instructions now exist. Its remaining external-acceptance warnings are still relevant, but its absent-feature table must not be copied as current truth. `docs/calendar.md` also says public availability is below the tabs; the implemented October 14 profile deliberately puts its lazy calendar in its own tab.

Read before implementation: `.agent/CONTEXT.md`, `.agent/MEMORY.md`, `proposal.md`, `plan.md`, `docs/free-wallet-sms.md`, `docs/frontend-refinement.md`, `docs/frontend-refinement-implementation.md`, and the focused feature document. Preserve the instruction that the user starts application servers manually. Use the existing export-only browser configuration for independent UI checks.

## Route and actor inventory

There are 20 fixed export routes in `web/scripts/verify-export.mjs:10`. `/business/@username` is additionally resolved by Go to the `/business/` shell; renamed aliases redirect after a database visibility check.

| Actor / purpose | Routes | Implemented behavior | V1.0 completion requirement |
| --- | --- | --- | --- |
| Visitor / acquisition | `/`, `/landing/` | Root resolves provider session; anonymous landing; permanent marketing route; supplied eNamad badge | Honest feature availability, support/privacy/terms links, campaign attribution, crawlable approved copy |
| Visitor / discovery | `/discover/`, `/business/`, `/business/@username` | Neighborhood search, published profile, service/portfolio/calendar/about tabs, public anonymous availability | Usable long result sets; canonical sharing metadata; unpublished and renamed links remain safe |
| Provider authentication | `/login/` | Provider-only OTP, expiry/resend and return-path validation | Live handset/HTTPS acceptance; step-up authentication for protected financial commands |
| Customer checkout | `/booking/` | Services → availability → quote → separate customer OTP → held checkout/payment → owned receipt; ICS | Complete state recovery, useful browser Back, live money/status refresh, cancellation and rescheduling policy |
| Customer account | `/account/` | Inline customer OTP, name editing, logout, install instructions | Safe ambiguous-write recovery, support/data-request access, keyboard/PWA acceptance |
| Customer history / wallet | `/wallet/` | Bookings first, balances, top-up/refund requests, payments and transfers | Complete paginated history, actionable pending outcomes, clear business identity and filters |
| Both payment realms | `/payment/` | Owned payment inquiry; server status; gateway redirect; booking/wallet links | Terminal-state polling stops; no false booking confirmation; explicit retry and step-up recovery |
| Provider daily work | `/`, `/provider/` | Today, next appointment, recorded receipts, capacity, live provider inbox | Correct lifecycle/cash/online distinctions; efficient complete/cancel/no-show workflows |
| Provider configuration | `/provider/setup/`, `/provider/services/`, `/provider/hours/` | Resumable five-step setup, services, split hours, exceptions, publication, unique username | All exit paths preserve or explicitly discard drafts; no schedule edits strand bookings |
| Provider calendar | `/provider/calendar/` | Day/week/Persian month, manual booking, new contact, move/drag, close/reopen ranges | Reliable touch/keyboard alternative for every gesture; terminal-state and uncertainty recovery |
| Provider contacts | `/provider/clients/` | Paged contacts, local search, create/edit/archive/restore, appointment link | Search all contacts; bounded history/detail; safe import/export only when separately implemented |
| Provider public identity | `/provider/profile/` | Avatar, portfolio/stories, public preview, management links | Quotas/errors/progress, accessible media, supportable storage lifecycle |
| Provider finances | `/provider/money/` | Earned/held funds, KYC, withdrawal request/history | Step-up OTP; complete history; auditable state/reconciliation and real-vendor acceptance |
| Provider marketing | `/provider/campaigns/` | Consent recording, audience, draft, exact estimate, explicit send, acceptance/delivery counts | Durable draft recovery, all-audience search, duplicate-safe send, accurate permission states |
| Provider account | `/provider/account/` | Provider profile/logout in shared shell | Same recovery/accessibility obligations as customer account |
| SMS recipient | `/unsubscribe/` | Explicit token-based opt-out, no mutation on page load | Clear final state and already-unsubscribed handling; secret-bearing URL excluded from analytics |
| Operator | No admin web route | Existing CLI/database/operator surfaces | Documented least-privilege support and investigation; do not invent an unprotected admin panel |

## Required end-to-end journeys

1. **New provider activation:** verified phone → draft shop → priced service → usable opening interval → username → publish → copy/share real profile → first manual or customer booking. Missing requirements are actionable beside the field; financial onboarding does not block publication. Measure time to publication and first completed appointment.
2. **Daily operations:** open Today → find client anywhere in the database → book or add walk-in → move/cancel/start → complete with explicit cash/online breakdown → reconcile held/earned/outstanding funds. Existing appointments keep original service snapshots. No-show and corrections require distinct audited commands, never fabricated completion or silent history edits.
3. **Customer conversion:** discover/shared link → real services → full-duration free slot → server quote → late customer authentication → zero-deposit or wallet/gateway funding → owned receipt. Provider cookies cannot authorize customer checkout. A paid gateway transaction does not by itself prove a booking exists; expired holds remain expired.
4. **Customer return:** open My bookings → find past/future booking → inspect payment → cancel under current fee-free policy or request a supported reschedule → see the authoritative new state. The provider's change/settlement request must become visible without forcing an unexplained full reload.
5. **Provider earnings:** view earned balance → submit verified identity/IBAN → perform recent OTP step-up → explicitly request withdrawal → see pending/partial/settled/failed/review status and correlation reference. A timeout must never create a second withdrawal.
6. **Permission-based reactivation:** select consented contacts → save draft → preview final text including footer and actual segment cost → explicit send → observe accepted/delivered/rejected/unresolved counts → opt-out honored before queued delivery. A stored contact is not consent.
7. **Failure and support:** connection disappears before send, response disappears after commit, session changes, another tab edits, quote expires, gateway returns late, vendor remains unknown. Each state retains an honest recovery action and request/reference ID; support can investigate without asking for OTP, full bank details or passwords.

## Observed gaps and implementation tickets

Priorities: **P0** blocks enabling the affected production capability; **P1** must close before broad v1.0 marketing; **P2** is optional polish after core acceptance. Estimates are deliberately omitted until the implementing model reproduces the current behavior. Work in small vertical slices; do not replace the app wholesale.

### FE-01 — Make booking money refresh and read recovery deterministic [P0]

Evidence: `web/components/money/booking-funds.tsx:10` reads wallet and booking money only when API identity, booking ID or status changes. The parent receipt refresh at `web/components/booking/journey.tsx:26` can return the same status, so a new settlement request or changed online/offline amount does not trigger a fresh money read. The error UI at `booking-funds.tsx:14` supplies no retry callback and still displays loading copy when the initial read fails.

Scope: `booking-funds.tsx`, `journey.tsx`, existing client request helpers; add a focused `money.spec.ts`/`customer-booking.spec.ts` fixture. Introduce explicit invalidation/revision or one owned receipt-and-money read coordinator; avoid duplicate unrestricted pollers. Refresh on manual status check, successful funding/cancellation, visible-tab return and relevant events. Preserve session epochs and abort/ignore stale reads.

Done: a completed booking receives a settlement request while its receipt is open and exposes the correct payment action; paying from wallet updates due/balance without status change; failing either read shows a retryable error without endless loading or false zero balance; old customer responses cannot replace a new session's data.

### FE-02 — Add safe financial step-up OTP [P0]

Evidence: `api/internal/httpapi/money.go:28` returns `money.fresh_auth_required` with manual logout guidance; withdrawals call `Fresh` at lines 128–130 and KYC also checks freshness. `web/components/auth/login.tsx:22` immediately redirects authenticated providers, so merely linking to login cannot renew proof. `wallet.tsx` provides no step-up flow.

Scope: identity/API owner defines a realm-bound recent-auth contract and actor-preserving verification; frontend owner adds a reusable provider step-up dialog with safe return to KYC/withdrawal. Likely paths: `api/internal/identity/**`, `api/internal/httpapi/auth.go`, `api/internal/httpapi/money.go`, `web/components/auth/**`, `web/components/money/wallet.tsx`, generated contracts. Do not bypass freshness, silently switch accounts, or replay a withdrawal automatically after verification.

Done: expired recent-auth receives a clear OTP action; correct code refreshes proof for the same provider; wrong/expired/rate-limited code preserves amount and explicit final confirmation; account switch discards the old intent; unknown original withdrawal is resolved by its original key/reference before a new command. Add real-Postgres authorization tests and export-only browser cases.

### FE-03 — Resolve unknown account edits and protect financial drafts [P0/P1]

Evidence: account PATCH at `web/components/auth/account-panel.tsx:30-33` has optimistic versioning but no retained-command hook or explicit outcome reconciliation. `web/components/money/shared.tsx:24-30` retains uncertain command identity only in mounted memory; `campaigns.tsx:12-18` stores the current message locally and can load another draft. Money/campaign/KYC forms do not use the shared leave guard.

Scope: `account-panel.tsx`, `provider/use-command.ts`, `provider/use-leave-guard.ts`, money `shared.tsx`, `wallet.tsx`, `campaigns.tsx`, and API profile behavior if an idempotent command is chosen. Reconcile account PATCH by authoritative reread/version before offering resend; never invent idempotency support the API does not have. Add dirty/unknown-aware navigation and draft replacement confirmation. Keep private drafts out of browser persistent storage; existing server campaign drafts are the durable source.

Done: a lost name-save response can be resolved without clobbering newer data; campaign navigation/loading another draft requires save/discard when dirty; a money timeout exposes exactly one recoverable intent; refresh clearly explains how to inspect server pending operations; logout/account switch cannot revive old drafts. Test lost response after commit, conflict, Back, external gateway navigation and account switch.

### FE-04 — Complete history pagination and all-client search [P1]

Evidence: `web/components/provider/clients.tsx:33` explicitly searches loaded records only. `api/internal/httpapi/shop.go:82` passes only a cursor. Customer history is `LIMIT 100` with no cursor at `api/internal/money/payments.go:416-417`; wallet history is truncated to 100 transfers, 50 payments and 100 outgoing requests at `api/internal/money/store.go:186,202,218`. Campaign audience is capped at 1,000 contacts (`api/internal/campaign/store.go:87`). Frontend currently renders only those returned arrays.

Scope: server-scoped cursor/search contracts first, then generated contracts and `clients.tsx`, manual-booking client picker, `wallet.tsx`, `campaigns.tsx`. Use stable composite ordering and opaque cursors; keep privacy/tenant filters in every query. Separate current balances and recent overview from paginated history. Show active filters and explicit loading/empty/error states. Normalize Persian/Arabic digits and name variants consistently; design phone search around existing encrypted storage rather than adding plaintext columns.

Done: a seeded contact beyond page one is searchable; booking 101 and payment 51 remain accessible; pagination is bounded, nonduplicating and deterministic while new rows arrive; changing filters cancels stale reads; no cross-tenant search hits. Add PostgreSQL pagination/search tests and browser next-page/filter/retry tests. Full contact import/export is separate and must not be implied by this ticket.

### FE-05 — Complete booking lifecycle and truthful receipt language [P1]

Evidence: customer routes in `api/internal/httpapi/money.go:96-114` support list/fund/cancel; no customer time-change endpoint is exposed. Provider time movement exists separately. `journey.tsx:49,59` treats confirmed/in-progress/completed as one successful receipt and tells all three that the shop is waiting for the customer. Receipt access is present and must be retained.

Scope: agree explicit rescheduling and no-show policy with backend/product owner before schema/UI work. Default proposed rescheduling rule: atomically move an owned eligible confirmed booking while preserving its accepted price/funding snapshot; if the slot cannot be acquired, leave the original booking intact. Do not implement reschedule as cancel-then-create. Cash corrections use compensating audited records. Add state-specific receipt titles/actions, business identity on history items, future/past filters, cancellation outcome and customer notification preferences where supported.

Done: completed/cancelled/in-progress/held/expired states have distinct accurate copy and legal actions; failed reschedule preserves original capacity/payment; duplicate requests cannot produce two bookings; no-show and correction events preserve history and financial invariants. Backend concurrency and money tests precede UI acceptance. If policy remains undecided, omit the unsupported action and record a release decision rather than shipping a pretend button.

### FE-06 — Complete transactional notification journeys [P1]

Evidence: `docs/pwa-notifications.md` and `web/components/provider/push-settings.tsx:22` explicitly describe device registration without server Firebase delivery. Current provider inbox and shared live invalidations are implemented; paid SMS campaigns are distinct from booking confirmation/reminders.

Scope: coordinate durable customer/provider transactional events and reminder jobs with the backend owner. Add customer-visible delivery/preferences/status only for implemented channels. Keep provider inbox available when push is off. If remote push is included, implement sender/retries/invalid-token cleanup/session authorization before changing UI copy. Extend `public/sw.js` allowlists only alongside actual owned destinations.

Done: booking, time change and cancellation generate deduplicated durable messages; reminder reschedule/cancel races do not send stale instructions; failed/unknown vendor delivery is honest; lock-screen notification reveals no name, money or appointment detail. Real consenting handset and installed-device delivery evidence is required separately from fixture tests. Promotional credit accounting must not accidentally meter transactional reminders.

### FE-07 — Build browser history semantics before page animation [P1]

Evidence: `journey.tsx:25` stores steps in React state and `journey.tsx:45` only replaces browser URL after hold creation. `provider/use-leave-guard.ts:5-16` captures anchor clicks and `beforeunload`, not same-document browser Back/Forward. Some links use full document navigation while provider navigation uses Next links.

Scope: define a small route/history contract for booking stages, dialogs and provider navigation. Public selection can live in non-sensitive URL/history state; credentials, names, phones, amounts accepted as authority and financial commands cannot. Restore draft selection and scroll where safe; server booking ID remains authoritative after hold. Reuse Next routing and feature-detect browser APIs; avoid a second routing framework. Handle browser/OS Back with a tested save/discard/resume policy without trapping the user or creating history loops.

Done: browser Back from time/review follows the visible journey; Back does not silently abandon an uncertain command; a direct booking receipt and gateway return open correctly; Android hardware Back and iOS swipe-back do not create duplicate bookings or expose private previous-account screens. Keyboard and explicit close/back controls work independently of gestures. Record unsupported platform behavior honestly.

### FE-08 — Apply bounded native-feel motion [P2, after FE-07]

`notes/ideas.txt` requests OS-like navigation, smoother animation, video/GIF and 3D presentation. The smallest useful implementation is shared press/selection/sheet/status motion, then one measured navigation enhancement. Reuse existing CSS tokens and the installed `motion` package only where needed. Preserve stable text/input positions and remove decorative movement for reduced motion. Do not animate every navigation or add a WebGL/3D engine to authenticated operational routes.

Optional marketing experiment: one lazy poster-first short video or lightweight CSS depth effect below primary content, with explicit pause and static fallback. It must improve a measured acquisition outcome without worsening the loading budget; richer 3D is a separate optional experiment. No GIF loops in critical forms or calendars.

The installed Next 16.3.2 guide at `web/node_modules/next/dist/docs/01-app/02-guides/view-transitions.md` says App Router `ViewTransition` works without extra configuration and documents directional `transitionTypes`. Prefer a small production-export proof using that supported interface over adding a route-animation library. Do not add the obsolete `experimental.viewTransition` flag or independently install React canary. Match the installed guide and types at implementation time. Browser View Transitions remain progressive enhancement with reduced-motion handling and an immediate fallback; native OS gestures still belong to the browser. Sources checked 2026-10-17: [current Next guide](https://nextjs.org/docs/app/guides/view-transitions), [Vercel integration reference](https://github.com/vercel-labs/agent-skills/blob/main/skills/react-view-transitions/references/nextjs.md), [MDN View Transition API](https://developer.mozilla.org/en-US/docs/Web/API/View_Transition_API), [MDN reduced motion](https://developer.mozilla.org/en-US/docs/Web/CSS/Reference/At-rules/%40media/prefers-reduced-motion).

Done: no action waits for animation; focus returns correctly; stale private content is never snapshotted across account changes; reduced-motion/low-power devices receive a quiet fallback; existing initial-byte limits and measured navigation responsiveness remain green. Compare the same task before/after, not subjective animation counts.

### FE-09 — Finish PWA install/update and device acceptance [P1]

Evidence: `web/app/pwa.tsx:7-10` registers one worker. `web/public/sw.js:1-12` immediately activates and caches only the generic offline page. Existing install instructions are already in `account-panel.tsx:55`. There is no offline CRUD store or write queue.

Scope: optional install affordance after a successful task, feature-detected native prompt where supported and platform-specific instructions otherwise. Suppress install promotion in standalone mode. Add an app-version/support identifier and non-disruptive update action only when no dirty/unknown state exists; coordinate retained old static chunks with deployment. Keep one worker and preserve the API/private-data cache prohibition.

Done: Android Chrome and installed iPhone PWA pass real keyboard/safe-area, camera/photo, OTP, deep-link, tab-return and gateway-return checks; offline before mutation says unsent, online retry requires user intent; worker upgrade during editing does not force reload or lose work. Browser installation differs by platform and must be tested: [web.dev installation](https://web.dev/learn/pwa/installation).

### FE-10 — Accessibility and RTL acceptance across every journey [P1]

Existing foundations include `lang=fa`, `dir=rtl`, local fonts, one main landmark, Radix dialogs, focus styles, Persian date controls and reduced-motion tests. This audit did not perform a screen-reader/device certification. Complete semantic/error/focus checks on money/KYC/campaign forms as well as the older provider screens.

Scope: shared `web/components/ui/**`, `app/globals.css`, relevant feature CSS/TSX, and a small dedicated accessibility spec using the existing browser setup. Add automated accessibility checking only if its dependency is justified; include manual keyboard and VoiceOver/TalkBack scripts regardless. Link inline errors to fields, focus first invalid field, announce state once, expose all icon-only controls and avoid disabling the only recovery action.

Done: 320/390/768/1280px plus 200% zoom; long Persian text and Latin identifiers; English/Persian/Arabic digits; 44px product target sizing; visible unobscured focus; correct dialog close/return-focus; usable calendar without drag; no color-only state; no horizontal page overflow; Tehran dates unchanged in Honolulu/Kiritimati; reduced motion removes nonessential translation/loops. Test a real screen reader, virtual keyboard and RTL native Back. English interface translation is not implied by RTL support.

### FE-11 — Support, policies, metadata and marketing handoff [P1]

Evidence: the current route inventory has no help/privacy/terms/data-request destination. `web/app/layout.tsx:8` hardcodes `https://vaghty.com`. `api/main.go:177-180` serves generic exported business HTML after visibility checks; `web/app/business/page.tsx:4` has a generic profile title. New wallet/payment/campaign/unsubscribe route files omit the `robots` metadata used by older private routes.

Scope: add approved support contact, concise help/privacy/terms pages and a data-request workflow owned by operations. Provide recovery entry points from account, payment/booking errors and disabled features. Add `noindex` to private/transaction/token pages; noindex is not authorization. Derive production origin from validated deployment configuration. Render escaped public-only per-business title/description/canonical/social metadata in the Go public-shell path, preserving compression/cache correctness and unpublished visibility. Add sitemap/robots only for indexable public routes.

Done: real support channel, response owner and published retention/deletion policy exist; no invented support address or legal promise; private booking/payment/token IDs never appear in share tags, sitemap or analytics URLs; renamed aliases point to canonical published profiles; unpublished/deleted shops have no cached private preview; metadata works without JavaScript. Add Go shell/escaping tests and exported metadata/link checks.

### FE-12 — Instrument conversion and client health without contact leakage [P1]

Evidence: source search found no web event pipeline, UTM handling, client-error/RUM integration or consent-control surface. Existing profile views are deliberately anonymous/day-deduplicated counts, not verified unique customers.

Coordinate with the master analytics/privacy plan. Implement a small typed event helper and consent/preference controls where selected policy requires them. Suggested frontend intent events: landing CTA, setup-step viewed/saved, publish attempt, service/date selection, quote displayed, OTP requested, checkout begun, payment redirect, install help, error/retry. Derive authoritative booking-confirmed/payment-settled/campaign-delivered events on the server; never count a button click as a conversion. Attach coarse route, release, campaign IDs and pseudonymous IDs under the chosen retention policy. Strip query strings and identifiers from captured URLs.

Never capture OTPs, phone/name/address, national code, IBAN, SMS body, appointment notes, unsubscribe tokens, cookies or wallet/receipt page recordings. Do not add third-party session replay to private journeys by default. Marketing permission, transactional communication and analytics preference are distinct. Test event schema, duplicate suppression, opt-out and zero-PII payloads using fixtures; verify actual ingestion in staging.

Done: a provider activation funnel and customer booking funnel can be joined to server outcomes without double counting; published dashboards distinguish attempts, successful confirmations and monetary settlement; failure/request IDs correlate operationally without leaking contact data. Attribute marketing by explicit sanitized campaign dimensions, not copying raw URLs.

### FE-13 — Control frontend scale and production performance [P1]

Evidence: per-route byte budgets exist (`web/perf-budgets.json`) and fixture LCP/CLS/long-task tests exist (`web/e2e/perf.spec.ts`). They do not prove field performance. Wallet polls every 15 seconds, payment every four seconds, campaigns every 15 seconds (`wallet.tsx:17`, `payment.tsx:13`, `campaigns.tsx:13`); payment polling currently continues after terminal states and campaign reads lack an in-flight guard. Public calendar/date/Firebase boundaries are already lazy.

Scope: retain byte ceilings; stop terminal payment polling; pause hidden/offline polling; add bounded jitter/backoff and cancellation/in-flight deduplication; reconcile via existing invalidations where appropriate. Keep old content readable during refresh. Add new-route performance tests and private-data-safe real-user LCP/CLS/INP/error collection. Agree backend poll/stream budgets before increasing tabs/tenants.

Done: one mounted owner per stream/read coordinator; slow requests cannot create an unbounded overlap; closing the panel/unmount cancels safe reads; idle terminal payment makes no repeated requests; 50 visible tabs have predictable request cadence. Target field p75 LCP ≤2.5s, INP ≤200ms, CLS ≤0.1 as launch objectives, then record actual device/network/cohort evidence. These follow the [Core Web Vitals recommendations](https://web.dev/articles/vitals); fixture/lab results are not field measurements. Do not raise asset budgets merely to accommodate a visual refactor.

## Mapping to the master backlog

Use the canonical `V1-*` IDs for execution, dependencies and status. The `FE-*` labels in this audit are evidence groupings, not a second backlog.

| Audit evidence / requirements | Canonical work |
| --- | --- |
| FE-01 booking-money read recovery and freshness | V1-13 mutation/recovery; V1-37 integrated gates |
| FE-02 financial step-up | V1-15 step-up OTP |
| FE-03 retained commands and dirty forms | V1-13 mutation recovery; V1-14 navigation/drafts; V1-24 campaign UX |
| FE-04 search and complete histories | V1-11 server client search; V1-12 history pagination; V1-24 campaign UX/history |
| FE-05 receipt/lifecycle completeness | V1-03 cancellation visibility; V1-16 customer reschedule; V1-17 attendance correction |
| FE-06 durable notices and delivery | V1-18/V1-19 notices and SMS reminders; V1-20 optional push |
| FE-07 native history semantics | V1-14 native navigation/drafts |
| FE-08 bounded motion | V1-34 motion |
| FE-09 install/update/device behavior | V1-33 PWA update; V1-37 integrated gates |
| FE-10 accessibility and RTL | V1-32 accessibility/responsive polish |
| FE-11 support/privacy/public metadata | V1-27 privacy; V1-31 SEO/copy |
| FE-12 measurement | V1-28 tracking design; V1-29 instrumentation; V1-30 reports |
| FE-13 refresh scale and performance | V1-32 responsive/performance polish; V1-37 integrated gates |

Media is already implemented; its operational cleanup belongs to V1-25, with frontend quota/error/progress and accessible gallery acceptance included in the route matrix above.

## Execution order for smaller models

1. **Reproduce and specify:** one ticket at a time; read the listed files, cite the current offending branch, write a focused failing behavior test. If the source changed, report the new evidence before editing.
2. **Close immediate recovery:** FE-01; FE-03 money/account uncertainty; FE-02 with identity/backend owner. Use a stronger review for authorization, monetary invariants and replay behavior.
3. **Complete data access:** FE-04 contracts and API first, frontend next. Do not concurrently edit generated contracts from multiple tickets.
4. **Complete lifecycle:** FE-05 and FE-06 are vertical backend/UI slices after written policy and concurrency tests. A frontend-only model must not invent the server behavior.
5. **Make release usable:** FE-07, FE-09, FE-10, FE-11, FE-12, FE-13. Independent file scopes can run in parallel; shared auth, shell, generated contract and global CSS work must have one owner.
6. **Only after core gates:** FE-08 restrained motion/marketing experiments. Re-run matching accessibility and performance cases after each visual slice.

Each handoff records: ticket ID; files changed; contract/schema changes; tests executed with exact result; failure modes covered; screenshots/device evidence; remaining external gates. The next model should receive this ticket plus its focused context, not every historical parent document. Do not claim success from a source review or disabled-capability fixture.

## Verification commands and evidence boundaries

Run from the repository root; these frontend commands do not start app servers:

```sh
yarn --cwd web test
yarn --cwd web build
yarn --cwd web typecheck
yarn --cwd web verify
cd web
PLAYWRIGHT_EXPORT=1 yarn playwright test --config playwright.existing.config.ts money.spec.ts customer-booking.spec.ts refinement.spec.ts
```

Use the relevant existing file list for each ticket rather than repeating the full suite after every small change. After UI integration run the full export-only configuration and keep its report/screenshots. Build before export-only browser checks; those tests render `web/out` and can otherwise validate stale output. The ordinary `yarn test:e2e` configuration starts servers and must not be used while the user's no-autostart preference remains in effect. Full integration acceptance is performed against user-started staging/test apps with explicit disposable data and real PostgreSQL; export fixtures alone do not prove persistence, cookies/proxy behavior, gateway/SMS delivery or PWA workers (the export config blocks service workers).

Final release evidence must cover every route/persona above, separate customer/provider sessions in one browser, two-device conflicts, slow/offline/unknown outcomes, real Android/iPhone acceptance, controlled vendor transactions/messages, data/privacy review, and field performance. Preserve the current free-wallet policy, integer Rial API arithmetic with explicit Toman input, Tehran civil-time rules, database occupancy constraints, exact command retries and server-owned payment truth through every polish change.
