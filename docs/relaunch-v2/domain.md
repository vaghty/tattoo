# Relaunch subscription domain foundation

Date: 2026-11-14. Scope: new `api/internal/subscription` package only. This
foundation does not connect checkout, change publication, activate entitlements,
grant subscription bonus months, accrue payable commissions, or move money.

The founder's current relaunch direction supersedes the older free-publication
commercial language for the relaunch. Existing booking quotes, wallets, receipts,
and obligations retain their historical terms. Referral commission here is on
the first qualifying subscription only; it is not a booking commission.

## Fixed commercial values

| Offer | Paid months | Price, Toman | Internal price, Rial | Potential first-purchase campaign bonus, months |
| --- | ---: | ---: | ---: | ---: |
| `basic-1m` | 1 | 330,000 | 3,300,000 | 1 |
| `basic-3m` | 3 | 990,000 | 9,900,000 | 3 |
| `basic-6m` | 6 | 1,980,000 | 19,800,000 | 6 |
| `basic-12m` | 12 | 3,960,000 | 39,600,000 | 12 |

Only Basic appears in `Catalogue()`. Pro remains a named roadmap plan and cannot
be resolved as an offer. There are no discounts, automatic renewal/debit, booking
fees, or additional paid tiers introduced by this package. The first-purchase
campaign bonus is extra subscription months equal to the paid months; its
`BonusBenefit` contains integer `BonusMonths`, never a monetary amount. It is
neither SMS credit nor refundable/withdrawable wallet money.

Catalogue metadata names this `potential_first_purchase_bonus_months` explicitly.
`NewPurchase` freezes zero granted bonus months even if campaign policy is
approved. `NewCampaignPurchase` additionally requires approved campaign terms,
an authoritative first-purchase eligibility reservation, and a frozen campaign
ID/version/cohort/window/quote-time snapshot before payment. Its separately
recorded `granted_bonus_months` is the disclosed duration for that order. Capture
and benefit decisions cannot add a campaign that was absent from the paid order.
The SQL admission guard checks the actual database clock against the approved
campaign window after locking the business and rejects a future quote timestamp.
This check applies to new order insertion only: later capture/recovery retains
the original disclosed bonus after the campaign window closes. Policy, capture,
grant and other meaningful persistence timestamps reject PostgreSQL infinities.

`Rial` uses an `int64` internally and decimal strings in JSON. It rejects JSON
numbers, negatives, fractional/scientific notation, overflow and noncanonical
decimal strings. `FromToman` checks multiplication overflow. `Toman` rejects
fractional-Toman values instead of rounding. The commission rate is 90% of the
eligible amount actually collected after discounts and excluding tax, never an
unconditional 90% of the catalogue price. `DecideBenefits` validates that explicit
base against captured money. Commission uses exact 9000-basis-point arithmetic
and half-up rounding to whole Toman, including at int64 limits. Tax allocation
must be supplied by the approved billing policy, not inferred here.

The active offer snapshot version is `basic-2026-11-14-v1`. A purchase records
its complete offer. `ValidateOfferSnapshot` uses the frozen version registry
independently from the active sales catalogue. Future repricing adds a new
version and retains the old version: never rewrite old purchase price snapshots
or use a new price when verifying an existing invoice.

## Policy and runtime boundaries

`PolicyGates{}` leaves all eight proposed topics false:

1. Month/activation wording.
2. Campaign window, cohort and bonus rules.
3. Subscription refund and bonus reversal.
4. Commission base/tax, hold, payout method/minimum/cadence and recovery.
5. Existing-business transition grants.
6. Negotiated terms.
7. Attachment retention.
8. Visual release.

New purchase admission needs an explicitly enabled sales switch and approved
month/activation and refund topics. Approving policy alone never enables sales.
The package contains no environment-variable loader and no production switch.
Campaign and commission decisions additionally require their own relevant policy
topic plus refund/reversal approval. An unapproved topic produces
`pending_policy`, not an issued benefit or a silently settled zero-value award.
The identity of the first verified Basic purchase is still frozen, independently
of later policy decisions, attribution availability, or refund/reversal.

`PersianTermResolver` now implements the proposed arithmetic behind
`ResolveApprovedTerm`'s policy boundary. It adds the paid and admitted bonus
months in the Asia/Tehran Persian calendar. An early renewal extends the existing
expiry from its Persian year/month and restores the original anchor day/time
after short-month clamping; it never uses the clamped day as the next anchor.
An expired renewal, including payment exactly at expiry, starts from the
authoritative verified processing instant with a fresh anchor. Future-start or
noncalendar existing terms are rejected. No Gregorian-month `AddDate` or fixed
day-count month arithmetic is used. `Term` uses inclusive start/exclusive end.

The conversion uses the pinned MIT-licensed
[jalaali-js v1.2.8 Nowruz calculation](https://github.com/jalaali/jalaali-js/blob/v1.2.8/index.js)
based on Borkowski, with its full license notice retained in
`calendar_jalali.go`. Upstream documents eventual divergence from ICU outside
the operational horizon. The resolver deliberately supports only Persian years
1179–1633 (March 1800 to March 2255), returning `calendar_range` outside that
range or if a resulting expiry would exceed it. Paid durations are limited to
the four catalogue terms; bonus is zero or equal to the paid term, with at most
24 total months per purchase. There are no new runtime dependencies.

Historical wall-time disambiguation is deterministic: an overlap chooses the
earlier instant; a gap shifts the requested local time forward by the actual
gap while retaining the original unshifted anchor for future renewal. This
handles Tehran's historical 4m16s adjustment as well as one-hour DST gaps. The
behavior is a documented proposal under the month/activation gate, not live
policy approval. Runtime tzdata remains required, as it already is for shop
calendars; no fixed `+03:30` substitutes for Asia/Tehran history.

Other proposal inputs (including referral attribution window, payout cadence and
hold duration) are not silently adopted as active runtime behavior. Campaign
dates/cohort, commission base treatment and remaining payout/refund details still
need their recorded policy decisions.

## Purchase and benefit state

`NewPurchase` binds a Basic price snapshot to a provider and business. A gateway
adapter, after authenticated inquiry, may pass `VerifiedCapture` to
`ConfirmCapture`; browser return parameters must never construct this evidence.
Confirmation checks invoice, exact amount, nonempty reference and payment time.
Same-reference replays preserve the first evidence and return `changed=false`.
Changing invoice, amount or reference is an error. A verified paid purchase
cannot regress to failed/review. Ambiguous outcomes enter `review`, not failed,
and can later be confirmed using the original invoice. New-sales switches do not
block recovery of already existing payments.

Paid state is independent of entitlement, bonus and affiliate payout state.
`DecideBenefits` returns intents only. A single `FirstVerifiedBasicPurchase` fact
governs both duration bonus and first qualifying subscription commission. The
first purchase is consumed even without attribution or campaign eligibility and
remains consumed after a refund: a later renewal cannot become the first one.
The duration benefit uses the order's frozen granted months. Conflicting
first-purchase facts on an already disclosed campaign order produce an explicit
qualification error instead of silently removing its promised duration. Admission
must serialize eligibility reservations so this conflict cannot arise normally.
Fulfillment must resolve gates from the immutable policy revision accepted on
the invoice (including the campaign terms version), rather than from mutable
current admission switches. Turning off new sales or changing a current policy
must not erase an already disclosed paid obligation; its original evidence
remains authoritative for recovery. Persistent invoice policy-version binding
is part of the next integration slice.
Referral qualification is explicit and must identify the valid partner. Its
eligible collected base must be nonnegative and no more than captured money.
No entitlement, wallet, campaign ledger, payable or payout changes here.

`AdjustCommissionForRefund` calculates remaining commission from cumulative
eligible refunds, then subtracts reversals already recorded. It does not round
individual refund commissions independently; replay produces no additional
reversal and a full refund reverses the original commission exactly. This is
arithmetic evidence, not permission to claw back an agent payout. Its integrating
transaction must preserve monotonic cumulative refund totals and idempotency.

These are pure decisions, not persistence guarantees. The integrating transaction
must derive qualification from locked authoritative records, freeze one first
verified Basic purchase per business, enforce separate idempotent bonus and
commission effects, and persist confirmation and resulting intents atomically.
Neither refund nor missing attribution may delete/reassign the first purchase.
Caller-supplied booleans
must never come from client JSON. A reference must also be unique across all
purchases, something a single pure purchase value cannot enforce.

## Existing integration seams and next bounded work

- `internal/money/payments.go`: `createPayment` and `processPayment` already use
  durable token-request state and authenticated verification. The purpose guard
  now permits only legacy `topup`, `booking`, `settlement` and `sms`, and rejects
  unsupported purposes before gateway request, verification or capture. `sms`
  has its dedicated capture branch; the other three use the wallet-backed flow.
  Add a distinct subscription purpose, schema constraint and explicit capture
  handler together; never route subscription revenue through that legacy flow.
  Use the existing worker rather than creating a second request/retry loop.
- `internal/postgres/command.go`: provider-scoped commands can record the
  idempotent invoice/admission response. Keep external I/O outside transactions.
- `internal/shop/store.go`: publication currently validates profile completeness
  and toggles `businesses.published`; public catalogue, username resolution,
  availability and booking admissions primarily check that flag. Paid publication
  enforcement needs a single authoritative entitlement predicate across those
  reads and writes, an expiry strategy, and approved transition grants. Disabling
  new admission must retain participant access and recovery for existing bookings.
- `internal/shop/plan_interest.go` and migration 021: Pro/Enterprise interest is
  reversible roadmap interest, not an existing subscription or consent. Do not
  migrate interest rows into paid entitlements or marketing permission.
- Subscription bonus months must be represented in the subscription term/grant
  model with original purchase identity and approved reversal rules. Existing
  purchased SMS credit lots and withdrawable provider income are unrelated to
  this duration bonus and must not be credited from it.
- Add new migrations only. Do not change applied migrations or historical
  booking fee policies. Subscription revenue and affiliate obligations need
  balanced journal entries with independent references, not arbitrary balance
  updates or service-income credits.

## Nonpayable persistence foundation, migration 044

The next bounded slice now adds immutable catalogue/offer and policy-version
tables, a singleton control row seeded with sales disabled, owned order evidence,
immutable capture and first-sale tables, and provenance grants. It seeds the four
offers only: no approved policy, campaign dates/cohort, order, capture, first-sale
claim, grant or payment is invented. Existing migration bytes remain unchanged.

`Store.Catalogue` reads the binary-supported frozen DB catalogue. `Store.Owner`
sets transaction-local authenticated provider context and returns a bounded
read-only projection: database time, business/status, admission reason, policy
topic enums, effective access/end, at most 25 order summaries and 50 grant
summaries. No workspace is a normal `no_business` result. The projection omits
campaign snapshots, referral data, raw source references, operator reasons and
finance details. Effective access uses database statement time; the end includes
connected future extensions but never bridges a gap. It is access evidence, not
an assertion that profile readiness or moderation permits publication.

`Store.CreateOrder` remains **internal and unexposed**. It requires the disabled
control to be explicitly enabled with an approved immutable month/refund policy,
locks the owner's business, creates an audited idempotent ordinary order with
zero granted bonus and no payment, and records the scoped command result in the
same transaction. It does not create a payable checkout or wallet lot. The order
trigger derives first-sale candidacy under the business row lock, ignoring a
caller-supplied false candidacy; a partial unique index retains the unresolved
first-order slot through review. Only definitive failure releases that attempt.

Capture and first-sale evidence are immutable. First-sale identity has no agent
or attribution prerequisite. Paid/bonus grants reference a captured paid order,
not an arbitrary uncaptured order; an active bonus must extend its paid grant
with the same anchor. Manual and transition grants have explicit dates, reason,
operator/source reference and **NULL months**, rather than invented purchased
duration. Transition activation additionally requires its approved policy gate.
Active intervals cannot be rewritten; reversal preserves them and requires
separate immutable reversal identity/reason.

All new private tables enable and force RLS. Provider reads are scoped by
transaction-local `vaghty.realm=provider` and `vaghty.provider_id` established from
the authenticated transport, plus actual business ownership. Policy/control reads
are limited to provider context; their private recorder fields are never returned
by the owner projection. Providers may prepare owned orders only; no provider,
agent or generic justified-admin policy inserts captures, claims or grants.
Catalogue rows alone have public read policies. Migration 044 issues **no role
or SQL table grants**. Context settings are application authentication evidence,
not an independent authentication system; separate runtime roles, grants and
locked search paths still require deployment verification. Trigger guards pin
the actual installation namespace with `pg_catalog` first and `pg_temp` last,
preventing caller schema/temp shadowing. They are invoker functions, not a broad
`SECURITY DEFINER` escape. `EffectiveAt` requires an explicitly reviewed caller
context; no anonymous policy exposes raw grant records.

The existing `money_payments.purpose` CHECK and worker guard remain unchanged.
The subscription payment binding requires the future `subscription` purpose,
which that CHECK currently rejects. Capture commit additionally requires matching
paid order/payment evidence. There is no capture/active-grant write API. Positive
capture, mandatory first-sale/referral accounting, refund/bonus recovery and public
publication enforcement remain future atomic integration work. Schema presence
and an internal nonpayable order must not be advertised as usable checkout.

The immediate next slice is reviewed runtime-role/context acceptance and root's
authenticated read-only owner adapter, then the capture/referral/journal/refund
integration before any qualifying sale or publication enforcement. Campaign
cohort eligibility also requires its defined authoritative resolver before its
prepayment admission can be exposed. Live checkout/activation remains gated.

## Verification

Focused tests cover exact wire money beyond JavaScript's safe integer range,
overflow and conversion rejection, fixed prices and matching bonus months, Pro
and unsupported-term rejection, catalogue mutation resistance, default-off policy,
verified capture mismatches/replay, unknown-outcome recovery, terminal-state
protection, first-only benefit decisions, eligible collected commission bases,
whole-Toman rounding/overflow, cumulative refund adjustments, frozen prepayment
campaign disclosures and exact access-interval boundaries. New calendar tests
cover original day 31 across repeated clamps and restoration, Esfand leap dates,
paid-plus-bonus durations, early/expired renewal, exact expiry, supported bounds,
future-start rejection and historical Tehran gap/overlap anchor recovery.

Conversion fixtures come from upstream's
[published tests](https://github.com/jalaali/jalaali-js/blob/v1.2.8/test.js)
and independently generated installed ICU 74.2 Persian-calendar output. DST
fixtures were checked against host `zdump` and the primary
[IANA tzdb Asia source, 2026b](https://github.com/eggert/tz/blob/2026b/asia).

Root coordinates Go formatting/testing evidence for the corrected final source.
The initial concurrent scratch run failed during the unit correction and is not
successful validation evidence.
Independent source review by the admin/security lane found no remaining blockers
after the bonus-unit, first-purchase identity, collected-base and immutable
snapshot fixes. Its independent arithmetic comparison covered 11,000 bases
including the int64 upper boundary; this is source/arithmetic evidence, not a
substitute for the final Go test run.
`store_test.go` adds separately owned schemas and nonowner SQL roles for fresh
install and actual 001–043 upgrade/replay, disabled defaults, strict immutable
policy/price data, idempotency, concurrent first-order admission, provider/realm
and pool-context isolation, explicit manual provenance, uncaptured-source
rejection and statement-time access with disconnected future extensions. These
fixtures neither truncate public tables nor start a server/worker. Positive
capture/refund/first-sale-claim recovery is intentionally not claimed while the
legacy payment-purpose gate prevents qualifying capture.
Pure arithmetic checks need no external services. Persistence fixtures apply
migrations only to isolated test schemas under root's test coordination; no app
servers, deployment, real payments, SMS or secret reads are needed.
