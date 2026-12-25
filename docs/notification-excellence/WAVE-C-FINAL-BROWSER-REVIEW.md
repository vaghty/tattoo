# Wave C exact frontend and browser matrix — independent scoped acceptance

Decision **ACCEPT for isolated source checkpoint of the verified corrected Wave C slices only**, jointly with `FINAL-API-REVIEW.md`; scoped integration evidence quality **9.4/10**, not whole notification or release gate score. Full global **BLOCKED_NO_GO** remains. No production deployment, main/dev/tag change, activation, real provider/device delivery, external spending or role-change approval inferred. Independent reviewer reconciled exact source/artifacts and raw actual root runs, **did not independently rerun the browser suites**.

## Exact source and full API context

Final source manifest SHA-256 `e4aacb591f4705c2da1770b90ca4024482c1364d02528a5df68003769a56462b`, independent source receipt `4a40007f7251cb324e6ba3886926534161a886b94c634927026792db18cff32a`; 1,682 source paths checked, 58 changes relative original, 9 Wave B published unchanged, 49 additional source-only delta. Complete current release `2c0a8b0…` tree `40062ee3c14b75406582c66a773c0105bff6b13b`; predicted full tree on exactly 49 new-source paths and prior docs unchanged **`69663b495fde38d17fb6607f2a623625a2915f27`**. Keep prior 61 release docs; private test harness configs, `.next`, node_modules, out, generated next-env, raw logs and sensitive credentials not source additions. Exact final API 541 primary/1,961 inclusive PASS, 476 source pre/post, test/race/vet/wrapper all exit0; independent receipt `5f59255bb63b5fbac6f02b5825eaf08857997d8acd7bf1533f29660b2163f24d`. Initial full red (3 primary/8 inclusive failures) preserved; all eight pass after intentional route inventory and fixture isolation corrections plus exact 085 inbox slice. Current security scanners not clean acceptance: govulncheck fresh DB unreachable rc1, gitleaks rc1 20 identical baseline findings +1 confirmed pre-existing synthetic test literal in new local fixture. No global risk clearance.

## Exact frontend artifact

All 501 web source paths byte-identical between final corrected API snapshot and prior integrated physical FE build. Postchecked all 501 expected source and 1,058 output files **after all four static shards and the separate dev and device runs**; zero drift. `out.sha256` manifest SHA `c494cffea836d6e37ce6d0d0889f741dc93dd46037089b34b93907fc1f35a517`; independent source/unit/budget/output receipt `eb026076bddf9009eb958735fd38f63d4c96ef4a61f22c222b47701a6f142937`. Units 165/165 (all 153 prior names +12) no skip/cancel/fail; recorded TS/contract/build steps pass (197 implemented operations, 45 planned groups). All 29 original route asset budgets exact independent pinned Node24.24.0 gzip measurement, thresholds unchanged, 1,818,616 JS +74,353 CSS gzip aggregate, minimum +5 B provider setup JS. These are shipped bytes, not runtime page metrics. No false performance claim.

## Actual browser evidence by identity

Frozen prior inventory `full-release-list.json` 554 distinct IDs/file/line/title/project, SHA `852a3ecb3af217e55a9d37d7f731ca2aa8cc3f085edbb14cade3532884f36c06`. Current selected static JSON SHA `cff6cc0552feb715f69985e5a4878de1582a5d23082aba5adad06905327ca369`, exact 553 original static IDs; only separately executed original development-effect replay removed by explicit filter, no other removal/replacement.

| Actual static shard | Distinct pass, one attempt | Shell exit | Raw JSON SHA-256 |
|---|---:|---:|---|
| 1 | 147 | 0 | `79440c9888adde5250154fe9887d76420978b3d08360d3abd1613ff05eb56b09` |
| 2 | 145 | 0 | `57edf8e4c6432f4cc0379ec7fc770284f5e4cf0895748cf24860d35b77e5c3f7` |
| 3 | 124 | 0 | `29447520656b591a1521371abe25710dad8832791d131aac3c12f3dbf6e91ea3` |
| 4 | 137 | 0 | `55c2d2f6c08d660fbda53a1174890845078f6524ee908e165a47d8b9ac914451` |
| **Total** | **553** | **0 all** | |

Each one-worker/no-retry actual Playwright execution. Four raw result sets collectively exact selected 553 IDs; zero missing, extra, duplicate, skipped, flaky, unexpected, failed or runner errors. Independent `browser-verification.json` SHA `7536180006ef4b5f739f3a5453d8f6ec287a754b2faffc02697061245ad02481`. Counts **not** from list-only selection or earlier candidate.

Two separately verified actual runs:

- Original dev-only `public profile survives development effect replay`, exact original ID `2cba574eae72c893644c-9e80cd7b688c9ed46aef`, source exact, one expected actual passing case in 11.700s, exit0, no errors/flaky/skips. Raw SHA `453dea0b7a4a53093b590f008cadc2584d094083774244ee8f898e08bee51e68`. Initial anchored filter selected zero cases (exit1, no product test) preserved `b110c29019d5b931923a2fb0d32603f0ebfa9641e0d2a8d43d87ebc08defbcfc`; corrected actual run, no product-red assertion removed.
- Added `notification-device-settings.spec.ts:5` customer settings case exact ID `ffb15bf7b3905bc67dbc-578d7e9bb50ea256b3ae`, source exact, one expected actual passing case in 4.017s with same local static export, exit0, no errors/flaky/skips. Raw SHA `07b003a1d0a75b1f815e3ee7483719c183ca6b313e08134b47fcf33b6632c383`. Initial separate-shell loopback curl rc7 prelaunch retained (no test started); corrected loopback test server on same artifact. No false claims of real OS/provider delivery.

Independent auxiliary receipt SHA `6ea89ab4ddcd7140bf0d7a3ebdda71c3bf652bb8e1b8fd712959b028be961464` pins private harness hashes and test source hashes, both configs correctly untracked and excluded. **555 distinct actual passing cases** across separate runs: all **554/554 original** (553 static +1 original dev-only) plus one genuinely added settings test. Not one monolithic execution, not previously cached frozen evidence. No strengthening claim beyond exact synthetic/static/development coverage.

Global actual constrained production role, hosted CI, immutable image/signing, paired recovery/rollback, production staging, vendor-authorized device pilot, physical mobile/AT/cross-engine, full session UI/paging and operational/soak prerequisites remain open. No entire notification DAG/quality-gate completion or main/deployment recommendation. The exact independently reviewed local source/regression evidence is adequate for reversible isolated release-branch checkpoint only; root must use expected old ref, nonforce, separate evidence docs and exact readback. User controls any eventual deployment separately.
