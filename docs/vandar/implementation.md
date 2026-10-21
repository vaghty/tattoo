# Dependency-ordered Vandar implementation plan

> A minimal v1 implementation now exists. See [the delivery/runbook](local-and-release.md)
> and [verification evidence](verification.md). The full cards below retain
> broader acceptance requirements; they are not all marked complete by this release.


Baseline: 2026-10-21, `4c57455`. All cards below are **planned**, not implemented by this document. Existing functionality is reused. A card is complete only with its named evidence; external gates may remain pending while independent engineering proceeds.

Use [the design](README.md) for policy and [the test matrix](testing.md) for adversarial acceptance. Follow existing V1 execution/evidence conventions. Extend relevant V1 cards rather than keeping two conflicting sources of completion. Never edit applied migrations or start an app server automatically.

## Delivery sequence

```mermaid
flowchart TD
  A[VD-01 Preflight and entitlements] --> B[VD-02 Contract adapters]
  B --> C[VD-03 Deterministic simulator]
  C --> D[VD-04 Wallet ownership and provenance]
  B --> E[VD-05 Durable collection attempts]
  D --> F[VD-06 Split checkout and receipts]
  E --> F
  B --> G[VD-07 KYC and bank versions]
  D --> H[VD-08 Refunds and payout children]
  G --> H
  C --> I[VD-09 Scheduling and merchant rate limits]
  E --> J[VD-10 External reconciliation]
  H --> J
  I --> J
  F --> K[VD-11 Finance UX and support]
  H --> K
  J --> L[VD-12 Security and recovery]
  K --> L
  L --> M[VD-13 Device and vendor acceptance]
  M --> N[VD-14 Capacity and canary release]
  D --> O[VD-15 Explicit persona linking]
  J --> P[VD-16 Optional service extensions]
```

Implement each vertical slice with its DB/API/worker/UI/recovery checks together. Do not defer unknown-outcome handling until after the happy path ships. Group sizes below are planning estimates of complexity, not delivery-date promises; split large cards into reviewable subcards before coding.

## VD-01 — Configuration and capability preflight [M]

**Dependencies:** none. **Files:** `.env.example`, `api/auth_config.go`, `scripts/dev.py`, a proposed `scripts/finance-preflight.py`, a proposed dedicated finance dev command/profile, deployment documentation. **Related:** V1-07/10/23.

1. Inventory credentials by presence/type without printing them. Validate finance/auth keys independently, origin URL, selected mode, enabled feature dependencies and refund-unit configuration.
2. Report whether values came from process environment or a designated protected file. Do not silently source an arbitrary shell file or overwrite inherited production values.
3. Detect fixture `APP_ENV=test`/mock settings and reject a real-finance profile using them. Keep the existing `make backend dev` behavior intact.
4. Add operator-invoked `finance-dev` configuration that uses a separate database, Redis namespace, stable development keys, approved HTTPS origin, separate merchant credentials where available, and production-equivalent Go/static frontend serving. Proposed command names must not be documented as already working.
5. Define a capability manifest per merchant/environment: service enabled, endpoint version, units, limits, fee payer, callback domains, test availability, checked date and evidence reference. Feature flags and merchant entitlements are separate.
6. Make preflight local/read-only by default. Optional remote probes use only documented read-only methods, safe output and bounded quotas. Do not refresh tokens or submit a billable KYC request as a generic credential test.
7. Resolve the empty finance key correctly: recover an existing key if data exists; provision/back up a new key only for a new finance DB. Add readiness for recovery availability without disclosing secrets.

**Acceptance:** no secret output; missing key yields actionable failure; simulator profile cannot reach Vandar; real profile rejects test auth/mode; no stale env pair overwrites rotated DB credentials. Merchant activation remains an external checklist.

## VD-02 — Endpoint contracts, units and errors [L]

**Dependencies:** VD-01 local configuration portion. **Files:** `api/internal/money/gateway.go`, `gateway_test.go`, new focused adapter files/fixtures as needed; retain the existing package boundary.

1. Separate IPG, inquiry/KYC, settlement and refund response contracts. Keep a small typed error record: operation, HTTP status, safe vendor code, outcome certainty, retry-after and correlation ID. Do not expose raw upstream body to the app.
2. Enumerate vendor business-tier IPG limits and validation/permission errors. Distinguish pre-acceptance rejection from unknown submission result.
3. Implement strict checked conversions for each API/field. Validate amount divisibility in payout/refund adapters too, even if callers already validate. Treat decimal integral strings intentionally; reject fractional Rial and overflow.
4. Persist/validate fee payer, gross/net amount, Vandar fee, Shaparak fee and separate fee transaction correlation. Prevent counting a fee both at verification and statement import.
5. Cover null/absent fields, numeric/string reference formats, malformed JSON, oversized bodies, unexpected redirects, non-JSON failures, unknown status codes and context cancellation.
6. Add explicit KYC mismatch handling for 200 and 400 variants, business permission/fee-wallet exhaustion and provider 502. Do not retry a definitive mismatch as an outage.
7. Confirm refund unit and stable correlation against the enabled merchant; retain a disabled gate until answered. Do not promote an `.env` value to evidence.

**Acceptance:** synthetic contract fixtures assert actual request method/path/headers/body and resulting domain outcome; no new feature enabled by generic 2xx; no float money; no infinite mismatch retries. Compare critical fixtures with redacted merchant evidence in VD-13.

## VD-03 — Deterministic finance simulator and harness [L]

**Dependencies:** VD-02. **Files:** new test-only simulator package/command, existing gateway transport injection, `compose.test.yaml`, `web/e2e`, fixtures and documentation.

1. Model remote state independently from app DB: token issuance, invoice/reference, one-shot verification, captured funds, fee records, refunds, payouts/children, KYC checks and token rotation.
2. Provide controllable time and fault points: before acceptance, after remote acceptance before response, before/after app commit, stale inquiry, reordered/duplicate callback, lost callback, 429, 5xx and corrupt response.
3. Maintain a remote-call log of synthetic IDs and payload hashes so tests can assert external effects, not just local state.
4. Add service capabilities for optional direct debit/cash-in/Ravand fixtures without claiming live entitlement. Keep unsupported scenarios explicitly skipped with a reason.
5. Enforce separate mode, isolated DB naming, synthetic credentials, loopback-only binding for the harness and outbound-deny transport. Production startup must reject simulator endpoints/keys/signatures.
6. Include a device-visible simulator checkout for an operator-started environment, with deterministic success/fail/pending buttons. It must be clearly labelled simulated.

**Acceptance:** production domain code and serializers are exercised; no live upstream requests; a test fails if the app performs a second unsafe payout/refund submission; simulated remote state survives app-process restart. Export-only UI fixtures remain distinguished from full API integration.

## VD-04 — Wallet ownership and provenance for every personal identity [L]

**Dependencies:** VD-03; founder-facing interpretation in README §4. **Files:** additive migration, `store.go`, `payments.go`, `outgoing.go`, HTTP/OpenAPI/generated contracts, money UI and DB tests.

1. Generalize lot ownership from customer-only to explicit realm/principal metadata while preserving old rows and foreign-key integrity. Add spending-versus-earned eligibility and auditable earning allocations.
2. Add explicit provider top-up intent/route; do not reinterpret existing provider SMS-purchase payloads. Keep SMS credits separately accounted.
3. Credit provider top-ups to spending funds with original source lots. Provider IBAN withdrawals consume only earned eligible funds. Provider unused top-ups use source refunds.
4. Define how provider spending funds purchase permitted products; make any earned-fund spending opt-in with provenance. Do not authorize bookings with a provider session.
5. Enforce owner/bucket constraints in transactional commands and DB invariants; add uniqueness for ownership metadata and immutable posting identity. Existing posting ID with differing content is a conflict.
6. Expose available, held, refundable, earned-withdrawable and outgoing-reserved balances. Preserve string money types and old-client compatibility during rollout.
7. Backfill in bounded batches; compare journal and source totals before/after. Do not guess provenance for historical balances that cannot be reconstructed—record an exception and keep the affected capability disabled.

**Acceptance:** customers/providers each top up and see only their money; provider top-up cannot be cashed out as earnings; multiple concurrent spend/refund/withdraw requests cannot overspend; old customer lots still refund to the original payment; no unexplained migration balance change.

## VD-05 — Durable collection attempts and verification recovery [L]

**Dependencies:** VD-02/03. **Files:** `payments.go`, `worker.go`, gateway adapter, additive attempt table/indexes, payment callback, tests.

1. Persist a logical purchase and separate attempt/invoice before token-request I/O. Track issuance certainty, stored token, merchant/terminal identity and expiry timestamps.
2. Make retry behavior explicit for lost issuance responses. Use supported invoice inquiry, retain attempt identity and never assume an undocumented remote idempotency guarantee.
3. Recover verify success/local crash through authenticated transaction inquiry code 2. Reject wrong amount/invoice/reference and move a persistent mismatch to attention instead of busy-looping forever.
4. Preserve old attempts until all potentially paid outcomes are resolved. Prevent an old callback from replacing a newer attempt's token or destination.
5. Record captured principal/fees and local allocation atomically; emit a committed outbox event once.
6. Classify creation rejection, bank failure, expiry, unknown outcome and review as distinct user/support states. Callback makes bounded work eligible; no direct success posting from query parameters.
7. Add last-state-change and next-attempt fields so repeated inquiry cannot hide stale work.

**Acceptance:** crash tests at every boundary; two real successful attempts credit exactly their own principals once; booking receives no excess; callback spoofing cannot mint funds; expired holds never reappear; unknowns remain recoverable after a rollout and flag disable.

## VD-06 — Split payment, remaining balance and lifecycle [L]

**Dependencies:** VD-04/05. **Files:** `payments.go`, booking/shop lifecycle, money triggers through additive migrations, booking/payment UI, DB/E2E tests. **Related:** V1-03/13/16/17.

1. Expose server-computed authorized due, explicit wallet contribution, gateway remainder and optional extra top-up as separate values.
2. Cover full wallet, full gateway, partial wallet, zero deposit, insufficient wallet, stale quote, extra top-up and subminimum gateway remainder with an explicit customer choice.
3. Preserve shared lock order for reservation, completion, cancellation, expiry, offline receipt and remaining-balance capture. Write down permitted state transitions and test every competing pair.
4. Make failed gateway/expired hold release happen once with original source restoration. Late money becomes wallet credit even if the booking cannot proceed.
5. Require explicit customer approval for a provider-requested remaining balance; reject old requests after the due has changed. Never auto-debit at service completion.
6. Specify no-show and post-completion correction/dispute policy before adding a money-moving terminal state. Provide a review path for unresolved held funds with an owner and maximum review period approved by product.
7. Show bank success independently of appointment success; display restored wallet funds versus completed bank refund correctly.

**Acceptance:** all C/W/B scenarios in the test matrix; no double occupancy, lost allocations or cash-minted earnings; return/refund behavior remains fee-free; unauthenticated/cross-tenant/cross-realm requests do not leak data.

## VD-07 — KYC, Shahkar and immutable bank versions [L]

**Dependencies:** VD-02/03. **Files:** `outgoing.go`, identity/session service, money adapter, additive KYC/check/destination schema, provider wallet UI, OpenAPI/contracts.

1. Introduce calendar-aware birth-date validation and agreed eligibility boundaries; preserve leading zeros and normalize Persian inputs. Replace hardcoded UI birth-date bounds with shared policy.
2. Persist per-check state and evidence for legal identity, authenticated-phone Shahkar and IBAN ownership. Keep minimum data necessary; encrypt detailed evidence and use key versions.
3. Add a KYC retry budget/next-attempt time, cost accounting and review deadline. Reuse successful checks only for the same immutable input version and allowed freshness.
4. Gate verified status on all required checks; reject explicit mismatch; pause on unavailable entitlement/fee-wallet state; ignore stale responses after edits.
5. Implement inline fresh-auth step-up bound to action/session, with rate limits and one-use completion. Refreshing a session does not refresh OTP age.
6. Version destination changes; re-evaluate new payouts and never alter an already-submitted snapshot. Define unsent payout behavior under bank/phone changes.
7. Model unsupported foreign/legal/joint cases without forcing them through Iranian individual validation.

**Acceptance:** mismatching name/code/birthday/phone/IBAN each blocks withdrawal; exact threshold boundary tested; invalid Jalali date never triggers a billable check; stale KYC cannot overwrite current; retrying IBAN outage does not rebill legal identity indefinitely; PII stays out of logs/cache.

## VD-08 — Refund and payout lifecycle, including child transfers [L]

**Dependencies:** VD-04/07; VD-02 merchant contracts before live enablement. **Files:** `outgoing.go`, `submission_control.go`, adapters, child/result tables, UI/status contracts and concurrency tests.

1. Preserve reserve → authorization cutoff → submitting → inquiry semantics and existing freeze guarantees.
2. Store external child ID, parent track/payment number, amount, fee, destination fingerprint, state and observations. Deduplicate child responses and validate complete principal conservation.
3. Give source refunds a parent user request and source-specific child operations. Preserve amount caps, proportional restoration and partial outcomes across multiple lots.
4. Add local unsent cancellation and contract-backed remote cancellation, with a cancellation-pending state. Resolve races through inquiry before release.
5. Separate provider entitlement from merchant liquidity. Queue locally with clear user status; do not mark insufficient merchant cash as successful payout or erase the provider's earnings.
6. Ingest later authoritative corrections with compensating records. Preserve old terminal evidence; do not re-run the original posting IDs to hide corrections.
7. Replace per-refund whole-history scans with the reconciliation index in VD-10; until it exists, retain unknowns and visible operational limits.

**Acceptance:** partial DONE/RETURNED/PENDING combinations conserve principal, single-child failure cannot release the full payout, malformed/duplicate/wrong-beneficiary data cannot settle, freeze/resume and process-death tests continue to pass, unknown submission never causes another transfer.

## VD-09 — Bounded scheduling, quota and backpressure [L]

**Dependencies:** VD-03/05; can be developed alongside VD-07/08. **Files:** worker scheduling/budget, credential renewal, DB indexes, HTTP limits, operational metrics. **Related:** V1-05/08/36.

1. Add persistent retry timing, capped backoff/jitter and typed terminal/review policy. Prevent a malformed item or low-fee-wallet KYC queue from monopolizing work.
2. Implement shared merchant/method rate budgets across replicas, including API-initiated work, operators and optional services. Honor Retry-After and reserve verification capacity.
3. Increase selection in bounded batches only after measuring current processing latency; retain no-overlap operation locks, fair work kinds and shutdown drain semantics.
4. Explicitly budget DB connections per replica. Keep enough capacity for credential rotation and transaction progress while session locks are held. Test smallest supported pool and multiple replicas.
5. Add queue age, state age, attempt count, quota wait, vendor latency/error class, pool wait, lock wait and budget saturation metrics. Avoid owner/transaction IDs as unbounded metric labels.
6. Trigger early admission throttling when the verification deadline is at risk; let already-funded operations recover. Return truthful busy/queued states to the UI.
7. Renew/alert on credentials during low traffic; preserve single-flight DB rotation and safe handling of uncertain refresh outcomes.

**Acceptance:** one merchant never exceeds the configured aggregate test quota; flood of callbacks cannot flood Vandar; pending outgoing and verification make progress during KYC outages; bounded goroutines/pool wait/memory at load; flags/freeze do not strand accepted work.

## VD-10 — External statements, reconciliation and treasury [L]

**Dependencies:** VD-05/08/09. **Files:** new statement adapters/importer in money package, additive external-event/cursor/exception tables, `operator.go`, restricted operator APIs if approved.

1. Import business balance, transaction statements and settlement children with endpoint-specific currency/date conversion and bounded pagination. Use durable cursor plus overlap to discover corrections.
2. Index external references and invoices so old refunds/payments resolve without rescanning every page. Prove missing pages/retention/unknown fields produce an exception, never assumed nonexistence.
3. Reconcile principal, fee, source-lot allocations, provider/outgoing balances and custody. Separate restricted/unsettled Vandar funds from available payout liquidity.
4. Detect orphan external credits, duplicate IDs, dashboard-initiated payouts, fee discrepancies, stale KYC and unknown request attempts. Establish an immutable suspense/review workflow.
5. Extend `money report` with cursor freshness, external drift, lot discrepancies and actionable masked exception references; never raw PII.
6. Add a scheduled daily reconciliation close and frequent incremental recovery. The report must identify which time/currency/account boundary it covers.
7. Make corrective action an audited domain command with explicit evidence, authorization and an idempotent compensating journal, not SQL balance repair.

**Acceptance:** replayed/reordered statement pages produce the same ledger; an external transaction outside the old 10,000-row scan window is found; manual vendor actions are detected; fee duplication is caught; internal balance equality does not falsely pass an external cash shortage.

## VD-11 — Money UX, receipts and support [M/L]

**Dependencies:** VD-06/07/08; exception UI depends VD-10. **Files:** existing `web/components/money`, booking receipt UI, shared API contracts and notification outbox.

1. Deliver balance buckets, provider top-up, source refunds, KYC progress and exact partial-payout breakdown without losing the current RTL/mobile layout.
2. Add cursor histories and private transaction detail/receipt views with masked destination, principal/fees, timestamps, purpose and safe support reference.
3. Deduplicate wallet/bookings reads; pause hidden/offline polling, use bounded backoff and cancel stale actor/resource reads. Reset private state on realm/account change.
4. Preserve an unknown command's exact idempotency key/body until reconciliation; a changed form must not silently reuse or replace it. Provide clear retry/recovery text.
5. Complete inline step-up UX; notify on KYC result, bank change, payment application, refund and payout outcome through existing authorized channels.
6. Provide accessible loading/error/empty/pending/review states, keyboard focus, screen-reader status and mobile overflow checks. Use exact amount formatting, not unsafe floating-point display arithmetic.
7. Add a restricted operator exception workflow with role separation for read/reconcile/correction and auditable user-facing support references.

**Acceptance:** payment succeeded but booking expired is unmistakable; provider sees deposited funds separate from earned withdrawals; partial refund/payout is inspectable; no old actor's gateway CTA survives switching; PWA stores no private data. Related V1-13/15/22/25/26 gates remain explicit.

## VD-12 — Security, restore and operational recovery [L]

**Dependencies:** VD-10/11. **Files:** security route matrix, operator authorization, runtime/release/backup scripts, finance tests/runbooks.

1. Review every trust boundary: public callback, customer/provider sessions, tenant subdomain, operator, worker, merchant APIs and optional webhooks.
2. Verify ownership and CSRF on mutations, fresh auth for sensitive actions, allowlisted redirects/origins, private caching rules, rate limits and log redaction.
3. Implement webhook inbox/authentication only for activated services with verified signature fixtures. Reject public sandbox signature in production; account for replay/clock skew/canonicalization.
4. Rehearse crash recovery, credential reset, outgoing freeze/resume, low liquidity, vendor outage and lost webhook. Preserve immutable original references.
5. Restore DB and the correct independent encryption keys into an isolated environment with outbound submission disabled. Reconcile uncertain external operations before allowing a restored snapshot to submit anything.
6. Backward-compatible deployment plan: expand schema, deploy readers/writers, backfill, validate, switch capabilities, retire compatibility only after all old workers are fenced. Do not run a pre-freeze-aware binary against active submission control.
7. Assign on-call, finance exception owner, retention/access policy and incident thresholds. Audit privileged actions under actual trusted identity, not just caller-provided labels.

**Acceptance:** adversarial owner/realm tests, no PII/secret leakage, successful isolated restore with keys, uncertainty survives backup rollback, old incompatible workers cannot submit, operational drills have recorded outcomes.

## VD-13 — Local-device and merchant certification [External + M]

**Dependencies:** VD-12 and relevant merchant entitlements. **Owned evidence:** `docs/vandar/evidence/` when executed; never put credentials or raw identity in evidence. **Related:** V1-23/33.

Execute the [local/testing runbook](testing.md): simulator → merchant sandbox where available → controlled real device → production canary. Record each service separately as unavailable, simulated, sandbox-passed or controlled-live-passed.

Verify real bank collection, duplicate return/reload, browser closure, expired booking, exact principal/fee reconciliation, original-source partial refund, genuine consenting provider identity/phone/IBAN, withdrawal and actual bank receipt, credential rotation, approved callback/referrer and production static serving. Test bank returns/partial transfers with vendor-supported fixtures when real production scenarios cannot be safely induced; record the coverage limit.

**Acceptance:** money is traced end-to-end between bank, merchant statement and local journal. No live-success claim from synthetic fixtures. A general token or website 200 response is not certification.

## VD-14 — Capacity, staged rollout and production acceptance [L]

**Dependencies:** VD-09/12/13. **Related:** V1-36/38/39.

1. Agree expected peak reads, local wallet writes, gateway creations, callbacks, KYC checks and withdrawals; define hardware/replicas/database/tenant sizes and merchant quota.
2. Run no-live-money load tests for ordinary and hot-wallet/hot-shop traffic, slow upstream, quota exhaustion, one dead replica, credential refresh, DB/Redis interruption and recovery backlog.
3. Compare ledger, source and remote-simulator totals after each run; test stability during a sustained soak, not just a burst.
4. Record throughput, p95/p99 latency, admission rejection, pending-age percentiles, locks/pool waits, CPU/memory and drain time. Use explicit thresholds in the test runbook.
5. Release to a small consenting cohort with separate collection/refund/KYC/payout gates and low limits. Verify each bank cycle and daily reconciliation before expanding.
6. Roll back by stopping new admission/submission and keeping compatible inquiry/reconciliation workers. Preserve records and keys. Do not attempt to undo already accepted external money by deploying an older binary.

**Acceptance:** no financial invariant violations; known capacity envelope and measured degradation; vendor quotas respected; alerts/drills work; every canary discrepancy explained before cohort increase. Publish measured capacity rather than “unlimited requests.”

## VD-15 — Optional unified personal wallet across personas [L]

**Dependencies:** VD-04/07/12; explicit product choice before activation.

This card resolves the difference between “each realm identity has a wallet” and “one human has one wallet across provider/customer personas.” Default rollout keeps existing realm isolation.

1. Introduce a canonical money owner with unique realm/principal bindings. Require fresh authentication to both identities and explicit linking consent; a matching phone or national code is not sufficient by itself.
2. Choose a destination owner and migrate balances through audited balanced transfers, preserving source/earning eligibility and historical actor attribution. Pending bookings/outgoing operations keep original immutable ownership references until settled.
3. Do not grant provider tenant access from customer linkage. Booking commands still require customer authorization. Restrict concurrent link/unlink/spend with owner-level locking.
4. Define unlink/recovery for a compromised persona. Never split an already-spent lot or orphan an outgoing obligation.
5. Treat customer-to-customer P2P transfer as out of scope unless separately authorized; linked-self transfer is not a general remittance feature.

**Acceptance:** no balance merge without both proofs, no double-spend during linkage, correct original-source refunds after linkage, no cross-realm privilege escalation. Clearly document which ownership mode is enabled.

## VD-16 — Optional Vandar service extensions [separate gated slices]

These are planned integration paths for the remaining service families, not mandatory dependencies of core appointment payments. Each requires its own capability, adapter, state machine, simulator cases, reconciliation and live evidence.

| Slice | Implementation sequence | Completion evidence |
| --- | --- | --- |
| A — Customer directory/cards/IBANs | Map local owner to remote ID → create/update exact supported version → register bank metadata only when needed → idempotent reconciliation | No duplicate remote identity; changed phone cannot select another customer; UNKNOWN ownership never permits payout |
| B — Direct debit | Fetch banks → create bank mandate → redirect/verify/search → limits/revoke → explicit top-up withdrawal → track inquiry → rail-specific refund | Revocation/expiry/races, repeated webhook, unknown submission, late bank details, bank limits and full-versus-partial refund contract |
| C — Cash-in/Avand | Confirm business account entitlement → customer code mapping → signed inbox → statement confirmation → suspicious-payment review → credit source lot → account settlement | Duplicate/unknown-code/absent-source-IBAN cases; source return policy; ledger-to-business-bank reconciliation |
| D — Batch/queued/instant payout | Reuse individual reservations → freeze exact batch payload/hash → per-child dispatch tracking → cancellation → final settlement inquiry | Serialization fixture; partial submission; queued DONE not called paid; bank-health fallback without duplicate payout |
| E — Foreign/legal beneficiaries | FIDA/company/signatory inquiry → merchant-approved ownership rules → beneficiary type/version → settlement fields | Positive/negative consented identity cases; correct bank ownership contract; no bypass of individual KYC |
| F — Ravand cards/accounts | Business config → bank-hosted or API onboarding → required documents/video → finalize/inquiry → delivery/activation → status/PIN/block/reissue | Private uploads and bank OTP handling; all lifecycle states; callback signatures; no finality claim from card-to-card browser return |
| G — Ravand credit/debit grants | Separate approved credit product/ledger → credit registration/adjustments → grants/consent → spend/repay inquiry → corrections | No synthetic cash credit from a limit; double-spend/collateral controls; bank statement and grant reconciliation |

Do not expose an optional feature before its own gate passes. The [catalogue](services.md) includes every documented section so future work has a concrete entry point rather than guessed endpoints.

## Required evidence for each implemented card

Record baseline/resulting revision, files/migrations, invariant before/after, exact commands, pass/fail/skips, simulator/real-DB/browser/device/vendor distinction, masked external references, remaining prerequisites and rollback behavior. Existing V1 evidence may be referenced when still applicable; historical passing tests do not certify new logic.

Do not mark VD-01 through VD-16 implemented merely because this backlog exists. The next engineering action is VD-01's local configuration preflight and dedicated mode design; its missing merchant answers do not block VD-02 synthetic contracts or VD-03 simulator work.
