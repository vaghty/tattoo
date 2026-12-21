# Implementation ledger
|Task|Commit|Implementation and regression evidence|
|---|---|---|
|P00-001|c2b6387|Pinned audit and export baseline. Clean install and cross-engine runs outstanding.|
|P01-001|370281d|provider/setup uses a local step change. profile-submit.spec checks six dirty transitions and three explicit submits.|
|P01-004|3088730|ui/button and ui/dialog constrain slot states and restore lost focus. provider-controls-redesign tests busy and dismissal.|
|P05-001|f1df904|public/discover associates rows and cursor with submitted query. premium.spec covers failure and retry. Deep pagination restoration incomplete.|
|P01-002|6c87022|lib/setup/draft checks schema, scope, revision and expiry. profile-draft unit and profile-submit browser coverage. Discard and cross-tab conflict UX still need review.|
|P01-003 and P03-002|2df7288|provider/studio reads back ambiguous publication and preserves the immutable request. studio-form covers committed, uncertain, conflicting and invalid outcomes. Pending request identity is in memory only.|
|P04-001|d1e14da|Provider shell, workspace menu, home and Studio share the existing request list. Today no longer opens setup. Three studio-form viewport checks pass. Legacy profile and services aliases still lead to Studio.|
|P10-001|9293bbe|Shared metadata, landing, FAQ, static walkthrough, discovery and booking labels. Updated marketing and refinement assertions. Full copy inventory and legacy plan comparisons pending.|
|P00-001|6eef7a7|playwright.matrix.config.ts and export viewport checks cover 29 shells at 11 sizes. Stateful journeys require additional inspection.|
|P01-002|67fe9f3|Setup, Studio and account discard return to the saved version. 41 focused tests.|
|P06-002|24049cf|Private reference required, invalid replacement retains prior image, removal and HTTP 413 recovery. Six browser scenarios.|
|P02-006|8edf8ab, 29af6fe, 2108a9b|Removed unreferenced public-calendar, subdomain-benefit and money/reauthenticate. Kept shared dialog styles.|
|P06-001, P02-001|5f2dbb8|Booking receipt-state guards pending outcomes, changed terms and unknown totals.|
|P02-003|5092bbf|Shared entry and history decoding rejects malformed receipt links before private reads.|
|P10-005|f608d37, f9c08c5|Narrow provider entry, copy and visual evidence.|
|P08-001|b743fa9|Provider enrollment distinguishes closed sales, empty plans and transport failure. Actor-bound draft and immutable unresolved submission tested in enrollment and session suites.|
|P09-003, P05-001|1eeb889|public-directory-cache, cached-directory and discover distinguish studio cards and reject obsolete snapshots. offline-views and public-discovery-photos-redesign test mixed results, expiry, no photo or booking actions and redaction.|
|P07-001|76c565b|Provider calendar, clients and home suppress unsupported service booking for studios and expose custom requests for salons. home and studio-form exercise both routes. Manual studio booking needs an API change.|
|P09-003, P07-001|af06b67|Inspected 320×568 old and new discover and calendar renders. See evidence/.|
|P05-004|13008a5|review-thread keys the in-memory composer by role, actor, workspace and review. public-business-reviews-redesign reproduces Escape data loss and verifies cancellation, retarget, discard and opener focus. ID reconciliation and cross-role interruption tests remain.|
|P09-001, P09-002|3969e43|playwright.lab.config.ts and export-lab.spec.ts exercise six mobile routes, five fresh contexts each and same-tab reloads. See lab.tsv for samples.|
|P02-005|f24148a on PR 5|Yarn dedupe removed the 7.8.5 lock entry on a separate branch. No change to the animation package. Merged at 1eaf0a1.|
|P09-002|3870bb3|Feature-specific readiness guards remove shell-only captures. 30 paired lab cases passed. Raw timings in lab.tsv.|
|P05-004, P02-004|65ac3bf, 7b29d74|use-command returns the response through an optional caller-owned reference. review-thread checks the accepted reply ID against the latest page. public-business-reviews-redesign covers a lost response, same-key retry, stale first read, refresh without a third POST, rejection, notification entry and isolation after customer and provider changes.|
|P05-004|7d5f0bb|Inspected the refresh action at 320px after scrolling. Literal HTML in the synthetic comment is intentional escaping coverage.|
|P02-005|1eaf0a1|PR 5 merged through GitHub. Merged lockfile hash 985c3ff8a03ced4ed012848957b2d13c2a19d4f7 matches the combined validation. Hosted checks unavailable after two failures with no steps.|

## V3

- ee88480 and 4f82be4 add a consent-gated local schema without collection and stricter offline directory projection checks.
- 68a77f2 checks draft envelopes, future dates and quota isolation. 4117bfb and 01f2dc0 protect interrupted Studio and review edits.
- 2b0abd3, c2fc11d and b679fe5 hold revisions, compare Persian profile edits, resolve service IDs after reorder, block removed services and require account-name review. See evidence/conflict-before-320.png and conflict-after-320.png.
- 985e7aa records the largest shift window separately. 2eca61b includes visible Persian dates in picker names.

## 20 December 2026 · Payment history and provider access

110d462 follows the cache correction in 5110532. FE-P07-003 and FE-P08-002 are in progress. Register totals are 1 verified, 2 implemented, 2 verifying, 25 in progress and 17 unstarted. Earlier checkpoints below are historical.

Customer wallet holds and settlement notices now show payment history without funding. Prior payments remain readable. Customer start links and simulation controls cannot launch payment. The calendar no longer requests online settlement. Provider SMS and subscription checkout remain separate. A paid Pro receipt requires a matching paid order, payment ID, amount and current server entitlement to claim active access. Retry reads subscription state without purchasing again. Today links to the appointment and the customer discovery tab reads «کشف».

Next verify historical cohorts, pending refunds, optional payment_id and effective_until behavior against staging. Exercise concurrent renewal, account expiry and reconnect. Do not infer activation from URL flags. Complete private consultation media checks under FE-P06-003. Release approval remains open.

## 20 December 2026 · Studio reference privacy

b837cee advances FE-P06-003 to IN_PROGRESS. Register totals are 1 verified, 2 implemented, 2 verifying, 26 in progress and 16 unstarted. Earlier entries below are historical.

The studio form identifies the recipient and describes public visibility. The preview follows the selected file and is revoked on replacement, suspension or removal. Changing customer clears the draft. Private request images use same-origin no-store reads without a referrer, temporary object URLs and a read-only retry. A mismatched request ID cannot render its note or media. The privacy page makes no retention deadline promise.

Remaining work includes isolated server tests for authorization across businesses and expired media, response cache headers, retention policy and supported image types. The browser test for a second customer uses a contract fixture only. Video and audio delivery did not change. Continue FE-P09-004 offline entitlement and session restoration, plus the outstanding payment staging checks.

## 20 December 2026 · Continuation

- 07b2707 · FE-P09-003/004. Expire mixed public snapshots, gate restored workspace reads and reject superseded results.
- f58e8db · FE-P03-001/003. Consolidate tokens, theme the enrollment controls and compact the empty Today inbox.
- 37dfa21 · FE-P04-002. Coordinate keyboard, zoom, rotation and mobile navigation across roles.
- c29ed87 · FE-P02-002 and FE-P09-005/006. Reconcile bursts, bound chunk retries, isolate inbox read invalidation and expand the export matrix.
- 7faab47 · FE-P05-002. Share portfolio viewer, gate consultation and reject unpublished or unsupported public profiles.
- b2bac29 · FE-P05-003. Reuse paginated requests, prioritize offers within the current page and group appointments in the customer hub.

## Booking recovery and provider operations

- e416518 · FE-P02-001 and FE-P06-001/002. Validate command identity and keep uncertain writes locked through interrupted retries.
- 28d130f · FE-P05-003. Deadline-driven offer state, read-only recheck and previous request pages.
- 7c095e4 · FE-P07-002. Minute selection from the agenda using the existing editor.
- 4a03288 · FE-P07-004. Validate every batch index and total, page through all issues and preserve incomplete batch identity.
- ccf072f · FE-P07-005. Review validity and audience, verify segment version and count, reject repeated cursors and require an explicit publish action. Simplify discovery rendering within unchanged budgets.

## 21 December 2026 · Continuing from ea76f86

- b5e42e7 · FE-P04-003, FE-P05-001, FE-P09-001, FE-P11-001. Restore discovery results and scroll after Back, simplify cards and defer theme observation.
- a829720 · FE-P07-004, FE-P10-002, FE-P10-004. Minimize contact data, isolate mixed-direction text and require explicit SMS opt-out.
- 0a90cb0 · FE-P06-003, FE-P07-002, FE-P11-002. Separate appointment outcomes, guard reference reads, test move conflicts and recover the original consultation decision.
- f5212b4 · FE-P07-005, FE-P09-004. Validate audience pagination and ownership, and shorten preview lifetime using observed entitlement.
- b047a64 · FE-P12-001. Add one release configuration and verify the actual network return after offline recovery.
- 06e1e21 · FE-P02-003, FE-P02-004, FE-P07-005. Block new commands while an outcome is unresolved, isolate the payload and separate group recovery from offer publication.
- b39239a · FE-P08-003. Count account edits, username requests, uploads and publishing separately.

### FE-P02-004 · Offer management recovery · 21 December 2026

In progress. Save the original key, action, offer ID, version and timestamp before dispatch for pause, resume, publish, duplicate and archive. Only the same tab and matching command scope can restore for 30 minutes. No automatic replay. Storage failures retain the in-memory path. Expired records require checking the server state before repeating an action. This does not cover offer creation, audience selection or other commands.

Targeted Node tests cover reload, scope, invalid records, storage failure and cleanup. Next verify actual reload and lost responses in browser fixtures, then check session changes, server key retention and stale versions before expanding recovery to other commands. Keep private payloads out of browser storage.

### 21 December 2026 · Verification follow-up

- 37f358d · FE-P01-002/003/004, P02-001/004, P03-002, P04-001/003, P05-001, P06-003, P07-004/005, P09-001/004. Shared studio chrome, scoped pending publication, receipt ownership, request recovery, private image validation, contact import, segment review, scroll restoration and offline subscription proof. Expanded Chromium release coverage to 59 spec files.
- b924156 · FE-P00-001, P01-002, P09-002, P12-001. Added the local export runner and login privacy assertions. See [acceptance evidence](ACCEPTANCE.md) for precise scope, reproducibility and remaining checks.
