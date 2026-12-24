# Zero-cost production delivery execution ledger

Canonical audit input: `7792485d6b03faa7b358fd83ae707c341a421378`. Work is staged for review; do not merge to activate production until the listed gates pass. Permanent branches were already reconciled; both `dev` and `main` pointed at this SHA, only those refs existed before this work branch, and GitHub showed no branch protection on either. The existing `production` environment has a main-only deployment rule; it does not protect Git refs or authorize a release.

- P00 inventory: all 1,506 blobs at this revision inventoried; 73 SQL migration files. Inventory is classification, not a claim that every file has had semantic review. Live infrastructure and full source review remain open.
- P02 staged: CI jobs target only repository label `tattoo-ci` on a Linux x64 isolated runner. Existing tests remain, fork PR test execution is excluded, and an aggregate job fails for unexpected skipped/failed gates. Hosted fallback, artifact uploads and Go cache uploads are removed in this work branch to avoid billing; diagnostics still appear in job output or local retained evidence when explicitly configured. Browser OS prerequisites must be preinstalled on the runner. Baseline SBOM workflow remains manual and is not release attestation. Test suite execution remains blocked; enabling a runner without isolation is not a workaround.
- P03/P07/P11: offline validation primitives and tests are committed with this ledger. The manifest validates structure and binding to trusted approval input, not registry content or signer identity. The journal validates transitions, atomic state replacement and process locking for individual operations. It does not yet orchestrate Nginx, workers, installs or a full deployment-duration lock. The cleanup planner only reports eligible expired transfer archives and cannot delete anything. Host collector only prints allowlisted operational facts.
- Hosted Actions reported billing/spending limits before any job steps on [the prior integration run](https://github.com/vaghty/tattoo/actions/runs/49456862574). No billing was changed. The VM/runner, protected delivery transport, production migration, Nginx switch, rollback, restore, cleanup executor and approval stay open.

Run the offline production-primitives suite:

```sh
PYTHONPATH=deploy/production/controller python3 -m unittest discover -s deploy/production/tests -v
```

See [tasks](TASKS.json), [decisions](DECISIONS.md), [risks](RISK_REGISTER.md), [blockers](BLOCKERS.md), and [local evidence](evidence/phase-1-offline.md). A task's commit can be resolved from its evidence path using `git log -1 --format=%H -- <path>`; this avoids self-referential commit hashes. Record subsequent proof in a new commit with concrete run SHA and evidence, not by altering baseline facts.

Second pass (offline): a zero-cost Ed25519 approval verifier now binds release authorization to the exact production repository, namespace, revision, workflow attempt, expiry, manifest hash and a monotonic sequence. The migration gate independently refuses modified applied checksums or pending entries without exact two-release compatibility evidence and an additive review. Neither primitive is connected to a production executor. Combined local result: 31 unit test methods passed.
