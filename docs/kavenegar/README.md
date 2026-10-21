# Kavenegar SMS implementation plan

Prepared 2026-10-21 against HEAD `4c57455` **and the current uncommitted working tree**, including finance v1 changes. Status: core implementation is present and locally verified; live acceptance remains pending. Start with [implemented behavior and release handoff](local-and-release.md) and [verification evidence](evidence.md). The research below remains the design rationale; it does not certify live delivery or merchant acceptance.

## Reading order

1. [Design and product contract](design.md): notifications, Persian copy, credits, wallet purchases, accounting, security and delivery architecture.
2. [Vendor capability review](vendor.md): the complete feature inventory of the supplied REST page, limitations and certification questions.
3. [Implementation cards](implementation.md): dependency-ordered work with concrete outcomes and acceptance gates.
4. [Verification and operations](verification.md): failure scenarios, local checks, pilot and production release gates.

Primary research: [Kavenegar REST documentation](https://kavenegar.com/rest.html), read across all feature sections on 2026-10-21. Account-specific tariffs, throughput, sender permissions and callback authentication still require vendor/account evidence. No credentials were read or live API calls made for this research.

## Executive decisions

- Every committed new appointment, cancellation and reschedule produces notifications for both provider and customer. Both receive the same appointment facts, with role-appropriate wording.
- Successful funding of a valid appointment produces payment confirmation and reciprocal contact details. A gateway return URL is not payment proof. A wallet top-up alone is not an appointment payment.
- Keep core booking free. Proposed default: platform pays mandatory transactional notifications and OTP; providers buy credits for their optional campaigns. Do not silently spend campaign credits on mandatory notices. Confirm this commercial default before activation.
- One credit costs **1,000 Toman = 10,000 Rial per SMS segment per recipient**, preserving the existing policy. A two-segment message to 100 people consumes 200 credits, costing 200,000 Toman. UI must say “هر بخش پیامک”, not imply unlimited message length.
- Purchases support direct gateway payment and explicit use of available provider wallet funds. Purchased wallet funds and earned funds retain separate provenance; held, payout/refund-reserved or pending funds cannot be spent twice.
- Credit-sale proceeds belong to the platform's SMS business; they do not automatically top up Kavenegar. Track sold-but-unused credits as service obligations, consumption revenue, actual vendor cost, reversals and fees separately. Platform cash is not synonymous with earned profit.
- Batch at the API level where safe. There is no documented bulk-price discount on the supplied page. Fewer segments, duplicate suppression and avoiding unnecessary messages produce cost savings.
- Never blindly retry an uncertain external send, charge a provider twice, claim accepted means delivered, or turn a missing cost into zero.

## Original implementation baseline and planned extensions

| Area | Source inspected | Current behavior / required extension |
|---|---|---|
| OTP | `api/internal/sms/sender.go` | Approved-template Lookup adapter; acceptance checks. Add safe cost capture/observability without storing OTP content. |
| Campaign transport | `api/internal/campaign/sender.go` | Single-recipient Send/Status/local-ID inquiry; discards cost and detailed status. Add batch operations and structured outcomes. |
| Campaign lifecycle | `api/internal/campaign/store.go` | Consent, exact segmentation, credit reservation, uncertain recovery; 500 selected-client cap, audience query limited to 1,000, sequential worker. Add complete paged audiences, durable batches and detailed history. |
| Credit purchases | `api/internal/money/payments.go`, `spending.go` | Gateway purchase and purchased-provider-wallet debit exist. Earned-wallet spending and per-purchase allocation history need extension. |
| Money | `api/internal/money/store.go`, migrations 012 onward | Immutable transfers, integer Rial, source lots. `system:sms` alone does not describe earned margin or vendor expense. |
| Notifications | `api/migrations/009_notifications.sql`, `api/internal/shop/notifications.go` | Transactional provider inbox for confirmed/cancelled/rescheduled; no customer/provider booking SMS fanout. |
| Appointment/payment transitions | `api/internal/shop/store.go`, `booking.go`, `api/internal/money/payments.go` | Must cover manual, online, wallet-only, gateway, cancellation, reschedule and worker-driven transitions. |
| Provider UI | `web/components/money/campaigns.tsx` | Direct credit purchase, individual selection and aggregate counts. Needs wallet choice, select-all snapshot, recipient status and cost history. |
| Runtime | `.env.example`, `api/auth_config.go` | Current working tree separates `SMS_CREDITS_ENABLED` from `CAMPAIGNS_ENABLED`; preserve this distinction and inquiry availability. |

Local authority: [free-wallet/SMS](../free-wallet-sms.md), [v1 contract](../v1.0/contract.md), [Vandar plan](../vandar/README.md). Some older documents describe behavior before the current working-tree changes; source inspection takes precedence for implementation facts. All changes use additive migrations; allocate numbers at implementation time after the existing migrations, including 022–024. Preserve unrelated working-tree changes.

## Decisions to record before launch

The implementation uses these conservative defaults within the authorized scope. Finance, account-specific and live release inputs still need their recorded acceptance before activation.

| Decision | Proposed default | Owner / deadline |
|---|---|---|
| Mandatory notice payer | Platform; no dependency on provider credit balance | Founder, K01 |
| Contact release | First positive verified allocation to a valid booking, including deposit/wallet; zero-deposit confirmation sends booking details without claiming payment | Founder, K01 |
| Wallet source | Provider explicitly chooses purchased balance or settled earned balance; no automatic mixing | Founder/finance, K08 |
| Failed-send credit rule | Preserve current rule: rejected before acceptance restores credits; accepted but undelivered remains charged. Vendor refunds reduce platform cost separately | Founder, K01; display before purchase/send |
| Reminder scope | Optional later extension: one customer reminder, provider daily digest, disabled initially | Product, after core pilot |
| Tax/recognition/retention | Finance approves account mappings, invoice treatment and retention schedule | Finance/privacy owner, before live sales |
| Capacity and tariffs | Obtain actual account throughput, sender prices, taxes, refund behavior, callback contract | SMS operator, K02/K14 |

Success means both parties receive accurate, timely notices; providers see truthful credit/delivery history; every consumed credit and vendor charge is attributable; outages cannot corrupt bookings or money. Final completion requires the live gates in [verification](verification.md), not just passing fixtures.
