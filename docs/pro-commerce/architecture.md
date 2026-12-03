# Implementation map and design rationale

This document maps the Pro release onto the existing monorepo. Dependencies flow from the HTTP adapters into domain/store services and from those services into existing Postgres and vendor adapters. The product stays on Go, PostgreSQL, Redis and the existing Next static exports; no new service, consumer identity or analytics system is required.

| Concern | Existing boundary reused | Pro extension |
| --- | --- | --- |
| Catalogue and term calendar | `api/internal/subscription`, migrations 044/047–049 | New immutable terms, Persian calendar term calculation, account-specific current and extended Pro end |
| Checkout and bank reconciliation | `api/internal/httpapi/money.go`, `api/internal/money`, existing Vandar adapter and worker | Order, frozen referral, existing payment intent, verified capture and one atomic grant/ledger update |
| Attribution and marketer wallet | `marketing_referral_codes`, marketing-agent staff role, isolated ledger, `admin/components/agent-commerce.tsx` | Partner pricing URL, optional direct code, first-paid-account marker, pending internal commission evidence |
| Campaigns and credit purchases | `api/internal/campaign`, SMS wallet and command idempotency | Period-limited included allocation per recipient; independent cash-backed credits and recovery |
| Tenant site and SEO | `api/internal/publicsite`, `httpapi/site.go`, apex discovery and canonical profile metadata | Entitlement-aware branded URL, expired-site recovery and opt-in reverse proxy |
| Checkout/browser flows | Existing `/pricing/`, provider OTP/setup, `/provider/subscription/` and generic `/payment/` routes | Preserved link parameters, responsive plan comparison and clear receipt/status recovery |
| Operators and fixtures | Existing standalone admin console, lab Postgres, simulated gateway and Next export browser fixtures | Shareable marketer link plus fallback code and release-specific acceptance checks |

## Payment sequence

1. Browser receives versioned terms, selects an offer, passes a validated order-scoped invitation or optional code. The provider session establishes whose account can place the order. The request idempotency key and authenticated actor identify the command.
2. In one database operation the server validates admission and fixed offer, locks scope, persists the order and immutable source, and associates a stored payment intent. Confirmation is not yet a grant. Repeated user actions recover the existing attempt.
3. Existing merchant payment code sends the browser to the PSP and obtains the authoritative result from PSP verification/inquiry, not from the redirect. Late, pending, reviewed and failed outcomes stay distinguishable.
4. A verified capture writes the immutable capture, extends only the relevant Pro term, claims first-paid-account eligibility once and records the balance effects and commission obligation. Vandar network I/O is outside this transaction.
5. The browser reads the owner-scoped order/payment/grant state again after return. It shows active or extended Pro when the corresponding purchase is recorded, preserves recovery, and never reconstructs finance state from query parameters.

## Storage and invariants

- Orders keep the previous price snapshot even after future catalogue changes. Legacy Basic captures, manual grants and referral assignments remain distinct. A captured order's owner is not derived from marketer claims or webhook input.
- The entitlement clock uses half-open UTC timestamps evaluated against the persisted Jalali anchor in Tehran. Contiguous extension avoids duplicate billing-period allowances; complimentary access is independent of payment and does not create earned commission.
- Attribution identifies the validated source at order admission. The unique first-paid marker applies to the provider account, including historical payments and direct first purchases. A marketer's eligibility for a bank payout remains an admin/finance decision, not a result of visiting the checkout.
- Monthly SMS charges are segments per consented recipient; token and campaign lifecycle checks still run. The same row lock serializes free and paid allocation. The included units record their original window so failures cannot replenish a later month.
- Service profiles exist independently of a paid address. The apex path stays valid and branded URLs are exposed only for suitable published profile handles with live Pro. Neither DNS, a referral URL nor a redirect is authentication.
- CI, test gateway, clickable localhost and controlled real-provider acceptance are distinct levels of evidence. A push is not a production release.

## Non-goals

New automatic billing or bank payout, a custom-domain marketplace, programmatic growth campaigns, permanent free-credit inventory, new PII in marketer reports, and exceptions to the existing role/tenant or origin boundaries are outside scope.
