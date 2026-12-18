# Release hold · subscription isolation

Do not deploy this checkpoint. The legacy clients still render financial actions. The provider lock, registration, booking transitions, notification guarantees and complete migration/reversal drill have separate acceptance gates.

## Configuration and stop conditions

- Confirm merchant eligibility, approved Pro offers and renewal terms. Verify PAYMENTS_ENABLED and PRO_SUBSCRIPTION_SALES_ENABLED, the private database controls and the selected gateway together in isolation. Keep 24-month sales closed unless separately approved. Never put simulator records in a live database. Keep encryption keys unchanged.
- Disable legacy refund, payout, KYC, campaign, SMS credit and mock booking configuration. Check old processes, cron jobs, operator access and external vendor queues independently. All API and worker instances must use the same reviewed build. Do not mix with old binaries that can drain pending rows.
- Freeze enrollment and booking writes at ingress before any change. Stop legacy dispatchers, drain admitted calls and take a verified recoverable snapshot. Run cohort-counts.sql with an authorized read-only account. Record only aggregate deltas. Reconcile unresolved charges, balances, payouts and commissions with the owner. Never infer cancellation from missing callbacks.
- Obtain documented decisions on existing terms and approvals. Do not classify unknown owners by profile content. Confirm the sender line and recipient permissions before any authorized SMS test.
- Test delayed and forged return hints, new enrollment, expired sessions, renewals, SSE, private files and direct customer cancellation before widening. Stop on any unexpected payment, denial of a paid owner, duplicate appointment, cross-tenant read or unauthorized message.

## Rollback

Keep the compatible schema, selected types and all ledger rows. Freeze writes and dispatch first. Revert only to a reviewed binary retaining the subscription restriction. If none exists, remain frozen. Compare immutable capture references, active term counts, unresolved obligations, appointments and queued event identities before and after. Reconcile uncertain vendor state before considering a replay. Do not restore an older snapshot over newly committed business data. This procedure has not been rehearsed end-to-end.
