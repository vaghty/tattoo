# Product and engineering design

## 1. Notification contract

A logical event contains immutable appointment ID/version, business/provider/customer identity references, service labels, old/new appointment times, event time, actor, payment allocation reference where applicable, and template version. Snapshot the facts at commit; never reconstruct an old reschedule using the latest mutable row. UTC storage, Asia/Tehran display, Persian/Jalali dates and explicit day/time. Names are length-bounded and control characters removed.

| Committed event | Provider | Customer | Conditions / suppression |
|---|---|---|---|
| Appointment confirmed | New booking, customer name, service, date/time, reference | Booking confirmed, business, service, date/time, reference | Includes manual bookings with a usable customer phone. Holds/pending checkouts are not bookings. |
| Cancelled by either party | Cancelled appointment, original time, who cancelled | Same facts; truthful refund state if relevant | One event per committed transition. Never promise bank refund completion before evidence. |
| Rescheduled | Original → new date/time, service, actor | Same change and reference | After atomic successful move only; a conflict sends nothing. Cover drag/drop and customer reschedule when available. |
| In progress | Concise status change | Same appointment status | Requested status coverage; enabled as a distinct event, no promotional content. |
| Completed | Service completion; outstanding amount if any | Completion; receipt/payment status | Do not say paid when only marked completed. |
| First successful booking payment | Amount received/applied, remaining balance, customer's contact | Amount applied, remaining balance, provider's business contact | Verified, positive allocation tied to valid appointment, not raw PSP payment state. |
| Further successful balance payment | Amount and remaining balance | Same facts | One per allocation; do not unnecessarily repeat contact details. |
| Refund processed / failed | Relevant booking/payment state | Actual wallet-return or bank-refund state | Separate facts for wallet restoration and bank transfer; no invented refund deadline. |
| Optional reminder | Optional provider digest | Upcoming time/business/manage link | Disabled initially; current-version check; suppress after cancellation/completion or if already past. |

Initial confirmation and first payment may be combined **only when they arise from the same committed booking/funding transaction**. Record both event identities against the two resulting deliveries. Do not delay an unpaid confirmation awaiting a possible payment. Do not combine a cancellation and stale confirmation into misleading copy. On dispatch, suppress an unsent obsolete confirmation/reminder after cancellation and replace it with current factual cancellation context; keep the suppressed event/audit record. Preserve reschedule ordering with a per-appointment dispatch sequence. Never undo an already accepted SMS.

Recipient identity:

- Provider notification goes to the current verified owner phone. Customer delivery uses the appointment's authorized customer contact; manual CRM phone is not proof of customer login.
- Contact sharing discloses only customer's booking phone/name and provider's designated business phone/name/address or approved profile link. Do not disclose a private login phone as the public business number without an explicit business-contact setting.
- Record contact version at event creation; revalidate ownership before sending. If contact has changed, suppress the old destination and generate an audited replacement for the verified recipient. Never silently send private details to an outdated number.
- A missing/unverified required contact is visible as `contact_required`, not “sent”. Provider inbox still functions. Providers must confirm manual-client contact accuracy.
- Deduplicate a phone appearing in both roles within one event and combine the relevant facts; retain both recipient-role associations. Never deduplicate across unrelated appointments.
- Mock payments, pending verification, gateway redirects, credit purchases and unrelated wallet top-ups do not release contacts. Late payment to an expired/cancelled booking generates truthful wallet/payment information, not a booking confirmation. A refund does not erase an already disclosed contact.
- First positive deposit is the proposed contact-release threshold. Zero-deposit appointments still receive booking notices; contact sharing without payment is a separately recorded policy choice, not an invented payment event. Offline cash records need an explicit product rule before triggering contact release.

## 2. Persian copy and presentation

Tone: warm, brief, trustworthy; Vaghty/business identification and one useful action. Transactional messages do not contain campaign offers. Both roles get matching facts, not necessarily byte-identical text. Below are draft renderings for service-line Send/SendArray; approved Lookup templates need their own constrained token mapping. Placeholder lengths vary: measure final rendered UTF-16 units, including links, business names, newlines and unsubscribe text. Do not claim these drafts fit one segment.

| Event | Draft |
|---|---|
| Customer confirmation | `وقتی | نوبت شما در {business} ثبت شد.\n{service}، {date} ساعت {time}\nکد نوبت: {ref}\nجزئیات: {link}` |
| Provider confirmation | `وقتی | نوبت تازه برای {business}\n{customer}، {service}\n{date} ساعت {time}\nکد نوبت: {ref}` |
| Cancellation, both | `وقتی | نوبت {ref} در {business} برای {date} ساعت {time} توسط {actor} لغو شد.\n{refund_fact_if_any}\nجزئیات: {link}` |
| Reschedule, both | `وقتی | زمان نوبت {ref} در {business} تغییر کرد.\nقبلی: {old_date}، {old_time}\nجدید: {new_date}، {new_time}\n{service}` |
| Customer payment/contact | `وقتی | {paid} تومان برای نوبت {ref} پرداخت شد.\n{business}، {date} ساعت {time}\nتماس: {business_phone}\nمانده: {remaining} تومان` |
| Provider payment/contact | `وقتی | {paid} تومان برای نوبت {ref} ثبت شد.\n{customer}، {date} ساعت {time}\nتماس مشتری: {customer_phone}\nمانده: {remaining} تومان` |
| Started, both | `وقتی | انجام خدمت {service} برای نوبت {ref} در {business} آغاز شد.` |
| Completed, both | `وقتی | نوبت {ref} در {business} انجام شد.\n{payment_fact}\nاز همراهی شما ممنونیم.` |
| Optional reminder | `وقتی | یادآوری نوبت {business}\n{date} ساعت {time}، {service}\nجزئیات: {link}` |
| Campaign example | `{business}\nوقت یک رسیدگی تازه است. زمان دلخواهت را اینجا انتخاب کن: {public_booking_link}\nلغو دریافت: {unsubscribe_link}` |

Refund fact examples: `مبلغ به کیف پول شما برگشت.` only after ledger commit; `درخواست بازگشت به کارت در حال پیگیری است.` for pending bank refund. Never send generic “refund completed” for both.

Render all monetary values in Toman from exact Rial integers. Short references are non-secret display IDs, never authorization. Links contain no phone or payment secrets; authenticated booking links enforce the proper realm. Prefer a first-party short route to reduce length; unsubscribe tokens authorize opt-out only and never open customer records. GET displays confirmation; an idempotent POST performs unsubscribe so link previews do not mutate consent. No analytics trackers in SMS links.

## 3. Routing and durable delivery

Keep a small Go/PostgreSQL monolith. Add a shared Kavenegar transport beneath the existing OTP and campaign interfaces; do not merge identity logic into campaigns. Add a small notification module for outbox expansion/rendering. Reuse existing money/worker lifecycle patterns; do not introduce Kafka or make Redis the source of truth.

```mermaid
flowchart LR
  A[Booking or payment transaction] --> B[Immutable notification event]
  B --> C[Two role deliveries]
  D[Campaign audience snapshot] --> E[Credit reservation]
  E --> C
  C --> F[Priority dispatcher and durable batches]
  F --> G[Kavenegar]
  G --> H[Status and cost reconciliation]
  H --> I[Provider history and platform margin]
  J[Verified credit purchase] --> E
```

Routing:

- OTP: approved Lookup template, highest operational priority, independent security rate limits. Never queue a stale OTP behind bulk campaigns.
- Transactional: approved service sender via Send/SendArray preferred for local-ID recovery and batching. Approved Lookup is an alternative only where vendor-approved appointment templates and blocked-number reach require it. Lookup has no documented local-ID idempotency parameter: an ambiguous result must not trigger automatic fallback/retry.
- Campaigns: promotional sender, recorded business-specific consent plus global/line blocks. Never route ads through transactional templates to bypass opt-out.
- Declare sender/template/policy per purpose and version. Avoid uncontrolled `policy` failover, automatic voice conversion, or vendor resend settings that invalidate price/duplicate assumptions. Mobile-only validation prevents accidental landline calls.

Proposed additive persistence:

| Record | Essential fields / invariant |
|---|---|
| `notification_events` | Event UUID, business/appointment/version, kind, actor, UTC times, immutable facts/contact references, payment allocation ID; unique semantic transition key. Insert in the same transaction as domain change. |
| `sms_deliveries` | Owner/business, event or campaign recipient reference, purpose, role(s), encrypted destination/body, phone HMAC, template/version, segments, billing payer, state/reason, due/expiry, contact version, global local ID, vendor account/message ID, first-submitted time. |
| `sms_batches` + items | Immutable batch membership/order, endpoint/sender, request fingerprint, claim fencing token, submission authorization time, outcome. Unique membership per authorized attempt. |
| `sms_attempts` | Sanitized result/error class, endpoint, timestamps, correlation, durable unknown state; never key/OTP/plaintext body. |
| `sms_vendor_cost_entries` | Delivery/attempt, actual Rial charge, vendor reversal, evidence time/source/hash, reconciliation status; immutable adjustments, no overwriting costs. |
| `sms_purchase_lots` + allocations | Provider, quantity, fixed unit price, payment/source wallet, transfer IDs, acquired/remaining/consumed quantities. Trace consumption back to funding lots. |
| `sms_tariff_versions` | Sender/operator/purpose/encoding, valid-from, observed or documented rate, source, freshness. Estimates are not settled costs. |
| `sms_panel_entries` + snapshots | Manual top-up receipt/reference, money amount, credited panel amount, tax/fees, operator, verification, balance snapshots. |
| `sms_controls` | Versioned global/purpose freeze, budget and rate settings; actor/reason/audit. Inquiry remains available. |

Reuse `sms_permissions`, `sms_balances`, `sms_credit_entries`, `sms_campaigns`, `sms_recipients`; map existing recipient IDs into unified deliveries with unique references. Allocate local IDs from one account-wide bigint sequence after reserving all existing campaign IDs; another database using the same account must have a disjoint namespace. Never reuse a local ID or infer it from a hash that can collide.

Transactional producer options: extend the database appointment trigger with a narrow event insert so all SQL transition paths are covered; payment allocation code inserts funding events transactionally. Do not send network requests from triggers. Avoid using the provider inbox row alone as the event, because it lacks payment/customer/old-time facts. No mass historical backfill of sends. A deployment cutoff marks only new eligible transitions.

State model:

`queued → authorized/submitting → accepted → delivered | undelivered | blocked | cancelled`

Branches: `queued → suppressed | expired | rejected`; `submitting → unknown → accepted | rejected | review`. Missing/ambiguous evidence is never a rejection. Terminal observations are retained; conflicting later observations trigger reconciliation rather than silently changing financial state. Keep delivery state separate from billing state (`reserved`, `consumed`, `released`) and vendor-cost state (`estimated`, `reported`, `reconciled`, `adjustment_pending`).

Batch algorithm:

1. Claim bounded due rows with `FOR UPDATE SKIP LOCKED` and a fencing generation; lock credit/event ownership in a stable order. Recheck consent, blocks, current appointment/contact version and expiration.
2. Group by account, purpose, sender and compatible endpoint. Use Send for identical bodies; use SendArray for personalized text and unique opt-out links. Maximum 200 recipients; ordinary appointment pairs can leave immediately rather than wait to fill a batch.
3. Commit batch membership, stable local IDs, per-item first submission time and `submitting` **before** external I/O. Release the transaction. A crashed authorized worker may already have submitted: lease expiry allows inquiry, not a second send.
4. POST form-encoded arrays as JSON strings; persist a bounded sanitized response. Match results to the durable item mapping by documented identifiers and tested response behavior. Do not assume response ordering. For missing IDs, duplicate destinations or ambiguous mapping, inquire each original local ID; unresolved items remain reserved.
5. Finalize each item and its credit consumption once in a transaction. A partial response must not charge/refund the whole batch. Reconcile only unresolved items after timeout.
6. Known message IDs use batched Status. Unknown submission IDs use local-ID inquiry. Move unresolved local-ID cases to review at 11 hours from **first submission**, safely inside the documented 12-hour window. Finish regular status evidence collection before 48 hours; status 100 is not proof of failure or refund.

Callback events are hints until authenticated vendor inquiry confirms them, unless the vendor provides a verified signature contract. Persist/deduplicate hints and coalesce inquiries. This prevents forged callbacks from changing delivery truth or financial entries.

## 4. Performance, budgets and outage behavior

All values here are initial application settings to validate, not advertised Kavenegar limits.

- Shared account-wide limiter across every process and purpose; initial 2 outbound API requests/second, burst 2, at most 2 in flight. Operator adjusts to evidenced vendor quota. Separate queues ensure reserved capacity for OTP and time-critical events; campaign workers yield when these queues have demand. Status inquiry has a reserved share so recovery is never starved.
- Use PostgreSQL-backed short rate/authorization transactions initially, or the existing distributed quota abstraction after confirming it works for SMS. An in-memory limiter alone is insufficient for multiple replicas. Do not hold database locks over HTTP.
- Microbatch transactionals for at most 250 ms where convenient; campaigns up to 200 recipients / 1 second. These are maximum waits, not delivery guarantees. Keep request/response memory bounded and use pooled HTTP connections, deadlines, no redirects and bounded bodies.
- Unknown send inquiry: initially 10 seconds, then exponential backoff to 5 minutes with jitter; known accepted delivery checks around 1, 5, 15, 30 minutes, then hourly until deadline. Adapt to actual vendor delivery latency. Callback hints can accelerate inquiry under the same limiter.
- Honor Retry-After when present. Rate/IP failures pause submissions and alert; authentication, sender/template/IP-allowlist failures pause the affected route. Insufficient panel funds pauses new sends, preserves credit reservations, and alerts the operator. Inquiry continues. Resume with jitter, no catch-up storm.
- Query `account/info` on a cached schedule, initially 60 seconds; expose timestamp and stale status. Forecast at-risk queued cost plus an OTP/transaction reserve. Stale/unknown panel balance pauses bulk work rather than assuming unlimited balance; bookings still commit and notices remain durable.
- Initial campaign guardrails: 10,000 recipients per campaign, 10,000 segments per provider/day and 100,000 campaign segments/platform/day, configurable downward for pilot. “All clients” snapshots all eligible clients up to the explicit approved limit; never silently truncate. Larger audiences need a reviewed limit increase, not hidden looped campaigns.
- Daily per-provider/global mandatory-notification budget and anomaly detection protect against automated appointment churn. Crossing a budget pauses/alerts notification delivery; does not invent a booking charge or block legitimate booking/cancellation itself.
- Recommended campaign quiet hours 21:00–09:00 Tehran and frequency cap one campaign per customer/business/day, configurable and disclosed. Queue until next permitted time; recheck consent then. Urgent appointment changes are not delayed by campaign quiet hours.
- Proposed SLOs: committed eligible event to durable delivery rows p99 <5 seconds; healthy-vendor transactional API acceptance p95 <30 seconds and p99 <120 seconds. Measure provider delivery separately; do not guarantee handset arrival. No duplicate ledger consumption is a hard invariant.

## 5. SMS purchase and accounting

Keep existing financial contracts: integer Rial internally, money JSON strings, exact UI Toman conversion, immutable balanced transfers, unique external references and idempotent commands. SMS credits are quantities, not cash wallet balances. No transfer/cash-out/expiry under the current policy.

Purchase flows:

1. Direct gateway: server computes quantity × 10,000 Rial, persists a purchase order, uses existing verified payment workflow, and credits SMS balance exactly once on verified capture. PSP fees are platform expenses. Failed or unknown payments never grant credits prematurely.
2. Purchased provider wallet: retain `POST /v1/provider/wallet/sms`; lock available funds and source lots, transfer to platform SMS account, allocate lots, and issue credits atomically. Record exact lot consumption, not merely decrement each lot without an allocation trail.
3. Earned provider wallet: extend request with explicit `source=earned`; spend only settled, unreserved earnings. Serialize with payout reservation, cancellation/dispute holds and other purchases. Do not convert pending booking funds into spendable credits. Preserve provenance and prevent a later payout from using consumed earnings.
4. UI presents balances separately and asks provider to choose a source. If insufficient, offer direct payment without discarding the campaign draft. No automatic mixed-source funding in the first release; it can be a later explicitly priced command.
5. Duplicate payment callbacks, client retries and process restarts return the same purchase. Sale freezes block new purchase authorization but do not prevent capture/recovery of an already paid obligation.

Operational subledger (finance must approve formal accounting/tax mappings before launch):

| Event | Financial meaning |
|---|---|
| Wallet top-up | Platform cash/PSP receivable increases; provider spendable liability increases. Not SMS income yet. |
| Credit purchase from wallet | Reduce chosen provider liability; increase prepaid SMS-service obligation; issue credit lot. Cash does not move again. |
| Direct SMS purchase | Cash/PSP receivable increases and prepaid SMS-service obligation increases; issue credit lot. |
| Credit reserved | Available credits move to reserved; no new revenue or cash. |
| Vendor acceptance | Consume reserved credits once; reclassify corresponding prepaid value to SMS service revenue under the acceptance-based policy. |
| Rejected before acceptance | Release reserved credits; no revenue. |
| Vendor SMS charge | Reduce Kavenegar prepaid asset; record message delivery expense attributed to delivery/purpose. |
| Confirmed vendor cost reversal | Increase panel asset / reduce expense with immutable evidence-linked adjustment. Does not automatically refund customer credits under current policy. |
| Manual Kavenegar top-up | Cash → vendor prepaid asset, with fees/tax separately identified. Not a second SMS expense. |

Use existing `system:sms` history as legacy proceeds/clearing evidence. Add explicit accounts or a reconciled reporting subledger; do not reinterpret or rewrite historical transfers. Historical unattributed costs remain `unknown_legacy`, never fake zero. Backfill purchase provenance only from verifiable transactions; otherwise show coverage gaps.

Formulas, all Rial:

- `gross_credit_sales = Σ settled purchase quantity × unit_price`
- `outstanding_prepaid_value = Σ value of available + reserved paid credits`
- `recognized_sms_revenue = Σ consumed paid-credit allocations − revenue reversals`
- `net_vendor_cost = Σ evidenced vendor charges − evidenced vendor refunds`
- `campaign_gross_margin = recognized_campaign_revenue − attributed_campaign_vendor_cost`
- `SMS_contribution = campaign_gross_margin − allocated PSP fees − nonrecoverable taxes/fees − platform-funded OTP/transactional cost`

Do not call contribution net profit unless overhead and all relevant expenses are included. Display financial completeness and missing-cost count alongside margin. A purchased credit's rate remains fixed; vendor cost changes change platform margin, not existing provider credit quantity.

Illustrative numbers, **not a vendor tariff**: buy 100 credits for 100,000 Toman; consume 60 with actual vendor cost 18,000 Toman; recognize 60,000 revenue and 42,000 gross margin, retain 40,000 prepaid obligation. A separate 50,000-Toman panel top-up is an asset transfer, not another expense. Fees and platform transactional spend reduce contribution further.

Live cost pipeline:

- Persist `cost` from every successful Send/SendArray/Lookup response as a reported charge. Preserve cost even if delivery fails. For responses lost after vendor acceptance, obtain message ID via local inquiry, then fetch Select details for cost (requires allowed egress IP).
- Status-only results cannot supply actual cost. An approved tariff version supplies an estimate until actual evidence is available; unknown cost stays null, not zero. No general exact pre-send price endpoint is documented on the supplied page.
- Periodically compare message-level costs, CountOutbox totals and panel balance movements. Reconcile opening balance + verified top-ups + refunds − charges ± documented adjustments = closing balance. Separate OTP, transactional, campaigns, manual panel activity and unknown/unattributed spend.
- Status 13/14 indicates vendor-return behavior, but do not fabricate a refund amount or double-reverse from repeated polls. Record pending cost adjustment, then settle against authoritative cost/account evidence. Vendor testing must establish whether Select cost is gross/net and whether CountOutbox includes reversals/taxes.
- Manual top-up workflow records operator, bank receipt, amount, vendor credited amount, timestamp and unique reference; a second evidence step verifies panel credit. Never auto-top-up. Forecast panel runway from recent purpose-level spend and committed queues, not total credit-sale proceeds.
- Cash available for owner distribution is a separate treasury decision after other liabilities, unused-credit service cost reserve, operating buffer and fees. A margin dashboard is not permission to withdraw customer/provider wallet funds.

Reports: drill down date → provider → purchase source/payment → credit lot → campaign/event → recipient delivery → vendor message → charge/refund evidence. Offer sold/available/reserved/consumed credits, cash collected, prepaid obligations, recognized revenue, estimated/reported/reconciled vendor cost, gross margin, contribution and panel runway. UTC query boundaries with Tehran reporting-day labels; late cost adjustments retain original service date and recorded date. Owner-only reports never expose platform margins to providers.

## 6. Campaign and customer controls

Provider flow: buy credits → choose selected clients or all matching eligible clients → compose → exact rendered preview and total segment quote → explicit confirm → progress and recipient history. Server-side snapshot stores audience criteria/count/hash and each phone identity; retries do not re-resolve an expanding audience. New customers after approval are not automatically added.

Eligibility requires same-business client, active/unarchived status, valid mobile, recorded consent, no business opt-out and no applicable line/global block. Deduplicate phone HMAC within business. Recheck before external authorization. Changes after a send is authorized cannot recall that send; make the cutoff explicit.

Replace the 1,000-row audience cap with cursor pagination and server-side selection. Exclusions show counts/reasons; final quote binds audience/content/branding/footer/pricing version and expires (proposed 10 minutes). Changing any of them requires a new quote. Compute personalized messages individually; token/link length must be stable between preview and dispatch.

Provider history shows available/reserved/consumed credits and per-recipient queued, accepted, delivered, undelivered, blocked, rejected, suppressed, unknown/review statuses, timestamps, sanitized reason, segments and charge/refund policy. Mask phone in list; authorized detail may show that provider's client contact. “Complete” means processing finished, not everyone received it. Accepted/delivered are nested counts, not additive; terminal buckets and pending counts must reconcile to audience total.

Campaign cancellation releases only unsubmitted reservations. Authorized/accepted items remain under recovery. “Retry failed” creates a new explicitly priced campaign for eligible definitively failed recipients; exclude delivered, queued and unknown items. Never automatically retry blocked numbers. No automatic repeated charging from status polling.

## 7. Security and privacy boundaries

- Every API/report/export scopes owner and business; customer cookies cannot buy provider credits or read provider histories. CSRF/origin protection and idempotency apply to mutations. Sender IDs and template names are server configuration, not arbitrary client inputs.
- Encrypt destination and transactional body/contact snapshots at rest with managed existing encryption contexts; HMAC for lookup/dedup. Migrate legacy plaintext campaign content deliberately with a dual-read/backfill phase. Never log OTP content, phone, message body, unsubscribe capability or raw vendor response.
- API key lives in URL path at this vendor: redact path in HTTP errors, traces, proxy/access logs and monitoring. HTTPS only, fixed host, redirects disabled, bounded parser, explicit deadlines. Never print a production URL containing a key.
- Separate staging credentials/DB/senders; fixture transport must be impossible to activate accidentally in production. Read-only vendor config preflight checks debug mode, auto-resend and approved templates. No runtime request should mutate account config globally.
- Callbacks: HTTPS, bounded body, request rate limits, replay dedup, allowlist when vendor publishes trustworthy ranges; no invented HMAC header. Unauthenticated callbacks cannot mint credits, book appointments or finalize costs.
- Shared promotional lines: a business opt-out is scoped locally; a vendor line-wide block applies to everyone on that line. Do not call line-block-add for every business unsubscribe and accidentally suppress other businesses. Honor line/global blocks. Provider UI never gets permission to remove them; operator removal requires verified recipient re-consent where vendor permits it.
- Consent changes and operator repairs are append-only audit events. Audited reconciliation can attach vendor evidence or post a uniquely keyed compensating entry; it cannot edit ledger balances by SQL or mark unknown sends failed for convenience.
- Proposed payload retention: encrypted bodies/contact snapshots 90 days after terminal state, then redact if no unresolved case; financial evidence and consent histories use a separately approved retention schedule. Backup expiry and deletion replay must honor obligations. This is a launch decision, not a legal conclusion.
- Prevent campaign content abuse: bounded length, no arbitrary HTML execution, only permitted URL schemes, sanitized preview, rate/frequency caps, report-abuse and operator suspension. Customer actions cannot choose another tenant's unsubscribe scope.
