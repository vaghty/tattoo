# Android A01 security: trust model and data of record

**Status: source audit and A02 decision draft, not native implementation, approval, or a test result.** Exact source: private `vaghty/barbers`, `main` commit `55fad60e5fd166213747be0413f266515a4f653a`, tree `8f4fec55259b2fc574755b01fe7e8da3cbef42e9`. The 974-line Android plan was read in full. Companion `security-threat-model.jsonl` gives per-control impact, exact source/blob/lines, proposed safeguard, ordinary synthetic verification and owner/gate; `main_verified` attaches to source bytes, not runtime or native controls. No app, DB, device, CI or production test, source change, external scan, secret, live provider, or real personal data was used. Older dev audit may corroborate context only; it is not main runtime proof.

## Decision for the baseline

- **Keep private data memory-only.** Earliest usable native scope: stateless public shell and independently authenticated online flows after protocol acceptance; durable public artifacts only if the projection is explicitly public, bounded, and not an appointment/availability/entitlement assertion. Protected cold offline state is unauthenticated by default. No encrypted private snapshot or account outbox can be enabled by selecting a library, introducing a feature flag, or treating the plan as approval.
- **Retain existing browser and staff boundaries.** Database-backed browser OTP/access/refresh is realm-specific (`api/internal/identity/service.go:58–65,169–305`), cookie issuance is realm-specific (`api/internal/httpapi/auth.go:170–198`), and the dedicated admin runtime rejects superuser/BYPASSRLS and checks forced policy/source ownership (`api/admin_config.go:95–140`). Browser/admin privileges are not a native API and share nothing with mobile merely because a phone, device, or login page matches. Do not copy the old historical statement that the repository has no admin or RLS (`docs/v1.0/security-boundaries.md`); current source wins. Table-specific RLS and admin-role checks do not prove all application authorization or live grants.
- **Do not copy the browser's offline thresholds into Android.** Current main already has bounded **RAM-only** private projections: scope bound to verified profile/membership/origin/tenant fence, 15-minute proof and 30-minute projection, lock on background, clear/revalidate on account changes or authorization loss. Only redacted public Discovery cards can survive restart under its approved browser design (`web/lib/api/offline-views.ts:4–24,42–74`, `docs/mobile-offline-read-model.md:3–17`). PWA worker caching static verified generic shells is not private persistence permission (`web/public/sw.js:139–171`).
- **Main vs dev matters.** The pinned main tree has username-derived `ResolveBrandedSite` at `api/internal/httpapi/site.go:14–68` and `api/internal/shop/username.go:82–102`, plus the host-aware browser return below. It does not contain dev's separate subdomain migration or Android app/manifest, tracked App Links association, or native credential protocol as defined by the plan. No statement about deployed domain association, DNS, policy flags, or actual devices follows from this checkout.

## Trust boundary diagram (proposed native parts)

```mermaid
flowchart LR
 subgraph D[Android installation: device is not an authorization authority]
   UI[Neutral shell and explicit account selection]
   Scope[Immutable active realm subject workspace session generation]
   Vault[Per-account Keystore vault; short-lived access in memory]
   View[Public bounded cache; private memory-only default]
   Queue[One scoped allowlisted queue only after approval]
   UI --> Scope
   Vault --> Scope
   Scope --> View
   Scope --> Queue
 end
 subgraph S[Authoritative Go/PostgreSQL boundary]
   API[Authorized Go operations: enforce actor realm resource workspace entitlement]
   PG[(Canonical sessions, appointments, ledger, consent and entitlements)]
   API --> PG
   Worker[Bounded finance worker verifies original intent; no app authority] --> PG
 end
 Web[Existing browser and separate staff host/session] --> API
 Scope -->|Approved native transport over validated HTTPS; no shared browser/Admin cookies| API
 Queue -->|Revalidate authorization and immutable command id| API
 N[OS App Link or notification provider] -->|Generic hint; not identity, permission or state| UI
 PSP[System browser and approved PSP] -->|Original attempt hint; verified status only| Worker
 PG -->|Encrypted scoped backups; independently controlled, separate recovery evidence| Backup[Restricted operational recovery]
```

## Data-of-record and retention boundary

| Classification / examples | Canonical authority | Native behavior before/after approvals |
|---|---|---|
| **Public, bounded:** verified published display/catalog cards, generic local assets | Go and PostgreSQL publication/expiry; native projection not canonical | Offline read with timestamp, TTL/quota and revocation/regeneration path. No private media, account navigation history, quote, arbitrary search, passwords or credentials by association. Later signed media policy needed for anything beyond approved public records. |
| **Private operations:** coarse calendar and customer booking summaries, permitted preferences | Go/PostgreSQL role/resource check, server now and record version | Memory-only initially, no cold account discovery. After A02 only redacted field-allowlist projection, per-account keys/files, session/tenant lease, purge under owner-approved TTL and reliable time; read-only and unmistakably stale offline. No stale slot can initiate a command. |
| **Restricted:** CRM named contacts/notes, private attachment and previews, receipts/refunds/wallet/KYC/payment links/OTP | Authorized service and constrained PostgreSQL/object storage; not device cache or System UI | Never durable by default. Wallet/KYC/OTP/financial receipts remain no durable cache under plan; online fresh auth where required. No push/analytics/clipboard/screenshot/export by default; private image cache in memory or reviewed later. Photo Picker, deliberate camera or controlled public share only. |
| **Credentials and local keys:** refresh, access, vault/DB data key, signing | Session authority in PostgreSQL; platform key protection in Keystore; protected signing operator | Separate scoped refresh/key entries and access in memory under future ADR. No raw proofs in logs, backups, RUM or persisted JS stores. No credentials in link, push or queue. Lost/inaccessible key ⇒ fail closed, purge that scope and reauthenticate, recover server history separately. |
| **Server transactions** for status/capacity, booking, payments, consent, entitlement | PostgreSQL domain transaction + verified payment reconciliation, append-only integer-Rial ledger | Native reads projections; cannot confirm booking/payment, extend a hold or consent, infer/settle balances, or auto-repeat unknown writes. Links/banners/push are hints. Redis/notification revision/local SQLite are not decision authorities. |
| **Explicit local intent** (later optional) | Server outcome, not locally stored working copy | Safety gate and exact allowlist first. One scoped queue; immutable key/body/version; preserve draft separate from applied result. On unknown send inquire original server command or fail closed; on authorization/TTL loss quarantine or purge, never replay through another scope. No offline scheduling/attendance/cancellation, finance, KYC, Pro, or outreach. |
| **Support and observability**: safe request references, scrubbed operational counters | Restricted support and observability owners under approved policy | Show safe request ID/version; no cookies, code, phone/hash, full URL, payment, private screenshots, or request body in telemetry. No external crash uploads, replay or analytics before informed consent and retention/deletion policy. Do not conflate an app installation, login, and marketing consent. |

## Immediate failure boundaries

1. **Switch/revoke:** blank private screens and fence generation *before* switching. Cancel reads/subscriptions and clear old navigation and private tags. Verify later results before data/UI writes; ownership is the request's captured immutable context, never the active selection sampled at completion. Local logout without connectivity only removes access on this device; no retained token for deferred revoke. Session revoke, local remove and legal server deletion are separate user statements. Mask account labels; no hardware identity or account permission inferred from a CRM contact.
2. **Link/push/payment:** source on main schedules inquiry and redirects, rather than asserting paid (`api/internal/httpapi/money.go:236–260`); worker verifies before journal (`api/internal/money/payments.go:330–393`). Approved exact HTTPS apex App Links first; unknown/unsupported tenant link goes to web fallback. Do not broaden tenant, admin, or CORS trust. Verify deployed asset association/package fingerprint separately. Use system browser for approved PSP and accept only server status for the original transaction. Existing obligations stay recoverable when new features are disabled. App Links, push and browser callback do not reveal data until a server-authorized account fetch; neutral routing or no notification for inactive/revoked accounts.
3. **Event revisions and local command identity:** browser SSE/WS sends generation/invalidation signals and re-checks browser session (`api/internal/httpapi/notification_stream.go:15–110`); it is not a native replay cursor or delta feed. Source `postgres.Execute` deduplicates realm+actor+operation+logical key and checks body hash (`api/internal/postgres/command.go:54–105`); workspace is not an independent DB key component in that guard. Mobile requires separate API proof for workspace and retention/inquiry. A safe native operation must revalidate exact scope, entitlement and session immediately before send; queue lost-response timeout means unknown, not confirmation or new intent.
4. **Staff changed-file provenance:** `api/internal/httpapi/admin.go:139–177` gates staff principal independently of customer/provider; `api/internal/admin/reads.go:90–127,164–185` uses staff-only authorized projections, including masked contact output. `api/internal/admin/testdata/production-grants.sql:1–23` is a fixture grants template, not runtime DB least-privilege proof; `api/internal/admin/manage_test.go:166–275` and `api/internal/httpapi/security_boundaries_test.go:320–388` declare intended restricted-role and web isolation coverage, not new results. Preserve these independent auth conventions; never ship admin credentials, admin screen, support impersonation, or mobile shared staff-cookie jar.
5. **Device and server backup are different.** Android vault/DB/WAL/SHM/index/drafts/temporary files must be excluded from backup/restore/device transfer and purged consistently. Keystore invalidation, locked device, key loss and restore replay need signed-device verification; system trust/cleartext-off, consent-sensitive permissions, no broad media/SMS/contacts/background privilege. Server code has encrypted archives and isolated restore scripts, not proof of independently accessible off-host backup, tested escrow for auth + finance keys, approved retention, or measured recovery (`deploy/production/backup.sh:101–111,136–169`, `deploy/production/restore-drill.sh:31–50`, `docs/v1.0/production-runbook.md:301–307,335–347`). Never recover finance from Android cache or start connected workers on an isolated restore to test it.

## A02 signatures and release posture

Pending owner/privacy approval: independent account model (no identity-linking), which sessions are remotely managed and how, exact durable fields/lease/TTL and deletion/backup retention including finance exceptions, command allowlist including inquiry/retention, push vendor/permission purpose and consent, account deletion/support verification, supported hosts/signing package and storefront-specific payment permissions. Pending release evidence: merged manifest/config, key/backup tests, non-GMS and actual Iranian carrier reachability, signed App Links routing, privacy-safe telemetry/log paths, independent protected server restore and separate vendor-led acceptance. None is approved or tested here.

Release requires no unresolved critical/high findings and verification of every mandatory security control on the impacted release path. Missing mandatory evidence blocks that gate regardless of the quality score. Medium exceptions require named founder + independent security acceptance, rationale, bounded scope, compensating control, expiry, fix owner and reevaluation. Release-signing and public rollout require separate explicit approval. A01 source evidence unlocks design discussion, not protected pilot, live checkout, production or vendor operation.
