# Backend security and API audit, 2026-11-09

Source commit: 0cb6eabd785aeaa401efaa86a69b969da0cc613c plus preserved existing admin_config.go/admin_network_test.go changes. Read-only audit; no checkout changes. Tests execute only in copied source and isolated local barbers_test. No live vendor calls or production mutations.

## Confirmed defect

### BSEC-01 — Tenant checkout accepts another business's signed quote (medium)

Evidence: api/internal/httpapi/booking.go:83 checks only CheckoutInput.Username against the trusted tenant site. api/internal/shop/booking.go:369 decodes the signature, :382 selects the owner from accepted.BusinessID, and :425 prices using that workspace. It never compares input.Username with the signed quote business. SiteBoundary explicitly allows POST booking creation for a later body check (httpapi/site.go:138).

Preconditions: tenant sites enabled; a published A and B; a valid customer session/CSRF on A; an ordinary valid anonymous or customer quote for B and a currently free B slot. Send POST /v1/customer/bookings to A with Origin A, username A, B selection and B quote token. No signature forgery is needed.

Reproduction: TestAuditTenantCheckoutRejectsMixedUsernameAndQuote in /tmp/vaghty-audit-20261109/audit_load_test.go. Actual production mux and PostgreSQL returned HTTP200 and the appointment row belonged to B. The expected404 regression FAILED, proving the mismatch. Log: audit-probes.jsonl, AUDIT_TENANT_MISMATCH status=200 created_in_quote_business=true host_business_was_quote_business=false. No credential/private values printed.

Impact: bypasses the designed per-tenant checkout surface and permits booking a different shop from the current shop origin; this is a scope/intent defect. It does not demonstrate another customer's data access or a provider ownership bypass. The caller is still the booking customer and server pricing/capacity checks still apply.

Fix: bind expected business from trusted site context to quote BusinessID before effects, and independently require the submitted username/retained alias to resolve to that same business in CreateBooking. Prefer transactionally checking business_usernames against accepted.BusinessID instead of trusting the body. Return the neutral tenant unavailable response for a mismatch. Do not merely compare two caller-supplied strings.

Regression matrix: matching A/A succeeds; A host+username A+quote B fails without rows/events/jobs/command results; A host+username B fails; same-business alias survives rename; apex cannot claim a mismatched username/token; stale/expired/tampered quote, wrong customer binding, exact-key replay and changed-key/body remain correct.

## Source-confirmed control and operational gaps (no compromise demonstrated)

### BSEC-02 — Public HTML/tenant assets bypass ordinary database admission (medium availability risk)

api/internal/httpapi/budget.go:15 skips every non-/v1 path, including all public HTML. main.go:305 performs PublicUsername for /business/@username, which does two database queries (shop/username.go:95 and store.go:403). With tenant sites enabled, httpapi/site.go:43 resolves a business for every tenant-host request, including generic static assets, using shop/username.go:82. These calls share the runtime pool and have neither the ordinary64 concurrency guard nor its12s request context. Runtime query timeout10s does not bound waiting for pool acquisition.

Preconditions: ordinary unauthenticated public requests; tenant static amplification additionally needs TENANT_SITES_ENABLED. This establishes a missing admission boundary, not a measured service outage. Add bounded public DB-read admission/deadlines before these lookups; avoid a DB lookup per immutable tenant static asset where safe. Verify hot-profile requests, many tenant assets, pool saturation, cancellation and post-burst recovery in isolated load. Preserve publication/alias visibility and avoid caching private authorization.

### BSEC-03 — Core tenant security audit and retention remain incomplete (medium readiness gap)

Identity OTP/session/refresh/logout/profile paths at identity/service.go:111,166,229,271,323 do not append security audit entries. They do have durable row/version/command controls. No bounded deletion path for expired OTP/session/refresh/admin-challenge/login-attempt records was found in current production code. Relevant tables: migrations/002_identity.sql:11,26,38 and 036_admin.sql:15,31; login attempts041:11. This is audit/lifecycle coverage, not a demonstrated auth bypass.

Define a small fixed redacted event set (auth outcomes, session reuse/revocation, sensitive account actions), couple successful state changes and audit transactionally, and test rollback/replay/redaction. Set approved lifecycle policy before bounded purges; preserve unresolved obligations and idempotency safety. Do not invent legal retention periods. Founder/privacy decisions remain required.

### BSEC-04 — Encryption keys have no staged rotation protocol (medium recovery/security gap)

identity/crypto.go:66 stores nonce+ciphertext under a single key, with unversioned encryption and keyed phone/contact lookups; :143 uses that stable key for quote signatures. auth_config.go:41 accepts one auth key. Existing encryption protects data but changing this value can make prior contacts unreadable and break account lookup. No current key compromise is shown.

Keep current keys backed up independently. Design versioned envelopes, old-read/active-write key rings, blind-index migration and compatibility/restore/restart proof before key retirement. Do not treat a new environment value as safe rotation. Finance has a separate owner/audit lane.

### BSEC-05 — Admin fails closed until its isolation prerequisites exist (launch blocker, not bypass)

admin_config.go:113 rejects superuser/BYPASSRLS admin connections; :124 additionally requires FORCE RLS and a non-owning role on nine legacy tables in production. No CREATE POLICY/ENABLE/FORCE RLS exists in checked-in migrations. docs/server-setup.md:67 and admin/docs/architecture.md:37 explicitly document the disabled gate. The parent integrator separately observed the live core runtime using a superuser role and zero RLS tables; that deployment evidence belongs in the operations report.

Do not remove the admin checks to make login work. Prepare reviewed least-privilege runtime/migration/reporting roles and a full policy model covering private, anonymous, admin, worker and pooled-connection behavior. Ordinary customer/provider predicates are application-enforced today; absence of RLS alone is not a proven cross-tenant exploit.

### BSEC-06 — OpenAPI security and wire coverage have drifted (low immediate security severity, medium integration risk)

Main api/openapi.json:108 paths,124 operations,147 schemas. No root security default.58 actual private customer/provider operations omit security declarations, e.g. /customer/bookings at3248, /provider/wallet4030 and /provider/clients/import5958. Handlers still authenticate; this is an incorrect contract, not an authentication bypass.16 non204 successful JSON operations omit response content/schema (including callback202). Logout204, view204 and payment redirect303 are legitimate no-body/redirect exclusions.

Separate admin/docs/openapi.json has25 paths,26 operations,25 schemas, all with success schemas. It omits password primary-factor POST (httpapi/admin.go:195), system GET:183 and activity feed GET in the resource loop:330; these are absent from both specs. The three offers endpoints are in main spec but absent in the admin spec. Canonicalize inventory/security headers/DTOs and make drift checks compare actual routes, not generated types alone. Existing source test route guards remain valuable.

### BSEC-07 — Push registration is not production push proof (deferred capability)

shop/notifications.go:116 accepts fcm tokens; :136 deletes/rebinds matching token rows and :140 rebinds installation IDs without a delivery challenge. The current code has no production FCM sender; mock fanout is :176 and disabled in production. Do not claim a current private-push leak from this path. Before enabling delivery, verify registration possession, preserve session ownership and server-side logout/revocation filtering, keep payloads generic, and test shared-device/account changes plus real target devices.

## Controls supported by inspected source

- Separate customer/provider DB realms and cookies; access token hash lookup binds realm, revocation and both expiries (identity/service.go:212).
- OTP code generation is cryptographic, hashes are keyed, attempts/cooldown are durable, and correct verification atomically consumes under row lock (identity/service.go:101,111,170). Five incorrect attempts lock a challenge; phone5/hour/IP20/hour survive cache loss.
- Refresh rotation locks session/token; reused old token revokes family after a10s concurrency conflict window (identity/service.go:232-263). Logout revokes family.
- Exact Origin and session CSRF precede private mutations; strict JSON unknown-field/trailing-document rejection and64KiB cap (httpapi/http.go:42,86). No wildcard CORS observed.
- Staff uses independent principal/key/tables and password-or-SMS primary factor plus TOTP, device-bound short idle/absolute sessions, per-action authorization and fresh TOTP for privileged actions. TOTP accepted steps cannot replay (admin/auth.go:120-154, service.go:181-208).
- Staff responses/cookies are buffered until the outcome audit commits; domain read/write audits are transactional (httpapi/admin.go:108-150). Roles have an explicit allowlist.
- Booking locks and PostgreSQL business/customer GiST half-open exclusions provide the final capacity guard (migrations/008_customer_booking.sql:13-15). Quote signatures/pricing/version/time/customer binding are checked; holds, idempotent response and jobs/events commit together. No double-booking defect demonstrated in this audit.
- SQL in reviewed auth/admin/shop paths is parameterized. Dynamic fragments are fixed realm/table or switch allowlists. No user-supplied shell command, arbitrary URL fetch, GraphQL resolver or WebSocket handler found. Actual realtime is authenticated provider SSE, reauthenticated during its10-minute lifetime (httpapi/notifications.go:122-193).
- JPEG/PNG are bounded, decoded/reencoded, metadata stripped and publication/reference checks protect image reads (media/image.go:13, media/store.go:237).
- JSON/private image responses use no-store. Public-calendar serialization uses only date/start/end/state; authenticated cookies do not widen that public DTO.

## Logging and measurements

Main installs JSON slog by default (main.go:31). Request logs include generated request ID, bounded method, matched route template, status and elapsed time, never raw URL/query/body/cookie/IP/user-agent/panic value (httpapi/http.go:119-172). Telemetry exports the same bounded method/route/status, does not extract untrusted incoming trace context, and uses bounded batch queues; its setup is optional (telemetry.go:33-98). Inspected redaction tests cover sentinel request inputs, panic/redirect paths and SSE. Startup/CLI main still logs returned errors (main.go:33), so new adapters must continue returning sanitized errors. Overload Budget is outside Middleware, so request.busy503 currently lacks generated request-ID/log/metric correlation (main.go:136; budget.go:28).

Disposable authenticated profile microtest: race enabled,1CPU/2GiB, actual routes+Budget64+pool16,200 requests per point, JSON log sink discarded. No reverse proxy,TLS,network,Redis,vendors or workers. These are fixture measurements, not production capacity.

| Concurrent requests |200|503|p50 ms|p95 ms|p99 ms|Attempt RPS|Successful RPS|
|---:|---:|---:|---:|---:|---:|---:|---:|
|1|200|0|3.682|8.503|10.481|220.7|220.7|
|8|200|0|16.459|38.546|466.839|235.0|235.0|
|32|200|0|79.295|452.552|746.748|195.4|195.4|
|80|64|136|0.055|139.456|145.954|1246.7|398.9|

All four post-burst probes returned10/10 HTTP200; max recovery latency3.67,7.39,4.53,5.57ms. At80concurrency,503 dominates and lowers aggregate median/inflates attempted RPS; success-onlyp95 was145.57ms. Each accepted profile read acquires DB three times. Large-table/hot-shop/mixed reads-writes/uploads/SSE/workers/cache-loss/soak/failure and external monitoring remain necessary.

Artifacts: audit_load_test.go; audit-probes.jsonl; audit-probes.stderr(empty); backend-docs-manifest.json. The root executed the broad Go suite/vet separately.

## Documentation reconciliation

Full assigned coverage:41Markdown files/6505lines, exact paths+SHA256 in backend-docs-manifest.json. This includes all docs/v1.0/**/*.md/evidence plus plan/proposal and auth/provider/customer-booking/calendar/client-contacts. Historical evidence is provenance, not current completion. Several opening unfinished notes are superseded by completion appendices in the same file.

Current stable product: one owner/resource/location, separate provider/customer identities, free core, integer Rial, Persian RTL/Tehran dates, server-authoritative capacity/money, no offline private writes. Old commission/guarantee/cancellationtiers and no-wallet/no-media/no-SSE claims are retired. Source now includes admin/contacts/offers/SMS extensions absent from older route counts. Provider.md still describes automatic profile views though runtime is204 without writes. Production-runbook still has old no-JSON/no-route-logs/no-freeze statements.

The v1 program39cards is broader than the latest founder target:100active businesses/1000active users within3months, free core with providers bringing their own customers, marketplace later. Preserve founder policy authority; do not silently require all deferred finance/promo/social features for a scheduling/CRM pilot. Core first: repair tenant mismatch and production role/recovery/monitoring gaps; finish reliable daily scheduling/contact/history, auth recovery, public link/booking, notifications truth, mobile/PWA and support/privacy; prove pilot adoption. Treat money/promo activation as separate complete gated capabilities, with no abandoned obligations.

Remaining policy decisions: attendance/no-show cutoff and prepaid-fund disposition, disputed-fund authority/windows, privacy controller/purposes/retention/deletion, merchant capabilities/fees, support/on-call/recovery ownership. New numeric targets supersede the old100shops/10000registered/1000shop expansion assumptions. User counts alone never establish concurrent load. Multi-staff,chat/AI,payroll/inventory,public APIs,paid ranking and speculative infrastructure remain later work unless founder reprioritizes.
