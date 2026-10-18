# Vaghty barber marketing context

Last updated: 2026-10-17. Sources: [current v1.0 contract](../docs/v1.0/contract.md),
[free-wallet/SMS policy](../docs/free-wallet-sms.md),
[frontend implementation](../docs/frontend-refinement-implementation.md) and the
founder brief. This replaces September fee and absent-feature claims. No customer
research, production launch or live vendor success is claimed.

## Product overview

One-liner: Persian-first appointment management and bookable profiles for an
independent barber. What it does: the owner publishes services, prices, durations,
working hours and portfolio, then manages clients and appointments. Customers use
a public profile to choose services and a time, with an independent customer login.
Product category: online appointment and client management; an online PWA.
Business model: free core tools and optional paid promotional SMS credits under
`free-wallet-v1`. Wallet, booking and SMS implementations exist; enabling real
collection, refunds, payouts, identity checks and promotional delivery requires
the separate acceptance gates in the current policy.

## Target audience and personas

Target companies: independent Iranian barbers and local businesses operating one
scheduling resource. The owner is the decision-maker, daily user and potential
SMS-credit buyer, usually using a phone between customers. The customer is the
secondary persona and cares about clear prices, availability and a definite receipt.
Primary use case: publish a service and booking link, manage the working day, and
record actual receipts. Jobs to be done: reduce manual coordination, avoid slot
conflicts, and make the next visit easier. Staff calendars, delegated roles,
branches and multiple concurrent resources are outside v1.0.

## Problems and pain points

Core problem hypotheses from the brief: repeated scheduling messages, interrupted
work, overlapping appointments, unclear prices and scattered client information.
Existing habits may fall short when a portfolio and appointment book are separate.
The possible cost is coordination time and missed visits; neither financial impact
nor emotional tension has been measured. Do not promise fewer no-shows or more income.

## Competitive landscape

Direct competitors have not been researched. Secondary alternatives are Instagram
portfolios, messenger DMs, telephone and paper appointment books. Do not claim a
competitor lacks a feature or that Vaghty performs better without evidence.

## Differentiation

Intended differentiators: a familiar public portfolio connected to priced services
and calendar-aware booking, plus a Persian RTL daily workflow. The product works
differently from a disconnected portfolio and paper diary by using a direct booking
link. Why customers choose it remains a hypothesis until observed in the pilot.

## Objections and anti-personas

Possible objections and responses, rather than verified sales feedback:

- Complexity: demonstrate one service-to-slot flow and daily appointment handling.
- Hidden costs: explain free core tools and the exact optional SMS-credit cost.
- Existing clients: show client management and the shareable booking link.

Anti-personas: businesses needing multi-staff scheduling, branch permissions,
payroll, inventory, full salon accounting or chat in this release.

## Switching dynamics

Push: repeated coordination and conflicting appointment records are brief-based
hypotheses. Pull: one profile, booking link and daily calendar. Habit: the existing
phone, paper and messenger workflow. Anxiety: complicated setup, hidden fees or
losing access to client information. Validate these in the pilot before presenting
them as customer findings.

## Customer language

No verified verbatim interviews are available. Founder language includes services,
price, duration, deposit, calendar, clients, posts and stories. Words to use:
نوبت، بیعانه، خدمات، نمونه‌کار، مشتری، تقویم، نوبت بعدی، برنامهٔ امروز، دریافتی ثبت‌شده.
Words to avoid: enterprise jargon, unsupported guarantees, instant payout promises
and claims that scheduled value is collected income. A deposit is part of the
service price; it is not an extra booking charge.

## Brand voice

Tone: warm, direct, respectful conversational Persian. Style: brief headlines and
plain, concrete body copy. Personality: calm, helpful and clear. Describe the next
action and actual state; an unknown payment outcome must remain unknown in copy.
Do not call a disconnected screen live or confuse browser views with people.

## Style guide

Grammar and formatting: Persian digits, RTL text and clear unit labels; isolate
phone, IBAN and references in LTR. Toman is the display/input unit with exact
integer-Rial API values. Use local Vazirmatn body and Lalezar headings with the
existing Fire accent and smoke neutrals. Capitalization follows product names
such as Vaghty and PWA; avoid English terminology when familiar Persian is clearer.

## Proof points

No customer counts, measured conversion lifts, testimonials, ratings or revenue
metrics are available for marketing. Existing implementation and fixture checks
support engineering claims only; they do not prove real handset delivery, payment
settlement, bank payouts or public availability. Interactive landing samples must
remain explicitly fictional. Never present a mock/manual receipt as wallet funds
or a successful bank transaction.

## Business model and financial language

`free-wallet-v1`: no commission, booking fee or customer penalty. Core tools are
free. Per-service deposits can be zero; prepayment is part of the service price.
Customer wallet use and remaining-balance payments require explicit approval.
Cancellation accounting follows the current policy without customer penalties.
Historical transaction/quote snapshots stay unchanged; old quotes cannot create
new bookings. Do not restore old acquisition commission, guarantee fees,
direct-link fee exemptions or cancellation-penalty marketing.

Optional promotional SMS credits cost 1,000 toman per segment per recipient.
The business name and required footer count toward the final segment estimate.
Existing clients are not implicitly opted in. Acceptance and delivery differ;
an accepted but undelivered promotional message remains charged. Transactional
booking notices/reminders are a separate v1.0 reliability gate, not a promise
established by the promotional adapter. Do not promise instant bank payouts.

## Content and SEO

Target keywords: رزرو آنلاین آرایشگاه، نوبت‌دهی آرایشگاه، مدیریت نوبت آرایشگر.
Internal link destinations are `/landing/`, provider entry `/login/` and published
profiles at `/business/@username`; customer booking uses `/booking/` with its
independent login. Describe implemented booking and money flows subject to their
release gates. Do not reuse the old claim that public login or payment code is
absent, or imply that code existence means live merchant acceptance has passed.
Navigation emphasizes Today, Calendar, Clients and My page; the inbox does not
imply chat. Pinning, paid ranking and advanced loyalty remain outside this release.

## Goals

Business goal: reliable daily use by a small owner-operated launch cohort, with
release gates defined in the [v1.0 plan](../docs/v1.0/README.md).
Conversion actions: complete provider setup, publish a profile, share its link,
and complete a supported booking journey. Home prioritizes handling the next
appointment; permission prompts explain one practical benefit and stay optional.
No measured conversion baseline, launch date or observed pilot outcome is claimed.
Retention depends on useful, reliable task completion; do not treat time on page
as proof of success.

## Approved GTM extension — 2026-10-18

The [GTM programme](../docs/gtm-v1/README.md) records the founder-approved launch
strategy and current implementation evidence. It extends this context without
changing the free-wallet-v1 policy. The first cohort is independent Tehran barbers,
5→20→100, readiness-led and organic initially. Teams and customer live chat remain
later phases; Professional/Enterprise are explicit roadmap previews with reversible
interest registration, not purchasable plans. Free username.vaghty.com sites are
implemented behind a configuration switch and still require real DNS/TLS acceptance.
Legacy /business/@username links remain. CRM history/private notes and business
reports are now implemented; use local verification and external gates precisely.

The competitor scan in the GTM README supersedes the earlier 'not researched'
statement: it covers public positioning/pages, not hands-on competitive validation.
No customer research or live commercial outcomes were added. The positioning is
«نوبت‌ها آنلاین. اختیار کار دست تو.» with «ساخت صفحهٔ رایگان» as the acquisition CTA.
Portfolio language is «نمونه‌کار»; reports distinguish recorded receipts from
profit/cashflow. Promotional SMS remains a separate intentional paid operation.
