# MVP frontend refinement — implementation

14 October 2026. Implements the MVP direction from [the design brief](frontend-refinement.md) in the existing Next.js app. This is a frontend refinement, not a new product module or a deployment. Existing wallet, campaign, session and API work is preserved.

## What changed

| Surface | Implemented refinement |
| --- | --- |
| Shared brand and layout | Fire palette, local Persian typography, more readable labels, consistent controls/focus treatment, responsive spacing and safe-area padding. |
| Provider navigation | Four labeled primary destinations: Today, Calendar, Clients, My page. Services, hours, wallet and SMS remain directly accessible from desktop navigation and the My page management area. Account settings use the provider shell. |
| Today | Compact business/date header and primary new-appointment action, next appointment and agenda first, secondary receipts/capacity/week sections. Existing distinctions between scheduled value and recorded receipts remain. |
| Notifications | Bell on every authenticated provider page. Shared SSE/poll invalidation, visible-tab refresh, unread state, pagination and existing opt-in device settings. Failed read-marking does not prevent safe navigation; authorization failures still clear private state. Notification/device code stays lazy. |
| Sheets and dialogs | Shared mobile bottom sheet and centered desktop dialog; close target, safe-area spacing, scrolling, Radix focus trap and Escape handling. Media remains a distinct viewer. Reduced-motion preferences respected. |
| Forms | Service prices and recorded cash use a visibly labeled Toman input that accepts Persian/Arabic digits and pasted separators, with exact integer-Rial conversion. Amounts are never merely relabeled. Native precision tests cover fractions and large integers. |
| Manual appointments | Client search within loaded records, direct client → booking link, selected-client retention, duration derived from the service, full-remaining/no-cash shortcuts and dismissal protection for edited forms. Existing conflict and same-command retry behavior remains. |
| Setup, services and hours | Shared layout/controls, five-section navigation, Toman prices, service-draft dismissal protection. Existing presets, weekly templates, breaks and exceptions remain. |
| Provider profile | Clear identity/public preview, compact management shortcuts and existing portfolio editing. Media edits warn before dismissal. |
| Landing | Rewritten hero, workflow examples, free core/optional SMS framing and truthful FAQs; no commission or percentage-fee marketing. Removed the unsupported chat demo. Retained the supplied eNamad link and visibly labeled fictional examples. |
| Discovery | Customer navigation, readable business rows, clear search/no-results states, aborted stale requests and pagination deduplication. No invented ratings or locations. |
| Public business profile | Instagram-inspired identity header, real post/service counts, portrait portfolio grid and story rail. Four accessible tabs separate portfolio, services, calendar and details. Service prices/durations, address copying, weekly hours and explicit closed days remain clear. Booking action is absent when no services exist. Portfolio failures remain errors, failed images show an explicit fallback, the viewer returns focus to its opener, and story progression pauses while hidden, paused or still loading. The calendar loads only when requested and retains its date/view across tabs. Visit counting uses a separate client so its write cannot invalidate portfolio reads. |
| Customer booking | Three visible stages while preserving quote, OTP, hold, payment and receipt states. Summary available during sign-in, stable seven-day selection window, bounded next-day action, truthful payment/receipt copy. |
| Customer bookings/wallet | Bookings first, independent bookings loading/error/empty/retry, readable balance and transaction sections, explicit disabled-capability explanations. All returned bookings remain accessible. |
| Provider wallet and SMS | Shared visual treatment, clearer financial copy and identity autofill. Optional SMS-credit purchase collapses; displayed per-part cost comes from the API. Consent and explicit send review remain required. |
| Account and recovery | Customer sign-in stays in the customer realm; shared navigation and install guidance. Branded 404/error/offline pages; missing payment ID or unsubscribe token no longer leaves an indefinite loading state. |

## Research basis

This work uses repository/API inspection, a heuristic review of the existing flows, standards research and browser fixture testing. It is **not** a completed user study, and no 10× time-saving claim has been measured.

- [WCAG 2.2](https://www.w3.org/TR/WCAG22/): keep familiar labels, preserve entered information, provide non-drag alternatives and explicit status feedback.
- [Focus Not Obscured](https://www.w3.org/WAI/WCAG22/Understanding/focus-not-obscured-minimum): keep focused controls reachable around sticky navigation and dialogs.
- [web.dev form attributes](https://web.dev/learn/forms/attributes/): visible labels, purpose-appropriate keyboards and autofill for the user's own identity.
- [web.dev interaction design](https://web.dev/learn/design/interaction/): usable touch targets, keyboard interaction and layouts that adapt to the input device.
- [web.dev CSS transitions](https://web.dev/learn/css/transitions) and [CSS/Web Vitals](https://web.dev/articles/css-web-vitals): short state transitions, restrained transform/opacity motion and stable first-paint geometry.

Instagram informs the recognizable avatar/gallery/tab structure, not the introduction of social-network features. The existing scheduling product remains the center of the MVP.

## Validation and boundaries

Export-only browser checks use fixture responses and do not start app servers or send real messages. They cover calendar/booking, OTP/session boundaries, setup, unread notifications, money/campaign actions, navigation, public layout, missing-link recovery and first-paint budgets. Screenshots are generated by Playwright for inspection. See `web/e2e/refinement.spec.ts` for the added regression cases.

Deployment and real handset keyboard/installed-PWA testing remain separate acceptance steps. Real SMS, bank payments/refunds/payouts and identity checks still depend on configured adapters and live vendor acceptance. Nothing here changes their capability flags or claims live delivery.

The brief's optional repeat-booking feature, server-wide customer search, recurrence, new notification types and broader analytics remain outside this refinement. Navigation retains existing route/session caching; this is not a new global draft or history system. No private data is persisted offline.

## Full-screen provider workspace

All authenticated provider routes share `components/provider/workspace.css` and a
viewport-height shell. The header and navigation remain visible; `.provider-content`
owns page scrolling and resets when the active route changes. Calendar retains its
own timeline scrolling. Desktop uses the compact navigation rail; mobile uses the
same four primary destinations in a safe-area-aware bottom bar.

Content fills the available width. Today separates the next appointment and summary
on wide screens; client and service lists use responsive columns. Wallet/campaign
panels fill the workspace, account fields retain a readable measure, and setup save
controls stick to the content viewport. Mobile layouts stack without page-level
horizontal scrolling. Export tests cover all provider sections at 320, 768, 1280,
and 1920 pixels, fixed navigation, scroll reachability and setup save controls.

Public profile effect cleanup resets the loaded-path guard after aborting requests.
This allows React development effect replay to start a replacement read rather than
leaving `/business/@username` permanently loading. The development-only Playwright
regression uses an already-running frontend and mocked API responses. A live local
check of `/business/@navid` also confirmed profile, content, avatar and portfolio
responses load successfully; no backend 500 was reproduced during that check.
