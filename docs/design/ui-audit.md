# Premium experience 2.0 — implementation audit

Baseline: 2026-10-21, working tree on `main` (including existing uncommitted
finance, offers, contacts, admin and frontend work). Those edits are preserved.
Primary specification: `VAGHTY_PREMIUM_MOBILE_EXPERIENCE_2_0.md`, read in full.

## Scope and authority

`docs/v1.0/contract.md` and `docs/free-wallet-sms.md` govern this standalone
application. The historical sibling Next MVP uses another palette and product
architecture; it is not this application's implementation contract. Reference
HTML in `../ui/` and `docs/design/refinement.html` supplies visual vocabulary.
Current logo, local Vazirmatn/Lalezar, orange #ca2a02 and static export stay.
No API, backend, database, authorization, financial or booking-rule changes.

## Route inventory

| Audience | Existing routes | State / regression coverage |
|---|---|---|
| Public | `/business/@username`, `/business/`, `/discover/` | API-driven profile, media, services, public calendar, neighborhood search; refinement, tenant-sites, customer-booking |
| Customer | `/booking/`, `/wallet/`, `/payment/`, `/account/`, `/offers/`, `/unsubscribe/` | Independent customer realm, quotes/holds, payment reconciliation, wallet/history, offers and consent; customer-booking, payment-polling, money, booking-funds-recovery, session |
| Provider roots | `/`, `/provider/`, `/provider/calendar/`, `/provider/clients/`, `/provider/profile/` | Session-gated Today/calendar/CRM/media management; home, calendar, client-search, client-reports, profile-editor |
| Provider management | `/provider/setup/`, `/provider/services/`, `/provider/hours/`, `/provider/account/`, `/provider/money/`, `/provider/campaigns/`, `/provider/reports/`, `/provider/offers/` | Existing versioned forms, finance, SMS and reports; setup, refinement, money, campaign-recovery, contact-import |
| Entry / marketing | `/login/`, `/landing/`, `/pricing/`, `/help/`, `/terms/`, `/privacy/`, 404/error | Provider OTP, marketing/legal/recovery; marketing, refinement, session |
| Separate admin app | `admin/app/**` | Separate dependency/deployment boundary; preserve, outside the consumer/provider Next app transformation |

Operational frontend/API features are not evidence of live vendor acceptance.
Payment/SMS/push switches and explicit mock labels remain unchanged. Multi-staff,
reviews/ratings, saved businesses, messaging/AI and video uploads are not added.

## Installed component map

Next 16.3.8 / React 19.2.8 / Yarn 4; Tailwind 4, Radix 1.6.7, Motion 13.4.3,
Lucide, react-day-picker 9.14.0. Shared Button, Dialog, request/loading/skeleton,
date/time and exact-Rial amount controls already exist. No new library needed.
ProviderLive/session/read-cache own server state; keep their contracts intact.
Public calendar, finance, OTP, notifications and offers already load lazily.

## Original design gaps

- `globals.css` accumulates repeated rules. Module CSS contains literal white
  surfaces and local semantic colors; no complete dark theme exists.
- Multiple header heights, button sizes, small metadata and surface treatments
  weaken consistency. Provider uses a deliberate internally scrolling workspace;
  calendar alone owns its time-grid scroll. Preserve this working layout model.
- Profile already has real counts, highlights, four keyboard-operable tabs and
  media recovery. Improve hierarchy, selection continuity and viewer gestures.
- Booking already protects duplicate commands and unknown outcomes. Improve
  visual progress, selected services/dates/slots and stable contextual feedback.
- Radix dialogs provide focus trapping/restoration and mobile sheets, but have
  entrance-only motion, no drag handle behavior and limited keyboard adaptation.
- PWA caches only the offline document, immediately updates the worker without
  refreshing pages, and never caches private responses. Offline typography and
  theme integration need polish; preserve the conservative caching boundary.
- Discovery supports neighborhood search only. Preserve query context without
  inventing category, rating, distance or availability filters.

## Implementation sequence and gates

0. Freeze source backup; typecheck/unit baseline; export-only screenshots and
   critical existing browser tests. Never start application servers.
1. Shared semantic tokens, light/dark surfaces, typography, states, navigation,
   keyboard/safe-area treatment and Radix sheet enhancements. Typecheck/build.
2. Profile/discovery hierarchy and contextual gallery, retaining actual media
   and routes. Refinement and tenant/profile tests.
3. Calm booking progression, service/slot selection and acknowledged receipt
   feedback; preserve all money math/command identities. Booking/payment tests.
4. Today, calendar, editors, clients, account, finance/offers and marketing
   consistency. Provider/setup/calendar/CRM/money tests.
5. Restrained CSS/SVG signature feedback and media gestures, reduced-motion
   alternatives. No additional animation runtime or fabricated photography.
6. Mobile 320/360/390/430, tablet/desktop, light/dark, keyboard/reduced motion,
   offline/SW, production export/budgets and complete export-compatible suite.

## Evidence boundaries

Screenshots use explicitly synthetic API fixtures and existing illustration
assets; they prove rendered UI, not production inventory. Browser tests run
against exported files using interception, with no frontend/backend processes.
Physical iOS/Android installation, handset keyboard, screen readers, field CWV,
real gateway/SMS acceptance and target-user usability require external devices
or operator participation. They remain open release gates.
