# Vaghty Android A01 — source and local verification baseline

Pinned [main](https://github.com/vaghty/barbers/commit/55fad60e5fd166213747be0413f266515a4f653a):
`55fad60e5fd166213747be0413f266515a4f653a`, Git tree
`8f4fec55259b2fc574755b01fe7e8da3cbef42e9`. The downloaded plan is
974 lines, SHA-256 `b950b23a0bbb0aa21fbda10a23b28521e64412a950b7afce20e2aaf10e1ea709`.
All 1,206 tracked blobs and their modes were verified, then the signed commit
and checkout tree were matched exactly. The prior source audit pinned
`dev` at `b7e59107a5308ea25e8ea3ec4e5bdfac1f4fa3e1`: 1,165 matching blobs
can reuse their previous scope and evidence level; 41 different blobs are
main-specific. See the [per-path record](evidence/A01-path-ledger.csv.gz).
Structural and partial reviews remain qualified. No application folder,
Android manifest/Gradle wrapper or Expo configuration exists in this main
checkout. The existing `web/`, `admin/` and Go API remain the product baseline.

## Repository authority and working agreements

- No tracked `AGENTS.md` exists in main; `.agent/CONTEXT.md` and
  `.agent/MEMORY.md` record explicit local constraints. Use non-server checks,
  permitted loopback fixtures, and static export; no agents starting app processes.
- `docs/contracts.md`, `docs/v1.0/contract.md`, and `docs/free-wallet-sms.md`
  are product authority. Preserve independent realms, the fee-free policy,
  source-lot accounting, and current ordinary booking/slot granularity. Do not
  import historical deposit/no-show rules or invent native features from mocks.
- Main and dev differ. The exact head is not the previous hardening branch:
  custom-subdomain and marketing details on dev, plus isolated settlement/cash
  fixes, are not automatically main behavior. A later branch decision must
  explicitly reconcile audited correctness fixes through reviewed changes,
  not pretend the baseline already includes them.
- No hosted Actions were started or changed, no deployment, sign-in or live SMS,
  PSP, FCM, device testing, registration, or production operations. Phase A
  worktrees only reviewed source and ran local checks.
- The exact audit used independent API, design/parity, release/test, and
  defensive security reviewers. The 59-task DAG follows §17 where illustrative
  task cards or figures disagree; 133 edges, 20 layers, 30 scenarios and seven
  release gates. [Reference plan](VAGHTY_ANDROID_AGENT_IMPLEMENTATION_PLAN.md).
  The independent check caught and corrected expansion of Q02's T01–T30 range.

## Baseline gates and ownership

| Owner | Decision or missing evidence | Until cleared |
|---|---|---|
| Founder + RELEASE | Confirm control/availability of proposed package ID and known Android app variants, physical test phones and Iranian carrier coverage. | Do not register a package, sign, publish, or claim installed-device support. |
| ARCH + RELEASE | Approved SDK/Gradle + physical/emulator environment and clean native compatibility spike. OpenJDK 21 Java runtime exists, but javac, adb, sdkmanager, Gradle wrapper and Android SDK were not found. | No native build or compatibility stamp, no fixed minimum Android OS or target API decision. |
| Founder + SECURITY | Decide private at-rest scope, lease, retention, web-vs-native device revocation, per-account keys, and non-GMS push expectations. | Private durable data off, sensitive data in session memory only during ordinary approved development; design no token or ledger shortcuts. |
| Network/release owner | Actual Iran Wi-Fi/mobile DNS/TLS/IPv4/IPv6, direct API access, optional push and secure payment return using approved synthetic endpoints. | No VPN requirement or claim of current Iran readiness; no DNS/TLS/vendor changes. |
| QA, SECURITY and ORCH | Complete independent A01–A05 acceptance and preserve the web/admin checks; no fake tier scores from source-only evidence. | G0 remains unpassed; safe design/audit preflight only. No application implementation started from an unaccepted task. |

Draft native decisions are tracked separately and are nonbinding. Proposed
native OTP/session and cursor endpoints are not checked-in API contracts.

## Lane artifacts and observed baseline

- [Independent orchestration and plan reconciliation](evidence/A01-orchestration-review.md)
  and [additional main-delta review](evidence/A01-main-delta-supplement.md).
- [API, identity, SSE and command evidence](evidence/api-auth-sse-idempotency.md)
  and [machine-readable operation map](evidence/api-auth-sse-idempotency.jsonl.gz).
  Main declares 180 public/app operations plus 43 staff operations in the
  separate staff contract. There is no native session/device/bearer API or
  native snapshot/delta/command inquiry API. Browser SSE is a refresh signal;
  do not treat it as a durable mobile replay feed.
- [Feature and design parity](evidence/parity-design.md) and [machine-readable matrix](evidence/parity-design.jsonl.gz): baselines for
  actual web screens and existing API counterparts, not Android screens.
- [Threat model and approval boundaries](evidence/security-threat-model.md)
  and [machine-readable controls](evidence/security-threat-model.jsonl.gz).
- [Toolchain and release inventory](evidence/toolchain-release-test.md).
  The current workflow labelled mobile uses browser tests; it is not an
  Android-native runner.
- [Exact-main local baseline tests](evidence/A05-local-baseline.md):
  Go race, Go vet, web/admin unit/style/build checks have scoped passes.
  Web verify fails the existing login bundle budget, and one Firefox export
  payment backoff test fails intermittently with a fifth read. Neither gate
  was weakened or reported green.

[Owner package/domain/APK decision record](decisions/A01-owner-package-domain.md): proposed identity not yet registered; candidate hostname and field/device dependencies remain unverified.
