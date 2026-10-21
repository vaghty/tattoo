# Implemented SMS system and release handoff

Updated 2026-10-21. The implementation below is present in the working tree. This is local implementation evidence; no live SMS, merchant payment, production migration or deployment was performed.

## Shipped behavior

- Additive migrations **025–033** add durable appointment events, encrypted notices/drafts, shared local-ID allocation, credit-purchase lots/funding allocations, immutable consumption/cost observations, send authorization, distributed HTTP capacity, panel snapshots, tariff observations and reconciliation data. Existing migration bytes and previously used local IDs are preserved. New local IDs come from a durable installation namespace with a hard range limit; namespaces are randomly allocated, so independent deployments using one vendor account must still verify their ranges differ. Never run a cloned database beside its original using the same vendor account.
- Database transitions capture new confirmations, cancellation, rescheduling, start/completion and positive real booking funding. They cover manual, customer, provider and worker paths, with actor and old/new-time facts committed atomically. Rolled-back transitions produce no event.
- Provider/customer fanout uses Persian dates/times, the same appointment facts, role-specific language and platform-funded transactional SMS. Confirmation/payment in one transaction combine into one pair. Unsent obsolete confirmations/reschedules and old notifications are suppressed; already submitted work remains under inquiry.
- First positive booking allocation releases reciprocal contacts. The customer gets the provider's **explicit business-contact setting**, business name/address; the provider gets the booking customer's name/phone. A private provider login number is not automatically published. Providers must set the business contact before live acceptance. Mock payment, an unrelated wallet top-up, or a payment arriving after an expired/cancelled booking cannot falsely release a confirmed booking.
- Existing OTP, campaign and transactional flows share a redacted HTTP transport. Identical-message batches use Send; personalized batches use SendArray. Send batches contain at most 200 recipients. Status requests batch original local/vendor IDs, at most 500. Partial/reordered/duplicate-destination responses keep unresolved items under inquiry. Unknown sends are never blindly resubmitted.
- Account admission spaces requests at two/second across replicas. Two leased HTTP slots include capacity reserved for OTP; campaign work yields to ready transactional work. Authorizations atomically check freeze and daily segment budgets before I/O. Vendor rate/IP failures and Retry-After cause backoff.
- Campaign audiences are paginated and “all eligible” snapshots support up to 10,000 recipients without the previous 1,000-row truncation. Signed, expiring quotes bind the snapshot and exact final segmentation. Consent, archive/phone changes, line blocks and campaign cancellation are checked before dispatch.
- A provider can buy credits directly or explicitly choose purchased wallet funds or settled earned funds. Purchased-fund allocations remain traceable to original payment lots; earned-fund spending serializes with withdrawals. Held funds cannot be spent. Price remains **10,000 Rial / 1,000 Toman per segment per recipient**.
- The provider SMS page shows wallet funding options, authoritative final price, available/reserved credits, recipient status/history, cancellation of unsent work, credit history and business contact settings. Appointment details have a lazy SMS history panel. Handset delivery remains distinct from API acceptance.
- Costs from Send/SendArray/Lookup are retained, with missing costs recovered through Select. Reported charges, vendor adjustments, tariff observations and panel funding are distinct from credit sales/consumption revenue. Reports expose unknown costs instead of treating them as zero. Costs are attributed to account, provider, campaign and original local/vendor IDs; credit consumption links to purchase/funding sources.
- Cached account balance, hourly CountOutbox comparisons, funding-fee allocation, queue-cost estimates and panel-runway estimates support manual panel charging. There is no automatic vendor top-up. Vendor cost reversals require operator evidence; accepted-but-undelivered retail credits remain consumed under the existing policy.
- Optional callback input is only a hint for authenticated status inquiry; it cannot assert delivery or change money. Business opt-out and vendor line blocks remain distinct. Legacy payload encryption backfill and terminal-payload retention are operator tools.

## Configuration

Preserve stable `AUTH_KEY_B64` and `FINANCE_KEY_B64`; keep them in protected configuration with backups. No key was read or replaced during this task.

| Setting | Behavior |
|---|---|
| `KAVENEGAR_ACCOUNT_ALIAS` | Stable, nonsecret vendor-account identity (default `primary`). Preserve it across API-key rotation; use a different alias only for a genuinely different vendor account. |
| `KAVENEGAR_API_KEY`, `KAVENEGAR_OTP_TEMPLATE` | Existing approved OTP access; retain key while SMS obligations need inquiry. |
| `TRANSACTIONAL_SMS_ENABLED=1` | Enables new appointment SMS submission using the approved `KAVENEGAR_TRANSACTIONAL_SENDER`; default off. |
| `CAMPAIGNS_ENABLED=1` | Enables campaign creation/submission with approved `KAVENEGAR_CAMPAIGN_SENDER`; default off. |
| `SMS_CREDITS_ENABLED=1` | Enables new credit sales with configured real finance; explicit `0` stops new sales independently of campaign submission. If absent, legacy campaign-linked sales behavior is retained. |
| `SMS_CALLBACK_ENABLED=1` | Enables bounded JSON POST hints at `/v1/integrations/sms/status`; default off. Actual vendor callback encoding must be certified before enabling. |

Initial limits: two API requests/second, two HTTP leases with an OTP reserve; up to 200 sends or 500 status inquiries/request; provider campaign authorization at most 10,000 segments/day, platform campaigns 100,000 segments/day and transactionals 10,000 segments/day. These are application limits, not claims of vendor quota or measured production capacity. A large multipart campaign can take multiple daily budgets to drain; credits remain reserved until its recipients are authorized or cancelled. No guaranteed completion time is displayed.

New-send admission does not disable inquiry. Known-ID inquiry stops into review before 48 hours; unknown local-ID work moves to review after 11 hours from its original submission. Expired unsent transactional notices are suppressed after 24 hours. Campaign credits have no expiry. Keep all instances on compatible code: older workers cannot safely process the new encrypted campaign bodies.

## Operator commands

Run the built API from a restricted operator host with its protected database/environment. These commands do not start the application server. Account/key values never belong in command arguments or shared output.

```sh
./barbers migrate
./barbers sms protect-history
./barbers sms report
./barbers sms preflight
./barbers sms reconcile
./barbers sms freeze VERSION REQUEST_ID OPERATOR 'Reason for pausing submissions'
./barbers sms resume VERSION REQUEST_ID OPERATOR 'Reason for resuming submissions'
./barbers sms tariff VERSION REQUEST_ID OPERATOR 'Approved tariff evidence reference' RIAL_PER_SEGMENT
./barbers sms funding RECEIPT_REF OPERATOR 'Verified bank and panel credit evidence' CASH_RIAL CREDITED_RIAL
./barbers sms cost-refund ACCOUNT_ALIAS MESSAGE_ID REFUND_RIAL EVIDENCE_REF OPERATOR 'Verified vendor reversal evidence'
./barbers sms redact OPERATOR 'Approved retention policy and backup handling'
```

`protect-history` encrypts legacy message content in bounded restartable batches; it changes no recipient IDs, links, segments, billing or delivery state. `redact` clears payload/contact snapshots only after 90 days for terminal work; it retains financial records and unresolved cases. Neither command sends SMS.

`preflight` performs read-only vendor configuration, template approval and account-balance checks. It requires debug and automatic resend to be disabled. It does not certify a sender, tariff, handset or payment flow. `reconcile` queries existing IDs/costs/counts; it submits no messages. Funding/refund commands record operator-supplied verified evidence and are not bank/vendor transfer operations. Do not label an unverified receipt as verified.

Freeze/resume/tariff commands are versioned and exactly replayable by request ID. Freeze takes effect at committed send authorization; authorized work may already be in flight. HTTP/request leases never permit a second submission after their expiry. Host access authorizes these CLI actions; operator labels are audit input, not authentication.

Reports emit Rial as strings, except clearly labelled nonmonetary ratios/counts. Contribution remains provisional when costs/adjustments are unresolved. Formal tax/overhead accounting and historic records without source evidence remain explicit coverage gaps. Unused credit sales are outstanding service obligations; topping up the panel is a prepaid asset movement rather than a second message expense.

## Deployment sequence

1. Take the existing verified database/key backups; fence every old campaign worker before deploying the new binary. Do not run old and new dispatchers together or roll back to an old worker after encrypting message content.
2. Apply additive migrations explicitly, run protected-history backfill, verify schema/key readability and existing balances. The isolated test database has been migrated by tests; persistent development/production databases were not migrated by this task.
3. Deploy compatible code with all new submission switches off. Retain recovery credentials and run the SMS report. Inspect queued obligations, account cost coverage, sender permissions and business contact settings.
4. Run read-only preflight; record actual sender tariffs, tax/reversal behavior, shared-account throughput/IP rules and callback encoding. Configure approved transactional/promotional senders and a conservative tariff estimate. Keep unrelated services using the same Kavenegar account in the rate/cost budget.
5. Complete the consenting, budget-limited live cases in [verification](verification.md): both roles, payment/contact exchange, multipart campaign, opt-out/blocked behavior, gateway and wallet credit purchases, cost/refund/panel evidence. No test phone numbers/budget were supplied with the implementation request; those inputs have been requested separately.
6. Enable the approved pilot with conservative budgets and named operator/on-call. Observe and reconcile 48–72 hours before expansion. Measure actual queue latency and capacity; fixture throughput is not production evidence.

Rollback: freeze/fence submissions, retain the additive schema, cost history and original IDs, and deploy a compatible recovery reader. Never delete outbox/credit history or resend unknown work to make the queue appear empty.

## Verification record

Completed checks are tracked in [implementation evidence](evidence.md). The original K01–K15 cards remain a design/release programme. Core local implementation is present; K02 account certification, K13 production-shaped capacity/restore, K14 live merchant/handset tests and K15 pilot remain external release gates. Optional reminders, voice/media delivery and inbound reply campaigns remain outside the initial enabled scope as planned.
