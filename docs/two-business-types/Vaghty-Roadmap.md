# Vaghty • Two business types, one scheduling system
Implementation roadmap | 18 December 2026 | vaghty/tattoo

## 1. Product contract

A barber should be able to publish «اصلاح مو • ۳۰ دقیقه» without entering a price and receive a confirmed appointment in one customer session. A studio should be able to collect a private design reference, clarify the work, and offer a realistic time before anything occupies the calendar. Neither customer should ever encounter checkout.

Use exactly two stored types, salon and tattoo. Barbers use salon. Independent artists and studios use tattoo. One business has one type. Both share identity, availability, private communication, media infrastructure, appointments, reminders, reviews and paid access. Keep the existing single scheduling resource per business. A studio label alone does not provide parallel staff calendars.

### Experience matrix

| Surface | Salon and barber | Artist and studio |
|---|---|---|
| Registration card | سالن زیبایی و آرایشگاه · رزرو از فهرست خدمات | هنرمند و استودیوی تتو · دریافت طرح و پیشنهاد زمان |
| First setup after payment | First service, duration, optional price, hours, profile | Reference question, custom questions, sample work, hours, profile |
| Home priority | Today’s timeline, next appointment, gaps, incoming custom requests when enabled | Requests needing review, waiting for customer, expiring offers, today’s sessions |
| Primary mobile navigation | امروز، تقویم، خدمات، حساب | درخواست‌ها، تقویم، پرسش‌ها، حساب |
| Public hero | Next available time, location, reviews, رزرو نوبت | Portfolio, style, bio, reviews, ارسال طرح و درخواست نوبت |
| Discovery card | Service names and reliable availability. Show a price only for a named priced service | Selected work and whether requests are open. Avoid promising an instant slot |
| Public content order | Services, linked examples, reviews, policies, directions | Portfolio, process, preparation notes, reviews, directions |
| Customer input | Select services, see combined time, select slot, confirm. Optional separate درخواست خدمت اختصاصی | Reference image, provider questions, preferences, review, submit |
| Provider review | Direct visits appear in calendar. Optional custom work enters inbox | Private image and answers first, then clarify, decline or propose time and duration |
| Appointment detail | Service snapshot, total duration, optional price, contact and change actions | Session summary, duration, secure link to original brief, preparation notes |
| Repeat action | Rebook active services against current availability | Start a new brief. Never attach previous private images automatically |
| Insights | Utilization, bookings per service, no-shows, custom conversion | First response time, unanswered briefs, offer acceptance, booked hours |
| Empty state | «اولین خدمت را اضافه کنید» | «پرسش‌های درخواست را تنظیم کنید» |

Only the type selector and unscoped discovery may present both categories together. Apply business-specific copy to provider and customer screens, profile subdomains, previews, validation, help, title, metadata, structured data, share cards, receipts, reminders, push, offline states and accessibility labels. Use neutral language in mixed customer histories. Scope automated vocabulary scans to product-authored content. Preserve user text. Never flash the wrong type during loading.

### Proposed defaults requiring product review before rollout

- Interpret the salon switch as enabling the separate custom request and negotiated booking journey. Default off. Standard catalogue bookings are instant. Existing per-service approval is a separate legacy feature. Report affected businesses and require a recorded migration decision before converting any existing approval-only service. Never silently make it instant.
- Require at least one active salon service for publication and continued bookability. Drafts may be empty. Require a published studio form with one fixed mandatory image and at least one provider-confirmed question. Editable starter suggestions count once explicitly saved. No compulsory public rate or catalogue for studios.
- Charge once per business immediately after verified identity, name and type. No free new trial. Use existing approved paid offers and term semantics. Do not invent pricing. Resolve existing Basic, trial, grant and promotional terms explicitly before enforcement.
- Expiration locks provider operations and new bookings. Preserve existing confirmed appointments, customer cancellation, reminders and support. Do not automatically cancel appointments or grant unpaid provider calendar access. Route urgent conflicts to support. Keep public pages informational with booking unavailable after lapse, never show billing reasons to visitors.

## 2. Baseline and evidence

GitHub main and dev resolved to 7792485d6b03faa7b358fd83ae707c341a421378. Separate work/production-zero-cost resolved to 224efdefe63a3b547db915ef32770841fc0b265a. Use the shared main/dev snapshot as baseline. Compare ancestry again before implementation. This is a targeted static review through GitHub search and file reads. No complete clone, live configuration, data counts, browser reproduction, test execution or production verification. Phase 0 closes those gaps.

| Evidence at baseline | Implementation consequence |
|---|---|
| README.md describes one owner, location and scheduling resource and separate customer sessions | Scope access to role and business. Paying for one business cannot unlock another or block ordinary customer use |
| web/components/provider/shell.tsx and workspace-menu.tsx both contain /provider/services/ | Trace effective nav, responsive hiding, route export, redirects, stale service worker and production revision. Avoid duplicate menu items |
| api/internal/shop/model.go stores string price_rial and integer duration_minutes and deposit_percent. web/lib/setup/fields.ts enforces numeric price ≥200000 rial | Change both validators, runtime decoders, drafts, editor and serialized projections together |
| web/components/provider/service-fields.tsx computes a deposit preview with BigInt | Remove deposit controls and arithmetic. Guard blank values before conversion |
| api/internal/shop/store.go archives services and preserves IDs | Keep existing snapshots and prevent last-service races under workspace version checks |
| api/internal/shop/booking.go selects services and totals deposits. booking_requests.go handles approval revisions | Separate availability and confirmation from money while retaining revision and overlap checks |
| docs/booking-portfolio-reviews/handshake.md describes mixed approval and acceptance awaiting payment | Replace the final transition and update the handoff document and fixtures |
| api/internal/shop/custom_booking_requests.go uses free-wallet-v1 and builds a synthetic service from the quote | Introduce a versioned scheduling snapshot. Keep historical decoding. Avoid using a hidden service to satisfy publication |
| api/migrations/071_private_tattoo_question_answers.sql adds tattoo_answers_cipher for custom requests | Inspect actual writers, key handling and readers. A column alone does not prove a working form builder |
| web/components/booking/custom-request.tsx supports multiple media kinds | Reuse attachment UX. A voice note or video cannot satisfy the image question |
| api/internal/money/payment_purpose.go admits topup, booking, settlement, sms and subscription | Restrict new creation and every execution path. Preserve legacy recognition for reconciliation |
| api/internal/httpapi/money.go mounts provider subscription offers and purchase. money/subscriptions.go checks sales availability | Keep these and their verification dependencies reachable behind the lock |
| api/internal/subscription/catalogue.go and web/lib/subscription.ts encode existing terms including 9,900,000 rial monthly Pro | Verify live sale gates and terms. Avoid hardcoded duplicate pricing in new UI |
| api/internal/sms/sender.go uses lookupOTP. transport.go has Send with localid, batch and status support | Reuse transport and reconciliation. Audit campaign and reminder callers separately |

## 3. Architecture and invariants

Keep the Go application and PostgreSQL as the authority. Use the existing Next.js surfaces, workers and deployment stack. One typed policy function consumes actor, business, verified term, publication readiness, type and settings. Produce a small versioned capabilities projection for UI. Recheck policy inside commands. Do not authorize from client flags, cached profile or callback query strings.

| Condition | Allowed | Denied |
|---|---|---|
| Verified, no type | Minimal registration, recovery, logout | Workspace and public booking |
| Typed, unpaid or checkout pending | Own offer list, checkout, status, verified return, support and logout | Operational reads, writes, streams, private files and publishing |
| Paid, incomplete | Own setup, preview, subscription and operations appropriate to type | Public booking until ready |
| Active published salon | Catalogue, direct booking, optional custom intake | Studio form and studio-specific APIs |
| Active published studio | Form, portfolio and negotiated requests | Catalogue writes, direct slot booking, bypassing image |
| Lapsed | Renewal and recovery. Customer rights handled independently | Provider operations, new requests, offers and acceptance |

Enforce on HTTP, internal commands, SSE reconnects, upload signing, background scheduling and booking links. Scope exceptions by method and ownership. Gateway callbacks authenticate independently. Evaluate expiry by server time on each protected operation. Revoke stale streams and avoid long-lived private URLs. Do not cache authenticated HTML or data in public CDN or service worker. Purge private offline state on logout, lapse and tenant switch.

### Storage and contract changes

1. Locate canonical business row and workspace document writer. Add nullable business_type with a two-value check during expansion, scoped custom_requests_enabled and current form reference. Null means migration pending only. Backfill from confirmed data or owner choice. Prevent type changes via ordinary profile updates. A later conversion requires audited migration, draft preview, open-request handling and cache invalidation.
2. Keep one source for existing service IDs and duration rules. Accept missing or null optional price in the new contract. Normalize empty UI input to null. Use nullable decimal integer rial strings, preserve existing positive bounds when supplied, convert toman exactly once. Never use floating point. Do not reinterpret zero or invalid strings as absent. Preserve historical zero values in historical readers.
3. For several services sum durations with existing limits, buffers and exceptions. If any price is absent, suppress aggregate price and show known line prices individually. Display «قیمت با هماهنگی» where useful. No zero, free badge, amount due or payment CTA. New quotes carry duration, optional display price, business, revision, selected items, start, deadline and policy version. Sign canonical data server-side.
4. Add immutable published form versions keyed by business and version. Store stable question IDs, type, label, order, required flag, bounded choices and limits. Draft editing uses optimistic concurrency. Publish atomically. Bind submissions to the displayed version and encrypted snapshot. On stale submission return a refresh action preserving compatible answers. Keep old submissions readable after edits.
5. Associate private attachments with tenant, requester, question and request. Verify ownership, actual decoded image, size, pixel limits and upload completion before submit. Strip location metadata and re-encode previews. Use private storage, short-lived authorized reads, access auditing, orphan cleanup and a defined retention schedule. No raw answers in logs, analytics, SMS or public portfolio. Obtain separate explicit permission for any publication.
6. Reuse existing subscription records, appointment constraints, idempotency and job tables where sound. Add unique event delivery identity and due-job indexes only after checking existing schema. Avoid second ledgers and duplicate queues.

### Suggested API behavior

Extend existing handlers first. Names below describe commands, not verified route names. Bootstrap returns business type, setup checklist, entitlement state, next action, capability version and allowed actions. Public projection includes only appropriate content. Never expose private billing or answers. Use consistent machine codes with localized client recovery.

- RegisterBusiness(name,type,key) returns payment_required and an opaque business ID. Retries reuse the same draft. No operational data in response.
- SaveWorkspace(expectedVersion,services,hours,settings) validates type and last active service. PublishForm(expectedVersion,questions) locks the required image field. PublishBusiness checks all applicable prerequisites.
- SubmitCustom(formVersion,answers,attachmentIDs,preferences,key) derives type from business. A salon uses a neutral brief with optional media. Reject stale or disabled intake. No hidden studio fields for salons.
- Propose(requestRevision,start,duration,optionalPrice,expiresAt) requires positive valid duration. Accept(offerRevision,key) returns confirmed appointment or conflict. Return 409 on stale state or unavailable time, 422 on invalid fields, 403 on locked or disallowed actions and 404 for inaccessible foreign records.
- Treat old clients explicitly. Version incompatible contracts, reject old payment-bearing writes with upgrade guidance and refresh service workers. Historical reads remain compatible.

## 4. Delivery sequence

Each phase ends with evidence, an independently reviewable change and a rollback check. Land additive changes before enforcement. Keep new enrollment closed until the complete journey passes.

### 0 • Reproduce and inventory

Fetch all branches, record heads and merge bases, inspect root and nested instructions, enumerate tracked files and submodules. Read release scripts and actual package commands. Build a route → authorization → service → SQL → worker → UI map. Include admin, PWA, tenant hosts, manifests, migrations, tests, scripts, Compose profiles and scheduled jobs. Search Persian and English copy, wallet, referral, SMS credit, offer, payment, hold and reminder variants. Classify generated and vendor files separately.

Boot isolated dependencies and synthetic fixtures. Record existing test failures and screenshots on mobile and desktop. Reproduce hidden services on a fresh and upgraded browser. Inspect deployed revision only with access. Produce aggregate dry-run counts for unknown types, archived services, approval policies, old terms, pending requests, paid deposits, outstanding balances, callbacks, payouts and queued jobs. Use no customer content. Exit when every financial entry point and every provider bypass has an owner and test.

### 1 • Expand schema and policy

Add backwards-readable migrations and contract fixtures. Test migration twice on a disposable restored copy using the existing migration runner. Use bounded backfills, short lock timeouts and validated constraints. Implement policy in report-only mode and compare decisions to fixtures. Add a single navigation selector shared by shell, menu, shortcuts and deep links. Hold access enforcement until checkout recovery works.

### 2 • Isolate the only payment path

Trace purchase through gateway start, return, verification, accounting, entitlement and recovery. Permit only server-selected subscription offers with correct business, amount, currency and purpose. No wallet-funded subscription, credit top-up, SMS pack checkout, cash referral payout or booking-originated payment. Keep subscription accounting and subscription receipt. Inspect policy gates before launch. A closed sales gate plus mandatory billing creates a total lockout.

Verify with the gateway server-side. Enforce unique gateway reference and one activation per purchase. Lock purchase and term rows, persist verification and term exactly once, then emit the event. Extend renewals from the later of current expiry and now using existing calendar rules. Never trust a browser success redirect. Reconcile timeout before creating a replacement charge. Test duplicate, forged, delayed, cancelled and out-of-order returns and concurrent tabs.

### 3 • Registration and lock screen

OTP → choose business role → two accessible cards → minimal name and confirmation → checkout → verified activation → resume type-specific checklist. Disclose price, period, renewal terms and access requirement before creating a draft. Provide edit before payment, back, retry, payment status, support and sign-out. After pending return display «در حال بررسی پرداخت» and bounded polling. Never initiate a new charge on refresh. Preserve role switching for legitimate customer sessions.

Test direct URLs, cached workspace, API replay, alternate tenant host, billing loops and expiry while a page is open. Verify the provider can recover after a browser closes mid-payment. Existing owners confirm type before new operations following the migration window.

### 4 • Remove money from booking

Build a shared finalization transaction for instant and accepted offers. Authenticate, check idempotency, lock relevant records in consistent order, recheck entitlement, publication, policy, revision, deadline and slot, insert appointment under existing overlap constraint, mark source confirmed and enqueue notifications in the same commit. Return the prior result for identical retries. Reject key reuse with a changed payload. Keep network I/O outside the transaction.

Direct flow uses preview → confirm → appointment. Negotiated flow uses requested → clarification if needed → offered → confirmed. Replacement supersedes older revisions. Decline, cancel and expire are terminal for that offer. An offer does not reserve capacity. Surface «این زمان تا تأیید نهایی رزرو نمی‌شود». On conflict keep the brief and request another time. Never produce awaiting-payment, deposit holds or financial side effects. Preserve scheduling-only holds if required by existing UX with bounded TTL.

Remove payment steps from reschedule, cancellation, no-show, manual appointments, offers, discounts, receipts, notifications, admin actions and reports. Replace revenue and wallet cards with scheduling metrics. Validate service-independent studio sessions against hours and conflicts. Keep old financial snapshots immutable.

### 5 • Ship the salon path

Restore reachable Services navigation, route, empty CTA, add/edit/archive, reorder if supported, duration presets and custom duration. Price is visually secondary. Preserve keyboard input, Persian digit normalization and inline errors. Show a sticky combined time and next action above the mobile safe area. Recheck availability when selection changes. Offer next available slot and clear empty-day recovery.

Place «پذیرش درخواست اختصاصی» under booking settings with a preview of the public CTA. Off removes entry points and rejects new submissions from stale pages. Existing valid requests can finish. On opens a separate description, optional attachment and preferred windows flow. The provider proposes time and duration. Confirm that the direct path remains accessible in both settings.

### 6 • Ship the studio path

Builder starts with «تصویر طرح یا نمونه‌ای که در نظر دارید را بارگذاری کنید» locked as a required image. Suggested editable prompts include «محل اجرای طرح کجاست؟»، «اندازه تقریبی چند سانتی‌متر است؟»، «چه سبک یا رنگی مدنظر دارید؟» and «چه روزهایی برایتان مناسب است؟». Support short text, long text and choices, required toggle, accessible reorder, preview and save. No mandatory medical questionnaire or body photograph.

Customer sees portfolio → process and privacy summary → reference upload with preview, replace, progress and retry → questions → preferred windows → review → tracking. Preserve progress on failed upload without persisting private content in shared browser storage. Show who can view the image. Provider inbox prioritizes unread and expiring work. Detail places image and answers beside clarification and offer actions. Customer sees changes between revisions and explicitly accepts the latest. Confirmation shows date, time, duration and directions.

### 7 • Dynamic notifications

Use api/internal/sms/sender.go lookupOTP exclusively for authentication codes. Route all non-OTP SMS through api/internal/sms/transport.go Transport.Send and Kavenegar sms/send. Review campaign/batch.go and campaign/sender.go for alternative paths. Keep dynamic copy in versioned application renderers with validated variables. No Kavenegar template ID for operational messages. Keep promotional sending separate from transactional consent. Verify sender line, account permissions, delivery restrictions and available credit with an authorized test recipient before rollout. Never use Lookup as delivery fallback.

| Event | Recipient and action |
|---|---|
| New custom request or clarification reply | Provider opens inbox |
| Clarification requested, offer revised or declined | Customer opens private request |
| Confirmed, moved or cancelled | Both receive latest local time or cancellation |
| Upcoming appointment | Customer receives reminder if still confirmed |
| Verified activation or approaching expiry | Owner opens subscription status |

Suggested reminders at 24 hours and 2 hours in Asia/Tehran, configurable. Skip elapsed windows and collapse near-duplicates. Example «نوبت شما در {نام} برای {روز} ساعت {زمان} تأیید شد. مشاهده جزئیات {لینک}». Sanitize names, limit segments and link only to authenticated first-party pages. Never include a design, answers, payment demand or OTP in operational copy.

Use transactional outbox with unique event, entity revision, recipient, channel and reminder offset. Claim bounded batches with leases. Recheck current appointment version, preferences and status immediately before dispatch. Invalidate previous jobs on move or cancellation. Persist localid before sending and provider ID afterward. Resolve uncertain submissions through status lookup before retry. Use bounded jittered backoff for known transient failures, quarantine permanent or unresolved results and expose safe replay. Track accepted separately from delivered. Protect OTP capacity with independent concurrency and limits. SMS failures must not undo bookings.

Reference for integration tests: https://github.com/kavenegar/kavenegar-examples-go and https://github.com/kavenegar/kavenegar-go/blob/master/verify_lookup.go

### 8 • Cut over legacy finance safely

Inventory routes, worker queues, admin tools, external callbacks and CLI paths. Disable new non-subscription initiation at source and execution. Pause affected dispatchers and quarantine outstanding jobs under an audited runbook. Route old callbacks to authenticated reconciliation records without initiating new money movement. Keep historical recognition distinct from allowed new purposes. Never delete balances, silently mark debt settled, auto-refund, or reclassify a booking payment as subscription revenue.

Reconcile existing financial obligations with the owner outside the new product before final retirement. Preserve confirmed appointments. Resolve paid or pending cases individually. For unpaid awaiting-payment requests recheck capacity and issue a new no-payment offer requiring explicit acceptance. Never mass-confirm. Remove wallet, deposits, withdrawals, refunds, settlement, credits and actions from customer, provider and admin product navigation, deep links, emails, SMS, marketing, exports and offline bundles. Keep restricted archival records for reconciliation. Validate that no legacy job resumes on restart.

### 9 • Hardening, release and rollback

Use existing repository quality gates. Test Go packages and race-sensitive paths, PostgreSQL integration, web and admin type checks, lint, production builds, static export checks and Playwright. Check both tenant URL forms, Android narrow screens, RTL, keyboard, screen reader, reduced motion, slow uploads, interrupted connectivity, Persian dates and digit input. Verify no wrong-type content in server output or hydrated DOM.

Use stateless API replicas where available, shared durable storage, graceful worker shutdown, bounded database pools and timeouts. Avoid a new distributed cache for access decisions. Index inbox by business/status/time and due jobs by state/due time after EXPLAIN. Page inbox, lazy-load thumbnails, serve responsive public media and avoid downloading private originals on list screens. Check actual deployment for single-host, database and storage failure points. Multiple containers on one host do not establish high availability. Test restore and failover before claiming it.

Suggested gates measured at twice observed peak for 30 minutes on comparable hardware: p95 internal reads under 250 ms, booking writes under 500 ms excluding external calls, error rate below 0.5%, normal reminder dispatch lag under 60 seconds. Compare repository performance budgets and baseline. Monitor lock waits, queue age, verification backlog, duplicate callbacks, paid-user denials, SMS segments and booking conversion by type. Exclude content and phone numbers from labels.

Release in order: compatible schema → dual readers → verified subscription path → isolated fixtures for both types → disable legacy money creation and workers → migrate approved cohort → enable paid gate and new flows together → widen after observation → retire old contracts after client refresh. Keep independent kill switches for new registrations, booking writes and SMS. Stop immediately for any unauthorized access, duplicate appointment, duplicate charge or forbidden payment. Roll back to a compatible safe build with financial shutdown retained. Freeze writes if no safe build exists. Reconcile committed events before replay. Never roll back by restoring an old database over new bookings.

## 5. Acceptance ledger

| ID | Test | Required observation |
|---|---|---|
| A01 | Missing, invented or altered type | Registration blocked, no third category |
| A02 | Unpaid owner calls each protected method and opens offline cache | No operational data or mutation. Checkout and recovery work |
| A03 | Sales disabled or verification times out | No false activation or duplicate charge. Enrollment can be paused |
| A04 | Concurrent verified callback replay | Exactly one term change and receipt |
| A05 | Salon with no active service or last service archived concurrently | Cannot remain publicly bookable without service |
| A06 | Blank, zero, malformed, valid and mixed prices | Optional unknown remains distinct. Duration always required |
| A07 | Salon custom off, then on, then off mid-request | Correct CTA and API behavior. Existing request retained |
| A08 | Studio without form, image, valid attachment owner or required answer | Publication or submission rejected as appropriate |
| A09 | Form revised while customer submits | Safe refresh. Prior answers readable only to authorized participants |
| A10 | Old offer, two acceptances and instant booking race for same slot | One appointment, no financial record, useful conflict response |
| A11 | Expiry during acceptance and subsequent renewal | Locked before commit if expired at policy check. Resume without losing data |
| A12 | Old clients, CLI, scheduled jobs and admin retry forbidden purposes | Zero outbound non-subscription money operations |
| A13 | Notification timeout, worker crash, reschedule and cancellation | No blind retry or stale reminder. Lookup only for OTP |
| A14 | Switch tenants, roles, subdomains and cached sessions | No foreign media, mixed terminology or stale capabilities |
| A15 | Upgrade real-shaped legacy fixtures and rehearse rollback | Counts and historical snapshots preserved. Finance remains disabled |
| A16 | Complete both customer paths in Persian on mobile | Clear confirmation, no checkout, no inaccessible controls |

Completion requires commit IDs, route and data inventories, migration reconciliation counts, automated test output, screenshots, load results, vendor sandbox evidence where available, release and rollback logs, and a list of unverified external conditions. Record implementation, staging and production separately.
