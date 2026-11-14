# Current standalone product contract

> Relaunch note (14 November 2026): the founder’s new Basic/referral product
> direction supersedes free-publication terms for the upcoming release. See
> [relaunch decisions](../relaunch-v2/decisions.md). The history below and existing
> money/booking protections remain intact; this note does not activate sales.

Recorded 2026-10-17 for V1-01 against `ef1de56a61db6e9f7ae8ac80c53554389b691e98`.
This is the local entry point for scope and decisions; completion lives in
[state.json](state.json), with task-specific [evidence](evidence/).

## Authority and supported people

Direct founder instructions take precedence. [Free wallets and SMS](../free-wallet-sms.md)
defines the commercial policy: `free-wallet-v1`, no commission, booking fee or
customer penalty. Core scheduling is free; optional promotional SMS credits cost
1,000 Toman per segment per recipient. Merchant/bank fees are platform expenses,
not a new customer charge. Preserve historical quotes, transactions and receipts;
old-policy quotes cannot authorize new bookings.

Each business has one owner, one location and one scheduling resource. A provider
owns its workspace, CRM clients and appointments. A customer authenticates in an
independent realm and owns bookings/wallet operations. A CRM phone entry is not
a customer login or marketing consent. Restricted operators inspect, reconcile
and recover obligations under host access controls; the broader audited support
model still needs V1-22. Multi-staff, chains, chat/AI, payroll, inventory, public
partner APIs and paid ranking are outside v1.0.

## Capability map

| Capability | Implementation at this baseline | Outstanding acceptance / owner |
| --- | --- | --- |
| OTP, realm sessions, account editing | Go/PostgreSQL, Kavenegar adapter, opaque cookies | Consenting handset and HTTPS evidence; operator, V1-26/23 |
| Setup, publication, services, hours, closures, CRM, media | Provider UI/API and static public profile | Search/history/recovery and accessibility gaps; engineering, V1-11–14/25/32 |
| Booking, holds, server quotes, manual lifecycle, receipts | Tenant-scoped DB operations; five-minute holds, ten-minute quotes | Paid-cancellation visibility and atomic customer moves; engineering, V1-03/16 |
| Wallets, cancellation accounting, payments/refunds | Integer-Rial journal/source lots, original-source refund adapter | Vendor certification and statement reconciliation; finance operator, V1-21/23 |
| Provider earnings, KYC and withdrawal | Separate finance encryption, fresh-auth requirement, partial payout accounting | Step-up UX, certification, audited recovery; engineering/operator, V1-15/22/23 |
| Consent and promotional SMS credits/campaigns | Explicit consent, exact segment preview, durable recipient recovery | Admission/recovery separation, history and live delivery; engineering/operator, V1-04/24/23 |
| Inbox and realtime invalidation | Persistent notices, SSE with fetch fallback | Transactional SMS/reminders absent; V1-18/19. Remote push is optional/off pending V1-20 |
| PWA and operations | Static export/offline fallback, basic readiness, backup/release scripts | Real SW/device, hardened hosting, alerts, restore, capacity and cohort proof; V1-06–10/33/35–39 |
| Measurement/privacy | Profile-view counts and domain records | Event pipeline, governed reports, retention/export/deletion; product/engineering, V1-27–30 |

Implemented adapters and deterministic fixtures are not live vendor proof. All
money/promo activation switches default off. Disabling new sales must retain
credentials and inquiry for existing obligations; campaign recovery still has
a known gap tracked by V1-04. Use [verification contracts](verification.md) to
distinguish real DB, browser fixtures, CI, device, vendor and production evidence.

## Fixed engineering rules

- Money uses integer Rial; JSON money is a string. UI Toman conversion is exact.
  Manual/mock receipts create no wallet credit or online earnings. No automatic
  debit for a remaining balance: the customer explicitly approves it.
- PostgreSQL is authoritative. Preserve exclusion constraints, immutable balanced
  transfers, original funding allocations, scoped idempotency and version checks.
  Unknown remote outcomes require inquiry with the original identity.
- Enforce tenant/owner and realm on reads and writes. Never cache private API,
  auth, KYC or financial data in localStorage or the PWA. Keep auth and finance
  keys stable, separate and independently recoverable. Never print secrets.
- Never edit applied migrations, especially 012. Add compatible migrations.
  Preserve session advisory locks; no transaction-mode pooler underneath them.
- Keep Next.js static export and same-origin Go APIs, Persian RTL, Tehran dates,
  Saturday-first calendars, local fonts, 44px targets and reduced motion.
- Agents do not start frontend/backend servers. Use non-server checks, built
  export fixtures or user-owned services. Do not deploy, send messages or move
  live money without authorization for the specific action.

## Decisions and external inputs

Role owners below are accountable for the next input; a named individual is
required before the corresponding live gate. No new commercial rule is implied.

| Topic | Recorded decision / open input | Accountable owner | Gate |
| --- | --- | --- | --- |
| Rescheduling | Same business/services, before start, preserve agreed price and held funding; atomic conflict keeps the original slot. No cancel/rebook workaround or new fee | Engineering; founder for any service/price expansion | V1-16 |
| Attendance and receipt correction | No invented penalty/debit. Use immutable correction evidence and compensating records. No-show cutoff, prepaid-fund disposition and appeal procedure remain undecided; do not add a terminal no-show transition yet | Founder/product with finance operator | V1-17 policy subcard |
| Disputes | No arbitrary wallet SQL, payout reversal or automatic clawback. Define eligibility, freeze/release permissions and maximum hold duration before implementing disputed-fund actions; existing obligations stay recoverable | Founder/product and finance operator | V1-22 policy, V1-23 live money |
| Retention/privacy | Analytics/log TTLs in [tracking](tracking.md) are proposals. Controller, lawful retention, subject verification, deletion exceptions and backup reapplication require approval; never erase financial obligations to meet an analytics TTL | Founder/privacy owner with finance operator | V1-27 pre-live privacy subgate |
| Launch cohort | Begin with consenting owner-operated pilot shops; 100 shops/10,000 customers and 1,000-shop expansion are planning envelopes, not capacity claims. Enrollment count, named support/on-call and explicit money activation require operator/founder release record | Founder and release operator | V1-38/39; real-data policy before enrollment |
| Hosting/recovery | Separate staging/production, actual domain/provider/region/budget, off-host backup destination, independent keys and named recovery owner still required | Founder and infrastructure operator | V1-07/10; public launch requires topology and restore evidence |
| Vendor capabilities | Approved OTP/transactional/promo purposes, merchant refund units, fees, KYC/payout capabilities and consenting parties must be evidenced | Finance/SMS operator and vendor | V1-19/23 |

These are task-local blockers: continue unrelated dependency-ready cards.
Historical `plan.md`, `proposal.md`, the October 2 booking plan, October 8
readiness report and parent CANON preserve provenance; they are not current
commercial instructions or proof of missing/present functionality.

## Contract inventory boundary

The baseline OpenAPI has 78 operations across 68 paths, matching registrations:
auth 12, booking 6, shop 18, media 9, notifications 7, money/campaign 24 and
health/readiness 2. `node scripts/contracts.mjs --check` checks generated type
freshness and operation IDs, but does not demonstrate complete wire schemas or
authorization. Eleven JSON-result operations omit success content schemas;
payment return declares a generic 200 while its handler redirects with 303.
These remain contract gaps for owning implementation cards. V1-01 evidence records the route comparison;
new endpoints and schema changes belong to their implementing task, with
generated types updated together. No parent workspace files are required to
determine scope, commercial policy or the task execution protocol.

## GTM extension, 2026-10-18

Current additions are tracked separately in [GTM state](../gtm-v1/state.json):
optional tenant sites, private customer note/history, service-cohort reports,
share/QR starter kit, marketing/pricing/help and reversible plan interest. The
implemented API inventory is now 84 operations; six new provider operations
(client detail/history/note, business report, interest read/write) are included
in the security route matrix: 63 private routes, 36 mutations. The baseline counts
above retain their historical meaning. Automatic profile-view collection has
been disabled; the optional first-party collector and governed marketing report
are not yet implemented. GTM fixtures do not close existing production gates.
