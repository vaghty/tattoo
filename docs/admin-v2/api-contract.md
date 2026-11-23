# Reference API contracts

Protected mounts use /v1/admin. The middleware checks the indicated right. Services also validate the principal. The literal route inventory below is supplemented by the collection loop in admin.go.

| Method | Path | Right | Registration |
|---|---|---|---|
| GET | /system | system.read | api/internal/httpapi/admin.go |
| GET | /session | authenticated | api/internal/httpapi/admin.go |
| POST | /auth/activity | authenticated | api/internal/httpapi/admin.go |
| POST | /auth/logout | authenticated | api/internal/httpapi/admin.go |
| POST | /auth/step-up | authenticated | api/internal/httpapi/admin.go |
| GET | /overview | overview.read | api/internal/httpapi/admin.go |
| GET | /search | authenticated | api/internal/httpapi/admin.go |
| GET | /policies | policies.read | api/internal/httpapi/admin.go |
| POST | /cases | cases.write | api/internal/httpapi/admin.go |
| POST | /cases/{id}/actions | cases.write | api/internal/httpapi/admin.go |
| POST | /staff/{id}/revoke | staff.revoke | api/internal/httpapi/admin.go |
| GET | /agent/referrals | agent.links.read | api/internal/httpapi/admin_agent_commerce.go |
| POST | /agent/referrals | agent.links.read | api/internal/httpapi/admin_agent_commerce.go |
| GET | /agent/wallet | agent.payouts.read | api/internal/httpapi/admin_agent_commerce.go |
| POST | /agent/identity | agent.payouts.read | api/internal/httpapi/admin_agent_commerce.go |
| POST | /agent/withdraw | agent.payouts.read | api/internal/httpapi/admin_agent_commerce.go |
| POST | /businesses/{id}/pro-grants | businesses.manage | api/internal/httpapi/admin_manage.go |
| GET | /management/stats | businesses.manage | api/internal/httpapi/admin_manage.go |
| POST | /auth/password/change | authenticated | api/internal/httpapi/admin_manage.go |
| GET | /agents | agents.read | api/internal/httpapi/admin_manage.go |
| POST | /agents | agents.manage | api/internal/httpapi/admin_manage.go |
| GET | /agent/overview | agent.overview.read | api/internal/httpapi/admin_manage.go |
| GET | /businesses/{id}/workspace | businesses.manage | api/internal/httpapi/admin_manage.go |
| POST | /businesses/manage | businesses.manage | api/internal/httpapi/admin_manage.go |
| POST | /customers/manage | customers.manage | api/internal/httpapi/admin_manage.go |
| GET | /offers/{id} | offers.read | api/internal/httpapi/admin_offers.go |
| GET | /offers/configuration | offers.read | api/internal/httpapi/admin_offers.go |
| POST | /offers/controls | offers.manage | api/internal/httpapi/admin_offers.go |

GET collections include businesses, customers, bookings, cases, audit, staff, notifications, transactions, outgoing and activity. Transactions and outgoing use finance.read. Others use the resource name plus .read. Business, customer, booking and case detail use the collection path plus /{id}. List parameters include q, status, cursor, entity, from, to, limit, priority and owner. Each projection implements its own filters.

GrantPro accepts ends_at (timestamp) and reason (8–500 characters), with Idempotency-Key. Success includes id, business_id and ends_at. The service requires super_admin, a future end time and a fresh management session. The business row is locked. No invoice or payment is inserted by this command.

Admin.fail maps validation and field errors to 400, session/credential failures to 401, denial and expired step-up to 403, missing records to 404, stale versions or reused keys to 409, throttling to 429 with Retry-After, and unexpected failures to 503. The existing API has no general 422 field-error contract.

In the working tree GET /search additionally returns a transactions collection for principals with finance.read. It uses the existing audited list and its exact payment ID, external ID and booking ID predicates. The UI links each result to the transaction directory filtered by payment ID.

| Candidate route | Authorization | Request and response |
|---|---|---|
| GET /v1/admin/businesses/{id}/subscriptions | subscription.read, fresh MFA | Optional cursor, maximum 80 characters. Returns items, total, as_of and next_cursor. Pages contain up to 20 grants in descending ID order. Items include id, source_kind, state, starts_at, ends_at, version, created_at and effective evaluated at as_of. A missing business returns 404. |
| GET /v1/admin/monitoring/overview | observability.read, fresh MFA | No caller-supplied queries. Returns observed_at, status and metrics. Status is fresh, stale or unavailable. Missing measurements are omitted. A disabled or unreachable datasource returns 200 with unavailable so operators can distinguish it from authorization or audit failures. |
| GET /v1/admin/businesses | businesses.read | from and to filter businesses.created_at by inclusive Tehran calendar dates. Existing cursor and publication filters compose with the dates. |

## Field-limited profile correction

PATCH /v1/admin/businesses/{id}/profile accepts a JSON object with field, value, version and reason. The editable fields are name (100 characters), bio (240), address (300) and neighborhood (100). Limits count Unicode code points. Control characters are invalid. Published profiles require a nonblank name, address and neighborhood. Empty string explicitly clears a permitted field. Omission of value, a no-op or an unsupported field is invalid.

A super admin needs businesses.profile.write, a session purpose, fresh MFA, CSRF and an Idempotency-Key. The handler returns admin.profile_disabled (503) while ADMIN_PROFILE_CORRECTIONS_ENABLED is false. GET /session reports profile_corrections_enabled for an authorized operator when enabled. The business detail response includes the current version. A successful correction returns id, the incremented version and request_id. A stale version or reused key with different input yields 409. A replay revalidates the session and MFA before returning the stored result.

The transaction locks the business, updates one JSONB path and adds an append-only audit entry. change_summary includes the field name, presence of values before and after, and both versions. The audit projection includes this summary. Raw previous and new values are omitted from the audit and command response. GET /audit?q={request_id} locates the outcome.

POST /v1/admin/businesses/manage retains its existing whole-workspace behavior. shop.Store.SaveInTransaction can cancel held and pending appointments when saving an unpublished workspace. The new correction form calls PATCH exclusively.

The unauthenticated login handlers within the staff network boundary are POST /auth/password/verify, /auth/otp/request, /auth/otp/verify and /auth/totp/verify. Successful OTP verification alone does not issue a staff session. The session exchange also validates TOTP, device and purpose.
