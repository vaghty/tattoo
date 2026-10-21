# VAGHTY — Premium Mobile Experience 2.0
## Research-Based UI/UX, Motion, Interaction, and Installed-PWA Transformation Brief

**Audience:** AI implementation agent, product designer, frontend engineer, QA reviewer  
**Product:** Vaghty / وقتی — `vaghty.com`  
**Platform:** Existing Next.js web app, mobile-first, Persian-first, RTL, installable PWA  
**Document version:** 1.0 — 21 October 2026  
**Nature:** Product/design specification and acceptance brief; **no source code**  
**Mandate:** Transform the *experience* without silently transforming the product or rewriting the application.

---

# 0. Agent Instructions — Read This Before Touching Anything

You are upgrading an existing app, not creating a greenfield demo. Do not redesign from imagination and do not assume the illustrative HTML prototypes perfectly match the latest working implementation.

**Non-negotiable rules**

1. First inspect the existing Next.js repository, route tree, package manifest, UI primitives, design tokens, styles, PWA configuration, navigation, forms, responsive layouts, authentication, API boundaries, feature flags, tests, and currently implemented screens. Build a baseline screen inventory and screenshot set. Do not claim to have completed this audit until it is actually done.
2. Preserve working routes, links, accessible labels, component contracts, data bindings, server validation, booking collision protection, authentication, permissions, real payment flows, and server-owned business rules. Never substitute fake data or animated simulated outcomes for actual server state.
3. **Source-of-truth order:** (1) current codebase and approved canonical product/business documentation, notably `docs/backend/00-CANON.md` where present; (2) approved current UI system; (3) this *visual and interaction* specification; (4) optional reference demonstrations. Escalate conflicts before implementation. A UI agent cannot unilaterally amend deposit floors, fees, refund policies, or feature availability.
4. Specifically, the provided September product proposal mentions 0–100% provider-defined deposits and no-deposit booking, while the earlier revenue-policy document states a 30% minimum. This is a **real source conflict**, not permission to pick whichever is more convenient. Resolve against the currently approved CANON / live behavior; keep all monetary math out of presentation components.
5. Preserve Vaghty's existing orange/ochre brand, supplied logo assets, typography, and established semantic token names unless an explicit brand approval is given. The original UI system uses a warm light canvas `#FAF7F6`, orange action `#CA2A02`, Vazirmatn UI, Lalezar selectively, Archivo for English, and separate dark-theme tokens. The new brand mark reference must be checked against actual production assets instead of silently introduced as a second identity.
6. **No general codebase rewrite, no package-manager change, no design-library replacement across the entire repo, no routing migration, no backend/API changes, no forced conversion from static to SSR, and no new social features** merely to demonstrate design sophistication.
7. Add only the minimum libraries actually needed. Prefer reusing currently installed Motion, shadcn-style primitives, Radix or equivalent, Tailwind, and icon assets. Audit before selecting additional tools.
8. Maintain robust, accessible **zero-animation fallbacks** for every interaction. Critical booking, refund, or payment information must not depend on motion, haptics, sound, or color alone.
9. Every phase requires before/after captures, accessibility/performance checks, regression tests, and a concise change log. Work in incremental pull requests or reviewable commits and supply an easy rollback path.
10. Where the current app or documentation indicates a screen or feature is only a mock, design it as a mock. Do not accidentally enable fictitious messaging, reviews, ratings, confirmations, card transactions, or promotional performance claims.

**Definition of success:** Vaghty feels like a coherent installed mobile application on ordinary phones, remains functional as a browser app, stays fast on mid-range Android devices, and makes the reservation journey *more understandable* than before.

---

# 1. Product North Star

## 1.1 The feeling we are creating

**“Instagram-familiar interaction, Apple-like refinement, Vaghty-specific trust and usefulness.”**

Users should not be consciously admiring the animation library. They should feel that everything is where they expected it to be, every tap immediately responds, movement explains the change, images are beautifully composed, and the app stays calm when money or appointments are at stake.

The experience should communicate five qualities:

| Quality | Visible behavior | Failure to avoid |
|---|---|---|
| **Familiarity** | Profiles, circular highlights, media grids, predictable back navigation, bottom tabs | Relearning basic UI or imitating Instagram's irrelevant social features |
| **Tactility** | Instant pressed states, restrained springs, swipable sheets, clear selection | Buttons that visually click but fail to commit |
| **Continuity** | Contextual transitions maintain what was selected and where the user was | Full-screen flashes, lost scroll position, jarring rerenders |
| **Trust** | Honest pricing, explicit payment status, understandable policies, strong accessibility | Manipulative urgency, fake reviews or availability, distracting payment effects |
| **Calm premium finish** | Typography, rhythm, depth, authentic media, light/dark consistency | Heavy glassmorphism, over-saturated gradients, endless animations |

## 1.2 Different emotional modes for different tasks

- **Discovery / provider public profile:** expressive, photographic, social, inspiring, scroll-friendly.
- **Service selection / booking:** focused, confident, structured, low cognitive load.
- **Payment / cancellation:** exceptionally calm and explicit; motion must never obscure terms.
- **Provider day / calendar:** productivity-oriented, dense where appropriate, quick action and undo.
- **Provider profile editor / media:** creative and tactile without burying business controls.

**Principle:** The application can feel delightful throughout, but the *visual intensity* changes with the stakes. The checkout should not look like a reels feed.

## 1.3 What Instagram contributes — and what it does not

**Borrow interaction patterns:** circular highlights, grid content, full-bleed media viewer, swipeable multi-image posts, profile-as-destination, easy share/save, sticky top identity, responsive icon feedback, one-thumb exploration, predictable back behavior.

**Do not copy:** logos, icon illustrations, exact assets, layout pixel-for-pixel, deceptive follower counts, engagement addiction loops, infinite feed as a substitute for finding a service, or unrelated social mechanics. Vaghty must make a **direct path from inspiration to verified bookable availability** its recognizable difference.

---

# 2. Baseline Audit — Preserve the Strong Foundation

The supplied assets establish the following existing vocabulary, not proof that every element is implemented in production:

| Existing foundation | Preserve | Improve |
|---|---|---|
| Fire/ochre brand and warm neutrals | Orange action and semantic palette; restrained accents | Better tonal layering and consistent color contrast |
| Semantic tokens / themes | L1 primitives, L2 semantic mappings, L3 components; dark/compact modes | State matrix and theme coverage across all components |
| Persian first | Vazirmatn, selective Lalezar, RTL, Persian date/number examples | Mixed RTL/LTR text, mobile reading rhythm, accessible numerals |
| Motion lab | 80ms press; 160ms fast; 240ms base; 400ms slow/spring | Named motion choreography and interruption rules |
| Mobile shells | 390px phone reference, sticky app bar, bottom navigation, sheet / CTA | True full-viewport behavior, safe areas, keyboard avoidance, scroll retention |
| Product primitives | Slots, date strip, bookings, calendar, cards, statuses, profiles, staff, CRM | More consistent feedback and state transitions; fewer visual inconsistencies |
| Provider example | Today, Calendar, Services, Clients, Growth, Assistant | Task-oriented information architecture appropriate to active feature set |

### Baseline artifacts the agent must deliver first

- Screen/route matrix separated into public customer, logged-in customer, provider, administrative, and marketing surfaces.
- Component dependency map: what is already installed versus duplicated.
- Inventory of all places defining local colors, radii, typography, animation duration, safe-area padding, overlays and z-index.
- Screenshots and short interaction recordings on representative **320/360/390/430px** mobile viewports, plus tablet and desktop.
- List of functional flows and tests that must remain untouched, including login, service duration calculations, time-slot holds, booking, payment, cancellation, provider calendar, and navigation deep links as applicable.
- Status distinction: currently live, partially implemented, placeholder, design prototype, or planned.
- Prioritized gaps, potential regressions, and dependencies. Do not start with a giant component replacement.

---

# 3. Mobile-First Design System Upgrade

## 3.1 Visual hierarchy and spatial rhythm

**Goal:** A screen should be graspable at a glance, even while walking or holding the phone in one hand.

- Establish one primary action per surface; secondary actions must look secondary.
- Use a coherent spacing rhythm derived from existing 4/8/12/16/24/32px primitives rather than improvising margins.
- Use generous separation *between semantic groups* and deliberate compactness *within lists*; do not apply oversized card padding to an appointment timeline.
- Prefer clear edge alignment and strong text grouping to decorative borders.
- Support fluid widths, variable device heights, text scaling, landscape use, and split-screen. A design for 390px is a reference, not a hard-coded phone canvas.
- Design around ergonomic reach. Booking CTAs can be in a bottom action region; primary navigation stays predictable; avoid essential controls trapped near the upper corner.
- Use stable image aspect ratios, reserved loading space, and predictable sticky boundaries.

## 3.2 Depth — a *three-layer* language, not blur everywhere

| Layer | Appearance | Appropriate use |
|---|---|---|
| **Canvas** | Warm light background / darker base in dark mode | Primary scrolling page |
| **Raised surface** | White or slightly contrasting surface, hairline separator, tiny elevation | Cards, selectable service rows, schedule details |
| **Overlay surface** | Meaningful shadow + optional restrained scrim / backdrop treatment | Sheets, menus, gallery, temporary critical decisions |

Depth cues should come primarily from **contrast between surfaces, layer order, framing, subtle shadows, and motion continuity**. Avoid multiple stacked translucent blur panels, constant gradient backgrounds, huge floating islands, and high-cost animated filters.

Use a glass-like material only where it visibly improves context retention (e.g., a lightweight sticky top bar or media viewer overlay). Never let text contrast degrade under changing imagery. Blur must degrade gracefully when unsupported or expensive.

## 3.3 Typography and content

- Keep **Vazirmatn** as the default UI font. Use **Lalezar sparingly** for a few expressive headings—not dense business data, forms, prices or status labels. Retain Archivo where the established design system uses English.
- Recommended mobile reading targets (starting hypotheses, tune visually): body ~16px, secondary text ~14px, minimum routine metadata ~12px only if legible and noncritical; 1.5–1.85 line-height according to language and context.
- Use tabular numerals for amounts, time, and calendars. Preserve clear distinction between service price, deposit, guarantee fee, and remaining balance.
- Avoid center-aligning long Persian descriptions; keep headings, labels, price totals and action text visually consistent in RTL.
- Prevent unexpected rearrangement of phone numbers, `@username`, route fragments, Latin brand words, percentages, dates, and mixed Persian/Latin amounts.
- All primary buttons should have concrete verbs: e.g. `رزرو نوبت`, `انتخاب ساعت`, `تأیید و پرداخت` rather than ambiguous `ادامه` when context may be lost.

## 3.4 Color / accessibility

- Keep brand orange special: primary action, active choice, editorial emphasis. Do not coat entire screens in orange.
- Keep success, warning, error, refund, held slot, sponsored, no-show, and selected states semantically distinct. Use icons/text as well as color.
- Test light and dark themes separately. Muted text cannot become illegible in the pursuit of a low-contrast fashionable look.
- Conform to **WCAG 2.2 AA** targets as practical baseline: at least **4.5:1 for normal text**, 3:1 for large text; sufficient indicators and keyboard/screen-reader semantics. Use ≥44×44 CSS px as a **design target** for primary touch hit areas wherever layout allows; WCAG AA target-size minimum is **24×24 CSS px with specified exceptions**, not 44px.

## 3.5 Photography, media and visual taste

- Authentic provider work should be the dominant visual attraction. Keep image cropping consistent within galleries but enable full original inspection.
- Define editorial image slots: business avatar; portrait gallery thumbnails; square/4:5 portfolio cards; 9:16 story/video; before–after comparisons; environment photos.
- Provide art direction and quality guidance (lighting, crop, portrait focus, clean cover image), but never alter a provider's actual work to misrepresent results.
- Image skeletons must match final media dimensions. Avoid shimmer across a whole infinite scrolling screen.
- Support missing, blurry, portrait, landscape, and low-resolution uploaded content with graceful fallbacks rather than broken frames.
- Video previews: show a poster immediately; fetch/play only when visible and permitted; usually muted; meaningful motion only; user can pause; respect Save-Data/low battery where practical and reduced-motion preference; never play six videos simultaneously.

---

# 4. Application Shell — Make a PWA Feel Installed

## 4.1 Persistent app frame

- Full available viewport without an artificial phone frame in production.
- Persistent and consistent bottom navigation on appropriate authenticated root tabs. Hide or transform it in full-screen gallery, focused booking, keyboard-intensive, or sensitive payment screens when context warrants.
- Safe-area-aware top/bottom bars so nothing collides with device notches, system gesture areas, or software keyboards.
- Use page-level scrolling that feels natural; avoid nested scroll traps, inadvertent body scroll behind dialogs, and bounce conflicts.
- Retain scroll position and selected tab state where expected when switching tabs or returning from a detail screen.
- Deep links (`/business/@username` and other established routes) must open the correct destination with direct-load, refresh and browser-history behavior intact.
- Show the current user's mode clearly: customer-facing public discovery is not the provider control panel. Never mix administrative actions with public browsing by accident.

## 4.2 Navigation model

**Public customer profile (most important destination):** recognizable Instagram-like profile header, avatar, location/category, verified label only when actually verified, rating only when backed by legitimate reviews, bio, primary booking action, secondary contact/directions, circular highlights, media grid, services, people, address. The booking action remains accessible as the user explores.

**Customer app (suggested only if current IA permits):** Discover · My Bookings · Messages · Profile. Do not add an empty Messages tab before genuine messaging exists.

**Provider app:** The supplied provider demo has Today · Calendar · Services · Clients · Growth · Assistant (six). The later product proposal suggests Today · Calendar · Messages · Clients · My Page (five). **Treat this as an IA decision to validate, not a license to force one.** Default to approximately four or five major destinations, keep less-frequent management screens accessible via profile/menu, and preserve existing routes throughout any navigation reorganization. Test task-finding before moving sections.

**Navigation rules:** active tab is unmistakable; back returns in the expected direction; tap selected tab may return to top by convention; no surprise double back exits; no intercepting platform/browser swipe-back unexpectedly.

## 4.3 PWA installation and branding

- Verify manifest, standalone display, app naming, startup background, theme color, icon assets (including maskable coverage where supported), splash/loading appearance, and update handling.
- Ensure no flash of a blank white page between branded splash and the first loaded shell, including dark mode and slow-start conditions.
- Distinguish `browser`, `installed standalone`, and `offline` states in QA. The same route should remain useful in each.
- Installation prompts should appear only after demonstrated value (e.g., confirmed appointment or repeat usage); do not interrupt the first booking step.
- On iOS, support user guidance appropriate to Safari and **Add to Home Screen**; do not assume the same programmatic install event exists as on Chromium Android.
- Provide a safe update experience: version check when returning to app; avoid mid-payment forced refresh; explain when restart/update is needed.
- Handle external payment providers, maps, phone links, and authentication returns with explicit navigation and state reconciliation when leaving an installed app.

## 4.4 Offline is an honest capability, not a visual trick

**Allowed while offline:** previously downloaded app shell, static icons/fonts, suitable generic imagery, an offline state screen, perhaps *carefully scoped* recently viewed public information with a clear “last updated” timestamp.

**Not allowed to masquerade as working offline:** confirmed live slot availability, new reservations, deposits, payment success, cancellations, refunds, or irreversible provider calendar actions.

- A disconnected user should see a polished in-app offline screen and retained navigation where safe—not an unstyled browser network error.
- If a cached provider profile is shown, clearly mark availability as unavailable/unverified until connection returns.
- Queue local unsaved *draft text only when appropriate and privacy-safe*, but never silently queue bookings/payments and later claim success without a new confirmed server response.
- Do not broadly cache personally identifiable information, client CRM, payment responses, privileged APIs, or authentication-sensitive pages.
- Reconnection should refresh state carefully, not replace an in-progress booking or silently wipe unsent form content.

**Principle:** It should *look* like an app when offline while remaining truthful that booking and payment require the server.

---

# 5. Motion Design Language — Intentional, Natural, Interruptible

## 5.1 Motion principles

1. **Action → feedback immediately.** The touch response happens before the network result.
2. **Movement explains structure.** A card opening into a detail view should visually connect the two views.
3. **More frequent = less elaborate.** Repeated taps deserve small feedback, not ceremonies.
4. **Motion should be interruptible.** Users can navigate, cancel, reverse direction, or dismiss during noncritical transitions.
5. **Functional outcome > animation.** Payment success follows validated server state; the animation never determines it.
6. **Accessible alternatives.** Reduced-motion setting suppresses large translations, parallax, looping decorative video, and spatial swoops while preserving instant clarity and optional opacity transitions.

## 5.2 Motion token proposal

Preserve and expand the current established timings instead of replacing them. These are **recommended design-system targets, not hard browser requirements**; fine-tune through device testing.

| Purpose | Suggested time | Behavior | Typical example |
|---|---:|---|---|
| Touch/press | **80–120ms** | subtle compression, fill/opacity | save icon, service selection |
| Small state | **140–180ms** | fast easing | tab underline, checkbox, badge |
| Standard transition | **200–260ms** | ease-out | section change, menu entrance |
| Panel / sheet | **260–360ms** | touch-linked spring / deceleration | service selector bottom sheet |
| Hero/shared element | **320–450ms** | calm physical continuity | portfolio tile → full viewer |
| One-time confirmation | **350–600ms max** | deliberate, restrained | real confirmed appointment |
| Loading indicator | While genuinely pending | unobtrusive; no fake percent | booking submission |

The existing `80 / 160 / 240 / 400ms` tokens remain the initial canonical anchors. Create named intent tokens only where genuinely needed. **Do not add arbitrary delays so that animations are visible.** Avoid scale bounces on every tap; damp springs for booking/finance.

## 5.3 Interaction animation catalog

| Interaction | Motion specification | Reduced-motion fallback | Important constraint |
|---|---|---|---|
| Bottom tab change | active indicator glides; content fades gently | instantaneous panel + active state | navigation completes even if animation skipped |
| Button tap | immediate subtle pressed depth/scale | highlight/pressed color | touch target stays stable |
| Save/favorite | icon fills and settles once | state change without motion | actual persisted result distinct from pending |
| Circular highlight | ring responds; viewer opens contextually | direct viewer open | keyboard and close control remain available |
| Gallery grid → image | shared-element growth, background dims | direct lightbox | preserve back destination and scroll position |
| Photo carousel | direct drag, snapping, velocity-aware | direct snap | do not hijack vertical feed scrolling |
| Service selection | selectable row and price summary update in place | instant selected state | aggregate totals remain server-compatible |
| Date selection | indicator glides, slot panel gently swaps | instant swap | keep time visible and don't display stale slot as available |
| Slot hold | clear held status and valid server timer | same status text | timer based on server validity, never an invented countdown |
| Bottom sheet | follows finger, snaps to useful heights | open/close without travel | scrollable content + correct keyboard focus |
| Filter/search | subtle chip state and results transition | instant results | no UI flicker per keystroke |
| Pull-to-refresh | tactile resistance and clear loading state | explicit refresh affordance | only if scroll conflict-free and supported |
| Booking submit | immediate pending indication, no false success | pending label | prevent duplicate submits and reconcile responses |
| Booking confirmed | concise check drawing and stable receipt | immediate confirmed receipt | only after authoritative success |
| Slot collision | available slot exits; alternatives appear | clear error + suggested slots | don't blame the user; never auto-book another slot |
| Calendar drag | lift → move preview → settle / rollback | accessible move action menu | server conflict and undo preserved |
| Toast / undo | short vertical appearance, readable duration | static toast | undo works; never cover primary bottom CTA |
| Story/video viewer | restrained media crossfade / swipe | direct switch | controls + pause + close accessible |
| Offline/reconnect | discreet banner or state change | same text | never animate away data integrity problems |

## 5.4 Advanced motion techniques — appropriate scope

**High-value:** shared-element transitions, contextual underlines, velocity-aware sheet snapping, small spring response to direct manipulation, light exit animations, visual continuity when selection changes, unobtrusive progress, status morphs, contextual return to previous item.

**Selective, not global:** scroll-linked hero effects, animated SVG illustrations, parallax behind media, custom gesture recognizers, elaborate route transitions. These should be tested for performance and task clarity.

**Avoid for the core app:** continuous gradient movement, excessive page-entry cascades, whole-app smooth-scroll hijacking, floating decorations over booking fields, 3D transforms on routine cards, hover-only interactions on touch screens, lengthy success sequences, dramatic animation between every tab.

## 5.5 Animated video and delight

Use **three tiers**:

- **Tier A — CSS / existing Motion**: 90% of interaction feedback, state transitions, focus indicators, small transformations, overlays.
- **Tier B — animated vector assets (dotLottie or Rive)**: a few high-value moments, such as a compact branded empty state, graceful confirmation emblem, first-provider-onboarding milestone; triggered only as needed, static fallback always available.
- **Tier C — real video media**: provider portfolios, genuine before/after clips, story-style showcases; stream efficiently, use poster frames, viewport-aware loading, captions and playback controls. This is *content*, not a substitute for UI controls.

A branded confirmation animation should be **played once when the server confirms a booking**, not automatically each time a user revisits their booking receipt. The receipt must be usable before the animation finishes.

---
# 6. Screen-by-Screen Experience Specifications

The following is a **design enhancement backlog**. A visual task must not invent a backend feature, route, or database record merely because the UI concept includes it. If something does not exist, document the target and keep it behind a clearly labeled prototype or feature flag.

## 6.1 Public business profile — the flagship screen (P0)

**Reference route:** `vaghty.com/business/@username` where this route is supported in the current project.

### Visual composition

- Minimal compact top bar showing page identity, back affordance where applicable, share/save/more actions, and no redundant app chrome.
- Strong recognizable avatar and business name; verified mark only when actual verification data supports it; category, district, and location are scannable.
- Familiar Instagram-like summary: useful metrics such as review count, staff count and services. Do not substitute follower counts for service credibility; unverified metrics stay hidden or labeled as sample data in a prototype.
- Short bio with clear truncation/expand affordance, consistent Persian line breaks, and readable links/handles.
- Prominent, honest “next available” indicator when the system has fresh availability, otherwise neutral `مشاهده زمان‌های خالی`.
- The main **رزرو نوبت** action is visible near the identity and remains conveniently available without swallowing the screen; secondary contact and directions are balanced.
- Circular highlight collections can represent `نمونه‌کار`, `قبل و بعد`, `فضای سالن`, `خدمات`, `تیم`, `آدرس` when content exists.
- Services should remain easy to reach without scrolling through endless media: use a visible section switcher or anchored section row when the underlying content justifies it.
- Portfolio grid should feel photographic, edge-aligned, and familiar while preserving layout stability.
- Customer reviews and provider replies only if real and permissioned. Sponsored placement must be labeled explicitly.

### Signature moments

- Tap circular highlight → story/detail viewer seems to emerge from the circle; close returns to the exact originating profile position.
- Tap media thumbnail → it expands into a full-screen viewer with lightweight controls and image navigation, not a new unrelated page with an unexpected back target.
- Tap Book → selection panel reveals the available services; the user understands they remain on the same provider profile.
- Save/share gives clear local feedback but must not announce persisted success before acknowledgement.

### Acceptance

A new customer can identify what this business offers, where it is, what it costs, and how to book without hunting through unrelated tabs; returning from media restores the scroll location and selected section.

## 6.2 Discover / local marketplace (P1 or when present)

- Comfortable full-screen discovery on mobile: strong search, recent/nearby context where authorized, visible filters for category/price/location/availability.
- Use editorial portrait or landscape cards that show *actual work*, with name, location, category, trustworthy social proof when available, and clear service/booking affordance.
- Preserve user's search/filter state when navigating into a provider profile and back.
- Filter interaction on phones uses a well-designed bottom sheet; applied filters are visible as removable chips.
- Optimize informative scanning; do not replace discovery with addictive infinite reels unless product data supports that approach.
- Graceful empty, no-match, permission-denied, and network-unavailable states with productive recovery actions.
- An ad/promoted result must remain distinguishable and shouldn't resemble an organic top ranking without disclosure.

## 6.3 Media gallery, highlights and video (P1)

- Consistent gallery cover, grid, swipeable multi-image media, and immersive lightbox.
- A story viewer should have obvious close, next/previous, pause, and context links. A timer is optional; do not auto-advance away from important instructions or service details.
- Avoid using double tap as a necessary action; preserve visible save/book controls.
- Link a real media item to its applicable service only when a relationship actually exists; the “Book this look” pattern is a product enhancement requiring approved mappings.
- Show image/video placeholders that avoid layout shift. On slower devices, static thumbnails should remain useful even without auto-play.
- Make loading, muted sound, and buffering states transparent.

## 6.4 Service selection — high-stakes transition (P0)

- Display service name, concise description, duration, total price, provider if relevant, and deposit conditions in a scannable list.
- Service multi-select shows a **living summary**: services selected, total duration, base service price, any legitimate fee, and next action.
- Selected items visibly change state in-place. Summary values settle smoothly rather than popping, but must remain correct under rapid toggles.
- Protect against user confusion when services cannot be combined, durations do not fit, or a service requires consultation.
- If the provider offers many services, group/filter them without burying the main popular offerings.
- Bottom CTA floats *above the safe area* and remains visible while appropriate; it cannot obscure the last row or keyboard.
- Never make a fee disappear until the last checkout screen. Price transparency is part of the premium experience.

## 6.5 Date, time and staff selection (P0)

- Use a familiar compact date strip with today/next days and direct calendar access; Persian Jalali date and Tehran time zone as required by product settings.
- Highlight selected day, time zone, available versus unavailable, held and expired slots distinctly.
- Show a meaningful reason for unavailability when known. Do not make disabled slots look available until touched.
- Time-chip selection should respond instantly; server-backed availability can show a contained refreshing/pending state without completely blanking the calendar.
- Provide a “first available” affordance if the underlying feature exists.
- Under changing server availability, preserve the customer's selected services and offer real alternative times rather than resetting the entire flow.
- Gestures can move between days, but visible date arrows and calendar picker remain first-class alternatives.

## 6.6 Booking confirmation, deposit and payment (P0)

This screen should be **more restrained, not more spectacular**.

- Clear appointment identity: business, service(s), professional, Jalali date, hour, duration, location.
- Itemized money: services subtotal, chosen deposit amount, legitimate booking/guarantee fee where applicable, amount charged now, remaining balance, and terms.
- Explain refund and cancellation policies in simple language and provide a reviewable policy detail view before commitment.
- The final action communicates the actual next step: `تأیید رزرو`, `پرداخت ...`, or whatever follows current rules; don't say `رزرو شد` when server/payment is pending.
- Use loading state that doesn't shift the CTA, protects against duplicate taps, supports reopening after external payment, and handles time-slot expiry.
- Payment redirects, network drops and back navigation require honest recovery, payment-status lookup, and no false double charge or double booking.
- Only after confirmation: restrained check animation, stable receipt details, calendar/add-to-calendar/share directions if implemented.
- Failed, pending, expired, cancelled and refunded states must be as visually polished as successful ones.

## 6.7 Customer bookings and history (P1)

- Upcoming booking cards prioritized by next date and relevant actions; historical entries scan easily.
- Status labels must be text-plus-color: awaiting provider, payment pending, confirmed, completed, cancelled, refund pending, refunded, no-show if applicable.
- Expand from booking card to detail sheet/page without losing list position.
- Reschedule/cancel actions are clear and never disguised as destructive swipes. Ask for confirmation and expose policy impact *before* irreversible action.
- If no bookings yet, offer discovery or provider-link entry rather than meaningless empty decoration.

## 6.8 Provider 'Today' — calm command center (P0)

- Show next appointment and urgent pending actions first. Make urgent operational needs easy to distinguish from marketing prompts.
- A day's schedule should scan by time and current status; ensure long Persian client names truncate gracefully without hiding the time or status.
- Present just the top 1–3 actionable business metrics. Don't overwhelm the working barber with dashboards.
- Inline action buttons remain large enough for active shop-floor use, including gloves/wet hands context when relevant.
- Visual state transitions for appointment check-in, payment received, no-show, and reminders follow actual authorization and server confirmation.
- Empty time is an opportunity but not a reason to fill the screen with aggressive upselling.

## 6.9 Provider calendar — dense tool, native gestures (P0)

- Day view is the primary mobile work mode; week/employee columns are compact and horizontally navigable with clear visible cues. Month can emphasize heat-map summary.
- Current-time marker is readable; event cards show client/service/status; conflicts and buffers are not visually conflated with bookings.
- Tap an event → detail bottom sheet; long press or drag when supported → temporary lift, ghost placement, guide rails, snap suggestion.
- **Drag is provisional.** Never show the new appointment as final before server collision check and successful update. If rejected, clearly roll back and suggest alternatives.
- Preserve the existing undo window if implemented, and test rapid successive edits, conflicting edits from other sessions, and expired holds.
- Add equally capable explicit buttons for 'Move appointment' and time change; drag must never be the only accessible method.
- Avoid scroll/drag gesture fights inside vertical timeline and horizontal team columns; start drag only with clear intention/handle/long press as validated on real devices.

## 6.10 Provider services, clients, business and finance (P1)

**Services:** scannable grouping, edits via controlled sheet or page, immediate row selection/edit affordance, visible publish state, predictable save/undo, no surprise values when a form opens.

**Clients / CRM:** search-friendly compact list; client detail keeps notes private; respect privacy, authorization and number masking where warranted. No public exposure of private notes or risk labels.

**Business/profile editor:** attractive progress indicator for business setup; show preview of public card/profile but label draft versus published accurately. Uploads should show true progress/failed retry, crop preview and image-quality hints.

**Growth / money:** meaningful transaction and campaign insights presented calmly; data clarity beats decorative charts. Use honest sponsored labels. Don't animate revenue counters to imply new earnings from UI transitions.

**Messaging / AI assistant:** if currently implemented, retain conversation context, delivery states, readable typing/input, keyboard-safe composer, accessible status feedback, and explicit confirmation of tools that change appointments or money. If not implemented, do not fabricate working messages or agent actions.

---

# 7. Component and Library Selection — Prefer Composition Over Dependency Sprawl

**Decision protocol:** check what's already installed and in active use first. A good custom component backed by established primitives is often better than importing a whole new library for a single animation.

| Tool / library | Recommended role | Adoption level | Rationale / guardrail |
|---|---|---|---|
| **Existing shadcn/ui components** | Buttons, sheets, dialogs, cards, fields, tabs, skeletons, menus | **Primary foundation if already in repo** | Customizable ownership; do not wholesale reinitialize or replace existing components. |
| **Radix UI primitives** | Accessible behavior, focus management, overlays, menus | **Keep if already installed** | Current proposal mentions Radix; preserve dependencies in use. |
| **Base UI** | Alternative accessible primitives, especially a modern drawer/sheet | **Optional, not a reason to migrate** | Newer shadcn variants may use Base UI instead of Vaul; inspect version/underlying primitive before choosing. |
| **React Aria Components** | Rich accessible controls or internationalized interaction requirements | **Selective alternative** | Don't mix competing control systems without a documented reason. |
| **Motion for React (formerly Framer Motion)** | Primary controlled UI animations, shared layout, gestures, exits | **High-value / likely present** | Prefer purposeful transforms/opacity and respect reduced motion. No giant route-wide animated wrapper by default. |
| **Native CSS transitions / Web Animations** | Simple feedback and cheap non-React decoration | **Default for trivial states** | Avoid overusing a JS animation engine for every hover/press. |
| **View Transition API** | Selected page/media transitions where well-supported | **Progressive enhancement / pilot** | Check browser/Next.js behavior, interaction interruption, fallback, history and focus management. Don't force it alongside Motion for the same transition. |
| **shadcn Drawer / Base UI Drawer / existing Vaul** | Swipeable bottom sheets | **Choose one existing-compatible approach** | Versions differ: Radix-based shadcn drawer uses Vaul; newer Base UI version uses Base UI. Don't mix or silently migrate. |
| **Embla Carousel** | Portfolio, before-after gallery, media cards, date strip where needed | **Recommended if existing native scroll snap insufficient** | Good React/touch behavior and RTL option; keyboard controls and indicators still required. |
| **Lucide** | General consistent icon system | **Use as complement to existing icon set** | Keep optical size/stroke consistent; mirror only directional icons in RTL. |
| **Sonner or existing toast system** | Responsive feedback, errors, undo | **Optional** | Keep existing working toast layer if it already supports accessibility, actions, z-order and safe areas. |
| **Rive** | Interactive state-machine illustration for a signature brand moment | **Optional and deferred** | Good when one animation reacts to multiple states; heavier authoring/runtime than ordinary UI motion. |
| **dotLottie React** | Short branded vector illustration/confirmation/empty state | **Optional and deferred** | Deliver a static fall-back; load only when needed. Never loop attention-grabbing vectors on operational screens. |
| **dnd-kit or existing calendar dragging solution** | Provider drag/reorder where required | **Only if needed; audit existing implementation** | Gesture correctness and server validation matter more than motion. |
| **Serwist (or current service worker solution)** | Offline shell/cache strategy if missing | **Conditional PWA enhancement** | Must fit existing Next.js build/deploy setup; do not change architecture casually. |
| **Existing design tokens / Tailwind** | Visual system, responsive layout, theme, CSS logical properties | **Keep** | Preserve named color and spacing primitives; migrate local style inconsistencies gradually. |

### Selection priorities

1. **Mandatory to assess:** existing tokens and UI primitives, Motion, safe-area treatment, accessibility, PWA manifest/service worker, iconography.
2. **Strong additions only when a gap exists:** one bottom-sheet implementation, one accessible carousel layer, one reliable toast mechanism.
3. **Optional visual accents:** Rive, dotLottie, sophisticated shared-element navigation. Build proof-of-concept first, measure CPU/bundle impact, then decide.
4. **Avoid:** multiple competing animation frameworks, several sheet libraries, generic UI kits with their own visual brand, three global icon sets, mandatory large video backgrounds, full-page smooth-scroll libraries for normal app navigation.

### Version-aware note (October 2026)

The official shadcn docs currently expose different drawer implementations: Radix-themed drawers built on **Vaul**, and Base UI variants built on **Base UI**. The correct choice depends on *the existing project's actual components and versions*, not on the newest blog post. Embla docs show a stable v8 branch and v9 release candidate; use a production-suitable release compatible with this repo, not a blindly selected prerelease.

---

# 8. Interaction Feedback and State Design

Every reusable interactive component must specify the same state vocabulary:

| State | User must perceive | Implementation acceptance |
|---|---|---|
| Default | what the control does | distinguish interactive from static |
| Pressed / active | tap registered now | immediate local feedback |
| Focus-visible | keyboard focus location | visible and distinguishable from selection |
| Selected | committed local selection | text/color/icon; deterministic after rerender |
| Pending | work is in progress | no false success; duplicate actions guarded |
| Success | authoritative result | live state and optional brief flourish |
| Failed | what went wrong, what to do | readable error, retry/alternative |
| Disabled | unavailable action and often reason | not presented as actionable |
| Offline | connectivity limits | honest capability boundaries |
| Updated externally | stale value refreshed | user context and choices retained |

## 8.1 Press feedback

- Touch feedback should feel *on contact*, even if the network is still processing.
- Disable repeat submits during operations that cannot safely repeat. Keep the loading button the same width/position.
- Interactive rows have a larger invisible tap area than the icon they contain.
- Don't use fake haptic promises. Browser vibration support differs; treat haptics as progressive enhancement on supporting devices, never required.

## 8.2 Toasts, banners and destructive actions

- Toasts are for nonblocking confirmation or undo; banners/panels for actionable problems; dialogs for high-impact irreversible decisions.
- A booking failure cannot disappear silently after a short toast. Show a durable explanation if the next step depends on it.
- Destructive cancellation or irreversible schedule modification must show consequences *before* confirmation.
- On mobile, place transient feedback above or away from sticky booking CTA and system gesture bar.
- Honor screen-reader announcements with appropriate urgency; don't use a live region for purely decorative motion.

## 8.3 Skeletons versus spinners

- Skeletons: first-load layout with known geometry; real media ratios and text hierarchy.
- Spinners/progress: short local network actions whose structure is unchanged.
- Persistent slow state: clear text (`در حال بررسی زمان...`) plus recovery controls, no fake numerical progress.
- Keep old valid results visible during refresh when appropriate; make staleness explicit instead of forcing a blank loading view.

---

# 9. RTL, Accessibility, and Ergonomics

## 9.1 Persian and bidirectional layout

- All primary screens must be genuinely RTL; direction cannot be simulated with global horizontal flips.
- Navigation arrows, chronological spatial meaning, carousel direction, swipe affordances, date strip, and sheets must each be reviewed in RTL on device.
- Directional chevrons and back arrows may mirror; cameras, scissors, clocks, location pins, logo marks and other non-directional pictograms must not.
- Preserve LTR order where semantically needed for phone numbers, URLs, usernames, card reference numbers and some numeric records.
- Validate the Jalali calendar's date math and correct time zone independent of mere numeral rendering; avoid converting server timestamps according to the viewer's unintended local time.
- Content can be Arabic-script but still require specific Persian glyphs and punctuation checks (ی/ي, ک/ك, digit styles); do not silently normalize persisted user information in a UI refactor.

## 9.2 Essential WCAG experience

- All active controls operable by keyboard, with focus order that matches visual order.
- Sheets and dialogs correctly move and restore focus, trap focus when modal, close with supported mechanisms, and avoid inaccessible background content.
- Screen-reader names for icon-only share, save, more, next/previous and close actions.
- Text alternative/captions for meaningful images and videos; decorations silent.
- Visible focus indicators; don't remove them for aesthetic reasons.
- Large enough targets and breathing room; design target ≥44×44 CSS px on important touch controls, with WCAG 2.2 AA target-minimum compliance evaluated separately.
- Text scaling to 200% and reflow without functional loss wherever possible; avoid clipping action buttons under keyboard or dialogs.
- Color is never the sole indicator for payment, booking, availability, verification or cancellation.
- Honor OS `prefers-reduced-motion` across the whole app, including video auto-play and loading ornaments where feasible. Offer no-motion graceful behavior when animations cannot run.

## 9.3 Keyboard, browser and device quirks

- Soft keyboard should not cover the active input or bottom CTA; sheets can grow or scroll appropriately.
- Test Safari iOS, iOS home-screen installed mode, Chrome Android browser and installed mode, and desktop pointer/keyboard.
- Ensure app-header/footer fixed positioning remains correct during keyboard open, address-bar collapse, dynamic viewport changes, device rotation, and browser back-swipe.
- Native scrolling, pinch-to-zoom for imagery, text selection, accessibility zoom and OS swipe gestures must not be disabled for visual convenience.

---

# 10. Quality, Performance and Measurement

## 10.1 Standards and performance gates

Treat “feels native” as something to measure on **realistic mobile hardware**, not only in a high-end desktop simulator.

| Metric / quality | Target / guardrail | Provenance |
|---|---|---|
| LCP | ≤ **2.5s** at p75 for field users | Google Core Web Vitals good threshold |
| INP | ≤ **200ms** at p75 for field users | Google Core Web Vitals good threshold |
| CLS | ≤ **0.1** at p75 for field users | Google Core Web Vitals good threshold |
| Animation smoothness | Aim for perceived 60fps on mid-range phones, with graceful degradation; do not promise universal 120fps | Design goal, not a guaranteed platform threshold |
| Tap response | Immediate pressed feedback, independent of eventual API response | Design acceptance hypothesis |
| JS/media footprint | Set page-specific baseline and avoid material regressions; lazy-load video/optional animation engines | Project budget to be measured, not invented global bytes |
| Main flows | No business logic regressions, no duplicate payment/booking, no lost back navigation | Hard product gate |
| Accessibility | WCAG 2.2 AA-oriented review; keyboard, screen reader and reduced-motion journeys pass | Accessibility gate |
| Offline | Usable offline shell; server-owned actions clearly unavailable | PWA truthfulness gate |

**Important:** Google's CWV numbers are web performance definitions, not proof of perceived delight. Do a human usability review as well.

## 10.2 Performance design decisions

- Default animation properties to **transform and opacity**; use layout animation libraries consciously instead of animating large top/height/width changes every frame.
- Avoid animating large blurs, complex shadows, expensive filters, and high-resolution media simultaneously.
- Lazy-load viewer, video runtime, and optional signature animations. Initial booking/profile content should not wait for Rive or large motion dependencies.
- Give every image a stable expected dimension or ratio; use responsive sizes, pre-sized thumbnails, and appropriate modern compression.
- Fonts must be subsetted or loaded efficiently with sensible fallback metrics; don't let typography block the entire mobile shell.
- Disable decorative video offscreen and on reduced motion / constrained connectivity where practical.
- Avoid costly re-render storms during drag, rapid date swipes, and list scrolling. Virtualize only where measured list size warrants it and accessibility is preserved.
- Ensure smooth drag doesn't mask an API bottleneck; show truthful busy states.
- Prefer adaptive fidelity: subtle motion on low-power devices over dropped frames.

## 10.3 What to test

**Screens**: public profile, discover, gallery, service picker, slot picker, booking summary, payment return, booking receipt, customer bookings, provider Today, calendar, client details, management screens that actually exist.

**Widths and contexts:** 320 / 360 / 390 / 430px phones; 768px tablet; 1024px+ desktop; portrait/landscape; very short viewport; text scaling.

**Environment:** iOS Safari browser, iOS installed PWA, Android Chrome browser/installed PWA, keyboard-only desktop, screen readers where possible, fast/slow network, offline/reconnect, hot/cold app start, dark/light, reduced motion, low memory.

**Interaction stress:** tap quickly 3 times, slow payment redirect, stale availability, switch service mid-refresh, close sheet while loading, back swipe during transition, drag across unavailable calendar cell, resize with sheet open, reopen deep link, unlock after app has been backgrounded, rotate while a media viewer is open.

**Design review:** Ask 5–8 actual target users to perform a representative first booking and provider schedule task where feasible; log confusion and hesitation rather than asking only whether the UI looks pretty. This is a proposed lightweight usability sample, **not statistical validation**.

## 10.4 Outcome metrics for iterative improvement

- Visitor → starts booking; starts booking → confirms booking; conversion by entry source and device.
- Median and p90 time to select service, choose time, and reach an authoritative reservation result.
- Booking errors per 100 attempts, duplicate-submit incidents, server-rejected stale slots.
- Provider daily actions completed, task time to move an appointment, accidental taps/undo use.
- Installed-PWA return frequency, install conversion (where measurable), crash/error frequency, online/offline recovery.
- Accessibility and motion preference usage where collected with clear privacy/consent practices.
- Performance distribution by actual device/browser, not just average desktop Lighthouse score.

Set baseline first. Do not claim the design improves conversion until tested.

---

# 11. Implementation Roadmap — Reviewable, Reversible, Non-Destructive

## Phase 0 — Audit and freeze behavior (P0; mandatory)

**Agent tasks:** establish route/page/component inventories; capture visual baselines; identify current UI libraries, tokens and PWA configuration; identify canonical product rules; list functional invariants; verify what is live versus prototype; obtain approval for contradictions. Write an explicit non-goals list.

**Deliverable:** `ui-audit.md`, screenshot/recording baseline, existing-dependency map, functional regression matrix.

**Exit gate:** No assumption about current dependencies or feature status remains undocumented for the targeted screens.

## Phase 1 — Foundation and app shell (P0)

**Agent tasks:** unify surfaces, color/state semantics, typography and spacing; standardize focus/pressed/disabled states, bottom navigation behavior, safe areas, keyboard interactions, stable backgrounds, RTL directional conventions, installed mode details and offline shell. Refactor duplicated visuals only behind stable component APIs.

**Deliverable:** reusable shell and tokens, updated component documentation, before/after image set.

**Exit gate:** Major screens look coherent on representative phones; navigation and accessibility regressions absent.

## Phase 2 — Flagship profile and discovery (P0 for profile, P1 for discovery)

**Agent tasks:** improve the public profile hierarchy; avatar, metrics, bio, highlights, service/portfolio organization; contextual media view; share/save feedback; persistent booking action; refine market cards if discovery exists.

**Deliverable:** profile transformation with working deep links and viewer return states.

**Exit gate:** User can find a real service and booking CTA quickly; media navigation is smooth with no route/scroll break.

## Phase 3 — Booking interaction system (P0)

**Agent tasks:** service selection motion, summary stability, selected date/slot states, held/expired feedback, bottom-sheet choreography, transparent payment summary, pending/failed/confirmed receipts, accessibility of every step. Preserve server-owned workflow.

**Deliverable:** end-to-end documented booking flow with state screens and regression checks.

**Exit gate:** All important branches (success, held, expired, double-tap, insufficient availability, offline, payment return) behave honestly and predictably.

## Phase 4 — Provider operational polish (P1)

**Agent tasks:** refine Today prioritization, compact information density, calendar sheet/drag feedback with rollback, service and client lists, keyboard-safe forms, statuses, undo. Preserve all existing provider actions.

**Deliverable:** provider flow recordings; accessibility alternatives to gestures.

**Exit gate:** Real provider tasks remain as fast or faster than baseline; drag/reorder cannot create phantom appointments.

## Phase 5 — Selective signature motion and media (P2)

**Agent tasks:** pilot one branded success vector, one graceful empty-state illustration and a high-quality media gallery/video presentation. Evaluate static SVG vs dotLottie vs Rive. Adopt only if it improves meaning and remains lightweight.

**Deliverable:** component/asset ownership notes, reduced-motion and low-power fallbacks, measured loading/performance before/after.

**Exit gate:** No performance regression on first-load booking or lower-end mobile; motion isn't necessary to understand state.

## Phase 6 — QA, instrument, iterate (P0 release gate)

**Agent tasks:** full cross-browser PWA testing, Lighthouse and field metric capture where available, keyboard/screen-reader audit, screenshots and recordings, targeted usability review, regression suite, issue prioritization, staged rollout and rollback instructions.

**Deliverable:** QA evidence, known issues with severity, metrics baseline, release summary.

**Exit gate:** No critical functional regression, no dishonest offline/payment success, no inaccessible booking action, and no unresolved P0 mobile layout defect.

### Work packaging

Each pull request should target a **specific user experience** (e.g., “mobile service selector and payment summary”) rather than “replace 200 components.” Document for each change: screen, intention, affected routes, reused libraries, new dependency justification, screenshots, reduced-motion handling, compatibility, QA evidence, and rollback path.

---

# 12. Non-Goals and Stop Conditions

**Out of scope unless separately approved:** replacing the core Next.js architecture, modifying Go API contracts, migrating databases, rewriting payment engines, changing revenue model or cancellation policy, enabling unbuilt messaging/social modules, reinventing brand identity, changing URL schemes, changing primary product terms, adding artificial social proof, introducing an algorithmic reels feed, implementing iOS/Android native apps, or rewriting all components just to standardize on a newly fashionable library.

**Stop and ask for approval if:**

- The live codebase disagrees with the provided design prototypes or deposit-policy documents.
- A UI improvement requires changing an API schema, authorization rule, booking lifecycle, payment state, or stored data model.
- A new navigation structure would remove a currently used route or place a frequently used action behind several extra taps.
- An animation requires a very large new dependency or worsens the entry experience materially.
- An installed-PWA requirement cannot be supported equally across target browsers.
- The proposed screen displays rating/review counts, availability, trust marks, earnings or confirmations not backed by real data.
- A production payment or cancellation flow cannot be reliably tested in the agent environment.

---

# 13. Definition of Done — Visual and Functional QA Checklist

## Brand and layout

- [ ] Existing brand identity maintained or deviations explicitly approved.
- [ ] One cohesive light and dark system; no scattered off-brand colors.
- [ ] Clear hierarchy of primary action, price, appointment state and supporting context.
- [ ] Mobile width, short height, high zoom, tablet and desktop remain usable.
- [ ] Media dimensions reserved; no unexpected layout jumping.
- [ ] All sticky controls account for bottom insets and keyboards.

## Motion

- [ ] Interactive controls give immediate visual feedback.
- [ ] Major navigation feels continuous without delaying content.
- [ ] Sheets follow touch and can be dismissed safely; focus behavior correct.
- [ ] Gallery transitions preserve back/scroll context.
- [ ] Success animations occur only on real acknowledged success.
- [ ] Reduced motion disables large/looping effects and preserves legible alternatives.
- [ ] Lower-end phones do not show obvious frame drops in frequent tasks.

## Accessibility and RTL

- [ ] Correct Persian reading order, numeric layout and Jalali/time zone rendering.
- [ ] Keyboard-only and screen-reader navigation possible for core booking.
- [ ] All controls have visible focus, touch clearance, and functional labels.
- [ ] Color contrast checked for normal/large text and state surfaces.
- [ ] Directional icons and RTL gestures tested individually.

## PWA and reliability

- [ ] Browser and installed mode both render properly; splash/app icons legitimate.
- [ ] iOS Safari and Android Chrome installation/standalone tested.
- [ ] Offline shell presents a branded, honest connectivity state.
- [ ] No fake offline booking, payment, cancellation or calendar confirmation.
- [ ] Reconnection and app-update behavior don't interrupt money workflows.
- [ ] External payment return reconciles state authoritatively.

## Business invariants

- [ ] All existing routes and deep links continue working.
- [ ] Service duration aggregation and prices remain correct.
- [ ] Slot hold, availability validation and collision rejection remain correct.
- [ ] Deposit, fee and cancellation logic still come from approved rules.
- [ ] Provider permissions, client privacy and admin roles unchanged.
- [ ] No dummy review, revenue, availability, status or notification presented as real.
- [ ] Automated and manual functional regressions pass.

---

# 14. Ready-to-Paste Master Prompt for the AI Implementation Agent

> You are enhancing the existing **Vaghty / وقتی** Next.js mobile-first PWA into a premium, Instagram-familiar, native-feeling Persian RTL application. Your job is **incremental UI/UX, motion and PWA enhancement**, not a rewrite. Use this entire document as the design specification. Before changing code, audit the actual repository, current installed libraries, routes, components, design tokens, PWA behavior, live-versus-mocked features and canonical business rules; produce a concise audit and prioritized plan. Preserve existing brand, routes, APIs, server validations, payments, deposits, scheduling, permissions and working navigation. Resolve any policy conflicts using the current canonical documentation and request approval instead of guessing. Reuse existing shadcn-style components, Tailwind, Radix or Base UI, Motion and icons; add only justified dependencies. Work **phase by phase**: app shell and tokens → public business profile → booking flow → provider operations → optional vector/video flourishes → accessibility/performance/PWA validation. For every modified experience implement honest loading/empty/error/held/offline/reduced-motion states, test mobile RTL and installed PWA, and include before/after screenshots, functional regression evidence and a rollback-friendly change summary. The quality bar is premium restraint: intuitive, fluid, exceptionally readable, instantly responsive, and trustworthy on low/mid-range phones. Never simulate booking or payment success or fabricate product data to make the UI appear complete. **Begin with Phase 0 audit only and report before proceeding to significant code changes.**

---

# 15. Research Reading List — Short, Authoritative References

These are product/design references for decisions, not instructions to copy third-party code wholesale. Resource links have been checked or researched for this document in October 2026. Check installed package versions and browser support again when implementing.

## Product thinking and motion

1. **Apple — Human Interface Guidelines: Motion**: https://developer.apple.com/design/human-interface-guidelines/motion  
   *Read for:* purposeful short feedback, real gesture response, making motion optional, no unnecessary animation.
2. **Nielsen Norman Group — The Role of Animation and Motion in UX**: https://www.nngroup.com/articles/animation-purpose-ux/  
   *Read for:* why feedback, state change and orientation beat gratuitous animation.
3. **Nielsen Norman Group — Animation for Attention and Comprehension**: https://www.nngroup.com/articles/animation-usability/  
   *Read for:* frequency/attention tradeoffs, avoiding repeated motion tax.
4. **Apple — Gestures**: https://developer.apple.com/design/human-interface-guidelines/gestures  
   *Read for:* gestures as enhancements with alternatives.

## Interaction and UI libraries

5. **Motion for React — Documentation**: https://motion.dev/docs/react  
   *Read for:* layout/gesture/exit animations, springs, layout continuity.
6. **Motion — Layout animations**: https://motion.dev/docs/react-layout-animations  
   *Read for:* shared elements and when browser view transitions differ.
7. **Motion — Accessibility**: https://motion.dev/docs/react-accessibility  
   *Read for:* reduced-motion strategy and alternatives.
8. **shadcn/ui — RTL**: https://ui.shadcn.com/docs/rtl  
   *Read for:* Persian/RTL logical positioning, icon direction and migration caveats.
9. **shadcn/ui — Base UI drawer**: https://ui.shadcn.com/docs/components/base/drawer  
   *Read for:* snap points, responsive sheet behavior and Vaul migration notes.
10. **shadcn/ui — Radix drawer**: https://ui.shadcn.com/docs/components/radix/drawer  
    *Read for:* Vaul-backed variant if that's what the actual project already uses.
11. **Base UI — Drawer**: https://base-ui.com/react/components/drawer  
    *Read for:* nested drawers, focus, swipe and snap points.
12. **Embla Carousel — React (stable v8)**: https://www.embla-carousel.com/docs/v8/get-started/react  
    *Read for:* touch-friendly interactive galleries.
13. **shadcn/ui — Carousel**: https://ui.shadcn.com/docs/components/radix/carousel  
    *Read for:* Embla integration and RTL controls.
14. **React Aria — Getting Started**: https://react-spectrum.adobe.com/react-aria/  
    *Read for:* accessible components and internationalized behavior (optional alternative).
15. **MDN — View Transition API**: https://developer.mozilla.org/en-US/docs/Web/API/View_Transition_API  
    *Read for:* platform feature / browser compatibility, progressive enhancement.
16. **Rive**: https://rive.app/  
    *Read for:* occasional interactive vector graphics, not general layout transitions.
17. **dotLottie Web / React**: https://github.com/LottieFiles/dotlottie-web  
    *Read for:* compact vector playback and static fallback decisions.

## PWA, performance and accessibility

18. **Next.js — Progressive Web Apps Guide**: https://nextjs.org/docs/app/guides/progressive-web-apps  
    *Read for:* manifest, service worker, add-to-home-screen and PWA feature constraints.
19. **web.dev — PWA caching**: https://web.dev/learn/pwa/caching  
    *Read for:* offline app shell versus data freshness/privacy.
20. **web.dev — PWA installation**: https://web.dev/learn/pwa/installation  
    *Read for:* installed display-mode differences, especially iOS.
21. **web.dev — Installation prompt**: https://web.dev/learn/pwa/installation-prompt  
    *Read for:* timing and platform-specific install guidance.
22. **web.dev — INP**: https://web.dev/articles/inp  
    *Read for:* tap latency and feedback quality.
23. **web.dev — Core Web Vitals thresholds**: https://web.dev/articles/defining-core-web-vitals-thresholds  
    *Read for:* LCP/INP/CLS targets and field measurement.
24. **W3C — WCAG 2.2 Target Size (Minimum)**: https://www.w3.org/WAI/WCAG22/Understanding/target-size-minimum  
    *Read for:* formal target sizing versus larger recommended touch design targets.
25. **W3C — Contrast (Minimum)**: https://www.w3.org/WAI/WCAG22/Understanding/contrast-minimum  
    *Read for:* accessibility contrast requirements.
26. **Apple — Accessibility**: https://developer.apple.com/design/human-interface-guidelines/accessibility  
    *Read for:* iOS-specific size and interaction guidance.

## Project-specific references supplied for this handoff

- `vaghty-design-system.html` — existing tokens, color themes, motion lab, UI patterns.
- `vaghty-provider.html` — illustrative provider Today / Calendar / Services / Clients / Growth / Assistant interaction reference.
- `proposal.md` — product direction, customer/provider IA, route/booking/architecture/status, prioritization and source-of-truth order.
- `سند-مدل-درآمدی-Vaghty.md` — historical business draft with rules and open questions, **not safe to override canonical live rules**.
- Supplied identity images — visual brand references; confirm production asset selection before changing app icon/logo.

**Key limitation:** This document audits the **supplied source files and public references**, not the live private Next.js repository or production environment. Phase 0 must establish today's actual codebase before implementation.

---

# 16. Final Creative Direction

**What makes Vaghty premium is not how much it moves. It is how intelligently it responds.** A thumb can confidently tap a service. A selected date glides into place. A portfolio image opens in context. A drawer follows a finger and settles naturally. Prices are always comprehensible. A confirmed booking feels satisfying, and a failed payment feels recoverable—not frightening. When there is no internet, the experience remains polished while telling the truth.

The signature of this version should be: **socially familiar discovery, radically clear booking, professional everyday management, and warm, restrained motion.**
