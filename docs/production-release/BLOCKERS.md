# Blockers

- Hosted CI fails (including isolated candidate run); dev/FE jobs had zero steps and representative logs unavailable. Need trusted healthy runner and actual exact-candidate result, not bypass/missing checks. Ops draft self-hosted runner remains unverified.
- Independent real-device iOS/Android, assistive technology (VoiceOver/TalkBack), moderated Persian tasks unavailable. Browser emulation is not substitute.
- Production-like isolated topology, artifact registry/custodian trust and old/known-good image digests unavailable. Need actual staging access and signed admission packet, paired backup + restore, capacity and 24h soak/fault proof. No deployment access requested or assumed.
- External auto-deploy configuration cannot be established from repo YAML. Do not promote main or tags until verified safe.
- Full security/finance/tenant/DB/realtime integration and rubric evidence remain in progress. No domain/whole item scores asserted >=9 without matching proof.

- **New material review findings:** real NOSUPERUSER/NOBYPASSRLS fixture demonstrated pre-existing 045 FORCE RLS denies both typed and exact historical salon appointment inserts (42501); no policy bypass or role broadening. Owner-helper and narrow deferred typed guard correction verified separately in actual scoped RLS context, but actual least-privilege app-role architecture and deployment authorization matrix remain unresolved.
- Official verified govulncheck source scan on interim candidate (DB last modified 2026-12-16T21:59:06Z) reported 4 advisory IDs/7 findings, including 1 reachable symbol in x/net/http2; corrective pinned dependency update under validation. JSON mode rc0 is not a clean scan.

- Typed Move/Progress cached replay precheck remains unresolved beyond existing HTTP boundary (no new write/foreign disclosure proved). Old-binary mutation of newly typed rows may fail closed; compatible rollback artifact/forward-only recovery decision and rehearsal mandatory.

- Final dependency source scan on updated locks clean under Go1.26.12; Dockerfiles and CI go-version-file still use 1.26.11. Exact official requested 1.26.12-alpine3.23 manifest returned 404; official upstream only lists newer Alpine variants. Do not silently substitute base OS or fabricate digest. Need approved compatible base image, verified mirror/registry and staging artifact rebuild/scan.

- Configured mirror exact 1.26.12-alpine3.23 returns 503; no credentials/redirects/layers. No Dockerfile/Go version directive change. Alternative maintained Alpine3.24/.25 needs approved compatible base, exact official/mirror digest, isolated Docker artifact build/readback and scan, not guessed pin.
