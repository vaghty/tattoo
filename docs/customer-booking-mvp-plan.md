> Historical plan (2026-10-02), retained for implementation provenance. Its
> guarantee-fee rules and absent-wallet/campaign claims are superseded by
> [free-wallet-sms.md](free-wallet-sms.md) and the [current contract](v1.0/contract.md).
> It is not the active backlog; use [v1.0 tasks](v1.0/tasks.md).

# Public provider profile and customer booking MVP

Status: implementation plan, not implemented. Prepared 2026-10-02 from the founder's brief and inspected Barbers source. This is the next slice of the standalone app; it does not import the parent platform architecture.

## 1. Outcome and boundaries

A customer opens `/business/@username_barber`, sees the provider's work and services, chooses a service combination and a fitting time, reviews the complete price, authenticates as a customer, completes an explicitly simulated payment, and receives one persisted appointment that appears in the provider's existing calendar and home.

The public profile has no login prompt, account menu, or provider-dashboard navigation. `/login/` remains provider-only. Customer authentication lives inside booking checkout, after the detail review. Provider and customer sessions can coexist; provider authentication never authorizes customer booking.

Included: editable usernames, image posts and existing expiring stories, services/about tabs, multi-service selection, real availability, authoritative quotes, late customer OTP, safe checkout holds, mock payment, durable booking confirmation, and provider visibility.

Deferred: followers, likes, comments, DMs, reels/video, ratings, recommendations, campaigns, packages, multiple practitioners/locations, live bank integration, wallet, escrow, payouts, automated refunds, and a redesigned customer dashboard. Existing provider cancellation still releases capacity and customer receipt reflects its status; a customer cancellation/rescheduling UI is a later slice.

## 2. What exists and what must change

| Existing implementation | Reuse or required extension |
| --- | --- |
| `web/components/public/business.tsx` | Reuse public data/media; replace the long mixed layout and remove `ProfileMenu` from this surface. |
| `/business/?id=…` | Keep legacy entry working; resolve to the new canonical username URL. |
| Provider profile/media editor and 24-hour stories | Reuse uploads, expiry, visibility, and public image endpoints. Add username editing and optional short bio. |
| Separate customer/provider OTP, cookies, refresh, CSRF | Reuse customer auth endpoints within checkout; do not send clients to provider `/login/`. |
| Single-service `appointments` and provider-only `shop_events.actor_id` | Add service snapshots, customer ownership, checkout state, and realm-aware audit attribution. |
| `shop_clients` | These are provider-owned contacts, not customer identities. Add explicit scoped linkage for new authenticated bookings. |
| Weekly hours, exceptions, calendar subtraction, PostgreSQL overlap constraint | Share calculation and occupancy with online booking and manual/provider edits. |
| Integer Rial prices; current UI often displays Rial | New customer flow consistently displays labelled Toman; keep exact integer Rial across APIs and storage. |
| Next static export served by Go; Next dev proxy | Add explicit pretty-URL serving in both runtimes without generating a file per username. |
| Planned endpoints in `plan.md` / OpenAPI | Reconcile and implement only this slice. Do not mistake planned routes for working behavior. |

## 3. Product decisions

### Username and link lifecycle

- Username belongs to the current one-provider business, not its customer account. Internal business ID remains the durable reference.
- Generate `barber_<random suffix>` transactionally on first workspace creation, with database uniqueness and retry. Backfill existing businesses in a new migration. Never derive the suffix from a phone number or expose sequential identity IDs.
- Proposed validation: 3–30 lowercase ASCII letters, digits, and underscores; first character a letter. Normalize case and surrounding whitespace; strip a single leading `@` from editor input. Reject unsupported characters with clear Persian guidance. `_barber` is allowed, not compulsory.
- Editor displays `@` separately and previews the complete public URL. Save uses ownership, `If-Match`, and an idempotency key. Availability feedback is advisory; the unique database constraint decides concurrent saves.
- Keep former usernames as reserved aliases pointing to the same business, so an old Instagram bio link continues working and cannot be claimed by another provider. Resolve aliases directly to the current name without redirect chains. Bound change frequency to prevent alias hoarding; proposed MVP limit is one successful rename per day, excluding initial generation.
- Unpublished businesses never expose their document, stories, or services through current or old usernames. Unknown/unpublished pages show a calm unavailable state with a discovery link.

### Route architecture

Canonical URL: `http://localhost:3000/business/@username_barber`. Accept a trailing slash and normalize consistently. Refresh, pasted links, encoded `@`, and browser back must work.

Keep `/business/` as an exported client shell. In development, an explicit Next rewrite serves this shell for `/business/@…`; in production, Go recognizes this narrow path shape, resolves publication/aliases and serves the same shell without changing the visible URL. Read the username from the actual browser location after hydration, not an invented exported dynamic route. Use ordinary document navigation for public pretty links until Next prefetch/RSC handling is proven. Legacy `?id=` links resolve and replace/redirect to the canonical URL.

New usernames must work immediately without a rebuild. Do not add a catch-all SPA fallback that turns every unknown URL into HTTP 200. Unknown/unpublished handles return 404 in production; API returns a public-safe 404 in both environments. Keep Next development's shell-status limitation documented. Profile-specific social preview metadata is optional after the basic route is reliable; generic metadata is the MVP fallback.

This choice follows the static-export constraints in [Next.js documentation](https://nextjs.org/docs/app/guides/static-exports): dynamic paths not known at build time need handling outside the static export. It preserves the current Go deployment rather than introducing a Node production runtime.

### Session behavior at checkout

| Browser state | Profile | After reviewing appointment, before payment |
| --- | --- | --- |
| No session | Browse freely; no login button | Customer phone OTP, then name if missing. |
| Provider only | Same customer-facing profile | Explicit customer OTP; never silently use/copy the provider identity or phone. Preserve provider cookies. |
| Valid customer only | Same public profile | Show customer name/masked phone and “تغییر شماره”; continue without redundant OTP. |
| Both realms | Same public profile | Use only the verified customer session, with account confirmation. |
| Expired customer session | Browse freely | Try customer refresh; if it fails, OTP here without losing selections. |

Default interpretation: the requested re-login is required when only a provider session exists. A valid customer session can be reused; creating a duplicate customer identity on every booking is not intended. OTP for the same phone resolves its existing customer principal independently of the provider principal.

## 4. Customer experience and visual specification

Use Instagram's familiar profile structure: identity header, avatar with an active-story ring, horizontal stories, compact tabs, and an image grid. Use Vaghty's logo, typography, and colors. No decorative social counters or nonfunctional social buttons.

Palette: white `#ffffff`, smoke canvas `#faf7f6`, ink `#201b18`, muted text `#6d625b`, primary `#ca2a02`, success `#0b572f`. Vazirmatn for all transactional UI; Lalezar only for existing brand treatment. Photos provide visual personality. Thin separators, restrained corner radii, minimal shadows.

Mobile starts at 320px. Profile content is a centered column on desktop, approximately 720px wide; checkout becomes a two-column layout with a sticky summary on wider screens. Controls have at least 44px hit areas, obvious focus, accessible labels and contrast. Keep the primary action above the safe-area inset and reachable when the keyboard opens. Use brief 150–200ms transitions for tabs and step changes; disable nonessential movement for reduced-motion users. Move focus to the new step heading, announce errors, and retain scroll position when returning from media.

### Public profile

```
[Back/discover]             @username              [Share]
[Avatar / story ring]  Business name · provider name
                      Neighborhood · short real bio
[                    رزرو نوبت                    ]
[Story] [Story] [Story] ...
[     نمونه‌کارها     |     خدمات     |     اطلاعات     ]
[  photo  ][  photo  ][  photo  ]
[  photo  ][  photo  ][  photo  ]
```

- No login CTA in the header, even when a provider session is present. Keep provider editing at `/provider/profile/`.
- Default tab: posts if present, otherwise services. Tab choice and opened media preserve a useful back path.
- Posts: three-column grid, lazy-loaded thumbnails, accessible image viewer with caption and close control. No fake content for an empty portfolio.
- Stories: existing non-expired stories in a full-screen viewer with progress, next/previous, pause, keyboard controls, and explicit close. Respect reduced motion; opening media never loses selected services.
- Services: clear name, duration, price, deposit policy, and add/select action. Selection feeds the same booking state as the primary CTA.
- Information: bio, address, neighborhood, weekly hours and dated exceptions. Display closure accurately. Only show contact/map actions when actual public information exists.
- Booking button is bold in the profile header and becomes a sticky bottom action after the header leaves view. Avoid two competing visible sticky CTAs. Unbookable profiles explain why; still let customers view work and information.

### Journey: one task per screen

1. **Services — «چه خدماتی می‌خواهی؟»** Multi-select rows with a clear checked state. Show duration and price per item; sticky footer shows number selected, total duration and current service subtotal. No default paid selections or surprise extras. At least one active service is required. Service selection from the profile is retained.
2. **Time — «چه زمانی برایت مناسب است؟»** Saturday-first Jalali day strip, compact month/date navigation, morning/afternoon/evening slot groups. Show start and calculated end. Server returns only slots that fit the entire selected duration in one uninterrupted interval. Closed, fully booked, and network failure are distinct states. Offer the next available day when applicable; never claim a selected time is reserved yet.
3. **Review — «جزئیات نوبت»** Provider, address, full date, start/end, selected services, per-service prices, total duration, service total, deposit/prepayment, guarantee fee where applicable, due now, and remaining service balance. Include edit links for services/time and a concise cancellation-policy summary. Returning to edit preserves useful input and invalidates dependent slot/quote data when necessary.
4. **Customer identity — «تأیید شماره برای ثبت نوبت»** Explain the purpose in one sentence. Phone → OTP, with resend countdown, incorrect/expired code recovery, and change-number action. Ask only for name if absent. This is an inline checkout step, not a trip to the provider login page. Valid customer sessions show an account confirmation instead.
5. **Payment — «پرداخت آزمایشی»** Revalidate the quote and slot, then obtain the authenticated checkout hold. Display the authoritative hold expiry and complete due-now amount. State that no money is withdrawn. A server mock adapter supports success, failure and interrupted-response testing. Zero due now skips the payment form and uses an explicit confirm action.
6. **Confirmation — «نوبتت ثبت شد»** Display booking reference, provider, services, date/time, address, payment simulation label, actual amount charged of zero, and quoted balance separately. Offer booking details, return to profile, and a downloadable calendar event. Reopening/reloading reads the same owned booking. Do not imply SMS confirmation unless that feature is actually delivered.

Authentication is requested only after the customer has seen the complete detail review. No account wall appears on tabs, photos, stories, service selection, or time selection.

### Copy decisions

Recommended primary CTA: **«رزرو نوبت»** — familiar and explicit. Alternatives for testing later: «انتخاب خدمات و زمان» (more descriptive), «گرفتن نوبت» (more conversational). Keep one label consistent in this MVP.

| Situation | Proposed Persian copy | Purpose |
| --- | --- | --- |
| Before OTP | «برای ثبت نوبت، شمارهٔ موبایلت را تأیید کن.» | Explains why authentication appears now. |
| Time selection | «این زمان تا تأیید نهایی برایت نگه داشته نمی‌شود.» | Avoids promising a hold too early. |
| Slot lost | «این ساعت دیگر آزاد نیست. زمان دیگری انتخاب کن؛ خدماتت حفظ شده‌اند.» | Gives a specific recovery path. |
| Price changed | «قیمت یا مدت یکی از خدمات تغییر کرده. جزئیات تازه را بررسی کن.» | Requires a fresh decision instead of silent repricing. |
| No availability | «برای این روز زمان مناسبی پیدا نشد.» / «دیدن روز بعد» | Avoids conflating closure with an error. |
| Mock checkout | «پرداخت آزمایشی است؛ مبلغی از حسابت کم نمی‌شود.» | Makes simulation explicit without a technical explanation. |
| Unknown result | «در حال بررسی نتیجهٔ ثبت نوبت…» | Avoids prompting another potentially duplicate payment. |

These are proposed interface copy, grounded in the existing marketing context and founder language. There are no verified conversion claims, testimonials, ratings, or customer-research quotes to add.

## 5. Booking, pricing, and persistence rules

### Multi-service appointment

One appointment occupies the combined contiguous duration for one practitioner. Persist ordered line-item snapshots: service ID, name, duration, price and deposit policy. Old bookings remain single-item bookings after backfill. Provider calendar, home, move, completion and cancellation use the whole appointment; show all service names and total duration/price. Changing services later never rewrites historic snapshots.

Link the new appointment to the authenticated customer. Match/create the provider's scoped contact using the verified customer phone; do not trust a submitted `client_id`, merge identity realms, grant access to old manual appointments, or overwrite private contact data. Define archived-contact behavior explicitly in the implementation: no silent unarchive; provide a public-safe booking-unavailable response and provider recovery path.

### Availability and quote

- Refactor the existing schedule calculation into shared logic used by public availability and provider/manual booking.
- Compute from weekly intervals, overriding dated exceptions, breaks, current appointments and active holds. Use Asia/Tehran and database time; UTC timestamps in storage and API, Jalali display.
- Validate active service IDs belong to the published business. Reject duplicates, invalid combinations, past starts, and out-of-horizon dates. Reuse the current booking horizon initially; expose a bounded date window rather than the entire calendar.
- Return available start/end times only. Never return other clients' names, phones, appointment IDs, or occupied-event reasons.
- Quote server-side before login through a rate-limited public preview endpoint; persist/refresh an authoritative checkout quote after customer authentication. Client totals are display previews, never payment authority.
- Service total = sum of service snapshot prices; duration = sum of durations. Deposit floor = sum of per-service required deposits. Default chosen prepayment to the floor, with a compact optional control allowing an amount up to the service total per Canon.
- Calculate guarantee fees, caps, rounding, deposit limits and cancellation terms from `CANON.money`, `CANON.fee`, `CANON.deposit`, and `CANON.cancellation`. Zero deposit means zero guarantee fee. Do not charge provider commission to the customer or add VAT twice to a fee already inclusive of it.
- Separate service total, selected prepayment, fee, amount due now, and remaining service price. All storage/arithmetic uses integers; customer formatting converts to Toman exactly and labels the unit.
- Snapshot catalog/policy version and expiry. If price/duration/policy changes before a hold, require review again. Once a valid hold/quote is accepted, preserve its snapshot through checkout.

### Holds and race safety

No anonymous capacity holds in this MVP. At payment entry, after customer verification, atomically revalidate and acquire a short hold. Proposed initial TTL: five minutes, configurable and explicitly a local MVP choice, not an existing Canon constant. It can be tuned before a live PSP is introduced.

Use the existing appointments occupancy domain for `held` records, with `hold_expires_at`; do not create an independent unchecked reservations calendar. Pending is nonblocking. Extend provider/manual creation, movement and schedule edits to honor holds. Preserve the database overlap guard and add equivalent protection for overlapping authenticated customer appointments across businesses. Bound active holds per customer.

Expire holds with a durable job and under the same locking strategy during booking attempts so delayed jobs cannot strand capacity. State transitions follow chapter 17: pending → held → confirmed, held → pending on payment failure, held → cancelled on expiry. Zero-deposit confirmation can traverse held → confirmed in one transaction. A retry must revalidate/reacquire released capacity; it must not assume the prior slot remains free.

### Mock payment and recovery

The founder explicitly requests simulated payment, superseding the older blanket warning against fake success for this development slice. Keep it clearly labelled and unavailable as an unmarked live bank/payment integration.

- Run the mock adapter only in explicitly enabled nonproduction environments. No card information, bank redirects, or real capture.
- Store `payment_mode=mock` and a distinct simulated outcome. Keep actual captured/collected money zero. Do not credit wallets, real revenue, provider receipt totals, commission, or payouts.
- Simulated success and booking confirmation occur transactionally with idempotency; the browser cannot confirm by supplying `paid=true` or a success query parameter.
- Expired holds cannot confirm; failed simulation returns to pending and releases capacity. Server booking/payment status is the source of truth after a timeout or reload.
- Scope idempotency to customer + operation; retain the same key/body on an unknown outcome. Use a unique confirmation per checkout so a new key cannot create a duplicate appointment.
- Persist safe draft service/date/time selections in session storage if needed, scoped to immutable business ID and schema version. Store no OTP, credentials, profile, or authoritative money there. Authenticated pending checkout/booking IDs resume through owned server reads. Account switching invalidates old customer checkout ownership.

### Proposed API surface to settle in Stage 1

Paths below are proposals, not claims of implemented routes. Keep existing provider/manual APIs compatible and reconcile names with `api/openapi.json` before coding.

| Method and route | Access and purpose |
| --- | --- |
| `PATCH /v1/provider/workspace/username` | Provider owner; version + idempotency; atomically changes current username and records alias. |
| `GET /v1/public/businesses/{username}` | Published profile, current canonical username and public data only. Existing public content/media endpoints can remain ID-based. |
| `GET /v1/public/businesses/{username}/availability` | Bounded date window and service IDs; returns eligible starts/ends. |
| `POST /v1/public/businesses/{username}/quote` | Rate-limited anonymous preview for services, slot and chosen prepayment; no capacity reservation. |
| `POST /v1/customer/auth/otp/request`, `POST /v1/customer/auth/otp/verify` | Existing customer realm endpoints, reused in checkout. |
| `GET/PATCH /v1/customer/profile` | Existing identity/profile and missing-name completion. |
| `POST /v1/customer/bookings` | Customer + CSRF + idempotency; accepts reviewed preview/version, revalidates and creates the persisted pending/held checkout. |
| `GET /v1/customer/bookings/{id}` | Customer-owned checkout/receipt and authoritative status for reload/recovery. |
| `POST /v1/customer/bookings/{id}/confirm` | Customer + CSRF + idempotency; legitimate zero-due-now confirmation only; mock success is finalized by the server adapter. |
| `POST /v1/customer/payments/intent` | Own held booking, CSRF + idempotency; creates one durable simulated attempt per accepted checkout. |
| `GET /v1/customer/payments/{id}` | Owned simulated payment status; never infer success from a return URL. |
| `POST /v1/customer/payments/{id}/simulate` | Explicit nonproduction mock-only operation; authorized customer and idempotency required. Executes adapter outcome and booking transition atomically. Failure scenarios can be selected by the isolated test fixture; ordinary customers see only the primary test-payment action. |

Do not add a separate public username-check endpoint initially: a debounced save/validation error is enough for MVP. Do not require building a complete payment abstraction platform; a small mock adapter boundary and durable status are sufficient.

## 6. Ordered implementation task list

Each stage includes its focused tests and contract documentation. Complete the routing proof first; do not discover the static-export constraint after building the whole journey.

### 1 — Contracts and route proof
- [ ] Record this slice's decisions and map existing/planned OpenAPI operations.
- [ ] Prove `/business/@handle` on Next dev and Go-served export, including reload, encoded `@`, trailing slash, legacy links, invalid paths and aliases.
- [ ] Define public-profile, slot, quote, checkout and receipt DTOs; regenerate TypeScript contracts through `scripts/contracts.mjs`.
- [ ] Specify stable domain errors and the user recovery action for each.
**Done:** a fresh handle works without rebuilding and private APIs remain inaccessible through routing fallbacks.

### 2 — Username persistence and provider editing
- [ ] New additive migration for unique handles, alias ownership and rename audit; backfill all existing businesses.
- [ ] Generate a handle on new workspace creation; implement owner-only versioned update and validation.
- [ ] Add editor, full URL preview, copy/share and public-page action to provider profile/setup.
- [ ] Replace generated public links in profile, home, discovery and share actions.
**Done:** concurrent duplicate claims have one winner; old links resolve safely; unpublished profiles stay hidden.

### 3 — Public profile redesign
- [ ] Build a dedicated public shell without authentication chrome.
- [ ] Implement identity header, optional bio, story row, posts/services/information tabs and responsive booking CTA.
- [ ] Reuse and polish image/story viewers with focus restoration, pause and back behavior.
- [ ] Add loading, empty, unavailable, retry and expired-content states; lazy-load media.
**Done:** a guest or provider-only browser can browse everything without being asked to log in.

### 4 — Multi-service booking foundation
- [ ] Add appointment line items, nullable customer ownership for manual records, booking source/mode, quote snapshots, and realm-aware event actors using new migrations.
- [ ] Backfill existing single-service appointments and retain manual API compatibility.
- [ ] Refactor shared availability; extend occupancy/locks for holds and cross-business customer conflicts.
- [ ] Update provider calendar/home/detail rendering, movement and cancellation for complete service chains.
**Done:** an existing manual appointment and an online multi-service appointment cannot overlap; historical data remains intact.

### 5 — Public services, availability and pricing
- [ ] Add bounded public availability and public quote-preview endpoints with rate limits.
- [ ] Server validates publication, services, durations, dates and price/deposit rules.
- [ ] Build service selection and date/time screens with persistent draft and dependent-state invalidation.
- [ ] Build full review with clear Toman formatting and policy disclosure.
**Done:** only fitting slots are selectable; edited combinations recompute both duration and price.

### 6 — Late customer authentication
- [ ] Extract/reuse realm-specific OTP UI logic without making provider `/login/` dual-purpose again.
- [ ] Embed customer OTP after review, support customer refresh, name completion, masked account confirmation and change-number flow.
- [ ] Keep provider cookies untouched; enforce customer middleware/CSRF on every checkout mutation.
- [ ] Create/reuse a tenant-scoped contact only from verified identity and link the new booking explicitly.
**Done:** provider-only cookies cannot create or confirm a customer booking; the same phone can maintain independent sessions.

### 7 — Durable checkout and mock payment
- [ ] Create customer-owned checkout, accepted quote, short hold, expiry job, status read and idempotent confirmation.
- [ ] Recheck publication/availability at hold acquisition; preserve the accepted held quote. Unpublishing cancels pending/held checkout atomically under the shared business lock; confirmed appointments remain valid and accessible to their participants.
- [ ] Add mock payment success/failure/unknown-outcome adapter and environment guard.
- [ ] Implement zero-due-now confirmation and recovery after reload, timeout, double-tap or expiry.
**Done:** one customer action yields at most one appointment, and simulated money never enters real financial totals.

### 8 — Receipt and provider integration
- [ ] Add a fixed exported booking receipt route (for example `/booking/?id=…`) with customer-owned reads.
- [ ] Show complete booking details and mock-payment disclosure; add calendar download and return-to-profile link.
- [ ] Make the provider dashboard/calendar show customer-booked service chains and distinguish simulated payment from collected money.
- [ ] Ensure cancellation/status changes appear on receipt refresh; don't promise unimplemented notifications.
**Done:** a booking survives reload/restart and both customer and provider see the same appointment.

### 9 — End-to-end polish and release checks
- [ ] Run Go unit/integration tests with the isolated database, TypeScript checks, frontend tests, build, export verification and browser tests.
- [ ] Exercise new guest, provider-only, customer-only and both-session journeys, real API test-OTP adapter, and both payment outcomes.
- [ ] Verify at 320/390/768/1280px, long Persian names, slow connections, keyboard-only navigation, reduced motion, iOS keyboard/safe areas and back navigation.
- [ ] Document the mock environment, schema migration order, rollback boundaries, route behavior and unfinished live-payment features.
- [ ] Preserve the preference not to start app processes automatically; use existing servers or export browser tests. Do not send real SMS in automated tests.
**Done:** all acceptance cases below pass; product text matches delivered capability.

## 7. Acceptance and failure matrix

- [ ] Guest profile never shows a login CTA; posts, stories and tab switching do not trigger auth.
- [ ] Provider-only browser reaches customer OTP only after reviewing details; provider session remains usable afterward.
- [ ] Valid customer session is explicitly confirmed/reused; another customer's receipt is always inaccessible.
- [ ] Two selected services produce the exact summed duration and price, with no duplicate service selection.
- [ ] A free interval shorter than the total duration is not offered; exact boundary fit works; breaks/closures/past times never leak into slots.
- [ ] Concurrent online customers, provider manual booking, reschedule, schedule edits and hold expiry cannot double-book.
- [ ] One customer cannot simultaneously confirm overlapping appointments at different businesses.
- [ ] Service archive/price/duration change, publication change, or a lost slot sends the customer to the earliest affected step and preserves unaffected selections.
- [ ] Mock success persists one appointment; failure persists no confirmed appointment; ambiguous outcome retrieves the original result without duplicates.
- [ ] Simulated payment does not increment actual collections, revenue or settled amounts.
- [ ] Zero-deposit path never manufactures a guarantee fee or unnecessary payment interaction.
- [ ] Username change does not break saved profile links or immutable booking references; concurrent collisions fail cleanly.
- [ ] Public APIs/images expose only published content; no customer information or private calendar payload leaks.
- [ ] Page refresh, background/foreground, browser back, OTP expiry and checkout expiry have recoverable outcomes.

## 8. Lightweight measurement and completion boundary

Record first-party funnel events for profile view → booking started → services selected → slot selected → review viewed → customer verified → checkout created → booking confirmed. Include validation/conflict/expiry failures with safe error codes. Do not put phone numbers, OTPs, or customer names in events. Derive authoritative confirmations from server data and separate mock sessions from any later live conversion reporting.

Observe completion rate from booking start, OTP completion, time to confirmation, slot-conflict frequency and recovery. Establish a baseline before setting conversion targets; do not invent uplift claims. Keep instrumentation minimal, using existing events/views where possible; no analytics dashboard is part of this slice.

This MVP is complete when a client can book the provider's real availability through an anonymous-first profile, authenticate in the correct realm, complete clearly simulated checkout, and find the same persisted appointment on their receipt and the provider's home. Live collection, settlements and a full social network are separate work.

## Sources

- Founder request in this conversation, 2026-10-02.
- `proposal.md`, `plan.md`, `docs/provider.md`, `.agent/CONTEXT.md`, `.agent/MEMORY.md`, `.claude/product-marketing-context.md`.
- `web/components/public/business.tsx`, `web/components/provider/profile.tsx`, `web/components/provider/calendar.tsx`, `web/lib/api/auth.ts`, `web/next.config.ts`.
- `api/main.go`, `api/internal/shop/model.go`, `api/internal/shop/store.go`, `api/internal/shop/operations.go`, `api/internal/postgres/command.go`, migrations 002–006.
- Parent `../docs/backend/00-CANON.md`, `17-booking-lifecycle.md`, and relevant product/design context. Parent material informs invariants; current Barbers source determines what is implemented.
- [Next.js static-export constraints](https://nextjs.org/docs/app/guides/static-exports).
