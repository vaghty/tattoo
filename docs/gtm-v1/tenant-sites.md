# Free business subdomains: implementation and operator acceptance

The feature is disabled by default. The static Next export is still served by Go;
no Next server or second application is required. DNS/TLS and live payment-return
acceptance remain deployment gates and are not established by fixture tests.

## Configuration and rollout

1. Apply additive migration 019 with the normal checksummed migration command.
   It preserves underscore handles as path aliases, generates DNS-safe defaults,
   and adds server-controlled payment-return context. Do not edit migration 007.
2. Keep `APP_ORIGIN=https://vaghty.com`. Set `TENANT_BASE_DOMAIN=vaghty.com` and
   `TENANT_SITES_ENABLED=1` only on a host with apex and wildcard DNS and a trusted
   certificate covering both names. The base domain must equal the origin host.
3. Review the opt-in `web/deploy/nginx.tenant-sites.conf` against the actual proxy
   topology; keep Go private and configure the real `TRUSTED_PROXY_CIDR`.
   The template is not a deployed configuration or certificate issuance command.
4. Test apex, two enrolled tenant hosts, an unknown tenant, unrelated Host values,
   sibling Origins, publication changes and aliases over actual HTTPS. Record
   wildcard renewal and recovery ownership before launch.
5. Certify an actual consenting-customer booking payment, return, cancellation,
   refund and provider payout before enrolling the first pilot shop. Use vendor
   test/certification procedures and explicit operator authorization.

Disabling the feature restores existing apex routing and booking pages. Customer
identities, quotes and balances are unchanged. If disabling after real tenant use,
retain DNS/TLS and direct customers to apex receipt recovery with normal customer
authentication; do not delete aliases, payment records or financial obligations.

## Product and security behavior

- Apex `/business/@name` remains accessible; an enabled DNS-safe shop's canonical
  public profile is `https://name.vaghty.com/`. New apex booking entry links move
  to that host. Existing apex `?id=` receipt links remain valid.
- Username changes accept lowercase letters, digits and internal hyphens, 3–30
  characters, with a leading letter and final letter/digit. Platform names are
  reserved. Historical underscore links remain owned permanently. Existing
  owners select a DNS-safe name before their site can be promoted; they are not
  silently renamed.
- Provider management remains on apex. Tenant APIs accept only that business's
  public content and customer-owned bookings/payments. The host never substitutes
  for authentication or business/customer ownership.
- Cookies remain host-only, Secure on HTTPS, realm/path separated and SameSite=Lax.
  Each mutation still needs the exact request Origin and session CSRF token.
  Shared parent-domain cookies and credentialed cross-origin API calls are absent.
- Customer identity and wallet are platform-wide. Checkout reads only the wallet
  balance plus the current booking's funding state. Global wallet/history links
  go to apex and can require customer authentication there.
- Unpublishing hides public profiles/new booking entry, while existing receipts,
  customer auth and funding/status recovery continue. Alias hosts remain mapped
  to the same business. A gateway return uses the stored, validated initiating
  host and a fixed status path; arbitrary return URLs are ignored.
- The public profile contains no automatic visitor-cookie write. Optional
  analytics activation belongs to the privacy/consent workstream.

## Verification

Local checks cover host parsing, configured origins/ports, canonical names,
tenant public/private ownership, sibling-Origin rejection, publication/recovery,
payment continuation and limited booking-money reads. Browser fixtures cover
tenant root rendering and booking navigation; they neither start servers nor
prove DNS, TLS, cookie behavior in a deployed browser or real PSP success.

Required external evidence: trusted apex/wildcard certificate and renewal,
proxy bypass rejection, real host-only cookie trace on two hosts, actual mobile
booking, share preview/canonical crawl, retained-alias/unpublished recovery, and
certified payment/refund/payout return behavior. Keep these gates open until the
operator records their evidence.
