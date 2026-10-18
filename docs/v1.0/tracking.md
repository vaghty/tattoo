# First-party event, consent and attribution contract

V1-28 contract, recorded 2026-10-17. This defines future V1-29 collection and
V1-30 reporting; it installs no collector, cookie, endpoint, analytics SDK,
tracking tag or report job. The existing `profile_views` table counts
business/day/browser-token observations, not identified people. Domain records
remain the source of booking, money and promotional-SMS truth.

2026-10-18 GTM implementation: the legacy
`POST /v1/public/business/{id}/view` is now a no-store 204 compatibility response
with no database write or new identifier; an existing legacy visitor cookie is
expired if sent. The public profile no longer calls it, and the home view-count
card was removed. Historical data/schema remain unchanged. Optional collection
stays disabled until V1-27/29; this does not install the future collector or
certify production consent controls. Tests are recorded in docs/gtm-v1/evidence.

The [current product contract](contract.md) and [free-wallet policy](../free-wallet-sms.md)
remain authoritative. Analytics cannot introduce fees, penalties or a new use of
personal data. All real-data analytics activation remains blocked on the V1-27
privacy subgate: accountable controller, clear Persian notice, purposes/access,
subject rights, consent withdrawal and retention review. This contract can be
verified using synthetic examples independently of that external gate.

## Selected path and artifacts

Use a small first-party Go/PostgreSQL path with strict allowlisted events,
transactional domain outcomes and aggregate read-only reports. No third-party SDK
is required. Collection failure must never block login, booking, payment or opt-out.

| Artifact | Contract |
| --- | --- |
| [Browser event schema](analytics/browser-event.schema.json) | Nine exact intent/error names, fixed route enum and event-specific closed properties |
| [Consent/session schema](analytics/consent-session.schema.json) | Unknown/denied/withdrawn has no analytics identifier, attribution or events |
| [Browser batch schema](analytics/browser-batch.schema.json) | Granted state only, 1–20 events; separate semantic/byte checks below |
| [Domain transition schema](analytics/domain-transition.schema.json) | Twenty server-only operational outcomes; never accepted through the browser collector |
| [Event catalogue](analytics/event-catalogue.json) | Purpose, origin, dedupe and explicitly deferred event names |
| [Attribution touch schema](analytics/attribution-touch.schema.json) | Exact registered campaign/source/medium/content tuple; no arbitrary UTM text |
| [Campaign registry](analytics/campaign-registry.json) | Operator-owned draft allowlist, activation off, no invented spend or launch dates |
| [KPI dictionary](analytics/kpi-map.json) | Twenty-two definitions with exact source, numerator, denominator, purpose, dedupe, window and owner |
| [Measurement policy](analytics/measurement-policy.json) | Engineering defaults, purpose separation and named role owners; privacy approval pending |
| [OpenAPI draft](analytics/openapi.draft.json) | Explicitly unimplemented design, isolated from implemented `api/openapi.json` |

The draft URI is not a live API. Do not merge it into implemented OpenAPI or
advertise a working endpoint before V1-29 implements and verifies it. Schema IDs
use `.invalid` solely for offline reference resolution; they are not deployed
schema hosts. The validation script resolves all references locally.

## Four purposes, separate permission

| Purpose | Source and access | Effect of optional analytics denial |
| --- | --- | --- |
| Necessary product operations | Tenant/realm-scoped appointments, clients, identity and support records | Product works; no copy into optional browser analytics or reconstructed marketing identity |
| Finance and reliability | Immutable ledger, restricted reconciliation and redacted operational telemetry | Obligations/recovery continue under their independently approved purposes; no browser-reported financial truth |
| Optional product/acquisition analysis | Consented random first-party identifier and closed browser events | No identifier creation/read, no events, no attribution, no queue or cookieless/modelled ping |
| Promotional SMS | Existing business/phone-specific explicit permission and authoritative unsubscribe | Independent of browser analytics; CRM entry and analytics permission never grant promotional consent |

The consent schema is a **contract for synthetic state**, not a consent service or
proof that an actual person granted permission. V1-29 must verify current trusted
consent before accepting a batch; a browser's `optional_analytics='granted'`
assertion cannot authorize processing by itself. Unknown defaults to denied.
Withdrawn permission immediately clears the optional cookie/identifier,
navigation/journey handles, in-memory retry buffer and attribution. Discard late or
queued optional events; regrant creates a fresh random identity and cannot replay
pre-consent activity. A minimal denied-preference choice must contain no random
identifier; its storage/expiry is a V1-27 notice decision, not a tracking workaround.

Provider/customer realms are distinct. Logout/account switch drops optional
identity joins and journey state before any new account event. Never join realms
by phone or phone hash. A restricted server relation may connect a consented
journey to its resulting booking only after V1-27 approves that purpose; no raw
principal, business or payment IDs appear in browser events or marketing exports.
Marketing sees approved aggregates, with proposed suppression below five distinct
businesses per cell; small pilot records remain restricted to named operators.

## Event and ingestion rules

The schema files define the accepted names and fields. Earlier planning names
not present there are not silently accepted. No-show remains deferred to V1-17's
unresolved attendance policy. PWA install signals remain deferred to V1-33.
OTP authentication evidence remains restricted operational data, not an optional
analytics event in this first version.

- Browser events use a CSPRNG UUIDv4 event ID, navigation ID and, for booking-stage
  events, journey ID. They must not encode or derive from phones, hashes,
  authentication sessions, device fingerprints or domain IDs. Stable event IDs
  survive a bounded retry; a render/poll does not mint another conversion.
- Event-specific property sets reject unknown fields. All collected text is an
  enum, UTC timestamp or UUIDv4, with no user-controlled labels. Event/source
  names, route names, error codes and count buckets are closed enums.
- Reject names, phone/hash, address, search, notes, service/campaign message text,
  raw URLs/referrers/page titles/query strings, OTP, national code, IBAN, KYC,
  cookie/auth/session/CSRF, callback/unsubscribe tokens and caller-selected actor
  or business IDs. Do not capture forms, keystrokes, replay sessions or raw
  request bodies. Request IDs belong only in restricted redacted operational logs.
- Future ingestion caps the **raw UTF-8 body at 16,384 bytes**, 20 events and one
  JSON object. Reject duplicate JSON keys, invalid dates, unknown schema versions
  and client time older than 24 hours or more than five minutes in the future.
  UTC timestamps end in `Z`; the server adds trusted receipt time, environment
  and test/internal classification. Client-supplied production/test labels are
  rejected, not trusted. Abuse controls and bounded retries belong in V1-29.
- Browser dedupe is globally unique `event_id`: exact retry contributes once;
  same ID with different payload conflicts. Quote denominators additionally use
  `journey_id + first_valid_quote_view`; refresh/retry must retain that opaque
  consented journey handle. No private form/event payload persists in localStorage
  or the service worker. With no current consent, drop the handle and payload.
- Server conversion facts dedupe on `(event_name, resource_key, transition_version)`
  in the committing transaction/outbox. `resource_key` is a random internal
  analytics reference with a restricted typed lookup, not an exported database
  key or phone hash. A callback, status read or UI refresh creates no second
  acquisition, payment, booking or send. Existing necessary domain records stay
  authoritative regardless of optional browser permission.
- Domain schemas describe restricted operational outcome facts. They are not a
  second way to submit browser events or bypass denied browser consent. Optional
  identity/attribution joins require the separate permission above; reuse of
  necessary records for aggregate marketing requires the V1-27 purpose approval.
- Money fields are deliberately absent from browser and domain event payloads.
  Reports query the authoritative integer-Rial financial records. Top-up,
  scheduled value, mock payment, service receipts, credit cash sales and revenue
  recognition are distinct quantities. `free-wallet-v1` still charges no booking
  fee, commission or customer penalty.

JSON Schema establishes shape, not randomness, actual consent, tenancy,
transactional dedupe, receipt authenticity or rate limits. The offline reference
checks exercise selected semantic rules; V1-29 must independently implement and
verify them through real API/PostgreSQL and browser network inspection.

## Attribution, time and cohort owners

Growth owns the registry; the founder/privacy owner approves its data purpose;
engineering owns tuple/window enforcement. The first draft allowlist contains
only `instagram / organic_social / tehran_pilot_01` with content `profile_demo`
or `booking_link`. The registry remains **draft/disabled** with no date or spend
until an operator approves and records the actual campaign. Adding values needs a
reviewed registry **and matching schema** change; bounded ASCII alone is not an
allowlist or protection against PII.

Only `utm_source`, `utm_medium`, `utm_campaign`, `utm_content` are candidates.
Validate the exact registered tuple and campaign `[starts_at,ends_at)` before
retaining a normalized touch; never persist the raw URL/query or `utm_term`.
Unknown, inactive, malformed or unconsented input is unattributed. Direct/provider
links may be categorized as an enum for the relevant consented intent event, but
do not manufacture a registered campaign touch. A direct visit never erases an
unexpired eligible non-direct touch. No fingerprint reconstruction.

Both first eligible touch and last eligible non-direct touch use an inclusive
30×24-hour lookback, ending at the conversion instant; future touches are invalid.
Store separate frozen conversion snapshots for the two models and never add the
models together. Attribution is an analytical hint, never pricing, authorization,
commission or proof of a person. SMS campaign-to-booking attribution remains
unapproved until a nonsecret registered link and separate observation contract
are reviewed; an unsubscribe token is never a tracking ID.

Use UTC instants and half-open business intervals in `Asia/Tehran`. A week starts
Saturday at local 00:00. Seven-day activation uses elapsed 7×24 hours with an
exclusive activation deadline; its denominator matures when that deadline passes.
Retention week0 contains activation; week4 is local `[Saturday+28d,Saturday+35d)`.
Booking funnels mature after 24 hours. Payment/SMS cohorts younger than 24 hours
are provisional and unresolved outcomes remain separately visible afterward.
Late accepted facts revise a dated snapshot; do not reconstruct historical cohorts
from today's mutable appointment status, schedule or publication flag.

## KPI contract and readiness

[The machine-readable dictionary](analytics/kpi-map.json) is the exact source,
denominator, purpose, dedupe and window map. Each source explicitly says existing,
new required, policy required or external required. Definitions do not imply that
historical instrumentation or reporting already exists.

| Decision / metric family | Definitions and accountable role |
| --- | --- |
| Activation and daily utility | `provider_activation_7d`, `time_to_first_value`, `weekly_active_business`, `week4_retention`; product |
| Booking journey | `consented_quote_booking_conversion` (consented subset only), `held_booking_confirmation` (domain holds); product |
| Attendance and lifecycle | `attendance_no_show_rate` is unavailable until V1-17; `cancellation_rate`, `reschedule_rate` use immutable first-confirmed cohorts; product/finance |
| Receipts and collection | `payment_capture_rate`, `net_recorded_service_receipts`, `sms_credit_cash_sales`; finance operator |
| Promotional quality | `sms_acceptance_rate`, `sms_delivery_rate`; SMS operator; recipient counts, never segment counts |
| Acquisition and supply | `channel_acquisition_cost`; growth. `neighborhood_supply_coverage`; product, unavailable without an independent universe |
| Integrity and operations | `core_unexpected_failure_rate`, `unknown_money_max_age`, `balance_mismatch_count`, `journal_sum_rial`, `verified_backup_age`, `core_latency_p95`; finance/on-call/infrastructure |

The weekly activity ratio restricts its numerator to the same businesses that
were eligible and published at week start; new publications enter activation
reporting rather than changing that week's denominator. Cancellation/reschedule
numerators use exactly their matured first-confirmed denominator cohort.
`unknown_money_max_age` requires a new immutable first-submission timestamp in
V1-05/29. Current `created_at` measures queue creation and `updated_at` is mutable;
neither proves original remote submission. Until the new source exists, that
metric is N/A; a separately labelled conservative queue age may use `created_at`.

Every report includes extraction time, data-through/as-of time, environment,
schema version, timezone, filters, model, numerator, denominator, sample count,
consent coverage and cohort maturity. Empty denominator is **N/A**, not zero
percent or success. A distribution reports its sample count; a sum reports its
covered population and unit. Exclude server-classified synthetic/test/internal
records; never trust a client flag to establish production population.

No-show rules, receipt correction records, causal campaign lift, actual spend,
market universe and realized conversion/retention targets are not supplied by
this contract. Product/finance owns the policy gaps, growth owns spend and
attribution review, infrastructure owns recovery evidence. Current domain data
cannot backfill unrecorded quote views or historical transitions. Hypothesized
pilot task-success targets remain experiments, not measured outcomes.

V1-30 can build parameterized read-only CSV/HTML reporting without a BI platform.
The proposed `report daily`, `report funnel` and `report cohorts` CLI commands
still do not exist. Do not advertise or schedule them before implementation,
fixture reconciliation and owner review. Existing diagnostic commands remain in
[the production runbook](production-runbook.md#12-campaign-operation-user-support-and-marketing-measurement).

## Retention review and verification boundary

The [measurement policy](analytics/measurement-policy.json) proposes raw optional
analytics 90 days, attribution/optional identifier 30 days, redacted request logs
30 days and approved aggregate reports 13 months. They are engineering defaults,
**not legal requirements or approved policy**. The founder/privacy owner must
approve purposes, notices, access, TTLs, withdrawal/export/deletion and restored
backup reapplication before real-data collection. Finance/audit/consent/ledger
retention remains separately undecided: never delete obligations or necessary
consent evidence to satisfy an analytics TTL.

Run the deterministic contract gate from the repository root:

```sh
python3 scripts/test_analytics_contract.py
node scripts/contracts.mjs --check
git diff --check -- docs/v1.0/tracking.md docs/v1.0/analytics scripts/test_analytics_contract.py
```

The schema test uses test-only `jsonschema==4.19.2`, already available in this
workspace. A fresh validation environment can install
[the pinned validator requirement](analytics/requirements.txt); the app/runtime
receives no dependency. The checks cover schema validity, closed event properties,
PII/secret/URL rejection, denied/unknown/withdrawn states, batch/time limits,
registered attribution boundaries, KPI coverage and isolation of the draft API.
No browser, DB, live consent, deletion scheduler or deployed collector success is
claimed. Those require V1-27/29/30 and their focused Q1–Q4 evidence.
