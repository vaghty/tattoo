# Pro business subdomains: implementation and operator acceptance

The 3 December 2026 [Pro commerce contract](../pro-commerce/README.md) supersedes
the historic free-subdomain offer. Basic retains its free public booking profile
at `vaghty.com/business/@handle`. A separately purchased custom DNS domain is
out of scope. The static Next export is served by Go; no extra application is
needed.

## Configuration and rollout

1. Apply migrations 019 and 055 with the normal checksummed migration command.
   Existing underscore usernames and alias ownership remain intact; do not edit
   applied migrations. Run the paid/complimentary/expired verification suite
   against a disposable database before deploying.
2. Keep `APP_ORIGIN=https://vaghty.com`. Before setting
   `TENANT_BASE_DOMAIN=vaghty.com` and `TENANT_SITES_ENABLED=1`, prepare apex
   and wildcard DNS and a trusted certificate covering `*.vaghty.com` and the
   existing apex/explicit hostnames. Maintain DNS-01 renewal (with a managed
   credential and a renewal failure alert); issuance is not part of the deploy
   script. Keep Go private and configure the real `TRUSTED_PROXY_CIDR`.
3. With the new app image running and verified, an authorized host operator can
   select the opt-in vhost using
   `VAGHTY_TENANT_VHOST=1 deploy/production/nginx/switch-pools.sh refresh`
   on the existing replica pool (use `promote` if first selecting the tested
   pool). The reviewed production artifact is
   `deploy/production/nginx/tenant-site.conf`; the old `web/deploy` template is
   not the current production topology. Subsequent refreshes retain the tenant
   vhost unless explicitly overridden. Existing apex, API, admin and www vhosts
   retain exact precedence and their original write/callback constraints.
4. Test apex and API readiness, exact admin/www routes, two enrolled Pro hosts,
   a Basic shop, an unknown label, unrelated Host values, sibling Origins,
   revocation/expiry, publication changes and aliases over actual HTTPS.
   Branded links must be absent for unpublished, legacy-underscore and Basic
   shops. Verify the configured group is ready before sharing real Pro links.
5. Certify the authorized booking/payment scenario and a retained-host receipt
   after Pro lapse, including cancellation/refund as applicable. Preserve
   network timing and finance controls from the existing release runbook.

Turning off new Pro sales does not disable already-paid branded sites. If the
tenant rollout itself must be disabled after real usage, retain DNS/TLS and
review existing tenant receipt/callback routing before removing the vhost or
disabling the application boundary. Provide apex receipt recovery with normal
customer authentication, never delete aliases or financial obligations, and
remove the tenant vhost before disabling the application tenant boundary.
Do not recycle existing handles, cookies or receipts.

## Product and security behavior

- Apex `/business/@name` remains accessible. A **published business** with a
  DNS-safe handle and an active paid Pro or audited admin Pro grant has canonical
  URL `https://name.vaghty.com/`. Future, expired, revoked or historic paid Basic
  grants do not qualify. Customers who open a new booking at the apex are
  redirected to the branded site only if Go verifies eligibility. Unknown
  hostname identities are never assigned arbitrarily. Public metadata,
  shareable links, QR codes and sitemap output use the server decision.
- When branding ends, a retained handle links to the normal apex public site
  if the business is still published. New tenant intake stops, while existing
  bookings, same-host authentication, receipt recovery and payment return
  continuation remain available to their owners. Unpublication hides new public
  entry on both hosts without losing prior receipts.
- Username changes accept lowercase letters, digits and internal hyphens, 3–30
  characters, with a leading letter and final letter/digit. Platform names are
  reserved. Historical underscore links remain owned permanently. Existing
  owners can select a DNS-safe name; none are silently renamed.
- Provider management remains on apex. A hostname only selects a business; it
  does not replace customer authentication/ownership, realm checks or staff
  authorization. Public reads, quotes and new booking writes are tenant-pinned.
  Branded-site eligibility is read via a scoped boolean; neither private grant
  records nor order/commission data enter public payloads.
- Cookies remain host-only, Secure on HTTPS, realm/path separated and SameSite=Lax.
  Each mutation requires its exact request Origin and existing session CSRF
  checks. No parent-domain cookies or cross-origin credential forwarding.
- The customer wallet still spans the platform. A tenant booking view exposes
  only the balance and funding state for that booking. Global wallet/history
  links open apex and may require authentication there.
- A gateway return uses the stored initiating host and a fixed status path.
  Callback, vendor-status and mutation requests never retry across upstreams
  once sent. Only public, sanitized routes are written to Nginx access logs.
- The public profile does not mint a visitor cookie. Analytics is not part of
  this change.

## Verification

Go suites cover host parsing, exact API ingress, independently scoped sites,
canonical URLs, publication/cancellation, brand revocation, expired/future
grants, receipt recovery, callback continuation, and sibling-Origin rejection.
Run `python3 deploy/production/nginx/verify-nginx.py --tenants` using local
Nginx/dummy upstreams for wildcard TLS, exact host precedence, read failover and
write no-retry. The static Playwright `tenant-sites.spec.ts` fixtures exercise
the booking and retained-receipt screen without an app server.

These fixtures do not certify live DNS/TLS, wildcard renewal, merchant acceptance,
delivery, or availability at any load. Record live evidence separately.
