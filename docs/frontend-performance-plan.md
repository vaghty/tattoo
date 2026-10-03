# Frontend performance plan — loading, rendering, perceived speed

Status: Phase 0 (measurement harness) complete; implementation starts at Phase 2.
Every number below was
measured on the current `web/out` export (built 2026-10-02, Next 16.3.2, gzip,
legacy `polyfills-*.js` excluded because module-capable browsers never fetch it).
Re-measure after every phase; do not claim improvements that the export script
and the browser checks do not show.

## Scope and non-negotiables

- Keep `output: "export"` (static HTML). No request-time SSR, no middleware,
  no `next/image` optimizer server.
- Never put protected API responses or session data in service-worker caches,
  localStorage, or any persistent store. In-memory, session-scoped caches only.
- Keep realm auth gates, 401 redirect semantics, Origin/CSRF checks, and the
  "hide protected content while the document is hidden" privacy behavior.
- Keep the existing skeleton rules: one polite status, `aria-busy`, no invented
  values, opacity-only animation, reduced-motion support.
- Keep `yarn verify` (generated contract + export route checks) green; add a
  route-level byte budget to it instead of a one-off measurement.
- Do not edit migration `001_foundation.sql`; schema changes are new migrations.
- Do not start app servers for verification (owner preference). Use
  `PLAYWRIGHT_EXPORT=1 yarn playwright test --config playwright.existing.config.ts`.

## Measured baseline

Initial JavaScript per route, gzip, modern browsers (no polyfills):

| Route | JS gzip | Notes |
| --- | --- | --- |
| `/` | 277 KB | provider shell is the server-rendered baseline; landing is behind hydration + 401 |
| `/landing/` | 267 KB | hero is server-rendered; demo graph is in the initial scripts |
| `/provider/` | 169 KB | provider shell + home/notification graph |
| `/provider/calendar/` | 166 KB | |
| `/provider/clients/` | 166 KB | |
| `/provider/setup/` | 166 KB | |
| `/provider/services/`, `/provider/hours/` | 166 KB | |
| `/provider/profile/` | 166 KB | |
| `/login/` | 145 KB | no provider graph, but still the shared radix chunks |
| `/account/`, `/provider/account/` | 145 KB | |
| `/booking/` | 156 KB | |
| `/business/@x`, `/discover/` | 165 KB | |

Other measured facts:

- CSS: `globals.css` ships 80 KB raw / 15 KB gzip to every route, including
  landing-only and booking-only rules. `home.css` (14 KB raw / 3 KB gzip) is
  additionally loaded on `/` and `/provider/`.
- Eager shared chunks per route include the `radix-ui` barrel graph:
  `923-*.js` 335 KB raw / **106 KB gzip** on `/` and `/landing/`, and
  `243-*.js` 42 KB raw / 14 KB gzip on every route. `923` contains
  Avatar, Checkbox, Collapsible, DropdownMenu, Progress, ScrollArea, Select,
  Switch, Tabs, Tooltip — primitives the app never imports.
- `739-*.js` (30 KB raw / 9 KB gzip) ships the push/Firebase-config module on
  `/` and `/provider/`; the Firebase SDK itself is correctly lazy.
- Fonts: `vazirmatn-arabic.woff2` 41 KB is preloaded in `layout.tsx`;
  `lalezar-arabic.woff2` 52 KB is not preloaded, yet the global
  `h1,h2{font-family:var(--font-display)}` rule uses Lalezar on every route.
- Images: `/v1/provider/media/{id}` and `/v1/public/media/{id}` are
  `Cache-Control: no-store` and serve the original upload (up to 5 MiB,
  4096 px) into 40–92 px avatars, 65 px story circles, and ~200 px grid cells.
- Server: gzip only (no brotli), `/images/*`, `/manifest.webmanifest` and
  `/offline.html` use `no-cache`; `_next/static` is correctly immutable.
- The staging nginx template has no `http2 on;` and caps `client_max_body_size`
  at 64k while media uploads accept 5 MiB — verify the production vhost before
  touching anything.

## Root causes, ranked

1. **The public entry point paints the wrong UI first.** `web/app/page.tsx`
   renders `HomeScreen` and passes the landing as the `guest` prop. The exported
   `index.html` renders the provider shell (`provider-shell`, sidebar,
   "در حال بررسی…"); the hero exists only in the RSC payload and appears after
   hydration + a profile 401. Anonymous LCP therefore depends on ~277 KB gzip
   of JS and an API round trip. `/landing/` is properly server-rendered but is
   not the URL people share.
2. **A 106 KB gzip `radix-ui` barrel** is pulled in by two imports
   (`Button` → `Slot`, `DialogContent` → `Dialog`) and landed in the eager graph
   of `/` and `/landing/`; a 14 KB gzip radix chunk is on every route.
3. **The "deferred" demo is not deferred.** `DeferredProductDemo` uses
   `next/dynamic(ssr:false)`, but the demo/motion/radix chunk (`923`) is in the
   initial `<script src>` list of `/` and `/landing/`. IntersectionObserver
   saves module execution, not the download or parse.
4. **The provider gate runs per page, not per session.** Every
   `/provider/*` route mounts its own `ProviderGate`, refetches
   `profile + workspace` (2 requests), shows a skeleton, and hides content
   again on every focus/visibility revalidation.
5. **Header identity is probed repeatedly on public pages.** `ProfileMenu`
   fetches provider profile, then customer profile, then the media feed, on
   every mount, and the header swaps "در حال بررسی…" for a button — needless
   requests and a header layout shift.
6. **Media bytes dominate the public business page and provider avatars.**
   Full-resolution, `no-store` images are re-downloaded on every view/navigation.
7. **Background timers drive whole-tree React renders.** The booking hold
   countdown ticks every second through the entire `BookingJourney`; home polls
   every 30 s even while SSE invalidations already cover changes.
8. **One global stylesheet for every surface**, plus a second font that the
   authenticated screens do not need per the documented design direction.

## Execution plan

### Phase 0 — Measurement harness (do first)

- **T0.1** Extend `web/scripts/verify-export.mjs` to print per-route gzip bytes
  (JS excluding `polyfills-*`, CSS, HTML) and fail when a route exceeds a
  checked-in budget. Budgets start at today's numbers and ratchet down per
  phase. Files: `web/scripts/verify-export.mjs`, one budget JSON.
- **T0.2** Add a Playwright export-mode perf spec (`web/e2e/perf.spec.ts`):
  `PerformanceObserver` for LCP and CLS, `performance.getEntriesByType('resource')`
  totals, long-task count, and "hero visible without JS" (`javaScriptEnabled:false`
  context). Run with `PLAYWRIGHT_EXPORT=1`; thresholds asserted, not logged.
- **T0.3** Record the baseline in `docs/performance-frontend.md` with the exact
  command output. No phase closes without before/after numbers there.

### Phase 1 — Fast public first paint

- **T1.1** Make `/` server-render the landing. Render the marketing tree as the
  static baseline and only swap to the provider dashboard after a session probe
  succeeds (client-side). Keep `/provider/` as the dashboard-first alias.
  Files: `web/app/page.tsx`, `web/components/provider/home.tsx`,
  `web/components/provider/shell.tsx`, `web/e2e/home.spec.ts`.
  Acceptance: `index.html` contains hero `<h1>`, nav and footer; exactly one
  `id="main"`; hero visible with JS disabled; provider swap ≤ current latency;
  `/provider/` unchanged.
- **T1.2** Optional provider fast-path: set a non-sensitive, non-HttpOnly
  `barbers_realm=provider` hint cookie at login and clear it at logout; an
  inline head script (no blocking fetch) hides the landing and shows the
  provider skeleton when present. Never store identity, phone, name, or token
  in the hint. Verify no CSP change is needed (`script-src` already allows
  inline) and that the cookie is not sent to `/v1` decisions.
- **T1.3** Defer the session probe until after first paint/idle on public
  routes so it cannot compete with LCP; abort it on unmount.
- **T1.4** Reserve header geometry for `ProfileMenu` (`min-width`, fixed
  avatar/title slot, no text-only "در حال بررسی…" swap) so the header never
  shifts. Files: `web/components/auth/profile-menu.tsx`, `web/app/globals.css`.
- **T1.5** Verify `/landing/` and `/` produced HTML sizes and script lists;
  update `verify-export` route assertions if `/` gains server-rendered hero.

### Phase 2 — Bundle diet

- **T2.1** Replace the barrel imports with subpath imports (both exist in the
  installed `radix-ui@1.6.7`):
  - `web/components/ui/button.tsx:2` → `import { Slot } from "radix-ui/slot";`
  - `web/components/ui/dialog.tsx:4` → `import { Dialog as Primitive } from "radix-ui/dialog";`
  No new dependency needed; do not add `@radix-ui/*` directly unless the
  subpath imports fail `yarn typecheck`.
- **T2.2** Rebuild and diff per-route bytes. Target: no route loads chunk `923`;
  every route loses the unused-primitive graph. If webpack still merges
  primitives, add `experimental.optimizePackageImports: ["radix-ui"]` in
  `web/next.config.ts` and re-measure.
- **T2.3** Add a regression assertion: fail `yarn verify` if any
  Avatar/Checkbox/DropdownMenu/Tooltip marker appears in an eager chunk, or if
  a route exceeds its ratcheted budget.
- **T2.4** Move `PushSettings` (and its `739` chunk) behind a user action:
  open the notification dialog → "افزودن دستگاه" loads the push module with a
  real `import()` at that moment. Files: `web/components/provider/notification-center.tsx`,
  `web/components/provider/push-settings.tsx`.

### Phase 3 — Actually defer the interactive demo

- **T3.1** Replace `next/dynamic` with an explicit on-demand `import()` fired by
  IntersectionObserver/pointer intent. Keep the 650 px placeholder and
  skeleton. Files: `web/components/deferred-product-demo.tsx`,
  `web/components/product-demo.tsx`, `web/app/landing/page.tsx`.
  Acceptance: demo chunk is absent from the initial `<script src>` list of
  `/` and `/landing/`; it appears in the network panel only on approach/click;
  demo remains keyboard-accessible.
- **T3.2** Keep `LazyMotion`/`domAnimation` to avoid the full motion feature
  bundle, and keep the reduced-motion guard.

### Phase 4 — One provider gate per session

- **T4.1** Add `web/app/provider/layout.tsx` that mounts the gate, shell and
  `ProviderContext` once; convert `/provider/*` pages to consume context and
  drop their per-page `ProviderGate`. `/` keeps its own gate (it hosts both
  realms) or reuses a shared component.
- **T4.2** Make revalidation stale-while-revalidate: keep rendered content
  visible during focus/visibility refresh, show a small "در حال بهروزرسانی"
  indicator, and hide private content only when the document was hidden
  (preserve the current privacy behavior). Replace the confusing
  `setLoading(document.hidden)` in `shell.tsx`.
- **T4.3** Collapse the three revalidation triggers (`focus`,
  `barbers-provider-revalidate`, BroadcastChannel) into one coalesced path so a
  single focus cannot start overlapping loads.
- **T4.4** Acceptance: in-app navigation between provider routes makes 0 extra
  `profile`/`workspace` requests when data is fresh; no skeleton flash on
  navigation; tab return revalidates once.

### Phase 5 — Data layer and render smoothing

- **T5.1** Add an in-memory, per-realm session cache (profile + workspace) with
  stale-while-revalidate and explicit invalidation on logout/session events;
  share it between `ProviderGate`, `ProfileMenu` and `Account`. Never persist.
  Files: `web/lib/api/auth.ts` (or a new `web/lib/session.ts`).
- **T5.2** `ProfileMenu`: use the shared cache; never chain
  provider→customer→media on every mount; fetch the avatar at idle; on public
  pages render the login link immediately and upgrade to the profile button
  only when cached data exists. Files: `web/components/auth/profile-menu.tsx`.
- **T5.3** `NotificationCenter`: do not fetch the inbox on mount when closed.
  Load on first open; while open keep the revision-driven refresh. For the
  unread badge, add `unread_count` to the `/v1/provider/home` payload (OpenAPI
  + `scripts/contracts.mjs` regeneration) so home makes one request instead of
  two; fallback if the API change is rejected: fetch the count once after idle.
- **T5.4** Home: stop treating background refreshes as loading (no
  `setLoading(true)` on poll/invalidation), and reconcile the 30 s timer with
  SSE — refresh clock-derived values locally and only refetch the snapshot on
  invalidations or a longer interval. Files: `web/components/provider/home.tsx`.
- **T5.5** Calendar: keep the parallel `calendar + stats` load; skip the
  visibility refetch when the loaded date is unchanged and data is younger
  than ~15 s. Files: `web/components/provider/calendar.tsx`.
- **T5.6** Booking: extract the 1-second hold countdown into a child component
  so `BookingJourney` does not re-render per tick; memoize service/slot lists.
  Files: `web/components/booking/journey.tsx`.
- **T5.7** Public business: keep the sequential workspace→feed fetch (real
  dependency), but pause story autoplay when the tab is hidden and prefetch the
  avatar/feed images only when the grid enters the viewport.
  Files: `web/components/public/business.tsx`.

### Phase 6 — Images and media bytes

- **T6.1** Cache headers in `api/internal/httpapi/media.go`:
  - provider media: `Cache-Control: private, max-age=0, must-revalidate` plus
    `ETag`/`Last-Modified` based on media id + version, so repeat views get 304
    instead of re-downloading the original; keep `nosniff`.
  - public media: `public, max-age=604800, immutable` (ids are immutable) and
    document the "existing downloads cannot be recalled" tradeoff in
    `docs/media.md`.
- **T6.2** Derivatives (phase-gated on T0.2 numbers): generate 128/512/1024 px
  JPEG/WebP variants at upload time next to the original (new migration +
  storage columns or a variant table), and expose
  `/v1/(provider|public)/media/{id}?size=thumb|grid|full`. This is the single
  biggest byte win on `/business/@x` and provider lists. Do not add a
  transcoding worker; keep it in the existing upload transaction.
- **T6.3** Frontend uses the right variant per surface and keeps explicit
  dimensions: avatar 96, story 128, grid 512, dialog 1024; keep
  `loading="lazy"` + `decoding="async"` and add `fetchpriority="high"` only to
  the business avatar (LCP candidate). Files: `web/components/public/business.tsx`,
  `web/components/provider/*`.

### Phase 7 — CSS, fonts, rendering polish

- **T7.1** Split `web/app/globals.css` by surface: keep Tailwind + base + shell
  in `globals.css`; move landing/demo rules to `web/app/landing/landing.css`,
  booking rules to `web/components/booking/booking.css`, business/discover to
  `web/components/public/public.css`, provider workspace rules to
  `web/components/provider/workspace.css`. Import per component so each route
  downloads only its surface. Verify with the T0.1 budget.
- **T7.2** Fonts: either preload Lalezar on routes where it is above the fold,
  or scope `--font-display` to the landing/brand and use Vazirmatn for provider
  headings (matches the documented "Vazirmatn for working screens" direction).
  Add `size-adjust`/fallback metrics to reduce swap CLS; keep `font-display: swap`.
  Files: `web/app/layout.tsx`, `web/app/globals.css`.
- **T7.3** Reserve geometry for every remaining `<img>` (dialog media image,
  profile previews) and add `content-visibility: auto` +
  `contain-intrinsic-size` to long below-the-fold landing sections, keeping
  `scroll-margin-top` for anchors intact.
- **T7.4** Add `web/app/error.tsx` and `web/app/global-error.tsx` (branded,
  Persian, retry action) so a render error never blanks a page. Provider and
  public routes get a scoped boundary.
- **T7.5** Review `backdrop-filter: blur` headers at 320–390 px and on
  low-end devices; keep the effect desktop-first and fall back to an opaque
  background if paint cost shows up in the perf spec.

### Phase 8 — Static serving and edge

- **T8.1** Brotli: extend `web/scripts/compress-export.mjs` to also emit `.br`
  (quality 11/typical) and teach `api/static_compression.go` to prefer `.br`
  when `Accept-Encoding` contains `br`, then gzip, then identity; keep
  `Vary: Accept-Encoding` and the Range bypass. This helps cache misses and
  non-CDN fetches; Cloudflare recompression is not a substitute for a correct
  origin.
- **T8.2** Cache headers in `api/main.go`: keep `_next/static` immutable; give
  `/images/*`, `/manifest.webmanifest` and `/offline.html` a longer
  `max-age=86400, must-revalidate` (or version the URLs), and keep HTML
  `no-cache`. Verify 304s with `If-None-Match`/`If-Modified-Since`.
- **T8.3** Host nginx (production vhost, not only the staging template):
  `http2 on;`, `gzip_static on;`/brotli_static if available, confirm
  `client_max_body_size` accommodates 5 MiB uploads, and confirm the CDN cache
  rules for `/_next/static`, `/fonts`, `/images` do not strip `Vary`.
- **T8.4** Optional: service-worker stale-while-revalidate for hashed
  `_next/static` only. Never for `/v1/`. Keep the current offline.html-only
  navigation fallback.

### Phase 9 — Reliability and smoothness

- **T9.1** SSE: treat the server's 10-minute lifetime close as normal, reconnect
  with exponential backoff, and do not downgrade to 30 s polling on a clean
  stream end. Keep `session-expired` behavior. Files:
  `web/components/provider/home.tsx`, `api/internal/httpapi/notifications.go`.
- **T9.2** Guard every mount-time fetch with an abort on unmount and a request
  generation check (most components already do; audit booking, discover,
  account, business, login).
- **T9.3** Offline behavior: verify home/calendar show "آخرین اطلاعات" with
  disabled mutations, never an infinite skeleton, and recover on `online`.
- **T9.4** Deduplicate `window.location.replace` 401 redirects across
  components so one expired session cannot trigger multiple navigations.
- **T9.5** Add route-level error states to `RequestState` usage where only a
  retry button exists today; keep the unknown-outcome wording for mutations.

### Phase 10 — Validation and rollout gates

- **T10.1** Per phase: `cd web && yarn typecheck && yarn build && yarn verify && yarn test`,
  then `PLAYWRIGHT_EXPORT=1 yarn playwright test --config playwright.existing.config.ts`.
  API-affecting phases also run `cd api && go test ./... && go vet ./...`.
- **T10.2** Update the budget file and `docs/performance-frontend.md` with the
  measured before/after table. Update `verify-export.mjs` route list only when
  a route actually changes.
- **T10.3** Manual device pass on throttled network (Playwright CDP throttling
  is acceptable, real device preferred) for `/`, `/landing/`, `/login/`,
  `/booking/`, `/business/@x`, `/provider/`, `/provider/calendar/`,
  `/provider/clients/`: first content, LCP, CLS, keyboard access, reduced
  motion, 320/390/1280 px widths.
- **T10.4** Suggested rollout order: Phase 2 → 3 → 1 → 4 → 5 → 6 → 7 → 8 → 9,
  with the harness (0) first. Bundle and demo changes are low-risk; root-shell
  and provider-layout changes are behavioral and land with their e2e updates;
  media caching/derivatives land last because they touch the API contract.

## Do not do

- Do not add SWR/React Query or another client cache library; the app already
  has a deliberate session-scoped client.
- Do not cache `/v1` responses in the service worker or any persistent store.
- Do not enable `next/image` with the default loader on a static export.
- Do not cache media across sessions with `public` headers for provider media.
- Do not add virtual scrolling, image derivatives, or extra libraries before
  the Phase 0 numbers exist and point at them.

## Validation commands

```sh
cd web && yarn typecheck && yarn build && yarn verify && yarn test
cd web && PLAYWRIGHT_EXPORT=1 yarn playwright test --config playwright.existing.config.ts
cd api && go test ./... && go vet ./...
```
