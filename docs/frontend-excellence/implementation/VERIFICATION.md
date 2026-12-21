# Verification

## 21 December 2026 · Recovery, Studio and export checks

The [register](TASKS.md) now records **7 VERIFIED, 9 VERIFYING and 31 IN_PROGRESS**. No release approval. The [acceptance record](ACCEPTANCE.md) maps each remaining item to the next check. Earlier totals below are historical.

The provider editor now shares workspace navigation, preserves pending publication across a same-revision reload and handles mixed scripts and enlarged text. Booking rejects mismatched receipt IDs and retains an uncertain request through account revalidation. Provider offline previews require evidence of active access. Segment publication goes through audience review. Contact import restores focus to search after completion. Recovery remains incomplete for other commands.

The clean install, production export, TypeScript, 136 unit tests and all 29 route budgets passed. Chromium passed 538 export cases. The single development replay case passed separately. The selected Firefox and WebKit suites each passed 46 cases. These use synthetic data. Run the isolated service checks, real-device and assisted interaction sessions, consent review and hosted rollback before release.

## Earlier checkpoints
Run in web with repository lockfile dependencies. Use npm run build, npm run typecheck, npm test and npm run verify. Run node_modules/.bin/playwright test -c playwright.provider-experience.config.ts --workers=4 with PLAYWRIGHT_CHROMIUM_EXECUTABLE_PATH pointing to a compatible Chromium. No application server.
- 6c87022 passed 298 Chromium export tests with one development-only skip.
- 2df7288 passed five Studio export scenarios including lost response, replay, 412 and invalid payload.
- d1e14da passed three additional tattoo Today scenarios at 320, 390 and 1440. Inspected screenshots at all three sizes. A first assertion targeted the nested label instead of its link and was fixed.
- 9293bbe rebuilt 29 static shells and passed the contract check for 189 operations and all unchanged budgets. Expanded suite pending.
- Installed dependencies reused. Clean install, real device, Firefox, WebKit, hosted CI and API-backed acceptance outstanding. No field vitals collected.

## Subsequent export checkpoints
- After removal of orphan modules, 344 Chromium passed with one development-only skip. Selected booking, consultation, profile, Studio, enrollment and provider controls passed 51 each on Firefox 153 and WebKit 26.5.
- f9c08c5 passed 115 unit and 352 Chromium with one development-only skip. Selected history, receipt and narrow entry cases passed 19 each on Firefox and WebKit. Axe 4.14.1 reported no violations on nine synthetic states at 360×800 using WCAG A and AA tags. Manual accessibility evaluation remains open.
- b743fa9 passed build, typecheck, unit, verify and 15 focused enrollment and session browser cases. Reproduced 29 shells, 189 API operations and unchanged budgets. Aggregate gzip JS 1,787,079 bytes and CSS 73,832 bytes. Baseline 1,769,141 and 73,610. No field measurements.
- Run npm run build, npm run verify, npm run typecheck and npm test from web. Use the export-only playwright.provider-experience.config.ts for Chromium and playwright.matrix.config.ts for reflow. Browser checks use synthetic routes.
- b743fa9 full export Chromium passed 354 with one development-only skip.
- 76c565b passed typecheck, production build, verify, 116 unit and 70 focused Chromium tests covering calendar, clients, home, offline reads, discovery, Studio and premium surfaces. Aggregate gzip JS 1,789,328 bytes, CSS 73,832. Discovery 164,389 of 164,448 JS bytes. See route-bytes.tsv for route breakdown.

## Mobile lab and release checks
Chromium, 390×844, DPR 2, 4× CPU slowdown, intercepted local export. Run PLAYWRIGHT_CHROMIUM_EXECUTABLE_PATH=/path/to/chromium corepack yarn playwright test -c playwright.lab.config.ts from web. Each of six routes ran in five new contexts and five same-tab reloads. Routing disables HTTP cache. Each sample waits for route content, fonts and network idle. Shared host load and synthetic responses limit comparisons. lab.tsv reports LCP in ms, unwindowed shift sum excluding recent input, long-task excess over 50 ms, element tag and resource counts. Neither INP nor field p75 was measured.

|Route|Fresh median LCP ms|Reload median LCP ms|Max LCP ms|Max shift sum|
|---|---:|---:|---:|---:|
|booking|824|760|856|0.0001|
|calendar|1076|528|1300|0|
|discovery|208|144|560|0|
|profile|1492|616|1720|0.0717|
|setup|1260|780|1344|0|
|today|280|420|484|0.0001|

At 13008a5 the Chromium export suite passed 356 with one development-only skip. The layout matrix passed 29 shells × 11 viewport sizes with one synthetic state per shell. The 3969e43 lab config and 3870bb3 readiness update passed typechecking and the latter passed 30 paired lab cases. The earlier unguarded run included a 2,904 ms setup sample. This is a measurement protocol change, not evidence of faster application code.
Node 24.24.0 and Corepack Yarn 4.18.0 immutable install, build, typecheck, 116 unit tests and verify passed in a separate directory with the original lock and again after the isolated semver change. Both passed 189 API operations and all 29 budgets with 1,789,599 JS and 73,832 CSS aggregate gzip bytes. JS entry and webpack hashes differed. Generated CSS was identical. Linux only.
PR 5 Actions run 50547435327 failed all four jobs twice, with zero steps reported. Verify logs returned 404 BlobNotFound on both attempts. Root cause unknown. Local results do not resolve hosted CI.

## Combined validation after review readback
Reconciled the 7b29d74 feature and dev tree with PR 5 (f24148a). Compared git hash-object results for 63 added or modified web files against GitHub blob SHAs. All matched. Original audit snapshot provided unchanged files. Temporary inspection tools stayed outside the GitHub change set.
Node 24.24.0 and Corepack Yarn 4.18.0. After the immutable lockfile install, ran corepack yarn build, corepack yarn verify, corepack yarn typecheck and corepack yarn test. All passed. 116 unit tests and 189 API operations. JS gzip 1,789,873 and CSS gzip 73,832 bytes. The export matrix passed 29 routes × 11 sizes with two workers. Static export runs used PLAYWRIGHT_CHROMIUM_EXECUTABLE_PATH pointing to the isolated browser. No app server was started.
Corepack Yarn Playwright with playwright.provider-experience.config.ts and four workers passed 357 Chromium scenarios, with one development-only skip. The three public-business-reviews scenarios passed, including customer identity change, provider switch, lost response and stale readback. A normal GitHub merge integrated PR 5 after this local validation. Hosted failures remained unresolved. The only post-7b29d74 application change was web/yarn.lock and its merged blob matched the tested lockfile.

## V3 · 2eca61b

Corepack Yarn immutable install, typecheck, test (123 passed), build and verify (189 operations, 29 shells within budgets). Final aggregate JS 1,792,404 gzip bytes, CSS 73,832. Chromium export profile-submit, setup, session, calendar and appointment history passed 53 cases. Matrix passed 29 routes × 11 sizes. Four additional mobile form cases passed. axe-core 4.14.1 at 390 × 844 found no violations on six selected states after correcting the date trigger. No full WCAG claim. Firefox and WebKit each passed four final picker tests, eight preceding account and setup retests, and 32 focused tests on an earlier build. Do not sum overlapping checks.

Earlier Chromium run passed 354, skipped one development case and failed seven. Four target crashes and a skeleton timeout passed separately. Two publication failures were corrected and retested. The complete repeat did not finish before environment loss. Hosted run 50591349182 had four failures, runner ID zero and zero visible steps. Cause unknown. No checks disabled. A local reverse patch rehearsal recovered the original web tree byte-for-byte before reapplying the changes. Roll back through reviewed Git reverts on dev and repeat export verification. No database changes.

Lab run on 985e7aa used five synthetic fresh/reload pairs per journey and fourfold CPU slowdown with concurrent tests. Median LCP ms fresh/reload was discovery 276/264, profile 2620/1272, booking 1756/784, Today 584/508, calendar 1828/1056, setup 2436/1168. Maximum 3244. Discovery maximum observed windowed shift 0.1091. No field or INP inference. The restart lost raw samples. lab.tsv and route-bytes.tsv retain earlier samples. Rerun on an idle executor.

## 110d462 · Payment history and entitlement

Node 24.24.0, TypeScript 5.9.3, pre-existing local dependencies. Typecheck and 124 unit tests passed. Next webpack static build, prepare-export and verify-export passed for all 29 routes with unchanged limits (JS gzip 1,790,164 bytes, CSS gzip 73,833). An initial symlink-based build exceeded pricing by 95 bytes. Rebuilt with dependencies local to web. Chromium 158 export fixtures passed 163 cases with one existing development-only skip across booking-funds-recovery, money, read-identity, provider-today-agenda-redesign, public-experience-redesign, public-customer-menu-redesign, customer-booking, payment-polling, provider-receipt, subscription-status, provider-today-redesign, tenant-sites, pro-commerce, calendar and refinement. Initial tenant link expectation corrected before the final run. No real payment, real API, full cross-engine suite or production deployment.

## b837cee · Private media

TypeScript passed. 124 unit tests passed. Webpack static export and verification passed on 29 routes with unchanged budgets (1,791,152 JS and 73,833 CSS aggregate gzip bytes). Chromium 158 passed all 58 selected export cases across custom-booking, custom-request-media, customer-booking, read-identity and mobile-cross-role-journey. The old cross-role scenario timed out on outdated UI assumptions. Updated the salon opt-in, heading, date selector and payment-free proposal flow, retained concurrent 200/409 conflict recovery and added another customer's denied attachment read in the fixture. No live API, real payment or production deployment.

## 20 December 2026 · Export verification

Reconstructed web workspace with cached dependencies, TypeScript noEmit, Node tests and Next webpack static export. Playwright used a local Chromium executable and mocked APIs. Counts below describe separate, overlapping runs and must not be added as unique coverage.

- f58e8db · 95 selected checks passed, including session restoration, theme and Today checks.
- 37dfa21 · 51 passed, including VisualViewport fallback and boundaries at 640/641 and 760/761. Keyboard and rotation were simulated.
- c29ed87 · 84 and 73 passed in separate selections. Ten notification hints reconcile together. The measured provider journey now reads workspace once instead of twice. The layout probe resizes each of 29 shells across 15 sizes (435 combinations), without proving authenticated fresh navigation at each size.
- 7faab47 · 62 passed plus three focused cases for unpublished and unknown profiles, 320px reflow, archived media, keyboard focus restoration and no write on gallery use.
- b2bac29 · 126 Node tests passed, TypeScript passed and all 29 routes passed existing budgets including the configured tolerance. Export totals were 1,797,372 JS and 74,017 CSS bytes gzip. The first Chromium selection had 116 passes, one dev-only skip and one failure because the mock request list lacked its owner proof. Added ownership to the positive fixture and a separate missing-proof regression. All 31 offline and identity checks then passed. Production ownership checks were unchanged.

No live backend, real account, physical BFCache, hardware keyboard, screen reader or cross-engine verification in this checkpoint. Confirm the request list sends the owner header in integration. Without proof the private offline preview is deliberately unavailable. Profile data alone does not establish exact offline subscription expiry.

## 20 December 2026 · Booking recovery and provider operations

Separate Chromium runs on static exports with mocked APIs overlap. No live writes were used.

- e416518 passed 35 booking and 9 media/funds checks including an empty result, double submission and a mismatched business followed by a throttled retry.
- 28d130f passed 68 selected checks including a clock-driven deadline while open and three-page request navigation.
- 7c095e4 passed 55 calendar and layout checks. Keyboard selection at 320px with 125% root font and 1280px opened the correct five-minute interval and restored focus without a write.
- 4a03288 passed 20 checks including 126 contacts, a repeated index on batch two, the original retry key and reviewing issue 26. The Go import handler was inspected for the per-item response contract.
- ccf072f passed 50 checks after correcting a checkbox locator. The initial discovery build exceeded the allowed ceiling by one byte. Final discovery gzip JS was 164,443 bytes against 162,400 plus the existing 2,048 tolerance. Final export passed all 29 routes with 1,800,760 JS and 74,172 CSS bytes gzip. TypeScript and all 126 Node tests passed.

Still required are live contract and concurrency tests, device testing, other browser engines and performance measurements.

## 21 December 2026 · b39239a on ea76f86

### Scope and repeatability

All 486 baseline web blobs were checked against the GitHub tree. Node 24.24.0 and pre-existing local dependencies were used. A clean immutable install is still outstanding. From web, run npm run typecheck, npm test, npm run build and npm run verify. Run playwright test -c playwright.release.config.ts --workers=4 on the export. For the timing study use playwright test -c playwright.lab.config.ts separately with its single worker.

- TypeScript and 132 unit tests passed. Next 16.5.0 webpack export and all 29 route budgets passed. Contract verification checked 189 implemented operations and 45 planned groups.
- Chromium release run passed 471 of 472 tests. The one skip covers development effect replay. This includes 29 reflow tests at 15 sizes (435 geometry probes), 4 offline worker cases, and one mobile provider and two-customer journey with intercepted HTTP. The worker fixture serves static files on loopback. Account, username, portfolio, group recovery and booking assertions were independently rerun and passed. Do not add these repeats to the total.
- A separate local axe-core 4.14.0 probe at 360×800 returned zero violations for the WCAG 2.0 and 2.1 A/AA tags on discovery, profile, booking, setup, calendar, clients, unsubscribe, anonymous login and landing fixtures. This covers one rendered state per route. No assistive technology session was performed.
- Applied the reverse web diff in a temporary checkout. All five added web files disappeared and all 486 baseline blob hashes matched. Hosted rollback, persistence across a service worker downgrade and data migration remain untested.

### Shipping size

|Gzip bytes|Local baseline|Current|Change|
|---|---:|---:|---:|
|All JS|1,800,767|1,804,329|+3,562|
|All CSS|74,172|74,224|+52|
|Discovery JS|164,445|164,166|−279|
|Business JS|181,122|181,039|−83|
|Setup JS|187,006|186,830|−176|

Both measurements use dependencies located directly inside web. Module paths from a symlinked dependency tree affected the earlier comparison. Existing thresholds and 2,048-byte tolerance are unchanged. Setup has 218 bytes of JS headroom and discovery has 282. Further shared code changes require measurement.

### Mobile lab

Five fresh contexts and five same-tab reloads per journey, Chromium with fourfold CPU throttling, DPR 2, 390×844, HTTP interception and no HTTP cache. The table reports synthetic LCP in milliseconds and maximum windowed layout shift. These samples do not establish device performance, user behavior or production percentiles.

|Journey|Fresh median|Reload median|Maximum LCP|Maximum shift|
|---|---:|---:|---:|---:|
|Discovery|220|100|460|0.0000|
|Profile|732|428|872|0.0714|
|Booking|556|272|608|0.0000|
|Today|208|216|284|0.0337|
|Calendar|604|368|680|0.0000|
|Setup|652|388|680|0.0000|

Firefox, WebKit and physical device checks remain open for this revision. No live payment, OTP, SMS, storage permission or server concurrency test ran. Manual tattoo appointments without a service remain dependent on the API. See RESUME.md for the next sequence.
