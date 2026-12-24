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
