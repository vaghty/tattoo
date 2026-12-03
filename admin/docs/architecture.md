# Architecture and operator runbook

## Surfaces and dependencies

`admin/` is an independent Next 16.3.8 / React 19.2.8 static export, using
Yarn 4.18.0, Refine 5.0.12 and Next router 7.0.5. shadcn-style components
are owned locally over Radix primitives and Tailwind 4.3.3. Assets come from
the current `web/` brand; font licenses travel with them. Fire #ca2a02,
smoke #faf7f6, white #ffffff, ink #201b18, green #0b572f. Vazirmatn is the
UI font; Lalezar is reserved for the wordmark/login. Dense tables, an action
queue and quiet status tokens carry the design. Dark surfaces use the prototype's
One Dark neutrals. This deliberately follows this standalone app, not the
historical sibling dark/azure frontend.

No browser database access, new database, alternative backend, third-party
telemetry, localStorage auth or service worker. Refine providers map explicit
Go resources, bounded cursor reads and domain-specific case mutations. Every
unknown or unsupported write rejects. Query caches are recreated on session
replacement and hidden tabs conceal/inert private UI while preserving same-session drafts. In-flight responses
from a replaced identity are discarded. API responses are `no-store`.

The Go additions use the existing pgx/transaction/idempotency/audit machinery:
`internal/admin`, `internal/httpapi/admin.go`, additive migrations 036/038 and
`admin_config.go`. Existing identity, booking, money and SMS remain their owners.
Only thin registration hooks touch existing Go files. The user's final requested
shared launch commands extend root `Makefile`, `scripts/dev.py` and its existing
tests; root README/agent context document the three-app development workflow.
Admin application configuration/dependencies remain here. A concurrent offers implementation adds independent
hooks under `internal/admin/offers.go` and `httpapi/admin_offers.go`; preserve it.

## Staff trust boundary

Admin is off unless `ADMIN_ENABLED=1`. Mounting requires exact dedicated
`ADMIN_ORIGIN`, explicit non-global `ADMIN_ALLOWED_CIDRS`, private
`ADMIN_KEY_FILE`, a key independent of auth/finance, and a runtime database role
without superuser/BYPASSRLS. Use a restricted runtime role separately from the
migration owner. Production mounting additionally requires FORCE RLS on the nine existing source
tables and a runtime role that cannot act as their owner. The baseline has no
complete tenant RLS migration; production mounting deliberately fails closed
until that existing-project security work and policy review are complete.
Existing baseline RLS coverage needs a deployment review;
setting transaction context alone is not proof of database isolation.

Staff principals/challenges/sessions use independent tables, purposes, cookies
and HMAC domains. Invite-only host provisioning requires actual enrollment proof.
Login: fresh SMS OTP → enrolled RFC6238 TOTP → purpose → device-bound opaque
session. OTP is random and has 120s expiry, 60s cooldown, 5 guesses, 5 requests
per phone/hour and 20 per IP/hour. MFA counters lock repeated failures; accepted
TOTP time steps cannot replay. TOTP/phones are AES-GCM protected using the
admin-only key. No fixed code is wired into admin, including in development.

Defaults: 15-minute absolute session, 5-minute idle timeout, 5-minute step-up
freshness. Configurable with `ADMIN_SESSION_MINUTES` (max 60),
`ADMIN_IDLE_MINUTES` (not longer than lifetime) and `ADMIN_FRESH_MINUTES`
(max 5). There is no sliding refresh. Background session/list polling never extends
idle expiry. A CSRF-protected interaction heartbeat, at most once per minute
after trusted keyboard/pointer input, can refresh idle time but cannot revive
an expired session or extend its absolute deadline. A new login revokes older staff sessions.
These conservative engineering defaults create no financial approval policy.
Secure/HttpOnly/host-only/SameSite=Strict cookies carry access and device values.
Session hashes stay in the database; CSRF stays in memory. Every mutation checks
exact Origin and CSRF. Network checks apply before authentication. A configured trusted proxy can assert
`X-Forwarded-Host` when it rewrites Host (including the local Next proxy); this
header is ignored from untrusted peers. For local dev, explicitly trust only
the loopback proxy and allow the actual staff loopback address. Only the
last address supplied by the explicitly trusted proxy is considered; untrusted
forwarding headers do not change client identity.

Backend permissions are explicit and deny by default, including for super_admin.
No built-in role can reveal full personal fields, override KYC/capacity, edit
ledger/policy, or execute money. Staff roles are provisioned by host control;
the UI cannot grant a powerful role or reset TOTP. Case visibility is scoped to
business function, creator or assigned owner. Only owner/supervisor can change
a case; only supervisors assign another owner. Sensitive staff revocation needs
fresh TOTP, confirmation, reason, idempotency and audit, with next-request
revocation enforced in PostgreSQL. No Redis cache can prolong a revoked session.

Every admin HTTP result, including reads and denied requests, is recorded before
the buffered response/cookies leave the server. Resource read audits also carry
the staff-entered access purpose. Audit unavailability returns 503. Consequential
case/staff events commit atomically with command results. Historical audit and
case evidence are immutable. Names/IDs are minimized; contacts are fully masked,
CRM notes/health/profile fields, bank identity, OTPs, tokens and message bodies
are never selected. There is no PII reveal endpoint or bulk export.

## Provisioning

Use a restricted host, stable credentials, actual enrolled authenticator and
private files. Do not run this against production without the staff authorization
record. Provisioning does not start an app, send a message or mint a session.

1. Provision a dedicated 32-byte random admin key in a mode-0600 credential
   file outside the repository. Keep its encrypted backup separate from data.
   Never replace an existing key; this implementation has no key-rotation UI.
2. Apply additive migrations through the existing explicit migrate command.
3. Prepare a **mode-0600** JSON enrollment file off-host containing `name`,
   E164 `phone`, one explicit `role`, base32 `totp_secret`, current `totp_code`,
   accountable `operator` label and `reason`. Deliver it by the approved secret
   channel. No enrollment secret appears in shell arguments, stdout or audit.
4. Run the existing built binary: `server admin provision PRIVATE_JSON_FILE`,
   with `DATABASE_URL` and `ADMIN_KEY_FILE` configured securely. Duplicate
   accounts are rejected; this command cannot replace roles/TOTP.
5. Configure the dedicated origin, CIDRs, trusted proxy and restricted DB role;
   have the operator start the backend. Log in with the actual OTP sender and
   authenticator. An SMS test sink cannot deliver a staff login.

TOTP recovery, access restoration, powerful role changes and two-person approvals
remain blocked pending approved procedures; do not repair them through raw SQL.

## Pro sales referrals

The marketing dashboard shares an apex checkout link under
`https://vaghty.com/pricing/?ref=CODE` and a separately copyable code. The agent
only sees their own links and dedicated wallet activity. Already-distributed
signup links still retain their historical purpose; assigned businesses and
signup attribution do not establish eligibility for a new Pro commission.

The checkout service, not the admin UI, validates the referral and records it
against the order. The first qualifying subscription payment for a provider
account can produce a 90% commission after verified capture. Renewals and
complimentary grants do not produce commission, and capture never requests a
bank transfer. Existing wallet identity, fresh step-up, KYC, and gateway
payout controls still apply to bank withdrawals.

## Deployment and rollback

The Dockerfile packages only the static admin UI using pinned Node/Nginx images.
`scripts/headers.mjs` hashes static inline Next scripts and generates CSP headers;
it permits no inline scripts by wildcard. Radix inline styles remain permitted.
Review advisories for the pinned images before promotion. The image has no API
credentials and runs as the nginx user. It has not been deployed or certified.

Build context is the repository root because appearance helpers are shared with `web/`: `docker build -f admin/Dockerfile -t ADMIN_IMMUTABLE_TAG .`.
The compose file exposes static UI only at loopback 8081. The host HTTPS template
routes `/v1/admin/` directly to existing Go on loopback 8080 and other paths to
8081; all other `/v1/` paths are denied. The template defaults to denying external
networks until staff VPN/CIDRs and certificates are installed. Go must trust only
the actual proxy peer CIDR, not arbitrary Internet forwarding headers. Do not
cache private API responses or document shells. Hashed chunks are immutable.

Apply migrations first, verify health/schema and staff boundaries in staging,
then promote the exact image and record rollback artifacts. Frontend rollback
restores an existing image; disabling admin stops privileged routing. Do not
drop audit/case/staff tables or modify checksummed migrations. Existing customer,
provider, financial obligations and workers continue under their original API.
Production DNS/TLS, allowlist, restricted role, key backup/restore, real MFA and
load/privacy acceptance are external gates, not checked off by a local build.
