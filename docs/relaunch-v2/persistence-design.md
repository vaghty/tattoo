# Proposed subscription persistence contract

Design only, 2026-11-14. Root owns migration 044 and subsequent numbering.
No SQL migration, test, server or database change was performed for this design.
The schema may land with all commercial writes disabled; it cannot authorize a
subscription payment until the capture dispatcher and accounting are integrated.

## Minimal 044 tables

Use the existing text IDs, `bigint` integer Rial, `timestamptz`, PostgreSQL
transactions, versioned commands and immutable-history triggers. The following
is a DDL sketch, with important trigger/policy bodies specified below; it is
not an executable migration.

```sql
CREATE TABLE subscription_offers (
 catalogue_version text NOT NULL,
 offer_id text NOT NULL,
 plan text NOT NULL CHECK (plan = 'basic'),
 paid_months integer NOT NULL CHECK (paid_months IN (1,3,6,12)),
 price_rial bigint NOT NULL CHECK (price_rial > 0 AND price_rial % 10 = 0),
 potential_first_purchase_bonus_months integer NOT NULL CHECK (potential_first_purchase_bonus_months >= 0),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY (catalogue_version,offer_id)
);

CREATE TABLE subscription_policy_versions (
 id text PRIMARY KEY,
 approved_gates jsonb NOT NULL CHECK (jsonb_typeof(approved_gates) = 'object'),
 campaign_starts_at timestamptz,
 campaign_ends_at timestamptz,
 campaign_cohort_key text,
 commission_basis_points integer NOT NULL DEFAULT 9000 CHECK (commission_basis_points = 9000),
 recorded_by text NOT NULL,
 recorded_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 CHECK (campaign_ends_at IS NULL OR campaign_starts_at IS NULL
        OR campaign_ends_at > campaign_starts_at)
);

CREATE TABLE subscription_controls (
 singleton boolean PRIMARY KEY DEFAULT true CHECK (singleton),
 version bigint NOT NULL DEFAULT 1 CHECK (version > 0),
 sales_enabled boolean NOT NULL DEFAULT false,
 active_catalogue_version text NOT NULL,
 policy_version text REFERENCES subscription_policy_versions(id),
 updated_at timestamptz NOT NULL DEFAULT clock_timestamp()
);

CREATE TABLE subscription_orders (
 id text PRIMARY KEY,
 business_id text NOT NULL REFERENCES businesses(id),
 provider_id bigint NOT NULL REFERENCES providers(id),
 catalogue_version text NOT NULL,
 offer_id text NOT NULL,
 offer_snapshot jsonb NOT NULL CHECK (jsonb_typeof(offer_snapshot) = 'object'),
 price_rial bigint NOT NULL CHECK (price_rial > 0 AND price_rial % 10 = 0),
 granted_bonus_months integer NOT NULL DEFAULT 0 CHECK (granted_bonus_months >= 0),
 campaign_snapshot jsonb NOT NULL DEFAULT '{}' CHECK (jsonb_typeof(campaign_snapshot) = 'object'),
 policy_version text NOT NULL REFERENCES subscription_policy_versions(id),
 first_sale_candidate boolean NOT NULL,
 payment_id text UNIQUE REFERENCES money_payments(id),
 state text NOT NULL CHECK (state IN ('awaiting_payment','review','paid','failed')),
 version bigint NOT NULL DEFAULT 1 CHECK (version > 0),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 updated_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 FOREIGN KEY (catalogue_version,offer_id)
   REFERENCES subscription_offers(catalogue_version,offer_id),
 UNIQUE (id,business_id),
 UNIQUE (id,payment_id)
);
CREATE UNIQUE INDEX subscription_one_unresolved_first_order
 ON subscription_orders(business_id)
 WHERE first_sale_candidate AND state IN ('awaiting_payment','review');

CREATE TABLE subscription_captures (
 order_id text PRIMARY KEY,
 payment_id text NOT NULL UNIQUE,
 source_reference text NOT NULL UNIQUE,
 captured_rial bigint NOT NULL CHECK (captured_rial > 0 AND captured_rial % 10 = 0),
 paid_at timestamptz NOT NULL,
 recorded_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 FOREIGN KEY (order_id,payment_id) REFERENCES subscription_orders(id,payment_id)
);

CREATE TABLE subscription_first_sales (
 business_id text PRIMARY KEY REFERENCES businesses(id),
 order_id text NOT NULL UNIQUE REFERENCES subscription_captures(order_id),
 claimed_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 FOREIGN KEY (order_id,business_id) REFERENCES subscription_orders(id,business_id)
);

CREATE TABLE subscription_grants (
 id text PRIMARY KEY,
 business_id text NOT NULL REFERENCES businesses(id),
 source_order_id text,
 source_kind text NOT NULL CHECK (source_kind IN ('paid','campaign_bonus','transition')),
 source_reference text NOT NULL UNIQUE,
 months integer NOT NULL CHECK (months > 0),
 policy_version text NOT NULL REFERENCES subscription_policy_versions(id),
 state text NOT NULL CHECK (state IN ('pending_policy','active','revoked')),
 starts_at timestamptz,
 ends_at timestamptz,
 anchor_at timestamptz,
 version bigint NOT NULL DEFAULT 1 CHECK (version > 0),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 FOREIGN KEY (source_order_id,business_id) REFERENCES subscription_orders(id,business_id),
 UNIQUE (source_order_id,source_kind),
 CHECK ((source_kind = 'transition') = (source_order_id IS NULL)),
 CHECK ((state IN ('pending_policy','revoked') AND starts_at IS NULL AND ends_at IS NULL AND anchor_at IS NULL)
        OR (state IN ('active','revoked') AND starts_at IS NOT NULL AND ends_at IS NOT NULL AND ends_at > starts_at
            AND anchor_at IS NOT NULL AND anchor_at <= starts_at))
);
CREATE INDEX subscription_grants_effective
 ON subscription_grants(business_id,ends_at) WHERE state = 'active';
```

Seed the four immutable `basic-2026-11-14-v1` offers from the Go catalogue and
one `sales_enabled=false` control row. Do not seed approved policy, campaign
dates/cohorts, first-sale claims, grants or payments. A missing policy or active
catalogue fails admission closed. Policy JSON is the strict known boolean gate
record, not a generic rule language; unknown/mistyped fields reject. Campaign
approval additionally requires its dates and a defined server-owned cohort
resolver. No default cohort or campaign window is implied.

## Required constraints beyond the sketch

Freeze offer and policy rows against UPDATE/DELETE, as with existing audit and
journal history. Repricing creates a new catalogue version; historical versions
remain valid. At order insertion, a trigger verifies the stored offer snapshot
and amount against its referenced immutable offer and verifies provider/business
ownership. Freeze those fields, first-sale candidacy, policy reference and
creation time afterwards. An ordinary order snapshots zero granted bonus months.
A campaign order must reserve first-sale eligibility and freeze its granted
months plus approved campaign ID/version/cohort/window/quote instant **before**
payment admission. Validate the strict snapshot against its policy version and
potential catalogue bonus, then freeze it; a capture cannot add a bonus later.
An empty campaign snapshot requires zero granted months. Capture time cannot
precede a campaign's frozen disclosure time. A payment can be bound once, from NULL to one ID,
only by the integrated creation transaction; its provider realm/actor, amount,
purpose and empty booking association must match the order. No rebinding.

Order transitions mirror the pure domain: awaiting/review may become paid or
definitively failed; awaiting may become review; paid/failed are terminal. A
deferred constraint trigger requires a matching immutable capture before a paid
order commits and verifies exact captured price. A unique capture source and
payment identity prevent one remote collection funding two orders. The normal
provider API never inserts capture evidence. Refunds leave the original order
and capture paid; they create separate adjustment evidence.

`subscription_first_sales` has **no agent column or referral requirement**.
Insert its business key on the first verified Basic capture, including a direct
sale, missing attribution or ineligible campaign. Keep it immutable after refund.
A different later order cannot replace it. Derive `first_sale_candidate` while
holding the business row lock; the partial index also prevents parallel payable
first attempts. `review` remains unresolved and holds that slot. A definitive
failure permits a new attempt, using a new order/payment identity.

Grant source/business/month count is immutable. Paid grants require a paid
source order; campaign grants also require that order to own the first-sale
claim and use its prepayment disclosed bonus/policy snapshot, never eligibility
recomputed after collection. Pending-to-active resolves its
interval once; active intervals/anchors are immutable. Approved reversals need
an immutable reason/source event plus versioned transition, not deletion or
rewriting the original interval. Transition grants require an explicit operator
source and approved transition policy. Resolve dates only through the approved,
verified Persian-month adapter. Its aggregate `Term` includes prior access;
persist only the newly purchased extension (from the previous effective end,
or processing time after lapse). Paid and bonus intervals are consecutive and
retain the same original anchor; previous months are not granted again.
Public intake checks effective active intervals
at database time; an expired grant never manually unpublishes the business or
removes access to existing obligations.

## Capture transaction and later referral work

Keep external request/verify I/O in the existing money worker outside SQL
transactions, with its persisted requesting/review states and session advisory
lock. Do not introduce a second gateway queue. Use the existing
`postgres.Execute` scope `(realm,actor,operation,key)` for admission/admin
commands, exact body replay, version checks and audit in the same transaction.

The eventual subscription capture dispatcher must lock in one documented order:
business row, order row, payment/capture row, then the journal accounts in their
existing sorted order. Other subscription writers must use the same ordering.
Validate original invoice/amount/source, insert capture and first-sale claim,
persist paid/bonus grant decisions and referral commission intent, post balanced
subscription revenue and payable entries, mark the payment/order paid, and append
audit together. Replay validates existing facts; it does not issue new effects.
Policy-pending benefits retain the original order/claim identity for recovery.
Recovery never depends on the new-sales switch.

Migration 044 must **not** expand `money_payments.purpose`. Its current CHECK
and the new `supportedPaymentPurpose` worker guard remain unchanged. Adding
`subscription` requires the dispatcher, refund recovery and ledger mapping in
the same compatible release. It must never enter wallet top-up/SMS branches or
create customer/provider spending lots. Until then orders remain nonpayable and
all commercial writes remain off.

Plan the following small referral tables in a later root-numbered migration,
before any attributed sale is admitted:

| Table | Minimum invariant |
| --- | --- |
| `marketing_agents` | Unique non-null `staff_id` FK; active/suspended state; versioned audited management; independent from provider/customer IDs |
| `referral_links` | Immutable owning agent; unique opaque code; versioned admission state; campaign-version reference |
| `referral_attributions` | Business/order-bound attribution with immutable link/agent/campaign snapshot; approved attribution rule; no contacts or customer records |
| `agent_commissions` | One source first-sale claim/order; nullable attribution produces **no** accrual; immutable eligible collected base, 9000bps, rounding/policy snapshot and amount; unique source capture |
| `agent_commission_adjustments` | Immutable source refund identity; cumulative eligible refunds and cumulative reversal; unique source command/refund; never reset the first-sale claim |

Accrual source fields are immutable. Record resolution/state changes as audited
events. Commission arithmetic uses actual eligible collection net of discounts
and tax, caps the base by captured money, and rounds half-up to whole Toman.
Refund adjustments recalculate the remaining entitlement cumulatively.
Agent payable/reserve accounts are separate from provider income and spending
wallets. Settlement tables/actions wait for approved hold/method/minimum/cadence,
bank-data handling and recovery policy; `agent_payouts.manage` alone cannot move
money. The later capture transaction must create the commission intent atomically;
an asynchronous best-effort affiliate callback is insufficient.

## RLS and runtime blockers

Repository inspection found no migration defining `CREATE POLICY`, enabling or
forcing RLS, or provisioning table grants. `configureAdmin` checks that its
connection is not superuser/BYPASSRLS. In production it then checks FORCE RLS
and runtime nonownership on exactly nine named legacy tables. It checks neither
policy expressions nor table/column/function grants and does not discover new
tables. Thus 044 can exist unprotected without that verifier noticing; the
verifier must include every new private table before agent/admin routes mount.
Existing source-table RLS remains a separate unresolved prerequisite.

Enable and FORCE RLS on new private tables under a migration owner separate from
every runtime role. Before route enablement, provide explicit policies and grants:

- Provider sessions read only orders/captures/grants for their authenticated
  provider/business; no referral identity, payable ledger or other business data.
  Normal providers cannot insert captures, first-sale claims or active grants.
- Agent sessions read only approved projections through an active
  `marketing_agents.staff_id = authenticated staff ID` binding. New subscription
  internals are default-deny for agents. Own referral/commission rows must also
  enforce the agent predicate in SQL/RLS, including after suspension.
- Admin management uses explicit permission-specific paths and current active
  staff/session checks; `admin_justified=on` is not a universal grant. The current
  helper sets staff ID but no role/permission context. A generic admin policy
  allowing every justified staff principal would also allow marketing agents.
- Capture/recovery requires a dedicated explicit worker policy/role and only
  the writes needed for the transaction above. No migration ownership,
  BYPASSRLS, broad SECURITY DEFINER function or wildcard table grants.

`postgres.Execute` currently sets only `barbers.actor`, not provider ID/business
scope; provider reads also use direct pool queries. The admin helper sets
`vaghty.realm`, `vaghty.admin_id` and `vaghty.admin_justified`, but those session
settings are application context, not independent authentication. Integrating
RLS requires transaction-local authenticated IDs on **every** relevant read/write
and a role design that does not allow agents to borrow a worker/admin path.
Use default-deny policies until those adapters exist. Add missing-grant,
wrong-policy, wrong-owner, cross-agent and worker-context checks to the runtime
verifier and isolated-role acceptance; merely counting tables cannot prove them.

No baseline or newly seeded rows grant paid access. Remaining exact blockers are
the authenticated context adapters and runtime roles/grants; canonical existing
RLS; policy/campaign/transition approval; Persian-month resolver verification and
activation wiring; referral binding;
and atomic capture/refund/journal integration. Schema presence alone closes none
of these gates.
