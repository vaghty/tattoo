# Resume Vaghty frontend

## 21 December 2026 · Recovery, Studio and export checks

The [register](TASKS.md) now records **7 VERIFIED, 9 VERIFYING and 31 IN_PROGRESS**. No release approval. The [acceptance record](ACCEPTANCE.md) maps each remaining item to the next check. Earlier totals below are historical.

The provider editor now shares workspace navigation, preserves pending publication across a same-revision reload and handles mixed scripts and enlarged text. Booking rejects mismatched receipt IDs and retains an uncertain request through account revalidation. Provider offline previews require evidence of active access. Segment publication goes through audience review. Contact import restores focus to search after completion. Recovery remains incomplete for other commands.

The clean install, production export, TypeScript, 136 unit tests and all 29 route budgets passed. Chromium passed 538 export cases. The single development replay case passed separately. The selected Firefox and WebKit suites each passed 46 cases. These use synthetic data. Run the isolated service checks, real-device and assisted interaction sessions, consent review and hosted rollback before release.

## Earlier checkpoints

## 21 December 2026 · All 47 tasks have implementation work

The current register has 1 VERIFIED, 2 IMPLEMENTED, 7 VERIFYING and 37 IN_PROGRESS. No task remains NOT_STARTED. Only FE-P01-001 has passed its full verification gate. Earlier checkpoints are historical.

The latest work covers paginated discovery, ambiguous saves and calendar conflicts, offer publication, observed subscription expiry, contact privacy, SMS opt-out and distinct booking outcomes. See [LEDGER.md](LEDGER.md) for commits and [VERIFICATION.md](VERIFICATION.md) for scope. TypeScript, 132 unit tests, 29 static routes and 471 Chromium release tests passed. One development-only test was skipped. Release approval remains open.

### Remaining sequence

1. Complete command recovery across reloads. Exercise expiry without a prior subscription response, contact batch acceptance and private attachment read permissions with isolated service fixtures. Require atomic audience checks at publication. Keep the studio request path while manual appointments require a service ID.
2. Finish the editor conflict matrix, navigation interruptions, mixed-direction fields, dark theme contrast and Studio landmarks. Check five role tasks and receipt comprehension with Persian speakers.
3. Reproduce the export with a clean immutable install. Run Firefox and WebKit, physical touch, keyboard and screen-reader checks. Exercise hosted rollback and inspect first-request token handling before release. Keep analytics off pending consent and privacy review.

## 20 December 2026 · Booking recovery and provider workflows

Current totals are 1 VERIFIED, 2 IMPLEMENTED, 3 VERIFYING, 37 IN_PROGRESS and 4 NOT_STARTED. Previous checkpoints below are historical.

A retry now preserves the original booking command after an incomplete result or throttling. Customers see a read-only refresh when an offer deadline passes. Providers can select a free or closed interval from the agenda, review partial imports by batch and recheck saved audience groups before publication.

### Remaining sequence

1. Test concurrent commands against the API, attachment boundaries, subscription expiry and browser Back restoration. Test identity and capability changes during audience reads and publication. A client-side preflight cannot prevent a concurrent segment update after its response.
2. Check calendar move conflicts, touch targets on devices, contact permissions and partial imports against the deployed API contract in an isolated environment.
3. Continue FE-P10-002 and FE-P10-004 for Persian input direction, external links, consent and privacy. Then FE-P11-001 and FE-P11-002 for discovery hierarchy and distinct submitted, pending and confirmed feedback.
4. Reduce shared and discovery script cost before extending the route. Re-run the full release checks, real device and assistive technology coverage, Firefox and WebKit. Do not equate asset budgets with measured load times.

## 20 December 2026 · Restored sessions, mobile layout and customer journeys

Current register across 47 tasks has 1 VERIFIED, 2 IMPLEMENTED, 3 VERIFYING, 34 IN_PROGRESS and 7 NOT_STARTED. These statuses track evidence, not percent completion. Earlier checkpoints are historical.

The provider workspace waits for a new read on restoration. The quiet inbox leaves the next appointment visible. Notification reads refresh the inbox without flushing unrelated workspace data. Studio profiles use the shared portfolio viewer. Customers can now review offers and appointments from /wallet/ without initiating payment.

### Next work in order

1. Reproduce command contention and unknown booking outcomes with isolated API fixtures. Verify private studio references and entitlement expiry across actors. Do not invent a service ID for manual tattoo bookings.
2. Verify return position from deep links, request pagination and expired offers. Test tenant routing with real origins.
3. Build the accessible calendar list, partial contact import review and separate audience review before offer publication.
4. Review Persian mixed-direction inputs, external links, consent, discovery hierarchy and distinct feedback for submitted, pending and confirmed outcomes.
5. Run the full release matrix against a matching API, Firefox, WebKit and physical mobile devices. Record assistive technology results, scroll restoration and lab performance separately from asset sizes.

## 20 December 2026 · Studio reference privacy

b837cee advances FE-P06-003 to IN_PROGRESS. Register totals are 1 verified, 2 implemented, 2 verifying, 26 in progress and 16 unstarted. Earlier entries below are historical.

The studio form identifies the recipient and describes public visibility. The preview follows the selected file and is revoked on replacement, suspension or removal. Changing customer clears the draft. Private request images use same-origin no-store reads without a referrer, temporary object URLs and a read-only retry. A mismatched request ID cannot render its note or media. The privacy page makes no retention deadline promise.

Remaining work includes isolated server tests for authorization across businesses and expired media, response cache headers, retention policy and supported image types. The browser test for a second customer uses a contract fixture only. Video and audio delivery did not change. Continue FE-P09-004 offline entitlement and session restoration, plus the outstanding payment staging checks.

TypeScript passed. 124 unit tests passed. Webpack static export and verification passed on 29 routes with unchanged budgets (1,791,152 JS and 73,833 CSS aggregate gzip bytes). Chromium 158 passed all 58 selected export cases across custom-booking, custom-request-media, customer-booking, read-identity and mobile-cross-role-journey. The old cross-role scenario timed out on outdated UI assumptions. Updated the salon opt-in, heading, date selector and payment-free proposal flow, retained concurrent 200/409 conflict recovery and added another customer's denied attachment read in the fixture. No live API, real payment or production deployment.

## 20 December 2026 · Payment history and provider access

110d462 follows the cache correction in 5110532. FE-P07-003 and FE-P08-002 are in progress. Register totals are 1 verified, 2 implemented, 2 verifying, 25 in progress and 17 unstarted. Earlier checkpoints below are historical.

Customer wallet holds and settlement notices now show payment history without funding. Prior payments remain readable. Customer start links and simulation controls cannot launch payment. The calendar no longer requests online settlement. Provider SMS and subscription checkout remain separate. A paid Pro receipt requires a matching paid order, payment ID, amount and current server entitlement to claim active access. Retry reads subscription state without purchasing again. Today links to the appointment and the customer discovery tab reads «کشف».

Next verify historical cohorts, pending refunds, optional payment_id and effective_until behavior against staging. Exercise concurrent renewal, account expiry and reconnect. Do not infer activation from URL flags. Complete private consultation media checks under FE-P06-003. Release approval remains open.

Node 24.24.0, TypeScript 5.9.3, pre-existing local dependencies. Typecheck and 124 unit tests passed. Next webpack static build, prepare-export and verify-export passed for all 29 routes with unchanged limits (JS gzip 1,790,164 bytes, CSS gzip 73,833). An initial symlink-based build exceeded pricing by 95 bytes. Rebuilt with dependencies local to web. Chromium 158 export fixtures passed 163 cases with one existing development-only skip across booking-funds-recovery, money, read-identity, provider-today-agenda-redesign, public-experience-redesign, public-customer-menu-redesign, customer-booking, payment-polling, provider-receipt, subscription-status, provider-today-redesign, tenant-sites, pro-commerce, calendar and refinement. Initial tenant link expectation corrected before the final run. No real payment, real API, full cross-engine suite or production deployment.

## V3 checkpoint · 20 December 2026

Feature and dev verified at 2eca61b322add13625eb8bea18184112a3236f42 after 11 commits from a9c1a8b43783cc44d0edbf7b902d709f5ac3e1e3. GitHub compare showed 9 added and 22 modified files, zero removed. No production changes. Main remained at 7792485d6b03faa7b358fd83ae707c341a421378. No new PR. The branch list reported dev unprotected. Integration used a non-forced expected-SHA fast-forward.

The 47-task register has 1 verified, 2 implemented, 2 verifying, 23 in progress and 19 unstarted at this checkpoint. The earlier 6/10 estimate remains provisional. Release approval is open. See VERIFICATION.md for this revision and LEDGER.md for changes. The earlier assessment below describes the preceding integration. In particular its test totals and performance figures are historical.

The executor restarted during subsequent financial retirement and read-cache work. Those edits were outside this checkpoint. The full Chromium repeat was interrupted. The latest complete visual matrix covered 319 shell sizes. Physical devices, assisted reading, complete cross-engine coverage, private session restoration, production metrics and the remaining semantic review are open.

Next restore the read cache regression in web/tests/read-cache.test.mjs. A direct put during a pending load must supersede that key without disturbing unrelated requests. Then retire historical wallet funding, settlement-request and customer gateway launch while retaining historical reads and subscription checkout. Use export-only verification. Re-fetch the remote refs and read the full register before editing. Previous handoff follows.

# Resume Vaghty frontend
Repository vaghty/tattoo. Original dev d539baf3fe6675f0e0568e09d90389f745e13f20. Roadmap b5624b6f80a4b3ce44de4964818e9b3a7056cc0f. Verified remote feature/frontend-excellence and dev at 1eaf0a1b322cc6d39947b3ba12cfafbd64c15827 before this report-only checkpoint. PR 5 merged. No local Git checkout. Combined source validated under /tmp/vaghty-check/web. No outstanding product changes. Scratch workspaces and inspection files are disposable. Fetch current heads, confirm ancestry and preserve concurrent work before any writes.
Read FINAL-REPORT, TASKS, LEDGER, VERIFICATION, DECISIONS and REGRESSIONS for results and open work. P00-001 hosted checks still blocked. Run 50547435327 failed twice, zero visible job steps and missing logs. Check runner availability and Actions annotations before any further rerun. P07-001 manual studio booking awaits a service-free API. No production changes, live SMS or payments. Use export-only interception.
Resume P01-002 on profile revision conflict handling. In profile-submit.spec.ts reproduce an owner editing against a replaced workspace revision, then exercise blocked sessionStorage and explicit discard. Verify that pending edits remain isolated, unsaved and recoverable. Continue interrupted navigation P04-003, then complete P05-004 acceptance under interrupted navigation. Preserve previously verified command identity and the role-specific editor boundary.
