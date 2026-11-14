# V2-04 staff and marketing-agent security foundation

Recorded 2026-11-14 against the shared dirty checkout. Existing changes were
preserved. This record covers role definitions and the transaction scope hook;
agent HTTP routes, dashboard, referral persistence and settlement are pending.

## Implemented boundary

`api/internal/admin/roles.go` now owns the existing explicit role grants.
`marketing_agent` has exactly these permissions:

| Permission | Scope |
| --- | --- |
| `agent.overview.read` | Own agent summary |
| `agent.links.read` | Own referral links |
| `agent.referrals.read` | Own attributed referrals |
| `agent.commissions.read` | Own commission records |
| `agent.payouts.read` | Own commission settlement records |

No inheritance connects this role to `growth`. It has no global overview,
business/customer/booking, case/activity, offer controls, staff/audit,
notification, integration, contact, image or wallet permission. The reserved
`agent.links.manage` permission is granted to nobody in this foundation.
An agent settlement record is a distinct commercial record; its read permission
cannot authorize access to existing customer/provider wallets or execute money.

Only `super_admin` receives the separate management permissions:
`subscription.read/manage`, `referral_campaigns.read/manage`,
`agents.read/manage`, `commissions.read/manage`, and
`agent_payouts.read/manage`. These are explicit permissions for subsequent
domain operations. They expose no new route or action by themselves and do
not authorize ledger changes, wallet transfers, financial settlement or role
grants. All preexisting grants remain unchanged.

`authorizeAgentSelfRead(ctx, tx, principal, permission)` in `scope.go` accepts
only the five own-read permissions. It reuses the existing transaction-bound
authorization, which reads the current staff role and active session under a
share lock, verifies absolute/idle expiry and revocation, and sets the existing
admin database context. It returns only the authenticated staff ID, never an
agent ID from a path, query, body, display permissions or frontend selection.
Subsequent reads must join that result to `marketing_agents.staff_id` and apply
the own-agent predicate in SQL before returning any data. Scoped projections
and audit still need to complete before commit. The helper is not a substitute
for database RLS or explicit response projections.

MFA, independent staff sessions/cookies, current-role revalidation, fresh-auth
rules, exact Origin/CSRF checks, network configuration and production RLS
mounting checks were not edited by this change. Existing dirty
`api/admin_config.go` already adds explicit public network mode; its behavior
has not been certified here. The existing architecture runbook's claim that
non-global CIDRs are always required therefore needs reconciliation by its
owning configuration work. No production protection or acceptance is inferred
from this role change.

## Migration and persistence contract

Applied migration `036_admin.sql` defines the role CHECK as
`admin_staff_role_check`. Migration `041_admin_credentials.sql` adds password
credentials and leaves that CHECK unchanged. New additive
`043_marketing_agent_role.sql` replaces only that CHECK, preserves all nine
existing roles, and admits `marketing_agent`. Existing untracked migration
`042_notification_delivery.sql` remains untouched. The migration runner retains
its checksum enforcement and transactional application.

Further migration numbers belong to the root integration lane. Agent reads
require an explicit durable staff binding before any route is enabled:

- A marketing-agent record with a unique, non-null `staff_id` FK to
  `admin_staff.id`, explicit active/suspended state, and versioned management.
- Referral links and attribution records with an immutable owning agent FK;
  changing link state or staff access must never reassign historical ownership.
- Commission accrual, adjustment and settlement evidence keyed to that agent,
  with immutable source/payment references, integer-Rial amounts and scoped
  idempotency. Customer/provider wallet tables are not commission storage.
- Owner predicates/indexes and reviewed FORCE RLS policies for these tables
  under a non-owning runtime role. Existing admin context contains staff ID;
  it does not prove that a future table's policy enforces agent ownership.

Agent response schemas must be positive field allowlists: own link metadata,
minimal attribution state and source identifiers, commission amounts/status,
and settlement references/status. No customer or CRM record, appointment
payload, private contact, image, notes, KYC/bank identity, message body or wallet
object may be attached to a referral response. A business referral establishes
attribution; it does not authorize reading that business's private workspace.

Disabling an agent must fail the next request through active staff/session and
agent-state checks. Future writes require the existing same-transaction audit,
version/idempotency, reason and applicable fresh-auth controls. Payout policy
and execution remain separate pending commercial and finance gates.

## Verification evidence

Added security regression tests cover the exact own-read set, denial of inherited
global/private rights, separate management authority, reserved mutation denial,
and isolation of returned permission slices. Transaction test doubles cover
principal-derived SQL arguments, revoked/expired sessions, changed roles,
database/context failure, and forged display permission lists. These doubles
are not real PostgreSQL, HTTP, CIDR or RLS evidence.

`TestMarketingAgentRealmAndGlobalDataDenials` uses the existing real PostgreSQL
fixture and fake SMS sender to exercise enrolled MFA login, persisted role
admission, existing global-data denials, authenticated own scope, and scope
denial after logout. It requires `TEST_DATABASE_URL` containing `barbers_test`;
without it, that test explicitly skips.

Initial native `command -v go` returned no executable. The root lane found a
cached Go 1.26.9 container and reported that focused admin/money race unit checks
and vet passed. That run had no `TEST_DATABASE_URL`, so integration tests skipped;
real database evidence remains pending. Root owns the exact invocation/log record.
`git diff --check` passed after the foundation edits. A source comparison confirmed the eight non-super-admin role
grant sequences are unchanged and the 043 CHECK contains exactly the prior nine
roles plus `marketing_agent`. No app server, real SMS, vendor payment, deployment or
production database change was performed by this lane.

## Remaining acceptance and rollback

V2-04 remains in progress. Required next acceptance includes agent-record
binding/state enforcement; audited field-allowlisted own reads; negative
cross-agent HTTP tests with forged path/query identities; manager authorization;
shared-host agent navigation; hidden/replaced-session behavior; real runtime-role
RLS checks; and the relevant CIDR/Origin/CSRF/MFA/step-up regressions. Nothing in
this record enables agent sales, collection or settlement.

Rollback deploys the earlier binary or disables the new surfaces while preserving
staff/referral/audit history. Do not edit applied migration 043 or shrink the role
CHECK after agent rows exist. An older binary grants an unknown role no rights;
it must not reclassify agents as growth or another operational role.
