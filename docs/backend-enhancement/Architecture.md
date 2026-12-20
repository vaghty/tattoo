# Architecture, security and product decisions

## Preserve the modular Go deployment

api/main.go wires HTTP, worker roles, PostgreSQL, Redis and service configuration. api/internal/httpapi/auth.go composes routes and holds concrete dependencies. The shop Store combines domain behavior and pgx queries. The repository also has separate identity, businesspolicy, money, subscription, campaign, offers, media, notify, push, sms, admin, reviews, publicsite, geodiscovery, jobs, readcache and postgres packages. Keep shared transactions and worker separation. No service split is justified by file size alone.

|Evidence|Engineering decision|Verification|
|---|---|---|
|httpapi/auth.go Auth and Register, repeated mount closures in booking, shop, money and notifications|Extract explicit route descriptors one family at a time with method, template, realm, policy, budget and feature mode. Preserve middleware ordering and site rules.|Compare enabled routes and rejection behavior before and after each migration|
|httpapi/notifications.go registers private booking details|Move registration to booking composition after testing conditional dependencies|Details and ICS available only in intended profiles with no-store and owner checks|
|httpapi/provider_boundary.go recoveryEndpoint uses path rules|Make recovery allowlist reviewable with capabilities and subscription policy|Suspended, expired and active provider fixtures exercise each exception|
|shop/booking_requests.go and booking.go coordinate large workflows|Introduce named command types and transition tables around existing behavior. Keep transaction ownership in one use case. Pass narrow query and clock interfaces only where tests need them.|Characterization tests compare rows, errors, versions, jobs and recipients|
|shop/store.go combines document and relational writes|Separate validation, conversion and persistence in small changes. Preserve version checks and historical snapshots.|Golden fixtures for null price, partial edits, schedule and form changes|
|money/payments.go, campaign/store.go, sms/control.go and notify/store.go|Document vendor state machines and reconciliation ownership. Share retry policy only where semantics match.|Timeout after vendor acceptance never causes duplicate charge or message|
|readcache and web/lib/api/read-cache.ts|Define key dimensions and invalidation owner. Separate public and private cache lifetimes.|Late response after account or domain switch cannot repopulate current view|

## S1 • Defensive release review

For each Routes row attach a policy record with mode, realm, tenant selector, permission, origin requirement, idempotency, rate budget, maximum body, sensitive fields and audit action. Test using isolated accounts and synthetic data. Record expected denials and absence of state changes. A documented route is not proof of exposure.

1. Identity and proxy. Verify trusted proxy configuration, exact host and origin handling, cookie scope, expiry, refresh rotation, logout across tabs and OTP retry/lockout with the test provider. Check admin password, OTP, TOTP, step-up and revocation as separate states. Keep secrets out of traces and fixtures.
2. Tenant boundaries. Build two salons, a tattoo studio, two customers, staff with different scopes and a branded site. Assert ownership at query and service layers, including list totals, cache hits, ICS, archives, private notes, customer favorites, location pins, reviews, referral and admin reports. Verify temporary site access cannot open account streams.
3. Media. Verify bounded uploads, detected type, pixel limits, preview isolation, private object permissions, replacement and orphan cleanup. Guard original and derivative with the same audience. Preserve case retention where required. No image or private answer in event payloads.
4. Commercial modes. Keep customer payments disabled in launch configuration, provider subscription checkout available and simulation isolated. Make an explicit table of registered vs permitted routes for each profile. Verify signed vendor callbacks using test fixtures, amount and identity binding, duplicate and late callbacks, reconciliation and fail-closed configuration. Respect campaign consent and separate transactional SMS.
5. Infrastructure. Review least privilege for migration, runtime, backup and monitoring roles, network boundaries, TLS, secret rotation, image provenance and dependency maintenance. Run existing CI plus Go vet, race and approved dependency checks in isolation. Record exceptions and owners. Never copy production data into fixtures.

## P1 • Customer and provider journeys

|Journey|Backend contract and frontend action|Acceptance|
|---|---|---|
|Salon booking|Duration required, nullable price, custom intake by capability. Quote then reserve and recheck availability.|Two devices compete for one slot, loser retains input and sees alternatives|
|Tattoo|Portfolio first, required private reference and versioned required/optional answers. Proposal and customer response create one confirmed appointment.|No service placeholder. Access denied outside participants. Expired proposal returns recoverable state|
|Manual tattoo appointment|Trace current service validation and storage. If service is required, design a distinct custom appointment command with duration and provenance before enabling UI.|No invented service ID or zero-price substitution. Existing salon path unchanged|
|Provider today and calendar|Return scoped freshness and versions. Invalidate affected day, range and request badges together.|Changing time across midnight updates both dates and preserves focus|
|Reviews and inbox|Resolve thread by ID with visibility check. Separate seen, delivery and read states.|No duplicate self-toast or disclosure after moderation|
|Subscription|Refresh capabilities after confirmed server change. Retain recovery routes.|Payment return alone never grants access|
|Discovery|Scope cache by public host, query and geo precision. Keep private pins separate.|Unpublish invalidates profile and search, public users never see private fields|

Use stable machine error codes with request ID, field errors and safe retry guidance. Preserve legacy response shapes during rollout. UI translates codes to Persian, restores focus, announces status once and writes only on explicit submit. Test existing and next frontend against both API versions.
