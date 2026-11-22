# Launch baseline, 22 November 2026

The working checkout on main matched the PRD baseline d2beb887ca11ba4f7dc83db7e06c47b71a3d13e3. One local branch and one worktree were present. Both user-supplied documents were untracked. PRD v3 dated 21 November supersedes the 14 November sales policy for future sales. Preserve versioned evidence of prior terms. This inventory describes source coverage. Production image provenance, applied schema, old order counts and capacity need independent runtime evidence.

## Feature and route inventory

The canonical API has 123 path keys in api/openapi.json and the admin specification has 36 in admin/docs/openapi.json, including shared admin offer functionality in the former. The following matrix groups the launch surfaces by journey. An entry indicates code available for reuse. Device, browser and vendor outcomes require separate verification.

| PRD | UI and API surface | Existing implementation | Gap or acceptance evidence needed |
|---|---|---|---|
| F01 | Provider services and setup, public business and booking views, provider media | web/components/provider/service-fields.tsx and api/internal/httpapi/media.go handle service fields and media separately | No service gallery, ordered attachment or cover operation in OpenAPI. Require tenant isolation, deterministic cover under concurrent writes and private-service exclusion. |
| F02 | /booking, provider calendar, customer bookings and confirm, provider appointments | api/internal/shop/booking.go, booking_details.go and migrations 008 and 040 provide existing booking/confirmation mechanics | Provider and customer revision acceptance, tentative requests, atomic short hold, expiry and crash recovery need new contracts. Marketing offers serve a different workflow. |
| F03 | /pricing, /provider/subscription, public plans, provider purchase/offers | api/internal/subscription/catalogue.go returns four paid Basic terms. term.go defines start-inclusive, end-exclusive Persian calendar intervals with retained anchor. Migration 044 persists snapshots, grants and captures. | Retire old new-sale paths, retain verification of previous purchases. Introduce Basic-free and Pro monthly, 9,900,000 rial. Confirm billing/tax/transition before activation. |
| F04 | /provider/money, /payment, /wallet, provider payments/withdrawals/KYC, customer booking fund and payment return | api/internal/httpapi/money.go, api/internal/money, migrations 012, 022 and 023 | Add entitlement checks at write boundaries, preserve historic payout/refund access. Prove reconciliation, duplicate capture protection and existing obligations across lapse. |
| F05 | Admin manage, resource detail, session MFA, businesses/manage and workspace | api/internal/httpapi/admin_manage.go, admin/app/manage, migrations 036, 041 and 045 | Exercise real owner claim, audited edits and scope/step-up enforcement through the browser and backend. |
| F06 | Admin agent overview, referrals, identity, wallet and withdraw, provider referral | api/internal/admin/agent_commerce.go and migration 046 | Freeze old commission behavior for new sales, retain accrued obligations. Prove agent-bound QR attribution, authentication continuation and duplicate checkout handling. |
| F07 | /provider/clients and clients/import | web/components/provider/contact-import.tsx already has picker, file fallback, select-all checkbox, excluded-row set and reusable batch retry key. api/internal/shop/client_import.go handles writes. | Verify 10k selection, retries, progress, supported-device permission and file fallback before extending existing controls. |
| F08 | Provider and public media routes, profile and content references | api/internal/media/image.go and store.go and migration 005 | Object storage adapter, versioned dual-read, checksum reconciliation, rollback and independent backup restore needed. |
| F09 | Both notification streams, device registration, provider test, SMS status | api/internal/notify, sms and push, migrations 025–033 and 042 | Verify event dedupe for both realms and new proposal revisions, SMS receipts and FCM device delivery with consent. |
| F10 | /provider/profile, username, public business link and share kit | web/components/provider/share-kit.tsx generates QR and downloadable SVG using lib/share-kit | Validate canonical routing, add required print PDF and branded exports, verify real scans and Persian shaping. |
| F11 | Public landing/discover/offers/pricing, customer auth/account/booking/payment, provider setup/home/calendar/services/CRM/profile/campaigns/reports/money/account, admin manage/policies/system/search/inbox and resource pages | web/app, admin/app, API and admin OpenAPI; web/e2e and admin/e2e | Exercise actions by realm and plan, session expiry, stale tabs, empty/error/recovery routes. Inventory simulated payment endpoints, interest and marketing routes against active flags before retirement. |

## No-data-loss migration and rollout proposal

1. Record applied migrations and deployed image digests. Under a read-only consistent snapshot count historical offers, orders by state, verified captures, grants and remaining paid time, pending submissions, booked appointments, outgoing obligations, balances by source and outstanding allocations. Capture aggregate totals in restricted evidence. Store sensitive reconciliation details only under existing operational access controls.
2. Back up PostgreSQL and original media, record backup identifiers, restore to isolated infrastructure and reconcile counts, money totals, booking constraints and media hashes. Preserve old compatible image and rehearse rollback against the expanded schema.
3. Create a new catalogue version. Keep historical version IDs and order/grant snapshots readable. Decide treatment of each outstanding paid interval and pending order with the owner. Keep legacy rights available pending that decision. Distinguish creation of new sales from idempotent resolution of already-submitted charges.
4. Add entitlement and grant records through recoverable migrations. Serialize order creation, capture and grant transactions. Recheck new intake eligibility at checkout while keeping previously accepted bookings, refunds, settlements, payouts and receipts accessible under their original obligations. Compare counts and sums before and after. Halt on divergence.
5. Add galleries and object references without overwriting legacy data. Backfill in bounded retryable batches, verify size and checksum per object, then test dual-read during an outage. Retain original bytes through restore, rollback, reference checks and separately approved cleanup.
6. Rehearse migrations with production-shaped isolated fixtures including duplicates, unsettled captures and active subscriptions. Gate activation on independent reconciliation, real database concurrency tests, authorized vendor/device acceptance and compatible rollback. Disable new writes on rollback and continue reconciling submitted work. Keep production changes gated on owner approval.

## Open release dependencies

| Dependency | Evidence required |
|---|---|
| Operations | Exact API/web/admin release identity, applied migrations, host topology, monitored baseline, backup/restore and rollback timings. Single-host deployment needs an explicit risk decision. |
| Commercial | Outstanding paid Basic inventory and written transition, Persian month and tax/refund terms, eligibility for provider banking and legacy campaigns. |
| External | Approved Vandar merchant/cardholder for certification, Kavenegar sender and consenting phones, Firebase public config and secret-mounted service account, consenting iOS/Android devices. |
| Storage | MinIO volume, backup destination, capacity limits and HTTPS delivery configuration. |
| Test environment | Browser and real isolated PostgreSQL/Redis runs, load/soak, physical print/scan and release security evidence tied to exact source and environment. |

## Reproducing source inventory

Use git worktree list, git branch --list and git rev-parse HEAD for checkout identity. Enumerate checked-in routes with rg --files web/app admin/app and inspect both OpenAPI paths objects. The migration directory contains SQL migrations 001 through 046 at the baseline. Source presence and existing test files alone do not establish runtime behavior.

## Runtime reconciliation

The current checkout is newer than the running app revision. Admin image provenance remains open. Readiness and admin responded over HTTPS, all 46 migrations were present, and the subscription tables were empty at observation time. The local monitoring containers had exited. See [production inspection](evidence/P0-OPS.md) for image IDs, commands and limits, and [verification baseline](evidence/P0-CI.md) for the five release recovery tests and browser coverage gaps.
