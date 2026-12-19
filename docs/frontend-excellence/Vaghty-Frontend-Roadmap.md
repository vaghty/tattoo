# Vaghty · Frontend excellence roadmap

**19 December 2026 · Engineering and design handoff · Proposed work only**

## 1. Executive summary

Start with the unrequested write on the salon publication checklist. With a restored dirty draft, each Edit action issued one workspace POST. Ordinary blur, reload and explicit continuation have their own passing coverage. Fix the two navigation callbacks without disabling explicit saves.

Next, give tattoo owners a real Today destination and separate sending a brief from securing a time. Make the subscription requirement visible before setup, retire the remaining collection language and preserve verified historical reads. Keep the warm Persian typography, stable exported shells, realm boundaries and existing performance limits.

**Decision:** proceed with scoped fixes and design validation. This is a partial semantic audit with broad automated coverage, not release authorization. Sections 31 and 40 pair each finding with an executable task. Section 41 orders dependencies.

## 2. Audit metadata and exact commit SHA

[vaghty/tattoo](https://github.com/vaghty/tattoo) • integration branch dev • [d539baf3fe6675f0e0568e09d90389f745e13f20](https://github.com/vaghty/tattoo/tree/d539baf3fe6675f0e0568e09d90389f745e13f20/web). Tehran date. Separate docs/frontend-excellence-d539baf branch. No app, dependency manifest, backend, database or production changes. Findings describe this snapshot only.

## 3. Scope and methodology

Read GitHub heads and compare metadata, refresh the prior verified path manifest against the nine-commit delta, fetch pinned blobs into scratch, parse TS/JS, inventory CSS, follow critical commands and run immutable export fixtures. Direct Git clone required credentials unavailable in scratch. Coverage relies on the earlier tree list plus compare, not independent Git object verification. The build, tests and 29-route manifest provide independent cross-checks. No dependency or build output is counted.

Evidence vocabulary in §40: runtime means controlled synthetic browser observation, test means automated result, source means code behavior or a source-derived risk, hypothesis means design judgment. A risk does not establish a production failure. Confidence is high for the exact reproduced event or explicit branch, medium for effects inferred from source and low for user emotion or untested environments. Prior audit observations carried forward on unchanged paths are medium confidence until individually rechecked.

## 4. Repository investigation

| Remote branch | Head observed | Interpretation |
|---|---|---|
| dev, feature/vaghty-two-business-types, work/vaghty-release-1219 | d539baf3fe6675f0e0568e09d90389f745e13f20 | Integrated. Latest change preserves setup scroll while service code loads. |
| main | 7792485d6b03faa7b358fd83ae707c341a421378 | Older planning base. No production inference. |
| feature/typed-scheduling-continuation | dd696300e61e37123a6b450de2b96c8ca667c846 | Earlier integration before draft, image, retirement and scroll changes. |
| docs/frontend-excellence-audit | 02f88fcdbbfdf9997715726adacd0254645a667d | Prior audit, 41 cards and earlier path census. Superseded here for the pinned dev build. |
| work/production-zero-cost | 224efdefe63a3b547db915ef32770841fc0b265a | Infra work excluded. |

No root, web or destination AGENTS found in the checked paths. [.agent context](../../.agent/CONTEXT.md) restricts app servers. [Product contract](../two-business-types/Vaghty-Roadmap.md), [resume](../two-business-types/RESUME.md) and [implementation ledger](../two-business-types/LEDGER.md) supersede earlier wallet-oriented examples for new work. MVP checks run on push. The other SBOM workflow targets a separate branch. No deployment requested.

Node 24.24.0 used with Yarn 4.18.0, Next 16.5.0, React 19.2.8, TS 5.9.3 strict, Tailwind 4/PostCSS, Radix, Lucide, motion, React Day Picker, Firebase, QR generator, Playwright 1.62.1. Use web/package.json as authority. The ordinary dev command and default Playwright server were deliberately excluded.

## 5. Audit coverage report

[File ledger](coverage.tsv) contains 475 paths, including 60 assets and yarn.lock. 414 code/config/text paths processed, including one generated API contract. Excluding that contract leaves **413 first-party text paths**. Automated coverage 413/413. TypeScript parser covered 344 script modules including the contract, zero parse diagnostics. 52 stylesheets received declaration scans. Binary assets were fetched and built, with selective rendering only. Lock integrity was exercised by immutable installation.

The current ledger conservatively records 36 targeted passage reviews (8.7%), plus 28 other route mappings (64/413 or 15.5% combined). The retired page is already in the 36. No full manual file-by-file percentage can be inferred from this. Earlier 87 targeted reviews are labelled separately and are not additive. Automated observations and linked tasks indicate review responsibility, not defects in every file. Excluded generated .next, out, caches and dependencies. For the next pass, begin with remaining booking, auth, offline and payment paths marked parsed, then feature CSS and test assertions. Record per-file invariants and test evidence before advancing status.

## 6. Product understanding

Vaghty helps customers choose a business, secure a real appointment or negotiate a request, then return to manage it. Providers need to run today, triage work, and keep a credible public profile. Salon/barber uses the service and duration path, with optional price and separate custom intake; tattoo uses portfolio, a published questionnaire and a private mandatory reference image, then a negotiated appointment. Do not redesign studio as a salon catalogue or imply multiple independent resources where there is one. Subscription is a provider concern. The intended new booking flow must not invoke customer checkout; legacy receipts and authorized reconciliation are distinct from new financial actions.

Trust comes from knowing who will respond and whether a slot is actually reserved. Revenue comes from verified provider access. Do not present top-ups, customer deposits, settlement or refund initiation. /wallet/ is a booking history compatibility URL. /provider/money/ is now a static path to subscriptions. A12 remains open for other surfaces. Do not remove the callback path used by provider renewal.

## 7. User roles and mental models

| Persona | Mental model and signal of success |
|---|---|
| Guest | Can I trust this place, is it for me, what can I do next? Real work, location and one meaningful CTA. |
| Salon customer | What service, duration and time can I book? The receipt must say whether the appointment is confirmed, and what to do next. |
| Tattoo customer | Can I share a personal reference safely, and who replies next? Separate request sent, offer received and confirmed. |
| Returning customer | Where is my appointment or request? One hub, not a financial metaphor. |
| Salon provider | What do I need to do today? Agenda, calendar, services and custom queue only when enabled. |
| Tattoo provider | Which briefs need attention, and when is my next session? Requests and calendar before editor settings. |
| Unpaid or lapsed provider | How do I activate or renew without losing work? Explain verified pending payment, preserve draft, no operational flash. |
| Staff/operator | Separate admin app is outside the frontend audit; do not assume public provider roles inherit staff capability. |

A customer entering through an artist link should recognize that artist before accepting an OTP prompt. A returning owner expects the next appointment without re-entering setup. A staff label grants no extra scheduling resource. Validate role-specific access with the server, including old tabs and withdrawn memberships.

## 8. Route and screen inventory

See [route edges and per-route payloads](routes.tsv). All 29 exported entries are below. Each maps to web/app plus route plus page.tsx. Source shorthand refers to web/components unless qualified. Apply the referenced task priority and §37 interaction contract.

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
| /wallet/ | money/wallet and booking data | customer nav/deep link → existing appointments/history | Appointment hub is canonical target; retain booking history without balance or transfer controls. UX-101. |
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
| /provider/money/ | app/provider/money/page.tsx static | old bookmark → subscription | Separate subscription from legacy balances; do not imply history erased or permit forbidden new work. UX-204. |
| /provider/offers/ | offers/provider | menu/bookmark → governed legacy state | Preserve allowed historic reads and recoverable pending operations; typed no-new actions. UX-204. |
| /provider/profile/ | provider/profile, portfolio/username | account/share → edit then public preview | Separate tattoo profile from questions; retain valid media authorizations, explicit username save. UX-201, TEST-201. |
| /provider/reports/ | provider/reports | menu → range/operations summary | Explain window and empty state, distinguish appointments/revenue history from new payment. UI-003, UX-204. |
| /provider/services/ | provider/service-catalogue and setup | salon nav → edit/publish services | Salon service details visible, duration required, null price distinct; intentional tattoo legacy destination and no service requirement. UX-201, UX-202. |
| /provider/setup/ | provider/setup, Enrollment or Studio | sign-up/old link → complete step or enroll | True draft vs publish; checklist Edit is navigation only, every primary write actionable. STATE-001, UX-203. |
| /provider/subscription/ | subscription/status/checkout | gated route/account → verified status or renewal | Preserve name/type and retry, distinguish billing error, temporarily unavailable and already active. UX-203, UX-205. |

Variants: /business/@username, tenant subdomains and generic /business/ have explicit origin/canonical and neutral fallback rules. Booking query variants include request creation/list/details, receipt, and safe auth return; provider calendar has request list/detail and date views. Filters, modals, photo crop, OTP and delivery statuses are states, not additional exported pages. app/error.tsx, app/not-found.tsx, provider/loading.tsx and service-worker offline.html are support/error paths, not page count; ensure a real focusable retry and safe link home. Do not query or mutate a production account to certify any path.

Selectors to preserve and validate: /discover/?neighborhood, /business/?id&review&services, /business/@username/, tenant origin, /booking/?business&services&date&start&offer, custom=1, request and id branches, /login/?next, /payment/?realm&id&start, /unsubscribe/?token, /provider/calendar/?date&start&appointment&request&book&client, /provider/calendar/history/?status and /provider/offers/?client&slot_start&slot_end. These are selector families, not instructions to combine contradictory keys. Reject ambiguous identities, preserve approved return destinations and never send token-bearing URLs to analytics. In development the Next rewrite maps the public handle. Production resolution depends on Go/host routing.

## 9. Current architecture

```mermaid
flowchart TD
 Route["App Router static page/layout"] --> Shell["Public/customer/provider surface"]
 Shell --> Session["Realm session store and workspace"]
 Shell --> Local["Local UI, forms and URL"]
 Session --> Read["API client + scoped read cache"]
 Read --> Go["Go /v1 API; server authoritative"]
 Local --> Draft["Current tab sessionStorage for chosen drafts"]
 Local --> Commands["Explicit versioned actions and idempotency"]
 Commands --> Go
 Go --> Pub["Redacted public directory snapshot"]
 Session --> Mem["Memory-only bounded private offline views"]
 Export["Static export assets"] --> SW["Credential-free service worker"]
```

Preserve independent customer/provider realms, owner-proof fencing, short-lived cached reads, idempotency, and restrictive service worker boundaries. The fragile part is coupling: booking/journey.tsx combines URL parsing, steps, drafts, quote recovery and legacy payment; provider/setup.tsx combines editable data, route progression and command state; provider/shell.tsx decides eligibility, routes, tabs and substitutes the entire Studio surface. Code size is a clue, not a reason to split presentational markup that already has one owner.

## 10. Current state-management architecture

Local hooks own form edits. Session providers mediate authenticated reads. Draft helpers store tab-local JSON. Workflow branches consume both live and remembered values.

The same mutation crosses three timelines: the user edits now, a request may finish later, the owner or version can change meanwhile. Check all three before applying UI updates. A cancelled read can be ignored. An interrupted write needs reconciliation even when its component unmounts.

## 11. Current design-system assessment

[CSS declaration census](styles.json) reports observed property/value frequencies, including custom properties. It cannot resolve runtime cascade, arbitrary utility expansion, generated colors or styles inside scripts. globals.css defines .75rem radius and app-level controls. experience.css:57–62 supplies 12/20/26px control, surface and overlay radii plus 80/160/240ms timing. Button uses utility variants and polymorphic Slot. Studio still uses native buttons in independent CSS. Keep native behavior, align the visible contracts.

Component index under components/ui includes button, choice-select, amount-input, date/time pickers and popovers, dialog, loading, skeleton, request-state, connection-status, theme-toggle, appearance-settings and local-file-preview. Cross-feature primitives also live in notifications/toasts, auth/profile-menu, customer-nav and provider/workspace-menu. Consolidate only when interaction and state semantics agree.

## 12. Mobile-first assessment

Place primary booking action above safe-area chrome without obscuring focus. Put secondary settings behind explicit labels, not icon-only discovery. Keep a stable bottom-nav geometry across provider roles, with a transparent no-access state. Support 320px reflow, touch-first primary actions (internal 44–48 CSS px, not the WCAG definition), enlarged text, keyboard, reduced motion and non-drag appointment alternatives. Unify breakpoint/keyboard ownership across experience.css and ui/viewport.tsx; test rotation, input-to-input transitions and fallback without VisualViewport. Test physical iOS keyboards and Android rather than treating desktop responsive mode as proof.

[Discovery](discover.png) at 320×568 leaves the empty-state explanation below the visible area while the icon is already visible. The example location truncates inside the combined search row. Stack action under field when the input cannot retain a readable sample. Keep the reason and reset link together above bottom navigation. [Login](login.png) preserves LTR telephone input. Use numeric OTP, one-time-code autocomplete, paste, resend cooldown and an edit-number exit. [Landing](landing.png) wraps provider login. [Retired link](money.png) correctly avoids rendering a private dashboard.

ViewportObserver uses a 100px delta and returns early without visualViewport. Keep the CSS document independently scrollable. When focus enters an editor expose the caret and error, collapse nonessential navigation, maintain the submit action in flow and recompute after rotation. Never add keyboard and bottom safe inset twice. On Back close one overlay first, then restore exact query and list offset after content settles. Cancel delayed scroll on user touch.

## 13. Complete UX assessment

| Journey | Minimum decisions to instrument | Likely friction and smallest recovery |
|---|---|---|
| Discovery | location if needed, business | Keep submitted filter and scroll. Retry failed query without renaming prior rows. |
| Salon | service, day, slot, confirmation | Requote near lost slot. Reuse verified identity. No payment step. |
| Tattoo | image, required answers, note, send, later offer | Preserve compatible answers and preview in current session. Clearly mark whether artist or customer acts next. |
| Returning customer | appointment or request, detail, permitted action | Reach either class within two destination choices. Keep cancelled history visible. |
| Salon owner | type, name, plan, service duration, hours, publish | Reveal unmet readiness item inline. Edit never implies Save. |
| Studio owner | type, plan, questions, hours, publish, queue | Offer suggested questions with explicit confirmation. Today and Requests each one navigation action away. |
| Renewal | plan, gateway, verified return | Show pending on return and recheck. Do not ask for a second payment on timeout. |

These are decision models and proposed budgets. Tap counts, elapsed times and abandonment remain unmeasured. Apply Nielsen visibility and error prevention to command results, recognition over recall to retained summaries, Hick’s Law to competing CTAs, Fitts’s Law to short grid blocks, Jakob’s Law to normal Back behavior and Gestalt proximity to time and duration. Confirmation only for consequential or irreversible actions. Give a clear discard path instead of repeatedly warning during ordinary navigation.

## 14. Emotional design and joy assessment

| Stage | Emotional hypothesis, not a measured result | Intervention |
|---|---|---|
| Discovery/profile | Curiosity becomes uncertainty if category or results are mislabeled. | Show applied filter, real work and a coherent next action; keep returned scroll and state. |
| Slot selection | Worry about losing a good time. | Confirm duration/Tehran time, keep selected service, offer nearest alternatives on conflict. |
| Studio brief | Vulnerability about sharing a personal image. | Say who can see it before upload; preview, replace, retention copy only if confirmed; no persistent private blob. |
| Pending and confirmation | Users may equate ‘sent’ with ‘booked’. | Use separate success headings and next operator; subtle state change after server confirmation, not before. |
| Provider setup | Uncertainty whether the platform saved silently. | Local draft indicator, explicit action, field-level errors and one clean saved result. |
| Operator day | Switch costs are more frustrating than a lack of animation. | Put Today, Requests or Calendar in familiar persistent locations; preserve date/filter context. |

Visceral goal: recognizable work and calm type before promotional copy. Behavioral goal: a chosen time remains visible through OTP. Reflective goal: a reliable return path to the exact receipt or unresolved brief. Validate by asking participants what happened, who acts next and whether they would trust an interruption. At renewal, replace anxiety about paying twice with a dated status and harmless recheck.

## 15. Premium visual design assessment

Keep the existing Persian-first warm surfaces, terracotta action color, ink typography and measured sage feedback. Let salon and studio imagery carry identity, not a different set of gradients or token systems. Put portfolio work before studio details; use grouped service lines rather than cards nested in cards; use a clear day agenda rather than a dashboard studded with generic stats. Retain decorative imagery on editorial discovery only where it supports recognition. Prefer a single primary decision per viewport and two status treatments at most: textual labels and a meaningful symbol. Avoid confetti, fake urgency and motion that delays fast operators.

In [profile at 390](profile390.png), controls, statistics, favorite, story and tabs occupy most of the first frame before the work appears. Keep location and artist visible, reduce statistics to inline facts and place a work sample directly after identity. On [desktop](profile1440.png) retain a readable summary beside the gallery. Treat synthetic avatars as fixtures, never evidence of poor production photography.

## 16. Anti-AI-slop findings

| Evidence and risk | Replacement and measurable review |
|---|---|
| [Today](today390.png) places an empty custom queue before an in-progress client. Attention cost for a busy operator. | Show next client first. Collapse zero requests to a labelled count. Show actionable requests ahead only when urgent. At 390 the active visit and its verb fit before scroll. UI-003. |
| [Services](services390.png) repeats a framed panel, icon tile, status and separate Edit surface per service. Scanning suffers as lists grow. | One list with title, duration, optional amount and trailing action. Use icons only for distinguishable categories. Show three short rows at 390×844 with normal text, expand at zoom. DS-001. |
| [Profile](profile390.png) repeats availability as a button and tab. | One primary next action and secondary date link opening the same selected day. Keep one active indicator. UX-104. |
| [Calendar](calendar390.png) uses compact blue blocks against a terracotta shell. Blue conveys operational state only if decoded. | Keep schedule color where meaningful, add text and list alternative. Never rely on hue or drag alone. A11Y-201. |

Preserve editorial breathing space where it frames photography. Do not add a badge, shadow or gradient to fill a gap. Review analogous desktop frames [Today](today1440.png), [services](services1440.png) and [calendar](calendar1440.png) against the same task hierarchy.

## 17. Persian and RTL assessment

Keep lang=fa and dir=rtl; use logical spacing and isolate handles, phone numbers, Latin brands and URLs with bdi or the appropriate local direction. Normalize Persian/Arabic characters and digits for search/canonical API data without silently rewriting displayed names. Use shared Tehran time and calendar helpers, localized public copy and short verbs («ارسال طرح»، «درخواست ارسال شد»، «نوبت قطعی شد»). Neutral boot/metadata copy must not flash the wrong type. Explicitly audit noon/midnight, calendar boundaries, half-spaces, mixed strings and no price vs zero. Do not promise translation locale expansion as a dependency for fixing Persian.

app/layout.tsx:22 establishes Persian and RTL. Use «کسب‌وکارها» before type resolution, «مشاهدهٔ زمان‌ها» for availability, «در انتظار پاسخ هنرمند» for sent briefs, «پایان خدمت» for the nonfinancial action. Normalize ي/ی and ك/ک only in comparison keys, preserve نیم‌فاصله in names and accept ۰۱۲, ٠١٢ and ASCII. Keep canonical time values in Tehran civil date order, Saturday-first calendar, ascending DOM slot order, direction-aware chevrons, nonmirrored clocks and brand icons. Test Nowruz, leap Esfand, midnight, mixed @handles and pasted +98. Centralize status verbs in a typed fa dictionary with fallback to a neutral recoverable string. Avoid leaking raw server codes.

## 18. Frontend architecture assessment

The import graph resolves 1,006 local edges including dynamic and type imports. Four apparent cycles pair shell/Studio, session-provider/events, date picker/popover and time picker/popover. Each reverse reference inspected is type-only. Do not add a runtime cycle workaround. A graph with no incoming edge is a deletion candidate only. ARCH-002 requires build and CSS verification.

Booking journey reaches 88 other paths transitively. Setup reaches 85. These include types and lazy imports and do not represent initial bundle size. The highest return boundary separates domain decisions from transport and shell navigation, with a narrower editor API than the full ProviderContext.

## 19. React and Next.js assessment

Do not replace static export with a server runtime as a shortcut. Keep server components for static shell/metadata and small dedicated client islands. Inspect actual network and interaction profiles before introducing a query library or changing webpack split rules. First remove accidental workflow coupling using existing React and TypeScript.

next.config.ts preserves trailing slashes and shared authenticated-session webpack chunk. Keep public copy and metadata static and put search-parameter access under a client boundary with a stable loading fallback. Resolve tenant data after identity, reserve geometry and avoid hardcoded business type in HTML. Static export precludes relying on per-request Next middleware or runtime revalidation. Use API freshness and versioned public assets instead. Keep Go authorization authoritative.

For a cold and warm booking entry record commits during slot choice, login return and quote refresh. Compare stale controller cleanup, Strict Mode effect replay, network fan-out and focus. Profile before splitting contexts. Avoid blanket memoization, preloading all calendar/media chunks or masking hydration warnings below the root. The development replay scenario remains untested here.

## 20. State management assessment

journey.tsx has 27 useState and 10 useEffect lexical call sites, setup.tsx 20 and 7. These are concentration signals. The actual hazards are a navigation callback sharing a write path, a restored snapshot facing a new owner or version, and a pending command surviving a change in intent. session-core.ts:25–28 already clears scoped draft prefixes and enforces realm paths at :83. Keep both. Studio now scopes its key by profile, workspace and revision, yet save creates a new command key per click and reports a generic failure. A transport timeout cannot establish rejection.

Proposed draft envelope: schema, realm, actor, workspace, baseRevision, savedAt, expiresAt and allowed fields. Store selected non-sensitive profile fields in sessionStorage only. Start with a proposed 30-minute idle expiry, warn before discard while active, validate shape, refuse unknown versions and ignore unreadable storage. Keep the editor usable in RAM and label that limitation. Clear on successful matching response, discard, logout, switch or expiry. On revision conflict show local versus fresh field changes. Never silently overwrite dirty state or copy an old draft into another key. Preserve a same-tab draft through reauth only after verifying identical scope. No durable private brief, OTP, media, token or customer record.

## 21. API and data architecture assessment

lib/api/client.ts:57–66 coalesces eligible reads by path, CSRF context, timeout and generation. read-cache.ts:17–29 separately checks generation. Keep cancellation ownership distinct from cache freshness. At the feature boundary use a canonical path, sorted stable filters, cursor, principal scope and generation. Never log the full key. Validate identifiers, enum, money/null and version at entry. Treat malformed successes as unknown for commands. Runtime guards can complement generated TS without adopting a schema library.

In public/discover.tsx:33–63 setApplied and cursor reset precede successful rows. On network failure, previous rows can survive. Store typed input, submitted query and last successful page separately. Commit query/rows/cursor together, fence on abort, dedupe IDs. Only prefetch the next cursor for the current success. Retry safe reads once with jitter if transient, respect Retry-After, stop on cancellation or scope change. Never blindly retry writes. Version conflicts refresh only the affected resource. Preserve independent partial results. Prove dedup with request logs before collapsing layers.

Backend dependencies: coherent paid-access and type flags, stable receipt lookup for unresolved commands, authoritative slot contention, private upload read policy and retirement of prohibited transaction initiation. No UI flag substitutes for authorization.

## 22. Feature-specific assessments

1. **Guest discovery:** landing → independent filters → labelled result scope → profile → safe back restoration. Show whether results are cached, never claim stale availability, and preserve real tenant context. Measure losing filters or wrong-category clicks, not inferred engagement.
2. **Salon booking:** profile → active service(s) → day/time → concise summary → OTP only when necessary → server-confirmed receipt. Duration always visible; null price is not zero. Failed validation or stolen slot preserves selections and recovers near the prior time. Exhaust nonfinancial calls in new journey tests.
3. **Studio request:** portfolio → reference + brief/questions → optional notes → verified submission → status timeline → latest offer response → confirmed receipt. Explicitly label private image before chooser. Audio-only, old form revision and failed upload are recoverable; never replay ambiguous commands or persist private blobs.
4. **Returning customer:** notification/nav → unified appointments and requests → detail → allowed reschedule/cancel → visible server status → account. Deep link, expired session and duplicate callback recover without another booking. Keep older receipt routes.
5. **Salon provider:** type/name → subscription activation → setup/first service → Today/calendar → modified time/service and optional custom queue. Explicit step commits, actor isolation and concurrent changes covered.
6. **Studio provider:** activation → questions/profile publication → Today/requests → offer review and appointment management. Route back means back, not a save; portfolio/profile and questionnaire have distinct locations. No salon catalogue dependency.
7. **Renewal/recovery:** owner direct protected link → explain closed/pending/lapsed distinctly → safe subscription return and confirmed scope → recover intended screen only when entitled. Ordinary customer permissions independent. Validate in two tabs with a controlled simulated backend and later real isolated integration.

Additional controls: preserve notification opt-out and durable inbox history independently of toast dismissal. Deep links must recheck the account and current status. Route salon custom intake only when enabled. A tattoo artist never needs a dummy service. Validate price omitted versus explicit zero independently of mandatory duration. Keep the single-resource calendar honest. No invented employee picker or client-side approval of an unverified payment.

## 23. Interaction and motion assessment

Retain 80ms press, 160ms local selection and 240ms maximum sheet entrance. Use fast ease-out on entry and a shorter exit. Reverse or cancel on interruption. Never delay navigation for exit. Animate opacity or transform only when motion helps locate a change. No auto-advancing slot selection. Keep the active day visible and horizontally reveal it without stealing focus. Under reduced motion update immediately, replace skeleton shimmer with a static shape and announce completion once. A swipe requires an equivalent visible button. Protect a dirty sheet from tap-outside or swipe loss.

## 24. Loading, error and empty-state assessment

Separate initial loading, background refresh, submit pending, no data, no filtered matches, closure, unauthenticated, unauthorised, offline, stale/conflict, and outcome unknown. Keep prior content only if explicitly labelled with its prior scope, never as new filter results. A local error should preserve input and focus; an ambiguous command must read back before retry. Use normal page navigation for real destinations, dialog for bounded interruptible edits and sheets only when focus/scroll/Back/keyboard behavior is proven. Preserve current Radix foundations.

| Surface | Initial/refresh | Empty or closed | Mutation/recovery |
|---|---|---|---|
| Discovery/profile | Keep stable dimensions; contextual background refresh | No matches vs no results vs stale snapshot | Retry bound to exact query; restore prior scroll, no stale booking claim |
| Booking/studio | Preserve known input, await authoritative prerequisites | No slots/unpublished vs forbidden | Stale quote/form, unknown submit, declined/cancelled, verified receipt |
| Provider setup/calendar | Status skeleton consistent across roles | Empty setup vs scope denied | Local draft, stale version merge/discard, slot conflict, no double submit |
| Enrollment/payment | Brief checking state, no operational flash | Sales closed vs empty valid catalogue | Provider gateway pending/failed/verified; no retry charge without authority |
| Notification/account | Scope changes clear previous state | Empty/page stale/offline distinguish | Focus/announcement, logout/reauth, retry restrictions |

The table is a target gate matrix. Verify every applicable cell against real controls. On 401 clear private display before reauth. On 403 offer eligible alternatives without leaking data. On 409 preserve inputs and re-read. On 413 explain the image limit. On 429 retain form state and show server cooldown. On offline disable unsupported commits with a reason. A deleted service returns to alternatives. Expired offers retain a dated status with a new-request option when allowed. Route error boundaries must provide retry and a safe exit even if session restoration fails.

## 25. Performance assessment

The export gate passed all 29 routes. All-output gzip totals are 1,769,141 JS and 73,610 CSS bytes. Provider offers uses 187,292 JS bytes, setup and hours 185,819 each, services 185,818, booking 166,788, discovery 164,056. The setup family now fits its previous 187,048 ceiling. Keep web/perf-budgets.json per route. Proposed review trigger: any new eager script, over 5 KiB gzip added to a journey, two concurrent identical GETs under identical scope, or a duplicate write. These are regression triggers, not a budget increase.

Keep existing per-route gzipped JS/CSS gates; do not equate asset bytes to loading time. First collect repeatable cold/warm loaded route traces, then attribute regressions to blocking script, media, fonts, request waterfalls or long interactions. Real field targets are mobile p75 LCP ≤2.5s, INP ≤200ms, CLS ≤0.1 ([Chrome Web Vitals](https://web.dev/articles/vitals)); field metrics unavailable in this audit. Collect five controlled lab runs per key route with trace conditions, disclose mock latency, use WebPageTest/Lighthouse only if configured and approved, and compare field distributions separately. Preserve local fonts; prioritize first real hero image with fixed dimensions and responsive formats, not entire portfolio or hidden widgets.

[Probe data](probes.tsv) includes single-run FCP and API request counts at sampling time. Zero FCP means unavailable. Reused contexts and intercepted files make speed comparisons inappropriate. Additional stress uses 250ms delay per intercepted request, 4× Chromium CPU slowdown, 200% root text and reduced motion. This does not emulate bandwidth, a real keyboard or native zoom. LCP, INP, CLS, TBT, TTFB, memory, scroll frame time, React commit duration and field performance remain unverified.

## 26. Accessibility assessment

Use short immediate press feedback; target 80–120 ms press and 160–240 ms non-blocking transitions, configurable on reduced motion and not normative. No drag-only control and no inaccessible disabled anchor. Focus lands on error summary, dialog opener or documented fallback; a successful receipt has an explicit text status. Use semantic landmark/heading and live region policies instead of indiscriminate ARIA. Secure uploads and status remain server-enforced; avoid exposing identity strings or form values in intake telemetry. Audit against [WCAG 2.2](https://www.w3.org/TR/WCAG22/) including 1.4.10, 2.4.11, 2.5.7, 2.5.8, 3.3.1 and 4.1.3. Automated checks supplement keyboard and AT review, not compliance certification.

Axe 4.14.1 returned zero violations for the configured A/AA tag set on 30 Chromium shell snapshots at 390. Most protected paths were in transient or signed-out states. Short-box counts are triage, not WCAG failures. Prioritize keyboard access and no drag dependency (2.1.1, 2.5.7), accessible names and selection (4.1.2), contrast and focus visibility (1.4.3, 1.4.11, 2.4.7), text resize (1.4.4) and error association. Confirm screen-reader ordering of Persian time ranges, OTP paste and notification updates with TalkBack and VoiceOver. WCAG AA minimum target size is 24 CSS px subject to exceptions. Product primary targets should be 44–48.

## 27. Frontend security and privacy assessment

Keep session credentials server-controlled. Verify deployed cookie flags and CSRF separately. Never persist authorized response caches or replay private writes in a service worker. Validate next against role-safe internal routes, restrict external gateway destinations to approved origins and avoid leaking unsubscribe tokens in logs, referrers and analytics. Display server data as text. Validate media type and size client-side for convenience, require decoded-image verification, authorization, metadata removal and lifetime control on the server. Revoke preview URLs on removal, replacement and unmount. Confirm production CSP and external link policy independently from deploy snippets. Inspect built public environment values against an allowlist before release.

Yarn audit reported GHSA-rfgr-cjwv-66j6 for semver 7.8.5 through node-gyp and a tw-animate-css 1.4.0 deprecation. These require separate dependency dispositions. No production exploitability claim. No credentials, real payments, private customer data or live SMS were used.

## 28. Code quality assessment

Keep TS strictness and generated contract verification. Distinguish generated types from runtime assurance. Review casts at session/response, storage and query boundaries before cosmetic formatting. Refactor one transition or selector per review. Prefer named predicates for entitlement and readonly discriminated results for command status. Require an explanation for new any casts in first-party logic. The graph did not prove unused dependencies or absence of all cycles. Add import checks only for demonstrated boundary violations and keep old snapshots for refactor parity.

## 29. Testing assessment

Yarn unit, typecheck, production build and both contract/export checks passed. There is no package-level lint command. The ordinary e2e config starts a server, so the runs used the provider-experience static export configuration. Legacy finance tests are useful compatibility checks, not permission to retain those paths for new users. Add tests asserting the absence of forbidden requests even when UI looks correct. Keep one integration suite across real isolated APIs distinct from static fixtures.

## 30. Research and measurement strategy

- Moderated: 5–8 Persian-speaking participants per contrasting role for directional friction, not conversion estimation. Run mobile salon booking, studio inquiry and daily provider scheduling; observe backtracking, time, recoverability, next-action comprehension and post-task confidence. Include assistive-tech participants and a low-end Android device. Seek consent; never record genuine references or OTP.
- Funnel: started to confirmed/durable request, unique attempt denominator with separate salon/studio and online/offline cohorts; booking completion excludes sent/expired. Onboarding activation requires verified server term. Time to complete uses client start to accepted receipt; separately count recoverable error, unknown result and concurrent conflict. No unverified user metrics or targets expressed as existing baselines.
- Telemetry: route group, outcome enum, coarse duration bucket, capability class, release revision. No raw tenant ID, name, phone, typed search, prompt answers, images, OTP or free text. Allow opting out where applicable, short retention and redaction test. Establish baselines over representative cohorts before setting change targets.

| Metric | Events and calculation | Guardrail |
|---|---|---|
| Booking completion and abandonment | confirmed / starts per anonymous attempt within a declared window. Separate expired, cancelled and still open. | Duplicate receipts and finance calls must stay zero. |
| Brief success | durable request receipts / valid submit attempts | Separate image rejection, unknown and corrected success. |
| Provider activation | verified access / registration starts and median elapsed interval | Split unavailable sales from payment failure. |
| Validation and interaction | steps with error / attempted steps, backtracks per successful session, task difficulty after completion | No field values or hidden session recording. |
| Reliability and satisfaction | failed views / started views, p75 Vitals and optional post-task confidence by role | Show cohort sizes, response bias and missing events. |

Baseline unavailable. Use consented, short-lived attempt correlation, suppress sparse segments and predeclare observation window, meaningful change and rollback guardrails. Ask users to explain the receipt in their own words. Repeat after one change. Do not infer conversion from fixture passes.

## 31. Consolidated findings register

47 stable finding/task pairs. P0 0, P1 30, P2 14, P3 2, P4 1. These include preventive and research items. This count cannot clear the separate financial release hold. §40 contains the source, risk, target and acceptance evidence for each row. Related rows share dependencies and affected screens.

|Task|Finding|Priority|Size|Needs|
|---|---|---|---|---|
|FE-P00-001|TEST-001|P1|M|Start|
|FE-P01-001|STATE-001|P1|S|FE-P00-001|
|FE-P01-002|SEC-001|P1|M|FE-P00-001|
|FE-P01-003|DATA-001|P1|M|FE-P01-002|
|FE-P01-004|A11Y-001|P1|S|FE-P00-001|
|FE-P02-001|STATE-101|P1|L|FE-P01-001|
|FE-P02-002|DATA-002|P2|M|FE-P00-001|
|FE-P02-003|ARCH-001|P2|M|FE-P02-001|
|FE-P02-004|STATE-102|P1|M|FE-P01-003, FE-P02-001|
|FE-P02-005|CODE-001|P2|S|FE-P00-001|
|FE-P02-006|ARCH-002|P2|S|FE-P02-003|
|FE-P03-001|DS-001|P1|M|FE-P00-001|
|FE-P03-002|UI-001|P1|M|FE-P03-001, FE-P04-001|
|FE-P03-003|UI-003|P2|S|FE-P03-001, FE-P07-001|
|FE-P04-001|UX-201|P1|L|FE-P02-003|
|FE-P04-002|MOB-001|P1|M|FE-P03-001, FE-P04-001|
|FE-P04-003|MOB-002|P1|M|FE-P01-001, FE-P01-002, FE-P04-001|
|FE-P05-001|DATA-101|P1|M|FE-P02-002|
|FE-P05-002|UX-104|P1|M|FE-P05-001, FE-P10-001|
|FE-P05-003|UX-101|P1|M|FE-P04-001, FE-P06-001|
|FE-P05-004|UX-206|P2|M|FE-P04-003|
|FE-P06-001|UX-102|P1|L|FE-P02-001, FE-P08-002|
|FE-P06-002|UX-103|P1|M|FE-P02-001|
|FE-P06-003|SEC-003|P1|M|FE-P06-002, FE-P01-002|
|FE-P07-001|UX-202|P1|M|FE-P04-001, FE-P06-001|
|FE-P07-002|A11Y-201|P1|M|FE-P07-001, FE-P04-002|
|FE-P07-003|UX-204|P1|L|FE-P08-002|
|FE-P07-004|DATA-004|P2|M|FE-P02-004|
|FE-P07-005|UX-207|P2|M|FE-P07-003|
|FE-P08-001|UX-203|P1|M|FE-P01-002, FE-P04-001|
|FE-P08-002|UX-205|P1|L|FE-P08-001, FE-P01-003|
|FE-P08-003|TEST-201|P1|M|FE-P01-001, FE-P01-002|
|FE-P09-001|PERF-001|P1|S|FE-P00-001|
|FE-P09-002|PERF-002|P2|M|FE-P09-001|
|FE-P09-003|DATA-003|P2|M|FE-P05-001|
|FE-P09-004|SEC-002|P1|M|FE-P08-002, FE-P09-003|
|FE-P09-005|OBS-002|P2|M|FE-P02-002, FE-P09-004|
|FE-P09-006|OBS-003|P2|M|FE-P09-005, FE-P10-003|
|FE-P10-001|RTL-002|P1|S|FE-P04-001|
|FE-P10-002|RTL-001|P2|M|FE-P10-001|
|FE-P10-003|A11Y-005|P1|M|FE-P01-004, FE-P04-002|
|FE-P10-004|SEC-004|P2|M|FE-P09-004|
|FE-P10-005|RTL-003|P1|S|FE-P10-001|
|FE-P11-001|UI-002|P3|M|FE-P03-001, FE-P05-002, FE-P09-002|
|FE-P11-002|JOY-001|P3|M|FE-P06-001, FE-P06-002, FE-P10-003|
|FE-P12-001|TEST-002|P1|L|FE-P06-003, FE-P07-003, FE-P09-004, FE-P10-003|
|FE-P12-002|OBS-001|P4|M|FE-P11-002, FE-P12-001|

## 32. Frontend maturity scorecard

Overall expert assessment: **5/10** across rated dimensions, rounded; not a measured product metric. Scores are expert judgments (0 nonfunctional, 3 fragile, 5 usable but inconsistent, 7 cohesive and resilient, 9 externally validated; no fractional precision). Target 8 is not a promise. Pairs below share a target but remain individually named.

| Dimension | Current → target | Confidence and evidence |
|---|---|---|
| Mobile; navigation | 5→8; 4→8 | Medium; geometry sampling and split Studio shell. |
| Visual; product identity | 5→8; 6→8 | Medium; warm assets and typography, two competing surface styles. |
| UX; emotional quality | 5→8; unverified→8 | UX medium from flows, emotional impact requires research. |
| Booking; provider | 5→8; 5→8 | Medium; static fixtures, conditional routes, legacy links. |
| Onboarding; design system | 5→8; 4→8 | Medium; explicit drafts plus edit shortcut, conflicting tokens. |
| State; architecture | 5→8; 6→8 | Medium-high source, scoped authority but complex flows. |
| Code; maintainability | 6→8; 5→8 | Medium; strict TS yet concentrated responsibilities and duplicated semantics. |
| Performance; accessibility | unverified→8; unverified→8 | Asset bytes and source controls are not lab/field performance or AT coverage. |
| Persian RTL; reliability; testing | 6→8; 5→8; 7→8 | Medium; RTL layout, cross-engine synthetic coverage but physical-device gaps. |

## 33. Proposed target product experience

Suggested profile on a 390px viewport: compact header with share/back → editorial lead image and name/location → portfolio or service group by type → reviews and practical details → contextual bottom action above safe area. Date selection shows the chosen day/slot and duration near the continuing action. Provider mobile header is navigational; Today opens a time-ordered agenda with clarity about conflicts. Desktop uses the same content hierarchy at wider measures, with adjacent preview/calendar panes only if they reduce repeated context switching.

Customer destinations in RTL reading order: discover, appointments including requests, saved businesses when supported, account. Preserve valid offer links under account. Owner destinations: Today, Calendar, Services or Requests by type, Profile. Show the optional salon queue from Today. Keep notifications and operating settings in consistent header positions. On desktop keep route identity and selected date while widening to an agenda/detail split. Test the order with owners before changing muscle memory.

## 34. Proposed target frontend architecture

Target modules: components/{public,booking,provider}/ remain migration anchors; extract pure feature reducers and dedicated contract adapters alongside each feature before considering a directory rewrite. Keep shell UI primitives under components/ui/. Introduce an abstraction only after two concrete users and a passing old/new parity gate. Never treat frontend navigation as authorization. Backend dependencies are authoritative eligibility/schema, stable command/receipt readback, appointment confirmation/slots, studio file access, and legacy accounting retirement; request contract fixes separately.

| Proposed decision | Reason and trade-off | Gate before adoption |
|---|---|---|
| ADR-F1 Keep export and Go origin | Avoid adding a server for client workflow problems. Public metadata remains limited by host support. | Canonical handle and fallback verified with host team. |
| ADR-F2 Extract components/booking/transitions.ts and route-query.ts | Pure transitions and query validation simplify recovery. Avoid mirroring an entire server model. | Existing receipts and query tests pass unchanged. |
| ADR-F3 Share lib/setup/draft.ts envelope and explicit command attempt types | Common expiry and identity rules with domain-specific allowed fields. | Two realms, two revisions, storage denial and uncertain replay pass. |
| ADR-F4 Keep UI primitives under components/ui and role decisions in feature shells | Avoid a global provider that invalidates unrelated views. | No feature import from shared primitives, measured bundle parity. |

```mermaid
flowchart TD
  Page["Static route"] --> Gate["Realm and entitlement gate"]
  Gate --> View["Feature screen"]
  View --> UI["Semantic primitives"]
  View --> Decision["Pure transitions and selectors"]
  Decision --> Effect["Feature commands and queries"]
  Effect --> API["Shared client and Go"]
  API --> Decision
  Decision --> Draft["Allowed draft adapter"]
```

## 35. Proposed design system

Proposed design tokens: usage names --surface-base, --surface-elevated, --text-strong, --text-muted, --action-primary, --status-error, --focus-ring; one source, semantic per theme, no competing duplicate constants. Proposed spacing rhythm 4/8/12/16/24/32, insert optical exceptions intentionally; 16–18px reading text with Persian-friendly line height; trim display weights before adding another font. Use unmistakable disabled, pending, selected, focused, error and success variants. Component sequence: button and input → status feedback → dialog/sheet → header/nav → cards/lists, not a simultaneous replacement. [Apple tab-bar guidance](https://developer.apple.com/design/human-interface-guidelines/tab-bars) supports stable tab destinations; do not copy iOS chrome. [W3C inline bidi guidance](https://www.w3.org/International/articles/inline-bidi-markup/) grounds isolation. References consulted Dec 19 Tehran.

| Component | Anatomy and rules | Edge acceptance |
|---|---|---|
| Action | verb, optional directional icon, reserved spinner. 48px primary, 44px secondary. Links navigate and buttons mutate. | Press and keyboard use identical guard. Pending keeps width and accessible name. Warning names the consequence. |
| Field | persistent label, input, hint/error and optional counter. 16px input, 1.7 line height for Persian body. | Error tied by describedby. First invalid field exposed. Focus change never saves. |
| Row and badge | name, aligned fact, optional text status and explicit action. Use hairline or space, one level of enclosure. | Long names wrap. No truncation of time, duration or state. |
| Tabs and navigation | icon with label, current indication and visible focus. Use actual route links for destinations. | Distinct selected/pressed states. Arrow keys for true tablists. No implied actions on passive counters. |
| Dialog or sheet | title, bounded body, explicit close and footer. One scroll owner with safe inset. | Trap and restore focus, dirty dismissal guard and no swipe requirement. |
| Calendar | labelled day, navigable date controls, selected slot, persistent duration summary | Keyboard/list equivalent, disabled reason and nearest recovery. |
| Feedback | dimensioned skeleton, contextual error or success, quiet live region and optional retry | No focus theft, no reliance on toast history, no stale success. |

Use one focus ring with visible offset, flat surfaces by default, elevation only at an overlap. Keep light/dark semantics parity. Check rest, hover on fine pointers, focus-visible, active, selected, disabled, busy, success, warning and error where applicable. Keep meaningful image crops stable and the original accessible in a viewer. Validate at 320 before introducing tablet splits.

## 36. Proposed state-management architecture

| Domain | Current → target owner | Persistence and sync |
|---|---|---|
| Authentication/session | Realm store → same owner; actor epoch + trusted server proof | HttpOnly tokens remain server-managed, visibility/BFCache refresh and auth loss clear views. |
| Server reads | Layered client/cache → one documented key and freshness contract | Key by realm, actor, business and canonical query; cancel stale, targeted invalidation, no private disk. |
| URL state | Query parameters interpreted across screens → explicit typed codec | Share only non-sensitive selectors; restore filtered list/back while stripping private input. |
| Form state | Screen-local plus stored copies → reducer per feature | Local until explicit step submit, no focus/blur/reload network mutations. |
| Safe draft | Raw sessionStorage → schema-versioned bounded persisted allowlist | Realm/actor/workspace/revision; short expiry, failure fallback, explicit discard, logout/quota/conflict tests. Decide together whether same-tab recovery or reopen after full close is wanted. |
| Private tattoo form | Ephemeral state → keep ephemeral | No images, answers, tokens, OTP or contact data in analytics or browser persistence. |
| Commands | Inconsistent per-editor keys → stable immutable attempt snapshot | Retry same intent with same key/body/version; confirm readback after ambiguous response; a conflict preserves draft. |
| Workflow | Numeric steps and conditions → discriminated reducers | Booking/consultation statuses represent server outcome, not assumed client success; support Back, fresh quote and reauth. |
| UI/derived | Local controls, shell contexts → keep local or derive | Never persist incidental menu, focus, errors or duplicated server data. |
| Public offline | Allowlisted snapshot versus live → typed, time-stamped snapshot | No personal query or availability claim, dismiss stale data. |
| Notifications | Realm-scoped stream/inbox → preserve and test | Deduped updates; account switch/reconnect isolation and focus-safe announcement. |

Optimism is limited to reversible local feedback, e.g. a favorite with a prior snapshot, owner epoch and rollback on rejection. Appointment confirmation, publication, read receipts and access wait for server proof. Scope command identity by method, path, body, actor and base version. Never persist raw request bodies for replay.

```mermaid
stateDiagram-v2
  [*] --> Editing
  Editing --> Submitting: explicit valid submit
  Submitting --> Verified: accepted receipt
  Submitting --> Reconciling: outcome unknown
  Reconciling --> Verified: matching readback
  Reconciling --> Submitting: safe identical retry
  Submitting --> Editing: correction required
  Verified --> AwaitingArtist: request
  Verified --> Confirmed: booked
  AwaitingArtist --> Offer: proposal
  Offer --> Confirmed: server confirms acceptance
  Offer --> Editing: expired or declined
```

## 37. Screen-by-screen improvement specifications

Use §8 as the route specification and §24 as its failure contract. Preserve secondary exits back to the originating list, caller or account. Stable URL navigation owns history. A sheet closes without changing the route unless it has its own deep link.

| Conditional surface | Entry → primary result | Mobile, focus and failure contract |
|---|---|---|
| OTP challenge | protected intent → resume same allowed task | LTR phone and code, paste, timer, edit number. Retain safe selections after expiry. |
| Gallery and favorite | profile image → preview, save or return | Escape/close and previous/next buttons. Return focus to the same tile even after failed image. |
| Service editor and portfolio | list → duration plus optional amount → explicit commit | Scroll focused field above keyboard, preserve order, guard dirty close and explain unavailable hours. |
| Day and time popovers | date trigger → available slot | Announce date, availability and selection. Offer next day on empty. Restore trigger on exit. |
| Studio image and answers | brief → preview, replace, send | Label private access before picker. Retain compatible answers when question version changes. No draft on disk. |
| Request and proposal | inbox → accept latest valid proposal or decline | Show expiry, artist, time, duration and next actor. Refresh on conflict before any acceptance. |
| Appointment detail | agenda → start, finish, reschedule or cancel if authorized | Confirm cancellation with date and consequence. Keep original appointment until change acknowledged. |
| Subscription return | callback → checked entitlement | Pending and failed states distinct. Allow harmless recheck. Never auto-pay on reload. |
| Contact and review dialogs | clients/profile → import or reply | Identity, count and visibility before submission. Preserve correct scope after denied access. |
| Offline, 404, app error and provider loading | interrupted entry → retry or safe exit | One heading, focusable main, bounded loading and no sensitive cached markup. |

For narrow phones put one primary action after the summary or above the safe area. On tablets keep the task column centered. Above 1024 use a second pane only for simultaneous comparison. Keep the same reading order and avoid dual copies of forms mounted across breakpoints.

## 38. Prioritization methodology

Order first by irreversible harm, then frequency and affected roles, confidence and prerequisite value. P0 means a confirmed critical barrier, P1 core trust or release risk, P2 secondary friction or debt, P3 refinement, P4 strategic validation. Effort S is one bounded seam, M a feature and its tests, L a cross-surface contract. Financial authorization or cross-account evidence escalates immediately. P1 checklist Edit precedes a P3 visual change because it commits edits without the intended confirmation.

## 39. Comprehensive phased implementation roadmap

| Phase | Deliverable and exit test |
|---|---|
| 00 Baseline | Pin fixtures and engine versions, replay current controls and add dirty Edit test. |
| 01 Correctness | Zero writes on navigation, bounded draft and unambiguous Studio replay. |
| 02 Architecture | Transition tests, request ownership and advisory disposition. No speculative state library. |
| 03 Design | Token mapping and primitives verified across themes and state variants. |
| 04 Mobile shell | One destination per role intent. Keyboard, scroll, Back and safe-area checks. |
| 05 Customer | Filter scope, profile, history and review identity tested. |
| 06 Booking | No customer checkout, conflict recovery and private consultation verified. |
| 07 Provider | Actionable Today, calendar alternative, guarded communications and retirement tests. |
| 08 Activation | Interrupted setup resumes, access changes only after verified provider term. |
| 09 Resilience | Route ceilings, reconnect, offline and actor changes under stress. |
| 10 Inclusion | Persian copy, bidi, focus, zoom and AT manual evidence. |
| 11 Craft | Receipt comprehension, photography and motion validated by role. |
| 12 Release | Independent cross-role evidence, rollback drill, privacy-reviewed metrics. |

Numbers group work. Follow dependencies rather than finishing every item in numerical order.

## 40. Detailed task specifications

**Shared execution contract for every card.** Status proposed. Phase is encoded in the ID. Use §8 for audience, routes and task consequence, §24 for non-happy states, §35–37 for responsive, accessibility, localization and state requirements. Each card's problem is the mechanism or hypothesis to check. Attach evidence before changing it. Start with a failing scenario or capture a passing invariant for preventive work. Make the smallest source change in the named feature, add the specified assertion, repeat on 320/390/430 and 1440 with Persian text and keyboard, then run §43. For non-UI changes compare affected exports. Owners review user impact through task success and technical impact through commands, cache scope and bundle deltas. Revert that slice independently if its control fails. Never restore prohibited money initiation. Missing API authority blocks enabling a dependent action. Unrelated cards in a dependency wave can proceed together.

### FE-P00-001 · Pin complete baseline and independently certify runtime evidence

- **TEST-001; P1; M; proposed. Evidence:** Test + source.
- **Source:** web/e2e/helpers/premium-fixture.ts; web/playwright.provider-experience.config.ts.
- **Problem:** Current fixtures isolate export but often represent legacy-only or happy paths. Network boundary tests are not role acceptance.
- **Target/implementation:** Add an explicit export-only CI/local runner, synthetic fixture catalogue with role/state labels, lab device matrix and source ledger; no app server or external requests. Include reproducible browser engine hashes.
- **Acceptance:** Separate build, export contract, page-shell smoke, mocked journey, isolated API/DB and staged real-device outcomes. All 29 shells plus boundary aliases; rerun exact commands from clean checkout.
- **Dependency:** None.

### FE-P01-001 · Make checklist Edit navigational only

- **STATE-001; P1; S; proposed. Evidence:** Current runtime reproduced at 390px for both checklist Edit actions; the normal explicit-step regression passes separately.
- **Source:** web/components/provider/setup.tsx:100–116,159,166; web/e2e/profile-submit.spec.ts.
- **Problem:** On publish, Edit invokes save; a dirty stage can traverse the command path even though Back already uses a pure step update.
- **Target/implementation:** Route both checklist actions through step transition with dirty state retained. Real Save/Continue/Publish still use captured revision/body; local draft indicator distinguishes pending from same-tab persistence.
- **Acceptance:** Dirty publish → Edit Details and Edit Services, Tab, blur, focus and reload cause zero writes. Valid explicit finish makes exactly one endpoint-specific write at 320/390/1440.
- **Dependency:** FE-P00-001.

### FE-P01-002 · Scope and expire safe drafts

- **SEC-001; P1; M; proposed. Evidence:** Source; privacy risk, not observed leakage.
- **Source:** web/lib/setup/draft.ts; web/components/provider/studio.tsx:15–18; web/components/auth/account-panel.tsx; web/components/auth/session-core.ts.
- **Problem:** Raw sessionStorage JSON has no TTL or runtime schema; Studio now scopes actor, workspace and revision and session-core sweeps on reset; quota failures must not erase the in-memory draft.
- **Target/implementation:** Introduce one versioned envelope for approved fields only; namespace actor, realm, workspace, version; validation, upper size, TTL, purge on logout/identity change, opt-in on sensitive journeys. Keep private media/answers out.
- **Acceptance:** Two owners, tab reload, logout, stale revision, blocked storage and discard: no cross-user draft, no silent save, no private blob/OTP in Storage or logs.
- **Dependency:** FE-P00-001.

### FE-P01-003 · Make studio publish recover after outcome unknown

- **DATA-001; P1; M; proposed. Evidence:** Source.
- **Source:** web/components/provider/studio.tsx:23–30; web/components/provider/setup.tsx:98–121; command helper.
- **Problem:** Studio creates a new key on each click and maps version conflict and transport ambiguity to a generic error.
- **Target/implementation:** Use frozen command/body/version and authoritative readback. A changed intent gets a new key only after reconciliation; preserve old public revision and editable diff on 412.
- **Acceptance:** Lost committed response then retry: one publication. Simulate 412 and invalid payload separately; input retained, local retry does not double-publish.
- **Dependency:** FE-P01-002.

### FE-P01-004 · Verify polymorphic button and dialog semantics

- **A11Y-001; P1; S; proposed. Evidence:** Source risk; verify actual consumers.
- **Source:** web/components/ui/button.tsx:16–18; web/components/ui/dialog.tsx.
- **Problem:** Slot may forward native disabled to anchors, which is not the same semantics; dialog has existing focus/drag support worth preserving.
- **Target/implementation:** Use native mutation buttons, navigational links stay links; expose aria-busy, interruptible animation, focus return and one dismiss policy for Escape, outside and swipe.
- **Acceptance:** Enter/Space/pointer repeated while disabled cannot submit; removed opener restores focus to valid fallback; reduced motion and keyboard keep next control visible.
- **Dependency:** FE-P00-001.

### FE-P02-001 · Model booking transitions explicitly

- **STATE-101; P1; L; proposed. Evidence:** Source.
- **Source:** web/components/booking/journey.tsx:52–193; quote-details.tsx; booking-receipt.tsx; web/lib/api/contract.ts.
- **Problem:** Numbered steps, sessionStorage, quote/auth/price and URL query values have competing lifecycles.
- **Target/implementation:** Extract pure discriminated workflow and URL decoder with server-confirmed receipt; keep cancellation, attempt-key reuse and existing realm fencing. Migrate one route variant at a time.
- **Acceptance:** Unit exhaustive reducer transitions; test back/forward, reload, stale quote, OTP return, actor switch and ambiguous response in both roles. No invented receipts.
- **Dependency:** FE-P01-001.

### FE-P02-002 · Normalize read ownership and measure invalidation

- **DATA-002; P2; M; proposed. Evidence:** Source; request overhead unmeasured.
- **Source:** web/components/auth/session-core.ts:73–112; web/lib/api/client.ts:57–69; web/lib/api/read-cache.ts:17–29.
- **Problem:** Both transport and realm wrapper coalesce and retry; broad invalidation and full URL keys can cause redundant work but trace is needed.
- **Target/implementation:** Instrument mock request counts first; define canonical keys and fresh/bypass behavior, then constrain invalidation to observed families without crossing scope.
- **Acceptance:** Trace focus, rapid back/forward, two concurrent reads around mutation and request cancellation. Keep stale-write and actor-change behavior correct; no unjustified cache library.
- **Dependency:** FE-P00-001.

### FE-P02-003 · Extract domain transition and selector seams before reorganizing

- **ARCH-001; P2; M; proposed. Evidence:** Source.
- **Source:** web/components/booking/journey.tsx; web/components/booking/custom-request.tsx; web/components/provider/home.tsx; web/components/public/business.tsx.
- **Problem:** Large client components mix status, requests, presentation and navigation; size alone is not the defect.
- **Target/implementation:** Separate pure contracts/transition/selector, state adapter and rendering per feature. First keep imports/path layout stable. Add dependency-edge checks only for meaningful UI → domain boundary.
- **Acceptance:** Graph/browser parity, no new cycles from changed edges, no initial bundle growth beyond documented budgets, no changed API contract for a pure refactor.
- **Dependency:** FE-P02-001.

### FE-P02-004 · Fence uncertain commands by immutable intent

- **STATE-102; P1; M; proposed. Evidence:** Source-confirmed hook behavior; user-visible misrouting remains a hypothesis.
- **Source:** web/components/provider/use-command.ts (run, pending, clear), use-leave-guard.ts; enumerate consumers before editing. Related DATA-001 and STATE-101.
- **Problem:** After an uncertain attempt the hook selects pending.current regardless of the new path/options passed to run. This correctly preserves a retry key but can replay the previous operation under a different apparent action if any caller permits a changed intent. A shallow options spread does not establish immutable nested payload ownership.
- **Target/implementation:** Keep the existing lock and idempotency; make retry an explicit operation, freeze a canonical request snapshot, require matching intent identity, block incompatible new mutations until server readback or a documented safe resolution. Display pending operation and its scope. Clear only when resolved. Review every caller and version/conflict mapping; backend readback is an external dependency if unavailable.
- **Acceptance:** Simulate A committed with lost response then attempt B: no request for B and no silently replayed A under B's label. Explicit Retry repeats A's original path/body/version/key exactly, even after form mutation. After verified A resolution, B gets a fresh key. Repeat duplicate clicks, 412, abort, sign-out and actor switch at 320/390/1440. Test pure command state and every affected calendar/editor path with synthetic fixtures.
- **Dependency:** FE-P01-003, FE-P02-001. Rollback: preserve original attempt semantics; never replay an unresolved command merely to migrate.

### FE-P02-005 · Separate build advisories from runtime changes


- **CODE-001; P2; S; proposed. Evidence:** Source and risk assessment.
- **Source:** web/package.json, yarn.lock, globals.css, immutable Yarn audit
- **Problem:** semver 7.8.5 was flagged through node-gyp. The tw-animate-css 1.4.0 record is deprecation. Treating both as runtime defects misdirects upgrades.
- **Target/implementation:** Trace build-only and browser reach with yarn why and bundle manifests. In a separate reviewed PR select compatible patched transitive resolution and separately evaluate maintained animation CSS. Keep lock immutable in CI.
- **Acceptance:** Attach advisory disposition to both records, run build and verify, diff generated motion at reduced and full settings. Revert lock and manifest together on regression.
- **Dependency:** FE-P00-001.

### FE-P02-006 · Verify unused imports before pruning


- **ARCH-002; P2; S; proposed. Evidence:** Source and risk assessment.
- **Source:** web/components/calendar/public-calendar.tsx, marketing/subdomain-benefit.tsx, money/reauthenticate.tsx, ui/dialog.css
- **Problem:** No incoming TS graph edge. CSS imports, lazy selection and other build roots make deletion on this signal risky.
- **Target/implementation:** Trace CSS imports, barrel exports, fixtures and entry manifests. Document retained ownership. Remove one proven orphan per commit only after parity.
- **Acceptance:** Diff output routes, selectors and all affected dialogs, challenge and calendar flows. No removed reachable asset. Restore individual file on discrepancy.
- **Dependency:** FE-P02-003.

### FE-P03-001 · Resolve competing semantic CSS tokens

- **DS-001; P1; M; proposed. Evidence:** Source.
- **Source:** web/app/globals.css:83; web/app/experience.css:57–68; web/components/provider/studio.css; enrollment.css.
- **Problem:** Duplicate nav height and motion properties resolve by cascade; standalone screens use hard-coded colors.
- **Target/implementation:** Make one semantic layer, preserve existing brand and contrast in each theme; migrate studio/enrollment first without changing workflow.
- **Acceptance:** Computed values deterministic across import sequence; snapshot states and light/dark; test contrast in rendered controls, not only raw palette.
- **Dependency:** FE-P00-001.

### FE-P03-002 · Bring Studio editor into shared landmarks and primitives

- **UI-001; P1; M; proposed. Evidence:** Source.
- **Source:** web/components/provider/studio.tsx:33–56; studio.css; web/components/provider/shell.tsx.
- **Problem:** Studio combines long form, questions, hours and profile while bypassing shell chrome.
- **Target/implementation:** Use common shell slots, progressive sections and one primary action; keep private question context, focus, step validity and no blur writes.
- **Acceptance:** 320 and enlarged text; visible next action, correct publish blockers and retained field focus; old published form survives unsuccessful save.
- **Dependency:** FE-P03-001, FE-P04-001.

### FE-P03-003 · Replace non-actionable dashboard card clutter

- **UI-003; P2; S; proposed. Evidence:** Source + hypothesis.
- **Source:** web/components/provider/home.tsx; reports surfaces and .css.
- **Problem:** Operational users must find today’s work, not parse unrelated cards or unexplained numbers.
- **Target/implementation:** Lead with next actionable appointment/request and one concise agenda summary; group metrics on report route, preserve usability of quick actions.
- **Acceptance:** On 390 px day state, identify next action without opening reports or horizontal scrolling. Large numbers and no-data safe, no dark-theme regressions.
- **Dependency:** FE-P03-001, FE-P07-001.

### FE-P04-001 · Use one role-aware navigation model and canonical Studio routes

- **UX-201; P1; L; proposed. Evidence:** Source.
- **Source:** web/components/provider/shell.tsx:75–101; workspace-menu.tsx; web/lib/provider/navigation.ts.
- **Problem:** Studio replaces Today, Setup, Services and Profile; legacy tab/menu strings remain independent.
- **Target/implementation:** Separate Today, profile and canonical questions route; share destination model across tabs, shortcuts, settings and active trail. Preserve role-eligible old URLs via a transparent redirect or recovery link.
- **Acceptance:** Salon Services reachable; studio no salon or denied commerce tabs; keyboard and back on direct/tenant URLs; no unauthorized view briefly visible.
- **Dependency:** FE-P02-003.

### FE-P04-002 · Unify viewport and safe-area behavior

- **MOB-001; P1; M; proposed. Evidence:** Source plus synthetic browser geometry; keyboard unverified.
- **Source:** web/app/experience.css:203–212; web/app/layout.tsx; web/components/ui/viewport.tsx.
- **Problem:** 640 versus 760 breakpoints and a 100px heuristic coordinate sticky regions imperfectly; rotation and no-VisualViewport need real test.
- **Target/implementation:** Define a single mobile shell breakpoint contract, orientation handling and CSS fallback; keep focused controls and primary buttons clear of keyboard, safe areas and chrome.
- **Acceptance:** Test 640/641/760/761, 320/390/1440, physical iOS/Android keyboard, resize, rotation, zoom and sheet scroll; WCAG 2.4.11 validated.
- **Dependency:** FE-P03-001, FE-P04-001.

### FE-P04-003 · Make navigation and scroll restoration interruption-safe

- **MOB-002; P1; M; proposed. Evidence:** Source-confirmed mechanisms, cross-browser failure not reproduced.
- **Source:** web/components/provider/use-leave-guard.ts, use-scroll-position.ts; provider shell and all hook callers. Related UX-201 and STATE-001.
- **Problem:** Link capture and beforeunload plus optional Navigation API traverse are not proof that router.push/replace, history gestures, BFCache and unsupported Navigation API environments protect all drafts. Scroll restoration falls back to pathname alone (not view key) and waits for target height until user interaction; a filtered/shortened view can leave restoration pending.
- **Target/implementation:** Inventory transition entrypoints and guard only genuinely unsafe exits; distinguish safe persisted drafts from ephemeral private edits and ambiguous commands. Define explicit discard/keep/continue; do not trap users. Bind ephemeral scroll to canonical view key/history entry and actor lifecycle where applicable. Clamp once content settles; cancel restoration on interaction or changed view. Keep safe numeric history only and bound memory.
- **Acceptance:** Draft survives or receives clear discard confirmation on tabs, programmatic navigation, back/forward, iOS history gesture and reload where supported; no extra prompt for clean/safely stored draft. Tests: stale long-list offset then shorter result, same-path different filter, delayed render, pointer interrupt, logout and failed storage. No cross-view jump or focus obscuration, no unintended API writes. Keyboard and mobile real-device checks remain required.
- **Dependency:** FE-P01-001, FE-P01-002, FE-P04-001. Rollback: preserve prior safe storage and navigation paths.

### FE-P05-001 · Bind discovery results and pagination to the filter that produced them

- **DATA-101; P1; M; proposed. Evidence:** Source.
- **Source:** web/components/public/discover.tsx:41–58,127.
- **Problem:** Applied filter/cursor can update before response while old items remain visible after error.
- **Target/implementation:** Track requested, committed and displayed filter/result independently; apply responses by epoch; label stale results or show contextual failure without relabeling.
- **Acceptance:** A results → B offline → retry/Back and late A response; no stale results presented as B, append only matching page, maintain focus and return scroll.
- **Dependency:** FE-P02-002.

### FE-P05-002 · Give public profiles one type-driven next action

- **UX-104; P1; M; proposed. Evidence:** Source + design hypothesis.
- **Source:** web/components/public/business.tsx:72–73,199,260,327; app/business/page.tsx.
- **Problem:** Studio form and salon custom CTA exist, but catalogue presence and sticky branch can compete with type-specific actions.
- **Target/implementation:** Use shared eligibility projection; lead with portfolio for studios, service duration for salon; explain incomplete/offline and show neutral unknown type load. Keep gallery navigation and verified location.
- **Acceptance:** Salon direct/custom on/off, studio published/unpublished and unknown/offline, both URI forms; confirm copy, keyboard gallery, no wrong-type flash.
- **Dependency:** FE-P05-001, FE-P10-001.

### FE-P05-003 · Create a coherent appointments and requests hub

- **UX-101; P1; M; proposed. Evidence:** Source.
- **Source:** web/components/customer-nav.tsx:7–11; customer-menu.tsx:10–14; booking request routes; wallet legacy route.
- **Problem:** Appointments nav points to wallet and negotiated requests are buried in a different menu.
- **Target/implementation:** Expose upcoming, pending/needs-action, past and history in one destination with verified state vocabulary. Keep legacy deep links and eligible historic receipts separate.
- **Acceptance:** Customer can reach active appointment and pending studio offer within two obvious navigation actions at 390. Browser Back preserves list position, old links do not initiate finance.
- **Dependency:** FE-P04-001, FE-P06-001.

### FE-P05-004 · Keep review replies bound to the right thread


- **UX-206; P2; M; proposed. Evidence:** Source and risk assessment.
- **Source:** web/components/reviews/review-thread.tsx:30–75, business-comments.tsx, booking/appointment-rating.tsx
- **Problem:** Draft and locked refs cross modal close, customer identity and optional provider API. A lost or misattributed reply would undermine trust.
- **Target/implementation:** Bind editor to role and thread ID. Keep text in memory. Name the reply recipient, guard close when dirty, restore opener and reconcile accepted replies by ID. Separate commenting from an eligible visit rating.
- **Acceptance:** Open from review deep link, change role, reject reply, go offline mid-send and reopen. No other thread receives text. One confirmed reply announced once.
- **Dependency:** FE-P04-003.

### FE-P06-001 · Keep typed appointment confirmation payment-free

- **UX-102; P1; L; proposed. Evidence:** Source; staging proof required.
- **Source:** web/components/booking/journey.tsx:157–193,286–289; request-details.tsx; booking-receipt.tsx; review-step.tsx.
- **Problem:** Legacy branches and scheduling contract coexist; frontend route alone cannot establish all new paths avoid gateway.
- **Target/implementation:** Keep render branches typed; duration and unknown price explicit; an atomic server-confirmed booking is the only success state. Preserve read-only legacy receipts and recovery until owner policy allows removal.
- **Acceptance:** Recording fakes prove zero new wallet/gateway calls for direct salon and negotiated confirmation, preserve conflict recovery and legacy readback. Backend contract is blocking for end-to-end sign-off.
- **Dependency:** FE-P02-001, FE-P08-002.

### FE-P06-002 · Make mandatory studio image explicit and safely recover upload

- **UX-103; P1; M; proposed. Evidence:** Source.
- **Source:** web/components/booking/custom-request.tsx:276–308,350–408.
- **Problem:** The Studio branch now isolates PNG/JPEG and previews a replacement (lines 381–399). Keep this fix. Required depends on files.length and the native input resets after selection. Prove cancellation, stale questions and invalid-file recovery separately from the salon picker.
- **Target/implementation:** Retain the dedicated required image slot with preview/replace and accessible progress. Keep allowed optional media separate. On stale form restore compatible answers in memory only, verify upload scope.
- **Acceptance:** Audio-only, aborted chooser, oversized/413, stale form, expired upload, lost result and repeat tap; no private data persisted or tracked. Confirm server media validation independently.
- **Dependency:** FE-P02-001.

### FE-P06-003 · Make private reference visibility clear and test its boundaries

- **SEC-003; P1; M; proposed. Evidence:** Source, access policy unverified.
- **Source:** web/components/booking/custom-request.tsx; public/business.tsx; privacy page.
- **Problem:** Attachment choice requires informed assurance; backend enforces access/retention, not copy or client UI.
- **Target/implementation:** Inline notice says intended viewers, verifies actual retention policy before using it, offers replace/cancel and does not show file in public media or toast.
- **Acceptance:** Cross-tenant and stale URL in isolated API tests; client review confirms no names/images in telemetry, browser persistence or cached response.
- **Dependency:** FE-P06-002, FE-P01-002.

### FE-P07-001 · Enable the right manual appointment action and request shortcut

- **UX-202; P1; M; proposed. Evidence:** Source; typed calendar runtime unverified.
- **Source:** web/components/provider/calendar.tsx:211–214,233; home.tsx:206.
- **Problem:** Manual calendar assumes a service catalogue; request shortcut depends on legacy approval service rather than active custom capability.
- **Target/implementation:** Use salon service picker vs studio summary/duration; request shortcut follows server capabilities. No availability change until explicit confirmed action.
- **Acceptance:** No-service tattoo calendar, configured salon custom intake, conflicting time, readback after timeout, preserve calendar date and entry point.
- **Dependency:** FE-P04-001, FE-P06-001.

### FE-P07-002 · Give calendar an equivalent list path and operable touch targets

- **A11Y-201; P1; M; proposed. Evidence:** Source.
- **Source:** web/components/calendar/{schedule.tsx,schedule.css,agenda.tsx}; provider/calendar.tsx.
- **Problem:** Tiny time-grid targets support density but cannot be the only booking or move mechanism.
- **Target/implementation:** Use existing Agenda as equivalent operation; text day/time and selection controls; explicit non-drag move with validation.
- **Acceptance:** 320 at enlarged text and desktop keyboard; 44–48px primary mobile controls, status announced, no drag needed, receipts and conflict states preserved.
- **Dependency:** FE-P07-001, FE-P04-002.

### FE-P07-003 · Retire legacy initiation without dropping valid historical access

- **UX-204; P1; L; proposed. Evidence:** Source; policy-dependent.
- **Source:** web/components/provider/workspace-menu.tsx; provider/home.tsx:236; money/{campaigns,wallet}.tsx; payment route.
- **Problem:** Today still says «پایان خدمت و ثبت دریافت» for in-progress appointments at home.tsx:236 (390px fixture). The link navigates to calendar. Use «مشاهدهٔ نوبت» until completion can occur directly. Provider money is now a static subscription notice and /wallet/ lists bookings. BookingFunds, campaign credit and legacy callback branches still need policy tests. No proof of a live payment bypass.
- **Target/implementation:** Gate links and actions by verified policy, preserve safe history/recovery and map old backlinks; remove misleading collection/credit copy only after contract check.
- **Acceptance:** Old bookmarks, stored receipt and pending refund recovery remain valid as agreed; no outbound forbidden initiation, still allows verified provider subscription.
- **Dependency:** FE-P08-002.

### FE-P07-004 · Make partial contact import reviewable


- **DATA-004; P2; M; proposed. Evidence:** Source and risk assessment.
- **Source:** web/components/provider/contact-import.tsx:43–91, web/lib/contact-import.ts:3–10
- **Problem:** File and device inputs feed batched writes. A later batch failure can make retry scope unclear for owners.
- **Target/implementation:** Preview accepted, duplicate and rejected counts before consent. Expose completed and remaining batches, retain the unresolved batch key in memory, reconcile unknown writes. Never show private row data in logs.
- **Acceptance:** Try denied picker, malformed file, 5 MiB boundary, 10,001 contacts, bilingual digits, duplicate phones, failure on second batch. Only verified remaining records retry. Return focus to client search.
- **Dependency:** FE-P02-004.

### FE-P07-005 · Separate offer audience selection from publication


- **UX-207; P2; M; proposed. Evidence:** Source and risk assessment.
- **Source:** web/components/offers/wizard.tsx:36–49, provider.tsx, customer.tsx
- **Problem:** Segment creation and publication share a guarded wizard while commercial rules are changing. A retained draft could imply a valid offer.
- **Target/implementation:** Check capability before mounting controls. Where permitted show recipient count and valid dates before explicit publish. Revalidate segment version, preserve draft only in current identity and show read-only expiry for ineligible links. No new credit purchase.
- **Acceptance:** Exercise missing segment, revoked scope, duplicate taps, empty audience and expired customer link. No publish from Back or disabled policy. Revert to read-only on failure.
- **Dependency:** FE-P07-003.

### FE-P08-001 · Separate sales closure from retryable offers failures

- **UX-203; P1; M; proposed. Evidence:** Source.
- **Source:** web/components/provider/enrollment.tsx:22–43,142–160.
- **Problem:** Closure, empty catalogue and transport failure can collapse to one screen; empty-link reload loses choice/name.
- **Target/implementation:** Typed loading/error/closed/empty/ready state, local retry preserves fields, no write on GET retry or field edits.
- **Acceptance:** Name/type survives retry and session-safe resume; explicit valid proceed makes one POST; expired unpaid direct route cannot flash private UI.
- **Dependency:** FE-P01-002, FE-P04-001.

### FE-P08-002 · Explain activation, renewal and gateway return from actual state

- **UX-205; P1; L; proposed. Evidence:** Source; owner and staging gates pending.
- **Source:** web/components/subscription/{checkout,status}.tsx; web/components/provider/enrollment.tsx; web/app/payment/page.tsx.
- **Problem:** Existing checkout and legacy returns share concerns; URL or local state must not imply a verified term.
- **Target/implementation:** Condition work area on authoritative, current provider entitlement, separate payment pending from active/lapsed, allow safe recovery without rebilling.
- **Acceptance:** Concurrent checkout/return, invalid session, expiry, retry and ordinary customer path; no activation via redirect params; requires backend payment/legacy cohorts agreement.
- **Dependency:** FE-P08-001, FE-P01-003.

### FE-P08-003 · Cover profile/account/username/media write boundaries independently

- **TEST-201; P1; M; proposed. Evidence:** Source + fixture evidence.
- **Source:** web/components/auth/account-panel.tsx:65–77,100–104; provider/username-editor.tsx; provider/profile-editor.tsx; e2e/profile-submit.spec.ts.
- **Problem:** Both profile-submit scenarios exercise setup. Add explicit command counts for account PATCH, media and username, distinct from current focus tests.
- **Target/implementation:** Instrument writes per endpoint, keep field edits local, verify intentional image chooser preview vs explicit upload controls according to approved product behavior.
- **Acceptance:** Separate zero focus/blur writes with actor/version change, reload, quota, cancellation, stale conflict and exactly one valid explicit action per form.
- **Dependency:** FE-P01-001, FE-P01-002.

### FE-P09-001 · Guard restored setup budget and scroll position

- **PERF-001; P1; S; proposed. Evidence:** Fresh test.
- **Source:** web/perf-budgets.json; web/scripts/verify-export.mjs; provider shared entry.
- **Problem:** The old budget failure is closed. Setup and hours use 185,819 gzip bytes, services 185,818. Lazy catalogue shifts restoration timing. Preserve fast-setup.css anchoring behavior and repeat delayed catalogue tests.
- **Target/implementation:** Keep current budget, quantify startup graph, defer non-entry feature or reduce shared import; do not strip existing draft/guard logic. Report all routes.
- **Acceptance:** Existing yarn verify exits 0 at pinned build tools; no large regression in nearby routes; compare assets and test higher-value route interactions.
- **Dependency:** FE-P00-001.

### FE-P09-002 · Create route performance baselines and media policy

- **PERF-002; P2; M; proposed. Evidence:** Requires verification.
- **Source:** web/components/public/business.tsx; marketing media; web/public/fonts/; export scripts.
- **Problem:** Asset census and gzip do not reveal LCP, INP, CPU or requests on actual devices.
- **Target/implementation:** Measure cold/warm per route, mobile throttling, hero size/priorities and hydration. Optimize only attributed work, local fonts and source-responsive imagery under layout reservations.
- **Acceptance:** Five-repeat lab capture for six routes; no fake field metrics; separate user p75 rollout metrics, segmentation and privacy.
- **Dependency:** FE-P09-001.

### FE-P09-003 · Render public offline snapshots by business type without live claims

- **DATA-003; P2; M; proposed. Evidence:** Source.
- **Source:** web/lib/api/public-directory-cache.ts; web/components/public/discover.tsx; service worker.
- **Problem:** Persisted projection is bounded/redacted but old fields are salon-oriented and snapshots can imply live availability.
- **Target/implementation:** Keep only public-safe reduced fields and expiry/version/canonical type; show source and age; online revalidation before booking.
- **Acceptance:** Offline salon, studio, mixed and stale; no last private query; no raw credential/phone, no stale booking claim; old snapshots expire cleanly.
- **Dependency:** FE-P05-001.

### FE-P09-004 · Validate offline and restored-session entitlement

- **SEC-002; P1; M; proposed. Evidence:** Source; unverified entitlement gap.
- **Source:** web/lib/api/offline-views.ts; web/components/auth/session-core.ts; web/public/sw.js.
- **Problem:** Existing memory-only proof-fenced view and static cache are strengths; paid expiry plus BFCache restore not demonstrated.
- **Target/implementation:** Fail closed on unknown scope/expiry, refresh on visibility/BFCache, purge where required, keep public-safe offline shell and useful status.
- **Acceptance:** Revoked, expired, two owners, cross-realm, interrupted update and SW upgrade; no private API in CacheStorage, no sensitive projection on stale proof.
- **Dependency:** FE-P08-002, FE-P09-003.

### FE-P09-005 · Measure and harden inbox reconnect, ordering and announcements

- **OBS-002; P2; M; proposed. Evidence:** Source + protocol risk.
- **Source:** web/components/notifications/runtime.tsx:83–165; web/lib notification transport.
- **Problem:** Scope checks and auth-loss clearing exist; reconnect bursts and replay need evidence.
- **Target/implementation:** Trace event coalescing, monotonic unknown resolution and single active stream. Add visibility-aware/live announcement policy, no PII in logs.
- **Acceptance:** Disconnect/reconnect storm, offline, duplicate/out-of-order and actor flip. No stale toast; provider navigable and output controlled.
- **Dependency:** FE-P02-002, FE-P09-004.

### FE-P09-006 · Make notification interruptions and read recovery predictable

- **OBS-003; P2; M; proposed. Evidence:** Source; actual delivery/recovery and accessibility outcomes unverified.
- **Source:** web/components/notifications/{mount,runtime,context,toasts}.tsx and toasts.css. Related OBS-002.
- **Problem:** Dynamic controller import catches failures without visible recovery; opening a toast dismisses it before read mutation confirmation and catches failure. Toast preference is stored by realm rather than principal, which may be appropriate for a device setting but is not explicitly explained. Timed toasts are not a durable inbox substitute.
- **Target/implementation:** Preserve scoped snapshots, abort cleanup, 44px dismissal, hover/focus pause and reduced-motion behavior. Add a bounded retry for failed chunk load without an infinite loop; keep durable unread status authoritative and provide understandable recovery if read fails. Explicitly decide whether preference belongs to device or account before changing the key. Test actionable inbox navigation independently of toast availability. Prevent overlay from obscuring modal/keyboard focus; no sensitive toast payload in persistent logs.
- **Acceptance:** Failed import then restored network loads controller once; failed read leaves durable unread item actionable and avoids false success; 401/403/account switch clears prior toast; timer pauses during focus, no duplicate announcements, keyboard close returns valid focus. Test 320/390/430 landscape and desktop, reduced motion, offline/reconnect and both realms.
- **Dependency:** FE-P09-005, FE-P10-003. Rollback: retain inbox/read API and server truth, remove only enhanced toast recovery if needed.

### FE-P10-001 · Neutral shared metadata and role-native Persian copy

- **RTL-002; P1; S; proposed. Evidence:** Source.
- **Source:** web/app/{layout.tsx,business/page.tsx,discover/page.tsx}; web/components/booking/journey.tsx.
- **Problem:** Current metadata/fallback tells tattoo users they are in a salon tool; landing advertises free signup while typed enrollment has a required subscription path. Verify commercial messaging against the approved catalogue rather than assuming old copy is authoritative.
- **Target/implementation:** Use neutral public titles/fallback and login copy, resolve kind once authoritative, replace unsupported free claims with transparent provider pricing/eligibility, preserve canonical/noindex. Add consent-safe copy review.
- **Acceptance:** Test tab title, h1 accessible fallback, screen reader and zero wrong-type paint in salon/studio/unknown.
- **Dependency:** FE-P04-001.

### FE-P10-002 · Govern mixed-direction inputs, dates and status

- **RTL-001; P2; M; proposed. Evidence:** Source.
- **Source:** web/lib/format.ts; provider/shell.tsx; calendar and account surfaces.
- **Problem:** Root RTL and some isolated handles work; mixed punctuation, dates and copy need consistent rules.
- **Target/implementation:** Tokenize display vs canonical phone/date/time and isolate embedded Latin; reserve physical direction for semantic icons; standardize locale-aware labels.
- **Acceptance:** Mixed name/handle, Tehran midnight, Persian/Arabic digits, half-space search, keyboard arrow behavior by control, chosen WCAG cases.
- **Dependency:** FE-P10-001.

### FE-P10-003 · Make auth and app feedback usable at zoom and by screen reader

- **A11Y-005; P1; M; proposed. Evidence:** Source + AT unverified.
- **Source:** web/components/auth/; web/components/ui/request-state.tsx; web/app/error.tsx.
- **Problem:** OTP, error announcements and sheet focus need full AT coverage; no compliance conclusion from fixture.
- **Target/implementation:** Stable labels, paste and autofill where appropriate, clear timeout instructions, correctly sequenced live status, linked field errors and error-summary focus.
- **Acceptance:** Keyboard and manual TalkBack/VoiceOver; enlarged text, RTL input, wrong/expired OTP and network retry, no secret copy/log leakage.
- **Dependency:** FE-P01-004, FE-P04-002.

### FE-P10-004 · Inspect external links, unsubscribe/return and contact import privacy

- **SEC-004; P2; M; proposed. Evidence:** Requires verification.
- **Source:** web/app/{unsubscribe,payment}/; web/components/provider/clients.tsx; web/lib/api/.
- **Problem:** Tokenized and contact surfaces need explicit minimal data and safe redirection invariants.
- **Target/implementation:** Review real caller paths and permission prompts; allow only approved destinations, avoid displaying or persisting raw tokens, stop deduped errors from exposing personal data.
- **Acceptance:** Invalid/expired token safe, invite only synthetic contacts, refusal and retry, internal-return scope verified without production actions.
- **Dependency:** FE-P09-004.

### FE-P10-005 · Align narrow landing header with provider access


- **RTL-003; P1; S; proposed. Evidence:** Source and risk assessment.
- **Source:** web/components/marketing/session-actions.tsx, marketing/sections/hero.tsx, auth/login.tsx, app/landing/page.tsx
- **Problem:** 320px screenshot shows ورود آرایشگر wrapping beside the menu and ساخت صفحه رایگان above subscription enrollment. Users cannot tell when access becomes paid.
- **Target/implementation:** Use ورود کسب‌وکار and شروع راه‌اندازی. Allow an independent row under 360px. Place the verified activation condition next to the CTA, separate the booking demo. Keep focus order brand, login, menu, main.
- **Acceptance:** Inspect loading and signed-out states at 320px and 200% root text, Tab through header, enter each provider branch. No obscured focus, unsupported promise or clipped label.
- **Dependency:** FE-P10-001.

### FE-P11-001 · Apply editorial discovery and restraint

- **UI-002; P3; M; proposed. Evidence:** Design hypothesis grounded in rendered shell.
- **Source:** web/components/{marketing,public}/; web/public/images/.
- **Problem:** Asset hierarchy and repeated container chrome compete with real work. The user's perception remains to be tested.
- **Target/implementation:** Use real portfolio hero, fewer nested card borders, scoped status and intentional contrast. Preserve brand-approved content, tokens and load budget.
- **Acceptance:** Before/after five role tasks and controlled screenshot review; one action per major pane, image sizes stable, reduced motion and readability preserved.
- **Dependency:** FE-P03-001, FE-P05-002, FE-P09-002.

### FE-P11-002 · Make confirmed, submitted and awaiting action feel different

- **JOY-001; P3; M; proposed. Evidence:** Design hypothesis.
- **Source:** web/components/booking/{booking-receipt,custom-request,request-details}.tsx; notification surfaces.
- **Problem:** Visual success treatments risk making a brief feel like a confirmed visit without spoken or visible state.
- **Target/implementation:** Status hierarchy: exact date/time only when confirmed, otherwise who acts next and why. Add restrained progress feedback and visible recovery; no extra click for frequent actions.
- **Acceptance:** Moderated comprehension pass, AT announcement, no motion delay, test simultaneous or reflected state without confetti.
- **Dependency:** FE-P06-001, FE-P06-002, FE-P10-003.

### FE-P12-001 · Run cross-role release matrix and rehearse rollback

- **TEST-002; P1; L; proposed. Evidence:** Verified coverage gaps.
- **Source:** web/e2e/; web/perf-budgets.json; docs/two-business-types/CUTOVER.md.
- **Problem:** Static tests and shell geometry do not prove physical browsers, assistive tech, vendor/DB/network or rollback.
- **Target/implementation:** Stage a separately authorized synthetic end-to-end rehearsal; run mobile, accessibility, error states, service worker migration, cross-role cache and backend gate proofs.
- **Acceptance:** Record provenance and measured results for all states; no new legacy charges, no data leakage, and safe rollback without data/history loss. Keep production off pending authorization.
- **Dependency:** FE-P06-003, FE-P07-003, FE-P09-004, FE-P10-003.

### FE-P12-002 · Establish privacy-first product metrics and validation cadence

- **OBS-001; P4; M; proposed. Evidence:** Research hypothesis.
- **Source:** web surface event adapters; approved analytics gateway dependency.
- **Problem:** No verified behavioral or field baseline supports claimed conversion or joy.
- **Target/implementation:** Run moderated baseline and define anonymous route/outcome/release timing, no typed text or ID. Baseline by device, locale and workflow.
- **Acceptance:** Privacy review, redaction regression and event schema tests before collecting. Report uncertainty, denominators and opt-out; do not infer real user change from synthetic data.
- **Dependency:** FE-P11-002, FE-P12-001.

## 41. Dependency graph

The register gives direct edges. These parallel waves are generated by topological sort. FE-P12-001 may start test preparation when its inputs are ready. Release sign-off additionally waits for all applicable P0/P1 cards, including later-wave calendar work, and the gates below.

1. FE-P00-001
2. FE-P01-001, FE-P01-002, FE-P01-004, FE-P02-002, FE-P02-005, FE-P03-001, FE-P09-001
3. FE-P01-003, FE-P02-001, FE-P05-001, FE-P08-003, FE-P09-002
4. FE-P02-003, FE-P02-004, FE-P06-002, FE-P09-003
5. FE-P02-006, FE-P04-001, FE-P06-003, FE-P07-004
6. FE-P03-002, FE-P04-002, FE-P04-003, FE-P08-001, FE-P10-001
7. FE-P05-002, FE-P05-004, FE-P08-002, FE-P10-002, FE-P10-003, FE-P10-005
8. FE-P06-001, FE-P07-003, FE-P09-004, FE-P11-001
9. FE-P05-003, FE-P07-001, FE-P07-005, FE-P09-005, FE-P10-004, FE-P11-002, FE-P12-001
10. FE-P03-003, FE-P07-002, FE-P09-006, FE-P12-002

## 42. Migration and regression strategy

- Change one reversible path at a time: capture build/screens/tests, add failing behavior test, keep legacy URL aliases and history reads, introduce capability checked by backend, then switch only the matching role path. Keep and invalidate stale command keys predictably. Revert UI feature or primitive if checks regress; never undo committed appointments or DB history via a front-end rollback. No broad cache purge that loses safe drafts.

Keep the dirty Edit test failing against the baseline. Switch callbacks to pure step updates with busy, conflict and unresolved-command guards. Restore target heading focus, preserve draft and cancel out without server change. Only then factor submission. Migrate one account or Studio consumer at a time. When the draft format changes read the prior shape only through an allowlist and matching owner/revision. Otherwise discard explicitly. Never roll back by replaying a command.

## 43. Testing and verification strategy

- Minimum per slice: compatible build/typecheck/contract/budget, unit tests around pure ownership, 320/390/430/layout and 1440 desktop, keyboard/RTL, a failed request and cross-role test, zero unintended side effects. Keep private API responses out of service-worker CacheStorage and durable client storage; test old tabs. Pre-release: real iOS Safari and Android Chrome, Firefox and WebKit fixtures, 11 widths plus enlarged text/keyboard, moderate throttling, isolated end-to-end Go tests and staged contract checks when separately authorized. Measure focus, contrast and status with assistive tech, not just snapshots. Track Vitals and no observable data loss after screen or session changes.

Use Node 24 and Yarn 4.18.0. From web run yarn install --immutable, yarn test, yarn typecheck, yarn build, yarn verify, then yarn playwright test -c playwright.provider-experience.config.ts with installed Chromium. For engine overrides use a scratch copy of the export-only config with browserName and separate output folders. Do not use the default server configuration. Re-run the four specs profile-submit, studio-form, provider-enrollment and customer-booking in Firefox and WebKit. Include recordings of aborted requests, rejected commands, hidden tabs, old receipts and delayed list restoration. Visual goldens must fix time, fonts, image fixtures and role before pixel comparisons.

## 44. Release quality gates

Require signed-off fixture scope, clean types/contract/export, no unexpected failures or new skips, one accepted command per explicit action, no sensitive private disk reads, no unintended overflow, accessible alternatives, approved product copy and server-authorized roles. Inspect every prior P0/P1 regression on an isolated environment, verify provider-only gateway recovery and prove the legacy cutover cannot reopen customer payments. Monitor error and duplicate-action deltas with a named rollback owner. Do not deploy from this audit.

## 45. Definition of complete

- Definition of complete: no unresolved P0 or unapproved P1; all role-specific core journeys green including conflict, offline/online, cancel and retry; readable Persian and no unintended horizontal document overflow at supported widths; no bypass of paid/private boundaries; zero unintended booking-side money operations; historical receipt handling remains verified. No performance/accessibility passing claims without the corresponding field/AT evidence.

Completion also requires current ledger evidence for every supported screen and state, tokens and ownership decisions documented, no unresolved accessibility blocker, and an approved release record linked to the exact candidate hash.

## 46. Open questions and unresolved dependencies

- Open: authoritative deployed SHA and incoming aliases; durable tab-close policy; existing-account commercial decisions; retention/file permissions for private reference; Kavenegar sender eligibility; exact source for paid expiry and post-return receipts; eligible subgroup of historic bookmarks; accessibility participants and supported OS/device floor. These are dependencies, not reasons to stall independent design and test work.

Confirm whether the subscription starts before or after a minimal profile preview for migrated owners. Default to the typed contract and server gate. Confirm contacts/offer campaign eligibility, approved private image viewers and escalation for unresolvable commands. Pending decisions keep those actions disabled.

## 47. Evidence, limitations and verification results

| Current verification | Outcome and limits |
|---|---|
| Locked build | Node 24.24.0, Yarn 4.18.0. Peer/build-script warnings. Proxy TLS validation relaxed for package retrieval in scratch. No repository configuration changed. |
| Unit, type and export | 110 passed, typecheck exit 0, webpack export succeeded. Ran verify constituents separately. Contract 189 implemented operations, 45 planned groups, 29 route budgets passed. |
| Chromium 158.0.8127.0 | System launcher missing executable and pinned download failed. Used temporary Sparticuz Chromium. 287 passed, one development replay skipped. |
| Firefox 153.0 and WebKit 26.5 | 26/26 selected cases each. Supplemental WebKit libraries in scratch. No claim for physical iOS or Android. |
| Layout | 70 Chromium samples including all 29 at 390×844, public handle error fixture and four shells at ten other sizes. Four each Firefox/WebKit plus four stressed Chromium. Zero document overflow at sample time. |
| Extra observations | Eight profile, Today, services and calendar captures at 390 and 1440 with premiumFixture, zero document overflow. Four fresh 320 screenshots without the skip-link focus overlay. No exhaustive nested scroller or touch proof. |
| Accessibility | One Tab and axe on 30 Chromium samples. No manual screen-reader session. |
| Independent reproduction | Two synthetic dirty checklist Edit cases, each observed one POST. Passing reproduction means the defect exists. |

Probe sizes 320×568, 360×800, 375×667, 390×844, 393×852, 412×915, 430×932, 768×1024, 1024×768, 1440×900, 1920×1080. DPR 2 at 390, 1 otherwise. Four common routes were discovery, retired provider money, landing and login. Reduced motion at 320. Empty directory and synthetic unauthenticated responses intercept API requests. Service workers blocked on shell probes. Captures used synthetic records. Backend, real vendors, account data, visual parity across every role, complete copy and full semantic source review remain outside verified coverage.

**Reproduce STATE-001** with premiumFixture at 390×844. Seed sessionStorage key draft:setup:identity-fixture:premium-fixture:1 with the fixture document and a changed name. Intercept provider workspace, count POST only, navigate to /provider/setup/, assert changed heading and zero writes. Click .completion-list button index 0, observe one POST after 800ms. Repeat independently for index 1. Invert expectation to zero for remediation and retain the explicit Continue positive control.

References consulted 19 December 2026: [WCAG 2.2](https://www.w3.org/TR/WCAG22/) for focus and target checks, [W3C bidi](https://www.w3.org/International/articles/inline-bidi-markup/) for mixed labels, [Web Vitals](https://web.dev/articles/vitals) for field targets, [Apple tab bars](https://developer.apple.com/design/human-interface-guidelines/tab-bars) for top-level destinations, [Next static export](https://nextjs.org/docs/app/guides/static-exports) for the routing boundary. No competitor usability or conversion study was conducted.

## 48. Final strategic conclusions

First protect the distinction between navigating and committing. Then give each business type the right destination, present one next action and confirm only what the server has acknowledged. Keep proven browser behavior and budgets while replacing isolated friction. Continue the manual audit from §5 alongside the first regression work. The roadmap is usable now. Full semantic coverage and release acceptance remain open.
