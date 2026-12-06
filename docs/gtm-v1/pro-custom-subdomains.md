# Pro custom subdomains: implementation and release gates

A Pro business can claim a DNS-safe label such as `raha` without changing
`raha-barbershop`, its business ID, or its permanent apex profile. The settings
API requires the provider owner session, same-origin and CSRF checks for writes,
an idempotency key and the workspace version. Availability is a hint, not a
reservation; PostgreSQL decides the final claim.

## Contract and compatibility

- Migration 063 seeds the shared hostname registry from DNS-safe legacy path
  aliases. Username and custom-host claims serialize on the same unique key.
  Claimed names remain assigned through rename, disablement, expiry and business
  removal; they are never automatically released for reuse.
- Existing legacy hosts work as before until the owner sets a custom preference.
  A saved preference can be active, paused, unpublished, expired, or waiting
  for platform ingress. Renames have a one-day cooldown. Renewing a grant
  restores an enabled preference, subject to publication and platform ingress.
- A historical host redirects new public journeys to the current canonical
  host or apex. It cannot admit fresh tenant bookings, but can still recover
  authenticated owned bookings and payments. The server validates the stored
  host and business pair for payment returns; clients cannot choose the target.
- The owner UI makes activation explicit. Apex management is never available
  from tenant hosts. Public URLs are attested by Go, and browser validation
  checks the label, base domain, scheme, port and exact path.
- DNS remains wildcard-based; do not create new DNS records for individual
  businesses. Keep tenant assets and HTML isolated by host and preserve host-only
  cookies, receipt routes, canonical metadata and sitemap separation.

## Next production release

1. Require a green GitHub run for the release SHA (Go race and PostgreSQL
   integration, migration checks, web/admin builds and browser checks).
2. Record the live SHA, schema and ingress baseline. Verify an encrypted
   off-host restore in an isolated environment, with vendor sending/payment off.
   Rehearse a binary/routing rollback. Apply the additive migration using the
   normal validated release procedure. Never remove the hostname registry as
   part of rollback, or make old labels available for a different business.
3. Before allowing public promotion, establish and record the intended DNS
   authorities at the registrar. Confirm parent DS records match the intended
   zone signing keys, then confirm ordinary validating resolver answers for
   apex and representative wildcard names. Verify wildcard TLS and renewal,
   the wildcard Nginx vhost, trusted proxy checks and both replica pools.
4. Verify HTTPS, PWA shell, profile and booking paths from at least one Iranian
   mobile carrier and one fixed-line provider without VPN, plus an external
   network. Confirm no shared tenant caches or cookies, and no leaks of
   management routes. Use consenting pilot accounts and isolated payment
   fixtures; never create test production finance operations.
5. On the pilot, cover initial activation, collision and concurrent claim,
   URL/QR sharing, rename, disable, unpublish and grant expiry/renewal. Confirm
   old receipt recovery and callback destinations, and exercise routed alerts.
   Do not announce public availability until these checks pass.
6. If public promotion needs rollback, keep the wildcard route and hostname
   ownership available for existing receipts. Prefer reverting public
   admissions while keeping compatibility routing; before reverting to a
   binary that lacks recognition of custom labels, provide verified apex
   receipt recovery and stop sending new custom links. Do not remove schema,
   reassign names, or touch existing booking/payment data.

See [tenant architecture](tenant-sites.md), the production operations runbook,
and the audit closure checklist for platform-wide requirements.

## Marketing kit

From the business profile, open the sharing tools to choose the profile or
booking QR and select one of three Vaghty artwork themes. The tool renders the
business name, optional address and editable message locally; no business data
is sent to an image-generation service. Print the A5 PDF at actual size, or
download the 1080 × 1920 PNG for Instagram Stories. Keep the QR and its white
margin unobstructed. The PDF/PNG are snapshots, so refresh them after changing
the copy or address; historical brand links remain owned by the business.
