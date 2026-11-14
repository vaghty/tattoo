# Validation record and evidence boundaries

Audit baseline: 9 November 2026, checkout `0cb6eabd785aeaa401efaa86a69b969da0cc613c` plus the three pre-existing user changes recorded in audit.md. The founder subsequently authorized implementation. Baseline results below describe the snapshot before those fixes, not an automatic pass for the changed checkout. Follow-up results will be recorded in the implementation reports.

## Baseline checks executed

| Check | Result | Evidence / limitation |
|---|---|---|
| Go integration + race | 257 top-level tests / 802 test-and-subtest pass events; 16 packages passed; telemetry package had no tests | `evidence/go-tests.jsonl`, `go-summary.json`; `go test -p 1 -race -count=1 -json ./...`, isolated PostgreSQL |
| Go vet | Passed | `evidence/go-tests.stderr`; no diagnostics |
| Web units | 51 passed | Fresh source, matching locked dependencies from cached toolchain |
| Web build/typecheck/verify | Passed | Static export, 124 operations and 27 route budgets; not vendor acceptance |
| Admin units/lint/build/typecheck/verify | 5 units passed; other checks passed | Verify rerun with required parent Git/docs context; 19 routes |
| Python development / analytics contract | 19 / 10 passed | `evidence/python-final.log`; isolated Python/jsonschema/Tehran timezone prerequisites installed |
| Admin environment | 4 passed / 1 skipped | Skipped test needs explicitly enabled disposable Docker role fixture |
| Public HTTPS smoke | 10 passed | `python3 scripts/smoke.py https://vaghty.com`; read-only production requests |
| Isolated app HTTP smoke | 10 passed | Current baseline Go + freshly exported web, synthetic test OTP, vendors disabled |
| Web bounded export browsers | 25 passed, 0 assertion failures, 14 not run | 420-second cap; 13 calendar, 3 funding recovery, 8 customer booking, 1 provider home. Full selected 39 did not finish |
| Browser defect reproductions | Four defects reproduced | Expired wallet hold lacks recovery; active offer draft edits live terms; expired offer details dead action; failed logout hides retry. Passing reproduction assertions mean the defect exists |
| Admin export browsers | 12 / 12 passed | Fixture API, including MFA, permissions, offers, small-screen layout and keyboard dialogs |
| Actual-backend browser selection | 11 passed / 4 failed / 6 not run | Bounded 21-case run stopped after four failures. Failures involve ambiguous locators and stale readiness/autosave expectations; corrected focused reruns are tracked separately |
| Literal secret scan of exports | 0 matches for 7 selected actual secret values across 403 files | Compared locally without emitting values. Does not prove absence of encoded/other secret leakage |
| Fresh production dump → isolated restore | Passed | 534,450 bytes, dump 1.09s, restore 2.82s, 41 migrations, zero journal sum/mismatch. Dump was not persisted; restored database dropped. Not PITR/off-host/key recovery |

The default web runner inventories **235 tests in 28 files**. The existing/export runner inventories **208 tests in 23 files**; the earlier 214 selection includes six offer cases. None is reported as a complete passing suite. The first network-isolated browser attempt was invalidated by `navigator.onLine=false`; appearance tests also have stale selectors/expectations. Those attempts remain in the logs, rather than being silently deleted or counted as product defects.

The actual API passes include six authentication/session cases, three landing cases, the static-offline-only service worker, and ambiguous booking replay with no duplicate persisted appointment. The initial custom UI-booking → provider cancellation case failed at an ambiguous time-slot locator and required a corrected rerun. The legacy provider-media test embeds an unsafe/outdated direct Compose/SQL helper and was explicitly excluded; this remains uncovered until its harness is repaired.

## Focused negative regressions at baseline

- Mixed tenant checkout **failed the expected rejection**: host A + username A + a valid business B quote returned 200 and persisted a B booking. The test does not establish another customer's data access or account takeover. Source/probe: `evidence/audit_load_test.go`, `audit-probes.jsonl`.
- Refund classification **failed**: synthetic vendor HTTP422 with certified `not_enough_resource` returned unavailable from Refund, while payout preserved a definite decline. No real refund was submitted. Source: `evidence/audit_refund_classification_test.go`, `refund-classification-result.txt`.

These findings demonstrate gaps in the existing green suite. Fixes require the original negative assertions to pass; tests must not be weakened to turn red into green.

## Bounded load and overload recovery

In-process actual HTTP handlers plus disposable PostgreSQL, race instrumentation, one CPU/two GiB test container, pool16 and request budget64; 200 authenticated profile reads per point. Excludes network/TLS/proxy, Redis, vendor calls, workers and production-scale data.

| Concurrency | HTTP200 / HTTP503 | p50 / p95 / p99 (ms, all attempts) | Successful requests/s | Recovery |
|---|---|---|---|---|
| 1 | 200 / 0 | 3.68 / 8.50 / 10.48 | 220.7 | 10/10 HTTP200 |
| 8 | 200 / 0 | 16.46 / 38.55 / 466.84 | 235.0 | 10/10 HTTP200 |
| 32 | 200 / 0 | 79.29 / 452.55 / 746.75 | 195.4 | 10/10 HTTP200 |
| 80 | 64 / 136 | 0.055 / 139.46 / 145.95 | 398.9 | 10/10 HTTP200 |

The last point is controlled rejection, not successful service of all attempted load. Its attempted throughput 1,246.7/s must not be advertised as successful capacity. Successful-request p95 was145.57ms. These brief synthetic bursts do not establish the 100-business/1,000-active-user capacity envelope, sustained stress performance or a 24-hour soak result.

## Blocked, unexecuted and external gates

- Go advisory scanner v1.9.0 ran but the vulnerability database returned HTTP403. No clean scan claim.
- Current web/admin recursive dependency audits timed out with exit124 and no registry JSON after approximately143 seconds each at2GiB. Earlier768MiB attempts exited137; this alone does not prove OOM. No current clean advisory result.
- Current runtime/toolchain image vulnerability scans were not completed locally. Historical scan logs are not current proof.
- GitHub connector results did not establish successful CI for this exact checkout. Locally editing a workflow does not prove GitHub ran it.
- No live SMS/FCM delivery, consenting handset test, customer card capture/source refund, wildcard DNS/TLS journey, off-host restore, full encryption-key recovery, measured production RPO/RTO, full accessibility/device certification, sustained mixed-traffic stress or24-hour soak.
- Host firewall details could not be inspected without sudo. Do not infer protection from a loopback container port or a public SSH listener alone.

## Isolation and reproducibility

Temporary audit project: `vaghty-audit-20261109`, loopback PostgreSQL15432 and Redis16379. Browser backend: `vaghty-audit-e2e-app`, loopback18080, synthetic `audit_e2e` schema and Redis13, test OTP123456, financial/vendor features disabled. Source/exports copied for baseline browser provenance before implementation edits. No production data was fed to running test apps or workers.

Commands use the cached Go/Node toolchains in resource-limited disposable containers because this host has no native Go/Node/Yarn tooling. Tests that write files or use Docker were run through explicit sandbox escalation. Production containers were not restarted by these tests. Final cleanup and post-change gates belong in the implementation record.
