# VAGHTY — PRODUCTION COMPLETION PRD

**Version:** 3.0 · **Date:** 21 November 2026 · **Status:** Implementation directive / founder acceptance required for production money and destructive operations  
**Product:** Vaghty / وقتی · https://vaghty.com · https://admin.vaghty.com  
**Repository:** `vaghty/barbers` (single monorepo) · observed `main` commit `d2beb887ca11ba4f7dc83db7e06c47b71a3d13e3`  
**Primary audiences:** Iranian appointment-based service providers, their customers, marketing agents, super-administrators.  
**Output expected from coding agents:** running, test-proven, securely deployed software and evidence—not just architectural proposals, placeholder UI, or a green CI badge.

> **Authority and scope reset.** This PRD overrides the older 14-Nov-2026 relaunch proposal where **Basic was paid** (330k/990k/1.98m/3.96m Toman terms), **Pro was future-only**, and old referral commission terms applied. New canonical terms: **Basic = free indefinitely**; **Pro = 990,000 Toman per month**. Exactly two visible plans. No annual, quarterly, or other purchasable plans; no unapproved matching-month promotion or referral commission. Historical settled transactions, customer deposits, existing contracts, source allocations, audit records, and prior invoices must remain intact. Migration of existing paid Basic customers requires an explicit, documented transition policy and never silently charges or forfeits already-purchased rights.

## 0. Mission, execution posture, and definition of 'done'

Ship one lean, cohesive production Vaghty experience that supports provider acquisition, business/profile/service management with service galleries, zero-deposit or approved paid bookings, owner-managed CRM, provider payments on Pro, plan purchase/renewal, marketing-agent-assisted upgrade, admin operations, and working booking notifications. Complete the necessary existing code before building replacement systems.

- **Minimal means finished, not merely hidden.** Every feature explicitly in this PRD must be implemented, accessible, secured, measured, tested, and documented; every abandoned feature must be removed from navigation/API exposure or explicitly and safely disabled with reason and removal plan. Never mark a fake/simulated flow as live.
- **Test-first in the financial/booking boundary.** Preserve idempotency, tenancy, payment provenance, booking exclusion, and old receipts. Database and code migrations are additive, recoverable, and backward compatible.
- **Only implement warranted capabilities.** Reuse existing Go API, Next static-export front end, separate Next admin, Postgres, Redis, current sessions, audit and money engine. Avoid framework replacement, microservices split, premature Kubernetes, new queues, new custom authentication, redesigned social features, and unrelated changes.
- **No unsupported guarantees.** 99% monthly *availability SLO* is a monitoring target—not an unconditional promise. A single physical/virtual server cannot deliver true host-failure high availability; multi-host redundancy is a separate deployment prerequisite. Load-test evidence must match measured hardware and traffic.
- **No blind destructive operations.** Preserve production data, secrets, host SSH access, backups, TLS, monitoring, firewalls and third-party services until ownership is inventoried. Removal of any unknown process/container is a protected operation requiring a reviewed allowlist and owner approval.
- **Critical blockers are explicit.** Firewalls, vendor credentials, payment acceptance, actual device permissions, production DNS/TLS, financial/legal terms and second-host infrastructure cannot be faked or bypassed. Request secrets through secure channels, never in chat logs, code, commits, screenshots or reports.

### 0.1 Observed source snapshot (not a full deployment audit)

Read and validate these existing implementations before coding:

| Area | Existing repo entry points / evidence | PRD direction |
|---|---|---|
| App platform | `web/`, `admin/`, `api/`, `compose*.yaml`, `deploy/`, root `README.md` | Keep monorepo and deployment conventions; inspect live runtime before modifying |
| Bookings | `api/internal/shop/booking.go`, `api/internal/httpapi/booking*.go`, `web/components/booking/`, `docs/customer-booking.md` | Extend current quote/hold/confirmation/overlap mechanics to approval handshakes |
| Money | `api/internal/money/`, `docs/free-wallet-sms.md`, `docs/vandar/production-activation-2026-11-07.md` | Reuse ledger and gateway; certify live payment/refund/payout separately |
| Subscription | `api/internal/subscription/`, `api/internal/httpapi/{plans,subscription}.go`, `web/components/subscription/`, migrations `044` and later | Replace *future sales catalogue*, not historical subscription facts |
| Admin and agents | `api/internal/admin/`, `admin/components/`, `api/internal/admin/agent_commerce.go`, migrations `043–046` | Extend existing RBAC, audited creation and referral codes |
| Client import | `web/components/provider/contact-import.tsx`, `web/lib/contact-import.ts`, `api/internal/shop/client_import.go`, `docs/client-contacts.md` | Existing batch import; finish robust select-all and device fallback UX |
| Media | `api/internal/media/`, `api/internal/httpapi/media.go`, `docs/media.md` | Existing image `bytea` in Postgres; safely migrate physical objects to MinIO |
| SMS + FCM | `api/internal/sms/`, `api/internal/notify/`, `api/internal/push/fcm.go`, `web/lib/notifications/push.ts`, `docs/pwa-notifications.md` | Finish device/live acceptance, retries, receipts and vendor configuration |
| Operations | `docs/deployment.md`, `docs/v1.0/production-runbook.md`, `docs/audit-2026-11-09/`, `deploy/monitoring/` | Establish exact deployed SHA, evidence inventory, backups and rollout gates |

**Warning:** Existing docs mix historical plans and partially completed milestones. A source file, migration, UI component, or passing fixture is not proof of end-to-end production activation. Initial task must independently inspect the HEAD tree, server process list, API OpenAPI, DB schema and actual deployed image SHA.

## 1. Product policy, scope, and roles

### 1.1 Exact plans and entitlements

The public plan catalogue must return **exactly**:

| Entitlement | **Basic — رایگان** | **Pro — ماهانه ۹۹۰٬۰۰۰ تومان** |
|---|---|---|
| Price / term | Free indefinitely, 0 Rial | 990,000 Toman = **9,900,000 Rial** per billed monthly term |
| Public business profile, shareable username/link | Yes | Yes |
| Service catalogue and service image galleries | Yes | Yes |
| Service deposit | **Exactly 0 Rial** | Zero or positive deposit, within existing validated policies |
| Zero-deposit appointment booking + calendar | Yes | Yes |
| Approval-required/handshake requests | Yes, with **0** online payment | Yes, including authorized deposits after acceptance |
| Essential CRM, contact import, business QR/print assets | Yes | Yes |
| In-app booking status/notifications | Yes | Yes |
| Customer online gateway deposit/payment for *this business* | **No** | Yes, where provider/gateway eligibility permits |
| Provider incoming booking funds / finance dashboard | **No new paid intake** | Yes |
| Provider wallet funding/top-up, withdrawals / bank setup | No new financial operations | Yes, after required verification and approvals |
| Monetized optional tools (e.g. existing paid campaigns) | Denied unless owner explicitly classifies them free | Pro-gated if retained and legally/commercially approved |
| Upgrade entry point | Yes | Manage current period / renewal / receipts |

**Interpretation:** Basic supports genuine zero-deposit online booking, but never creates customer gateway payment requirements, no-show charges, captured booking funds, or paid cancellation penalties. Display any full service price as **pay-at-business/offline** without recording it as captured money. A zero-deposit booking on Pro is also allowed. Free users must not be presented with broken financial pages or confusing fake zero balances: show a succinct plan-gated upgrade panel.

**Billing decisions proposed as implementation defaults, not invented commercial commitments:** Pro is prepaid for **one monthly term**, with explicit user-initiated purchase/renewal. No automatic card debit, trial, annual discounts, VAT-inclusive statement, bonus months, agent commission, or refundable subscription promise unless founder approves separate copy/policy. Use repository's existing Persian calendar/time conventions only after verifying exact term boundaries with product. Keep server as authority for timestamp, invoice, currency and entitlement. Every price must have frozen version/snapshot. Tax is computed according to approved merchant policy, explicitly shown before payment, never silently assumed.

### 1.2 Roles and separation

- **Visitor:** reads only published public business profiles, service galleries, and eligible availability.
- **Customer:** separate customer authentication realm; can request/accept/cancel own bookings and pay only eligible Pro providers. Never inherits provider authentication.
- **Provider owner:** manages their own business, services, bookings, CRM, media, print assets and subscription; paid finance actions require active Pro and appropriate identity/bank eligibility.
- **Marketing agent:** independent staff principal with only assigned/scoped records and their own referral/QR assets; cannot impersonate a provider, read unrelated CRM, modify ledgers, or act as super-admin.
- **Super-admin:** highly privileged, MFA-protected, audited business creation/editing/moderation and operational diagnostics; financial intervention only through controlled audited commands and existing finance process, never arbitrary SQL credits.

### 1.3 Explicit non-goals

No newly promised multi-branch/multi-staff scheduling, external marketplace ranking, AI assistant, DMs, reviews, follower system, public chat, no-show penalty engine, arbitrary refund entitlement, automatic agent commissions/payouts, annual billing, or new subscription tiers. Preserve working features currently used in production; remove dead/demo-only routes if safely decommissioned and supported by an audit. Any expansive legacy admin PRD feature outside this document is not a release blocker unless essential for security, money, booking or production operations.

## 2. Feature requirements and acceptance contracts

### F01 — Multiple images on a service with one primary cover [P0]

**Provider UI:** Services → Create/Edit → optional **Service gallery**. Allow multiple JPEG/PNG/WebP images after validating the existing media system; show ordered thumbnails, drag/accessible reorder, replace, delete and **Set as cover**. Upload provides clear per-file progress, retries, accessible error messaging, responsive RTL UI and empty placeholders. The **first successfully attached image becomes primary**. When gallery nonempty, exactly one primary. Removing the primary promotes the next display-order image transactionally; clearing a gallery leaves no primary. No public gallery of draft/private/unpublished services.

**Customer UI:** Service cards show primary crop/cover in an aspect-consistent container; service detail opens swipeable, keyboard-accessible carousel/lightbox with alt text and all images, respecting save-data/reduced-motion. No content shift; graceful failure fallback. No fabricated sample photos.

**Data:** Attach images by `business_id`, `service_id`, `media_asset_id`, `sort_order`, `is_primary`, `created_at` with authoritative ownership. Existing media IDs, bytes and references must retain meaning after migration. Enforce at most one primary per service in DB; enforce at least one in the same transaction when gallery nonempty. Make concurrent cover switches and reorder deterministic via version/If-Match and idempotency. Never delete a media object referenced by profile/posts/other services without refcount-aware handling. Choose a documented **configurable** gallery size limit based on tested storage budget (default proposal: 10 images/service, 10 MiB input each), not as an unsupported product claim.

**API:** Extend existing provider service read/write and public service projection rather than creating a parallel service endpoint. Add upload/attach/detach/reorder/cover operations within the established versioned/idempotent API conventions, and update canonical OpenAPI/generated clients. Public projection returns primary URL + ordered safe gallery metadata; sensitive bucket keys/private URLs must never be returned publicly.

**Acceptance:** 0/1/many image cases; primary switch; deletion replacement; concurrent cover writes; double upload retry; wrong-tenant attachment; duplicate media ID; stale version; unpublished service; offline/reconnect; production thumbnail on Android and iOS. Assert **exactly one** cover whenever images exist, both in DB and public API.

### F02 — Complete provider-approval / handshake bookings [P0]

**Provider setup:** Each active service has a clear mode `INSTANT` or `APPROVAL_REQUIRED`; when multiple services selected, `APPROVAL_REQUIRED` wins if any selected service requires it. Preserve immutable service/price/duration snapshots and actual existing service constraints. Provider can propose a new time or final service quote only within approved booking policies. No unstructured chat required.

**Customer journey:** Select services → preferred free time → authenticates via customer realm → submit booking request with optional short note → see **Waiting for business approval** receipt/status. Provider gets notification and sees request in dashboard/inbox with **Accept proposed terms**, **Suggest alternative** or **Decline**. If provider accepts original terms, customer must still explicitly confirm the final offer; if provider counters, customer can accept or reject. For each new offer revision, show exact services, duration, start time, full offline price, deposit required now, cancellation terms and expiration. A customer can never be silently considered to have consented to changed terms.

**Authoritative state model** (names may map to existing schema, but semantics are mandatory):

`REQUESTED → OFFERED → CUSTOMER_ACCEPTED → (PAYMENT_PENDING | CONFIRMED)`  
`REQUESTED/OFFERED → DECLINED | CANCELLED | EXPIRED`  
`PAYMENT_PENDING → CONFIRMED | PAYMENT_FAILED_RETRYABLE | EXPIRED`.

Use separate immutable proposal revisions and a strict transition table. A stale offer/version returns 409 with latest revision. One confirmed appointment maximum per request; one active checkout attempt at a time; no duplicated calendar occupancy across concurrent accepts. **Do not block a public slot throughout a 24-hour response window.** Show tentative request only. When a customer accepts, revalidate current availability atomically, then acquire existing short appointment/checkout hold (use current five-minute hold unless code/policy requires adjustment). If occupied, return `TIME_UNAVAILABLE`, ask provider/customer to re-propose. Do not take money before the final offer is accepted and a valid capacity hold exists.

**Financial rule:** Basic: deposit forced to 0 and confirmation without gateway. Pro: optional required deposit from authoritative quote; reuse wallet/gateway and existing exactly-once ledger. A late payment must never confirm an expired/replaced offer; unknown payment outcomes remain pending inquiry. Provider Pro expiry after request creation may not retroactively collect an unentitled deposit—recheck right to *start* paid checkout and preserve historical obligations when one already exists.

**Expiry and recovery:** A proposed default request/offer response deadline is 24 hours; make configurable and explicit in UI. Persist deadlines, use durable scheduler/reconciliation, and generate idempotent notifications. Both parties see refresh-safe timeline, accept/reject actor, revision, expiry and next steps. Authorization and time-zone logic use DB UTC plus display in Asia/Tehran and current Jalali support. Customer cancellation or provider denial releases temporary holds and refunds/resolves payments per frozen accepted policy, not new default charges.

**Acceptance matrix:** instant booking unchanged; Basic+approval+0 deposit; Pro+approval+deposit; alternative time; changed service quote; multiple services; simultaneous customer accepts; conflicting manual appointment; provider refuses; customer refuses; duplicated webhook; process crash before/after capture; expired offer/payment return; provider plan expires mid-flow; unread/reopened mobile; cross-tenant and cross-realm denials. Persist one canonical event timeline, avoid duplicate SMS.

### F03 — Two-plan subscription authority and complete Pro purchase [P0]

**Source of truth:** Implement a versioned server-side entitlement service used by **all** provider write APIs, booking quote/payment paths, admin mutations, workers and client projections. Do not trust React hiding controls. Replace the old purchasable Basic catalogue with `basic-free` + `pro-monthly-v1` (990,000 Toman). Retain historical catalogue snapshots for reading/refund/inquiry. Ensure no old Basic checkout or bonuses remain active through a stale endpoint, cached static JSON or retained job. Protect transition using migration, tests, and a one-time inventory of affected businesses/orders.

**States:** Basic; Pro active (start/end); Pro renewal pending; Pro expired/lapsed; suspended/revoked with audit reason; exceptional time-bounded admin grant if explicitly approved. `EXPIRED` stops new paid intake/financial top-ups, but **never erases earned balances, prevents legally owed payout/refund/reconciliation, cancels accepted paid bookings, deletes customer data, or hides historic receipts**. Display read-only historic finance and safeguarded withdrawal/reconciliation path for existing obligations even after lapse, subject to KYC and legal rules; prohibit new financial intake until renewal.

**Upgrade flow:** Provider subscription page → compare Basic/Pro and exact amount/date → CTA `ارتقا به پرو` → server creates idempotent order bound to provider account, business, immutable price snapshot and purchase purpose → checkout through existing Vandar integration → redirect/return URL → **server** verifies payment/inquiry independently → exactly-once capture + subscription grant + invoice → Pro becomes active → transaction receipt and renewal controls. Decline/failure/timeout leaves Basic; refresh/retry never duplicates charge/grant. Payment webhook/return values are hints, not financial truth; signed, verified and reconciled against gateway.

**Term policy:** Before build, confirm the existing repository's Persian-month renewal convention (calendar month vs fixed 30 days) and document one decision; do not silently mix both. Display expected end date and time before purchase. Renewal extends from max(now, current end) without losing previously paid time. Subscription income is **platform revenue**, not provider/customer wallet money. Gateway minimum/fees/tax must be confirmed. No stored card auto-charge by default.

**Enforcement:** Permission check happens at DB/backend transaction boundary for service deposit `>0`, paid quote, payment authorization, paid checkout creation, provider wallet top-up, new paid money intake, finance settings/actions and all retained premium features. For Basic provider, force/validate `deposit_rial=0`; attempting tampered API with positive amount returns `PLAN_UPGRADE_REQUIRED`. A successful Pro lapse must not mutate historic service prices/deposit snapshots; positive-deposit services can remain stored but new paid booking is gated. Public UI must exclude non-bookable paid options or offer a truthful provider action to change deposit to 0; never show customers an unusable paid checkout. The free plan always remains free and usable.

**Plan test suite:** purchase initiation, duplicate return/callback, paid invoice, mismatch of amount/business, renewal extension, partial capture unknown, refund/reversal, failed payment, lapsed plan, simultaneous renewal, stale entitlement cache, admin update, downgraded business with pending paid booking, invalid quote, old-price snapshot, migration of old Basic purchases, and admin/agent fraud attempts. Every flow asserts ledger balance invariants.

### F04 — Provider wallet, incoming deposits, bank/KYC, payout [P0]

Reuse `api/internal/money`; do not invent another wallet. Separate **customer wallet**, **provider earnings/payout balances**, and **platform subscription revenue**. Support Pro provider balances (pending vs available), booking deposit allocations, permitted top-up if existing policy requires, refund, transaction statement and payout requests. Reuse identity/bank validation, step-up OTP, existing journal/source lots and external statement reconciliation. Pending/unsettled income cannot be withdrawn. Never classify manually recorded cash as captured electronic money. All journal movements are balanced, immutable, idempotent and reconcilable. Payouts/refunds stay operational for preexisting obligations after Pro lapses. Verify actual Vandar merchant and banking capabilities before announcing production availability; any unverified payout mechanism remains an explicitly blocked go-live gate rather than a fake button.

### F05 — End-to-end super-admin business control [P0]

Within existing `admin.vaghty.com` MFA-protected staff console, super-admin must search/filter/paginate businesses; inspect owner, ownership/claim status, profile/publication/readiness, service gallery, booking counts, plan status, wallet eligibility and operational notifications. Create businesses manually with name, username, contact/owner phone, description, address/location, categories where current schema permits, services and operating hours; edit/archive/restore and moderate published state with audit trail. Creation does **not** claim phone ownership or bypass customer/provider OTP. Existing provider account with matching normalized verified phone must remain intact; when owner logs in after creation, their exact saved business is recovered. Support stale edits (409), reason-coded sensitive updates, safe archiving (no deletion of booked obligations), admin impersonation **not allowed** without separately approved controlled support mechanism. Financial correction must be a separate audited maker-checker operation, not an editable balance field.

Acceptance: duplicate provider detection, concurrent creation, existing phone collision, immutable owner claim, service/media changes appear publicly only when published and eligible, wrong role cannot edit, action is logged with before/after IDs and actor, provider sees admin-prepared content after genuine OTP.

### F06 — Agent referral-to-Pro subscription QR [P0]

Marketing agents receive a dedicated `My referral links / QR` panel (scoped to their identity) using existing `marketing_referral_codes` and agent role. Generate unique opaque or signed referral URL pointing to a canonical **Vaghty-hosted Pro upgrade landing page**, not a raw gateway URL with amount in the query. If the scanner is not logged in, preserve attribution through OTP login safely; ask them to choose/verify the business they own, show **Pro 990,000 Toman/month**, then explicitly click to purchase. After server-created order, redirect to payment gateway. A mere QR scan does not authorize a charge and cannot grant Pro.

Agent can display, copy, download PNG/SVG/PDF QR and optionally generate a QR targeted to an assigned business through a server-authenticated scoped action. Log scan-to-page, checkout start, verified paid subscription (privacy-minimized and attribution-snapshot based). Never trust `agent_id` from client, do not expose another agent's codes, do not auto-compute/pay old 90% commission: any commission schedule must be separately approved. Admin may manage agent assignment, codes and suspension, inspect genuine successful conversions, and revoke invalid links without mutating historical attribution.

### F07 — Bulk contacts import + select all [P0]

Build on existing `web/components/provider/contact-import.tsx` and `api/internal/shop/client_import.go`. Provider opens **مشتری‌ها → وارد کردن مخاطب‌ها**, chooses **Select from device**, CSV, or VCF. On supported browsers, request multiple contacts through the permissioned Contact Picker. The operating system controls its picker; **do not claim the web app can select every device contact without user interaction**. On browsers where native picker cannot select all or is unsupported, display clear CSV/VCF export instructions and an import-from-file fallback. After returned rows or file parsing, offer **Select all eligible**, **Deselect all**, row selection and a count; enable a single **Import selected contacts** action that internally processes existing bounded 100-item API batches with progress/resume semantics—not a single unbounded request.

Preserve per-provider tenant isolation, Iranian number normalization, repeat imports as insert-only, details and notes, archived status, identity boundaries, consent boundaries, partial failures and accurate summary (created / already existed / duplicate / invalid). No bulk SMS is automatically sent and importing cannot grant marketing consent. Validate 10k-row/import cap and 5 MiB file cap against existing code; preserve manageable device behavior, visibility and cancel/resume. E2E Android Chrome + iOS/Safari fallback + desktop file import; test 0, 1, 100, 101, 10,000, duplicates, invalid numbers, mixed RTL digits, refresh and flaky network.

### F08 — MinIO object storage and optimized delivery [P0]

**Baseline:** Existing `api/internal/media/` stores images as Postgres `bytea`. Build a single media abstraction used by service galleries, avatars, posts, stories and any *explicitly retained* videos. Store authoritative asset metadata/references in Postgres; store bytes/processed variants in a private S3-compatible MinIO bucket, with narrow object keys and no public bucket listing. Restrict network/IAM to application roles. Use short-lived uploads/download signatures or authenticated Go proxy as warranted by the trust model; public media only after business+service/content visibility checks. Never expose permanent private raw object paths.

**Processing:** Validate magic bytes, dimensions, encoding, quotas and file length server-side; strip EXIF/geolocation; create deterministic cover, thumbnail and high-DPI variants (e.g., WebP/AVIF where decoder/device support exists with original-safe fallback); use responsive `srcset`, lazy loading for offscreen images, fetch-priority for the true above-the-fold hero, immutable hashed objects plus safe caching and a placeholder/fallback. Video support only for existing/released surfaces: validate type/duration/size, protect private access, derive poster and supported stream format without inventing a media-sharing feature. Limit transcode concurrency and resource use. Do not inline binary into API JSON.

**Zero-loss migration:** (1) inventory object count and DB references; (2) deploy dual-read (MinIO first with DB fallback) while all new writes use object storage; (3) idempotent batch backfill bytes with SHA-256/checksum and content-type validation; (4) compare per-business counts, referential checks and bytes and prove rollback; (5) flip read preference; (6) run for an approved observation period; (7) only then independently authorize deletion of migrated Postgres bytes via a **new** additive migration/cleanup; never run a destructive bulk delete in same release. Orphan cleanup is delayed, reference-aware, auditable, dry-run-first. Bucket versioning/lifecycle and **off-host backup/restore test** must be established. A MinIO container on the same server improves control, **not host-failure availability**.

**Acceptance:** cross-tenant blocked read, draft/media privacy, concurrent primary cover update, unreferenced garbage collection, duplicate upload retry, migration interrupted at each phase, MinIO outage, bad objects, cache invalidation, realistic phone-network image metrics, full restore of DB+objects with matching reference count. New gallery cannot go live with MinIO read/write not proven.

### F09 — Finalize transactions, SMS to both sides, push notifications [P0]

**Business event model:** For requested, offered, accepted, declined, confirmed, payment verified, rescheduled, cancelled, refund initiated/completed, and booking reminders where implemented, emit a *durable transactional outbox event*. Derive the two recipients from authorized customer/provider identities and the event; do not send duplicate semantic notices because both HTTP and worker observed the same transition. Provider in-app inbox and customer receipt/status are the source of truth; SMS/FCM are delivery channels.

**SMS:** Reuse existing Kavenegar adapters, current queue/outbox, consent and templates. Booking-critical operational texts to customer/provider are distinct from promotional campaigns and marketing opt-in; comply with vendor/regulatory restrictions. Never promise a free per-business SMS quota without founder policy. Make each message Persian RTL, concise, and contain only safe information: provider name, date/time, event and safe link; never expose wallet tokens, OTP or private notes. Persist vendor accepted/rejected/unknown outcome, delivery states, retries, budget caps and dedupe. Dead-letter/reconciliation catches unknown outcomes without duplicate paid sends. Show transactional send status in admin, never fabricated `delivered`. Preserve cancellation and rescheduling accuracy. Test real consenting handsets with live provider and explicit spending approval; mock tests are not vendor acceptance.

**Firebase FCM:** Reuse existing `/sw.js`, `web/lib/notifications/push.ts`, `api/internal/push/fcm.go` and token registry; do not register a competing service worker without evaluating the current design. Enable web-push on HTTPS; request consent *only after a provider/customer action*, persist tokens scoped by realm/device, handle token renewal/revocation/invalid tokens, foreground refresh and background visible notification. Send generic notification titles/body only, with authenticated deep links to private inbox/receipt. Server uses FCM HTTP v1 and service account with least privilege, stored as secret mounted outside source control. Do not confuse FCM acceptance with physical delivery. Fallback: in-app always, optional SMS if authorized and budgeted; blocked browser notification permission does not block a booking.

**Required credential handoff blocker:** Stop before live FCM activation and explicitly ask founder/operator to provision: Firebase project ID, Web API key, Messaging Sender ID, Web App ID, Web Push/VAPID public key, and a server service-account JSON via secure secret mechanism. Verify FCM API enabled and allowed origins, webpush compatibility, and credentials project matching; never ask to paste the private key into a GitHub issue/chat/PR. Record where secrets are mounted, rotation process and live device test evidence. If absent, keep FCM safely off while in-app works; label release blocked for FCM completion, not done.

**End-to-end scenarios:** both roles see state after navigation/reload, delayed or failed SMS, push disabled/unsupported, duplicated event/retry, 2 devices/user, revocation, background Android PWA, installed iOS PWA if supported, offline-to-online, private data redaction, cancellation/reminder race and account removal. Record actual handset/carrier and delivery receipts separately.

### F10 — Provider business QR, printable PDF and branded assets [P1, required for launch]

Business Settings → **Share my business**. Resolve canonical public route `/business/@username` on `https://vaghty.com` (or verified custom domain if already supported); show dynamic QR plus human-readable short link; copy/share/download options. Offer an exact clean downloadable **print-ready PDF** and rendered PNG/SVG templates for: square social card, portrait story, portrait printable appointment/business card, and A4 sheet of multiple small QR cards. Template customization is intentionally narrow: verified business name, logo/avatar/primary image, optional phone/address only if already approved for public display, a brand accent color, headline `رزرو آنلاین`, canonical link and scan-safe QR. Do not invent ratings, testimonials, discounts, clients, packages or external reviews.

Build consistent RTL design, vector QR with error correction, minimum white quiet zone, high-contrast QR, 300-DPI or vector print assets, bleed/safe area where applicable, Persian shaping and embedded/licensed fonts. Preview and export must match; accessible fallback QR link as text. The downloadable PDF must not expose customer data or private admin details. Changing username/domain invalidates or redirects previous shared QR to the current canonical location using current alias rules. Test print 100% on A4 and actual phone scan at practical physical QR size, dark/light templates, long Persian names and offline-generated exports. Use existing QR libraries if suitable; avoid unnecessary new rendering services.

### F11 — Finish, simplify and remove unfinished in-scope UX [P0/P1]

Audit *every reachable* provider, public customer, admin and agent route, menu, dialog and CTA. Produce a route/action inventory with `LIVE_PASS`, `BROKEN_REPAIR`, `NOT_RELEASED_REMOVE`, `POLICY_GATED` and `EXTERNAL_BLOCKED` statuses. Anything visible/promised must have a complete success/error/empty/loading/auth/expired/offline state. Remove dead demo controls, double-submit opportunities, confusing finance access, placeholder counts, outdated Basic prices, future Pro labeling and inconsistent billing/plan copy. Preserve essential business workflow: sign in/OTP → create profile → services/media/hours → booking → notifications → calendar/client list → share → optional upgrade. Protect money/tenancy and accessibility while changing visual design; minimal, mobile-first Persian RTL and fast startup. No sitewide redesign unless directly necessary.

## 3. Backend data, APIs and domain rules

### 3.1 Schema change classes (illustrative, map to real schema after audit)

- **Service images:** `service_media` join/reference with `business_id`, `service_id`, `asset_id`, `position`, `is_cover`, version and timestamps; unique cover and ownership constraints. Reuse current `media` metadata.
- **Booking handshake:** `booking_requests`, immutable `booking_offer_revisions`, `booking_request_events`, foreign keys to canonical appointment/checkout, deadline, acceptance actor/version; no secondary booking truth.
- **Subscription:** plan/version catalogue, `subscription_orders`, `subscription_entitlement_intervals`, invoice/payment-purpose association, referral-attribution snapshot, audit status. Retain historical terms with explicit compatibility adapter.
- **Media:** storage provider, object key, checksum, size, MIME, variants, visibility/references, migration state. Objects cannot be public merely because they exist in bucket.
- **Agent QR:** reuse existing referral code table, add bounded link metadata/attribution only if needed; do not duplicate agent identity or introduce commission by default.
- **Outbox:** reuse event/outbox tables for durable SMS/push with unique semantic event and per-recipient/channel attempt. Record unknown/sent/delivered separately.

Apply strictly numbered **new** additive migrations after the repo's current highest migration (currently observed through `046`; recompute at implementation). Never modify applied historical migration bytes. Use transactional/online-safe indexes and staged backfill; plan locks/rollback compatibility.

### 3.2 API contract guidelines

Respect existing `/v1` route naming, CSRF+Origin, cookie realm, idempotency keys and If-Match/version semantics. Proposed *capability families* to reconcile with real OpenAPI, not a mandate for duplicate endpoints:

| Actor | Operations / contract |
|---|---|
| Public | current plan catalogue showing only free Basic + paid Pro; public service gallery + cover; public request/availability previews |
| Provider | service-gallery upload/attach/sort/cover/remove; booking request list/respond; subscription order create/status/receipt/renew; business QR/template generation; CRM import |
| Customer | create/read/cancel request, view/accept/reject versioned proposal, confirm valid hold/checkout, read receipt |
| Admin | audited business create/update/claim-prep/archive, plan view, active subscription and genuine payment inspection; agent assignment and referral management |
| Agent | own referral list/create/revoke where authorized, QR export, own scoped conversion counts |
| Workers | verify payment, reconcile ledger, expire handshakes, send outbox, retry unknown vendor state, media migration jobs |

Required HTTP responses: explicit `401` missing realm; `403` wrong actor/scope/plan; `409` state/version/capacity collision with latest safe state; `422` validation; safe `429` rate limit; `503` dependency unavailable. Correlation ID for every command and audit. Prices as canonical decimal-string **Rial integer** in APIs, Toman in Persian UI with unambiguous label. Treat zero as an actual amount, never missing field. Never trust client-supplied calculated deposit, elapsed subscription time, staff identity, accepted quote or payment status.

### 3.3 Business invariants

1. **Exactly one** cover for a nonempty service gallery; service/business/media ownership enforced at DB and API boundary.
2. One active booking/checkout and at most one confirmed appointment per handshake; no overlapping confirmed slots under contention.
3. Every provider-approved changed offer requires customer confirmation at the final quote/version; payment follows only valid consent + capacity.
4. Basic can persist only **0 Rial deposit** for newly created/updated services and cannot create a paid customer checkout, provider top-up or new paid intake.
5. Subscription success requires verified gateway capture and exactly-once subscription benefit; subscriptions do not credit business wallets.
6. Financial ledger never goes negative/imbalanced, payouts/reservations are exclusive, unknown outcomes cannot be forcibly failed, and historical obligations survive lapse.
7. Provider/client/agent/admin scopes never overlap merely from matching phone or query parameters. Native contact import creates no customer account or consent.
8. Private media, payment references, OTP and device tokens cannot leak through public pages, logs, image cache, downloadable assets or notification content.
9. Public QR and agent payment QR always lead to a safe canonical Vaghty path; they never encode an unverified payment promise.
10. Every claimed live capability has measurable evidence on the deployed SHA with production-mode configuration (not fixtures).

## 4. Security, privacy, financial safety

- Enforce tenant RLS and explicit realm checks on all paths including admin service edits, photo attach, agent QR generation, imports, receipts and async jobs. Negative real-Postgres tests for cross-tenant IDs are mandatory.
- Keep existing secure cookies, CSRF, admin TOTP/MFA, Argon2id, audit and step-up authentication; add rate limits and replay resistance to sensitive new commands. No bypass via feature flag or forged `plan=pro` client field.
- Treat personal phone/CRM data, booking notes and private negotiation attachments as protected fields. Encrypt/retain/deidentify by existing policy; least-privilege staff reads; no raw PII in analytics or push.
- Validate file MIME by content, not extension; constrain image decompression bombs, malformed PDFs, CSV injection and contact import size. Disable active content/SVG upload unless rigorously sanitized and restricted.
- Audit payment and subscription state transitions by canonical payment ID, immutable order and reconciliation evidence. Gateway return alone never marks success. Use test merchant in staging, verified live transactions only after owner authorization.
- Production secrets stay in restricted secret files/store/host mounts, never `NEXT_PUBLIC_*` except genuine Firebase public web settings. Rotate compromised credentials, preserve old encryption keys needed to read existing ciphertext, and prove encrypted backup restores.
- Implement privacy notice/data retention/access deletion policy compatible with applicable deployment/user jurisdictions and payment-record retention. Do not promise regulatory compliance without review.

## 5. Performance, infrastructure and operations [P0]

### 5.1 Capacity and availability architecture

**Immediate baseline:** Profile live host resources (CPU, RAM, disk, filesystem, storage latency, network, swap, container limits, Postgres statistics, Redis usage, access logs, current uptime, error budget). Get production-process ownership via read-only `docker ps`, `systemctl`, `ss`, `ps`, nginx config and compose inventory. Determine whether `web` is static served by Go, `admin` is an independent Next container, and which finance/notification workers are production-critical. Don't assume all extra processes are disposable.

**Deployable topology:** Nginx/TLS reverse proxy; stable frontend static assets and admin process; stateless Go application instances where safe; private Postgres, Redis and MinIO; dedicated worker role(s) with distributed locks; read-only observability stack as appropriate; off-host encrypted backups and restore exercises. Enable health/readiness/liveness, structured logs, rate limiting, timeouts, DB pool sizing, graceful drain, restart policies, resource quotas and alerts. Use content compression and correct cache-control for public immutable assets vs private APIs. CDN optional only where availability and image-delivery benefit is measured.

**High availability distinction:** Two Go replicas on one host mitigate process failure only; they do not protect against host/network failure. For genuine host-failure tolerance: second failure domain, load balancer, replicated/managed Postgres, durable MinIO erasure/replication or supported external object store, protected Redis dependency, failure-testing and documented failover/RPO/RTO. **Do not claim HA until the second failure domain is funded and verified.** If only one host is available, deliver hardened single-host service with off-host backups and clearly label remaining infrastructure limitation.

### 5.2 Proposed measurable release gates (validate after baselines)

| Metric | Initial release target / required evidence |
|---|---|
| Availability | Monitor and target **≥99% monthly** for public booking and logged-in provider availability, with synthetic probes and error-budget incident reporting; not established by one test |
| Public gallery/business page | LCP ≤2.5s on representative mobile 4G / mid-range phone; CLS ≤0.1; no oversized original images in cards |
| API read path | p95 ≤500 ms under agreed steady synthetic load on measured hardware (exclude vendor roundtrips and report separately) |
| Booking/handshake writes | p95 ≤1.2s for own server processing under agreed steady load; correctness and zero overlap more important than latency |
| Error rate | <1% unexpected application 5xx during load/soak, zero invariant failures or incorrect money state; expected 409/429 measured separately |
| Load baseline | **Proposed** 50 read RPS + 10 write RPS, 200 simulated active sessions, 3× burst for 15 min, 2-hour soak; adjust based on actual target customers and baseline profile |
| Recovery | Demonstrated deploy rollback, DB+MinIO encrypted restore, worker crash recovery, DNS/TLS renewal checks; record actual measured RTO/RPO |
| Finance/SMS | 100% deterministic ledger and event-idempotency invariants across duplicate callbacks, transport retries and process death; live external acceptance documented separately |

These are acceptance **targets**, not observed results or commitments to arbitrary traffic. Never pressure-test production PSP/SMS endpoints or real user data. Staging must mirror production configuration and representative **synthetic** data. Benchmark CPU/memory/DB connections/cache miss, disk queue, request p50/p95/p99, error types and queue lag. Test read-heavy, bookings collision, images, login bursts, worker races, MinIO slow/unavailable, DB reconnect and graceful pod/container replacement.

### 5.3 Clean only confirmed obsolete processes

1. Produce read-only host manifest: systemd units, Docker containers/images/volumes/networks, nginx sites, cron jobs, sockets, ports, mounts, backup/monitoring tasks, resource consumption and owning application.
2. Classify `KEEP_PRODUCTION`, `KEEP_HOST_CRITICAL`, `KEEP_SECURITY_BACKUP`, `CONFIRMED_OBSOLETE`, `UNKNOWN_OWNER`; **unknown means keep** until identified. Show the founder a deletion/change list and expected memory/disk recovery.
3. Verify backups and service stop/dependency graph, then remove only **approved** obsolete Vaghty-related containers/units and clearly unreferenced images. Never `docker system prune --volumes`, `docker compose down -v`, blanket `pkill`, indiscriminate port-kill, deleting shared databases, or stopping certbot/SSH/monitoring.
4. Confirm zero unexpected listeners, needed processes restart after reboot, alerts work, and resource headroom improves. Save before/after evidence, stop list and rollback details.

### 5.4 Release pipeline

- Unique immutable release image SHA/tag per `api+web` and `admin`, verified source match, pinned dependencies, SBOM/dependency/secret scan and known vulnerability dispositions.
- Run test matrix and migrations on isolated disposable DB; never point CI unit/integration destructive tests at production.
- Capture backups and restore rehearsal; additive migrations first; deployment in batches with readiness gate; protected feature-flag activation for financial and vendor pathways.
- Zero/low-downtime web/admin promotion, worker lease handoff, rollback compatible schema and old image retained. On failure halt, alert and restore previous *compatible* image; never erase captured ledgers.
- TLS certificate validation, DNS, host header/security headers, static-cache correctness, failed-route behavior, actual Android client journey and admin MFA smoke before owner declares live.
- Monitor first operational window for 5xx, slow requests, DB/MinIO/storage failures, booking collisions, stuck holds, unknown payments, notification backlogs, memory/CPU and failed renewals. Create incident runbooks and alerts.

## 6. Testing and acceptance strategy

**Test layers:** static typecheck/lint/vet, pure unit tests, real isolated-Postgres transaction/race tests, API/contract tests, deterministic gateway/SMS/FCM fakes, full browser E2E Playwright on mobile emulation + real devices, deploy rehearsal and controlled external vendor certification. Make no fake completion claims if vendor credentials or human cardholder confirmations are missing. Prefer current `make test`, `make verify`, `make test-e2e` and existing per-project commands; exact commands must come from checked-out repo. Capture exit codes, commit SHAs, environment and fixture configuration in evidence.

**P0 adversarial matrix:**

- 2 customers attempting last slot; concurrent provider manual booking vs handshake accept; expired quote; offline tab; repeated approval click.
- Duplicate subscription callback; paid return without verified PSP capture; wrong merchant amount; two simultaneous renewals; subscription expires while checkout/booking and payout pending.
- Basic bypass through POST with positive deposit; hidden UI deep-link; stale cache; attempted wallet top-up, provider payout from new funds and paid service creation. No server-side bypass.
- Existing Pro booking paid before lapse; refunds, settlement and history remain accurate and accessible.
- Wrong-tenant media asset ID, bucket object URL, service ID, customer request, admin link, agent referral URL, contact import and invoice.
- Cross-service primary cover race; deleting cover, archived service, MinIO backfill crash, source bytes restore, MinIO outage.
- SMS/FCM sender crash before/after vendor acceptance, multiple devices, token expiry, unsubscribed promotional recipient, user denies push, stale reminder after cancellation.
- QR forged price/referral, stale username alias, invalid agent, malicious deep link, Persian/Latin digits in name and number, print-and-scan accuracy.
- Admin MFA, scope regression, owner account claim after admin-created business, rate limits, audit after rejected commands.
- Resource exhaustion/slow dependencies during staging load; no double charge/book, no negative balance, no skipped admin audit.

**Release blocker definitions:** `BLOCKER` = money/data/security bug, cross-tenant exposure, unreconciled ledger, confirmed overbooking, broken critical booking path, no verified backup/rollback, broken auth, missing FCM credentials when FCM is declared required, mandatory live vendor acceptance not performed. `MAJOR` = broken required launch UX, contact import, QR, failed measurable load/performance target. `MINOR` = cosmetic accessible fallback, copy, non-core improvement. No unresolved blocker or major is acceptable for launch. P2 non-goals must be explicitly removed, not kept as visible dead features.

## 7. Dependency-ordered implementation plan (single orchestrator)

**Phase 0 — Foundation, inventory, freeze (no write to prod):** Clone/read pinned `main`, check dirty worktrees and existing branches; capture actual deployed SHA and read-only process topology; map API routes and migrations; create full launch route/feature matrix; check old priced-Basic business/order records; gather baseline metrics and production risk register; establish PRD change log. Deliver `docs/launch-2026-11-21/00-audit.md`, task ledger and no-data-loss plan. Exit: all unknown operational dependencies enumerated and written migration/rollout plan approved.

**Phase 1 — Commercial domain and DB guards:** Build/verify new Basic/Pro catalogue, frozen invoice terms, entitlement middleware/domain service, grandfathering/transition design and legal/term decision gates. Add migration+unit+real-DB concurrency/authorization tests. Existing paid bookings and wallet operations unaffected. Exit: all free/pro access cases enforced backend, old catalogue new-sale endpoints blocked, no unexpected charges.

**Phase 2 — Service gallery and MinIO groundwork:** Add storage abstraction, new writes and dual-read, variant pipeline, service-media schema + UI/API + public image carousel, observability. Keep old bytes. Backfill safely and verify checksums; stage flag. Exit: cross-tenant/media migration/performance tests pass and rollback works.

**Phase 3 — Negotiated booking handshake:** Implement server state machine, revisions, holds, provider/customer UI, notification outbox events, expirer and tests. Exit: all direct/approval Basic and Pro journey tests, collision/refund retries and deep-link resume pass.

**Phase 4 — Pro purchase + money:** Integrate subscription order/capture/grant/reconciliation and Pro-only provider money; admin finance views, upgrade paywall UX, customer paid booking. Exit: real-DB financial invariants and staging PSP tests; live PSP tests need cardholder/merchant authorization before live enable.

**Phase 5 — Admin, marketing agents, contacts, share:** Finish audited manual business provisioning, role-scoped referral QR and verified purchase attribution; native/contact-file select-all UX; business public QR, preview/export and print cards. Exit: RBAC negative suites, after-OTP ownership, import 10k and QR physical scan pass.

**Phase 6 — SMS/FCM and complete UX:** Wire outbox to booking lifecycle, verify live Kavenegar/FCM after securely obtaining credentials, then complete route/action audit and remove dead content. Exit: verified both-party booking notices, no duplicated event, real-handset push evidence, all in-scope reachable actions have truthful states.

**Phase 7 — Hardening and load certification:** Run comprehensive CI, real PG race suites, browser suites, device acceptance, security/privacy scans, staging fault injection, capacity/soak test, restore/rollback exercises, and fix all P0/P1 failures. Exit: evidence-linked test matrix and signed-off deployment package.

**Phase 8 — Production rollout and cleanup:** Backup, immutable image promotion, additive migrations, low-risk flags first, phased payment/FCM enable only after gates, synthetic health checks, active metrics, rollback readiness. Inventory and remove only founder-approved obsolete services; verify reboot behavior and 99% monitoring SLO instrumentation. Exit: owner acceptance report with deployed SHA, green checks, real vendor receipts, performance figures, runbooks and any explicit external constraints.

**Dependencies:** F01→F08 integration; F03→F04→paid F02; F02→F09; F03→agent F06; F05 independent after domain guards; F07 independent after CRM verification; F10 independent after canonical profile/QR URL contract; release after all P0/P1 acceptance. Parallelize only non-overlapping files and low-conflict interfaces. Root orchestrator owns schema numbering, shared API contracts, README and deployment.

## 8. Agent orchestration charter — efficiency, evidence, no noise

### 8.1 One controlling agent

**Orchestrator:** single integration owner operating the repo, planning ledger, schemas, shared contracts, branch protection decisions, CI, deployment approvals and final acceptance. Use user-requested **GPT-6.1 Sol with medium reasoning effort if actually selectable in the coding environment**; model names/effort modes are runtime configuration, not assumed available. If unavailable, use best supported equivalent and record change. No autonomous agent may promise work it cannot execute or silently approve payment/live infrastructure mutation.

**Subagents (bounded roles, not permanent chat personas):**

| Lane | Focus | Owned boundaries |
|---|---|---|
| A — Entitlements + billing | Pricing, subscription migration, plan checks, verified order/grant | `api/internal/subscription`, relevant money integration; root approves shared money/schema |
| B — Booking | Handshake rules, revisions, provider/customer booking UI | `api/internal/shop` booking + `web/components/booking`; root owns public OpenAPI |
| C — Media | MinIO abstraction, backfill, service galleries and image performance | `api/internal/media`, service media UI; no destructive cleanup |
| D — Admin + agents | RBAC, manual business creation, agent referral QR | `api/internal/admin`, `admin` |
| E — CRM + creative assets | Select-all imports, business share QR/cards/PDF, Persian/RTL tests | `web/components/provider` scoped files |
| F — Notifications | Outbox, Kavenegar/FCM, delivery and permission recovery | `api/internal/{notify,sms,push}` + scoped client push |
| G — Independent verification | Security, DB race, cross-tenant, accessibility, load and release evidence | Read/review/test by default; fixes through assigned minimal patches |
| H — Operations | Deployment, observability, backup/restore, process inventory | `deploy/`, Compose, docs; never executes destructive production changes without approval |

### 8.2 Work protocol

1. Root opens a single source-of-truth task ledger `docs/launch-2026-11-21/TASKS.md`, with task ID, dependencies, owner/lane, exact files, contract, tests, risk, status, commit SHA, evidence links and blocker. Root assigns **one bounded task per subagent** at a time; no duplicate edits of shared migrations/router/contracts.
2. Each subagent starts by reading relevant code and tests. Return only: **discovered state; change plan; exact files changed; tests run/results; unresolved blockers; commit SHA or patch**. No duplicated multi-page strategy essays, motivational filler or repeatedly rereading entire docs.
3. Task implementation must include a failing/characterizing test for behavioral change when feasible; small focused patch; API and DB compatibility; real authorization tests; update docs only where contract changes.
4. Agent cannot self-approve production deploy, vendor money movement, irreversible migration, secret handling, price/term policy or removal of unknown host resources. Root escalates one actionable owner decision with options and safe default.
5. Root integrates frequently, runs targeted checks, resolves merge conflicts and verifies no agent overwrote user edits. Use feature branches/worktrees, unique named branches, one migration registrar; don't reset/stash/force-push uncommitted user work.
6. If a task is already implemented, **prove** it with code and tests, then mark `VERIFIED_REUSE`; do not rewrite. If blocked by external vendor credential, implement non-secret scaffolding/tests, mark `EXTERNAL_BLOCKED` and stop precisely at activation step—not `DONE`.
7. Create concise evidence in `docs/launch-2026-11-21/evidence/<TASK-ID>.md`: exact SHA, commands, exits, test count/skip count, real/fake distinction, relevant metrics, screenshot paths if captured, and gaps. No large verbose raw logs in prompt context; store in external artifact path.
8. Completion requires the root's **integrated release gate**, not a subagent's self-report. Close ledger task only after independent confirmation; unresolved changes remain visible until fixed or explicitly out of scope.

### 8.3 Compact subagent task template

```
Task: <ID and one concrete result>
Baseline SHA: <verified HEAD>
Ownership: <exact folders/files>; do not modify other lanes
Reuse first: <existing components/tests to inspect>
Contract: <input/output, DB invariants, roles, entitlement, error paths>
Acceptance: <3–8 objective assertions>
Tests: <specific repo commands + required real-DB/device checks>
Constraints: preserve history, no live vendor calls, no secret print,
             additive migrations, no user edit overwrite
Return: changed files, SHA, tests+exit, evidence path, blockers only
```

### 8.4 Command and token discipline

- Inspect once, cache relevant findings in task ledger. Use `rg`, small file reads and focused test suites before full CI; avoid repeatedly dumping entire repo/lockfiles/logs.
- No speculative rewrite/feature expansion. Existing abstractions before dependencies. Bounded concurrency to prevent database test collisions and CPU memory pressure.
- Root decides what to do next from dependencies and verified state; no agent starts an unapproved P2 feature. If multiple options, default to smallest reversible one preserving security and financial correctness.
- Use medium reasoning only where configurable. Model output verbosity ≠ code quality; spend computation on concurrency/security and actual tests rather than status prose.

## 9. Deliverables checklist (must exist at close)

- [ ] Updated canonical plan/pricing contract and customer-facing accurate Basic/Pro copy in Persian, exactly two plans.
- [ ] Versioned migrations, current OpenAPI, provider/customer/admin clients/types, backend authorization tests.
- [ ] Multiple-image service gallery with exactly one cover, customer carousel and MinIO object migration/restore proof.
- [ ] Approval-required request lifecycle with explicit revisions, both-role consent, valid hold/payment recovery.
- [ ] End-to-end Pro buy/renew/verified receipt and Basic entitlement denial across APIs, jobs and UI.
- [ ] Pro provider finance lifecycle plus historic funds access after lapse; documented genuine PSP acceptance.
- [ ] Admin manual business/owner account provisioning, safe editing/audits, marketing agent Pro QR and scoped conversion tracking.
- [ ] Native-select + file-select-all contacts import, dedupe/progress/recovery and platform fallbacks.
- [ ] Booking-critical both-party SMS, in-app and Firebase push, credentials securely provisioned, real device/vendor evidence.
- [ ] Business QR print PDF and custom branded image templates, real-world scan/print proof.
- [ ] No in-scope dead navigation/CTA, broken auth, misleading disabled/hidden paid functionality or stale old commercial terms.
- [ ] Real staging load/soak/failure/restore/rollback reports, deployed SHA and observability dashboard/alerts.
- [ ] Only approved production services remain active on server, with change list, backup, reboot proof and cleanup rollback.
- [ ] Runbooks, incident response, secret rotation and final founder-facing evidence report.

## 10. Founder/operator decisions and secure handoffs

**The coding agent should implement safe defaults and gather these *only when needed*, not interrupt every phase:**

| Gate | Minimum specific decision/input | Safe behavior until resolved |
|---|---|---|
| Old Basic purchases | How to honor any outstanding prepaid Basic rights on change to free Basic / new Pro | Preserve existing entitlements/history; do not revoke or automatically charge |
| Pro billing term/tax/refund | Persian-calendar exact month/end, VAT presentation, refund terms; approval of 990k Toman price copy | Build immutable quote and test order, disable live sale activation |
| PSP merchant acceptance | Production Vandar credentials/callback, approved cardholder payment/refund/payout verification | Mock/staging and read-only reconciliation only; no real charges |
| Provider withdrawal legal/KYC | Verified business bank requirements, withdrawal rules, allowable top-up behavior | Keep payout disabled until certified; preserve existing funds |
| Firebase | Public Firebase web config, Web Push/VAPID key, project ID; **private service-account JSON through secure secret mount only** | Keep inbox, do not claim FCM live |
| SMS provider | Kavenegar credentials/sender template approval, 2 consenting phone numbers for test, budget | Keep queue and deterministic tests; no unapproved SMS send |
| Media infrastructure | MinIO storage volume/location, backup destination, capacity policy and HTTPS hostname | Do not delete Postgres image bytes; fail safe in dual-read |
| HA topology | Funding/availability of second independent host/managed database or approved single-host risk | Harden single host; accurately describe absence of host-failure HA |
| Server cleanup | Read-only inventory and precise services/volumes proposed for deletion | Leave unknown/unowned processes intact |
| Release go/no-go | Owner sign-off on vendor money, production activation and irreversible data deletion | Do not enable gated side effects; issue accurate blocker report |

## 11. Final owner acceptance / release report format

Every deployment must end with a short evidence-backed report:

1. **Release:** date, Git commit SHA, API/web/admin image digests, migrations applied and plan version.
2. **User journeys:** profile/service gallery; Basic zero-deposit booking; Pro approval request + deposit; Pro subscription paid; owner/admin/agent QR; import-all; real both-party notifications; print-and-scan. For each: `PASS/FAIL/BLOCKED` and linked evidence.
3. **Finance:** exact tested live payment/return/inquiry/refund/payout IDs **redacted as appropriate**, ledger reconciliation status; no money movement without founder approval.
4. **Operations:** SLO instrumented, measured p95/p99 and load settings, 5xx, DB/storage/worker saturation, backup restore and rollback times, uptime observation period, alert tests.
5. **Cleanup:** approved stopped/deleted resources, retained OS/backup/security/monitoring services, before/after resource measurements and recovery commands.
6. **Unresolved:** zero unknown P0/P1 software blockers; any vendor/hardware/legal blockers explicitly named with owner, next required action and safe disabled state. No false “100% done.”

### Final completion rule

Declare **PRODUCTION COMPLETE** only when every required in-scope capability has passed end-to-end on the deployed version; plan and money gates have genuine authorized financial evidence; real SMS/FCM devices are verified; backups and rollback are proven; and monitoring is live. Declare **99% availability achieved** only after sufficient measured production observation, not immediately after deployment. If multi-host HA is not funded, state **single-host hardened deployment** rather than claiming resilience to host loss.

---

## Implementation references (for agents, not substitutes for code audit)

- Repository docs: `README.md`, `docs/v1.0/contract.md`, `docs/relaunch-v2/{decisions,domain,contracts}.md`, `docs/free-wallet-sms.md`, `docs/media.md`, `docs/client-contacts.md`, `docs/pwa-notifications.md`, `admin/docs/{feature-matrix,integration-status}.md`, `docs/vandar/production-activation-2026-11-07.md`.
- Firebase FCM Web: https://firebase.google.com/docs/cloud-messaging/web/get-started
- Firebase HTTP v1: https://firebase.google.com/docs/cloud-messaging/send/v1-api
- Browser Contact Picker limitations: https://developer.mozilla.org/en-US/docs/Web/API/Contact_Picker_API
- MinIO SDK and versioning: https://github.com/minio/minio-go/blob/master/docs/API.md and https://min.io/docs/minio/linux/administration/object-management/object-versioning.html

**Orchestrator's first instruction:** “Audit the current checked-out code and deployed version against this PRD. Do not implement anything before creating the detailed gap ledger and dependency map. Preserve existing data and behavior, implement the smallest safe tasks in order, test each, and seek explicit approval before production money actions or deletion.”
