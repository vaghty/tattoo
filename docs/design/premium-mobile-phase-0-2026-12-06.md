# Premium Mobile Experience 2.0 — December baseline re-audit

**Scope:** Phase 0 only. No UI, routes, backend, dependencies, product
policy, logo or deployment changed for this brief. The supplied 776-line
file is byte-identical (SHA-256 `53852474b48dc40ba957318f4e0d77cac44095eebc78d091cbf07646e67a33e4`)
to [the checked-in brief](VAGHTY_PREMIUM_MOBILE_EXPERIENCE_2_0.md) in
`dev` at `b7e59107a5308ea25e8ea3ec4e5bdfac1f4fa3e1`. Existing
[October audit](ui-audit.md) and [implementation notes](premium-implementation.md)
already describe much of the proposed design. Treat them as historical
context, not new execution or field evidence. All 442 tracked web files in
the static fixture source match the pinned checkout; the engineering candidate
only changes backend Go files and tests.

## Current implementation

| Area | Verified source today | Preserve / inspect next |
|---|---|---|
| Public and marketing | Home and landing shells, discovery, API-backed business profile, pricing, help, legal pages, and real shop profile aliases are present. The Go router owns tenant aliases and public history; Next still exports static output. | Source route matrix: 29 concrete web page routes and a separate 24-route admin app. A route or checked-in fixture is not a feature flag or real customer acceptance. |
| Customer | Account/login, booking, offers, payment and wallet/history, plus unsubscribe. Protected UI and payment/booking surface require the existing auth realm and API response. | Preserve explicit price, quote, hold expiry and terminal status; expand baseline evidence where exact-Rial input and reconnection are not verified. |
| Provider | Today, calendar/history, clients, hours, services, profile, account, reports, offers, campaigns, finance, setup and subscription. General business scores/reply threads and distinct customer appointment ratings are implemented where eligible. The profile share kit is present and tested with generated fixture QR/Story outputs. | Share/QR/print must not be reimplemented merely because they appear in the brief; assess actual print, installed mobile, phase/error and historical link behavior first. |
| Shell, theme and primitives | `web/app/layout.tsx` sets Persian RTL, viewport cover, local Vazirmatn preload, Apple metadata and appearance before paint. `web/app/experience.css` exposes shared material, radius and motion tokens (80/160/240/320/400ms); shared Button, Dialog, viewport, connection and appearance primitives already serve routes. | Current shared light primary uses terracotta `#a4422b` and ivory `#f7f3ec`; older example orange `#CA2A02` and canvas `#FAF7F6` are not declarations that today’s base renders those values. Confirm current brand assets/tokens before any palette decision. Preserve local fonts, current SVG/PNG assets and contrast. |
| Build and runtime | Yarn 4.18, Next 16.5.0, React 19.2.8, Tailwind 4, Radix, Lucide, Motion and local day-picker are already present. No library is needed solely to follow the brief. | Static export and Go serving remain architectural constraints. Reuse shared token and gesture/focus primitives. |
| PWA | Persian RTL manifest, standalone display, app-root scope, 192/512 PNG icons and provider/customer shortcuts are checked in. Build-hashed apex shells, the offline document and session/role-bound safe read projections are implemented. The current service worker is broader than the October claim that only the offline page is cached. | Verify actual iOS/Android homescreen installation, maskable crop, icon/splash, device keyboard, and zero-private-cache recovery on installed app separately from the mocked layout suite. |

Path and role coverage is available in the
[route-to-journey ledger](../engineering-audit/phase-a/route-journey-boundaries.md)
and [staff journey map](../engineering-audit/phase-a/staff-journeys.md).
Primary design scrutiny areas: consent to publish media, unchanged price and
booking identity during errors, keyboard/focus on 320px, accessible calendar
moves, honest offline states, and no inferred entitlements. Avoid redoing
working mobile primitives or a general rewrite.

**Deposit policy:** The attached historical 30% proposal is not the current
code. This standalone application’s `docs/v1.0/contract.md` and
`docs/free-wallet-sms.md` govern it, and `api/internal/shop/model.go`
validates 0–100% on service data. The server owns exact amounts and payment
state. Preserve that behavior. A money-input acceptance bug already evidenced
by engineering is not authority to change fees or rounding globally.

## Freshly executed baseline

The checked-in static-export `web/e2e/premium.spec.ts` passed **23/23**
in Firefox using captured static assets and synthetic endpoint responses,
with no Vaghty app process, vendor, or live booking. This includes paired
light/dark specimens at **320, 360, 390, 430, 768 and 1280 px**, and
fixture-only keyboard/focus restoration, scroll retention, retry,
reduced motion, contrast and offline states. Four additional captures waited
for the actual Today and Calendar controls to appear before taking a screenshot;
all passed. Total: **27 passed, zero failures or skips, 136 screenshots and 27
replay traces**. A five-page PDF shows selected viewport screenshots. Not all
proofs are encoded as video; no real phone, installed PWA verification, screen
reader, field network performance or live provider outcome is implied.

The [style inventory](mobile-style-inventory-2026-12-06.jsonl.gz) indexes
49 tracked web/admin CSS files and 16 candidate inline-style files for
colors, radii, typography, motion, keyboard/safe area, layering, focus
and responsive rules by source location. It is a lexical source inventory;
it does not assert cascade dominance, dynamic class coverage or browser
specificity. Motion is lock-resolved but no direct tracked runtime import
was observed in this pass; preserve existing CSS/Radix behavior before adding
another animation dependency.

## Open findings and next gates

1. **Privacy first:** A separate synthetic component check found that
   closing a dirty provider media composer alone invoked upload and publish
   stubs. No real media was published. A follow-up should require deliberate
   publication and check close, escape, backdrop and error/retry behavior.
2. **Booking amount usability:** A separate fixture found that a valid
   200,005-Rial legal full deposit left Continue inaccessible; fix the input
   representation against the existing exact server amount, not the policy.
3. **Offline profile behavior:** A separate baseline check found that a valid
   hyphenated handle received the generic offline fallback instead of the
   warmed anonymous profile shell. This does not describe live route failure.
4. **Before redesign:** Separate current shipped tokens from reference
   prototypes; verify physical iOS/Android and standalone behavior, affected
   journeys with genuine API authority, screen readers and field CWV.
   Preserve RTL, direction-aware gestures, tenant and role boundaries, and
   zero-animation usability. Report Phase 0 before starting visual changes.

No mobile product or brand redesign was implemented. The audit is a usable
source/fixture checkpoint, not a declaration that all physical-device,
release or every-route interaction criteria are complete.
