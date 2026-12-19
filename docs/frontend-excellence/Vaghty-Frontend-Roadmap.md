# Vaghty frontend excellence roadmap

**Latest dev revalidation:** [d539baf3 evidence and priority corrections](Revalidation-d539baf3.md). The static export budget and the two OTP cases now pass; two checklist Edit buttons still write the draft without explicit submit. The earlier assessment is retained below as historical evidence.

**Continuation status (19 Dec 2026):** [Additional source review and CI checkpoint](Continuation-2026-12-19.md) extends the ledger to 87 targeted source paths and 41 proposed tasks. The audit remains partial; original runtime evidence below is from the prior checkpoint, not a new run.

**Decision:** start with correctness at navigation, profile draft and booking boundaries, then give salon and studio users distinct workflows in one recognizable shell. Do not start with a visual rewrite. The UI can feel more premium immediately by making the next action clear, preserving work, and distinguishing intent from confirmation.

## 1–5. Executive summary, metadata, scope, repository, coverage

- Repository: [vaghty/tattoo](https://github.com/vaghty/tattoo), integration branch [dev](https://github.com/vaghty/tattoo/tree/dev), audited commit [dd696300e61e37123a6b450de2b96c8ca667c846](https://github.com/vaghty/tattoo/commit/dd696300e61e37123a6b450de2b96c8ca667c846), checked Dec 19 Tehran. At audit start the two-business-types feature branch had the same head; main remained 7792485d6b03faa7b358fd83ae707c341a421378 and the unrelated infrastructure branch remained 224efdefe63a3b547db915ef32770841fc0b265a. Do not generalize this branch to deployed behavior.
- Branch comparison: feature/typed-scheduling-continuation also matched dev. The unmerged work/vaghty-release-1219 was six commits ahead at 20188326c9984622647a12394ca7b029846b027a. It already adds actor scoping to the Studio draft key, stale questionnaire refresh, additional profile tests and corrected copy assertions for the two OTP cases below. It still creates a fresh Studio publish key; verify the dirty checklist separately. These selective source checks are not a validation of that branch. Reconcile and rerun after its reviewed integration, rather than duplicating fixes.
- The previous base tree had been reconstructed and tree-verified. For this audit the 92 compare entries since 21d73603 were materialized in a detached worktree and individually checked against connector blob hashes. Reconstructed tree 56bc6f5f80888144c439b06325377eb82a4093e9. No application edits, dependency upgrades, migrations, live vendor calls, staging or production changes.
- Reviewed repo guidance in .agent/CONTEXT.md and .agent/MEMORY.md and the current [product roadmap](../two-business-types/Vaghty-Roadmap.md), [resume directive](../two-business-types/RESUME.md), [implementation ledger](../two-business-types/LEDGER.md) and verification evidence. Guidance prohibits starting app servers; use static export interception and isolated fixtures. Ledger contains historical summaries; later code and checkpoints take precedence over older phase labels.
- Next 16.5.0, React 19.2.8, TypeScript 5.9.3 strict, Yarn 4.18.0, Tailwind 4, Radix, Lucide, motion, Firebase push, React Day Picker. Production is **static export** with Go serving frontend/API on a shared origin; dev-only rewrites are not production routing. No Redux/Zustand/query library found in declared dependencies. Public tenant rewrites and server-controlled auth/business/payment are external contract boundaries.
- 474 tracked paths inventoried. 413 nonbinary, non-lockfile paths machine-scanned, including 344 JS/TS files parsed for structure and imports, and 69 other text paths inspected mechanically. 60 assets catalogued and one dependency lock identified; binary imagery/font coverage is not per-asset visual review. **An automated scan is not a human-style code review.** [Coverage ledger](coverage.tsv) separately marks targeted source excerpts, structural scans and excluded assets; see [evidence](Evidence.md) for counts, fresh tests and limits. [Routes and journeys](Routes-and-Journeys.md) and [implementation cards](Implementation-Cards.md) are actionable companions.

## 6–8. Product, users, and route inventory

Vaghty helps customers choose a business, secure a real appointment or negotiate a request, then return to manage it. Providers need to run today, triage work, and keep a credible public profile. Salon/barber uses the service and duration path, with optional price and separate custom intake; tattoo uses portfolio, a published questionnaire and a private mandatory reference image, then a negotiated appointment. Do not redesign studio as a salon catalogue or imply multiple independent resources where there is one. Subscription is a provider concern. The intended new booking flow must not invoke customer checkout; legacy receipts and authorized reconciliation are distinct from new financial actions.

| Persona | Mental model and signal of success |
|---|---|
| Guest | Can I trust this place, is it for me, what can I do next? Real work, location and one meaningful CTA. |
| Salon customer | What service, duration and time can I book? The receipt must say whether the appointment is confirmed, and what to do next. |
| Tattoo customer | Can I share a personal reference safely, and who replies next? Separate request sent, offer received and confirmed. |
| Returning customer | Where is my appointment or request? One hub, not a financial metaphor. |
| Salon provider | What do I need to do today? Agenda, calendar, services and custom queue only when enabled. |
| Tattoo provider | Which briefs need attention, and when is my next session? Requests and calendar before editor settings. |
| Unpaid or lapsed provider | How do I activate or renew without losing work? Explain verified pending payment, preserve draft, no operational flash. |
| Staff/operator | Separate admin app is outside the frontend audit; do not assume public provider roles inherit staff capability. |

29 page shells are mapped separately from dynamic tenant aliases, URL-driven booking variants and route-level fallbacks. [Full page map and seven journey maps](Routes-and-Journeys.md).

## 9–10. Current architecture and state

```mermaid
flowchart LR
 Route["App Router static page/layout"] --> Shell["Public/customer/provider surface"]
 Shell --> Session["Realm session store and workspace"]
 Shell --> Local["Local UI, forms and URL"]
 Session --> Read["API client + scoped read cache"]
 Read --> Go["Go /v1 API; server authoritative"]
 Local --> Draft["Current tab sessionStorage for chosen drafts"]
 Local --> Commands["Explicit versioned actions and idempotency"]
 Commands --> Go
 Go --> Pub["Redacted public directory snapshot"]
 Session --> Mem["Memory-only bounded private offline views"]
 Export["Static export assets"] --> SW["Credential-free service worker"]
```

Preserve independent customer/provider realms, owner-proof fencing, short-lived cached reads, idempotency, and restrictive service worker boundaries. The fragile part is coupling: booking/journey.tsx combines URL parsing, steps, drafts, quote recovery and legacy payment; provider/setup.tsx combines editable data, route progression and command state; provider/shell.tsx decides eligibility, routes, tabs and substitutes the entire Studio surface. Code size is a clue, not a reason to split presentational markup that already has one owner.

## 11–16. Design system, mobile, UX, emotional quality, craft and RTL

### A recognizable Vaghty
Keep the existing Persian-first warm surfaces, terracotta action color, ink typography and measured sage feedback. Let salon and studio imagery carry identity, not a different set of gradients or token systems. Put portfolio work before studio details; use grouped service lines rather than cards nested in cards; use a clear day agenda rather than a dashboard studded with generic stats. Retain decorative imagery on editorial discovery only where it supports recognition. Prefer a single primary decision per viewport and two status treatments at most: textual labels and a meaningful symbol. Avoid confetti, fake urgency and motion that delays fast operators.

### Mobile and accessibility
Place primary booking action above safe-area chrome without obscuring focus. Put secondary settings behind explicit labels, not icon-only discovery. Keep a stable bottom-nav geometry across provider roles, with a transparent no-access state. Support 320px reflow, touch-first primary actions (internal 44–48 CSS px, not the WCAG definition), enlarged text, keyboard, reduced motion and non-drag appointment alternatives. Unify breakpoint/keyboard ownership across experience.css and ui/viewport.tsx; test rotation, input-to-input transitions and fallback without VisualViewport. Test physical iOS keyboards and Android rather than treating desktop responsive mode as proof.

### Calm, useful delight
| Stage | Emotional hypothesis, not a measured result | Intervention |
|---|---|---|
| Discovery/profile | Curiosity becomes uncertainty if category or results are mislabeled. | Show applied filter, real work and a coherent next action; keep returned scroll and state. |
| Slot selection | Worry about losing a good time. | Confirm duration/Tehran time, keep selected service, offer nearest alternatives on conflict. |
| Studio brief | Vulnerability about sharing a personal image. | Say who can see it before upload; preview, replace, retention copy only if confirmed; no persistent private blob. |
| Pending and confirmation | Users may equate ‘sent’ with ‘booked’. | Use separate success headings and next operator; subtle state change after server confirmation, not before. |
| Provider setup | Uncertainty whether the platform saved silently. | Local draft indicator, explicit action, field-level errors and one clean saved result. |
| Operator day | Switch costs are more frustrating than a lack of animation. | Put Today, Requests or Calendar in familiar persistent locations; preserve date/filter context. |

### Persian quality rules
Keep lang=fa and dir=rtl; use logical spacing and isolate handles, phone numbers, Latin brands and URLs with bdi or the appropriate local direction. Normalize Persian/Arabic characters and digits for search/canonical API data without silently rewriting displayed names. Use shared Tehran time and calendar helpers, localized public copy and short verbs («ارسال طرح»، «درخواست ارسال شد»، «نوبت قطعی شد»). Neutral boot/metadata copy must not flash the wrong type. Explicitly audit noon/midnight, calendar boundaries, half-spaces, mixed strings and no price vs zero. Do not promise translation locale expansion as a dependency for fixing Persian.

## 17–21. Architecture, framework, state, API and feature requirements

Do not replace static export with a server runtime as a shortcut. Keep server components for static shell/metadata and small dedicated client islands. Inspect actual network and interaction profiles before introducing a query library or changing webpack split rules. First remove accidental workflow coupling using existing React and TypeScript.

| Domain | Current → target owner | Persistence and sync |
|---|---|---|
| Authentication/session | Realm store → same owner; actor epoch + trusted server proof | HttpOnly tokens remain server-managed, visibility/BFCache refresh and auth loss clear views. |
| Server reads | Layered client/cache → one documented key and freshness contract | Key by realm, actor, business and canonical query; cancel stale, targeted invalidation, no private disk. |
| URL state | Query parameters interpreted across screens → explicit typed codec | Share only non-sensitive selectors; restore filtered list/back while stripping private input. |
| Form state | Screen-local plus stored copies → reducer per feature | Local until explicit step submit, no focus/blur/reload network mutations. |
| Safe draft | Raw sessionStorage → schema-versioned bounded persisted allowlist | Realm/actor/workspace/revision; short expiry, failure fallback, explicit discard, logout/quota/conflict tests. Decide together whether same-tab recovery or reopen after full close is wanted. |
| Private tattoo form | Ephemeral state → keep ephemeral | No images, answers, tokens, OTP or contact data in analytics or browser persistence. |
| Commands | Inconsistent per-editor keys → stable immutable attempt snapshot | Retry same intent with same key/body/version; confirm readback after ambiguous response; a conflict preserves draft. |
| Workflow | Numeric steps and conditions → discriminated reducers | Booking/consultation statuses represent server outcome, not assumed client success; support Back, fresh quote and reauth. |
| UI/derived | Local controls, shell contexts → keep local or derive | Never persist incidental menu, focus, errors or duplicated server data. |
| Public offline | Allowlisted snapshot versus live → typed, time-stamped snapshot | No personal query or availability claim, dismiss stale data. |
| Notifications | Realm-scoped stream/inbox → preserve and test | Deduped updates; account switch/reconnect isolation and focus-safe announcement. |

Target modules: components/{public,booking,provider}/ remain migration anchors; extract pure feature reducers and dedicated contract adapters alongside each feature before considering a directory rewrite. Keep shell UI primitives under components/ui/. Introduce an abstraction only after two concrete users and a passing old/new parity gate. Never treat frontend navigation as authorization. Backend dependencies are authoritative eligibility/schema, stable command/receipt readback, appointment confirmation/slots, studio file access, and legacy accounting retirement; request contract fixes separately.

## 22–26. Interaction, state coverage, speed, accessibility and privacy

Separate initial loading, background refresh, submit pending, no data, no filtered matches, closure, unauthenticated, unauthorised, offline, stale/conflict, and outcome unknown. Keep prior content only if explicitly labelled with its prior scope, never as new filter results. A local error should preserve input and focus; an ambiguous command must read back before retry. Use normal page navigation for real destinations, dialog for bounded interruptible edits and sheets only when focus/scroll/Back/keyboard behavior is proven. Preserve current Radix foundations.

Use short immediate press feedback; target 80–120 ms press and 160–240 ms non-blocking transitions, configurable on reduced motion and not normative. No drag-only control and no inaccessible disabled anchor. Focus lands on error summary, dialog opener or documented fallback; a successful receipt has an explicit text status. Use semantic landmark/heading and live region policies instead of indiscriminate ARIA. Secure uploads and status remain server-enforced; avoid exposing identity strings or form values in intake telemetry. Audit against [WCAG 2.2](https://www.w3.org/TR/WCAG22/) including 1.4.10, 2.4.11, 2.5.7, 2.5.8, 3.3.1 and 4.1.3. Automated checks supplement keyboard and AT review, not compliance certification.

Keep existing per-route gzipped JS/CSS gates; do not equate asset bytes to loading time. First collect repeatable cold/warm loaded route traces, then attribute regressions to blocking script, media, fonts, request waterfalls or long interactions. Real field targets are mobile p75 LCP ≤2.5s, INP ≤200ms, CLS ≤0.1 ([Chrome Web Vitals](https://web.dev/articles/vitals)); field metrics unavailable in this audit. Collect five controlled lab runs per key route with trace conditions, disclose mock latency, use WebPageTest/Lighthouse only if configured and approved, and compare field distributions separately. Preserve local fonts; prioritize first real hero image with fixed dimensions and responsive formats, not entire portfolio or hidden widgets.

## 27–30. Code quality, testing, measurements and findings

Current static export, immutable dependencies, strict TypeScript and broad fixture suite are strengths. Add dependency-edge checks and boundary tests where churn occurs; no unnecessary lint strategy rewrite or global state migration. Source census is not a dependency vulnerability review; obtain an approved advisory scan separately, keep logs sanitized, and review real worker/backend privacy in its existing roadmap.

[Implementation cards](Implementation-Cards.md) own finding IDs and severity. [Evidence](Evidence.md) distinguishes fresh checks, prior evidence and limits. Suggested research:
- Moderated: 5–8 Persian-speaking participants per contrasting role for directional friction, not conversion estimation. Run mobile salon booking, studio inquiry and daily provider scheduling; observe backtracking, time, recoverability, next-action comprehension and post-task confidence. Include assistive-tech participants and a low-end Android device. Seek consent; never record genuine references or OTP.
- Funnel: started to confirmed/durable request, unique attempt denominator with separate salon/studio and online/offline cohorts; booking completion excludes sent/expired. Onboarding activation requires verified server term. Time to complete uses client start to accepted receipt; separately count recoverable error, unknown result and concurrent conflict. No unverified user metrics or targets expressed as existing baselines.
- Telemetry: route group, outcome enum, coarse duration bucket, capability class, release revision. No raw tenant ID, name, phone, typed search, prompt answers, images, OTP or free text. Allow opting out where applicable, short retention and redaction test. Establish baselines over representative cohorts before setting change targets.

## 31–35. Scorecard, target journey, architecture, design system and state principles

Overall expert assessment: **5/10** across rated dimensions, rounded; not a measured product metric. Scores are expert judgments (0 nonfunctional, 3 fragile, 5 usable but inconsistent, 7 cohesive and resilient, 9 externally validated; no fractional precision). Target 8 is not a promise. Pairs below share a target but remain individually named.

| Dimension | Current → target | Confidence and evidence |
|---|---|---|
| Mobile; navigation | 5→8; 4→8 | Medium; geometry sampling and split Studio shell. |
| Visual; product identity | 5→8; 6→8 | Medium; warm assets and typography, two competing surface styles. |
| UX; emotional quality | 5→8; unverified→8 | UX medium from flows, emotional impact requires research. |
| Booking; provider | 5→8; 5→8 | Medium; static fixtures, conditional routes, legacy links. |
| Onboarding; design system | 5→8; 4→8 | Medium; explicit drafts plus edit shortcut, conflicting tokens. |
| State; architecture | 5→8; 6→8 | Medium-high source, scoped authority but complex flows. |
| Code; maintainability | 6→8; 5→8 | Medium; strict TS yet concentrated responsibilities and duplicated semantics. |
| Performance; accessibility | unverified→8; unverified→8 | Asset bytes and source controls are not lab/field performance or AT coverage. |
| Persian RTL; reliability; testing | 6→8; 5→8; 6→8 | Medium; RTL layout, gaps in current state and real browser matrix. |

Proposed design tokens: usage names --surface-base, --surface-elevated, --text-strong, --text-muted, --action-primary, --status-error, --focus-ring; one source, semantic per theme, no competing duplicate constants. Proposed spacing rhythm 4/8/12/16/24/32, insert optical exceptions intentionally; 16–18px reading text with Persian-friendly line height; trim display weights before adding another font. Use unmistakable disabled, pending, selected, focused, error and success variants. Component sequence: button and input → status feedback → dialog/sheet → header/nav → cards/lists, not a simultaneous replacement. [Apple tab-bar guidance](https://developer.apple.com/design/human-interface-guidelines/tab-bars) supports stable tab destinations; do not copy iOS chrome. [W3C inline bidi guidance](https://www.w3.org/International/articles/inline-bidi-markup/) grounds isolation. References consulted Dec 19 Tehran.

Suggested profile on a 390px viewport: compact header with share/back → editorial lead image and name/location → portfolio or service group by type → reviews and practical details → contextual bottom action above safe area. Date selection shows the chosen day/slot and duration near the continuing action. Provider mobile header is navigational; Today opens a time-ordered agenda with clarity about conflicts. Desktop uses the same content hierarchy at wider measures, with adjacent preview/calendar panes only if they reduce repeated context switching.

## 36–40. Screen specs, priorities, roadmap and dependency graph

[Routed screen specifications](Routes-and-Journeys.md) and [implementation cards](Implementation-Cards.md) are normative companions. Rank by harm × reach, then confidence and dependency; P0 for proven critical blockers, P1 for observable core friction or meaningful risk, P2 for improvements, P3 for craftsmanship, P4 for strategic experiments. Effort S/M/L is scope, not hours. Prioritize a verified no-write regression and reliable appointment state over a palette release.

```mermaid
flowchart LR
 F0["0 Baseline"] --> F1["1 Correctness safeguards"]
 F1 --> F2["2 State/API foundation"]
 F0 --> F3["3 Design system"]
 F2 --> F4["4 Shared mobile shell"]
 F3 --> F4
 F4 --> F5["5 Discovery and account"]
 F4 --> F7["7 Provider operations"]
 F2 --> F6["6 Booking and consultation"]
 F2 --> F8["8 Onboarding and subscription"]
 F5 --> F6
 F1 --> F9["9 Performance and resilience"]
 F3 --> F10["10 RTL and accessibility"]
 F6 --> F11["11 Craft and delight"]
 F7 --> F11
 F8 --> F12["12 Cross-role release gates"]
 F9 --> F12
 F10 --> F12
 F11 --> F12
```

## 41–48. Migration, verification, release, completeness, open questions and conclusion

- Change one reversible path at a time: capture build/screens/tests, add failing behavior test, keep legacy URL aliases and history reads, introduce capability checked by backend, then switch only the matching role path. Keep and invalidate stale command keys predictably. Revert UI feature or primitive if checks regress; never undo committed appointments or DB history via a front-end rollback. No broad cache purge that loses safe drafts.
- Minimum per slice: compatible build/typecheck/contract/budget, unit tests around pure ownership, 320/390/430/layout and 1440 desktop, keyboard/RTL, a failed request and cross-role test, zero unintended side effects. Keep private API responses out of service-worker CacheStorage and durable client storage; test old tabs. Pre-release: real iOS Safari and Android Chrome, Firefox and WebKit fixtures, 11 widths plus enlarged text/keyboard, moderate throttling, isolated end-to-end Go tests and staged contract checks when separately authorized. Measure focus, contrast and status with assistive tech, not just snapshots. Track Vitals and no observable data loss after screen or session changes.
- Definition of complete: no unresolved P0 or unapproved P1; all role-specific core journeys green including conflict, offline/online, cancel and retry; readable Persian and no unintended horizontal document overflow at supported widths; no bypass of paid/private boundaries; zero unintended booking-side money operations; historical receipt handling remains verified. No performance/accessibility passing claims without the corresponding field/AT evidence.
- Open: authoritative deployed SHA and incoming aliases; durable tab-close policy; existing-account commercial decisions; retention/file permissions for private reference; Kavenegar sender eligibility; exact source for paid expiry and post-return receipts; eligible subgroup of historic bookmarks; accessibility participants and supported OS/device floor. These are dependencies, not reasons to stall independent design and test work.
- Checkpoint owner: continue by extending deep per-file observation around marketing, review/offer panels, notification recovery and every state variant flagged in the coverage ledger. Complete the approved browser/AT matrix before declaring audit coverage exhaustive. No production authorization is implied by this roadmap.

**Strategy:** start with FE-P01-001 and FE-P09-001: stop the reproduced navigation-triggered write and restore the existing export budget. Then establish a retry-safe form contract and clear customer/provider destinations. Then put content, time and the next step ahead of decoration.
