# Vaghty frontend refinement — MVP design brief

14 October 2026 · Original design proposal; see the [implementation record](frontend-refinement-implementation.md) for the delivered scope and validation. [Interactive design study](design/refinement.html) · [Mobile Today preview](design/today-mobile.png) · [Booking sheet preview](design/booking-mobile.png).

**Make the next appointment easy to arrange, easy to run, and easy to trust.** Keep the existing Fire identity and working product. Refine shared patterns first; avoid a new component library, theme system, social network, or dashboard framework.

## Scope and evidence

Reviewed the current route inventory, provider/customer shells, home, calendar, setup, clients, services/hours, public profile, discovery, booking/auth, wallet/payment/campaign components, notifications, PWA, shared controls and recovery conventions. Read the local product context and current money release alongside the parent design references. Source is the evidence for implementation observations below; this is not a claim that every path has been exercised on devices.

The existing production export passed home checks at 320, 390 and 1280px with fixture APIs. Inspected mobile and desktop screenshots. That export may predate working-tree edits; these checks establish a visual reference, not current-source release acceptance. No app servers were started. The repository already contains substantial in-flight work; this proposal does not replace it.

The active standalone product uses `free-wallet-v1`: no commission, booking fee or customer penalty. Wallets, cancellation accounting and campaigns now exist; older “deferred” descriptions are stale. Preserve integer-Rial API amounts, independent customer/provider sessions, explicit financial approval, and real delivery capability flags. See [current money behavior](free-wallet-sms.md) and [state conventions](loading-and-state.md).

## The smallest valuable change set

| Order | Change | Evidence / friction today | Result and boundary |
| --- | --- | --- | --- |
| 1 | Four provider destinations: Today, Calendar, Clients, My page | `provider/shell.tsx` prioritizes services/hours; clients are in the account menu; mobile hides wallet/campaign links | Daily work stays one tap away. Services, hours, wallet and SMS become clear rows in My page; preserve all existing URLs and deep links. |
| 2 | One header and a compact Today | `shell.tsx` and `home.tsx` repeat page/business headings; the reviewed mobile page is long | Header: shop + bell. Today: next appointment, one compact summary, agenda; receipts/capacity/week below. Keep truthful financial distinctions. |
| 3 | One mobile sheet / desktop dialog pattern | `ui/dialog.tsx` centers all dialogs; screen-specific forms/styles vary | Reachable actions, readable fields, focus return, retained drafts. Keep existing Radix foundation. Media viewer remains a distinct variant. |
| 4 | One Toman input everywhere | Service/editor/completion forms accept Rial; booking/wallet use Toman | Group digits, accept Persian/Arabic/Latin numerals and pasted separators, show unit continuously, convert exactly at API boundary. Never simply relabel an existing Rial input. |
| 5 | Faster manual appointments | Calendar already supports inline new clients and contextual time selection, but existing clients use a select | Search/select an existing client, service, suggested time, save in one sheet. Preserve selected date/start and service duration. No extra confirmation for a reversible appointment create. |
| 6 | Clear customer booking stages | `booking/journey.tsx` has separate service/time/review/auth/hold/confirmation states | Three visible stages: service → time → review & confirm. OTP is an inline section of review. Preserve every server quote, hold, expiry and payment transition underneath. |
| 7 | Notifications available throughout provider work | Inbox mounts in `home.tsx`; opening a notice waits for its read write | Put one bell/inbox in the authenticated shell; reuse current SSE/polling, avoid duplicate streams. Destination should remain reachable if marking read fails. |
| 8 | Complete missing recovery states | Customer bookings read in `money/wallet.tsx` swallows errors; discovery does not sequence overlapping results | Give wallet and bookings independent loading/error/empty states; retain results during refresh. Cancel/ignore stale discovery requests. Failed data must never look like “no appointments.” |
| 9 | Profile becomes the small management hub | Profile editing, account links, services and hours are spread across navigation | Public preview first; compact management rows below; existing portfolio stays. Publishing, KYC and account identity remain separate. |
| 10 | Consistent motion, spacing and copy | Shared foundation exists; UI CSS repeats sizes, palettes and transitions | Tokenize shared decisions and migrate touched components. No global stylesheet rewrite or animations on every card. |

Orders 1–4 are the shared foundation; 5–8 remove transaction friction; 9–10 finish the visual consistency. Do not add new product modules to complete this list.

## Brand and layout specification

**Direction: a calm appointment book with a recognizable public profile.** Instagram inspiration belongs in the avatar, portfolio grid, familiar tab placement and direct sheet interactions. Appointment work needs stable chronology, explicit labels and reliable state. Story rings indicate actual story content, never decorative urgency.

| System | Decision |
| --- | --- |
| Palette | Fire `#CA2A02` for the primary action/selection; canvas `#FAF7F6`; white surfaces; ink `#201B18`; muted ink `#6D625B`; green `#0B572F` for verified success. Reuse existing warning/danger pairs. Status always includes words. |
| Type | Existing local Vazirmatn: 16px fields/body, 14px secondary, 12px compact metadata/nav, 20–24px product titles. Lalezar for wordmark/short public headlines. Tabular numbers for money/time; isolate LTR phones/IBANs. |
| Spacing | 4/8/12/16/24/32px scale. Mobile gutters 16px; 12px at 320px only where necessary. Prefer divided rows over nested cards. |
| Shape | 12px controls, 16px cards, 24px sheet top corners, circular avatars. One soft overlay shadow; ordinary rows need no shadow. |
| Controls | 48px principal controls; at least 44px interactive targets. Labels remain visible after entry. One primary action per decision; optional details collapse. |
| Mobile | Four labeled bottom destinations, safe-area padding, no horizontal page scrolling. The focused field and submit action remain reachable when the keyboard opens. |
| Tablet | Same hierarchy; use extra width for calendar or summary. Do not scale a phone mockup. |
| Desktop | 200px sidebar, readable content up to 1120px, two columns only when tasks benefit. Forms max 560px; optional summary alongside. |
| Navigation | Preserve scroll/date/filter on return; URL carries shareable non-sensitive selections. Child routes highlight their parent destination. Browser Back returns one meaningful step and respects unsaved edits. |

Provider bottom navigation, RTL reading order: **امروز · تقویم · مشتری‌ها · صفحهٔ من**. Bell stays in header. My page contains **خدمات · ساعت کاری · کیف پول · پیامک · حساب**. Money and campaigns keep their routes; no fifth/sixth tab, center “+” mystery action, or chat tab.

Customer navigation outside checkout: **آرایشگاه‌ها · نوبت‌های من · حساب من**. For this MVP, “نوبت‌های من” can open the bookings section of the existing `/wallet/` route. Give bookings visual priority there and expose balance/transactions as a secondary section. Checkout retains a Back action and a compact shop summary, rather than the whole navigation bar.

## Every current page

| Surface / existing route | Minimal refinement | Important states / next action |
| --- | --- | --- |
| Signed-out `/`, `/landing/` | Preserve brand/demo; lead with public booking link and provider entry appropriate to audience. Align claims with enabled capabilities; reduce tiny body copy. | Demo visibly labeled; genuine empty catalog; provider already signed in; retain eNamad link unchanged. |
| `/login/` | One phone field, then one OTP field with paste/autofill. Keep explicit verify; focus first useful field. | Sending, resend countdown, expired/incorrect code, throttling, offline, return to intended provider route. Never lose typed phone after error. |
| Provider `/`, `/provider/` | One identity header; “now/next” appointment; labeled counts; compact agenda; secondary receipts/capacity/week disclosure. | New shop → setup; empty day → add appointment; day complete → tomorrow; stale snapshot → refresh; unavailable → retry without invented totals. |
| `/provider/calendar/` | Keep existing day/week/month engine. Default small screens to a legible day; offer agenda when useful. Tap slot → context-filled sheet. Drag remains optional with a button alternative. | Closed day, no available time, conflicting slot, failed move, ambiguous save, partial payment, cancel confirmation. Keep current date when closing detail. |
| `/provider/clients/` | Search first, add beside it, clear client rows; “Book” opens calendar with client context. Archive moves to editor secondary actions. | First client vs filtered empty vs failed read; pagination; duplicate phone feedback; edit/archive/restore; warn before discarding. Search currently covers loaded clients: keep that scope honest. |
| `/provider/setup/` | Retain five real sections, show “step n of 5” and completed requirements; one sticky save/continue area. Reuse service presets/hours templates already built. | Draft, validation, saving, version conflict, username rename uncertainty, publish readiness. KYC never blocks publishing. Optional bio can wait. |
| `/provider/services/` | Reuse setup editor; service row = name, duration, Toman price, deposit. Quick duration/percentage chips already exist: retain them. | First service, archived service, zero deposit, invalid amount, unsaved sheet, save failure. “Duplicate service” is optional after core work, not required. |
| `/provider/hours/` | Reuse weekly template, selected-day application and exception controls; weekly summary remains visible. | Closed day, split shifts, overnight unsupported, overlap, dated exception, conflict. Never overwrite unselected days. |
| `/provider/profile/` | Recognizable avatar/name/bio/portfolio; public preview and share; compact management rows. Separate editing controls from public appearance. | Unpublished profile, no media, loading/error, upload preview, invalid file, uncertain upload, archive/delete confirmation. Ring only when story exists. |
| `/provider/account/` | Short identity/session/settings groups; account-name edit in the same form language. | Save success/error/conflict/unknown result, session expiry, logout. Preserve realm separation. |
| `/provider/money/` | Available and pending amounts first; withdraw action; KYC disclosure only when relevant; transactions below. | Disabled payouts, no earnings, minimum amount, reauthentication, identity review/rejection, pending/partial/failed payout. “Request accepted” is not “paid.” |
| `/provider/campaigns/` | Existing flow becomes audience → message → exact review. Credit purchase stays a secondary section. Preview includes business/footer/segment cost. | No eligible clients, insufficient credit, expired estimate, disabled sender, sending, unknown, accepted vs delivered. Explicit final send remains mandatory. |
| `/discover/` | Compact location search, business identity rows with real content, retain query and list on return. | First load, no published shops, no matches with clear-filter action, failed read, loading more, stale response. Do not add map/rating/sorting without supporting data. |
| `/business/`, `/business/@username` | Keep social profile/gallery; clear service-duration-price rows; sticky service/booking action only when useful; address easy to copy. | Unpublished/missing, no gallery, no services, no hours, unavailable day, image failure, story pause/next. No invented ratings or “popular” badges. |
| `/booking/` selection | Three visible stages; tap service, day, slot; editable summary. Existing identity can be reused only after customer-session verification. | Price/availability changed; no slots; quote/hold expired; OTP failure; Back retains valid selections but revalidates quote. |
| `/booking/?id=…` detail | Calm receipt with date, shop, services, payment state and next action; existing cancel/settlement actions below. | Held vs confirmed vs cancelled vs complete; own-session requirement; payment pending; deadline passed. Never confirm from a return URL alone. |
| `/wallet/` | Put upcoming bookings before money controls; available/held balances stay distinct; collapsible history. | Separate bookings error/retry; no bookings; wallet failure; disabled top-up/refund; request pending/review/partial result. |
| `/payment/` | One status headline, amount, meaningful explanation, next action and reference. Calm progress; no perpetual success-like animation. | Ready → bank; verifying → check same payment; paid → receipt; failed → safe next action; missing ID/unavailable record. Distinguish wallet funding from confirmed booking. |
| `/account/` | Customer profile and session controls; direct path to existing bookings/wallet. | Name missing, saving/conflict, offline, expired session, logout; avoid redirecting customer recovery to provider-only login. |
| `/unsubscribe/` | Focused consent action with business context; readable confirmation. | Valid/expired/invalid link, submitting, already unsubscribed, error/retry. Never turn this into a marketing page. |
| Route loading/error, 404, offline | Same logo, typography, restrained illustration/icon and one useful recovery action. | No fake empty data during loading; retry same destination where safe; safe home alternative; retain in-memory draft during connection loss. |

## Faster forms and flows

**Manual appointment:** tap free time → searchable client or inline new client → service → save. Prefill date/start only from explicit calendar context; derive end from service, show it, allow valid override. Do not silently choose a different client or infer price from an earlier booking. Client search beyond the loaded page requires an API enhancement; it is a small follow-up only if pilot lists require it.

**Repeat appointment:** add “Book again” to an existing owned appointment, carrying client/services into the same calendar sheet. Always choose a new valid slot and refresh price. This is a reuse of current booking machinery, not a recurrence subsystem.

**Customer booking:** services → time → review containing customer identification and payment summary → confirm/pay → receipt. Collapse presentation, not validation. OTP verification, optional funding and explicit financial authorization remain real steps. Do not claim three taps for an unauthenticated paid booking.

**Completion:** appointment → finish → show amount already received, outstanding balance and chosen collection method → confirm. Offer “full remaining amount” and “no cash received” presets, with editable Toman amount. Do not default to claiming cash was collected.

**Shared field contract:** visible label + optional marker + correct keyboard + meaningful autofill for the user's own details + helper/error association. Accept native numerals; preserve caret while grouping money; validate after blur/submission; focus first invalid field; Enter advances or submits appropriately. Do not autofill the barber's own identity into client records. Keep phone values LTR, names RTL. Put optional fields behind a disclosure, never required data.

**Draft contract:** in-memory and scoped to identity. Save/continue has one command lock. Retain errors beside fields and preserve values. Outside-tap/Escape/Back must respect dirty or uncertain state. Known-offline means nothing was sent; unknown response means check the same command/key/body. No private localStorage drafts or offline write queue.

Targets to validate, not measured improvements: existing-client booking ≤20 seconds; a new client ≤30 seconds; service edit ≤20 seconds; returning verified customer zero-deposit booking ≤30 seconds. Measure task time, corrections, backtracks and successful completion on the same tasks before/after. A “10×” result may be achievable for a repeated task through reuse; it is not a promise for every form.

## Complete state language

| State | Presentation | Action / rule |
| --- | --- | --- |
| First read | Geometry-matched skeleton in content area | Navigation stays usable; no empty claim before success. |
| Background refresh | Existing content + small local indicator | Do not replace the full page; timestamp only when useful/stale. |
| Empty success | One sentence and one next action | Distinguish no records, no matches and no permission. |
| Save | Spinner inside action, fields retained | Prevent duplicate submit; no page-blocking overlay. |
| Saved | Local status near changed item | Brief check/fade only after confirmed response; persistent receipt for money. |
| Validation | Error text linked to field; summary when needed | Preserve draft; focus first invalid field. |
| Offline | Quiet persistent banner | Explain unsent changes; no automated mutation replay. |
| Unknown write | Persistent status, frozen intent | “بررسی نتیجهٔ درخواست”; reuse original command. Never offer a fresh charge as retry. |
| Conflict | Keep draft + fresh values/explicit choice | No blind overwrite. |
| Session change | Neutral protected shell; close private overlays | Revalidate correct realm; discard cross-account drafts and late responses. |
| Disabled capability | Explain why beside the action | Existing records remain readable. No fake success or unhelpful disabled button alone. |
| Not found / unpublished | Neutral unavailable view | Back to discovery or owned workspace as appropriate; expose no private record. |

Recommended concise copy: **«نوبت ثبت شد»**, **«این ساعت پر شد؛ یک زمان دیگر انتخاب کن»**, **«اتصال قطع است؛ تغییرات هنوز ارسال نشده»**, **«نتیجهٔ پرداخت در حال بررسی است»**. Use “Undo” only where a real supported reversal exists; never imply financial reversal with a cosmetic toast.

## Notifications: useful and honest

MVP: one provider inbox, unread marker, all/unread filters, date grouping, direct appointment action, read-all, and a clear device status. Keep the current persistent inbox/read state and session-safe invalidation. Move notification styling out of home-only assumptions when moving its owner to the shell. One read coordinator and one stream owner; opening inbox must not multiply polling.

Show booking/cancellation/time changes as actionable rows. Money/SMS events may appear only when the backend actually emits durable notices; adding their templates/outbox events is backend work. Customer transactional notifications are also a separate backend slice, not a label added to the provider inbox.

Opening a notice should navigate to its allowlisted owned destination even if marking it read fails; retain unread state and allow retry. If read fails with an auth error, revalidate session before exposing protected data. Invalid/stale links fall back safely. Add money/campaign destinations to the allowlist only with supported event types and ownership checks.

Group repeated updates by appointment only if event identity/version supports it; never hide distinct changes. New foreground notices update a count quietly. A toast can be actionable, but should not steal focus or obscure the current form. No automatic permission prompt on first visit.

Current remote push is not complete: registration and local/mock tests do not prove server delivery. Ship truthful “in-app notifications active / device delivery unavailable” states. Reliable remote delivery later requires durable fanout, retries/backoff, deduplication, invalid-token removal and real-device acceptance. Do not make that a dependency for the visual MVP refinement.

## Motion and mobile PWA

| Interaction | Treatment |
| --- | --- |
| Press / selection | 80–120ms color/opacity; optional 0.98 scale for standalone buttons, no layout movement. |
| Sheet/dialog | 200–240ms translate/opacity; desktop subtle fade. Keep focus management and Escape/close. |
| Tabs / filter | 160ms selection indicator; keep content readable immediately. No full-page slide on every navigation. |
| Saved state | 160ms check/fade beside the changed item; no confetti or forced delay. |
| Story/gallery | User-controlled navigation/pause; stop timers when hidden; retain keyboard alternatives. |
| Reduced motion | Remove non-essential translation/scale, stop decorative loops, use immediate state changes. |

Use shared duration/easing tokens; CSS handles ordinary feedback. Reuse installed Motion only for an interaction CSS cannot express cleanly. Avoid animating layout, long staggered lists, permanent breathing surfaces or broad backdrop blur. The logo, spacing, profile imagery and Fire action carry the brand.

PWA improvement: optional install guidance after a useful completed task, dismissed without losing work. Feature-detect browser support; show platform-appropriate instructions where a native prompt is unavailable. Standalone mode should remove redundant install suggestions. Safe areas apply to header, bottom navigation and sheet footer. Validate virtual-keyboard behavior on actual devices; `dvh` alone is not proof of correctness.

Keep the current private-data cache boundary. Offer reload for an available app update only when no dirty/unknown command is active. This is a later polish item unless a real version mismatch is observed. Never force reload during payment or editing.

Accessibility acceptance includes visible and unobscured keyboard focus, semantic controls, readable contrast, screen-reader field errors and status announcements, 200% zoom and target spacing. The 44–48px target is our product rule; do not mislabel it as the WCAG 2.2 AA minimum. References: [W3C focus guidance](https://www.w3.org/WAI/WCAG22/Understanding/focus-not-obscured-minimum), [WCAG 2.2](https://www.w3.org/TR/WCAG22/), [MDN reduced motion](https://developer.mozilla.org/en-US/docs/Web/CSS/Guides/Media_queries/Using_for_accessibility), [PWA installation](https://web.dev/learn/pwa/installation).

## Missing pages: reuse before adding

- **Bookings destination:** promote the existing wallet bookings section; only split `/bookings/` later if navigation testing proves necessary. A clearer destination is needed now; a new route is not.
- **Notification destination:** use the same shell inbox on every provider page. Add a full route only when deep linking/back-stack requirements demand it.
- **Client detail/history:** existing editor + “Book” covers MVP. History/private notes require data support and can wait.
- **Help/settings:** small account disclosure for installation, device-notification state and real support contact when supplied. Do not invent a support channel or a large settings page.
- **Payment/cancellation outcome:** reuse booking detail/payment receipt with explicit states. No parallel success-page family.

Defer staff/branches, chat, reviews, loyalty, recurring appointments, map search, dark/theme customization, scheduled campaigns, advanced analytics and offline edits. They do not make today's working flows simpler.

## Implementation and verification

1. **Shared foundation:** navigation ownership, typography/spacing/motion tokens, dialog variants, field conventions, Toman conversion. Touch `provider/shell`, `ui/dialog`, shared money/fields and affected CSS. Verify all existing routes remain reachable; no duplicate `#main` or notification readers.
2. **Daily work:** compact home, contextual appointment sheet/client selection, service/hours reuse, profile management rows. Verify create/move/cancel/start/complete, retained drafts and original-key recovery.
3. **Customer and money:** three visible booking stages, wallet bookings state separation, payment receipt hierarchy, discovery request ordering. Verify separate realm login, expiry/races, exact amounts, cancellation and pending financial outcomes.
4. **Finish:** shell inbox, restrained motion and shared empty/error/offline states; optional install guidance. Verify keyboard/focus, reduced motion, screen-reader announcements, long Persian strings and unavailable capability states.

Use existing components and API contracts first. Extract only a repeated behavior, not a generic form engine. Keep static export and lazy calendar/Firebase boundaries. A visual pass must not weaken idempotency, tenant boundaries or payment truth. Do not widen current asset budgets to hide a regression.

Acceptance: browser checks at 320/390/768/1280px; actual Android Chrome and installed iPhone PWA keyboard/safe-area/push acceptance; narrow behavior tests per change; then typecheck, production build/export verification, relevant existing E2E and measured performance budgets. Compare identical fixtures before/after; test slow read, offline before send, response loss after send, conflict and logout during a dialog. Full end-to-end delivery and real banking/SMS remain separate acceptance gates.

**Deliverables in this review:** this implementation brief and a local interactive design study with clearly fictional sample data. No production frontend code, financial rules, application servers or live notifications were changed.

Design-study verification passed: four provider views at 320/390/768/1280px without horizontal page overflow; booking sheet submission; offline form retention; inbox read/navigation; customer selection/review/receipt; empty state; reduced-motion behavior; local asset links and JavaScript syntax. No browser script errors. Visually inspected mobile/desktop Today, settled mobile sheet and customer review. This is prototype acceptance, not backend, accessibility certification or real-device PWA acceptance. The study opens locally without a server and loads only repository assets.
