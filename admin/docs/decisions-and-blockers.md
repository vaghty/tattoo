# Decisions and blockers

Authority: direct task and project safety → local current contract → verified Go
implementation → admin PRD → current standalone design. The entire PRD was read,
including A01–J07, W01–W10, releases, invariants and DR-01–DR-16. Parent CANON,
identity hardening, design/provider prototypes, archived proposal and revenue
document were checked; `api/openapi.json` is the actual local contract (no YAML).
The sibling backend's old absent-money/admin claims are not current local facts.

Handoff scope (2026-10-21): the user asked to finalize the current admin for now
and leave the remaining product work for later. The feature matrix preserves
partial/blocked statuses. New root launch commands are development tooling,
not production deployment or a staff-authentication bypass.

| Decision | Resolution / remaining gate                                                                                                                                                                                                                               |
| -------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| DR-01    | Current services choose 0–100% deposit; historical 30% mandate is superseded. No admin deposit editor.                                                                                                                                                    |
| DR-02    | `free-wallet-v1` has zero customer booking/guarantee fee, including zero deposits. No new fee is introduced.                                                                                                                                              |
| DR-03    | Current local cancellation restores held funding under the accepted original terms. No penalty/no-show engine is invented. Historical snapshots remain unchanged.                                                                                         |
| DR-04    | Real refund backend exists behind deployment switches. Admin execution stays blocked pending live merchant proof and approved authority.                                                                                                                  |
| DR-05    | Parent CANON was obtained and read. Local contract/free-wallet policy explicitly supersede its historical commercial rules for this standalone app. Security, integer money, immutable evidence, realm and capacity invariants remain.                    |
| DR-06    | Historical 3%/100,000-toman cap is inactive here. No fee/tax/cap editor. Legal treatment still requires counsel.                                                                                                                                          |
| DR-07    | Verification evidence, badge meaning, rejection/appeal and enforcement standards remain open. No badge approval or suspension controls.                                                                                                                   |
| DR-08    | Conservative enumerated read/case rights and fresh staff offboarding exist. Money approval thresholds, two-person roles, powerful role changes and TOTP reset/restore require founder approval. Host invite-only provisioning is a restricted foundation. |
| DR-09    | Existing payout eligibility cannot be overridden. Live payout/hold/custody/legal acceptance and admin authority remain required.                                                                                                                          |
| DR-10    | No paid placement sale or manufactured traffic. Evidence threshold, attribution and prices remain open.                                                                                                                                                   |
| DR-11    | No plan catalog or entitlement pricing is invented. Concurrent provider offer/entitlement work is preserved and is not proof of admin subscription readiness.                                                                                             |
| DR-12    | Portfolio/public media exist; broad chat/reviews/appeals controls still need corresponding domain/policy readiness. No private-message search.                                                                                                            |
| DR-13    | Fully masked contacts and exclusion of CRM/KYC/messages minimize access. Real staff data access, retention, disclosures, lawful exports/deletion and recovery procedures need approved governance before go-live.                                         |
| DR-14    | AI remains off; no external inference or sensitive data processing was added.                                                                                                                                                                             |
| DR-15    | Real stored neighborhood text is shown. No national categories/cities/branches or expansion permission is fabricated.                                                                                                                                     |
| DR-16    | Staff can explicitly choose a case priority and due date. No default SLA, automatic punitive timeout or monetary threshold is invented.                                                                                                                   |

## Engineering decisions

- Static Next export fits existing hosting; no new Node runtime or auth source.
- Use own primitives/providers, not a cloned template; parent `.git` preserved.
- No dev OTP bypass for staff. Browser fixtures are isolated in `e2e/`.
- Conservative expiring sessions and one active login protect the first release.
- Every admin outcome is audited before response release. Read audit fails closed.
- No generic business CRUD: queries are explicit; case actions are domain commands.
- Cases preserve idempotency and uncertain-write identity, with immutable events.
- Migrations 036/038 are additive. Concurrent 037 offers migration is preserved.
- Test/runtime services are never started by the agent. No live SMS/money/deploy.

## Open engineering and production gates

1. Restricted runtime DB credentials, FORCE RLS on existing source tables
   (production mount now enforces this baseline blocker), full policy review, staff network,
   dedicated HTTPS origin, actual OTP/TOTP enrollment and backup/restore evidence.
2. Full PRD search dimensions/sorting/saved views; automated Action Inbox sources,
   dedup/aging/escalation and case communication/attachment procedures.
3. Actual verification/enforcement/no-show/appeals/privacy domain workflows.
4. Financial authorization and real successful/failed vendor acceptance before
   any admin transfer/reconciliation execution. Read-only is intentionally safe.
5. Broader reports/cohorts/exports, moderation/content publication, incident and
   growth workflows remain recorded individually in the feature matrix.

The working tree contained substantial changes at entry and continued changing
during verification (notably offers). Preserve those files. A transient broad
test run saw an offers registration before its companion file arrived and two
money cancellation regression failures; these are documented in `testing.md`
and must not be hidden by claiming a globally green repository.
