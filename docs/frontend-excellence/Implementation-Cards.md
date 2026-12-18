# Findings and implementation cards

Each row below is one stable finding and one implementation task. All tasks are **proposed**, not implemented. Evidence labels distinguish established behavior from hypotheses. Defaults: mobile 320/390/430 plus desktop 1440, Persian RTL, keyboard/reduced motion, deterministic error recovery, no external writes in fixtures. Each card is independently reversible until coordinated rollout. Estimated complexity S/M/L is scope, not hours. Parallel pairs may proceed after listed dependencies; preserve old links/data/contract boundaries.

**Counts:** 41 findings and tasks; P0 0, P1 29, P2 9, P3 2, P4 1. Categories: A11Y 3, ARCH 1, DATA 4, DS 1, JOY 1, MOB 2, OBS 3, PERF 2, RTL 2, SEC 4, STATE 3, TEST 3, UI 3, UX 9.

| Task | Finding | Priority | Dependency |
|---|---|---|---|
| [FE-P00-001](#fe-p00-001) | TEST-001 | P1 | None |
| [FE-P01-001](#fe-p01-001) | STATE-001 | P1 | FE-P00-001 |
| [FE-P01-002](#fe-p01-002) | SEC-001 | P1 | FE-P00-001 |
| [FE-P01-003](#fe-p01-003) | DATA-001 | P1 | FE-P01-002 |
| [FE-P01-004](#fe-p01-004) | A11Y-001 | P1 | FE-P00-001 |
| [FE-P02-001](#fe-p02-001) | STATE-101 | P1 | FE-P01-001 |
| [FE-P02-002](#fe-p02-002) | DATA-002 | P2 | FE-P00-001 |
| [FE-P02-003](#fe-p02-003) | ARCH-001 | P2 | FE-P02-001 |
| [FE-P03-001](#fe-p03-001) | DS-001 | P1 | FE-P00-001 |
| [FE-P03-002](#fe-p03-002) | UI-001 | P1 | FE-P03-001, FE-P04-001 |
| [FE-P03-003](#fe-p03-003) | UI-003 | P2 | FE-P03-001, FE-P07-001 |
| [FE-P04-001](#fe-p04-001) | UX-201 | P1 | FE-P02-003 |
| [FE-P04-002](#fe-p04-002) | MOB-001 | P1 | FE-P03-001, FE-P04-001 |
| [FE-P05-001](#fe-p05-001) | DATA-101 | P1 | FE-P02-002 |
| [FE-P05-002](#fe-p05-002) | UX-104 | P1 | FE-P05-001, FE-P10-001 |
| [FE-P05-003](#fe-p05-003) | UX-101 | P1 | FE-P04-001, FE-P06-001 |
| [FE-P06-001](#fe-p06-001) | UX-102 | P1 | FE-P02-001, FE-P08-002 |
| [FE-P06-002](#fe-p06-002) | UX-103 | P1 | FE-P02-001 |
| [FE-P06-003](#fe-p06-003) | SEC-003 | P1 | FE-P06-002, FE-P01-002 |
| [FE-P07-001](#fe-p07-001) | UX-202 | P1 | FE-P04-001, FE-P06-001 |
| [FE-P07-002](#fe-p07-002) | A11Y-201 | P1 | FE-P07-001, FE-P04-002 |
| [FE-P07-003](#fe-p07-003) | UX-204 | P1 | FE-P08-002 |
| [FE-P08-001](#fe-p08-001) | UX-203 | P1 | FE-P01-002, FE-P04-001 |
| [FE-P08-002](#fe-p08-002) | UX-205 | P1 | FE-P08-001, FE-P01-003 |
| [FE-P08-003](#fe-p08-003) | TEST-201 | P1 | FE-P01-001, FE-P01-002 |
| [FE-P09-001](#fe-p09-001) | PERF-001 | P1 | FE-P00-001 |
| [FE-P09-002](#fe-p09-002) | PERF-002 | P2 | FE-P09-001 |
| [FE-P09-003](#fe-p09-003) | DATA-003 | P2 | FE-P05-001 |
| [FE-P09-004](#fe-p09-004) | SEC-002 | P1 | FE-P08-002, FE-P09-003 |
| [FE-P09-005](#fe-p09-005) | OBS-002 | P2 | FE-P02-002, FE-P09-004 |
| [FE-P10-001](#fe-p10-001) | RTL-002 | P1 | FE-P04-001 |
| [FE-P10-002](#fe-p10-002) | RTL-001 | P2 | FE-P10-001 |
| [FE-P10-003](#fe-p10-003) | A11Y-005 | P1 | FE-P01-004, FE-P04-002 |
| [FE-P10-004](#fe-p10-004) | SEC-004 | P2 | FE-P09-004 |
| [FE-P11-001](#fe-p11-001) | UI-002 | P3 | FE-P03-001, FE-P05-002, FE-P09-002 |
| [FE-P11-002](#fe-p11-002) | JOY-001 | P3 | FE-P06-001, FE-P06-002, FE-P10-003 |
| [FE-P12-001](#fe-p12-001) | TEST-002 | P1 | FE-P06-003, FE-P07-003, FE-P09-004, FE-P10-003 |
| [FE-P12-002](#fe-p12-002) | OBS-001 | P4 | FE-P11-002, FE-P12-001 |
| [FE-P02-004](#fe-p02-004) | STATE-102 | P1 | FE-P01-003, FE-P02-001 |
| [FE-P04-003](#fe-p04-003) | MOB-002 | P1 | FE-P01-001, FE-P01-002, FE-P04-001 |
| [FE-P09-006](#fe-p09-006) | OBS-003 | P2 | FE-P09-005, FE-P10-003 |

<a id="fe-p00-001"></a>
### FE-P00-001 · Pin complete baseline and independently certify runtime evidence
- **TEST-001; P1; M; proposed. Evidence:** Test + source.
- **Source:** web/e2e/helpers/premium-fixture.ts; web/playwright.provider-experience.config.ts.
- **Problem:** Current fixtures isolate export but often represent legacy-only or happy paths. Network boundary tests are not role acceptance.
- **Target/implementation:** Add an explicit export-only CI/local runner, synthetic fixture catalogue with role/state labels, lab device matrix and source ledger; no app server or external requests. Include reproducible browser engine hashes.
- **Acceptance:** Separate build, export contract, page-shell smoke, mocked journey, isolated API/DB and staged real-device outcomes. All 29 shells plus boundary aliases; rerun exact commands from clean checkout.
- **Dependency:** None.

<a id="fe-p01-001"></a>
### FE-P01-001 · Make checklist Edit navigational only
- **STATE-001; P1; S; proposed. Evidence:** Runtime reproduced at 390px for both checklist Edit actions; the normal explicit-step regression passes separately.
- **Source:** web/components/provider/setup.tsx:157,164; web/e2e/profile-submit.spec.ts.
- **Problem:** On publish, Edit invokes save; a dirty stage can traverse the command path even though Back already uses a pure step update.
- **Target/implementation:** Route both checklist actions through step transition with dirty state retained. Real Save/Continue/Publish still use captured revision/body; local draft indicator distinguishes pending from same-tab persistence.
- **Acceptance:** Dirty publish → Edit Details and Edit Services, Tab, blur, focus and reload cause zero writes. Valid explicit finish makes exactly one endpoint-specific write at 320/390/1440.
- **Dependency:** FE-P00-001.

<a id="fe-p01-002"></a>
### FE-P01-002 · Scope and expire safe drafts
- **SEC-001; P1; M; proposed. Evidence:** Source; privacy risk, not observed leakage.
- **Source:** web/lib/setup/draft.ts; web/components/provider/studio.tsx:15–18; web/components/auth/account-panel.tsx; web/components/auth/session-core.ts.
- **Problem:** Raw sessionStorage JSON has no TTL/schema/sweep; Studio key differs in actor scope; quota failures must not erase the in-memory draft.
- **Target/implementation:** Introduce one versioned envelope for approved fields only; namespace actor, realm, workspace, version; validation, upper size, TTL, purge on logout/identity change, opt-in on sensitive journeys. Keep private media/answers out.
- **Acceptance:** Two owners, tab reload, logout, stale revision, blocked storage and discard: no cross-user draft, no silent save, no private blob/OTP in Storage or logs.
- **Dependency:** FE-P00-001.

<a id="fe-p01-003"></a>
### FE-P01-003 · Make studio publish recover after outcome unknown
- **DATA-001; P1; M; proposed. Evidence:** Source.
- **Source:** web/components/provider/studio.tsx:23–30; web/components/provider/setup.tsx:98–121; command helper.
- **Problem:** Studio creates a new key on each click and maps version conflict and transport ambiguity to a generic error.
- **Target/implementation:** Use frozen command/body/version and authoritative readback. A changed intent gets a new key only after reconciliation; preserve old public revision and editable diff on 412.
- **Acceptance:** Lost committed response then retry: one publication. Simulate 412 and invalid payload separately; input retained, local retry does not double-publish.
- **Dependency:** FE-P01-002.

<a id="fe-p01-004"></a>
### FE-P01-004 · Verify polymorphic button and dialog semantics
- **A11Y-001; P1; S; proposed. Evidence:** Source risk; verify actual consumers.
- **Source:** web/components/ui/button.tsx:16–18; web/components/ui/dialog.tsx.
- **Problem:** Slot may forward native disabled to anchors, which is not the same semantics; dialog has existing focus/drag support worth preserving.
- **Target/implementation:** Use native mutation buttons, navigational links stay links; expose aria-busy, interruptible animation, focus return and one dismiss policy for Escape, outside and swipe.
- **Acceptance:** Enter/Space/pointer repeated while disabled cannot submit; removed opener restores focus to valid fallback; reduced motion and keyboard keep next control visible.
- **Dependency:** FE-P00-001.

<a id="fe-p02-001"></a>
### FE-P02-001 · Model booking transitions explicitly
- **STATE-101; P1; L; proposed. Evidence:** Source.
- **Source:** web/components/booking/journey.tsx:52–193; quote-details.tsx; booking-receipt.tsx; web/lib/api/contract.ts.
- **Problem:** Numbered steps, sessionStorage, quote/auth/price and URL query values have competing lifecycles.
- **Target/implementation:** Extract pure discriminated workflow and URL decoder with server-confirmed receipt; keep cancellation, attempt-key reuse and existing realm fencing. Migrate one route variant at a time.
- **Acceptance:** Unit exhaustive reducer transitions; test back/forward, reload, stale quote, OTP return, actor switch and ambiguous response in both roles. No invented receipts.
- **Dependency:** FE-P01-001.

<a id="fe-p02-002"></a>
### FE-P02-002 · Normalize read ownership and measure invalidation
- **DATA-002; P2; M; proposed. Evidence:** Source; request overhead unmeasured.
- **Source:** web/components/auth/session-core.ts:73–112; web/lib/api/client.ts:57–69; web/lib/api/read-cache.ts:17–29.
- **Problem:** Both transport and realm wrapper coalesce and retry; broad invalidation and full URL keys can cause redundant work but trace is needed.
- **Target/implementation:** Instrument mock request counts first; define canonical keys and fresh/bypass behavior, then constrain invalidation to observed families without crossing scope.
- **Acceptance:** Trace focus, rapid back/forward, two concurrent reads around mutation and request cancellation. Keep stale-write and actor-change behavior correct; no unjustified cache library.
- **Dependency:** FE-P00-001.

<a id="fe-p02-003"></a>
### FE-P02-003 · Extract domain transition and selector seams before reorganizing
- **ARCH-001; P2; M; proposed. Evidence:** Source.
- **Source:** web/components/booking/journey.tsx; web/components/booking/custom-request.tsx; web/components/provider/home.tsx; web/components/public/business.tsx.
- **Problem:** Large client components mix status, requests, presentation and navigation; size alone is not the defect.
- **Target/implementation:** Separate pure contracts/transition/selector, state adapter and rendering per feature. First keep imports/path layout stable. Add dependency-edge checks only for meaningful UI → domain boundary.
- **Acceptance:** Graph/browser parity, no new cycles from changed edges, no initial bundle growth beyond documented budgets, no changed API contract for a pure refactor.
- **Dependency:** FE-P02-001.

<a id="fe-p03-001"></a>
### FE-P03-001 · Resolve competing semantic CSS tokens
- **DS-001; P1; M; proposed. Evidence:** Source.
- **Source:** web/app/globals.css:83; web/app/experience.css:57–68; web/components/provider/studio.css; enrollment.css.
- **Problem:** Duplicate nav height and motion properties resolve by cascade; standalone screens use hard-coded colors.
- **Target/implementation:** Make one semantic layer, preserve existing brand and contrast in each theme; migrate studio/enrollment first without changing workflow.
- **Acceptance:** Computed values deterministic across import sequence; snapshot states and light/dark; test contrast in rendered controls, not only raw palette.
- **Dependency:** FE-P00-001.

<a id="fe-p03-002"></a>
### FE-P03-002 · Bring Studio editor into shared landmarks and primitives
- **UI-001; P1; M; proposed. Evidence:** Source.
- **Source:** web/components/provider/studio.tsx:33–56; studio.css; web/components/provider/shell.tsx.
- **Problem:** Studio combines long form, questions, hours and profile while bypassing shell chrome.
- **Target/implementation:** Use common shell slots, progressive sections and one primary action; keep private question context, focus, step validity and no blur writes.
- **Acceptance:** 320 and enlarged text; visible next action, correct publish blockers and retained field focus; old published form survives unsuccessful save.
- **Dependency:** FE-P03-001, FE-P04-001.

<a id="fe-p03-003"></a>
### FE-P03-003 · Replace non-actionable dashboard card clutter
- **UI-003; P2; S; proposed. Evidence:** Source + hypothesis.
- **Source:** web/components/provider/home.tsx; reports surfaces and .css.
- **Problem:** Operational users must find today’s work, not parse unrelated cards or unexplained numbers.
- **Target/implementation:** Lead with next actionable appointment/request and one concise agenda summary; group metrics on report route, preserve usability of quick actions.
- **Acceptance:** On 390 px day state, identify next action without opening reports or horizontal scrolling. Large numbers and no-data safe, no dark-theme regressions.
- **Dependency:** FE-P03-001, FE-P07-001.

<a id="fe-p04-001"></a>
### FE-P04-001 · Use one role-aware navigation model and canonical Studio routes
- **UX-201; P1; L; proposed. Evidence:** Source.
- **Source:** web/components/provider/shell.tsx:75–101; workspace-menu.tsx; web/lib/provider/navigation.ts.
- **Problem:** Studio replaces Today, Setup, Services and Profile; legacy tab/menu strings remain independent.
- **Target/implementation:** Separate Today, profile and canonical questions route; share destination model across tabs, shortcuts, settings and active trail. Preserve role-eligible old URLs via a transparent redirect or recovery link.
- **Acceptance:** Salon Services reachable; studio no salon or denied commerce tabs; keyboard and back on direct/tenant URLs; no unauthorized view briefly visible.
- **Dependency:** FE-P02-003.

<a id="fe-p04-002"></a>
### FE-P04-002 · Unify viewport and safe-area behavior
- **MOB-001; P1; M; proposed. Evidence:** Source plus static geometry only; keyboard unverified.
- **Source:** web/app/experience.css:203–212; web/app/layout.tsx; web/components/ui/viewport.tsx.
- **Problem:** 640 versus 760 breakpoints and a 100px heuristic coordinate sticky regions imperfectly; rotation and no-VisualViewport need real test.
- **Target/implementation:** Define a single mobile shell breakpoint contract, orientation handling and CSS fallback; keep focused controls and primary buttons clear of keyboard, safe areas and chrome.
- **Acceptance:** Test 640/641/760/761, 320/390/1440, physical iOS/Android keyboard, resize, rotation, zoom and sheet scroll; WCAG 2.4.11 validated.
- **Dependency:** FE-P03-001, FE-P04-001.

<a id="fe-p05-001"></a>
### FE-P05-001 · Bind discovery results and pagination to the filter that produced them
- **DATA-101; P1; M; proposed. Evidence:** Source.
- **Source:** web/components/public/discover.tsx:41–58,127.
- **Problem:** Applied filter/cursor can update before response while old items remain visible after error.
- **Target/implementation:** Track requested, committed and displayed filter/result independently; apply responses by epoch; label stale results or show contextual failure without relabeling.
- **Acceptance:** A results → B offline → retry/Back and late A response; no stale results presented as B, append only matching page, maintain focus and return scroll.
- **Dependency:** FE-P02-002.

<a id="fe-p05-002"></a>
### FE-P05-002 · Give public profiles one type-driven next action
- **UX-104; P1; M; proposed. Evidence:** Source + design hypothesis.
- **Source:** web/components/public/business.tsx:72–73,199,260,327; app/business/page.tsx.
- **Problem:** Studio form and salon custom CTA exist, but catalogue presence and sticky branch can compete with type-specific actions.
- **Target/implementation:** Use shared eligibility projection; lead with portfolio for studios, service duration for salon; explain incomplete/offline and show neutral unknown type load. Keep gallery navigation and verified location.
- **Acceptance:** Salon direct/custom on/off, studio published/unpublished and unknown/offline, both URI forms; confirm copy, keyboard gallery, no wrong-type flash.
- **Dependency:** FE-P05-001, FE-P10-001.

<a id="fe-p05-003"></a>
### FE-P05-003 · Create a coherent appointments and requests hub
- **UX-101; P1; M; proposed. Evidence:** Source.
- **Source:** web/components/customer-nav.tsx:7–11; customer-menu.tsx:10–14; booking request routes; wallet legacy route.
- **Problem:** Appointments nav points to wallet and negotiated requests are buried in a different menu.
- **Target/implementation:** Expose upcoming, pending/needs-action, past and history in one destination with verified state vocabulary. Keep legacy deep links and eligible historic receipts separate.
- **Acceptance:** Customer can reach active appointment and pending studio offer within two obvious navigation actions at 390. Browser Back preserves list position, old links do not initiate finance.
- **Dependency:** FE-P04-001, FE-P06-001.

<a id="fe-p06-001"></a>
### FE-P06-001 · Keep typed appointment confirmation payment-free
- **UX-102; P1; L; proposed. Evidence:** Source; staging proof required.
- **Source:** web/components/booking/journey.tsx:157–193,286–289; request-details.tsx; booking-receipt.tsx; review-step.tsx.
- **Problem:** Legacy branches and scheduling contract coexist; frontend route alone cannot establish all new paths avoid gateway.
- **Target/implementation:** Keep render branches typed; duration and unknown price explicit; an atomic server-confirmed booking is the only success state. Preserve read-only legacy receipts and recovery until owner policy allows removal.
- **Acceptance:** Recording fakes prove zero new wallet/gateway calls for direct salon and negotiated confirmation, preserve conflict recovery and legacy readback. Backend contract is blocking for end-to-end sign-off.
- **Dependency:** FE-P02-001, FE-P08-002.

<a id="fe-p06-002"></a>
### FE-P06-002 · Make mandatory studio image explicit and safely recover upload
- **UX-103; P1; M; proposed. Evidence:** Source.
- **Source:** web/components/booking/custom-request.tsx:276–308,350–408.
- **Problem:** UI readiness checks general attachments in one path; audio/video must not satisfy required private image. Server enforcement is separate.
- **Target/implementation:** Dedicated required image slot with preview/replace and accessible progress. Keep allowed optional media separate. On stale form restore compatible answers in memory only, verify upload scope.
- **Acceptance:** Audio-only, aborted chooser, oversized/413, stale form, expired upload, lost result and repeat tap; no private data persisted or tracked. Confirm server media validation independently.
- **Dependency:** FE-P02-001.

<a id="fe-p06-003"></a>
### FE-P06-003 · Make private reference visibility clear and test its boundaries
- **SEC-003; P1; M; proposed. Evidence:** Source gap.
- **Source:** web/components/booking/custom-request.tsx; public/business.tsx; privacy page.
- **Problem:** Attachment choice requires informed assurance; backend enforces access/retention, not copy or client UI.
- **Target/implementation:** Inline notice says intended viewers, verifies actual retention policy before using it, offers replace/cancel and does not show file in public media or toast.
- **Acceptance:** Cross-tenant and stale URL in isolated API tests; client review confirms no names/images in telemetry, browser persistence or cached response.
- **Dependency:** FE-P06-002, FE-P01-002.

<a id="fe-p07-001"></a>
### FE-P07-001 · Enable the right manual appointment action and request shortcut
- **UX-202; P1; M; proposed. Evidence:** Source; typed calendar runtime unverified.
- **Source:** web/components/provider/calendar.tsx:211–214,233; home.tsx:206.
- **Problem:** Manual calendar assumes a service catalogue; request shortcut depends on legacy approval service rather than active custom capability.
- **Target/implementation:** Use salon service picker vs studio summary/duration; request shortcut follows server capabilities. No availability change until explicit confirmed action.
- **Acceptance:** No-service tattoo calendar, configured salon custom intake, conflicting time, readback after timeout, preserve calendar date and entry point.
- **Dependency:** FE-P04-001, FE-P06-001.

<a id="fe-p07-002"></a>
### FE-P07-002 · Give calendar an equivalent list path and operable touch targets
- **A11Y-201; P1; M; proposed. Evidence:** Source.
- **Source:** web/components/calendar/{schedule.tsx,schedule.css,agenda.tsx}; provider/calendar.tsx.
- **Problem:** Tiny time-grid targets support density but cannot be the only booking or move mechanism.
- **Target/implementation:** Use existing Agenda as equivalent operation; text day/time and selection controls; explicit non-drag move with validation.
- **Acceptance:** 320 at enlarged text and desktop keyboard; 44–48px primary mobile controls, status announced, no drag needed, receipts and conflict states preserved.
- **Dependency:** FE-P07-001, FE-P04-002.

<a id="fe-p07-003"></a>
### FE-P07-003 · Retire legacy initiation without dropping valid historical access
- **UX-204; P1; L; proposed. Evidence:** Source; policy-dependent.
- **Source:** web/components/provider/workspace-menu.tsx; provider/home.tsx:236; money/{campaigns,wallet}.tsx; payment route.
- **Problem:** Legacy settings links and copy can suggest retired transactions before backend gates are proven.
- **Target/implementation:** Gate links and actions by verified policy, preserve safe history/recovery and map old backlinks; remove misleading collection/credit copy only after contract check.
- **Acceptance:** Old bookmarks, stored receipt and pending refund recovery remain valid as agreed; no outbound forbidden initiation, still allows verified provider subscription.
- **Dependency:** FE-P08-002.

<a id="fe-p08-001"></a>
### FE-P08-001 · Separate sales closure from retryable offers failures
- **UX-203; P1; M; proposed. Evidence:** Source.
- **Source:** web/components/provider/enrollment.tsx:22–43,142–160.
- **Problem:** Closure, empty catalogue and transport failure can collapse to one screen; empty-link reload loses choice/name.
- **Target/implementation:** Typed loading/error/closed/empty/ready state, local retry preserves fields, no write on GET retry or field edits.
- **Acceptance:** Name/type survives retry and session-safe resume; explicit valid proceed makes one POST; expired unpaid direct route cannot flash private UI.
- **Dependency:** FE-P01-002, FE-P04-001.

<a id="fe-p08-002"></a>
### FE-P08-002 · Explain activation, renewal and gateway return from actual state
- **UX-205; P1; L; proposed. Evidence:** Source; owner and staging gates pending.
- **Source:** web/components/subscription/{checkout,status}.tsx; web/components/provider/enrollment.tsx; web/app/payment/page.tsx.
- **Problem:** Existing checkout and legacy returns share concerns; URL or local state must not imply a verified term.
- **Target/implementation:** Condition work area on authoritative, current provider entitlement, separate payment pending from active/lapsed, allow safe recovery without rebilling.
- **Acceptance:** Concurrent checkout/return, invalid session, expiry, retry and ordinary customer path; no activation via redirect params; requires backend payment/legacy cohorts agreement.
- **Dependency:** FE-P08-001, FE-P01-003.

<a id="fe-p08-003"></a>
### FE-P08-003 · Cover profile/account/username/media write boundaries independently
- **TEST-201; P1; M; proposed. Evidence:** Source + fixture evidence.
- **Source:** web/components/auth/account-panel.tsx:65–77,100–104; provider/username-editor.tsx; provider/profile-editor.tsx; e2e/profile-submit.spec.ts.
- **Problem:** Tracked profile-submit mock exercises setup only, not account PATCH or separate upload/username commands.
- **Target/implementation:** Instrument writes per endpoint, keep field edits local, verify intentional image chooser preview vs explicit upload controls according to approved product behavior.
- **Acceptance:** Separate zero focus/blur writes with actor/version change, reload, quota, cancellation, stale conflict and exactly one valid explicit action per form.
- **Dependency:** FE-P01-001, FE-P01-002.

<a id="fe-p09-001"></a>
### FE-P09-001 · Restore provider setup/services startup budget without raising thresholds
- **PERF-001; P1; S; proposed. Evidence:** Fresh test.
- **Source:** web/perf-budgets.json; web/scripts/verify-export.mjs; provider shared entry.
- **Problem:** Fresh build setup/services/hours JS are all above the unchanged 187,048 ceiling by 47/44/46 bytes respectively; export gate fails. Trace shared setup/services chunk before selecting a cut.
- **Target/implementation:** Keep current budget, quantify startup graph, defer non-entry feature or reduce shared import; do not strip existing draft/guard logic. Report all routes.
- **Acceptance:** Existing yarn verify exits 0 at pinned build tools; no large regression in nearby routes; compare assets and test higher-value route interactions.
- **Dependency:** FE-P00-001.

<a id="fe-p09-002"></a>
### FE-P09-002 · Create route performance baselines and media policy
- **PERF-002; P2; M; proposed. Evidence:** Requires verification.
- **Source:** web/components/public/business.tsx; marketing media; web/public/fonts/; export scripts.
- **Problem:** Asset census and gzip do not reveal LCP, INP, CPU or requests on actual devices.
- **Target/implementation:** Measure cold/warm per route, mobile throttling, hero size/priorities and hydration. Optimize only attributed work, local fonts and source-responsive imagery under layout reservations.
- **Acceptance:** Five-repeat lab capture for six routes; no fake field metrics; separate user p75 rollout metrics, segmentation and privacy.
- **Dependency:** FE-P09-001.

<a id="fe-p09-003"></a>
### FE-P09-003 · Render public offline snapshots by business type without live claims
- **DATA-003; P2; M; proposed. Evidence:** Source.
- **Source:** web/lib/api/public-directory-cache.ts; web/components/public/discover.tsx; service worker.
- **Problem:** Persisted projection is bounded/redacted but old fields are salon-oriented and snapshots can imply live availability.
- **Target/implementation:** Keep only public-safe reduced fields and expiry/version/canonical type; show source and age; online revalidation before booking.
- **Acceptance:** Offline salon, studio, mixed and stale; no last private query; no raw credential/phone, no stale booking claim; old snapshots expire cleanly.
- **Dependency:** FE-P05-001.

<a id="fe-p09-004"></a>
### FE-P09-004 · Validate offline and restored-session entitlement
- **SEC-002; P1; M; proposed. Evidence:** Source; unverified entitlement gap.
- **Source:** web/lib/api/offline-views.ts; web/components/auth/session-core.ts; web/public/sw.js.
- **Problem:** Existing memory-only proof-fenced view and static cache are strengths; paid expiry plus BFCache restore not demonstrated.
- **Target/implementation:** Fail closed on unknown scope/expiry, refresh on visibility/BFCache, purge where required, keep public-safe offline shell and useful status.
- **Acceptance:** Revoked, expired, two owners, cross-realm, interrupted update and SW upgrade; no private API in CacheStorage, no sensitive projection on stale proof.
- **Dependency:** FE-P08-002, FE-P09-003.

<a id="fe-p09-005"></a>
### FE-P09-005 · Measure and harden inbox reconnect, ordering and announcements
- **OBS-002; P2; M; proposed. Evidence:** Source + protocol risk.
- **Source:** web/components/notifications/runtime.tsx:83–165; web/lib notification transport.
- **Problem:** Scope checks and auth-loss clearing exist; reconnect bursts and replay need evidence.
- **Target/implementation:** Trace event coalescing, monotonic unknown resolution and single active stream. Add visibility-aware/live announcement policy, no PII in logs.
- **Acceptance:** Disconnect/reconnect storm, offline, duplicate/out-of-order and actor flip. No stale toast; provider navigable and output controlled.
- **Dependency:** FE-P02-002, FE-P09-004.

<a id="fe-p10-001"></a>
### FE-P10-001 · Neutral shared metadata and role-native Persian copy
- **RTL-002; P1; S; proposed. Evidence:** Source.
- **Source:** web/app/{layout.tsx,business/page.tsx,discover/page.tsx}; web/components/booking/journey.tsx.
- **Problem:** Current metadata/fallback tells tattoo users they are in a salon tool; landing advertises free signup while typed enrollment has a required subscription path. Verify commercial messaging against the approved catalogue rather than assuming old copy is authoritative.
- **Target/implementation:** Use neutral public titles/fallback and login copy, resolve kind once authoritative, replace unsupported free claims with transparent provider pricing/eligibility, preserve canonical/noindex. Add consent-safe copy review.
- **Acceptance:** Test tab title, h1 accessible fallback, screen reader and zero wrong-type paint in salon/studio/unknown.
- **Dependency:** FE-P04-001.

<a id="fe-p10-002"></a>
### FE-P10-002 · Govern mixed-direction inputs, dates and status
- **RTL-001; P2; M; proposed. Evidence:** Source.
- **Source:** web/lib/format.ts; provider/shell.tsx; calendar and account surfaces.
- **Problem:** Root RTL and some isolated handles work; mixed punctuation, dates and copy need consistent rules.
- **Target/implementation:** Tokenize display vs canonical phone/date/time and isolate embedded Latin; reserve physical direction for semantic icons; standardize locale-aware labels.
- **Acceptance:** Mixed name/handle, Tehran midnight, Persian/Arabic digits, half-space search, keyboard arrow behavior by control, chosen WCAG cases.
- **Dependency:** FE-P10-001.

<a id="fe-p10-003"></a>
### FE-P10-003 · Make auth and app feedback usable at zoom and by screen reader
- **A11Y-005; P1; M; proposed. Evidence:** Source + AT unverified.
- **Source:** web/components/auth/; web/components/ui/request-state.tsx; web/app/error.tsx.
- **Problem:** OTP, error announcements and sheet focus need full AT coverage; no compliance conclusion from fixture.
- **Target/implementation:** Stable labels, paste and autofill where appropriate, clear timeout instructions, correctly sequenced live status, linked field errors and error-summary focus.
- **Acceptance:** Keyboard and manual TalkBack/VoiceOver; enlarged text, RTL input, wrong/expired OTP and network retry, no secret copy/log leakage.
- **Dependency:** FE-P01-004, FE-P04-002.

<a id="fe-p10-004"></a>
### FE-P10-004 · Inspect external links, unsubscribe/return and contact import privacy
- **SEC-004; P2; M; proposed. Evidence:** Requires verification.
- **Source:** web/app/{unsubscribe,payment}/; web/components/provider/clients.tsx; web/lib/api/.
- **Problem:** Tokenized and contact surfaces need explicit minimal data and safe redirection invariants.
- **Target/implementation:** Review real caller paths and permission prompts; allow only approved destinations, avoid displaying or persisting raw tokens, stop deduped errors from exposing personal data.
- **Acceptance:** Invalid/expired token safe, invite only synthetic contacts, refusal and retry, internal-return scope verified without production actions.
- **Dependency:** FE-P09-004.

<a id="fe-p11-001"></a>
### FE-P11-001 · Apply editorial discovery and restraint
- **UI-002; P3; M; proposed. Evidence:** Design hypothesis grounded in rendered shell.
- **Source:** web/components/{marketing,public}/; web/public/images/.
- **Problem:** Asset hierarchy and repeated container chrome compete with real work. The user's perception remains to be tested.
- **Target/implementation:** Use real portfolio hero, fewer nested card borders, scoped status and intentional contrast. Preserve brand-approved content, tokens and load budget.
- **Acceptance:** Before/after five role tasks and controlled screenshot review; one action per major pane, image sizes stable, reduced motion and readability preserved.
- **Dependency:** FE-P03-001, FE-P05-002, FE-P09-002.

<a id="fe-p11-002"></a>
### FE-P11-002 · Make confirmed, submitted and awaiting action feel different
- **JOY-001; P3; M; proposed. Evidence:** Design hypothesis.
- **Source:** web/components/booking/{booking-receipt,custom-request,request-details}.tsx; notification surfaces.
- **Problem:** Visual success treatments risk making a brief feel like a confirmed visit without spoken or visible state.
- **Target/implementation:** Status hierarchy: exact date/time only when confirmed, otherwise who acts next and why. Add restrained progress feedback and visible recovery; no extra click for frequent actions.
- **Acceptance:** Moderated comprehension pass, AT announcement, no motion delay, test simultaneous or reflected state without confetti.
- **Dependency:** FE-P06-001, FE-P06-002, FE-P10-003.

<a id="fe-p12-001"></a>
### FE-P12-001 · Run cross-role release matrix and rehearse rollback
- **TEST-002; P1; L; proposed. Evidence:** Verified coverage gaps.
- **Source:** web/e2e/; web/perf-budgets.json; docs/two-business-types/CUTOVER.md.
- **Problem:** Static tests and shell geometry do not prove physical browsers, assistive tech, vendor/DB/network or rollback.
- **Target/implementation:** Stage a separately authorized synthetic end-to-end rehearsal; run mobile, accessibility, error states, service worker migration, cross-role cache and backend gate proofs.
- **Acceptance:** Record provenance and measured results for all states; no new legacy charges, no data leakage, and safe rollback without data/history loss. Keep production off pending authorization.
- **Dependency:** FE-P06-003, FE-P07-003, FE-P09-004, FE-P10-003.

<a id="fe-p12-002"></a>
### FE-P12-002 · Establish privacy-first product metrics and validation cadence
- **OBS-001; P4; M; proposed. Evidence:** Research hypothesis.
- **Source:** web surface event adapters; approved analytics gateway dependency.
- **Problem:** No verified behavioral or field baseline supports claimed conversion or joy.
- **Target/implementation:** Run moderated baseline and define anonymous route/outcome/release timing, no typed text or ID. Baseline by device, locale and workflow.
- **Acceptance:** Privacy review, redaction regression and event schema tests before collecting. Report uncertainty, denominators and opt-out; do not infer real user change from synthetic data.
- **Dependency:** FE-P11-002, FE-P12-001.


<a id="fe-p02-004"></a>
### FE-P02-004 · Fence uncertain commands by immutable intent
- **STATE-102; P1; M; proposed. Evidence:** Source-confirmed hook behavior; user-visible misrouting remains a hypothesis.
- **Source:** web/components/provider/use-command.ts (run, pending, clear), use-leave-guard.ts; enumerate consumers before editing. Related DATA-001 and STATE-101.
- **Problem:** After an uncertain attempt the hook selects pending.current regardless of the new path/options passed to run. This correctly preserves a retry key but can replay the previous operation under a different apparent action if any caller permits a changed intent. A shallow options spread does not establish immutable nested payload ownership.
- **Target/implementation:** Keep the existing lock and idempotency; make retry an explicit operation, freeze a canonical request snapshot, require matching intent identity, block incompatible new mutations until server readback or a documented safe resolution. Display pending operation and its scope. Clear only when resolved. Review every caller and version/conflict mapping; backend readback is an external dependency if unavailable.
- **Acceptance:** Simulate A committed with lost response then attempt B: no request for B and no silently replayed A under B's label. Explicit Retry repeats A's original path/body/version/key exactly, even after form mutation. After verified A resolution, B gets a fresh key. Repeat duplicate clicks, 412, abort, sign-out and actor switch at 320/390/1440. Test pure command state and every affected calendar/editor path with synthetic fixtures.
- **Dependency:** FE-P01-003, FE-P02-001. Rollback: preserve original attempt semantics; never replay an unresolved command merely to migrate.

<a id="fe-p04-003"></a>
### FE-P04-003 · Make navigation and scroll restoration interruption-safe
- **MOB-002; P1; M; proposed. Evidence:** Source-confirmed mechanisms, cross-browser failure not reproduced.
- **Source:** web/components/provider/use-leave-guard.ts, use-scroll-position.ts; provider shell and all hook callers. Related UX-201 and STATE-001.
- **Problem:** Link capture and beforeunload plus optional Navigation API traverse are not proof that router.push/replace, history gestures, BFCache and unsupported Navigation API environments protect all drafts. Scroll restoration falls back to pathname alone (not view key) and waits for target height until user interaction; a filtered/shortened view can leave restoration pending.
- **Target/implementation:** Inventory transition entrypoints and guard only genuinely unsafe exits; distinguish safe persisted drafts from ephemeral private edits and ambiguous commands. Define explicit discard/keep/continue; do not trap users. Bind ephemeral scroll to canonical view key/history entry and actor lifecycle where applicable. Clamp once content settles; cancel restoration on interaction or changed view. Keep safe numeric history only and bound memory.
- **Acceptance:** Draft survives or receives clear discard confirmation on tabs, programmatic navigation, back/forward, iOS history gesture and reload where supported; no extra prompt for clean/safely stored draft. Tests: stale long-list offset then shorter result, same-path different filter, delayed render, pointer interrupt, logout and failed storage. No cross-view jump or focus obscuration, no unintended API writes. Keyboard and mobile real-device checks remain required.
- **Dependency:** FE-P01-001, FE-P01-002, FE-P04-001. Rollback: preserve prior safe storage and navigation paths.

<a id="fe-p09-006"></a>
### FE-P09-006 · Make notification interruptions and read recovery predictable
- **OBS-003; P2; M; proposed. Evidence:** Source; actual delivery/recovery and accessibility outcomes unverified.
- **Source:** web/components/notifications/{mount,runtime,context,toasts}.tsx and toasts.css. Related OBS-002.
- **Problem:** Dynamic controller import catches failures without visible recovery; opening a toast dismisses it before read mutation confirmation and catches failure. Toast preference is stored by realm rather than principal, which may be appropriate for a device setting but is not explicitly explained. Timed toasts are not a durable inbox substitute.
- **Target/implementation:** Preserve scoped snapshots, abort cleanup, 44px dismissal, hover/focus pause and reduced-motion behavior. Add a bounded retry for failed chunk load without an infinite loop; keep durable unread status authoritative and provide understandable recovery if read fails. Explicitly decide whether preference belongs to device or account before changing the key. Test actionable inbox navigation independently of toast availability. Prevent overlay from obscuring modal/keyboard focus; no sensitive toast payload in persistent logs.
- **Acceptance:** Failed import then restored network loads controller once; failed read leaves durable unread item actionable and avoids false success; 401/403/account switch clears prior toast; timer pauses during focus, no duplicate announcements, keyboard close returns valid focus. Test 320/390/430 landscape and desktop, reduced motion, offline/reconnect and both realms.
- **Dependency:** FE-P09-005, FE-P10-003. Rollback: retain inbox/read API and server truth, remove only enhanced toast recovery if needed.
