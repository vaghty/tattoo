# Partial release checkpoint — full relaunch remains incomplete

This patch implements early subscription, role and experience slices. It does not satisfy the product definition of complete. Do not activate sales, paid publication, agent enrollment/payouts, negotiated booking or Pro from this checkpoint.

## Included behavior

- Public Basic catalogue has four approved prices from the Go catalogue; promotion is explicitly pending and purchasing is unavailable.
- Provider subscription status/history uses the authenticated provider, bounded curated records and database-time effective access. No workspace/publication gate hides historical access.
- Additive043 admits an explicit marketing-agent staff role with own-read grants, separate management permissions and transaction-time session revalidation.
- Additive044 stores immutable catalogue/policy/order/capture/first-sale facts and provenance grants, with FORCE RLS. It seeds only catalogue and disabled controls; no live policies, grants, cash or commissions.
- Subscription domain covers exact money, campaign snapshots, first-sale qualification, cumulative refund arithmetic and tested Persian-month/Tehran boundaries.
- Unsupported money purposes cannot reach token request, verification or wallet funding. Subscription purpose is still absent from the payment schema/dispatcher.
- Shared web colors and pricing are refreshed; provider notification receipts now stay in the provider realm. Tests repair preexisting fixture isolation and notification assumptions without deleting their security assertions.

## Compatibility

Applied historical migrations001–042 are unchanged.043/044 have been applied only to disposable synthetic PostgreSQL.044 checksum is `a1edcf5cd5491cc18916803c78e5c945564a4bb328131347bba71e3791e47308`;043 checksum is `6a1f5627eb90c2e02489394aa74f0c68e16bdfffc505d3e19d951c08f7f9b9c4`.

No new gateway purpose or write route is exposed, so this checkpoint creates no new commercial settlement obligations. Do not loosen worker-purpose guards to enable payments. Future rollout must replace old workers before first subscription-purpose writes. New private tables have no runtime SQL grants provisioned by migration; deployment must use separately verified roles/grants and must extend the production admin verifier. Do not grant broad privileges to make the endpoint succeed.

Old frontend/backend rollback can omit read-only subscription screens without erasing records. Preserve additive schema/history; never use destructive down migrations. Role removal/revocation must follow audited staff controls. Production deployment of this partial release is now explicitly authorized. Actual deployment evidence is recorded separately; authorization is not evidence that deployment succeeded.

## Still required

Atomic subscription payment/capture/refund and first-sale/referral accounting; full publication/intake enforcement and transition; agent links/funnel/ledger/payout and admin workflows; negotiated appointments/private media/quote consent/deposits/rescheduling/notices; full cross-product rebrand; canonical /@handle and future-Pro host isolation; migration/rollback rehearsal and integrated release matrix; approved live policies and real vendor/operator acceptance.

See tasks.md and verification.md for actual checks, failed attempts, repairs and continuation. Current status is partial implementation, not a claim of product or launch completion.
