# Vaghty premium experience 2.0

Implementation date: 2026-10-21. Scope: the existing `web/` Next application.
The separate, in-progress `admin/` application and all backend work are preserved.
See [audit](ui-audit.md) for the route/dependency inventory and policy authority.

## Delivered by phase

| Phase | Implemented |
|---|---|
| 0 — baseline | Read the complete master brief and canonical local contract; inventoried 27 product/marketing routes plus recovery screens; preserved source/export snapshots; captured original profiles, booking, Today, calendar and management screens. |
| 1 — foundation | Semantic light/dark materials; persisted appearance preference with prepaint initialization; contrast/focus/pressed/error/success/pending states; stable loading-button geometry; keyboard and measured connectivity insets; safe-area navigation; accessible Radix sheets with guarded drag dismissal and exit/settle motion. |
| 2 — public surfaces | Refined identity, typography, real service-price previews, expandable long bios, highlights, service cards and selected tabs. Immersive mobile media viewer with swipe/keyboard controls, browser-back dismissal and return focus. Discovery cards expose actual service prices; URL-backed neighborhood search survives navigation, with explicit stale-results/retry handling. |
| 3 — booking | Progress hierarchy, selected service/check states, readable date strip and time chips, persistent summaries and itemized review, legible policies, truthful hold/expiry presentation and calm payment/receipt surfaces. Check animation is triggered only by acknowledged confirmation and does not replay on receipt reload. |
| 4 — provider | Consistent Today hierarchy, appointment cards, compact navigation, services/hours/setup, client cards, profile/media editor, account, reports, offers, SMS and finance surfaces. Tabs retain independent scroll in memory. Touch scrolling works on calendar cards; their visible handle retains long-press movement and the existing explicit move form. All server conflict/rollback logic is retained. |
| 5 — motion/media | Shared 80/160/240/320/400ms intent tokens; immediate press/selection feedback, sheet following/settling, contextual media switching and one-time confirmation stroke. Reduced-motion alternatives. No additional animation engine, video feature or synthetic photography. |
| 6 — quality | Production export, type checks, unit/privacy checks, browser regression and visual/contrast/viewport evidence described below. Physical-device/vendor/field gates remain open. |

## Changed areas and ownership

- `app/experience.css` owns theme/material/interaction tokens and shared behavior.
  Existing module palettes resolve through those semantics; the orange identity,
  original logo assets, Vazirmatn and selective Lalezar are retained.
- `ui/{button,dialog,theme-toggle,viewport,connection-status}` own primitive feedback,
  dismissal, preference and viewport behavior. Radix still owns focus/inertness.
- `public/{business,discover}` and their styles own customer exploration; booking
  has a dedicated experience stylesheet. Existing quote and money components
  still render server-owned values.
- Provider workspace/home/calendar, shared date/time controls, finance, CRM/report,
  notifications, profile/share and marketing styles inherit the same materials.
- Manifest/offline/PWA enhancements retain static export. The worker caches only
  `/offline.html`; private data and pages never enter the service-worker cache.
  Worker updates do not reload an active payment or booking. The offline document
  contains the original inline logo and uses local Vazirmatn with system fallback.
- New regression coverage lives in `e2e/premium.spec.ts` and
  `tests/offline-worker.test.mjs`; calendar touch and receipt tests are strengthened.

**New dependencies: none.** Existing Radix, Lucide and native CSS/pointer APIs
cover these interactions. No route, API schema, financial calculation, database,
authentication, realm, permission or feature-activation setting was changed.

## Validation and visual evidence

Original captures: `/tmp/vaghty-premium-2/before` and `before-extra` (explicit API
fixtures, existing illustration assets, never represented as real shop photos).
Final evidence and exact check results are recorded after verification below.

Baseline: typecheck and 12 unit-test files passed; production build passed;
18 existing browser tests plus six extra 360/430px captures passed. Baseline
budget verification exposed existing calendar, business and discovery JS ceiling
overruns. The calendar was the verifier's first failure (79 bytes beyond tolerance).

Foundation/profile/booking gate: production build and typecheck passed; five
new mobile interaction/theme checks and 37 existing regression checks passed;
one development-only effect-replay check was skipped by the export fixture.

Budget changes are selective, with the existing 2,048-byte tolerance retained.
They account for measured theme/viewport/sheet/history behavior and richer CSS
states. No runtime dependency was added and checks remain enabled. Full before/
after route bytes and the changed ceilings are included with the evidence.
Shipped gzip bytes and fixture-browser LCP/CLS are separate measurements; neither
establishes field CWV, conversion improvement or performance on a physical phone.

## Critical behavior preserved

`/business/@username`, static shells, all navigation destinations and query deep
links remain. Services, durations, quotes, integer-Rial/Toman boundaries, five-minute
holds, duplicate-command identity, collision rejection, pending/failed payments,
server reconciliation, wallet/refund/cancellation accounting, tenant/realm gates,
private CRM and uncertain-operation recovery remain owned by their existing code.
No fabricated review, verification badge, availability, revenue, notification,
payment or appointment was introduced. Existing mock labels/switches remain.

## Master acceptance checklist

- [x] Existing architecture, contracts, brand, local fonts, Persian RTL and Tehran
  date handling retained; existing uncommitted work preserved.
- [x] Shared surfaces/states across public, customer, provider and marketing pages.
- [x] Real profile media/counts/services, reachable booking and recovery actions.
- [x] Keyboard/focus, gesture alternatives, reduced motion and coherent dark theme.
- [x] Honest offline document; no private cache, queued reservation or fake payment.
- [x] No new dependency, backend rewrite, feature mock or deployment.
- [ ] Final automated gates and screenshot matrix: results appended below.
- [ ] Physical iOS Safari/Android Chrome, installed PWA/splash/maskable cropping,
  handset keyboard/safe areas, assistive-technology and lower-end device checks.
- [ ] Field p75 LCP/INP/CLS and target-user usability/conversion research.
- [ ] Live vendor/production payment, refund, SMS and push acceptance (pre-existing
  release gates, not demonstrated by deterministic frontend fixtures).

## Optional work deliberately not introduced

Multi-staff/reviews/save/social/video features require genuine product data and
were not invented. Cross-route shared-element choreography, Rive/dotLottie and
velocity/snap-point sheet libraries remain optional follow-ups after device
measurement; current media navigation and sheets work without them. Skeletons
and existing symbols provide low-cost static empty/loading fallbacks.

## Review and rollback

Changes are additive theme/component/module refinements on the existing app.
Review the task-specific patch/evidence rather than reverting the whole dirty
working tree. Restore only these UI changes if rolling back; leave the user's
pre-existing finance, offers, contacts, admin and backend edits intact. There is
no database or API rollback. Rebuild the static export after a UI rollback.
