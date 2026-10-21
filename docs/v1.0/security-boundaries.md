# V1-26-a security boundary inventory and proposed isolation ADR

Status: **design draft; isolation decision and named owner/signoff pending**.
Inspected 2026-10-17 on `main`, baseline
`ef1de56a61db6e9f7ae8ac80c53554389b691e98` plus the current local patch.
This records source behavior and gaps. It does not certify the parent V1-26,
accept a production isolation risk, or substitute fixture results for Q4.
See [contract](contract.md), [tasks](tasks.md), [verification](verification.md)
and [production runbook](production-runbook.md).

## Scope and trust boundaries

The supported model is one owner, one location and one scheduling resource per
business. A provider principal owns its business; a customer principal owns its
independent checkout and wallet. Equal phone numbers do not merge realms.
No staff/admin HTTP realm, customer impersonation endpoint or public operator
command exists. CLI operator labels are not authenticated identities; V1-22/07
must bind permitted host access and individual operator authority.

The explicit OpenAPI inventory is **78 operations**: 57 access-session operations
(23 GET, 34 mutations), eight public-to-session auth POSTs, ten public business/
media/quote/unsubscribe operations, one payment-return GET and two health GETs.
Go's implicit HEAD handling for GET and the static/canonical business shell are
additional transport behavior, not extra OpenAPI operations. Disabled feature
switches do not remove a route's authentication/ownership requirements.

Source registrations: `api/main.go` (`routesWithReadiness`);
`api/internal/httpapi/{auth,shop,booking,media,notifications,money}.go`.
Auth.Register expands both realm loops; RegisterMoney expands both payment
realms and both draft-create/update paths. Optional nil-store registration is
not a security control for a configured runtime.

## Matrix notation

- **C/P**: Authenticate the target realm's access cookie and derive its internal
  principal from the DB. A cookie name alone is insufficient: the DB session
  query also binds realm, expiry and revocation.
- **R-C/R-P**: refresh-family credential of that realm; no access cookie needed.
- **public**: anonymous; ordinary authenticated cookies grant no extra power.
- **O**: exact configured Origin required, and Sec-Fetch-Site=cross-site rejected.
  GET/HEAD/OPTIONS bypass this mutation check.
- **S**: session-derived CSRF equality; refresh/logout validate it against the
  selected refresh family. Anonymous OTP/quote/view/unsubscribe do not use S.
  Logout with no usable refresh credential is a no-op and clears local cookies.
- **K**: durable postgres.Execute identity is realm + actor + operation + key;
  request hash mismatch rejects reuse. The domain supplies authenticated scope.
- **V**: If-Match required; **V?**: required only for an existing client.
  **BV**: version in the JSON body, not If-Match.
- **state**: repeatable scoped state update/upsert, with no durable command key.
  **one-use**: OTP consumption or refresh rotation, not an idempotency replay.
- Evidence letters below identify existing source tests inspected, **not** a
  claim that each route has every negative case or that tests ran for this card.
  All identified omissions remain in the findings table.

| Test group | Existing inspected tests |
| --- | --- |
| A | `api/auth_test.go:TestAuthHTTPFlow`; identity `TestProtectedOTPExpiryAttemptsAndReplay`, `TestSessionIsolationRotationAndLogout`, `TestRefreshReuseRevokesFamily`, rate/concurrency tests |
| S | shop `TestPublishOwnershipVersionAndReplay`, `TestContactProtectionAndTenantDenial`, `TestBookingConcurrencySnapshotsAndCalendar`, `TestCalendarRangeAndAtomicWalkIn`, home/username tests; HTTP `TestClientSearchBeyondFirstPageAndOwnerBoundary` |
| B | `api/booking_http_test.go`; shop `TestCustomerQuoteAndAtomicBooking`, hold/collision/quote tests |
| M | media `TestOwnershipPublicationExpiryAndRecovery`, `TestNormalize`, `TestDecodeCapacity`; route-level negative coverage missing |
| N | HTTP `TestNotificationsRequireProviderRealm`, `TestNotificationStreamFanoutReadAndRevocation`; shop notification isolation/device tests |
| F | `api/money_http_test.go:TestFinanceHTTPRealmAndOriginBoundaries`; money `TestRealmIsolationAndStaleBank`, `TestFundingRejectsUnauthorisedCustomer`, accounting/paid-cancellation tests |
| C | campaign consent/reservation/recovery tests, including disabled-admission fixtures; same-realm foreign campaign command coverage incomplete |
| H | `api/main_test.go` readiness/liveness/dependency tests; deployment acceptance separate |

## Exact registered route matrix

Every row below corresponds to exactly one OpenAPI operation. Owner predicates
name the domain boundary, not a request-supplied actor/business ID. 'No key' is
an explicit current behavior rather than an instruction to add automatic retries.

| Method and route | Auth / realm | Resource and ownership boundary | CSRF / Origin | Replay / version | Existing test group |
| --- | --- | --- | --- | --- | --- |
| `GET /v1/health` | public | Process liveness; no tenant data | — | read | H |
| `GET /v1/ready` | public | Bounded component status; no credentials/errors disclosed | — | read | H |
| `POST /v1/customer/auth/otp/request` | public | customer challenge; normalized phone/IP durable abuse buckets | O | No key; cooldown/admission | A |
| `POST /v1/customer/auth/otp/verify` | public | customer challenge ID + OTP; consumes once; derives principal | O | one-use | A |
| `POST /v1/customer/auth/refresh` | R-C | customer refresh family; rotates and bounds absolute expiry | O + S | one-use; recent reuse conflict; older reuse revokes | A |
| `POST /v1/customer/auth/logout` | R-C | customer refresh family revoked; unusable credential is no-op | O + S for usable family | state; no key | A |
| `GET /v1/customer/profile` | C | Own principal; provider memberships from owned business | — | read | A |
| `PATCH /v1/customer/profile` | C | Own principal name; phone/realm/memberships not editable | O + S | V; no K | A |
| `POST /v1/provider/auth/otp/request` | public | provider challenge; normalized phone/IP durable abuse buckets | O | No key; cooldown/admission | A |
| `POST /v1/provider/auth/otp/verify` | public | provider challenge ID + OTP; consumes once; derives principal | O | one-use | A |
| `POST /v1/provider/auth/refresh` | R-P | provider refresh family; rotates and bounds absolute expiry | O + S | one-use; recent reuse conflict; older reuse revokes | A |
| `POST /v1/provider/auth/logout` | R-P | provider refresh family revoked; unusable credential is no-op | O + S for usable family | state; no key | A |
| `GET /v1/provider/profile` | P | Own principal; provider memberships from owned business | — | read | A |
| `PATCH /v1/provider/profile` | P | Own principal name; phone/realm/memberships not editable | O + S | V; no K | A |
| `GET /v1/provider/workspace` | P | Business selected by owner_id=principal | — | read | S |
| `POST /v1/provider/workspace` | P | Own business; service IDs validated within workspace | O + S | K + V | S |
| `GET /v1/provider/clients` | P | Owned business; q/archive/cursor/selected-ID scope bound | — | read; HMAC cursor binds actor/filter | S |
| `POST /v1/provider/clients` | P | Client inserted/updated only in owned business | O + S | K + V? | S |
| `GET /v1/provider/calendar` | P | Appointments of owned business only | — | read; hold cleanup within owned business | S |
| `POST /v1/provider/appointments` | P | Own business, active client/service; atomic new-client option | O + S | K | S |
| `POST /v1/provider/appointments/{id}/cancel` | P | Appointment ID + owned business + expected version | O + S | K + V | S/F |
| `GET /v1/public/business` | public | Published business ID; public workspace DTO | — | read | S |
| `GET /v1/public/businesses` | public | Published directory; no clients/appointments | — | read | S |
| `GET /v1/provider/stats` | P | Business owner joins scope all aggregates | — | read | S |
| `PATCH /v1/provider/appointments/{id}` | P | Appointment ID + owned business + lifecycle/version checks | O + S | K + V | S/F |
| `POST /v1/public/business/{id}/view` | public | Published business; visitor-cookie/day dedupe; optional measurement | O | state; no K; consent gap tracked below | S |
| `POST /v1/provider/media` | P | Upload quota and media business selected by owner | O + S | K; hash of upload bytes | M |
| `GET /v1/provider/content` | P | Owned business; private feed may include archived/expired | — | read | M |
| `POST /v1/provider/content` | P | Owned business and media ID in same business | O + S | K | M |
| `PATCH /v1/provider/content/{id}` | P | Content ID in owned business | O + S | K + V | M |
| `DELETE /v1/provider/content/{id}` | P | Content ID in owned business | O + S | K + V | M |
| `POST /v1/provider/avatar` | P | Owned business profile; media ID in same business or clear | O + S | K + V | M |
| `GET /v1/public/content` | public | Published business; only unarchived, unexpired content | — | read | M |
| `GET /v1/provider/media/{id}` | P | Media ID joined to business owner | — | read; no-store | M |
| `GET /v1/public/media/{id}` | public | Published business + current avatar or unarchived/unexpired content reference | — | read; no-store | M |
| `PATCH /v1/provider/appointments/{id}/time` | P | Appointment ID in owned business; confirmed state/version | O + S | K + V | S |
| `DELETE /v1/provider/clients/{id}` | P | Client ID in owned business; archives, preserves history | O + S | K + V | S |
| `GET /v1/public/businesses/{username}` | public | Published username or retained alias; public workspace DTO | — | read; public-booking IP limiter | B/S |
| `GET /v1/public/businesses/{username}/availability` | public | Published business; returns time slots, no client DTOs | — | read; public-booking IP limiter | B |
| `POST /v1/public/businesses/{username}/quote` | public | Published business; server-priced signed snapshot; no identity grant | O | No K; pure quote; public-booking IP limiter | B |
| `PATCH /v1/provider/workspace/username` | P | Own business; unique username/cooldown/version | O + S | K + V | S |
| `POST /v1/customer/bookings` | C | Own customer; signed quote + published business; server chosen client | O + S | K; same customer/quote replay | B |
| `GET /v1/customer/bookings` | C | appointments.customer_id=principal | — | read | F |
| `GET /v1/customer/bookings/{id}` | C | Booking ID + customer_id=principal | — | read; own held cleanup | B |
| `POST /v1/customer/bookings/{id}/confirm` | C | Booking ID + customer_id; mock-only confirmation semantics | O + S | K | B |
| `GET /v1/provider/home` | P | Owned business snapshot; cache key includes principal/date/revision | — | read | S |
| `GET /v1/provider/notifications` | P | provider_id=principal; scoped counts/cursor | — | read | N |
| `POST /v1/provider/notifications/read` | P | Only own notification IDs; foreign IDs do not change foreign state | O + S | state; no K | N |
| `GET /v1/provider/notification-devices` | P | Current session ID only; returns installation/transport, no push token | — | read | N |
| `POST /v1/provider/notification-devices` | P | Validated live provider session; installation/token rebind by possession | O + S | state upsert; no K | N |
| `DELETE /v1/provider/notification-devices` | P | Installation ID + current session ID | O + S | state delete; no K | N |
| `POST /v1/provider/notifications/test` | P | Own notification/mock fanout; disabled in production construction | O + S | K; per-actor test rate | N |
| `GET /v1/provider/notifications/stream` | P | Own revision only; session re-authenticated through stream lifetime | — | read; per-actor/local + global stream bounds | N |
| `GET /v1/provider/calendar/range` | P | Owned business; private appointments/history, max 42 days | — | read | S/B |
| `GET /v1/public/businesses/{username}/calendar` | public | Published business; only date/start/end/state spans, no appointment/client IDs | — | read; max 42 days | S/B |
| `GET /v1/customer/wallet` | C | realm=customer + principal account, own lots/payments/outgoing | — | read | F |
| `POST /v1/customer/payments` | C | Own customer purchase; switches/admission; no caller actor ID | O + S | K | F |
| `GET /v1/customer/payments/{id}` | C | Payment ID + realm=customer + actor_id=principal | — | read | F |
| `GET /v1/provider/wallet` | P | realm=provider + principal account/KYC/payments/outgoing | — | read | F |
| `POST /v1/provider/payments` | P | Own provider SMS-credit purchase; switches/admission | O + S | K | F/C |
| `GET /v1/provider/payments/{id}` | P | Payment ID + realm=provider + actor_id=principal | — | read | F |
| `POST /v1/customer/wallet/refunds` | C | Own available wallet lots; refund to original payment source | O + S | K | F |
| `POST /v1/provider/wallet/refunds` | P | Own purchased lots only; original source refund | O + S | K | F |
| `POST /v1/provider/wallet/sms` | P | Own purchased balance and FIFO lots; no earnings debit | O + S | K | F |
| `GET /v1/customer/bookings/{id}/money` | C | Booking ID + customer_id=principal | — | read | F |
| `POST /v1/customer/bookings/{id}/fund` | C | Booking ID + customer ownership before wallet/booking lock | O + S | K; server lifecycle/settlement checks | F |
| `POST /v1/customer/bookings/{id}/cancel` | C | Booking ID + customer ownership; exact reserved funds returned | O + S | K | F |
| `POST /v1/provider/kyc` | P | Own provider; current session fresh-auth check; encrypted finance payload | O + S | K; fresh session <10 min | F |
| `POST /v1/provider/wallet/withdrawals` | P | Own provider wallet/verified KYC; current session fresh-auth check | O + S | K; fresh session <10 min | F |
| `POST /v1/provider/appointments/{id}/settlement-request` | P | Appointment ID joined to owned business; eligible customer booking | O + S | K | F |
| `GET /v1/provider/campaigns` | P | Campaigns and balances provider_id=principal | — | read | C |
| `POST /v1/provider/campaigns` | P | New draft in owned business; foreign client IDs cannot enter audience | O + S | K; no BV for create | C |
| `POST /v1/provider/campaigns/{id}` | P | Campaign ID + provider_id + draft state | O + S | K + BV | C |
| `GET /v1/provider/campaigns/audience` | P | Active clients of owned business + that business's permissions | — | read | C |
| `GET /v1/provider/campaigns/{id}/estimate` | P | Campaign ID + provider_id; eligible audience in campaign's business | — | read; bounded tx; signed estimate, not send authorization alone | C |
| `POST /v1/provider/campaigns/{id}/send` | P | Campaign ID + provider_id + draft version + signed current audience | O + S | K + BV + estimate proof; reserves credits | C |
| `POST /v1/provider/clients/{id}/sms-consent` | P | Active client ID joined to owned business; cannot override opt-out | O + S | K | C |
| `POST /v1/public/sms/unsubscribe` | public | Opaque token resolves only its campaign business/phone permission | O; bearer token, no S | state; repeat opt-out safe; no K | C |
| `GET /v1/payments/return` | public | Existing opaque payment ID; realm read server-side; no private payment DTO | —; vendor navigation exception | Scheduling timestamp only; 303 to fixed local payment page; never pays | F gap |
| `POST /v1/provider/appointments/{id}/cash` | P | Appointment ID joined to owned business; completed state/balance bounds | O + S | K | F |

## Controls inspected outside the route table

Authentication source is `identity/service.go`: DB session queries bind realm,
access digest, revocation and both expiries. OTP verify locks the challenge,
checks its realm/readiness/expiry/attempt count and atomically consumes it before
creating a principal/session. OTP SMS is outside that transaction, with a
five-second attempt and no blind resend; failed acceptance cannot mark it ready.
Phone/IP counters and serialization are in PostgreSQL, not disposable Redis.
The shared phone/IP buckets also constrain attempts across realms.

Access and refresh secrets are random opaque values, hashed in DB. Auth phone
and contact values use authenticated encryption, with distinct keyed lookup
purposes; caller queries still supply tenant scope. Finance identity/credentials
use the separate finance key. Neither encryption nor a phone blind index
establishes authorization. Current envelopes have no live key-rotation protocol;
V1-27/10 own compatible migration and restore proof.

`httpapi.Auth.cookies` sets distinct realm names and API paths, HttpOnly access/
refresh, SameSite=Lax and Secure when the exact configured origin is HTTPS.
The readable CSRF cookie authenticates nobody. Production construction rejects
HTTP origins, fixture SMS and mock finance. These are source controls; an actual
proxy/browser cookie trace is still required.

`httpapi.Auth.ip` trusts one parseable X-Forwarded-For IP only when the socket
peer is within the configured CIDR; otherwise it uses the socket peer. The
checked-in Nginx template overwrites forwarding headers. Actual peer CIDR,
header overwrite and inability to reach the app around that proxy remain Q4.
A syntactically valid broad CIDR is not deployment certification.

`httpapi.Decode` bounds JSON to 64 KiB, rejects unknown fields and extra JSON.
Media upload separately bounds multipart and decoded dimensions/concurrency;
`media.Normalize` re-encodes accepted JPEG/PNG. Error mappers emit fixed codes/
messages, not SQL/vendor errors. Request middleware creates its own request ID
and omits URL/query/body/cookie/phone/IP from application logs. The proxy's
default/error logging still needs the V1-07/08 deployment check.

Private JSON and image handlers set no-store. Server home read-cache keys include
the principal/date/revision; the Redis dependency is private and cache fallback
does not replace authorization. Browser session clients bind a realm and discard
old transport generations, but mounted-screen identity resets still need
V1-13-b/Q3. `web/public/sw.js` caches only the generic offline document and never
intercepts /v1 requests for caching; the current export fixture config blocks
service workers and cannot prove installed-PWA behavior.

Public payment return is deliberately unauthenticated. It only schedules a
ready payment for authoritative inquiry and redirects to a fixed same-origin
shell. Browser query parameters never mark a payment paid. Public unsubscribe
is deliberately a bearer-token action, scoped by the server's recipient row;
it does not require an authenticated provider/customer. Treat that token as
sensitive and exclude it from logs, analytics and evidence.

## Actionable findings and verification gaps

These are individually scoped open findings. A missing test is not a demonstrated
exploit. Source review did not establish a current cross-tenant bypass; it also
does not prove that all paths are safe.

| ID | Finding / current evidence | Required bounded follow-up |
| --- | --- | --- |
| SEC-01 | Most route wrong-realm tables provide only the other cookie name. Authentication then rejects an empty target cookie before querying DB. They do not exercise a valid opposite-realm token renamed to the target cookie. The auth HTTP flow covers that stronger case for provider GET profile only; identity's direct test covers the primitive. | 26-b: real customer/provider sessions, target-cookie renaming, all 57 access-session operations; assert 401 and no domain mutation or vendor call. Refresh/logout need separate refresh-family cases because absent/wrong logout credentials are a safe no-op. |
| SEC-02 | Cross-owner domain cases exist for clients, media, checkout, calendars/home, payment realm, funding and notice reads. HTTP client search has real A/B scope proof. Same-realm foreign-ID HTTP coverage is incomplete, especially campaign Save/Estimate/Send/Consent and provider cash/settlement/cancel/move/progress. A numerical invented actor is weaker evidence than a second valid account. | 26-b: real A/B owners/customers with distinguishable fixtures; assert denied/empty results, no foreign response fields, unchanged foreign records/balances/credit reservations and no sender/gateway work. Include foreign IDs in mixed client lists and successful own-ID controls. |
| SEC-03 | Origin/CSRF wrappers repeat across registration groups. Existing generic/partial tests do not cover every private mutation with an otherwise-valid session. | 26-b: all 34 private mutation registrations reject missing/wrong CSRF, missing/wrong Origin and cross-site metadata even with exact Origin; anonymous mutators reject bad Origin. Rejections occur before decoding/domain writes. Verify the deliberate token/no-session exceptions from the matrix. |
| SEC-04 | Auth/session and cookie primitive tests are substantial, but there is no direct trusted/untrusted socket-peer/XFF matrix in the inspected HTTP tests. HTTPS template is not deployed proof. | 26-c: add bounded peer/XFF tests, both-realm cookie path/attribute/expiry tests, rotation/revocation negatives and fixed error/log sentinel tests. 26-d/07 operator verifies actual headers, rate attribution, bypass prevention and cookie behavior on HTTPS. |
| SEC-05 | Durable command replay exists for 29 of the 34 private mutations. Profile edits instead use versions; notice-read/device operations are repeatable scoped state updates. Current tests do not fully exercise all operation/actor/realm/body/version collisions. | 26-b/c: test replay and same-key changed input, cross-actor/realm independence and stale versions at HTTP boundaries. Keep no-key exceptions explicit. V1-13-d owns browser ambiguous-command recovery; do not silently add new retries or alter server semantics here. |
| SEC-06 | Append-only audit table/trigger exists. Current INSERT sites inspected are job replay, money reconciliation and credential reset. OTP/session/profile/KYC/withdrawal/consent transitions do not append a security audit entry. Immutable financial/credit journals and command results are useful evidence but are not an actor/action security audit policy. | 26-c: define and implement a bounded sensitive-action event set with authenticated realm/actor, safe resource ID, fixed action/reason/result, server correlation and timestamp. Couple successful state change/audit in the same transaction; test audit failure rollback, duplicate replay and redaction. No OTP, raw tokens, phone/hash, KYC/IBAN, free-form payload or campaign text in audit. Authentication denial/abuse counts need a separately bounded log/metric policy in V1-08. |
| SEC-07 | Public calendar domain serialization already rejects appointment/client/name fields; media public visibility/expiry has domain tests. Route-level privacy/cache regression coverage remains incomplete. | 26-b: request actual public mux routes, serialize realistic private fixture sentinels, verify published/unpublished/archived/expired boundaries and no-store. Provider cookies must not make a public DTO private. |
| SEC-08 | CustomerGate lacks a profile-ID key; payment/receipt screens can retain prior resource data across reads. ProviderGate already keys profile.id. V1-13-b investigation records definite payment A-to-B and receipt error cases; no production fix is claimed by this inventory. | 26-d joins verified V1-13: URL/resource and account-switch negatives, tab logout/expiry, delayed reads, cache disposal and no private browser persistence. Real service-worker/installed-device cases join V1-33. |
| SEC-09 | Existing anonymous profile-view measurement writes a 30-day visitor cookie. It is not consent-certified optional analytics. | V1-27/29 must gate/remove it before real-data analytics certification, as already recorded in tracking.md. Origin validation does not establish analytics consent. |
| SEC-10 | No RLS policies/enabling statements were found in checked-in migrations. Tenant isolation currently depends on authenticated application predicates, scoped command identities and public DTO filtering. Role separation and append-only triggers do not prove tenant isolation. | Decide the ADR below with a named authorized owner and independent review; no automatic acceptance from this draft or passing tests. V1-07 must prove runtime/migration/reporting privileges on the actual topology. |

Sensitive audit implementation must preserve existing domain transactions and
replay identity. An idempotent replay must not fabricate a second successful
audit event. A denied foreign request must not append the victim's details.
Before adding audit code, review the event set, field allowlist, request metadata
propagation and transaction failure behavior. This subcard authorizes no runtime
or migration edits.

## Proposed isolation ADR — decision pending

**Context.** One shared DB/pool serves authenticated providers/customers, anonymous
published reads, money/campaign workers, durable jobs and restricted CLI tools.
Existing queries explicitly derive provider business or customer ownership.
The schema does not currently enforce tenant RLS; source/tests, DB privileges
and deployment therefore remain separate required evidence.

**Options to review.**

1. Continue application-enforced isolation for the bounded one-owner v1, backed
   by the complete route matrix, real A/B negative suites, constrained public
   DTOs, tenant-bound cache/command identities, least-privilege DB roles and
   mandatory review of every new path. This is a proposed option, not an
   accepted risk or a release exception.
2. Add reviewed RLS as defense in depth only after designing transaction-local
   identity/context, explicit anonymous/public policies, worker/CLI access,
   connection reuse/reset, migration privileges and negative tests under the
   actual runtime role. A session variable or role distinction alone is not a
   policy. Do not retrofit policies without those public/recovery paths proven.

**Decision:** not made. **Named accountable owner:** not supplied.
**Owner acceptance/signoff and independent security reviewer:** pending.
No person or founder approval is inferred from an engineering plan.

Whichever option is selected, preserve real cross-owner/realm tests and the
production proxy/cookie gate. Review the decision before adding staff/shared
business access, multiple locations/resources, another HTTP realm, support
impersonation, direct reporting/analytics access, a new public dataset, new
caches/background paths or a changed connection/pooler/DB-role topology.
Any demonstrated exploitable authorization/isolation defect blocks release;
an owner cannot waive that invariant through this ADR.

## Bounded implementation proposal and ownership

The root owns the ledger and shared contracts. Proposed task slices now match
the subcards in [tasks.md](tasks.md):

- **26-a:** this inventory, findings and proposed ADR, Q0 and independent review.
  Owned files: this document and evidence/V1-26-a.md only.
- **26-b:** tests first. Start with a new
  `api/internal/httpapi/security_boundaries_test.go` using the actual Auth.Register
  mux, real isolated-PG sessions and fake gateway/SMS adapters. Keep session/owner
  fixtures private to that package; use existing domain constructors and unique
  IDs rather than disabling auth or truncating unrelated data. Add small focused
  domain tests in shop/media/money/campaign only when assertions cannot be made
  through the mux. Run serial `-p 1 -race` through the integrator. A failed
  negative records a confirmed defect before any fix; unexpected statuses must
  not be weakened into passes.
- **26-c:** after 26-b, implement only demonstrated boundary/proxy/redaction
  repairs and a reviewed atomic audit slice. Likely files:
  `identity/service.go`, the relevant HTTP registration/handler/tests, a small
  postgres audit helper and existing money/campaign transactions. No main,
  worker, OpenAPI or migration change is implied; coordinate any needed shared
  change and additive migration with root. Update auth documentation only to
  behavior actually tested. Separate identity and finance/consent audit changes
  further if transaction review cannot stay bounded.
- **26-d:** after 26-c and its declared V1-13/07/33 dependencies, close browser
  identity/cache/tab/PWA acceptance and operator-owned HTTPS/proxy/rate evidence.
  Export-only fixtures cannot close the actual deployment/SW parts. Record the
  isolation owner decision and review; keep the parent unverified until all its
  original gates pass.

No DB suite, browser suite, normal application process, vendor call, deployment
or production permission change is part of the 26-a design work.

Finance simulator-only actions: `POST /v1/customer/payments/{id}/simulate` and
`POST /v1/provider/payments/{id}/simulate` use the same realm session, CSRF,
Origin and payment ownership boundaries. Live adapters return 404; production
cannot construct the simulator. These mutate only isolated synthetic vendor
state and then run ordinary capture verification. They cannot mint live funds.

`POST /v1/{customer,provider}/wallet/outgoing/{id}/cancel` requires the
matching realm session, Origin, CSRF, idempotency key and outgoing ownership.
The row must still be `created`; a submission race returns conflict without
releasing money. No remote cancellation is inferred from this local action.

### Provider contact extension — 2026-10-21

`POST /v1/provider/clients/import` and `PATCH /v1/provider/clients/{id}/contact`
use provider access authentication, exact Origin, CSRF and durable command keys.
Contact edits additionally require If-Match against the tenant-owned client
version. The current extended contract has 120 operations, including 97 private routes
and 57 mutations; these totals also include the concurrent offers extension. Profiles use purpose-separated encryption bound to the
business and client; imports neither create accounts nor grant SMS consent.
See [contact behavior and tests](../client-contacts.md).
