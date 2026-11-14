# V2-05 — shared relaunch materials

Date: 2026-11-14. Owner: experience. Baseline: `0cb6eabd785aeaa401efaa86a69b969da0cc613c`, with the preexisting dirty checkout preserved. Status: CSS implemented; root build/export and fixture-browser validation pending. This is a local implementation of the proposed identity. Final founder identity/copy and release acceptance remain gates in [decisions.md](decisions.md).

## Owned outcome

`web/app/globals.css` and `web/app/experience.css` now share plum `#6D3B72`, ivory `#FFF9F5`, ink `#2D2530` and sage `#477E75` primitives. Light uses ivory canvas, white cards and plum actions. Dark uses plum-tinted canvas/cards, ivory body text, lighter plum actions and lighter sage support. Existing route CSS inherits the semantic materials. No new dependency, UI flow, component, API, money amount or commercial activation is introduced by this patch.

Changed shared materials include selection, status panels, empty surfaces, setup prompts, portfolio labels, booking footer, overlays and shadows. The provider shell no longer shadows the inherited border token with a light-only literal. Placeholder opacity is 1 so the measured text contrast is retained. The demo message icon uses a logical inline margin for RTL. Focus, control sizes, navigation geometry, safe areas, reduced motion and dialog behavior retain their existing implementation.

Sage is a supporting brand material, not the danger/warning color. White on exact sage is 4.657:1; ivory on exact sage is below 4.5:1. Therefore `support-foreground` is white, and success text uses a darker sage derivative in light mode. Decorative card borders remain subtle; form input boundaries use the stronger `input` token.

## Source audit and remaining overrides

Read `.agent/CONTEXT.md`, `.agent/MEMORY.md`, the V1 README/contract/handoff/verification instructions, `docs/free-wallet-sms.md`, the existing premium implementation record, shared styles, theme setup, Button, and existing appearance/premium browser fixtures. Shared shell/money/admin files already dirty at entry were left untouched.

The imported shared theme does not cover every local literal. Follow-up files were inspected but not edited:

- `web/components/public/business.css`: orange story gradient and the media viewer's separate orange/dark palette.
- `web/components/calendar/schedule.css`: green selection/pattern literals, a subtle orange selected-duration shadow, and connection indicators.
- `web/components/provider/calendar-workspace.css`, `home.css`, `workspace.css`, and `web/components/ui/{time-clock,setup-controls}.css`: several older shadow/indicator literals.
- App metadata/theme-color, manifest/offline document, logos and generated icons retain earlier identity values. Those need a coordinated asset/metadata slice, including physical installed-PWA acceptance.

These are explicit remaining audit items; this card does not claim a complete visual relaunch or full-page accessibility review.

## Verification evidence

`python3 /tmp/barbers-relaunch-v2/experience/check_palette.py` exited 0. It resolves authored light/dark variables and calculates WCAG sRGB relative-luminance ratios. It checks 19 text pairs per theme at >=4.5:1 and 6 input/focus pairs per theme at >=3:1, plus balanced CSS blocks, absence of the old shared orange tokens, removal of the provider border override and retained opaque placeholders. **50 of 50 color pairs pass.**

The lowest light text ratio is 4.657:1 and the lowest light control ratio is 3.146:1. The lowest dark text ratio is 6.909:1 and the lowest dark control ratio is 3.605:1. Selected results:

| Semantic pair | Light | Dark |
|---|---:|---:|
| `foreground` on `background` | 14.181:1 | 16.899:1 |
| `muted-foreground` on `card` | 5.666:1 | 8.234:1 |
| `muted-foreground` on `muted` | 5.039:1 | 7.540:1 |
| `primary-foreground` on `primary` | 7.988:1 | 8.033:1 |
| `support-foreground` on `support` | 4.657:1 | 7.621:1 |
| `success-ink` on `success-bg` | 5.619:1 | 8.636:1 |
| `warning-ink` on `warning-bg` | 6.838:1 | 9.311:1 |
| `danger-ink` on `danger-bg` | 6.471:1 | 9.086:1 |
| `input` on `muted` | 3.146:1 | 3.605:1 |
| `ring` on `card` | 8.337:1 | 8.454:1 |

Full temporary script/output: `/tmp/barbers-relaunch-v2/experience/{check_palette.py,contrast.json}`. This checks authored token pairs, not the browser cascade, images, all local combinations or assistive technology. No screenshot is presented as device evidence.

`git diff --check -- web/app/globals.css web/app/experience.css` exited 0. Native Node/Yarn are absent. Cached frontend image `e2ea31f72538` reports Node 24.22.0 / Yarn 4.18.0 and contains dependencies. Root owns the isolated full build to avoid duplicate work. Required follow-up: build/export, appearance fixtures, premium contrast, and public/provider/booking at 320px and 1280px in both themes. Device/Safari/PWA and founder identity approval remain open.

CSS checksums at this verification point:

- `web/app/globals.css`: `ab9e6d4a2a2fe161b6d7121bd6c42e158fe248d6ac433b8a1c180e8ccec9ad10`
- `web/app/experience.css`: `27017ab2fd270bc354083a9a9aef877b82bdb8ede4cae7710045271deaec2f02`

## Next bounded slice and rollback

Proposed next slice: public landing/pricing and identity assets, after root allocates the files. Rework the salon-first universal appointment message, Basic-only four-term pricing and future-only Pro presentation around the authoritative domain catalogue. Do not advertise an unapproved launch-bonus date/cohort or activate purchase without the connected subscription gate. Include theme-color/manifest/offline and logo review, mobile/desktop RTL, accessible focus and truthful disabled/error states. The remaining calendar/media local literals belong to separately assigned screen slices.

For V2-05, only the two owned CSS paths and this evidence document were edited. Rollback is a scoped reversal of this CSS patch followed by rebuilding the static export; it needs no migration or account/financial changes. Never revert the wider dirty checkout.


## V2-08 pricing — connected read-only slice in progress

Root authorized a bounded pricing slice after V2-05. Owned paths: `web/app/pricing/page.tsx`, `web/components/marketing/{articles.css,frame.tsx,subdomain-benefit.tsx,pricing-catalogue.tsx,plan-interest.tsx,interest-action.tsx}`, the new isolated `web/e2e/pricing-catalogue.spec.ts`, and this record. All source paths were clean before this slice; no preexisting dirty file was assigned or edited.

Pricing now presents one Basic product and four periods from `GET /v1/public/plans`. The client has no local price catalogue: exact integer-Rial strings come from the endpoint and use shared `money()` Toman formatting. Loading, request failure and explicit retry render through existing primitives. Invalid/duplicate/missing terms or unsupported sale/promotion/Pro states show an error rather than invented prices. Every purchase control stays disabled; there is no checkout URL, mutation, payment request or claimed purchase result.

Each proposed launch gift matches its API term's paid-month count. The page expressly says the promotion is inactive and its dates/eligibility remain unannounced. Pro retains the existing explicit interest flow and is clearly future-only and unpurchasable. The older Enterprise offer card is removed. A separate disclosure preserves management of prior Enterprise interest with cancellation only; it cannot register new Enterprise interest. Its existing API/records and idempotent uncertain-command recovery are retained. The disclosure opens on an authenticated return to `?plan=enterprise`, and successful cancellation moves keyboard focus to its acknowledgement. Pricing metadata, FAQ and shared pricing navigation no longer promise free Basic/publication. Basic no longer renders the conditional subdomain benefit. Pro explicitly names future dedicated subdomain and bounded public-page/dashboard customization, without price/date; the not-yet-implemented Basic standard route is not advertised. Promotional SMS stays separate and optional at its existing stated price.

The layout uses semantic materials with four columns on wide screens, two below 1000px and one below 760px; Basic summary and Pro interest stack on mobile. Disabled controls retain readable foregrounds. Server-rendered content contains the product framing while the current catalogue loads after mount, preserving static export.

Source-only checks passed: scoped `git diff --check`, balanced CSS blocks, API-owned prices, no purchase mutation, disabled controls and absence of free-publication language in these owned paths. These are not browser or API acceptance. Root owns the endpoint/schema generation and full build/browser execution; the client imports the generated `PublicPlans` response type, now present in `web/lib/api/contract.ts`. Integration, persistence, entitlements, campaign activation and checkout remain incomplete. No V2-08 completion claim is made.


### V2-08 focused browser coverage (integrated rerun pending)

New isolated test file: `web/e2e/pricing-catalogue.spec.ts`. Four viewport/theme cases (320px and 1280px, light and dark) assert server-owned prices, paid durations, inactive promotion, disabled purchase, future Pro and no purchase writes; they capture screenshots. Other cases cover delayed loading -> API failure -> retry, null/missing/duplicate/negative/unsupported-active catalogue states, explicit Pro interest registration/cancellation, legacy Enterprise cancellation after a lost response with the exact original key/body/CSRF, focus restoration, and an anonymous route to legacy preference management. All records are explicitly synthetic and static exports are intercepted; no server/vendor flow is involved.

Temporary config: `/tmp/barbers-relaunch-v2/experience/pricing.playwright.config.ts`. Copy next to `playwright.existing.config.ts` in root's isolated source snapshot, then run with `PLAYWRIGHT_EXPORT=1` and `PLAYWRIGHT_CHROMIUM_EXECUTABLE=/usr/bin/chromium` if the browser image requires it. It extends the existing config, adds no `webServer`, and selects only this new file. Root owns execution and exact results will be appended after its integrated build. Existing `marketing.spec.ts` has a legacy Enterprise login-label assertion to update from registration to management; this worker has not changed that shared test.


The first root-run pricing snapshot reported 10 passed / 4 failed. The failures were diagnosed as fixture harness issues: explicit `json: null` omitted the expected JSON handling, and network-isolated Chromium reported `navigator.onLine=false`, blocking intercepted preference and authentication-refresh POSTs before they reached fixtures. The anonymous failure context likewise showed the offline refresh rejection, rather than an incorrect authentication error code. Fixtures now provide explicit JSON content type/body for malformed responses and explicitly model an online client for intercepted synthetic flows. Production API/auth code was not changed to hide the failures. Root will rerun after the current source build; the earlier screenshots showing an offline banner do not establish an app connectivity defect.

## Existing-obligation provider receipt routing — implemented, verification pending

Source-confirmed defect: provider notices and `BookingDetails.manage_href` use `/booking/?realm=provider&id=...`, while `BookingJourney` previously always constructed customer authentication and read `/v1/customer/bookings/{id}`. This sent provider obligations into customer receipt/login handling. The backend already provides participant-scoped `GET /v1/provider/bookings/{id}/details` and authenticated `calendar.ics`; the UI did not use them.

Owned follow-up paths: new `web/components/booking/{provider-receipt.tsx,provider-receipt.css}`, narrow realm-dispatch additions in the preexisting dirty `journey.tsx`, new `web/e2e/provider-receipt.spec.ts`, the now-authorized clean shared `web/playwright.existing.config.ts`, and this evidence record. The existing customer journey body and prior dirty work remain untouched. No page route, backend, shared session implementation, generated schema or financial mutation was rewritten.

Explicit provider links mount a provider-only receipt using `useSession('provider')`. It requires an authenticated participant but no workspace/publication fetch, preserving old obligations when new public intake is unavailable. It renders server-owned business, customer, service, Tehran time, status and amounts using generated `BookingDetails` and exact shared `money()` formatting. A link reaches the existing calendar's appointment editor for management/cancellation; the existing private provider ICS endpoint handles calendar download. There is no new cancellation, payment or other booking mutation.

Anonymous/revoked sessions show only a provider login link with the bounded original receipt return. `safe-next.ts` and its existing dirty tests were inspected: they already preserve canonical provider booking IDs, so no edits were necessary. Duplicate/unsupported/empty realm and malformed provider IDs fail before either realm journey mounts. A provider API denial never falls back to customer authentication. Returned customer-realm/foreign-ID payloads are rejected before rendering. Session suspension/account replacement unmounts private content; abort signals and the shared session epoch discard old reads.

There is no existing shared frontend BookingDetails renderer to reuse: the codebase has the generated API type and the customer quote-specific `QuoteDetails` only. The isolated provider view reuses shared booking materials and primitives while leaving quote/hold/checkout logic unchanged.

Focused authored coverage: 16 export-only tests, including 320px light/dark captures; provider reads without workspace/customer calls; customer-cookie presence with provider login required; provider403/404; six invalid realm/ID forms; account switch, revoked session and late prior-actor response; foreign customer payload rejection; and preservation of the default customer receipt API. These synthetic UI cases do not replace real PostgreSQL participant/tenant authorization or live device/vendor acceptance.

Combined temporary config: `/tmp/barbers-relaunch-v2/experience/experience.playwright.config.ts`, copied beside the existing config in root's isolated snapshot. It selects pricing14 + provider16, with no `webServer`. The repository export config also selects both new files for future regression runs. Scoped `git diff --check` passed. Root owns final build/typecheck/browser execution; no application server was started by this worker.


## Provider subscription status — read-only slice implemented, acceptance pending

Authorized owned additions: `web/app/provider/subscription/page.tsx`, `web/components/subscription/{status.tsx,status.css}`, and isolated `web/e2e/subscription-status.spec.ts`. Narrow authorized seams: add the new route to the existing dirty `safe-next.ts` provider allowlist with two assertions in its dirty test (no existing behavior removed), add a provider-only link in the clean shared account menu, add the pricing-page status link, and add the new browser file to the existing export config. Root owns endpoint/schema generation, new-route verifier/performance registration and integration.

The page uses provider authentication directly and reads `GET /v1/provider/subscription`; it never requires workspace/publication or customer authentication. It renders one server-rendered `main`/`h1`, pending/error/retry states, no-business setup guidance, authoritative current effective access and server timestamps, exact Toman order amounts, translated order/grant histories, and explicit successful empty states. No browser-clock expiry rule, quote, payment request, purchase action or commercial activation is added. Policy/internal enum identifiers are not shown to users. Paid order status remains distinct from effective access and pending bonus grants.

Pricing is a normal link and online purchase is explicitly unavailable. The page does not claim that subscription-based public intake enforcement is already active. Authentication suspension, logout/account replacement and failed refresh hide prior history; abort signals and the shared session lifetime discard old responses. The new login return strips arbitrary query/fragment claims and remains forbidden in the customer realm. The generated `ProviderSubscription` type is referenced; root generation is pending at this edit point.

Fourteen focused synthetic export tests are authored: active order/grant histories at320/1280px in light/dark, inactive empty state, no-business guidance without workspace reads, delayed loading -> API error -> retry, four malformed/unsupported responses, customer-cookie denial/provider login return, logout concealment and a late read from the prior account. They assert no purchase/checkout button, no subscription mutation, no customer/workspace requests and no raw policy fields in rendered copy. Temporary runner: `/tmp/barbers-relaunch-v2/experience/subscription.playwright.config.ts`; it extends the existing config without a server. Root owns execution. Parent subscription checkout, capture, grant issuance, approved bonus/refund policy and entitlement integration remain incomplete.


Latest root-run combined pricing/provider result: 24 passed / 6 failed; all14 pricing cases passed after the harness corrections. The six provider failures matched the expected application error text but used an unscoped `getByRole('alert')` that also matched Next's route announcer. Provider and subscription test assertions now scope alerts to `main`. This correction changes tests only; it does not suppress or change production error handling. Provider and subscription reruns remain pending root's final build. See `/tmp/barbers-relaunch-v2/experience/browser-final` for the prior contexts.


Subscription temporal review correction: stored grant `active` is a durable row state, not evidence that its interval contains the current instant. Grant labels now compare their half-open interval with `server_now`: end<=server time is «پایان‌یافته», start>server time is «آغاز نشده», otherwise «فعال». Expired/future rows use the neutral badge rather than an active success badge. Effective access is rejected if its end is missing, invalid or <=server time; active grant rows with missing/invalid/non-positive intervals also fail closed. The earlier no-end wording was removed. No browser clock or expiry worker is used to decide these labels.

Two additional browser cases bring the subscription file to16 tests: one checks past/current/future boundary labels while the browser clock is deliberately set to2040, and another checks six inconsistent effective/grant interval responses (null/equal/past effective end; null start/end and reversed active interval). Source diff and temporal checks pass; root must rebuild this small component change and execute the updated tests. This addresses a real misleading-history defect found in review, distinct from the earlier fixture/locator corrections.


## Repeated export size investigation and source boundary repair

The retained isolated build copied `web/` without the repository root `.gitignore`. Default Tailwind detection therefore saw generated Next/export files during repeated builds. Prior global CSS contained71 utility rules (4025 raw utility bytes,1246 gzip in Python); the affected retained build contained180 rules (12475 raw utility bytes,2635 gzip). Global stylesheet gzip grew from14914 to16781 bytes under the same Python method. The110 extra selectors include escaped `\\u0026_svg` variants, table families and unrelated backdrop/mask utilities. Literal escaped candidates occur in generated `out/pricing/index.html`. They were not introduced by production component classes. Full selector diff: `/tmp/barbers-relaunch-v2/experience/utility-diff.json`.

The lockfile resolves Tailwind4.3.3. Its [official source detection documentation](https://tailwindcss.com/docs/detecting-classes-in-source-files) confirms that default detection starts at the working directory, honors Git ignores, and supports disabling automatic discovery with explicit stylesheet-relative sources. The production Docker build also copies `web/` without the root ignore file. The authorized fix changes `globals.css` to `source(none)` plus explicit app, components and lib sources. Generated exports, Next caches, tests and fixtures are outside that boundary. Standalone public offline HTML supplies its own styles and needs no Tailwind source registration. No class safelist, dependency or performance budget was expanded.

Root owns the clean repeated-build proof and exact Node measurements. CSS reduction is not yet recorded as verified. Separate read-only JS inspection found that the new pricing entry includes all date/weekday helpers from `lib/format.ts` even though it only needs exact money formatting; that incidental graph is a candidate for a small shared pure formatter split if the clean build still exceeds the unchanged JS ceiling. No JS change was made during this investigation.

Boundary patch SHA256, `web/app/globals.css`: `298ca1ac46ecbd64330f5d62c79976191d074490ecef88eb5611bf776e00f527`. Scoped diff check passes; build/browser results remain root-owned.


Root's clean source-boundary build removed about1.8KB of unintended CSS per route, confirming the generated-output diagnosis. Unchanged budgets still reported pricing JS162788 versus160000+2048 (740 bytes over), with small remaining CSS overages. The follow-up optimization extracts the exact existing BigInt formatter to `web/lib/money-format.ts`, re-exports it from `format.ts`, and imports it directly from pricing/subscription so those routes need no unrelated date/weekday initialization. Two unit tests cover exact single-Rial fractions, a value above Number precision, invalid input and the preserved re-export. No formatting or rounding policy changed and no lazy delay was added to evade measurement.

Before deduplicating the palette, a deterministic source check resolved all20 light aliases and proved equality with the authoritative `experience.css` values; its report is `/tmp/barbers-relaunch-v2/experience/palette-dedup-proof.json`. Both styles are synchronous imports of root layout and bundled in initial stylesheets. `globals.css` now retains only its unique `--radius` value while keeping every `@theme` alias; the semantic theme stays in `experience.css`. The50 contrast pairs still pass. Root must confirm the final CSS/JS sizes without budget changes.

Narrow metadata alignment: root title/description now describe salon-first universal appointments and Basic without a free-publication claim. Initial browser chrome, manifest and standalone offline colors match ivory `#FFF9F5` / dark `#1c171e`; offline materials use the shared plum/ink palette. Runtime appearance already derives its chrome color from CSS and was left unchanged. Two additional appearance cases check browser meta colors, manifest copy/colors and both offline themes. Logos/icons/images are unchanged and final founder identity approval remains a release gate. Scoped diff checks pass; root owns fresh unit/build/browser verification.
