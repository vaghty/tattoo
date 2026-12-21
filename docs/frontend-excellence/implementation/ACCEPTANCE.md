# Frontend acceptance record · 21 December 2026

Application revision [37f358d](https://github.com/vaghty/tattoo/commit/37f358de9125b7dfd77d733688833d5fea76d5a0) and test tooling [b924156](https://github.com/vaghty/tattoo/commit/b92415605f6b601e20d77ac6a74c4cb37b22805d). Baseline 663f814. The production application did not change between these two commits. See [TASKS](TASKS.md) for priorities and dependencies.

## Evidence

|Layer|Result|Scope|
|---|---|---|
|Source|493 baseline blobs matched GitHub|Pinned web tree reconstructed from coverage.tsv plus the d539baf → 663f814 delta. The contract and generator were fetched from the same head.|
|Install|Yarn 4.18.0 immutable and immutable-cache passed|Empty node_modules, prepopulated package cache, network disabled. Four Firebase compat peer warnings about app-types. Build scripts disabled for protobufjs and Firebase util.|
|Build|Next.js 16.5.0 webpack production export and TypeScript passed|Node 24.24.0. Shell revision ddfaf8c127567b1259b3.|
|Unit|136 passed|Includes malformed session data, dropped responses, contact byte and row boundaries, and missing or expired entitlement.|
|Contract and size|189 operations and 29 route budgets passed|Existing thresholds unchanged. See [route comparison](release-routes.tsv).|
|Chromium|538 passed, 1 development-only case skipped|59 spec files. Includes 29 shell probes at 15 widths each. Parameterized checks are included in this count. APIs intercepted, worker fixtures use loopback.|
|Development replay|1 passed|Separate local Next dev process with webpack, synthetic profile. Local executable paths substituted for yarn next and the default browser.|
|Firefox and WebKit|46 passed in each engine|Selected scenarios across 11 specs. Includes role changes, draft conflicts, publishing, private attachment failure, contact recovery, focus and narrow viewports.|
|OTP privacy follow-up|8 passed|Re-ran the OTP file after adding console and Storage assertions. Overlaps the release suite.|
|Local reversal|493 of 493 baseline hashes restored|Reversed the complete web diff in a scratch copy. The added runner was removed. Hosted rollback remains open.|

The initial Chromium run exposed a 21 px return-position discrepancy. Restoration now waits for a layout frame and font readiness and yields to user input. The original 4 px assertion passed. Studio grid overflow with 200% root text was 140 px at 320 and 71 px at 390. Flexible tracks and wrapping time inputs passed the 1 px bound. WebKit exposed invalid PNG fixtures and interception of blob URLs. Fixtures now use a valid PNG, allow blob requests and verify URL revocation. An obsolete avatar test expected a second Continue after a preconfigured salon had reached its checklist. It now checks one workspace write and unpublished state before the explicit publication.

## Reproduction

From web with the pinned Yarn and installed Playwright engines, run the following in sequence. Set PLAYWRIGHT_CHROMIUM_EXECUTABLE_PATH only if using a system Chromium. The runner clears that override for other engines. Use --list to inspect discovery without building. The release run used six Chromium workers, cross-engine checks used three each, and lab checks used one. The runner defaults to the configuration's worker count.

```sh
yarn install --immutable
node scripts/check-release.mjs release
node scripts/check-release.mjs firefox
node scripts/check-release.mjs webkit
node scripts/check-release.mjs lab
yarn playwright test -c playwright.dev.config.ts -g 'development effect replay'
```

The runner combines the package commands and Playwright configurations. For this checkpoint the package commands and suites ran individually. The runner was also checked in list mode and executed for the lab. Browser SHA-256 values follow.

|Executable|SHA-256|
|---|---|
|Chromium|78af8b346e62fd075f14f898754c867a217302095cac0efb5560f9307aff3121|
|Firefox 1538|8d314974ef7412dfbfaf76a9557fc0f45ae4f72558e81d87385f6941cd7fec6e|
|WebKit 2336 GTK MiniBrowser|52fa54d6776076509495a9b1a9a2958db05dbf43c4b72694120e217d3f7132af|

## Scoped acceptance

|Task|Evidence|
|---|---|
|P01-001|profile-submit covers local checklist navigation and explicit saves at 320, 390 and 1440.|
|P01-002|profile-draft, profile-submit, custom-booking and otp-experience cover tab reload, blocked storage, identity changes, expiry, logout, discard, private file exclusion and OTP handling.|
|P01-003|studio-form covers lost committed write, unresolved readback, same-key retry after reload, stale revision, retained edits and rejected payload. Storage is tab-local and scoped by provider, workspace and base version. Pending recovery is limited to 30 minutes.|
|P01-004|provider-controls-redesign exercises Enter, Space, forced pointer, repeated submit, Escape, reduced motion and focus fallback after opener removal.|
|P07-004|contact-import covers denied picker, malformed input, exact 5 MiB and one extra byte, 10,001 records, mixed digits, duplicates, malformed second batch, stable retry key and search focus. Server atomicity remains an integration check.|
|P09-001|Route comparison, provider tab scroll restoration, service revision conflict and delayed catalogue checks. Setup has 153 gzip bytes of headroom including the existing tolerance.|
|P09-002|Five fresh and five reload samples per journey. See [lab measurements](release-lab.tsv) and the separate field measurement policy below.|

## Performance and privacy

|Journey|Fresh median LCP (ms)|Reload median LCP (ms)|Max LCP (ms)|Max windowed shift|
|---|---:|---:|---:|---:|
|discovery|172|132|220|0.0000|
|profile|1008|704|1748|0.0717|
|booking|740|528|912|0.0001|
|today|216|240|296|0.0338|
|calendar|732|508|828|0.0000|
|setup|836|516|1220|0.0000|


The lab uses intercepted responses, 390 × 844, DPR 2 and fourfold CPU throttling. HTTP caching is disabled. Reload preserves tab state. The measurements do not estimate production p75 or real interaction latency. Preserve reserved image dimensions and responsive sources. Prioritize only measured above-fold imagery. Recheck all budgets after shared code changes.

Field collection remains disabled. After privacy review and consent, aggregate LCP, INP and CLS separately by route class, device class and business type. Report p75, sample count, collection window and missing coverage. Suppress sparse segments. Exclude raw URLs, queries, identifiers, private payloads, phone numbers and free text. Treat unmeasured segments as unknown.

## Remaining acceptance work

These are the 40 open tasks. Retain all original acceptance criteria when executing the next check. A fixture result cannot establish an API permission, a device result or a usability outcome.

|ID|Next check or change|
|---|---|
|P00-001|Reproduce the export independently in CI and publish separate API, DB, device and staging outcomes.|
|P02-001|Complete the explicit booking state model and exercise interrupted navigation and reload at each transition.|
|P02-002|Trace read owners and invalidation during concurrent changes, cancellation and repeated focus.|
|P02-003|Compare module graph and selectors across route splits and verify cycle and behavior parity.|
|P02-004|Extend recovery beyond offer actions and studio publication. Confirm server key retention and readback. Test all callers including calendar and editor actor switches. Never persist signed quotes or private uploads.|
|P02-005|Record both build advisory dispositions and repeat output and motion comparisons before dependency changes.|
|P02-006|Check consumer and bundle parity for unused import candidates, including conditional dialogs.|
|P03-001|Check computed token ownership across import orders, themes, contrast and focus states.|
|P03-002|Verify old published questions remain public after a rejected edit. Review long forms, next-step visibility and focus with enlarged text.|
|P03-003|Test next-action recognition on crowded and empty days with actual providers.|
|P04-001|Finish direct and tenant URL navigation parity including Back and forbidden-tab first paint.|
|P04-002|Exercise physical keyboards, safe areas, orientation and zoom on iOS and Android.|
|P04-003|Test history gestures, interrupted scroll restoration, shorter result sets and blocked storage on devices.|
|P05-001|Check late responses and focus when returning from a failed filter during paging.|
|P05-002|Verify both profile URL forms across all combinations of intake, publication and connectivity.|
|P05-003|Time access to pending offers and confirmed appointments across both roles and large histories.|
|P05-004|Combine deep links, role change, network loss and reopening. Count live announcements.|
|P06-001|Run payment-free direct and negotiated confirmations and legacy readback against an isolated service.|
|P06-002|Check upload expiry and camera interruption on real devices, then retry after a lost response.|
|P06-003|Verify cross-tenant access denial and stale attachment URLs against isolated storage. Client checks only validate receipt identity, content and visibility.|
|P07-001|Resolve the service-ID contract for manual studio appointments. Preserve request navigation until supported.|
|P07-002|Check touch targets and announced free/busy state across enlarged calendar and list interactions.|
|P07-003|Use isolated historical data for refunds, old bookmarks and receipt access without new charges.|
|P07-005|Validate audience membership and policy atomically on the server. Recheck revoked and expired recipients at submit.|
|P08-001|Repeat enrollment and renewal interruptions under actual closed-sales and expiry responses.|
|P08-002|Reconcile concurrent checkout and return against isolated payment state.|
|P08-003|Finish per-editor cancellation, stale version, blocked storage and identity matrix for profile, username and media.|
|P09-003|Exercise stale mixed directories across a worker upgrade and offline return.|
|P09-004|Verify actual BFCache restoration after revocation and interrupted session rotation against an isolated service.|
|P09-005|Measure stream reconnect storms and ordering with duplicate events, offline recovery and actor changes.|
|P09-006|Exercise delayed notification module load and durable unread recovery across navigation.|
|P10-001|Check titles and headings before hydration and with screen readers in each business type.|
|P10-002|Finish bidi caret, Persian dates, digit normalization and half-space search checks across inputs.|
|P10-003|Complete TalkBack and VoiceOver sessions for OTP, errors, focus and zoom.|
|P10-004|Verify initial request token handling in hosting logs and synthetic unsubscribe and return flows.|
|P10-005|Inspect signed-out and pending first paints, tab order and provider access at 200% text.|
|P11-001|Compare five moderated role tasks and before/after screenshots.|
|P11-002|Verify Persian comprehension of submitted, pending and confirmed outcomes and announcement timing.|
|P12-001|Complete API/DB journeys, device matrix and staging rollback including persisted data and worker downgrade.|
|P12-002|Complete privacy and consent review and event redaction sign-off before enabling collection.|
