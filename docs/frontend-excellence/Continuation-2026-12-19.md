# Continuation checkpoint — 19 December 2026

Audit base: [dd696300e61e37123a6b450de2b96c8ca667c846](https://github.com/vaghty/tattoo/commit/dd696300e61e37123a6b450de2b96c8ca667c846). Prior documentation checkpoint: 2a3ed98540345c2c5088b71b7ee4c25a70664c0e. This is a source-review continuation, not a fresh runtime run or sign-off.

## Independent checks
- Current dev, typed-scheduling and two-business-types heads match the audit base. Main remains 7792485d6b03faa7b358fd83ae707c341a421378. work/vaghty-release-1219 is six commits ahead, 20188326c9984622647a12394ca7b029846b027a; its compare includes 13 web paths, notably session-core, custom request, studio and tests. Do not duplicate those changes without integration reconciliation.
- Recursive Git tree returned untruncated, 474 tracked web blobs. Root and web AGENTS.md returned 404; .agent/CONTEXT.md and applicable memory guidance reviewed; do not launch app servers. Package manifest independently confirms Next 16.5.0, React 19.2.8, TypeScript 5.9.3, Yarn 4.18.0, static build/export and test commands.
- Checked source at the pinned dev SHA, not main. setup.tsx:157 passes the two checklist Edit buttons through save(), whose :98–112 conditional path POSTs a changed draft; :164 Back is a pure step transition. This independently corroborates the prior runtime reproduction (FE-P01-001).
- Five visible MVP checks runs for the pinned SHA report failure; [latest returned run](https://github.com/vaghty/tattoo/actions/runs/50396737267) has failed verify, image-advisory, Firefox and WebKit jobs. Step-level failure causes were not returned in the job summary; do not infer why. CI failure is not a new local test result.
- Read both workflow definitions at the base: MVP checks triggers push/pull_request and operates on disposable local fixtures/build images; no deploy step observed. Phase A SBOM is scoped to a different branch and workflow path. Documentation push may trigger CI; no deployment or application source changes requested.

## Additional source coverage
21 formerly structural-only paths now have targeted source inspection. Total 87/413 (21.1%) targeted, 29 route entries mapped, 297 structural-only, 61 asset/lockfile inventory-only. 116/413 (28.1%) targeted or route-mapped. These counts deliberately do not call this full semantic review; existing evidence remains historical evidence.

| Path (relative to web/) | Observation | Related task |
|---|---|---|
| components/marketing/action.tsx | Retain lightweight semantic native button; verify focus/disabled parity with primary primitive. | FE-P03-001 |
| components/marketing/home.tsx | Static composition is coherent; offer type-appropriate demo without loading unnecessary client graph. | FE-P11-001,FE-P10-001 |
| components/marketing/plan-interest.tsx | Explicit interest action with auth/error fallback; verify plan relevance and safe return. | FE-P08-002 |
| components/marketing/pricing-catalogue.tsx | Free setup link and Basic/Pro comparison need authoritative mandatory-subscription reconciliation. | FE-P08-002 |
| components/marketing/sections/benefits.tsx | Service-centric copy excludes studio workflow; use neutral benefits or role-specific content. | FE-P10-001 |
| components/marketing/sections/booking-proof.tsx | Demo disclaimer is a strength; add studio request/offer example and remove checkout semantics. | FE-P06-002,FE-P10-001 |
| components/marketing/sections/customer-relationships.tsx | Clearly labelled sample CRM; salon haircut note must not define general product. | FE-P10-001 |
| components/marketing/sections/daily-workflow.tsx | Semantic agenda and sample label are useful; cash recording claim and barber-only heading require policy/copy review. | FE-P07-003,FE-P10-001 |
| components/marketing/sections/faq.tsx | Free Basic and optional deposits explicitly contradict target product; native details retained. | FE-P08-002,FE-P10-001 |
| components/marketing/sections/getting-started.tsx | Presentational section wrapper; preserve stable anchor and semantics. | Retain |
| components/marketing/sections/hero.tsx | Small server-presentational wrapper; retain composition and image geometry. | FE-P11-001 |
| components/marketing/sections/pricing-summary.tsx | Explicit free calendar/publication claim and separate SMS pricing require commercial-policy reconciliation. | FE-P08-002 |
| components/notifications/context.tsx | External-store snapshot has SSR idle default; review scope transition and subscriber lifecycle alongside runtime. | FE-P09-006 |
| components/notifications/mount.tsx | Lazy route-based load is sensible; swallowed import failure needs a recovery policy. | FE-P09-006 |
| components/notifications/toasts.css | 44px close control, reduced motion and bounded mobile stack are strengths; verify overlay/focus and landscape. | FE-P09-006 |
| components/notifications/toasts.tsx | 15-second timeout pauses on focus/hover; dismissal/link focus and persistent recovery need test. | FE-P09-006 |
| components/provider/use-command.ts | Pending command overrides incoming path/options after uncertain outcome; intent contract must be explicit. | FE-P02-004 |
| components/provider/use-leave-guard.ts | Capture click/unload/navigation traverse guards do not establish coverage of every router and browser history action. | FE-P04-003 |
| components/provider/use-scroll-position.ts | Path-only history fallback and unattainable restored offset need deterministic handling. | FE-P04-003 |
| components/subscription/use-public-plans.ts | Abort/dispose lifecycle present; keep closed/error/loading distinct. | FE-P08-002 |
| lib/subscription.ts | Versioned strict parser expects Basic-free plus Pro terms; no UI-only relaxation; align backend contract. | FE-P08-002 |

Also re-read previously credited notifications/runtime.tsx and marketing/session-actions.tsx. Runtime maintains scoped memory state, aborts reads, cleans up streams and queues 30-second refresh; preserve this. session-actions.tsx contains salon-only language, a noscript free-page CTA, and price-required setup copy. This adds concrete evidence to UX-205 and RTL-002, not duplicate findings. Source confirms pricing-summary.tsx and faq.tsx advertise free basic capabilities; FAQ explicitly allows deposits; pricing-catalogue.tsx offers free setup. The product roadmap requires subscription-only provider financial actions and no new customer checkout/deposit. Preserve historical reconciliation but require commercial copy and API catalogue to match approved policy, including disabled sales states and separate salon/studio entry. Do not promise actual paid terms before verification.

## New tasks and next dependency
Implementation-Cards.md now includes STATE-102 / FE-P02-004, MOB-002 / FE-P04-003 and OBS-003 / FE-P09-006. Each is a source-derived risk with explicit verification; no new runtime defect or security incident is asserted. Keep current 5/10 expert score provisional; no new browser or user-research evidence warrants rescoring. Start further source review with remaining marketing and offer modules, then provider client/report/history, private media, service worker, state and all unreviewed tests. For each file map exact transitions, contracts, accessibility/RTL, finding references and acceptance gates. Existing 297 structural-only files are not completed. Preserve source/route ledger and rerun full browser and accessibility matrix under authorized isolated conditions.

No application source, deployment, database, payments, vendor calls or real customer records modified. No local build/test rerun performed in this continuation: private repository checkout and browser automation were not established in this session. The prior fixture evidence is explicitly attributed to the existing audit checkpoint.
