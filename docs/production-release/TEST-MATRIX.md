# Test matrix

| Scope | Command / outcome | Limit |
|---|---|---|
| Hosted CI | 50822438410(dev), 51003737929(FE), 51672130355(release integration) failed | No trusted CI; no root cause claim from unavailable logs |
| WS fixture | `go test -race -count=5 ./...` PASS | exact locked Gorilla/x/net helper, genuine loopback |
| API WS | `go test -race -count=1 ./internal/httpapi -run TestNotification` PASS | scoped API package, no load or production ingress |
| Ops work branch | `PYTHONPATH=deploy/production/controller python3 -B -m unittest discover -s deploy/production/tests -v` 40/40 | offline journal only, work branch isolated |
| Workflow hardening | `python3 -B check_workflow_hardening.py candidate-base candidate-patched` PASS | static exact trigger, job, runner, command and permissions parity; hosted runner unverified |
| PG fixture | synthetic extension, dump and restore PASS | not production topology or paired recovery |

Actual full candidate build, full Playwright matrix, device accessibility and independent all-gate testing remain unverified. Run exact combined candidate after final patches, not an earlier tree or partial source.

- Independent realtime race 7 runs + separate PONG/cancel challenge 4 runs passed.
- Real actionlint 1.7.7 candidate/work workflows exit 0; shellcheck/pyflakes unavailable. Promtool v2.53.3 13 rules, 9 groups/19 assertions pass.
- Initial backend typed scheduling 12 top-level +14 negative subtests pass on PG17; late entitlement consistency concern under review, not accepted yet. Exact contract 189 operations generated.
- Initial frontend integration 142/142 unit tests, TS 5.9.3 typecheck, 29 static routes, JavaScript 1,809,983 gzip bytes, CSS 74,353 gzip bytes; actual Chromium studio suite 19/19 pass with hermetic mocked API. New actor rotation regression still being addressed; must rerun final source.
- Initial security campaign 32 top-level tests, money 11 (14 including subtests), valid session HTTP 11 (673 including subtests), media 8 and config 9 pass. Independent reviewer found estimate mutation under restricted operation; repair pending.

- Exact source baseline full Go race suite first run: 443 top-level pass, one failed test (6 subtests) due to documented fixture port/user guard, two S3 tests skipped; Go vet all pass. Isolated required role/database and fixed port exact failed test separately rerun: all 7 pass events, no skips/fails. This is not a single all-green full candidate run; exact combined candidate testing remains required.
- Final security red/green Estimate correction: 33 author campaign cases; 25 independent focused plus 4 legacy/subscription passes with isolated SCRAM PostgreSQL; 9 config/route/media re-run and scoped vet pass.

- Independent Chromium interim auth export: 96/96 Playwright pass, no skips/flaky/unexpected, includes 29 shells × 15 widths (435 no-overflow assertions), actual localhost service-worker offline/update/handoff. Added 320px 200% manual dialog check passed; off-grid focus challenge red until next FE fix. Physical device/AT and user testing remain unverified.
- Actual full money race final scoped security source 98 top-level/205 incl subtests pass, with required fixed local fixture port; original random-port child guard failure preserved. Baseline two S3 skips separately passed (2 top-level/5 events) under exact local Moto + PG.

- Combined API interim preimage `b8f9a42acadfb41187672afd30c2cc65bbb290692673c5aa63242d1190b08065` exact 445 source/fixture files: Go 1.26.12 `go test -p1 -race -count=1 -json ./...` returned 0; 462 top-level passes, 1,759 pass events incl subtests, 0 failed/skipped tests, 20 pass packages and 3 no-test packages. Go vet exit 0. Real disposable PG17.12 SCRAM port15432, pinned Moto S3 simulation and ffmpeg; DB and S3 stopped. Candidate copy and source postcheck zero mismatches. **Not final candidate**: subsequent restricted-role RLS, historical receipt and migration guard corrections require rerun.
- Independent repaired manual UI four challenges pass (invalid time focus, zero-payment copy, 200% zoom, keyboard trap/Escape). Exact earlier browser expanded legacy session mocks omitted required CSRF; fixture-only corrections of exactly two profiles yielded 11/11 rerun pass, no security relaxation. Final FE bundle budget and full rerun still open.
- Offline held OPS journal second review fixed restrictive umask false success. 44/44 exact independent Python tests and 0200/0777 challenge pass, scoped 9.2/10, patch d38dfd115d87ec3a241bab2ec05fcfae8a18ba86383c0d9d030f5e4d82b2ad79. Not pushed or deployment-admitted.

- Real constrained-role review: exact ordinary role without SUPERUSER/BYPASSRLS and no grant UPDATE; owner-helper and deferred typed function scope pass; actual ordinary typed and historical salon insert rejected by pre-existing appointment FORCE RLS policy (42501), explicitly separate architecture gate. No production role changes.
- Govulncheck verified transient source build: 4 advisory IDs/7 findings, 1 reachable symbol, DB 2026-12-16T21:59:06Z. Dependency remediation and rescan pending.

- Final frontend exact manifest 01a735b0b4ca9fbe270ee1659084c6db51380779e4e067437a1dd4b9c7f8acf3, export `0e15687d72bf47d92727`. 153/153 unit tests independently rerun, TS, 189 generated operations, Next export, 29/29 unchanged route budgets. JS aggregate 1,816,642 gz bytes, CSS 74,353; tight setup 5 bytes headroom, do not treat as runtime performance. Independent auth scope 50/50 unit +12/12 intercepted Chromium. Manual final first concurrent 2 pass/2 startup readiness timeouts then same exact serial 4/4. Author targeted 108 initial 106 pass/2 heading readiness timeouts, exact serial rerun 2/2; preserve initial run, not single 108/108 green claim. Final broader serial QA in progress.
- Final backend independent 16/16 top-level +23/23 subtests on PG17/Go1.26.12 race, 3 packages pass; prior historical cash mutation red then exact final green. Exact contracts 189 ops/45 groups. New real constrained role app inserts remain denied by existing role architecture; no workaround.
- Dependency final private locks secure official x/net 0.64, x/crypto 0.60, x/sys 0.50, x/text 0.44, x/sync 0.25, compress 1.20.2. Exact official checksum and graph reviewed independently; focused media 8 top-level/21 incl subtests green. Same DB official source rescan 0 module/import/function findings, Go1.26.12; immutable candidate and older pinned Go runtime must still be resolved.

- Independent final exact source serial critical Chromium 92/92 pass, no skipped/unexpected/flaky, 112.595s. Same exact initially concurrently loaded harness had 3 early 5s readiness timeouts; preserved incomplete run and serial rerun. Final 92 group includes auth/read identity/session/tenant/studio/OTP/calendar/offline-read. Additional exact 55 route/reflow/appearance/mobile-overlay/viewport/localhost worker tests running.
- Exact combined API source scan final API/fixture inventory 447 files, preimage `14cbc2afe45983719b39badd35bf0db4df5362f01214c57020bd5334a2178b01`, overlay SHA `26d5eff7c671d2c1a2deb505f0f7ffb9053bc9b76cbeba653c0aed887d6c3503` clean (312 OSV records, 0 findings, zero stderr) as of official DB timestamp 2026-12-16T21:59:06Z. API Go1.26.12 tests not equivalent to currently pinned production Go1.26.11 Docker builds.

- Independent second exact source serial browser group 55/55 pass, no skipped/unexpected/flaky, 94.963s; 29 static routes ×15 width reflows, appearance/mobile overlays, viewport/keyboard/rota and all four actual localhost service-worker offline/update/low-data/handoff cases. Combined disjoint serial groups 92+55=147 distinct browser cases pass; this is two separate exact same source runs, not a single combined run. Earlier concurrent readiness failures remain recorded. 500/500 tracked web source blobs independently match final branch frontend commit `6163000d242f8d18eb0efcd176bf5e3bd02f36c3`; one generated gitignored `next-env.d.ts` only. No physical iOS/Android/AT, no full 538+ cross-engine or real backend service browser journeys.

## Final exact API and FE source evidence

| Test | Final verified scope |
|---|---|
| API race suite | 464 top-level /1,761 with subtests pass, 0 test skips/fails, 20 pass packages, 3 no-test packages |
| API vet + module integrity | `go vet -p 1 ./...` and `go mod verify` PASS; source and copy unchanged, clean PG/Moto shutdown |
| Final source scan | 0 findings, official DB 2026-12-16T21:59:06Z, Go1.26.12; actual container image remains older |
| FE unit/static | 153/153, TypeScript, 189 operations, 29 route budgets pass |
| Independent FE browser | 92/92 +55/55 serial =147 distinct cases, 4/4 manual, 435 reflow assertions, 4 true localhost service-worker exercises; preserve earlier readiness timeout incidents |
| Host CI | 51674891712 fail; no trusted hosted green |

API preimage `14cbc2afe45983719b39badd35bf0db4df5362f01214c57020bd5334a2178b01`; sanitized counts SHA256 `a0f91b54d1efadf12ae6b06afa5136b2fd3d3a279ebd96adfe7180c907408c16`, scan summary SHA `8defe76fa961ce73345673b5dbb11555fb955b6cd9895b8c34ea1c4be68d4406`. Final source commit `77bb758665e70acb6e668ce3d967339ae606fe49`; this documentation-only checkpoint is not a new binary or deployment.

### Continuation tests
- Author exact prior red: three cached Move/start/complete Progress 200 before ordinary revocation committed; real HTTP Move replay also 200. Green 18 top-level +28 subtests race, no skips/fails, HTTP pending-revoke 409 and after revoke 403; valid paid stored receipt bytes unchanged.
- Independent exact prior red/green including both revocation-first and inverse replay-first orders: 22/22 top-level +31/31 subtests =53 PASS, no skipped/failed tests, 3 packages and vet exit0. Separate durable receipt and appointment snapshots unchanged, existing legacy receipt 125000 preserved; one winner in 100 contention fixture. Green log SHA 4b2f9f1289de27525186de3c0231b709343a4b3caccc9b40bfda391135c105b6.
- Source rollback fixture: 2/2 explicitly expected observations, old exact integrated pre-080 source (not deployed artifact) read/ready succeeds, typed Move/Progress fail atomically, cancel/legacy move pass, old historical receipt erasure 125000→0 reproduced. This is negative compatibility evidence and forbids treating old source as acceptable rollback.
- Exact updated 60-file overlay 13ee394f923272078cc04419e97c58b3cf900ae5c9f312ab6a1bf5f65caab2e4, 448 API+fixture file preimage 1a429a9bb445777a3b786e72f2830903deacd373fb9308264677626a28c90ac9. Official source/symbol rescan 0 findings under Go1.26.12 on DB snapshot 2026-12-16T21:59:06Z. Old pinned compiler still unresolved. Full race/vet rerun pending.

**Exact continuation full-suite result:** 466 primary, 1,766 total test/subtest outcomes pass, no failed/skipped tests. 20 packages pass, 3 no-test packages. Go vet and module integrity pass; source and copied tree zero mismatches/added files postcheck. 448-file preimage `1a429a9bb445777a3b786e72f2830903deacd373fb9308264677626a28c90ac9`. Counts SHA `eb627ba110014b38ef87793c8f9f3b497ba7e2752b087368a0044ed4354e0622`; source vulnerability scan `d4526ff188d007ef7396b4d02559c7c5503713ea00343a3c34cfae5e8b8e1215` zero findings. DB and S3 stopped. Hosted CI run 51677917255 failure, all four jobs zero steps. This supersedes pending full-suite status above; no scope expansion to production.

### Additional exact browser regression
104/104 original new Chromium fixture cases pass, 163.044s, zero skipped/unexpected/flaky, one worker/no retries; prior 147 exact static plus new 104 =251 distinct static export passes. Separate original development replay 1/1 pass (unchanged test; scoped launcher harness); actual listed inventory 554 unique, 252 covered incl dev-only, 302 still lacking pass. Four prior manual independent cases outside inventory. Initial separate-loopback readiness abort preserved. 500 tracked web files and export unchanged; 29 route budgets PASS. Locked Firefox/WebKit official artifacts each explicit HTTP403; neither ran. CI 51677917255 /51678272831 both fail, eight jobs null steps/log URLs. See BROWSER-CONTINUATION-REVIEW.md for exact fingerprint and scope.

### Finance/CRM continuation
Exact original fixtures finance 82/82 (66.213s) and CRM/marketing 79/79 (94.303s), each one worker, 0 failures/skips/flaky/retries. 161 disjoint from prior 252 IDs; cumulative 413/554 original cases (412 static, 1 dev-only), 141 remain. 4 prior manual challenges outside inventory. Pre/post 501 source/generated, 1058 output hashes each; 29 route budgets exact. Independent score 9.4 scoped. Actual real loopback API browser mode initial 0/2: service ready, OTP 200, old fixture workspace request 403 before typed enrollment; preserve initial run, investigate safe fixture repair. No production parity or gate claim.

Separate real corrected fixture attempt 1/2 overall (real WebSocket comment/reply and clickable notifications 8.5s PASS; mobile fails final 14:00 appointment viewport, ratio0). Legitimate test-only enrollment+provider simulator added, pre/post entitlement deny proved, remainder of old substantive assertions unchanged. Actual prior 0/2 preserved; independent 8.0 HOLD. Exact static test inventory remains 413/554. Local PG/Redis/Moto only, no production parity.

### Final original Chromium fixture inventory
141/141 remaining exact static original cases pass (67+74, 126.383s/132.997s, each one worker, zero skips/retries/flaky/errors); cumulative 554/554 original IDs, of which 553 frozen static and 1 separate original development-only replay. Four prior manual independent outside inventory. Independent scope 9.4. Exact source/export identity and all 29 original budgets pass on pinned export. Actual fresh symlinked-dependency rebuild strict budget fails; controlled identical local physical dependency layout restores all 29, not bit-identical output. Cold CSS held diagnostic 2/2 pass after stylesheet release, no DOM while held; not proof real mobile intermittent red fixed. See BROWSER-FULL-INVENTORY-REVIEW.md.
Controlled direct-dependency eager CSS trial all 29 budgets+TS/contract/build pass, held pending real viewport proof/new source revalidation. Guarded private real repo runner: actual notification1/1, five negative guard rejects, edited offline original cross-role1/1, TS exit0, frozen 1058 unchanged, narrow independent9.2. Existing workflow caller opt-in/marker mismatch remains; no test-only source published, no real mobile gate acceptance.

### Final bounded actual local comparison
Physical baseline and held eager mobile 1/1 each, no retry/skip/flaky, 29.169s/31.132s overall, exact outputs 1058 hashes. Matched cold commit-navigation fixture 2/2 each (14.7s/15.3s); initial eager DOMContentLoaded wait times out when stylesheet deliberately held, retained as harness issue. No deterministic viewport root cause. CI proposal 58 static/synthetic checks plus shell syntax, no actual Docker/CI. All pre-cutover gates remain NOT_PASSED.
