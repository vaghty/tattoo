# D01 — completed appointment settlement follow-up

Baseline: `5c042ce82146dd39de2488874cea6f622a794e88`. Two ordinary valid
commands failed locally with PostgreSQL SQLSTATE `42702`: their
`UPDATE appointments a ... FROM businesses b` statements incremented an
unqualified `version` column, although both relations have a version.
Each test was run before and after the respective one-line qualification
of the target appointment version. Existing amount rules, ownership, leases,
idempotency, ledger policies, and payment flags were left unchanged.

| D01 row | Change and independently scoped evidence |
|---|---|
| 36/37 — provider request and remaining wallet payment | [Wallet fix](https://github.com/vaghty/barbers/commit/30db2933c38a10504a92bdcb9438e530ef1da20b). A synthetic appointment was created through normal booking, deposit and provider progression; only timestamps were shifted to simulate elapsed time. The owner requested the remaining 675,000 Rial. Amount, original sources, exact provider credit, persisted notices and unchanged appointment identity, time, terms and completed status were verified. Same-key replay recorded nothing twice; a fresh settlement command after full payment was rejected. No new PSP intent or adapter request was made for settlement. Worker race: 7 tests and 8 subtests, no skips. A separate fresh PostgreSQL run independently passed the exact final new test. |
| 39 — provider cash record | [Cash fix](https://github.com/vaghty/barbers/commit/8959f4b7bfcb1077555d981843aecf4b46182c0e). A seeded completed appointment received an ordinary 175,000-Rial cash record on top of a prior 125,000 Rial. The receipt showed 300,000 Rial, cleared the request and advanced the version only once across replay. A well-formed amount above the remaining 700,000 Rial was refused. Wallet balances, ledger, source funds and payment intents were not created or changed. Exact focused test: five race-enabled passes on isolated PostgreSQL. |

The initial broad integrated run lost the workspace connection before a
completion record was written and is not reported as passing. Both new
regressions passed together three times each on the exact integrated
candidate (six race-enabled results, no skips); `go vet ./...` also passed. These domain + database proofs do not
close the HTTP journey, real PSP, all actors/states, or cancel/accept/expiry
concurrency matrix. No data migration, GitHub Actions, merge or deployment.

## Integrated candidate verification

The checkout tree for [8959f4b](https://github.com/vaghty/barbers/commit/8959f4b7bfcb1077555d981843aecf4b46182c0e)
matched `b6cfdd01a89222b3724be3beee3f01b221ff5164`. A fresh restart of the
full Go race run, with Go 1.26.11, PostgreSQL 17.12 and local simulated
S3 (Moto, not deployed MinIO), completed successfully: **383 top-level
tests, 952 subtests and 21 packages, zero failures or skips**.
[Package results](go-race-8959f4b.csv); statement coverage **55.9%**, below
the 80% target. This does not certify external storage, real payment
providers, browsers or a deployed build.
