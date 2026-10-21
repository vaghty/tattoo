# Landing improvement plan

Date: 2026-10-21. Status: planned; implementation has not started.

Audited the current working tree at `4c57455`, including its existing uncommitted
frontend changes. This plan covers `/landing/`, the anonymous landing at `/`,
the shared marketing header/actions on pricing and help, and the existing-session
entry at `/login/`.

The intended result is a credible barber product page: recognisable people and
haircuts, previews that match the app, a clear path through the page, and useful
returning-user actions. A provider with a valid session goes directly to their
workspace or unfinished setup. Their marketing page never asks them to sign in
again or create another page.

## 1. Findings from the current page

| Priority | Finding | Source and effect |
| --- | --- | --- |
| P0 | Login and signup actions ignore the session. | [`frame.tsx`](../../web/components/marketing/frame.tsx) hardcodes the header login and every `StartLink`. The four landing start links all point to `/login/?next=%2Fprovider%2Fsetup%2F`. |
| P0 | Returning users receive the same introductory copy everywhere. | [`home.tsx`](../../web/components/marketing/home.tsx) and `MarketingClose` always describe creating a page and starting with a phone number. `/landing/` never resolves a provider profile; `/` already does through [`HomeEntry`](../../web/components/provider/home-entry.tsx). |
| P0 | Haircut portfolios use abstract drawings and repeated images. | [`ProductPoster`](../../web/components/marketing/product-poster.tsx) and [`ProductDemo`](../../web/components/product-demo.tsx) reuse `cut-fade.svg`, `cut-classic.svg`, and `shop.svg`. Six grid cells contain only three unique images, including the shop interior. The haircut image is also the barber avatar. |
| P0 | Some thumbnails open a different image. | `ProductDemo` builds the repeated grid in one order but opens `pictures[index % 3]`. The fourth thumbnail is `cut-classic.svg`; clicking it opens `cut-fade.svg`. |
| P1 | The first poster and interactive demo disagree about the service. | The poster advertises hair **and beard**, 45 minutes, 350,000 Toman. The demo assigns those values to hair alone; adding beard produces 60 minutes and 500,000 Toman. |
| P1 | The demo diverges from the current public profile. | [`business.tsx`](../../web/components/public/business.tsx) has portfolio, services, calendar, and about tabs. The demo has three tabs and a second bottom navigation. Stories are supported in the real profile and should remain accurately represented. |
| P1 | Marketing surfaces fail in dark mode. | [`marketing.css`](../../web/components/marketing/marketing.css) hardcodes a light header, white posters/day cards/sections, and white action text. Current dark tokens produce pale text on those white surfaces. |
| P1 | The visitor reaches the interactive proof late. | Benefits, daily operations, customer relationships, and setup instructions all precede the demo. The hero is a separate static approximation. |
| P1 | Direct login briefly shows an OTP form to an existing provider. | [`login.tsx`](../../web/components/auth/login.tsx) redirects after authentication resolves, but renders its form during `unknown`. The redirect already works; the loading/error presentation needs correction. |
| P2 | Related marketing entry links need the same treatment. | The free pricing card and help use `StartLink`; `/help/#daily` also hardcodes `/login/`. [`PlanInterest`](../../web/components/marketing/plan-interest.tsx) already handles session loading, errors, and explicit interest registration and provides a useful existing pattern. |

Browser reproduction used exported files with intercepted API fixtures and no
application servers. The available export was built at 21:04; the audit injected
the current marketing/preview/experience styles and applied the current layout's
theme selection. At 1280px and 390px there was no horizontal overflow. With an
authenticated-profile fixture available, `/landing/` made **zero** profile reads
and retained all guest actions. Direct login displayed the OTP form during the
delayed profile read, then redirected without requesting an OTP. Dark-mode
inspection reproduced the light-surface contrast failures.

Audit screenshots and machine-readable results are in
`/tmp/vaghty-landing-audit/`; these are local investigation artifacts. The findings
above are the durable record, rather than a claim about a deployed site.

## 2. Visual direction and photography

Keep the current Vaghty logo, warm neutral palette, restrained orange action
colour, Vazirmatn body type, and Lalezar display type. Use natural barber
photography, generous but purposeful spacing, readable app UI, and clear section
hierarchy. The photographs should carry the sense of craft; the surrounding
interface should stay calm.

Replace the landing's illustrated people with an eight-asset local collection:

| Asset | Brief | Placement |
| --- | --- | --- |
| Barber portrait | One adult barber, natural expression, believable skin texture, recognisable face; distinct from the haircut clients. | Profile avatar and identity. |
| Skin fade | Adult client in three-quarter view, complete hairline and ear visible, clear blend. | Hero and portfolio. |
| Classic taper | Side/three-quarter view showing the actual taper and top shape. | Hero and portfolio. |
| Textured crop | Front/three-quarter view with visible texture and realistic proportions. | Hero and portfolio. |
| Curly cut | Defined natural curls and a visible low fade. | Portfolio. |
| Scissor cut | Medium-length cut with visible shape and natural movement. | Portfolio. |
| Beard shaping | Face, cheek line, neckline, and haircut all clearly readable. | Portfolio. |
| Shop interior | A believable, consistent barber setting with chair, mirror, and natural light. | About section or a labelled story. |

Use permissioned or licensed real haircut photography as the default. If fictional
photorealistic images are produced for the demo, identify them as demo imagery
and keep the fictional business disclosure. Maintain a short asset manifest with
source/rights, intended use, caption, alt text, and crop focal point.

Asset acceptance:

- Six distinct haircut photographs in the portfolio; the shop interior belongs
  in its own context. Reusing the same photograph between hero and demo is
  intentional; repeating it as a different portfolio post is not.
- Recognisable faces, natural hairlines, credible fade transitions, and full
  haircut silhouettes at phone size. Review every small crop and enlarged image.
- Square portfolio crops preserve the top of the hair and the jawline; the viewer
  displays the full image with `object-fit: contain`. Avatar and post crops are
  selected separately.
- Store responsive WebP/AVIF assets locally with a compatible fallback, explicit
  dimensions, and descriptive Persian alt text. Avoid text embedded in photos.
- Proposed transfer targets: at most 180 KiB of hero photography and 400 KiB of
  additional gallery thumbnails when the demo is revealed. Measure actual output
  before accepting these targets; the existing JS/CSS budgets remain binding.
- Load below-the-fold images lazily. Prioritise only the image established as the
  LCP candidate. Failed images retain their dimensions and show a readable retry
  or unavailable state.

## 3. Complete page structure

The public story stays about one barber, one workspace, and one booking calendar.
Use a consistent fictional business, `آراد استودیو`, across every sample.

| Order | Section | Planned content and behaviour |
| --- | --- | --- |
| 1 | Header | Logo, features/demo/pricing/help navigation, and one session-aware account area. Returning providers see their account and a workspace action. On small phones use short labels and a compact accessible menu. |
| 2 | Hero | A concrete promise plus a photographic profile preview. Proposed guest headline: «نمونه‌کارت را نشان بده. نوبت‌ها را آنلاین بگیر.» Supporting copy explains the customer's service/time selection and the barber's control of prices and hours. One primary contextual action plus «دیدن رزرو نمونه». Keep free core tools and no-install reassurance close to the action. |
| 3 | Three everyday benefits | Portfolio that explains the barber's style; availability under their control; online and manual appointments together. Each benefit gets one short explanation tied to an actual product capability. |
| 4 | Interactive product proof | Move the customer demo here, before the longer operations/setup narrative. Show recognisable haircut posts, accurate service selection, available times, and a sample confirmation. The demo remains useful to signed-in visitors. |
| 5 | The barber's working day | A compact, faithful Today/calendar preview with a next appointment, completed appointment, and free interval. Keep one visible sample label. Use the same services and durations as the customer demo. Label recorded receipts and scheduled value correctly if both are shown. |
| 6 | Customer relationships | Show the existing customer directory/history and next-appointment workflow. Describe optional promotional SMS with its separate cost and consent requirement. Keep this section shorter than the core booking story. |
| 7 | Getting ready | Guest: introduce the shop → add services/hours → publish/share. Unfinished provider: an accurate next-step message and «ادامهٔ تکمیل صفحه». Published provider: guidance to improve portfolio/share the existing page, with links to current tools. |
| 8 | Free core and optional costs | A concise free feature list, clear optional SMS cost, and pricing link. Preserve `free-wallet-v1`: no commission, booking fee, or customer penalty. Future plans retain their explicit future status. |
| 9 | FAQ | Retain concise answers about Instagram, manual appointments, free tools, installation, prices/deposits, and the current single-barber scope. Payment wording follows actual enabled capabilities. |
| 10 | Closing action and footer | Use the same contextual action as the hero, with matching helper text. Keep support, policies, customer destinations, and the founder-supplied eNamad URL/code unchanged. |

Reduce repeated signup prompts: keep primary actions in the hero, relevant setup
section, and closing block. Give a completed demo one contextual next action.
Other sections should help the visitor understand the product without adding
another identical button.

Apply semantic surface, border, text, action, and inverse-section tokens throughout
marketing. Replace the literal white/light surfaces in the header, posters, day
preview, demo section, pricing cards, and closing action. Check light and dark
themes together; make the theme control available through existing UI.

At 320–430px, place the first useful photographic evidence close to the opening
copy, keep paragraphs short, use full-width primary actions, and prevent wrapped
account names from stretching the header. Keep tap targets at least 44px, visible
keyboard focus, legible text contrast, safe-area spacing, and reduced-motion
behaviour. Use logical CSS properties for RTL and isolate Latin handles/URLs.

## 4. Authentication and copy contract

Resolve provider identity using the existing `useSession('provider')` and shared
session store. Resolve the customer realm when there is no provider session,
following the current account-menu pattern. Provider identity takes precedence
when both realms are available; customer navigation remains accessible.

| Verified state | Header/account | Hero and closing copy | Primary destination |
| --- | --- | --- | --- |
| Checking identity / revalidating | Reserved-size loading control, «در حال بررسی حساب…». | Public product content remains readable; personalised actions wait. | No active login/start action until the relevant check resolves. |
| Fully signed out | «ورود آرایشگر». | Guest headline; «ساخت صفحهٔ رایگان»; helper «ابزارهای پایه رایگان؛ شروع با شمارهٔ موبایل.» | `/login/?next=%2Fprovider%2Fsetup%2F`; ordinary header login keeps its dashboard intent. |
| Provider, workspace still loading | Account menu and «دفتر من». | «خوش برگشتی.»; workspace details are being checked. | `/`; never fall back to signup while workspace is loading. |
| Provider, no business (`workspace.id` empty) | Account menu. | «خوش اومدی. صفحهٔ آرایشگاهت را آماده کن.»; «شروع ساخت صفحه». | `/provider/setup/` directly. |
| Provider, incomplete draft | Account menu. | «صفحه‌ات را از همان‌جا ادامه بده.»; «ادامهٔ تکمیل صفحه». Mention only a confirmed missing requirement. | `/provider/setup/` directly; existing setup selects the appropriate section. |
| Provider, unpublished page with completed details | Account menu. | «صفحه‌ات هنوز منتشر نیست.»; «بازبینی و انتشار صفحه». | `/provider/setup/`; publication stays an explicit action. |
| Provider, published page | Account menu and «دفتر من». | «خوش برگشتی. برنامهٔ کارت اینجاست.»; «رفتن به دفتر من». Secondary action: «دیدن صفحهٔ من». | `/` for the workspace; `publicProfileURL(workspace.username)` for the public page. |
| Customer only | Customer account menu. | «خوش برگشتی. نوبت‌هایت را از اینجا دنبال کن.»; «نوبت‌های من». An explicit secondary «آرایشگر هستی؟» may begin provider onboarding. | `/wallet/`; account link `/account/`. Customer auth does not grant provider access. |
| Both sessions | Provider account/actions take precedence. | Follow the provider's actual workspace state. | Provider destinations above; existing customer links retain customer-realm checks. |
| Identity check fails because of connection/server error | Compact error and «تلاش دوباره». | Keep the product page available and avoid guessing the visitor is signed out. | Retry the identity check. |
| Provider verified, workspace read fails | Retain the authenticated account and «دفتر من»; show a scoped retry. | No claims that a page is missing or unpublished. | `/` plus retry workspace read. |
| Session is definitively expired after refresh fails with 401 | Clear personalised data and resolve the remaining realm. | Show the appropriate customer-only or guest state. | Login appears only after provider access is genuinely absent. |

Implementation rules:

1. Create one small marketing session/controller boundary and one shared action
   model. Header, hero, setup block, demo completion, closing, pricing, and help
   consume its labels and URLs. Avoid separate profile/workspace requests per
   button. Fetch workspace only after provider authentication succeeds.
2. Use the actual `Workspace` shape: `id`, `published`, `document`, `username`.
   An empty ID represents no business. `published === false` alone does not mean
   setup is incomplete. Derive any completion hints from existing setup checks;
   the server remains authoritative about publication readiness.
3. Keep the marketing document and poster statically rendered. Hydrate small
   account/action/personalisation areas rather than blocking or converting the
   entire page into a session loader. Reserve space to limit layout shifts.
   Keep public content and a clearly labelled entry fallback available without
   JavaScript; session personalisation uses the existing client session layer.
4. Reuse the account-menu presentation with explicit verified profile/loading
   inputs. Do not inherit a generic fallback that treats a network error as a
   reason to display login. An avatar must never block account navigation.
5. Preserve `SessionProvider` refresh, focus/visibility, cross-tab notifications,
   actor isolation, and suspension behaviour. During revalidation hide stale
   private account content and keep controls pending; do not flash guest actions.
6. On `/login/`, show the existing loading presentation while identity is unknown
   or a valid session is being redirected. Display a retriable session error when
   appropriate. Mount the OTP form only after the provider is confirmed anonymous.
   Preserve `safeNext` and explicitly requested valid return destinations.
7. Replace the hardcoded help daily-login link with the same contextual entry
   behaviour. Keep pricing interest explicit, preserve `?plan=pro|enterprise`,
   and never turn a visit or login into an interest-registration mutation.
8. Keep cookies and realm-bound API responses as the identity authority. Avoid
   new local-storage login flags and account details in exported HTML, shared
   caches, metadata, or the service worker.

`/` continues to show the authenticated provider dashboard. `/landing/` remains
readable marketing with useful returning-user actions, so its existing account
menu destination continues to make sense.

## 5. Preview architecture and interaction

Create one typed fictional business dataset in the existing demo area. It owns
identity, portrait, posts/stories, captions, services, durations, integer-Rial
prices, deposits, hours, and sample appointment records. Both the first-paint
poster and interactive demo read it.

- Use media records with stable IDs and image/caption/alt/focal-point fields.
  Open the clicked record itself. Eliminate array-position modulo mapping.
- Make the hero service agree with the dataset. For example, retaining current
  hair pricing means labelling it «کوتاهی و استایل مو · ۴۵ دقیقه · ۳۵۰٬۰۰۰ تومان».
  A hair-and-beard selection must show the actual combined duration and price.
- Match the public profile's four tabs and supported story behaviour. Remove
  the additional demo-only bottom navigation. A static poster has a clear
  «دیدن نمونه» entry instead of decorative controls that appear interactive.
- Share lightweight presentation where useful. Keep the live API/calendar/finance
  graph out of the marketing bundle; mounting `PublicBusiness` directly would
  introduce its own requests, page landmarks, and routing effects.
- Keep one stable `#demo` anchor on the deferred host. Support click-to-load as
  well as intersection-based loading, a useful static fallback, a loading state,
  and a retry if the interactive chunk fails.
- Make the sample path obvious: select service → choose time → review → sample
  confirmation. Clear a selected time whenever duration/day changes. Provide a
  reset action and a contextual completion action from the shared auth model.
- Display «صفحهٔ نمایشی» near the profile and explain that the demo records no
  real appointment or payment. If imagery is fictional, state that in the media
  context. Sample actions never request OTP or mutate the booking/payment API.
- Provide proper tab keyboard navigation, focus restoration after viewing media,
  readable selection summaries, disabled/empty availability states, and reduced
  motion. Share/copy actions identify the URL as a demo link.

## 6. Delivery sequence

| Card | Dependency | Work | Completion gate |
| --- | --- | --- | --- |
| L01 — Content and state model | This audit | Finalise page order, Persian copy, asset manifest, shared action model, and verified state fixtures. Recheck the working tree before editing. | Every CTA and state has an explicit label/destination; demo records cover all previews. |
| L02 — Returning-user entry | L01 | Marketing session boundary/actions, account presentation, help/pricing entry alignment, direct-login loading/error gate. | Published, draft, new, customer-only, refresh, delayed, and failed-session fixtures pass without unnecessary login/OTP. |
| L03 — Human imagery and data consistency | L01 | Prepare/inspect photographs and responsive variants; unify poster/demo data; correct thumbnail identity and service values. | All six posts show distinct credible haircuts, every viewer matches its thumbnail, and displayed quotes agree. |
| L04 — Full landing composition | L02, L03 | Rebuild the section hierarchy, put demo earlier, improve public/returning copy, mobile header, spacing, and semantic theme surfaces. | Desktop/phone light/dark review passes with the exact copy and assets. |
| L05 — Demo and resilient states | L03, L04 | Align four tabs, sample booking path, stable anchor, loading/error/fallbacks, keyboard/media behaviour, and contextual completion. | Sample booking completes without API writes, OTP, navigation surprises, or media mismatches. |
| L06 — Acceptance and handoff | L02–L05 | Focused regression tests, production export, performance checks, screenshots, and implementation evidence. | All criteria below have recorded results; remaining device-only checks are named accurately. |

The expected implementation stays within the existing frontend and local static
assets. Preserve the current session/finance/autosave/offers changes in progress.
No new backend endpoint, authentication mechanism, component library, or
application server is required for this plan.

## 7. Acceptance and verification

Extend existing marketing/session/home tests around observable behaviour:

- **Auth:** authenticated providers never see a login/signup link in hydrated
  marketing actions; all contextual URLs bypass `/login/`. Check published,
  incomplete, complete-unpublished, empty workspace, customer-only, and both realms.
- **Transitions:** delay profile/workspace responses; verify stable loading
  controls and no guest-action flash. Cover access refresh, connection/500 errors,
  definitive 401, focus/visibility revalidation, cross-tab login/logout, and account
  switching with no previous actor's name or page link remaining.
- **Direct login:** a valid provider session redirects to a safe requested
  destination, shows no OTP form during checking, and issues no OTP request.
  An actual anonymous provider can still sign in normally.
- **Shared marketing:** run guest/provider variants on landing, pricing, and help.
  Retain explicit future-plan registration, return-path handling, and withdrawal.
- **Media:** each of the six portfolio buttons opens that exact image/caption;
  visual review confirms real-looking faces, good crops, distinct haircuts, and
  readable fallbacks. Verify poster/demo service totals and duration agree.
- **Demo:** keyboard and pointer paths reach the sample confirmation, changing
  services invalidates the old slot, reset works, and no API mutation occurs.
- **Layout:** screenshots at 320, 390, 430, 768, and 1280px in light/dark; long
  Persian account names, keyboard focus, reduced motion, browser zoom, and narrow
  dialog views remain readable. No horizontal overflow or hidden primary action.
- **Delivery:** useful static marketing/poster without JavaScript; no broken
  local assets/anchors; correct canonical and public social metadata; preserve
  the eNamad identity and the conservative service-worker caching boundary.

After implementation, run focused affected browser cases first, then the relevant
frontend gates from `web/`:

```sh
yarn typecheck
yarn test
yarn build
yarn verify
PLAYWRIGHT_EXPORT=1 yarn playwright test --config playwright.existing.config.ts marketing.spec.ts session.spec.ts home.spec.ts refinement.spec.ts
```

Use export-only browser fixtures; the user continues to run application servers.
Keep the existing route budgets in [`perf-budgets.json`](../../web/perf-budgets.json)
and verify initial loading still avoids the live provider/dashboard/demo graph.
Record actual image transfer sizes and layout shifts. Device/browser screenshots
and fixtures establish UI behaviour; real handset accessibility and field
performance remain separate acceptance evidence.

The work is complete when the first screen clearly shows professional human
haircut work, every preview behaves consistently with its content and the real
app, and each returning visitor gets the correct words and direct next action.
