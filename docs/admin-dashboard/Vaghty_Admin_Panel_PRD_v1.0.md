# VAGHTY ADMIN
## Product Requirements Document · Platform Operations Console

**Product:** Vaghty / وقتی  
**URL:** `admin.vaghty.com`  
**Document version:** 1.0 · 21 October 2026  
**Document status:** Product baseline for founder review and AI-agent implementation planning  
**Chosen UI foundation:** Refine + shadcn/ui  
**Primary market and language:** Iran · Persian (RTL)  
**Owner:** Vaghty founder / platform operations  
**Audience:** Product, design, engineering agents, quality assurance, operations, finance, support, and trust & safety

> **Important status note:** This PRD defines the target operating product; it is not a claim that these features have shipped. The connected Go repository's README (last observed push 25 September 2026) says that the admin identity realm was not mounted and that money operations were not implemented. The UI framework is chosen, but financial and security readiness must be independently verified before production access.

---

# 1. Executive summary

Vaghty Admin is the private command center used by authorized Vaghty employees to operate, protect, support, measure, and grow a Persian-first appointment-booking marketplace. It is **not** the provider dashboard and is never a second, unrestricted route into providers' private data.

It must let the platform team answer five questions at any time: (1) Is the platform operating normally? (2) Are customers and businesses getting the service they expect? (3) Where is money owed, held, settled, or disputed? (4) What requires an authorized decision? (5) Which acquisition and retention efforts are genuinely working?

The first release should prioritize a small number of complete, safe workflows over dozens of decorative metrics. Subsequent releases expand the console to marketplace quality, revenue operations, marketing, subscriptions, analytics, and multi-branch management.

**Product outcomes**
- One trusted place to oversee marketplace activity without opening the production database.
- Fast resolution of booking, verification, payment, and customer-service exceptions.
- Clear separation of roles, decisions, evidence, and financial responsibility.
- Traceable financial actions, policy changes, access to sensitive data, and moderation decisions.
- Growth reporting that distinguishes actual bookings and confirmed revenue from views or estimates.
- A coherent Vaghty-branded, Persian-first operator experience that stays usable as staff and transaction volume grow.

**Explicit exclusions:** This document does not prescribe component code, API routes, database schemas, deployment steps, or agent architecture. It also does not authorize an administrator to silently overwrite a payment ledger, force-confirm an unavailable booking, circumvent identity verification, or edit historical price terms.

# 2. Product definition and boundaries

## 2.1 Product surfaces

| Surface | Primary users | What it owns |
|---|---|---|
| `vaghty.com` | Customers / public visitors | Discovery, business profiles, services, bookings, customer account |
| `providers.vaghty.com` | Business owners, staff | Their own calendar, clients, services, payouts, growth tools |
| **`admin.vaghty.com`** | Authorized Vaghty operators | Cross-platform oversight, exceptions, enforcement, policy governance, reports |

The same booking and financial facts must be consistent across all three surfaces, even if visibility and permitted actions differ.

## 2.2 Design principles

1. **Operations before decoration.** Surface actions awaiting review, alerts, and accountable next steps ahead of vanity dashboards.
2. **Read broadly only when authorized; change narrowly.** Searching for a booking should not confer the right to issue a refund.
3. **Protect the marketplace's two sides.** Every intervention should consider the customer's and provider's interests and preserve a fair record.
4. **Never manufacture trust.** Do not create synthetic ratings, fake reviews, fabricated activity, guaranteed promotion results, or misleading payout states.
5. **Historical truth is immutable in practice.** Corrections create traceable events; they do not silently rewrite completed transactions or past policy acceptance.
6. **No hidden financial arithmetic.** Show the fee base, original price, deposit, deductions, refund, payout, and their calculation basis before approval.
7. **Safe defaults.** Sensitive records are masked; consequential controls require justification and confirmation; the least powerful role is assigned by default.
8. **Clear failure states.** Pending, failed, delayed, reversed, blocked, and unknown are distinct states, not all labeled 'complete'.
9. **Progressive operations.** Keep rarely used advanced controls out of everyday workflows while preserving discoverability for specialists.
10. **Persian-native experience.** Full RTL, Jalali calendar, clear toman display, and legible mixed Persian/Latin content.

## 2.3 Priority and policy vocabulary

| Marker | Meaning |
|---|---|
| **P0 — Launch critical** | Must exist before the related customer/provider flow runs with real people or real money. |
| **P1 — Early growth** | Needed when early operations expand; not necessarily part of first launch. |
| **P2 — Scale** | Build when usage, complexity, or monetization validates the need. |
| **P3 — Exploration** | Optional advanced capability, not a launch commitment. |
| **CONFIRMED** | Explicitly supported by the chosen direction or current product documents. |
| **PROPOSED** | A product requirement introduced by this PRD for founder approval. |
| **VERIFY AGAINST CANON** | Financial or identity policy cannot be finalized until checked against the authoritative backend policy. |

**Rule for agents:** A priority label is a release recommendation, not a claim that the underlying capability exists today. Features dependent on a yet-unimplemented payment/refund/business service remain blocked until that service is available and validated.

# 3. Users, teams, roles, and authority

## 3.1 Operator personas

| Operator | Main questions and needs |
|---|---|
| Founder / Super Admin | Overall platform health, strategic KPIs, configuration oversight, final governance |
| Operations Manager | Which providers and bookings need action? How are queues performing? |
| Verification Specialist | Is this business legitimate? Is evidence sufficient for approval? |
| Customer Support Agent | What happened to a reservation? What may be communicated or corrected? |
| Finance Operator | Which payments, refunds, payouts, and reconciliations need review? |
| Trust & Safety Reviewer | Is a user, provider, listing, or message violating policy? |
| Marketing / Growth Manager | Which neighborhoods, acquisition channels, and campaigns yield real bookings? |
| Analyst / Executive Viewer | Accurate aggregated reports, exports within approved scope, no transactional write permissions |
| Technical / Incident Operator | Is service impaired? Which operational incident requires escalation? |

## 3.2 Authorization policy (P0)

- Invite-only staff accounts. No public administrator registration or shared employee accounts.
- Each user gets a named role and narrowly scoped permissions; access can be reduced by business function and record sensitivity.
- Mandatory stronger authentication for staff; sensitive actions require renewed identity confirmation. Account suspension and instant session revocation are available to authorized administrators.
- Assigning a powerful role is itself a high-risk change and requires approval and an audit trail.
- Support, Marketing, and Analysts cannot trigger financial transfers by default.
- Staff can see only the customer data necessary for their case. Explicit justification is needed to reveal fully masked sensitive fields.
- No role, including Super Admin, may bypass fundamental booking capacity rules, invent financial reconciliation, or erase audit history.
- Optional **two-person approval** for higher-risk refunds, manual financial adjustments, bulk suspensions, and major policy changes; thresholds and designated approvers require a founder decision.

## 3.3 Indicative permission matrix

| Activity | Support | Verification | Operations | Finance | Trust | Growth | Super Admin |
|---|---|---|---|---|---|---|---|
| Search bookings / view minimal details | Yes | Limited | Yes | Limited | Case only | Aggregate | Yes |
| Review provider applications | View | Yes | Yes | No | Risk only | No | Yes |
| Cancel booking with approved reason | Request | No | Yes | No | Restricted | No | Yes |
| Approve refund / settlement change | Request | No | No | Yes | No | No | Controlled |
| Suspend abusive accounts | No | Provider scope | Limited | No | Yes | No | Controlled |
| Run paid campaigns | No | No | No | No | No | Yes | Yes |
| Change commission and fee policy | No | No | No | Recommend | No | No | Controlled |
| Manage staff and permissions | No | No | No | No | No | No | Yes |
| Read audit trail | Own cases | Relevant | Relevant | Finance scope | Trust scope | Campaign scope | Full |

This matrix is a **proposed default**, not a substitute for a granular rights register. Unlisted permissions should be denied.

# 4. Global navigation and shared user experience

## 4.1 Recommended sidebar information architecture

**Command Center:** Overview · Action Inbox · Activity Feed  
**Marketplace:** Businesses · Provider Verification · Customers · Staff & Services · Bookings · Calendar Oversight  
**Money:** Transactions · Refunds & Disputes · Payouts · Commissions · Financial Reports  
**Trust:** Reports & Moderation · Risk Review · Reviews & Content  
**Support:** Tickets · Conversations · Communications History  
**Growth:** Discovery & Catalog · Featured Placements · Campaigns · Subscriptions & Credits  
**Insights:** Analytics · Cohorts · Exports  
**Platform:** Notifications · Content & Help Center · Policies & Configuration · System Status  
**Governance:** Admin Team · Roles & Approvals · Audit Logs · Decision Register

The menu is **permission-aware**: invisible or disabled features must not imply authority; unreleased modules must be marked 'Coming later' or hidden rather than simulated with fake data.

## 4.2 Shared navigation and work patterns (P0)

- Universal search for permitted customers, businesses, usernames, bookings, transactions, payout references, and support cases.
- Filters, sorting, date ranges, saved views, and meaningful empty states on all lists.
- Consistent item detail pages containing a summary, status, timeline, responsible party, permitted actions, linked records, and activity history.
- A persistent **Action Inbox** for assigned, overdue, and urgent work with ownership and due-date tracking.
- Direct cross-links, for example a payment to its booking, business, customer, refund, and support case.
- Clearly labeled export controls with permission checks, selection summary, and export activity records.
- Confirmation panels for destructive or irreversible operations showing consequences and affected record counts.
- Contextual explanations of fees, states, and risk flags without assuming specialist training.
- A visible indicator when records may be delayed, unavailable, or partially synchronized.
- Accessible keyboard navigation, color-independent state labels, readable tables, and responsive layouts.

## 4.3 Language, date, money, and appearance (P0)

- Default language Persian, RTL. English may be an optional staff preference for later phases.
- Jalali dates for everyday operation, with precise timestamp detail available when investigating financial or audit events.
- Clear Iran/Tehran timezone labels and no ambiguous 'today' across systems.
- Prices shown in **toman** to Iranian operators; exact underlying **rial** amounts remain authoritative for financial reconciliation and exports.
- Preserve Latin usernames, email addresses, payment references, and technical identifiers without bidi corruption.
- Apply existing Vaghty brand tokens: ochre/orange primary, neutral smoke surfaces, semantic status colors; use Vazirmatn for Persian UI and existing display typography sparingly.
- Light and dark mode may follow the current design system; both must remain usable for dense operational tables.

# 5. Command Center, Action Inbox, and reporting overview

## A01 — Platform overview (P0)

**Purpose:** Show the platform's real condition, not just attractive charts.

**Functional requirements**
- Summary tiles: active businesses, active booking-capable providers, bookings today, completed bookings, cancellations, no-shows, pending reviews, open support cases, payment exceptions, payout exceptions, and service incidents.
- Marketplace funnel: discovered business → viewed service → started booking → confirmed → attended, when those events can be measured accurately.
- Separate booking **count** from booking **value**, paid amounts, net Vaghty revenue, funds owed to providers, and refunds.
- Filter by date, city, neighborhood, service category, and acquisition source, subject to privacy thresholds.
- Display comparison periods and explain when a metric is unavailable or provisional.
- Cards drill into source records and cannot be populated with demo values on live production.

**Acceptance:** An operator can identify the day's top urgent work in one visit; every reported financial number has a definition and a drill-down or a named reconciliation source.

## A02 — Action Inbox and workload assignment (P0)

- Single prioritized queue for verification applications, booking exceptions, payment failures, suspicious accounts, disputes, expiring approvals, and incidents.
- Each item shows severity, reason, creation time, owner, last action, due date, and status.
- Operators can claim, assign, comment, escalate, pause with a reason, resolve, and reopen permitted items.
- Duplicate alerts about one root problem may be linked without deleting evidence.
- Urgent queues are visible to supervisors; escalation and aging alerts are explicit.
- **Acceptance:** No high-priority action can vanish simply because its owner changes or a browser session ends.

## A03 — Activity feed (P1)

- Chronological platform activity with scoped filters: provider approval, unusual cancellations, payout status, announcements, and operator actions.
- Operators can open relevant records; personal data appears only where appropriate.
- **Acceptance:** A team lead can reconstruct recent operational changes without reading raw application logs.

# 6. Businesses and provider operations

## B01 — Business directory (P0)

- Search/filter all registered businesses by name, username, phone (masked), category, geography, onboarding status, verification, last activity, listing status, and dispute history.
- Business detail: public profile preview, ownership, location/branches, staff counts, offered services, working-hour completeness, booking history, source breakdown, financial eligibility, trust flags, and timeline.
- Distinguish **registered**, **profile published**, **accepting bookings**, **marketplace visible**, **verified**, **temporarily restricted**, **suspended**, and **closed** as separate concepts.
- Show why a listing is not bookable, without inventing a generic 'inactive' explanation.
- Provide a safe link to the exact public profile and, when authorized, the provider-facing support context.

## B02 — Provider onboarding and verification (P0)

- Review new applications and their completeness; inspect identity/business evidence within authorized privacy boundaries.
- Flag duplicate or potentially impersonating businesses; compare submitted details and previously reviewed cases.
- Approve, reject, request additional information, or hold for specialist review with reasons and evidence references.
- Distinguish public trust badges from legally verified identity and payment-account eligibility.
- Log reviewer, date, decision, stated evidence, and notification sent; protect rejected applicants' appeal path.
- Track applicants who stall during onboarding and allow respectful follow-up.
- **Acceptance:** No unreviewed business is shown with a 'verified' badge, and an applicant can understand the decision and next step.

## B03 — Business status and enforcement (P0)

- Allowed actions: hide a listing from discovery, pause new bookings, restrict a feature, reinstate after review, and suspend/close an account according to policy.
- Show active future reservations, held funds, pending payouts, customer obligations, and unresolved cases before enforcement.
- Require reason category, written justification, effective time, customer/provider notification plan, and accountable approver.
- Never cancel all bookings automatically merely because a listing is suspended; affected bookings need an explicit handling workflow.
- **Acceptance:** Every restriction has an owner, scope, rationale, and reversible/reviewable path where policy permits.

## B04 — Locations, staff, services, and working hours oversight (P1)

- View business branches, location/category accuracy, staff roster, services, prices, durations, deposits, calendars, vacations, and exceptions.
- Support corrections only for authorized records and with audit history; normal business editing stays with the provider.
- Flag suspicious prices, duplicate services, missing address information, or impossible hours for review.
- An admin cannot silently change a confirmed customer's original price or duration by editing the service catalog.
- **Acceptance:** Support can diagnose why slots are absent, why a service cannot be booked, or why a profile is incomplete without bypassing provider autonomy.

## B05 — Provider financial and growth profile (P1)

- Summarize booking sources, first-customer commissions, customer repeat rate, payout eligibility, negative balances, featured-campaign performance, plan, and credits.
- Separate estimated commercial metrics from reconciled payment results.
- **Acceptance:** A provider complaint about fees or campaign return can be evaluated from attributable evidence.

# 7. Customers and identity

## C01 — Customer directory and account view (P0)

- Search by name, masked contact, account identifier, booking reference, and support case; show only permitted data.
- Customer profile: account status, booking timeline, cancellations, no-shows, deposits, refunds, consent state, complaints, and linked businesses when support scope permits.
- Distinguish behavioral signals from proven misconduct; do not create a single unexplained punitive score.
- Allow controlled profile correction and account-access assistance without revealing secrets or overriding authenticators.
- **Acceptance:** A support agent can understand a customer's reservation problem while seeing no unrelated private CRM notes belonging to providers.

## C02 — Account restrictions, deletion and privacy requests (P0/P1)

- Suspend abusive or compromised accounts temporarily with documented reason, review date, customer notice, and appeal route.
- Account closure and lawful deletion/anonymization requests enter a tracked privacy workflow, including assessment of transaction-record retention obligations.
- Handle duplicate accounts and contact changes via verification; no silent transfer of bookings to an unverified person.
- **Acceptance:** Personal-data requests are traceable and do not erase records required to reconcile real financial obligations.

## C03 — Customer trust history (P1)

- Display verified attendance, completed bookings, cancellations, no-shows, and disputes with dates and context.
- Allow review/correction of an incorrect no-show mark, with evidence and notification.
- Any behavioral restrictions must follow approved, published rules and allow review.
- **Acceptance:** Operators can explain the basis of a risk decision and reverse an erroneous classification without destroying the original history.

# 8. Bookings, availability, and service delivery

## D01 — Global booking explorer (P0)

- Search by booking ID, person, business, staff member, service, date, source, status, payment state, cancellation reason, and incident/case link.
- Booking detail includes original service snapshot, price breakdown, allocated staff, local date/time, source/attribution, hold history, confirmation, messages/notifications as permitted, attendance, changes, payment, refund, and settlement status.
- Status labels distinguish requested/held, awaiting payment or approval, confirmed, completed, cancelled by customer, cancelled by provider, expired, and no-show when supported by the canonical lifecycle.
- **Acceptance:** A support agent can reconstruct what the customer saw and accepted when booking.

## D02 — Booking exception actions (P0)

- Authorized operators can propose or perform policy-permitted cancellation, assisted rescheduling, assistance with attendance disputes, and notification retries.
- Before an action, show whether it affects capacity, existing fees, pending settlement, provider availability, and customer entitlements.
- Rescheduling must respect real availability and original terms or obtain explicit acceptance of changed terms.
- Avoid 'force confirm' and 'force mark paid' shortcuts; preserve original and new states in the timeline.
- **Acceptance:** Two conflicting appointments cannot be created by an admin action; every intervention produces a clear result or actionable failure.

## D03 — Calendar oversight and capacity anomalies (P1)

- Cross-business calendar visibility limited to justified operational needs; view daily/week status and unused/cancelled slots.
- Surface frequent manual blocks, excessive late cancellations, unusually long holds, impossible working hours, and suspected collisions.
- Staff calendars remain provider-controlled except for a documented support or enforcement intervention.
- **Acceptance:** Every anomaly links to a precise set of affected bookings, slots, or configuration records.

## D04 — Cancellation, no-show, and rebooking policies (P0 where payments live)

- Explain the effective policy and fee consequences applicable to each booking, including the exact policy version accepted at confirmation.
- Separate customer cancellation, provider cancellation, no-show, provider absence, and genuine service failure.
- Escalate disputed attendance or cancellation deadlines rather than allowing arbitrary penalties.
- Make the refundability of voluntary prepayment above the required deposit floor explicit, where the approved policy requires it.
- **Acceptance:** Operators cannot apply today's cancellation policy retroactively to an older confirmed booking.

# 9. Payments, refunds, payouts, and commissions

## E01 — Transaction center (P0 before real payments)

- Transaction search with payment ID, booking, account, provider, amount, method, initiation time, confirmed result, reversal, failure, and processor references.
- Distinguish funds collected, platform revenue, refundable balances, provider liabilities, and money not yet confirmed by the payment provider.
- Payment status includes pending, succeeded, failed, abandoned, timed out, refunded/partially refunded, and investigation needed, as applicable.
- Operators may investigate and request reconciliation but cannot mark money received without payment evidence.
- **Acceptance:** Every collected amount has a source, associated booking or approved non-booking charge, and auditable financial disposition.

## E02 — Refund and cancellation finance (P0 before deposits with refunds)

- Refund request screen shows payer, original payment(s), booking timeline, cancellation reason, applicable policy version, refundable components, fees, recipient, and expected outcome.
- Support may request refunds; finance authorizes subject to limits and higher-risk approval rules.
- Support partial and full refunds, multiple payment instruments where applicable, failed refund retries, and manual investigation.
- Show customer/provider notifications and final confirmation; an initiated refund is not labeled 'paid back' until confirmed.
- **Acceptance:** No refund can exceed the refundable eligible amount without a separately authorized adjustment, and retries cannot result in double refunds.

## E03 — Provider payouts and settlement (P0 before provider balances go live)

- Payout queue and provider account: identity/bank verification status, balance due, money held, scheduled transfer, processing, paid, failed, or blocked.
- Show original booking receipts, applicable platform commissions, refunds, chargebacks/adjustments, and net payable.
- Allow a controlled hold, release, retry, or exception escalation with an explicit reason and audit trail.
- Explain why a payout is blocked and what the provider must do next without revealing irrelevant sensitive bank data.
- **Acceptance:** Payout totals reconcile to qualifying underlying transactions; manual action cannot spend or transfer funds twice.

## E04 — Commissions and fee attribution (P0 once charging begins)

- Show each fee separately: customer guarantee/service fee, first-new-customer provider commission, promotional charges, subscription, paid marketing credits, and any approved adjustment.
- Provider first-customer commission is **10% on eligible first bookings attributable to Vaghty's discovery/catalog** in the current product proposal; direct-link bookings are **0% provider acquisition commission**.
- Customer fee is **3% with a 100,000 toman cap** in the current proposal, but its dependence on a deposit and the approved deposit range require canonical-policy confirmation (see Decision Register).
- Each fee line shows source/attribution evidence, price basis, rate, cap if any, exemptions, reversals, and policy version.
- Operators may dispute or correct attribution through a reviewed procedure, not a hidden checkbox.
- **Acceptance:** A finance reviewer can reproduce the explanation of every commission charged without hand-calculating from a spreadsheet.

## E05 — Financial reconciliation and exception queue (P0)

- Daily finance summary compares recorded platform events, external payment results, money in transit, confirmed payout results, refunds, and unresolved mismatches.
- Mismatches create owned exceptions with severity, amount, reason, age, and evidence.
- Adjustments, when legally and operationally permitted, require explicit correction entries and approval; never erase original entries.
- Financial data includes clear 'as of' timestamps, real vs estimated labels, and downloadable approved reports.
- **Acceptance:** An unresolved mismatch cannot be concealed in the top-line revenue figure or silently cleared.

## E06 — Tax, invoicing, and financial exports (P1; legal approval required)

- Generate/export the statements, invoices, transaction histories, and fee summaries that operations and finance require, with clear distinction between platform revenue and provider funds.
- Display tax handling according to legal/counsel-approved policy; do not assume a particular VAT rate or that deposits are platform revenue.
- **Acceptance:** Each report is reproducible for a date range and identifies the exact financial definitions applied.

# 10. Trust, safety, reviews, and moderation

## F01 — Trust & Safety case management (P0 for marketplace launch)

- Consolidated queues for suspected identity fraud, duplicate businesses, impersonation, fake bookings, aggressive cancellations, spam, review abuse, suspicious refunds, and compromised accounts.
- Case page includes subject, reporter, risk reason, supporting events, prior decisions, requested remedy, owner, and time limit.
- Allow evidence-backed warning, restriction, takedown, temporary suspension, reinstatement, or escalation; no unverifiable allegations presented as established fact.
- **Acceptance:** A high-impact enforcement action has a recorded reason, accountable reviewer, notice where appropriate, and appeals pathway.

## F02 — Reviews and reputation integrity (P1)

- Moderate reports of abusive, fake, off-topic, discriminatory, or privacy-violating content under published rules.
- Show whether a review is linked to a genuine completed booking when the reviews product exists.
- Staff cannot manufacture star ratings, testimonials, review counts, verification badges, or popularity rankings.
- **Acceptance:** Removed or restored reviews retain moderation history; reviewer privacy is maintained.

## F03 — Media, posts, highlights, and message reports (P1 tied to launch of each feature)

- Review reported portfolio images, posts, highlight collections, public bios, and messages when those user-facing features launch.
- Content actions include restrict visibility, request edit, remove, and restore after appeal; apply category-specific safety rules.
- Private messages are not freely searchable by general admins; access requires a reported case and authorized purpose.
- **Acceptance:** The moderation capability goes live before any new public content type or messaging surface is broadly opened.

## F04 — Policy appeals and fairness (P1)

- User/provider can request review of a material restriction, rejected verification, no-show classification, or content takedown.
- Appeal is reviewed by a qualified person other than the original decision-maker where feasible.
- **Acceptance:** Decision history remains complete; an overturned decision produces appropriate restoration and notifications.

# 11. Support and communications

## G01 — Support tickets and cases (P0)

- Create and manage cases linked to customers, businesses, bookings, payment events, and trust reports.
- Categorize: booking, payment, refund, payout, verification, login, safety, technical, marketing, and other.
- Priority, SLA/target response windows (to be approved), assignee, internal notes, customer-safe messages, attachments, escalations, and resolution codes.
- Allow a staff member to capture a customer's preferred communication channel, consent and communication history.
- **Acceptance:** A support case has an owner, decision trail, next action, and explainable resolution; sensitive notes do not leak into provider views.

## G02 — Conversation and outbound response (P1)

- View/respond to appropriate inbound support conversations; link a conversation to a formal case and booking.
- Use reviewed templates for common issues; preserve staff identity and a record of what was sent.
- Hide private provider/customer conversations unless opened under an authorized complaint workflow.
- **Acceptance:** The operator can distinguish a drafted response, queued delivery, delivered response, and failed response.

## G03 — Notification history and delivery diagnosis (P0/P1)

- Search booking confirmations, reminders, cancellations, refund/payout notices, verification messages, and campaign messages by authorized entity.
- Show channel, intent, delivery status, consent/eligibility, attempts, and safe retry controls.
- Transactional reminders and confirmations must not be conflated with paid marketing campaigns.
- **Acceptance:** An operator can diagnose 'I never received the reminder' without sending duplicate campaigns or exposing credentials.

# 12. Marketplace discovery, content, and growth

## H01 — Catalog and discoverability governance (P1)

- Review categories, locations, neighborhoods, listing eligibility, quality/completeness, duplicates, and search complaints.
- Manage category taxonomy and editorial information under change control.
- Disclose ranking factors at an appropriate product level and distinguish organic from paid placement.
- **Acceptance:** Search quality decisions can be inspected and do not silently convert purchased visibility into a false organic recommendation.

## H02 — Sponsored positions and visibility packages (P2)

- Configure eligible neighborhood/category campaigns, inventory caps, placement rules, billing basis, start/end times, and budget limits.
- **Activation gate:** Sponsored inventory is sellable only after real catalog-originated activity reaches an approved evidence threshold; absence of real marketplace traffic must keep the feature unavailable for sale.
- Proposed source rule: no more than **one clearly labeled sponsored result per five results**.
- Report verified impressions, visits, booking starts, confirmed bookings, attributed new customers, spend, and conversion with attribution window explicitly defined.
- Track invoices/refunds for advertising that did not deliver according to the published product promise.
- **Acceptance:** Sellers and providers never see fabricated reach, rankings, or booking attribution.

## H03 — SMS / reactivation / referral campaigns (P2)

- Segment by permitted provider/customer attributes, recency, visit history, locality, consent, and campaign eligibility.
- Campaign wizard: objective, audience preview, message copy, send date, budget/credit estimate, approvals, exclusions, and results.
- Transactional booking reminders/confirmations are separate from marketing credits. Unsubscribe/consent restrictions apply to marketing.
- Support opt-out, frequency caps, campaign suppression during incidents, and documented copy approval.
- **Acceptance:** No promotional message is delivered to an ineligible/opted-out recipient and campaign result is based on attributable events, not just send count.

## H04 — Subscription plans, credits, and entitlements (P2)

- Manage Free, professional, and multi-location plan definitions once approved; show which capabilities are included and when changes take effect.
- Track billing, trial status where offered, renewal, expiration, upgrades/downgrades, marketing-credit balances, disputes, and approved adjustments.
- The current revenue strategy favors a generous Free plan without per-seat charges; exact plan prices and limits are **not decided here**.
- **Acceptance:** Historical purchases and provider entitlements remain explainable after a plan changes; changing a plan does not silently remove active contractual benefits.

## H05 — Content management, FAQs, and help center (P1)

- Edit/approve platform-owned help articles, cancellation explanations, support contact instructions, legal notices, marketing banners, city/category landing explanations, and service announcements.
- Preview Persian/RTL and mobile experiences before publication; version content and allow rollbacks.
- **Acceptance:** Published customer-facing copy, especially fee and cancellation explanations, matches the approved operative policy.

## H06 — Geographic expansion and partnerships (P2)

- Region and neighborhood dashboard for active supply, bookable coverage, real bookings, repeat usage, complaints, and acquisition spend.
- Track verified launch readiness of neighborhoods rather than optimizing only raw provider registrations.
- Partnerships and chain accounts: contacts, multi-branch status, agreed terms, and assigned account manager when required.
- **Acceptance:** Expansion decisions can be made from coverage and booking density, not fabricated market penetration.

# 13. Analytics and executive reporting

## I01 — Metric dictionary and executive dashboards (P1)

- Define and consistently display: registered/verified/bookable businesses; monthly active providers; booking attempts/holds/confirmations/completions; cancellations/no-show rates; catalog vs direct-link acquisition; GMV; collected customer fees; platform commission; subscription/marketing revenue; refunds; provider obligations; paid settlements; support response times.
- All views support approved date range and geography filters, data freshness, and definitions.
- Distinguish recognized platform revenue from customer funds, gross service value, provider earnings, and unrealized forecasts.
- Never display proposed growth targets as actual platform performance.
- **Acceptance:** Two dashboards showing the same named metric and time window agree or explain the difference explicitly.

## I02 — Acquisition, activation, retention, and cohort reporting (P2)

- Measure supplier funnel from signup to first published service, first bookable calendar, first real booking, and continued activity.
- Customer funnel from discovery/direct link to booking, attendance, repeat booking, and churn signals.
- Evaluate performance at category, city, neighborhood, acquisition channel, and business cohort levels with privacy protections.
- **Acceptance:** Operators can distinguish first-time provider acquisition from genuinely transacting supply.

## I03 — Operational and financial health reports (P1)

- Reports for booking conflicts avoided, payment failures, refund time-to-complete, payout delay, support backlog, fraud false positives, and delivery failures.
- Drill into priority cases and annotate known incidents that affect comparisons.
- **Acceptance:** Reports show whether a corrective operational change improved outcomes without claiming unsupported causation.

## I04 — Controlled data export (P1)

- Provide approved CSV/spreadsheet exports of filtered records with data minimization and a named requester.
- Record who exported what class of data, why, when, and approximate record count; restrict highly sensitive bulk exports.
- **Acceptance:** Export never grants access beyond what the user could lawfully and operationally view.

# 14. Platform administration, policies, and reliability

## J01 — Policy and configuration center (P0 for values used by live flows)

- View effective marketplace rules: booking cutoff, temporary holds, commission attribution, fee rates and caps, deposit eligibility, cancellation/refund bands, trust penalties, payout constraints, feature eligibility, and verification conditions.
- Differentiate **read-only policy documentation**, **proposed changes**, **approved future changes**, and **active values**.
- Every financial/policy change records sponsor, reviewer, reason, effective timestamp, affected cohort, customer/provider communication, and rollback plan where safe.
- Do not allow editing past completed booking terms; active policies apply prospectively under approved transition rules.
- **Acceptance:** No production fee or cancellation rule changes without review, version record, and verification against the canonical product policy.

## J02 — Features, rollout, and incidents (P1)

- Show feature availability by environment/cohort/region if supported, including planned exposure and responsible approver.
- Controlled emergency pause for new bookings, promotions, or a payment method when required; communicate customer/provider impact.
- Incident workspace tracks status, impact, start/end, owners, updates, and follow-up actions.
- **Acceptance:** A major incident can be declared and communicated without misleading users about payment or booking outcomes.

## J03 — Staff team management and approvals (P0)

- Invite/remove employees, grant/revoke narrowly scoped roles, see active sessions, reset access securely, and manage approval responsibilities.
- Present a queue of pending elevated or dual-approval actions with expiration and complete reasoning.
- Prevent staff from approving their own high-risk requests if two-person approval is mandated.
- **Acceptance:** Terminated access can be revoked promptly and past actions remain attributed to that staff account.

## J04 — Audit history and evidence management (P0)

- Search protected audit records by actor, action, entity, decision, date, and case reference.
- Record relevant before/after meaning, reason and approval for high-risk operations without exposing secrets.
- Do not permit deletion/editing of audit records through the admin UI; access to audit data is itself controlled.
- **Acceptance:** A reviewer can answer who approved a refund or suspension and on what evidence.

## J05 — System and integration status (P1)

- Human-readable status of booking operations, authentication, payment processor, SMS/notifications, storage, and other production dependencies.
- Display incident notices, degraded performance, last verified successful processing, and links to relevant operator procedures.
- Status and controls must be backed by real operational evidence; avoid a fake 'all systems healthy' indicator.
- **Acceptance:** Non-engineering operations can identify a known external outage and route affected support cases appropriately.

## J06 — Privacy, compliance, and retention governance (P1)

- Tracked requests for access, correction, export, deletion, consent withdrawal, and legal preservation of records.
- Explicit retention/access policies for identity evidence, private messages, financial histories, staff actions, and uploaded media.
- Staff only see lawful/authorized data and must record special-access reasons. Final privacy/tax/legal constraints require qualified local counsel.
- **Acceptance:** Personal records can be handled consistently without losing mandatory operational/financial traceability.

## J07 — AI-assisted operator workbench (P3, optional)

- Optional assistant can summarize a case, propose an explanation, draft a response, or suggest relevant procedure from already-authorized records.
- It must never independently approve verification, suspend accounts, alter bookings, initiate refunds, or change fee policy.
- Every suggestion is clearly labeled, reviewable, and grounded in source records; privacy and inference-locality requirements must be resolved before enabling it.
- **Acceptance:** A human can review all underlying facts and choose whether to execute a permitted action.

# 15. End-to-end operator journeys and acceptance scenarios

## W01 — New business verification

**Trigger:** A provider submits a profile for approval.  
**Journey:** Verification queue → inspect profile/evidence → check duplicates and eligibility → approve, request more information, or decline → record rationale → notify applicant → display correct trust/marketplace status.  
**Success:** The public badge and booking eligibility match the approved decision; the applicant has an understandable status and appeal route.

## W02 — Customer double-booking complaint

**Trigger:** A customer reports two bookings in the same slot.  
**Journey:** Open ticket → inspect both reservations, hold/confirmation chronology and provider calendar → identify authorized remedy → offer alternatives or policy-approved cancellation → communicate outcome → review incident root cause.  
**Success:** No additional collision is created, no payment state is forged, and all affected people receive accurate information.

## W03 — Customer cancellation with deposit

**Trigger:** A customer cancels a paid appointment.  
**Journey:** Retrieve original accepted policy → calculate affected amounts from actual booked terms → explain refund and provider share → obtain required approval → execute and verify result → notify parties → reconcile.  
**Success:** Customer sees the correct returned amount and status, provider is not over/underpaid, and accounting remains balanced.

## W04 — Failed provider payout

**Trigger:** An expected transfer fails or exceeds the acceptable processing window.  
**Journey:** Identify provider and settlement item → validate financial/identity status → distinguish transfer failure from unverified payment → create incident/finance exception → correct approved issue or reattempt safely → communicate confirmed outcome.  
**Success:** Duplicate payout is prevented and provider can see a precise explanation of delay.

## W05 — Reported fake review or portfolio image

**Trigger:** Customer/provider reports content.  
**Journey:** Intake with cited content → assess policy/evidence → decide warning/removal/reinstatement → communicate outcome → allow appeal and preserve audit.  
**Success:** Report is acted upon fairly without revealing private identities or fabricating reputation metrics.

## W06 — Suspicious repeat no-shows

**Trigger:** Automated detection or provider report identifies a pattern.  
**Journey:** Inspect verified attendance history, booking context and possible provider mistakes → request additional evidence if needed → apply proportional action → notify and offer review.  
**Success:** No customer is permanently punished on the basis of a non-explainable score or a single unverified report.

## W07 — Local sponsored placement launch

**Trigger:** Growth requests a new neighborhood campaign.  
**Journey:** Check real qualifying catalog activity → verify sponsor slot capacity and labeling → approve product/budget → publish → monitor attributable confirmed bookings and spend → settle disputes.  
**Success:** No sale without real qualifying inventory/traffic; paid results remain explicitly sponsored.

## W08 — Fee policy change

**Trigger:** Founder proposes changing a capped customer fee for inflation.  
**Journey:** Draft proposal → impact simulation/affected bookings → finance/legal review → signoff → notify appropriate users → schedule future-effective version → verify new booking quotes only.  
**Success:** Historical reservations stay under original accepted terms and the new version is traceable.

## W09 — Privacy or account deletion request

**Trigger:** User requests removal/correction of personal data.  
**Journey:** Verify requester → classify data and legal constraints → fulfill permissible change/redaction → retain required transaction evidence → notify and record outcome.  
**Success:** User rights and retention obligations are both handled transparently.

## W10 — Service outage during booking or payment

**Trigger:** Unusually high failures or external payment disruption.  
**Journey:** Alert → classify severity → pause affected unsafe actions if authorized → identify impacted bookings/payments → communicate uncertainty accurately → resume after verified recovery → reconcile and document postmortem.  
**Success:** Operators never tell customers that an unconfirmed payment or booking succeeded.

# 16. Cross-module data definitions and business invariants

**Mandatory conceptual definitions**
- **Registered business:** An account/business record exists; not necessarily approved, published, or bookable.
- **Verified business:** Meets the approved verification requirements; separate from financial payout eligibility.
- **Bookable business:** Has a published allowed listing and genuinely available capacity.
- **Confirmed booking:** The canonical booking engine has established a valid commitment; a temporary hold is not a confirmation.
- **Booking GMV:** Gross service value of qualifying booking transactions. Explicitly identify whether cancelled, unpaid, or offline-completed bookings are included in each report.
- **Collected cash:** Payment processor-confirmed receipts; not the same as gross service value.
- **Platform revenue:** Eligible earned platform fees and other recognized revenue; not customer deposits held for providers.
- **Provider liability:** Funds owed to a provider, after substantiated deductions/refunds.
- **First-customer attribution:** Defined by the accepted provenance/eligibility rules for the customer/business pair; not something an operator can assign arbitrarily.
- **No-show:** A policy-defined attendance outcome supported by evidence; not merely a late arrival.
- **Real-time status:** A verified state with meaningful timestamp and no misleading freshness claim.

**Invariants the product must preserve**
- One capacity cannot be simultaneously sold twice due to an admin intervention.
- Booking terms presented/accepted at confirmation can be reconstructed later.
- Provider fees and customer fees are individually explainable, capped where policy requires, and historically versioned.
- A refund or payout is 'completed' only when independently confirmed.
- Customer/provider funds are not automatically treated as Vaghty income.
- Marketplace moderation, staff access, sensitive exports, and monetary exceptions are auditable.
- Marketing communications require appropriate eligibility and consent; transactional messages remain separate.
- A financial adjustment corrects through a visible event, not by rewriting the original record.

# 17. Non-functional product requirements (behavior, not implementation)

| Theme | Requirement | Priority |
|---|---|---|
| Security | Strong staff authentication; least-privilege roles; sensitive-action reauthentication | P0 |
| Safety | Confirmation, reason entry, and review for high-impact changes | P0 |
| Reliability | No misleading success state during payment or booking uncertainty | P0 |
| Traceability | Permanent decision and financial-action evidence | P0 |
| Privacy | Mask data by default; restrict private CRM notes and messages | P0 |
| Accessibility | Keyboard use, readable focus, contrast, labels, assistive technology support | P0 |
| Localization | Persian RTL, Jalali, Tehran timezone, toman display; precise rial records | P0 |
| Search | Fast, consistent navigation between linked cases and entities | P0 |
| Observability | Clear service/data freshness and failure states | P1 |
| Performance | Operational lists remain responsive under realistic data sizes | P1 |
| Export governance | Approved, minimized, logged exports | P1 |
| Recoverability | Safe handling of retries, interrupted sessions, and duplicate submissions | P0 |

**Proposed operating targets (to ratify):** Urgent queue ownership and response windows, provider verification turnaround, refund completion target, payout exception response target, uptime/performance budgets, and export retention periods. This PRD intentionally does not invent numeric SLAs before business approval.

# 18. Release plan and dependencies

## Release 0 — Foundation and restricted read-only visibility

**Goal:** Securely establish the admin surface and validate trustworthy read access.

**Scope:** Staff identities/roles; stronger authentication and step-up; brand shell; universal search; business/customer/booking read views; audit; basic operations overview and Action Inbox. Payment controls are absent until the money engine exists.

**Go/no-go:** No unauthorized records visible; staff actions attributable; private identities protected; dashboards show real or explicitly unavailable metrics.

## Release 1 — Live marketplace operations

**Goal:** Operate actual provider onboarding, bookings, incidents, and customer support safely.

**Scope:** Verification queue; business visibility and suspension controls; booking search and permitted interventions; support cases; notifications status; risk intake; approved policy display; moderation required by any shipped public content feature.

**Go/no-go:** Verification and booking escalations are traceable; affected people notified; capacity never bypassed; role boundaries tested.

## Release 2 — Money-ready administration

**Goal:** Support deposits, fee collection, refunds, and payouts **only when the respective backend financial capabilities and policies are production-ready**.

**Scope:** Payment inquiry; commission explanation; refund workflow; payout exception queue; reconciliation; financial approval safeguards; audited finance reports.

**Go/no-go:** End-to-end successful and failed payment/refund/payout outcomes proven; amounts reconcile; no double refunds/transfers; customer-facing obligations fulfilled. This release is a **launch blocker for any financial use case that depends on it**, not an optional enhancement.

## Release 3 — Growth and marketplace quality

**Goal:** Improve conversion, repeat booking, listing quality, and operational measurement.

**Scope:** Reviews/media moderation as their user-facing features launch; verified ranking/visibility; campaigns with consent controls; subscriptions/credits as those products launch; funnel/cohort reporting; help center and policies.

**Go/no-go:** Sponsored placements are honest and verifiable, marketing permissions work, and metric definitions are documented.

## Release 4 — Scaled operations and intelligent assistance

**Goal:** Support a larger team and marketplace while reducing repetitive manual work.

**Scope:** Advanced approval workflows, multi-branch partnerships, complex incident analysis, deeper cohorts, optional evidence-grounded AI case assistance after privacy/locality review.

**Go/no-go:** Process ownership, authorization, auditability, and data quality remain intact as workflows scale.

# 19. Product acceptance and QA checklist

**Every feature is done only when the following are true:**

- Intended operator and business outcome are documented.
- Authorized and unauthorized user experiences are both tested.
- Loading, empty, invalid, partial, failure, retry, and already-completed states are coherent.
- Every consequential action explains effects before confirmation and produces verifiable feedback.
- Related customer/provider-facing consequences are communicated accurately.
- Audit/evidence requirements for the action are met.
- Appropriate Persian labels, RTL alignment, Jalali dates, timezone, and monetary units are used.
- The feature uses real data or a clear no-data state; never disguised placeholders.
- Case and financial actions are traceable across linked records.
- Existing bookings, entitlements, deposits, and contractual terms remain protected.
- Documentation is sufficient for an operator to perform the job and for QA agents to validate acceptance.

**Illustrative negative cases to test:** Unauthorized refund; wrong account linked to payout; bulk action with mixed eligibility; duplicate submit during delay; customer fee past cap; missing verified payment callback; provider suspension with future bookings; invalid bank ownership; two-person approval requested by same approver; SMS sent without consent; masked-field reveal without case justification; rescheduling into occupied capacity; historical cancellation policy edited after booking; suspicious false-positive no-show; reporting outage misrepresented as zero revenue.

# 20. Decision register — matters that require founder/policy sign-off

| ID | Decision | Current evidence / disagreement | Required before |
|---|---|---|---|
| DR-01 | Deposit floor | Earlier revenue-model draft states platform minimum **30%**; the later September product proposal and backend ADR-0001 allow **0–100% per service**, including zero. | Charging deposits and editing fee controls |
| DR-02 | 3% customer fee eligibility | Earlier revenue draft presents broadly recurring 3%; later product proposal and backend ADR-0002 say **no deposit → no guarantee fee**. | Quote/payment display |
| DR-03 | Cancellation schedule | Earlier revenue file proposes a four-step policy but explicitly calls cancellation a decision gap; effective canonical policy and version must be verified. | Real refunds, cancellation finance |
| DR-04 | Refund implementation timing | Historical September Telegram MVP plan said no refunds in that limited MVP; real-money web product must define a lawful, operational refund/exception path before applicable charges. | Real-money launch |
| DR-05 | Authority hierarchy | Product proposal points to `docs/backend/00-CANON.md` as normative; that document was referenced but **not supplied here**. Agents must read it and bring contradictions for approval. | Any financial/policy-changing work |
| DR-06 | Fee cap and adjustments | Current proposal uses 3% capped at 100,000 toman, subject to the canonical policy and tax-inclusive display rules. | Fee configuration |
| DR-07 | Verification policy | Evidence list, eligibility, approval standard, renewal frequency, and badge meaning are not finalized in supplied files. | Verification enforcement |
| DR-08 | Admin authority and approvals | Establish refund thresholds, super-admin restrictions, mandatory two-person categories, and escalation/incident authority. | Staff go-live |
| DR-09 | Payout policy and legal structure | Exact hold windows, payout timing, dispute obligations, financial custody, and tax treatment require business/legal sign-off. | Provider payouts |
| DR-10 | Marketplace promotion gates | Revenue strategy requires real catalog traction and sponsored-result density limit; exact qualifying volume, attribution window, and prices remain open. | Paid placement sales |
| DR-11 | Plan catalog | Free/Professional/Chain model is proposed, but prices, entitlements, trial terms, and promotional credit rules remain open. | Subscription launch |
| DR-12 | Messaging/social release | Provider/customer chats, business-to-business communication, portfolio posts and stories are proposed, not verified as fully launched; moderation must be coupled to release. | Related moderation tools |
| DR-13 | Privacy and retention | Define permitted disclosure, retention, consent, incident response, and local legal requirements with counsel. | Sensitive staff workflows |
| DR-14 | AI assistant locality | Historical backend decisions note unresolved restrictions around where personal messages may be sent for inference. AI workbench stays off until approved. | AI workbench |
| DR-15 | Geography and service categories | Approve starting cities/categories and expansion permissions rather than precreating an unsupported national launch. | Marketplace/go-to-market tools |
| DR-16 | Operational targets | Approve queue severity definitions, SLAs, support coverage, verification turnaround, and payout/refund escalation timing. | Team operating procedures |

**Conflict resolution rule:** The admin product must not select a policy based on whichever document sounds more plausible. Obtain and verify the canonical rules, document any change in the decision register, and update UI wording and acceptance criteria accordingly.

# 21. Product handoff contract for AI implementation agents

The product team delegates **technical implementation choices** while keeping product behavior and policy controlled by this PRD.

**Agent obligations**
1. Read this PRD, the Vaghty design system, provider experience, current Go repository, maintained API specification, and the referenced canonical policy before implementation.
2. Build one complete user journey/epic at a time. Report which PRD IDs are covered, which remain blocked, and why.
3. Respect the selected **Refine + shadcn/ui** admin foundation while preserving Vaghty's branding and RTL conventions.
4. Reuse existing backend business behavior. Never create parallel rules for booking capacity, money, eligibility, or trust solely in the admin UI.
5. Seek a documented founder decision for policy gaps; do not implement arbitrary money or suspension defaults.
6. When underlying backend work is missing, expose a transparent unavailable state and record the dependency; never fabricate successful finance operations.
7. Ship operator-facing confirmation, exceptions, evidence, and audit behavior with each sensitive action—not as later polish.
8. Validate every role, denied action, monetary edge case, and negative test described in the corresponding epic.
9. Preserve an accurate, evolving feature register: designed / in progress / integrated / verified / released; do not equate a visual page with a functioning feature.
10. Produce concise operator guides and product-level acceptance evidence for each release.

**Suggested deliverables from agents per epic:** workflow demonstration, tested role/permission map, real-state screenshots for Persian RTL, acceptance matrix, linked backend dependencies, known risks, and release readiness decision. Technical documents, code and architecture can be authored separately by the agents.

# 22. Source basis and traceability

This PRD blends **source-derived Vaghty policy/product direction** with **proposed operational requirements**. Not every item is specified by an existing source: the PRD's staff roles, approval workflows, queue design, moderation tooling, incident flows and release stages are deliberate product proposals for approval.

| Source | How it informed this PRD | Authority / limitation |
|---|---|---|
| `proposal.md` (25 Sep 2026) | Target customer/provider flows, booking, discovery, deposit/commission interpretation, messaging and expansion direction | Explicitly points to the separate CANON source for rules |
| `سند-مدل-درآمدی-Vaghty.md` | Revenue lines, fee model, refunds/cancellation proposals, subscriptions, promotions, SMS and financial blind spots | Contains earlier recommendations and open decisions; not all final |
| `vaghty-design-system.html` | Persian RTL, visual brand system, operational status tokens, controls, layouts and language rules | Visual/interaction reference, not security/financial policy |
| `vaghty-provider.html` | Provider-oriented calendar, service, CRM, payout, growth and support context | UI prototype; examples are not production transactions |
| Connected private `vaghty/go` repository README, migration/module list and 12 Sep decision document | Current/previous implementation state; Go services; admin realm safeguards; accepted ADRs on optional deposits and fee eligibility | Repository state inspected at time of PRD drafting; not a promise of current production behavior |
| `docs/backend/00-CANON.md` and referenced backend chapters | Named as authoritative in `proposal.md` | **Referenced but not available in supplied files; must be reviewed before policy implementation** |

---

**PRD end state:** Vaghty Admin is complete when authorized employees can investigate and safely resolve platform issues, govern marketplace behavior, reconcile genuine money movements, improve real marketplace outcomes, and prove every consequential action—without exposing unrelated private data or contradicting the policies customers and providers accepted.
