# Step-by-step implementation plan

Status: all cards below are **planned**. Existing components are starting points, not evidence that these cards are done. Implement one bounded outcome at a time; preserve current unrelated work. Card owners are engineering/finance/operator roles until named at execution. Each card needs its diff, checks and evidence recorded before closure.

## Dependency order

`K01 → K02 → K03 → K04 → K05 → K06`

`K03 → K07 → K08`; `K04 + K07 → K09`; `K06 + K08 + K09 → K10`

`K05 + K09 → K11`; `K06 + K09 → K12`; `K10 + K11 + K12 → K13 → K14 → K15`

K02 account-specific live inputs can remain pending while simulator-only K03–K13 work proceeds. They block K14/live activation, not independent development. K01's proposed defaults allow implementation behind disabled flags; record any commercial changes before activation.

### K01 — Freeze the behavior and billing contract

Owner: product + finance + engineering. Read the design, current fee-free policy and Vandar money model. Record notice payer, contact-release threshold, earned-wallet spending, failed-send pricing, campaign caps and retention defaults. Define all event payload schemas and acceptance-based retail billing language. Inventory every appointment mutation, including database triggers and background expiry/cancellation.

Deliverable: versioned policy/template catalogue, event matrix and requirements-to-test checklist. Gate: no event claims paid before a verified allocation; both roles covered; price is 10,000 Rial/segment/recipient; no booking fee introduced. Synchronize `docs/free-wallet-sms.md` only when decisions become accepted.

### K02 — Vendor contract fixtures and account preflight

Owner: backend + SMS operator. Expand fake HTTP fixtures for all implemented endpoints, partial/malformed/reordered responses, status/cost transitions and errors. Define read-only preflight for approved senders/templates, egress-IP access, account balance, debug mode and automatic retries. Maintain an unresolved-capabilities register from vendor.md; do not use real credentials in fixtures.

Files: `api/internal/sms`, `api/internal/campaign`, configuration, a restricted operator diagnostic. Gate: secret-redaction tests and certified assumptions. Live handset/cost checks are K14, not an automated prerequisite for writing the adapter.

### K03 — Add durable events, delivery identities and cost schema

Owner: backend. Add migrations after current schema, with immutable event keys, global local-ID allocation, delivery/batch/attempt records, encrypted content, cost entries, purchase allocation/reporting schema and indexes. Map existing campaign recipients uniquely. Preserve all applied migrations and original local IDs. Add no historical send backfill.

Gate: empty and production-shaped database migration; existing queues remain readable; unique event/delivery/cost constraints prevent duplicate financial effects; encryption backfill is restartable; old workers fenced before new dispatcher ownership. Test rollback/read compatibility without dropping history.

### K04 — Shared transport and batch-safe recovery

Owner: backend. Extend transport with SendMany/SendArray, StatusMany, local-ID inquiry, message details/cost and account information. Keep OTP/campaign interface adapters during migration. Store per-item outcome/cost, immutable batch mapping and first-submitted times. Reconcile ambiguous response mappings through original local IDs.

Gate: 1/199/200/201-recipient boundaries; mixed valid/rejected/missing results; reordered items; duplicate phones; timeout after acceptance; crash before/after response persistence; no retry of unknown sends and no duplicate consumption. Reject unsupported oversized payloads before network I/O.

### K05 — Priority dispatch, distributed limits and controls

Owner: backend/operations. Implement shared purpose queues, account-wide token budget, bounded worker concurrency, fenced claims, next-attempt schedules, batch windows, recovery deadlines and purpose freezes. Connect existing graceful shutdown and worker connection budget. Recheck consent/current event at authorization. Keep status/cost inquiry alive with sales/send admission off.

Gate: two-process worker race; expired lease cannot resubmit; campaign load cannot starve OTP/booking events or inquiries; low balance, 418/429/451, credential failure and stale balance handled without loops. Limiters remain global after replica increase.

### K06 — Appointment and payment notification vertical slice

Owner: backend. Add atomic event production to booking/manual/status/reschedule transitions, plus payment allocation and refund completion. Render both role messages, combine confirmation/payment only when causally safe, encrypt snapshots and implement contact-sharing gate. Keep provider inbox behavior.

Files: new notification module; `api/internal/shop`; `api/internal/money/payments.go`; additive trigger changes. Gate: manual and online bookings; customer/provider cancellation; drag/drop/reschedule conflict; start/completion; wallet-only, deposit, split, full and later balance payment; expired hold/late capture; two recipients; payment/contact dedup; no message on rolled-back transaction.

### K07 — Purchase provenance and consumption revenue

Owner: finance/backend. Link every new credit purchase to quantity/unit-price/payment and source lots. Allocate consumed credits deterministically (FIFO is proposed) and record reserved/consumed/released value. Add explicit revenue/vendor expense/reversal accounts or reconciled subledger. Retain legacy uncertainty rather than filling missing cost with zero.

Gate: the numerical example in design.md reconciles; gateway duplicate callbacks mint one lot; same delivery consumes once; reversal is idempotent; inventory and outstanding service value reconcile to provider balances; adjustments retain service/recording dates.

### K08 — Wallet-funded purchases from both supported balances

Owner: finance/backend/frontend. Extend existing BuySMS endpoint with explicit purchased/earned source; preserve purchased-lot allocations and serialize earned spending with withdrawals/holds. Add source choice and insufficient-funds recovery to provider purchase UI. Direct gateway purchase remains available. Server computes price and checked multiplication.

Gate: concurrent payout/SMS purchase; reserved/held funds unavailable; cross-provider and cross-realm rejection; idempotency conflict; unknown frontend response retains command; no double use of original purchased funds in later refunds. Pending/cancelled booking funds never become credits.

### K09 — Exact campaign snapshots, batch execution and details

Owner: backend. Replace truncated audience reads with cursor pagination; support selected IDs or server-side all-filtered audience. Create immutable quote/snapshot with dedup, consent/exclusions, full rendered segmentation, total credits and expiry. Add cancellation of queued items and detailed per-recipient history. Signed quote binds content/audience/pricing versions.

Gate: >1,000 clients, >500 eligible recipients, limit rejection without truncation; selection remains stable during new client creation; consent/phone/archive changes before send; unique personalized opt-out links; batch cancellation race; unknown recipients excluded from retry. Provider balance cannot go negative under competing sends.

### K10 — Provider SMS UI and API contracts

Owner: frontend/backend. Extend `/provider/campaigns/` with wallet/direct purchase, complete audience selector, selected/all-eligible counts, live segment estimate, authoritative review, confirmations, campaign progress, paginated recipient history and credit transactions. Add appointment SMS state to authorized booking detail. Keep Persian RTL, current design tokens, static export, accessible statuses and mobile usability.

API additions are proposed: paginated existing audience/summary; `GET /v1/provider/campaigns/{id}/recipients`; `POST /v1/provider/campaigns/{id}/cancel`; paginated SMS credit history; provider appointment-delivery detail. Final route names follow current router conventions. Extend `POST /v1/provider/wallet/sms` with a source enum. All mutations use scoped idempotency and versions where applicable. Update `api/openapi.json` and generated frontend contracts together; no client-supplied charge amounts or tenant IDs trusted.

Gate: export-only browser coverage for all states, screen-reader labels, exact Toman conversion, unavailable/unknown recovery, no sensitive cache/storage, unauthorized recipient detail denied. Provider sees segment credits and own charges, not platform margin or other tenants.

### K11 — Live cost capture, panel funding and platform reports

Owner: finance/backend/operator. Persist costs on all send paths including OTP without retaining OTP bodies; recover lost costs via Select. Add cached balance, tariff versions and stale estimates, count/balance reconciliation, manual top-up evidence, forecast reserve/runway and reporting drilldowns. Reuse restricted operator/report infrastructure; broader web admin depends on its separate authorization implementation.

Gate: known/unknown/missing costs visibly distinct; manual panel send detected as unattributed; tax/refund timing not silently inferred; truncated outbox detected; top-up never counted twice as expense; revenues trace to provider/purchase/wallet source; report equations match immutable entries. No raw vendor payloads in reports.

### K12 — Consent sync, callbacks and operational hardening

Owner: backend/security/operator. Add line-block synchronization; optional inbound opt-out handling only if reliable sender capability exists. Restrict vendor block mutations. Add callback ingestion as an untrusted hint with authenticated follow-up, replay/rate protection and safe response. Implement retention/redaction jobs, operator permissions/audit and anomaly caps.

Gate: forged/out-of-order/replayed callbacks cannot consume/refund credits; opt-out race; shared-line tenant scope; inbound read-before-persist recovery; provider cannot override block; secret-free logs/traces/export; queue and original ciphertext recover after backup restore with retained keys.

### K13 — Integrated reliability and capacity evidence

Owner: engineering/QA. Execute verification.md with real isolated PostgreSQL and fake vendor. Test all transitions and invariant races, bounded worker memory/DB connections, priority latency, shutdown, migration and backup restore. Run frontend/build/contracts and full backend tests after integrated changes.

Gate: no unresolved P0/P1 affecting duplicate sends, money, contact disclosure or tenant isolation; complete event coverage; stated workload and hardware in results; no capacity claim from fixtures. New code matches final policy and docs.

### K14 — Controlled live certification

Owner: SMS operator + consenting provider/customer + finance. Use staging account/isolated records and explicitly authorized numbers/budget. Verify real handset delivery for both roles, service/promo separation, blocked-number behavior, segmentation/billing, actual cost/refund/panel evidence and account quotas. Verify one direct and each supported wallet purchase path with finance evidence.

Gate: all vendor unknowns relevant to enabled paths resolved or path remains disabled; captures/reconciliation and recipient observations recorded with secrets redacted. No automated broad campaigns, production credit grants or payments as a substitute for certification. Failing live capability leaves only that route disabled while other completed work remains.

### K15 — Pilot, rollout and handoff

Owner: release operator/founder. Enable approved provider cohort with low budgets, observe 48–72 hours, reconcile every day's credits/costs and test kill-switch/recovery. Expand by explicit cohort and measured capacity. Record operator/on-call, panel top-up lead time, reserve policy and incident runbook. Link evidence to existing V1-18/19/23/24 and finance programme without marking their broader work complete.

Gate: no unexplained financial differences, no stale unknowns without an owner, no unauthorized contact disclosure, SLO evidence, successful restore and a rollback that preserves inquiry. Declare completion only when these live gates pass.

## Suggested delivery waves

1. **Foundation:** K01–K05; no production sending.
2. **Core appointment journey:** K06; both parties and payment contacts, simulator verified.
3. **Commercial completeness:** K07–K11; credits, wallet, campaigns and margins.
4. **Hardening:** K12–K13; security, capacity and recovery.
5. **Live proof:** K14–K15.

Do not promise calendar estimates until engineering capacity and vendor approval turnaround are known. Each wave yields a reviewable outcome; the overall scope is complete only after live proof.
