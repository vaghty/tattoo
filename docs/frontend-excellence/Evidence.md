# Evidence, limitations and handoff

For independently repeated build, budget and Chromium checks at the newer dev tree, see [Revalidation d539baf3](Revalidation-d539baf3.md). The figures below describe the historical audit revision.

Audited integration commit: [dd696300e61e37123a6b450de2b96c8ca667c846](https://github.com/vaghty/tattoo/commit/dd696300e61e37123a6b450de2b96c8ca667c846). Node 24.24.0, installed locked Yarn 4.18.0 tree from the matching dependency manifest/lock (not a fresh dependency download), Chromium 152.0.7977.0 fallback for local Playwright, synthetic Persian/Tehran test data only. Remote heads and compare fetched via GitHub. No production or backend app server started. Offline tests used a loopback file/fixture server by design, not an actual app.

## Fresh run results

| Scope | Result | Interpretation |
|---|---|---|
| Web unit | yarn test: **110 passed**, zero failed | Test evidence only, not a feature-completeness count. |
| Build and types | yarn build and yarn typecheck succeeded; 29 static shells; service worker revision 12673cfd80157e0ce819 | Production-format artifact in isolated worktree; not deployed. |
| Contract / export check | yarn verify: API contract check passed (189 operations); **export budget check failed** on setup | Setup 187,095 gzip bytes versus 187,048 permitted. An audit-only diagnostic preserving all other assertions found services 187,092 (+44) and hours 187,094 (+46) against the same ceiling. Do not raise the budget or describe it as a pass. Across the entire static output there are 1,802,218 gzip JS bytes and 73,127 CSS bytes; visitors do not load all assets. |
| Layout smoke | **93 Chromium samples**, 29 shells plus one intercepted /business/@audit/ alias; all 11 requested width × height pairs on selected routes, all shells at 390×844; three reduced-motion samples | All 93 returned an HTML shell with HTTP 200 and no horizontal document overflow at sample time. The bare /business/ shell without a tenant identifier showed the generic in-page error; the /business/@audit/ fixture rendered the profile. No uncaught Playwright pageerror was recorded. Requests were locally intercepted, and protected paths used a synthetic no-session fixture. This does not certify authenticated layouts, keyboard or nested scrolling. [Per-sample records](viewport-probe.tsv). |
| Selected tracked Chromium interactions | **33 passed, 2 failed** after configuring the fallback executable | Provider enrollment, profile-submit, Studio editor, provider navigation, public and customer booking scenarios. Includes passing schedule-v1 direct confirmation with no finance in the mock, and passing setup blur/reload persistence and one explicit POST. Older checkout cases are historical fixture behavior, not proposed payment functionality. |
| Two tracked failures | One-click first-slot/OTP tests at 320px and 768px fail on stale Persian copy at customer-booking.spec.ts:252 | Heading focus and new copy («این زمان تا تأیید نهایی رزرو نمی‌شود») were present. In an untracked test copy changing only that expected string, both passed including the unchanged absence-of-booking/payment network assertions. Tracked suite remains red at the audited SHA; this is test/copy drift, not evidence that OTP charged or booked. The unmerged release branch already contains the corrected assertion; rerun it after integration. |
| Setup navigation side-effect | **2/2 temporary reproductions**, recorded as defect evidence, not acceptance passes | At 390×844, seed a scoped same-tab modified draft on a valid salon workspace, load /provider/setup/ directly onto Publish; assert zero POST before action. Click either checklist Edit control; each independent test observes exactly **one workspace POST** containing draft data. This reproduces the navigation write without any backend. See setup.tsx:157 and :98–112; fix via FE-P01-001. |
| Offline shell | **4/4 passed** on the same rebuilt export, including synthetic service-worker update and draft survival | Does not establish authenticated entitlement expiry, true production-to-target upgrade or cross-account private cache behavior. |

The initial unmodified Playwright runner did not locate its bundled Chromium; the completed runs supplied the fallback executable via an external temporary config, with no app changes. Physical Android Chrome/iOS Safari, Firefox/WebKit, keyboard and device-pixel-density matrix, assistive technology and field performance are not verified. Keyboard interactions inside specific Chromium suites are not device keyboard proof. No Lighthouse, production telemetry, controlled throttle/CPU measurements, user interviews, live call/charge, or vendor validation.

## Screen observations (390×844, static fixture)

- [Landing](screens/landing-390.png): calm existing brand, typography and photography are assets worth retaining. The copy immediately reads salon-only, and the prominent free-page offer conflicts with the typed subscription path unless explicitly made true by approved policy.
- [Empty salon profile](screens/salon-empty-390.png): identity and warm palette read clearly. In this empty fixture the top mentions no services while the portfolio pane recommends opening Services; the tabs and boxed counts reinforce navigation without giving the user a meaningful next action. Proposed replacement: one coherent state and real next action, not an extra panel.
- [Provider login](screens/provider-login-390.png): one visually clear OTP action, but heading and prose say barber, not studio or general provider. Use neutral copy before identity/type is known, preserve native telephone behavior and clearly state when OTP is pending.

## How to resume manual coverage

Static import diagnostic: 248 non-test JavaScript/TypeScript nodes, 787 resolved local static import/export edges, 127 explicit client directives, no cycle found in that restricted graph. This omits dynamic imports and runtime effect dependencies, and a client directive count is not end-user JS weight.

[coverage.tsv](coverage.tsv) distinguishes **66 files with targeted human source review (16.0% of 413)**, **29 route entries mapped** and **318 files mechanically scanned only**. Together, 95 text paths (23.0%) received targeted review or route-entry mapping. Neither label means every branch was inspected line by line. Another 61 were inventoried only (60 assets and the lockfile). This conservative union credits only individually listed paths, not every file fetched by parallel workstreams. For completion, start with mechanically-only feature components: marketing, reviews, offers, secondary provider history/reporting, notification variants and tests. Convert rows to source-reviewed only after mapping inputs/transitions, dependencies, all relevant states, screenshots or reason blocked, finding IDs and verification tasks. Then run the missing browser/device and accessibility matrix. Resume on current integration, compare any release branch first, and do not duplicate Studio actor-scope or stale-form changes merely because they were missing on the audit base.

## Reproduction anchors and exit criteria

Use package scripts at repo root or from web; never start the full app as an agent. Export fixture runner should point to the current web/out and explicitly install/select its browser. Check both route-level and independent per-endpoint writes in captured mocks. Screen reader, color contrast, field performance and consented task testing require their own evidence. This branch is a documentation checkpoint with an actionable implementation roadmap, **not an exhaustive semantic audit or a release sign-off**.

[Roadmap](Vaghty-Frontend-Roadmap.md) · [Routes](Routes-and-Journeys.md) · [Cards](Implementation-Cards.md) · [Coverage](coverage.tsv)


### Repeat the checklist reproduction

Use the repository premiumFixture helper with a synthetic salon workspace that has a valid service and hours, and an isolated browser context with service workers blocked. Preload a different valid name in the matching scoped draft for the fixture actor and workspace version. Replace the provider workspace handler with a recording mock returning the same current workspace on reads and a new version on writes. Enter /provider/setup/, wait for Publish and the draft name, and confirm zero POST. In separate sessions click Edit Details and Edit Services. At the audit SHA each generated a POST containing the draft. The corrective regression should assert zero writes, preservation of the draft, and one write only when the chosen step is submitted. The repro is not a request against a live site.


## Continuation checkpoint (19 December 2026)

[Continuation-2026-12-19.md](Continuation-2026-12-19.md) independently verifies the unchanged audited dev SHA, adds 21 targeted source reviews and records current failed CI run metadata. Updated coverage is 87 targeted, 29 route-mapped, 297 structural-only and 61 inventory-only; original counts above refer to the prior checkpoint. No additional browser tests or measurements were run. The roadmap and cards now include 41 proposed tasks.
