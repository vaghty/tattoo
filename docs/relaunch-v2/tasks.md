# Relaunch implementation ledger

Baseline: main `0cb6eabd785aeaa401efaa86a69b969da0cc613c`, with extensive prior changes captured in [initial status](evidence/initial-status.txt). Shared checkout; no user edits reset or stashed. No production deployment, app startup, SMS or live money action performed.

| Card | Owner | Status | Actual scope and remaining acceptance |
|---|---|---|---|
| V2-01 | root | implemented | Real checkout/instructions/toolchain audited; baseline failures and repairs recorded in verification.md; final integration checks ongoing |
| V2-02 | root/domain | in progress | Commercial authority, units, policy gates, catalogue/campaign snapshot/time rules frozen; negotiation/capture/referral complete contracts still needed |
| V2-03 | domain/root | in progress | Pure domain, Persian calendar, immutable snapshots, migration044/store, owner status API/UI implemented; isolated persistence race tests passed; capture/refund activation absent |
| V2-04 | admin_security | in progress | Explicit agent role, own-read scope, migration043 and negative DB tests; agent endpoints/UI/enrollment/production RLS still required |
| V2-05 | experience | in progress | Shared web light/dark semantic tokens, authored contrast checks and pricing visual checks; admin/theme/all-persona coverage incomplete |
| V2-06 | root | in progress | Unknown payment purposes fail closed before gateway/funding; subscription capture/refund/journal and worker rollout not implemented |
| V2-07 | unassigned | pending | Paid publication enforcement, existing transition grants and full public-surface matrix |
| V2-08 | experience/root | in progress | API-backed Basic catalogue and read-only provider subscription status; no checkout/renewal/payment receipts yet |
| V2-09–11 | unassigned | pending | Referral attribution, first-sale commission ledger, payout execution, complete agent/admin workflows |
| V2-12–17 | unassigned | pending | Negotiated requests/private images/quotes/acceptance/deposit/rescheduling/notices/support |
| V2-18 | unassigned | pending | Cross-product salon-first identity; current token/pricing changes are partial |
| V2-19–20 | unassigned | pending | Canonical /@handle and entitlement-aware future-Pro hosting foundations |
| V2-21–23 | unassigned | pending | Complete compatibility rehearsal, adversarial release verification, approved deployment/pilot |

Additional repaired prerequisite: provider notification receipts now have a provider-only frontend using the existing private details API. Current customer booking behavior is preserved. Related real-DB assertions retain both realm and foreign-owner checks.

Migration registry: existing001–041 and preexisting042 preserved;043 marketing agent role;044 subscription foundation. Both new migrations tested only in disposable PostgreSQL. Do not edit their bytes after applied acceptance; subsequent fixes must use additive migrations.

Worker evidence: [domain](domain.md), [security](admin-security.md), [experience](experience.md), [persistence review](persistence-design.md), [verification](verification.md). Three primary workers used gpt-6.1-sol/ultra; bounded review/test subagents were also used. Root model was not reconfigured. No whole feature card is marked complete from foundations or fixture screenshots.
