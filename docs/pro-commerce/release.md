# Pro sales release checklist

Operational guide for the separate, default-closed Pro catalogue. See [policy and scope](README.md). Nothing in this runbook is a claim that the live feature has already been accepted. Use staging and the existing [Vandar runbook](../vandar/local-and-release.md); never use a real card in CI.

## Before admission

- Rehearse all migrations and restore against an isolated production-like fixture. Compare pending Vandar operations, paid, complimentary and historical subscription periods, commission obligations and purchased SMS balances before and after the migration.
- Confirm the configured merchant and PSP contract accept all published order totals, up to **118,800,000 Rial** with the 24-month term disabled. Resolve reconciliation ownership, refund approvals and reversal/hold policy for affiliate earnings before allowing withdrawable affiliate commission. Confirm the launch cohort and measured SMS/PSP unit costs.
- Confirm tenant wildcard DNS targets only the intended ingress, cert includes the wildcard (DNS-01) and renewal is exercised. Run the apex and two tenant test paths, one expired tenant with an existing receipt, and an unknown tenant. Keep admin/API/www on their exact hosts.
- Exercise payment creation, return, inquiry/recovery, checkout from a partner link and from a manual code, first untracked purchase and later renewal, commission evidence and monthly rollover. Capture sanitized identifiers only; never paste credentials, bank info, or customer data.
- Pause new campaign admission with `CAMPAIGNS_ENABLED=0` for the worker cutover, keeping existing recovery credentials. Run additive migrations with the existing isolated migrator, replace all replicas and campaign workers together while Pro is closed, then restore the prior campaign setting on compatible workers. Confirm the public catalogue returns free Basic and five Pro terms while `sales_enabled` is false. Use the existing production rollout and rollback playbooks.

## Switches and rollback

Keep `PRO_SUBSCRIPTION_24_MONTH_ENABLED=0` on all application replicas while the 24-month term is hidden. Existing orders can still be recovered and verified. Confirm the merchant accepts **237,600,000 Rial** before enabling that term.

New orders require the release-approved Vandar gateway/payment setup, `PRO_SUBSCRIPTION_SALES_ENABLED=1` on all intended nodes, and the database sales control for the current version. When the authorized release owner is ready, check the exact row before opening the database switch:

```sql
SELECT active_catalogue_version, policy_version, sales_enabled
FROM subscription_controls WHERE singleton;
```

Open only the catalogue and policy introduced by this release. Check rows affected and re-read the public flag after opening:

```sql
UPDATE subscription_controls
SET active_catalogue_version = 'basic-pro-2026-12-03-v1',
    policy_version = 'pro-commerce-2026-12-03-v1',
    sales_enabled = TRUE
WHERE singleton;
```

To stop new admissions, set that database row to false and disable the env switch on subsequent rollout. Keep payment inquiry/verify capability, callback origin, existing credentials and workers available for already initiated orders. Recheck recent pending orders and settle any unknowns through reconciliation. Do not remove additive migrations or roll old binaries over newly admitted obligations without a compatibility review. In particular, keep the current campaign worker until every recipient with an included SMS allocation has left queued, submitting and review states; older payout and campaign binaries must not process records they do not recognize. Tenant and PSP availability are separate: turn off new tenant public exposure with the documented tenant switch if needed, retain DNS/TLS and apex receipt recovery, and never broaden host or cookie settings as a workaround.

## Evidence to record

- Branch, verified commit, migrations and CI job URLs.
- Actual environment and fixture used for PostgreSQL, fake payment and browser checks; mark anything not exercised.
- Approved vendor limits, sanitized acceptance IDs, expiry and domain recovery checks, operator and rollback owner.
- Payment reconciliation delay, gateway declines, duplicate callback suppression, commission ledger totals, SMS monthly reservations/consumption and alert on unexpected backlog.
