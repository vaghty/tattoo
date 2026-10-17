> Historical contract plan. Its absent-feature inventory, fee language and
> parent-workspace references are superseded by the [current standalone contract](v1.0/contract.md),
> [free-wallet policy](free-wallet-sms.md) and implemented [OpenAPI](../api/openapi.json).
> Use [v1.0 task state](v1.0/state.json) for remaining work.

# Contract and feature boundary

`api/openapi.json` is valid OpenAPI 3.1 (JSON form). Its executable `paths` contain
only implemented endpoints. `x-launch-inventory` preserves all 45 feature groups
from plan §19, including extensions and their authorization requirements. It must
not be presented as 45 working features. Vendor callback DTOs cannot be frozen
before the selected vendors are known.

`node scripts/contracts.mjs` generates frontend types from its schemas;
`--check` fails on drift. Add exact resource/request/response schemas and examples
when the owning feature begins, before writing a screen. The generator rejects
unsupported schema constructs rather than emitting `any`.

## Fixed screen/action map

| Exported shell | Action/API group | Step |
|---|---|---|
| `/` | labelled demo and working login entry | baseline, 3 |
| `/login/` | realm OTP request/verify, refresh | 3 |
| `/account/`, `/provider/account/` | profile, preferences, logout | 3, 10 |
| `/provider/setup/` | business, templates, services/deposit, hours, exceptions, publish | 4 |
| `/discover/` | public catalog search/neighbourhoods | 4 |
| `/business/` | public profile/services | 4 |
| `/book/` | availability, quote, create, first-visit, confirm | 5, 6 |
| `/bookings/`, `/booking/` | own booking list/detail, cancel, move, refunds, disputes, objections | 5, 7–9 |
| `/payment/` | own payment status/verify | 6 |
| `/provider/`, `/provider/calendar/`, `/provider/booking/` | diary, manual appointment, arrival, checkout, no-show, settlement | 8 |
| `/provider/clients/` | tenant client list/edit/history | 8 |
| `/settlement/` | customer balance read/pay | 8 |
| `/provider/money/` | KYC, wallet, receivables, payouts | 9 |
| `/notifications/` | realm inbox/read/ack/devices, live updates | 10–11 |
| `/admin/login/`, `/admin/` | separate MFA/restricted support/recovery | 9, 12 |

The implemented exports are `/`, `/login/`, `/account/` and `/provider/account/`. Query-string record IDs are identifiers, never
authorization. Future routes do not appear in navigation until their feature is
implemented. Shared AppShell and RequestState use the existing Fire tokens.

## Wire examples and recovery

Existing read:

```http
GET /v1/ready
200 Content-Type: application/json
Cache-Control: no-store

{"status":"ready"}
```

Existing unknown API path:

```json
{"code":"request.not_found","message":"این مسیر وجود ندارد.","request_id":"req_…"}
```

Implemented profile/auth mutations use `X-CSRF-Token` from the realm profile/login response,
an exact Origin check before authentication, `If-Match: "3"` for versioned writes
; future booking/money commands additionally use an `Idempotency-Key` bound to the exact request body. These headers do not
substitute for realm authentication or tenant ownership. Auth bootstrap includes the principal, CSRF token and an empty membership list; the catalog feature will populate real business/location/practitioner IDs. Future booking DTOs will include server-authorized actions.

| Result | Client behavior |
|---|---|
| 400/415/422 | retain draft, correct fields/content; no retry loop |
| 401 | one refresh per mounted realm session, retry original request once |
| 403/404 | safe unavailable state; remove private stale content |
| 409 | recover conflicting slot/key from authoritative resource |
| 412 | reload latest version; preserve draft for explicit comparison |
| 428 | fetch resource version before attempting an edit |
| 429 | honor server retry timing; no automatic command replay |
| 202 | resource/status URL; do not claim completion |
| timeout/network/5xx mutation | outcome unknown; check status or reuse same command key |

Money schemas are integer Rial strings. Time is UTC RFC3339. Quote responses must
include policy/service versions, server expiry, total/floor/chosen deposit/fee,
remaining balance and cancellation text. They will be specified with Step 5, not
computed in the browser. No API is added to claim external payment success.

## Intentional differences from parent chapter 52

The local launch inventory includes provider profile/auth, explicit item and
exception routes, cancellation preview, recovery reads and notifications missing
from the abbreviated parent catalog. Separate cancellation preview and commit
avoid the parent shorthand ambiguity. All booking mutations require idempotency.
OAuth, phone-change, health aliases/public version, reviews, favourites, media,
social/chat, consultation, imports, staffing, promotions, top-ups and instant
payouts remain omitted. The parent catalog is the wider platform, not a set of
already implemented local handlers.
