# Frontend rendering and loading audit

MVP changes preserve the static export, Persian/RTL visual language, and separate provider/customer session gates. No protected API responses are stored in service-worker caches or persisted by these UI changes.

| Surface | Finding | Implemented change |
| --- | --- | --- |
| Landing and signed-out home | Interactive demo imports animation, dialogs, and mock booking logic before the visitor reaches it | Small viewport observer imports the demo within 200px of visibility; 650px placeholder reserves the demonstration area. Static marketing copy remains server-rendered. |
| Public business | Imported the provider shell merely for date formatting; Discover shared the same module and its auth-bearing app shell | Framework-free shared date formatters, separate Discover component. No profile/session reads added to the public page. |
| Public profile media | Native images lacked decoding hints; stories downloaded eagerly | Avatar dimensions; asynchronous decoding and lazy story/grid images. Existing square image layout reserves grid space. Media request legitimately depends on resolved business ID, so that dependency remains sequential. |
| Discover | Text-only initial wait | Accessible list skeleton; existing results remain during subsequent fetches. |
| Provider routes (home, calendar, clients, profile, setup, services, hours) | Authentication/workspace gate had text-only initial loading | Shared geometry skeleton in the existing privacy gate. Authenticated content still hides during session revalidation. Setup/services/hours continue to use their existing draft/version state; no global draft cache. |
| Provider calendar | Every same-date refresh erased both calendar and statistics | Retain same-date data until successful replacement. Changing date clears old data, and errors stay visible. Existing request generation guard rejects older responses. |
| Provider profile and clients | Text-only content waits | First-load media/list skeleton; loaded content stays present during subsequent refreshes. |
| Account and customer checkout | Text-only waits during protected data reads | Form skeletons respecting current session gates; receipt/customer privacy guards remain intact. |
| Login | Small synchronous form, countdown and explicit mutation pending text | Existing state retained: skeletons are for data geometry, not replacements for usable OTP controls. |
| Home realtime | Bursts of invalidations caused repeated refetches; every live poll also refetched notification history | Coalesce invalidations for 150ms. Retain bounded single-flight plus one queued refresh. While SSE is live, 30-second clock/stat refresh reads home only; inbox follows invalidations. Poll fallback continues refreshing both and reconnect triggers recovery. Hidden/offline pages do not poll. |
| Notification inbox | First-load text and repeated invalidation refresh | Shared accessible skeleton; prior inbox data remains while fetching; home scheduler reduces unrelated history fetches. |

Skeletons expose one polite status and `aria-busy`, hide decorative bars from assistive technology, animate opacity only, and disable animation under reduced-motion preferences. No invented appointment/stat values appear while loading.

Shared Tehran date/time formatter instances avoid rebuilding ICU formatters for every appointment render. Money behavior was intentionally preserved in the shared extraction.

## Validation

`yarn --cwd web typecheck` passes. Added browser checks in `web/e2e/home.spec.ts` verify invalidation burst coalescing, retained totals during slow refresh, loading geometry, reduced motion, and transition from protected skeleton to authenticated home. Run browser tests against the final export with `PLAYWRIGHT_EXPORT=1` and the existing-server config; no application server is needed for that mode.

Real device/network performance remains dependent on production media sizes, actual payloads, and traffic. This change does not claim a measured Core Web Vitals improvement or a new capacity number. Capture production p75 LCP/INP/CLS before expanding scope to image derivatives, virtualization, or additional client cache libraries.

## Phase 0 — measurement harness (2026-10-03)

Phase 0 adds two regression gates. It changes no product behavior, so shipped
bytes stay at the baseline recorded below; every later phase must lower the
numbers here and ratchet both gates down in the same commit.

- `web/scripts/verify-export.mjs` now fails when any route's initial JS (gzip,
  module scripts only, `polyfills-*` excluded because module-capable browsers
  never fetch it), CSS (gzip), or HTML (gzip) exceeds the ceiling in
  `web/perf-budgets.json` plus its 2 048-byte tolerance. It also fails when the
  budget file and the verified route list disagree.
- `web/e2e/perf.spec.ts` (export mode, no app server) asserts LCP, CLS, long
  task count, raw script bytes, and that every declared module script actually
  loads. Two checks are `fixme` until their phase lands: "root hero visible
  without JavaScript" (T1.1) and "demo chunk absent from first load" (T3.1).

Commands:

```sh
cd web && node scripts/verify-export.mjs
cd web && PLAYWRIGHT_EXPORT=1 yarn playwright test --config playwright.existing.config.ts perf.spec.ts
```

Measured baseline, 2026-10-03 (clean build of commit `5883af0`, Chromium
headless). The first measurement pass ran against a stale `out/`; these
numbers were re-taken after `yarn build`:

| Route | JS gzip | CSS gzip | HTML gzip |
| --- | ---: | ---: | ---: |
| `/` | 239 178 | 19 072 | 10 327 |
| `/landing/` | 218 211 | 15 920 | 15 037 |
| `/booking/` | 154 492 | 15 920 | 2 245 |
| `/login/` | 150 041 | 15 920 | 2 206 |
| `/account/`, `/provider/account/` | 149 884 | 15 920 | 2 358 / 2 413 |
| `/provider/` | 175 153 | 19 072 | 2 977 |
| `/provider/setup/` | 171 845 | 15 920 | 2 972 |
| `/provider/calendar/` | 172 015 | 15 920 | 2 943 |
| `/provider/clients/` | 169 111 | 15 920 | 2 936 |
| `/provider/services/` | 171 846 | 15 920 | 2 999 |
| `/provider/hours/` | 171 845 | 15 920 | 3 001 |
| `/provider/profile/` | 171 814 | 15 920 | 2 937 |
| `/business/` | 166 394 | 15 920 | 2 404 |
| `/discover/` | 148 914 | 15 920 | 2 531 |

Browser run (logged by `perf.spec.ts`; ceilings currently 1 500 ms LCP /
0.05 CLS / 8 long tasks / 1 000 000 raw script bytes on `/landing/` and
2 000 ms / 0.05 / 6 / 1 050 000 on `/`):

```text
/landing/ metrics {"lcp":188,"cls":0.0106,"longTasks":2,"scriptBytes":904274,"fontBytes":93508,"scripts":13}
/ metrics {"lcp":552,"cls":0.0105,"longTasks":1,"scriptBytes":942120,"fontBytes":93508,"scripts":15}
```

`scriptBytes` counts raw (uncompressed) response bodies, including the Next
router's prefetch of `/login/` after the session probe returns 401; `fontBytes`
is both Vazirmatn and Lalezar fetched on first load. LCP/CLS here are
fast-machine, no-throttle regression numbers, not field p75; production p75
still needs the T10.3 device pass. The baseline still confirms the plan's root
causes: `/` and `/landing/` ship essentially the same ~220–240 KB JS graph,
chunk `745-*.js` carries the full `radix-ui` barrel (Avatar, Checkbox,
Collapsible, DropdownMenu, Progress, ScrollArea, Select, Switch, Tabs,
Tooltip) into it, and `/` paints the provider shell before the hero
(hero-visible-with-JS-disabled already passes on `/landing/` and is gated for
`/` behind T1.1). Chunk names changed between builds; identify the barrel by
its contents, not by the old `923` hash.


## Provider setup controls — 2026-10-03

The requested provider onboarding adds accessible duration/time selectors, a
deposit slider, schedule templates, a username step, and a shared Persian date
picker. The Persian calendar and popup load on first interaction. Service and
hours editors and Radix Select are separate dynamic chunks. Control CSS is
scoped to routes using these controls, not the global layout.

An initial eager implementation measured 206,022 gzip JS bytes for setup and
183,168 for booking. Splitting controls reduced these to 178,041 and 160,681
respectively in the final build. Calendar fell from 197,445 to 176,445. This
is an initial-asset measurement, not field latency or total interaction cost.

The existing per-route budgets predate the new controls and the concurrent
uncommitted session/performance work. Webpack shared chunk repartitioning also
changes unrelated route totals; these deltas are not attributed solely to the
setup changes. The following measured limits are deliberately rebaselined for
this feature integration. The 2,048-byte tolerance, route coverage, unused-Radix
checks and export checks remain unchanged. No blanket tolerance increase.

| Route | Metric (gzip bytes) | Previous budget | Integrated measurement / new budget |
|---|---|---:|---:|
| `/landing/` | `js_gz` | 142,163 | 144,928 |
| `/booking/` | `js_gz` | 154,074 | 160,681 |
| `/booking/` | `css_gz` | 15,920 | 18,207 |
| `/login/` | `js_gz` | 150,009 | 154,018 |
| `/account/` | `js_gz` | 149,833 | 153,742 |
| `/provider/account/` | `js_gz` | 149,833 | 153,742 |
| `/provider/` | `js_gz` | 174,160 | 177,053 |
| `/provider/setup/` | `js_gz` | 170,997 | 178,041 |
| `/provider/setup/` | `css_gz` | 15,920 | 18,207 |
| `/provider/calendar/` | `js_gz` | 171,218 | 176,445 |
| `/provider/calendar/` | `css_gz` | 15,920 | 18,207 |
| `/provider/clients/` | `js_gz` | 168,187 | 172,855 |
| `/provider/services/` | `js_gz` | 170,998 | 178,041 |
| `/provider/services/` | `css_gz` | 15,920 | 18,207 |
| `/provider/hours/` | `js_gz` | 170,998 | 178,041 |
| `/provider/hours/` | `css_gz` | 15,920 | 18,207 |
| `/provider/profile/` | `js_gz` | 170,961 | 174,751 |
| `/business/` | `js_gz` | 165,693 | 172,222 |
| `/discover/` | `js_gz` | 148,853 | 154,690 |

## Shared recovery/loading refinement — 2026-10-08

The new global offline indicator, route error boundary, command offline check,
configurable loading primitives and request recovery add about 2–4 KiB gzip to
most initial route graphs compared with the previous measurement. This is an
explicit feature-cost decision, not a performance improvement claim. An initial
implementation accidentally imported class-merging/button utilities into public
fallbacks (+14 KiB on landing); those dependencies were removed from those paths.
The final landing graph is approximately 148 KiB gzip rather than 145 KiB.

Update only the measured JS ceilings in `perf-budgets.json` for these features;
retain the existing 2,048-byte tolerance and CSS/HTML ceilings. Browser LCP/CLS,
raw-script ceilings, unused-primitive checks and lazy push guards remain enforced.
Thinking Orbs is removed entirely; no replacement canvas or animation package is
added. Skeletons announce a polite status; busy is applied to retained content,
not to the status node itself, to avoid suppressing announcements.

### Mobile entry availability from Iran

Run `node web/scripts/check-mobile-entry.mjs https://vaghty.com` on an Iranian connection with the web package dependencies and Playwright Chromium installed. Set `CHROMIUM_PATH` to use a system Chromium. Each invocation starts a fresh anonymous browser, connects directly, checks both session responses and waits up to 30 seconds for the primary sign-in link. It prints one JSON sample with the negotiated navigation protocol, time to first byte, completed static bytes and pending script count. Exit status 1 signals an unsuccessful sample.

For a 99% mobile entry target, sample every five minutes over a rolling 30 days on each monitored carrier. Count a sample as successful only when `usable` is true. Record missing probes separately and report coverage. At full coverage, 8,640 samples allow at most 86 failures per carrier. Booking completion, payment and authenticated workspace availability need their own measurements.

On 2026-11-28, the direct, proxy-free host check of the deployed homepage saw an HTTP/2 first byte in 1.00 s. At 30.07 s all ten startup scripts were pending and neither session read had started. Separate HTTP/2 requests for the ten scripts and three stylesheets all returned 200, transferring 151,144 and 19,203 bytes respectively. Disabling QUIC alone reproduced the stall. A diagnostic run restricted to HTTP/1.1 made the primary action usable in 10.43 s. Forcing QUIC failed before the document arrived. These samples cover one network path.

On the local candidate, Chromium at 320 px, 4× CPU slowdown, 180 ms latency and 160 KiB/s downloaded 169,807 bytes of JavaScript and CSS with gzip and 154,396 bytes with Brotli. Both runs reached the sign-in action. This is a 9.1% transfer saving on the same build. The production carrier timings require a new sample after deployment.
