# Vaghty frontend implementation report · 21 December 2026

## 21 December 2026 · Recovery, Studio and export checks

The [register](TASKS.md) now records **7 VERIFIED, 9 VERIFYING and 31 IN_PROGRESS**. No release approval. The [acceptance record](ACCEPTANCE.md) maps each remaining item to the next check. Earlier totals below are historical.

The provider editor now shares workspace navigation, preserves pending publication across a same-revision reload and handles mixed scripts and enlarged text. Booking rejects mismatched receipt IDs and retains an uncertain request through account revalidation. Provider offline previews require evidence of active access. Segment publication goes through audience review. Contact import restores focus to search after completion. Recovery remains incomplete for other commands.

The clean install, production export, TypeScript, 136 unit tests and all 29 route budgets passed. Chromium passed 538 export cases. The single development replay case passed separately. The selected Firefox and WebKit suites each passed 46 cases. These use synthetic data. Run the isolated service checks, real-device and assisted interaction sessions, consent review and hosted rollback before release.

## Earlier checkpoints

## 21 December 2026 · All 47 tasks have implementation work

The current register has 1 VERIFIED, 2 IMPLEMENTED, 7 VERIFYING and 37 IN_PROGRESS. No task remains NOT_STARTED. Only FE-P01-001 has passed its full verification gate. Earlier checkpoints are historical.

The latest work covers paginated discovery, ambiguous saves and calendar conflicts, offer publication, observed subscription expiry, contact privacy, SMS opt-out and distinct booking outcomes. See [LEDGER.md](LEDGER.md) for commits and [VERIFICATION.md](VERIFICATION.md) for scope. TypeScript, 132 unit tests, 29 static routes and 471 Chromium release tests passed. One development-only test was skipped. Release approval remains open.

[Review all 47 task decisions](#all-47-tasks) or [continue in priority order](RESUME.md). The Chromium run used intercepted API responses. The rollback rehearsal restored all 486 baseline web files in a temporary copy. No hosted deployment, production mutation or vendor test was performed.

## 20 December 2026 · Booking recovery and provider workflows

Current totals are 1 VERIFIED, 2 IMPLEMENTED, 3 VERIFYING, 37 IN_PROGRESS and 4 NOT_STARTED. Previous checkpoints below are historical.

A retry now preserves the original booking command after an incomplete result or throttling. Customers see a read-only refresh when an offer deadline passes. Providers can select a free or closed interval from the agenda, review partial imports by batch and recheck saved audience groups before publication.

### Remaining sequence

1. Test concurrent commands against the API, attachment boundaries, subscription expiry and browser Back restoration. Test identity and capability changes during audience reads and publication. A client-side preflight cannot prevent a concurrent segment update after its response.
2. Check calendar move conflicts, touch targets on devices, contact permissions and partial imports against the deployed API contract in an isolated environment.
3. Continue FE-P10-002 and FE-P10-004 for Persian input direction, external links, consent and privacy. Then FE-P11-001 and FE-P11-002 for discovery hierarchy and distinct submitted, pending and confirmed feedback.
4. Reduce shared and discovery script cost before extending the route. Re-run the full release checks, real device and assistive technology coverage, Firefox and WebKit. Do not equate asset budgets with measured load times.

## 20 December 2026 · Restored sessions, mobile layout and customer journeys

Current register across 47 tasks has 1 VERIFIED, 2 IMPLEMENTED, 3 VERIFYING, 34 IN_PROGRESS and 7 NOT_STARTED. These statuses track evidence, not percent completion. Earlier checkpoints are historical.

The provider workspace waits for a new read on restoration. The quiet inbox leaves the next appointment visible. Notification reads refresh the inbox without flushing unrelated workspace data. Studio profiles use the shared portfolio viewer. Customers can now review offers and appointments from /wallet/ without initiating payment.

### Next work in order

1. Reproduce command contention and unknown booking outcomes with isolated API fixtures. Verify private studio references and entitlement expiry across actors. Do not invent a service ID for manual tattoo bookings.
2. Verify return position from deep links, request pagination and expired offers. Test tenant routing with real origins.
3. Build the accessible calendar list, partial contact import review and separate audience review before offer publication.
4. Review Persian mixed-direction inputs, external links, consent, discovery hierarchy and distinct feedback for submitted, pending and confirmed outcomes.
5. Run the full release matrix against a matching API, Firefox, WebKit and physical mobile devices. Record assistive technology results, scroll restoration and lab performance separately from asset sizes.

## 20 December 2026 · Studio reference privacy

b837cee advances FE-P06-003 to IN_PROGRESS. Register totals are 1 verified, 2 implemented, 2 verifying, 26 in progress and 16 unstarted. Earlier entries below are historical.

The studio form identifies the recipient and describes public visibility. The preview follows the selected file and is revoked on replacement, suspension or removal. Changing customer clears the draft. Private request images use same-origin no-store reads without a referrer, temporary object URLs and a read-only retry. A mismatched request ID cannot render its note or media. The privacy page makes no retention deadline promise.

Remaining work includes isolated server tests for authorization across businesses and expired media, response cache headers, retention policy and supported image types. The browser test for a second customer uses a contract fixture only. Video and audio delivery did not change. Continue FE-P09-004 offline entitlement and session restoration, plus the outstanding payment staging checks.

TypeScript passed. 124 unit tests passed. Webpack static export and verification passed on 29 routes with unchanged budgets (1,791,152 JS and 73,833 CSS aggregate gzip bytes). Chromium 158 passed all 58 selected export cases across custom-booking, custom-request-media, customer-booking, read-identity and mobile-cross-role-journey. The old cross-role scenario timed out on outdated UI assumptions. Updated the salon opt-in, heading, date selector and payment-free proposal flow, retained concurrent 200/409 conflict recovery and added another customer's denied attachment read in the fixture. No live API, real payment or production deployment.

## 20 December 2026 · Payment history and provider access

110d462 follows the cache correction in 5110532. FE-P07-003 and FE-P08-002 are in progress. Register totals are 1 verified, 2 implemented, 2 verifying, 25 in progress and 17 unstarted. Earlier checkpoints below are historical.

Customer wallet holds and settlement notices now show payment history without funding. Prior payments remain readable. Customer start links and simulation controls cannot launch payment. The calendar no longer requests online settlement. Provider SMS and subscription checkout remain separate. A paid Pro receipt requires a matching paid order, payment ID, amount and current server entitlement to claim active access. Retry reads subscription state without purchasing again. Today links to the appointment and the customer discovery tab reads «کشف».

Next verify historical cohorts, pending refunds, optional payment_id and effective_until behavior against staging. Exercise concurrent renewal, account expiry and reconnect. Do not infer activation from URL flags. Complete private consultation media checks under FE-P06-003. Release approval remains open.

Node 24.24.0, TypeScript 5.9.3, pre-existing local dependencies. Typecheck and 124 unit tests passed. Next webpack static build, prepare-export and verify-export passed for all 29 routes with unchanged limits (JS gzip 1,790,164 bytes, CSS gzip 73,833). An initial symlink-based build exceeded pricing by 95 bytes. Rebuilt with dependencies local to web. Chromium 158 export fixtures passed 163 cases with one existing development-only skip across booking-funds-recovery, money, read-identity, provider-today-agenda-redesign, public-experience-redesign, public-customer-menu-redesign, customer-booking, payment-polling, provider-receipt, subscription-status, provider-today-redesign, tenant-sites, pro-commerce, calendar and refinement. Initial tenant link expectation corrected before the final run. No real payment, real API, full cross-engine suite or production deployment.

## V3 checkpoint · 20 December 2026

Feature and dev verified at 2eca61b322add13625eb8bea18184112a3236f42 after 11 commits from a9c1a8b43783cc44d0edbf7b902d709f5ac3e1e3. GitHub compare showed 9 added and 22 modified files, zero removed. No production changes. Main remained at 7792485d6b03faa7b358fd83ae707c341a421378. No new PR. The branch list reported dev unprotected. Integration used a non-forced expected-SHA fast-forward.

The 47-task register has 1 verified, 2 implemented, 2 verifying, 23 in progress and 19 unstarted at this checkpoint. The earlier 6/10 estimate remains provisional. Release approval is open. See VERIFICATION.md for this revision and LEDGER.md for changes. The earlier assessment below describes the preceding integration. In particular its test totals and performance figures are historical.

The executor restarted during subsequent financial retirement and read-cache work. Those edits were outside this checkpoint. The full Chromium repeat was interrupted. The latest complete visual matrix covered 319 shell sizes. Physical devices, assisted reading, complete cross-engine coverage, private session restoration, production metrics and the remaining semantic review are open.

## Previous integration

**All implementation changes are on dev. The roadmap is partially implemented and release approval remains open.** No production deployment. The hosted check failure, remaining product work and incomplete external verification prevent a release-ready assessment.

|Checkpoint|GitHub reference|
|---|---|
|Original integration baseline|d539baf3fe6675f0e0568e09d90389f745e13f20|
|Roadmap|b5624b6f80a4b3ce44de4964818e9b3a7056cc0f|
|Application and dependency integration on dev and feature/frontend-excellence|[1eaf0a1b322cc6d39947b3ba12cfafbd64c15827](https://github.com/vaghty/tattoo/commit/1eaf0a1b322cc6d39947b3ba12cfafbd64c15827)|
|Separate dependency change|[PR 5](https://github.com/vaghty/tattoo/pull/5) merged after local combined validation. Hosted jobs failed twice with no visible job steps.|
|Implementation history|[34 commits from the baseline](https://github.com/vaghty/tattoo/compare/d539baf3fe6675f0e0568e09d90389f745e13f20...1eaf0a1b322cc6d39947b3ba12cfafbd64c15827), 51 files added, 54 modified and 3 removed, including audit assets and documentation.|
|Final documentation checkpoint|The commit containing this report adds one documentation-only checkpoint. See [dev history](https://github.com/vaghty/tattoo/commits/dev/) for its SHA.|
|Unchanged main|7792485d6b03faa7b358fd83ae707c341a421378|

## Product and engineering assessment

The checklist fix prevents navigation from submitting an unfinished profile. Setup, Studio, enrollment and account forms now use narrower submission boundaries and scoped draft storage. Studio Today surfaces daily operations. A tattoo profile can show consultation information without advertising an empty salon catalogue. Salon booking retains optional pricing. The booking receipt and review flows distinguish command acceptance from subsequent reads. Provider activation still depends on server entitlement.

The main release risks are unresolved command outcomes across reloads, incomplete draft conflict recovery, the remaining legacy finance entry points, entitlement changes during reconnection and unverified private media access. Studio operators cannot create a manual appointment without a service under the current Book contract. The frontend routes them to requests. See [DECISIONS.md](DECISIONS.md) for the missing contract. No production deployment, live OTP, payment or SMS test was performed.

### Verification and limitations

|Measure|Audited reference|Combined validation|
|---|---:|---:|
|Unit tests passed|110|116|
|Chromium export tests passed|287|357|
|Development-only skips|1|1|
|API operations checked|189|189|
|Route budgets passed|29|29|
|Aggregate JS gzip bytes|1,769,141|1,789,873|
|Aggregate CSS gzip bytes|73,610|73,832|

The 29 shells passed geometry checks at 11 sizes from 320×568 to 1920×1080. The matrix tests one synthetic route state and allows one CSS pixel of rounding. It cannot certify every keyboard or sticky control interaction. The latest 63 changed or added frontend files in the combined workspace matched their source blob hashes. A full semantic review of every historical inventory entry is outstanding. The earlier 64-file review cannot be extrapolated to all 413 text files.

Earlier selected Firefox and WebKit suites passed 51 cases each and a later subset passed 19 each. Axe reported zero selected-rule violations on nine earlier synthetic states. These checks do not certify the final revision for all engines, physical devices, assistive technology or WCAG 2.2 AA. Hosted Actions failed before any visible steps on [run 50547435327](https://github.com/vaghty/tattoo/actions/runs/50547435327). No root cause was available from the job logs.

The lab at 3870bb3 captured 60 synthetic observations on Chromium with fourfold CPU slowdown. Fresh-context median LCP ranged from 208 ms on discovery to 1,492 ms on the public profile. Maximum LCP was 1,720 ms. A prior method had captured loading shells, including a 2,904 ms setup sample. The methods differ. There is no measured speedup claim. HTTP caching was disabled and INP, field p75 and windowed CLS are unmeasured. Profile layout movement deserves investigation. Discovery has 57 JS gzip bytes of headroom and the business route has 51. Existing limits were preserved.

See [VERIFICATION.md](VERIFICATION.md), [lab.tsv](lab.tsv), [route-bytes.tsv](route-bytes.tsv), [REGRESSIONS.md](REGRESSIONS.md) and [LEDGER.md](LEDGER.md) for commands, evidence and commit references.

### Visual evidence

|Synthetic view|Earlier|Updated|
|---|---|---|
|Provider access|[320px](evidence/header-before320.webp)|[320px](evidence/header-after320.webp)|
|Studio editor|[Before](evidence/studio-before.webp)|[After](evidence/studio-after.webp)|
|Consultation|[Before](evidence/brief-before.webp)|[After](evidence/brief-after.webp)|
|Studio calendar|[320px](evidence/calendar-old-320.webp)|[320px](evidence/calendar-new-320.webp)|
|Discovery|[320px](evidence/discover-old-320.webp)|[320px](evidence/discover-new-320.webp)|
|Today|[Updated mobile](evidence/day-after320.webp)|[Updated desktop](evidence/day-after1440.webp)|
|Reply readback|No paired capture|[320px](evidence/reply-readback-320.webp)|

### Expert maturity judgment

The [original rubric](../Vaghty-Frontend-Roadmap.md#32-frontend-maturity-scorecard) rates 5 as usable but inconsistent and 7 as cohesive and resilient. The provisional overall estimate is **6/10**, up from 5/10. The target is 8. This judgment excludes unassessed dimensions and is separate from test results.

|Dimension|Original|Current estimate|Basis|
|---|---|---|---|
|Mobile and navigation|5, 4|6, 5|Reflow coverage and provider destinations improved. Back and safe areas remain open.|
|Visual and identity|5, 6|5, 6|Targeted refinements retain the palette. Token consolidation remains.|
|UX and emotional quality|5, unknown|6, unknown|Fewer unintended submissions. No user study.|
|Booking and provider|5, 5|6, 6|Receipt states, requests and Today improved. Manual studio contract missing.|
|Onboarding and design system|5, 4|6, 4|Explicit submission and enrollment recovery. Shared styles still diverge.|
|State and architecture|5, 6|6, 6|Scoped drafts, shared decoding and immutable retries. Complex journeys remain.|
|Code and maintainability|6, 5|6, 5|Three orphan components removed. Large modules remain.|
|Performance and accessibility|unknown, unknown|unassessed, unassessed|Limited laboratory and automated evidence.|
|Persian RTL, reliability and testing|6, 5, 7|6, 6, 7|Clearer language and stronger recovery tests. Full language and device review pending.|

## All 47 tasks

The 21 December register has 1 VERIFIED, 2 IMPLEMENTED, 7 VERIFYING and 37 IN_PROGRESS. No task remains NOT_STARTED. Each [register entry](TASKS.md) links to its original acceptance criteria. Release approval is open.

### 00 · Baseline

|Task|State|Implementation and remaining acceptance work|
|---|---|---|
|FE-P00-001 · Pin complete baseline and independently certify runtime evidence|IN_PROGRESS|Inventory and regression baseline reproduced. Hosted CI and complete semantic review remain open.|

### 01 · Critical reliability

|Task|State|Implementation and remaining acceptance work|
|---|---|---|
|FE-P01-001 · Make checklist Edit navigational only|VERIFIED|Checklist Edit made navigation-only. Six dirty transitions and three deliberate submissions checked.|
|FE-P01-002 · Scope and expire safe drafts|IN_PROGRESS|Actor, revision, schema, size, expiry and discard controls landed. Exercise every editor under storage denial and conflicting revision recovery.|
|FE-P01-003 · Make studio publish recover after outcome unknown|IMPLEMENTED|Studio publish reconciles uncertain responses. Validate reload and real API conflicts.|
|FE-P01-004 · Verify polymorphic button and dialog semantics|IMPLEMENTED|Disabled button and dialog focus fixes landed. Complete keyboard and assistive-technology coverage.|

### 02 · Architecture and state

|Task|State|Implementation and remaining acceptance work|
|---|---|---|
|FE-P02-001 · Model booking transitions explicitly|IN_PROGRESS|Hold and consultation commands retain identity across uncertain results. Verify live contention and remaining transitions.|
|FE-P02-002 · Normalize read ownership and measure invalidation|IN_PROGRESS|Notification read invalidation covers exact list and query variants. Measure other commands and journeys.|
|FE-P02-003 · Extract domain transition and selector seams before reorganizing|IN_PROGRESS|Shared route decoder rejects malformed receipts. More domain selectors remain.|
|FE-P02-004 · Fence uncertain commands by immutable intent|IN_PROGRESS|All 15 useCommand consumers reviewed. Explicit retry owns JSON, version and key. Test actor changes and interruption in every editor, including across reload.|
|FE-P02-005 · Separate build advisories from runtime changes|IN_PROGRESS|Playwright build dependency deduplicated in PR 5. Animation deprecation and macOS checks remain.|
|FE-P02-006 · Verify unused imports before pruning|IN_PROGRESS|Removed three unreachable components. Complete import and bundle review.|

### 03 · Design system

|Task|State|Implementation and remaining acceptance work|
|---|---|---|
|FE-P03-001 · Resolve competing semantic CSS tokens|IN_PROGRESS|Consolidated navigation and motion tokens. Check remaining theme and contrast combinations.|
|FE-P03-002 · Bring Studio editor into shared landmarks and primitives|IN_PROGRESS|Studio editor and publication recovery improved. Finish primitive and landmark migration.|
|FE-P03-003 · Replace non-actionable dashboard card clutter|IN_PROGRESS|Today collapses the quiet inbox to a link. Review dense dashboard states on devices.|

### 04 · Application shell

|Task|State|Implementation and remaining acceptance work|
|---|---|---|
|FE-P04-001 · Use one role-aware navigation model and canonical Studio routes|VERIFYING|Today and requests separated from Studio setup. Finish legacy route aliases.|
|FE-P04-002 · Unify viewport and safe-area behavior|IN_PROGRESS|Viewport, keyboard, rotation and zoom simulations passed. Verify hardware keyboards and physical safe areas.|
|FE-P04-003 · Make navigation and scroll restoration interruption-safe|IN_PROGRESS|Discovery restores depth and position on Back. Verify interrupted loads, long histories and physical browser cache restoration.|

### 05 · Customer experience

|Task|State|Implementation and remaining acceptance work|
|---|---|---|
|FE-P05-001 · Bind discovery results and pagination to the filter that produced them|VERIFYING|Failed queries, retries, deduplication and Back to page two covered. Verify changing result order and deep links on devices.|
|FE-P05-002 · Give public profiles one type-driven next action|IN_PROGRESS|Studio shares portfolio, viewer and navigation with guarded consultation. Verify tenant and salon action hierarchy.|
|FE-P05-003 · Create a coherent appointments and requests hub|IN_PROGRESS|Previous request pages and deadline-aware offer ordering covered. Verify browser Back scroll and tenant origins.|
|FE-P05-004 · Keep review replies bound to the right thread|VERIFYING|Dirty reply guard, scoped editor and ID readback pass synthetic tests. Navigation dependency and real session validation remain.|

### 06 · Booking and consultation

|Task|State|Implementation and remaining acceptance work|
|---|---|---|
|FE-P06-001 · Keep typed appointment confirmation payment-free|IN_PROGRESS|Malformed or cross-business hold responses cannot open confirmation. Continue live payment-free path checks.|
|FE-P06-002 · Make mandatory studio image explicit and safely recover upload|IN_PROGRESS|Custom command survives empty success and concurrent submits. Verify attachment recovery against real storage.|
|FE-P06-003 · Make private reference visibility clear and test its boundaries|IN_PROGRESS|Invalid private reference metadata blocks image reads. Check server authorization, storage headers, expiry and retention.|

### 07 · Provider operations

|Task|State|Implementation and remaining acceptance work|
|---|---|---|
|FE-P07-001 · Enable the right manual appointment action and request shortcut|IN_PROGRESS|Studios route to requests and salons respect custom intake. Manual studio entries require a service-free API.|
|FE-P07-002 · Give calendar an equivalent list path and operable touch targets|IN_PROGRESS|Free and closed intervals work from the agenda. A move conflict offers a fresh read without replay. Physical touch checks remain.|
|FE-P07-003 · Retire legacy initiation without dropping valid historical access|IN_PROGRESS|Funding and settlement initiation removed. Check historical refund recovery on staging.|
|FE-P07-004 · Make partial contact import reviewable|VERIFYING|Picker denial, minimal fields, opt-in file details and partial imports covered. Verify real device permissions and service responses with synthetic contacts.|
|FE-P07-005 · Separate offer audience selection from publication|IN_PROGRESS|Incomplete audiences, actor change and subscription refusal block publication. Group retry keeps the offer open. Atomic validation on the server remains open.|

### 08 · Enrollment and subscriptions

|Task|State|Implementation and remaining acceptance work|
|---|---|---|
|FE-P08-001 · Separate sales closure from retryable offers failures|IN_PROGRESS|Enrollment now distinguishes closed sales, empty offers and retryable failures. Verify server-backed eligibility.|
|FE-P08-002 · Explain activation, renewal and gateway return from actual state|IN_PROGRESS|Paid receipt now checks active access. Concurrent renewal and restoration remain open.|
|FE-P08-003 · Cover profile/account/username/media write boundaries independently|VERIFYING|Separate write counts for name, handle and portfolio, with blur, conflict and lost responses covered. Finish reload, storage denial and actor matrix per editor.|

### 09 · Performance and resilience

|Task|State|Implementation and remaining acceptance work|
|---|---|---|
|FE-P09-001 · Guard restored setup budget and scroll position|IN_PROGRESS|Setup JS is 186,830 gzip bytes within unchanged limits. Continue delayed media and catalogue restoration tests.|
|FE-P09-002 · Create route performance baselines and media policy|IN_PROGRESS|Six journeys measured with five fresh and reload pairs each. Examine remaining shifts and repeat on devices.|
|FE-P09-003 · Render public offline snapshots by business type without live claims|VERIFYING|Mixed directory expiry tested while offline. Verify additional storage and device lifecycle conditions.|
|FE-P09-004 · Validate offline and restored-session entitlement|IN_PROGRESS|Observed subscription expiry caps provider previews. Exercise sessions without subscription evidence and real renewal on reconnect.|
|FE-P09-005 · Measure and harden inbox reconnect, ordering and announcements|IN_PROGRESS|Burst reconciliation and cache counts covered. Verify live reconnect ordering and assistive announcements.|
|FE-P09-006 · Make notification interruptions and read recovery predictable|IN_PROGRESS|Bounded loading recovery and scoped read feedback. Test real network loss and assistive interruption timing.|

### 10 · Accessibility and Persian

|Task|State|Implementation and remaining acceptance work|
|---|---|---|
|FE-P10-001 · Neutral shared metadata and role-native Persian copy|IN_PROGRESS|Neutralized shared copy and removed misleading free claims. Complete string inventory.|
|FE-P10-002 · Govern mixed-direction inputs, dates and status|IN_PROGRESS|Phone search normalizes Persian and Arabic digits, names preserve half-spaces. Tehran midnight covered. Continue mixed text and arrow-key checks.|
|FE-P10-003 · Make auth and app feedback usable at zoom and by screen reader|IN_PROGRESS|Validate enlarged text, screen readers and dynamic feedback.|
|FE-P10-004 · Inspect external links, unsubscribe/return and contact import privacy|VERIFYING|Token validation, redaction, consent and denied import covered. Check initial request logging and return destinations on isolated origins.|
|FE-P10-005 · Align narrow landing header with provider access|IN_PROGRESS|Narrow provider access improved. Check 200% root text and tab order in loading states.|

### 11 · Refinement

|Task|State|Implementation and remaining acceptance work|
|---|---|---|
|FE-P11-001 · Apply editorial discovery and restraint|IN_PROGRESS|Discovery cards have fewer borders and clearer type-specific actions. Controlled five-task review with users remains.|
|FE-P11-002 · Make confirmed, submitted and awaiting action feel different|IN_PROGRESS|Receipts distinguish submission, waiting and confirmation. Check comprehension, notification consistency and screen-reader announcements.|

### 12 · Release verification

|Task|State|Implementation and remaining acceptance work|
|---|---|---|
|FE-P12-001 · Run cross-role release matrix and rehearse rollback|IN_PROGRESS|Chromium release suite and source reversal rehearsed. Staged rollback, physical devices, cross-engine, assistive technology and API checks remain.|
|FE-P12-002 · Establish privacy-first product metrics and validation cadence|IN_PROGRESS|Local consent-gated measurement functions and validation protocol exist. Moderated research and privacy approval remain open. No live collection.|
