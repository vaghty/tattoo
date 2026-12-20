# Resume Vaghty frontend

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
