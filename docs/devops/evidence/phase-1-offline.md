# Offline evidence and source audit coverage

Repository: `vaghty/tattoo`, inspected revision `7792485d6b03faa7b358fd83ae707c341a421378`.
The tracked-file inventory uses GitHub's untruncated recursive Git tree and is split by revision only. No blob payloads or secrets are included in the inventory.

| Surface | Inspected source and observed consequence |
| --- | --- |
| Migration | `api/migrations/migrate.go` serializes with a session advisory lock and applies checksummed files transactionally one by one. Do not assume the release's complete SQL batch is atomic or online-compatible. |
| Workers | `api/finance_maintenance.go` pins a PostgreSQL session advisory lock. `api/internal/money/worker.go` bounds attempts and keeps operation-level serialization across vendor I/O. `api/internal/jobs/worker.go` expects idempotent handlers to tolerate expiry. Actual ownership, lease progress and external side effects are unverified on server3. |
| Ingress | `deploy/production/nginx/switch-pools.sh` uses atomic symlink replacement, config validation, reload and origin probes, but assumes fixed legacy ports/SHA and uses a separate lock. `handoff-owners.sh` expects legacy container names, not an observed current pool descriptor. |
| Images | `scripts/build-release-images.sh` has revision-pinned app/admin builds and checks labels on local images, not registry digest/provenance verification. `deploy/production/compose.yaml` consumes local image IDs. |
| Backup | `deploy/production/backup.sh`, `restore-drill.sh`, and `retain-backups.py` provide encrypted scoped backup, isolated checks and three recent verified receipt-bound sets. State/locks are checkout-relative; the isolated restore has fixed-size resources. Live size, recovery keys, paired object recovery and independent RPO/RTO still require proof. |
| CI | Previous workflows use GitHub-hosted defaults and upload storage. Their staging replacements route to `tattoo-ci` only and fail an aggregate check when a gate doesn't pass; remote runner execution has not been demonstrated. |

## Tests run in the Cloud environment

`PYTHONPATH=deploy/production/controller python3 -m unittest discover -s deploy/production/tests -v`

- 21 unit test methods passed: journal (8), manifest (3, including invalid-input subcases), storage (7), host collector (3).
- Workflow YAML was parsed with PyYAML and structurally checked for self-hosted labels, pinned action SHAs, no hosted fallback, no artifact uploads and complete aggregate dependencies.
- No Docker daemon or production session was available. No GitHub Actions job, signed artifact, actual privilege boundary, traffic switch, host reboot, SIGKILL recovery, live DB change, actual archive deletion or restore was simulated or claimed.
- A local GHCR HTTPS request reached the registry via the cloud environment and returned HTTP 405 for an anonymous HEAD; server3 registry reachability or authentication is unverified.

## Second offline pass: approval and migration gates

31 unit test methods passed in total. Added five OpenSSH Ed25519 tests with temporary fixture keys: exact signed approval, tampering, namespace/key mismatch, expiry/replay, and repository mismatch. Added five migration admission tests: valid plan, changed applied inventory, non-automatic classes, incompatible review evidence, and missing/duplicate witnesses. Neither suite invokes a live signer, GitHub workflow, database, shell from a manifest or a privileged command. Runtime still needs journaled consumption of the approved sequence and independent verification of GitHub workflow identity and OCI artifacts.

Both staged workflows also passed actionlint v1.7.7 with the explicit `tattoo-ci` label configuration; the downloaded validator matched the checksum published with its release. Its ShellCheck and Pyflakes integrations were disabled for this pass. The MVP workflow now repeats that pinned workflow validation on its isolated runner. This does not substitute for the pending runner execution or shell lint.
