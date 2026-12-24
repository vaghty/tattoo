# Branch integration

- FE `21b6b72da65fb4fb9eb9661dfe03c0bee7fde017` is a 3-commit fast-forward of dev; BE `7aa5fb9ebfe9bef6d8c59b80208d7491ffce1cd9` has 30 deltas from merge base `7faab470b95afcd1a8b2f18ec90660dc3c9735bf`. All 30 preimages matched the FE tree; zero overlaps. Candidate has 41 file changes versus dev, 1,634 blobs, 179 subtrees.
- Git tree SHA `9016f50823f48af8a96d95f3da88f184b50852d2` independently computed locally and confirmed by GitHub create-tree; merge commit `1e02f0fefd8a6332fd81f0e02ff5fb13d22b0a2b` with parents FE then BE. Remote readback verified ref `release/vaghty-production-20261225`, exact tree and both parents. Hosted push run 51672130355 failed; no claim of CI green.
- Typed scheduling, two-business-types, release-1219, semver, and frontend document source histories are preserved in ancestors. Unmerged docs-only branches are reference evidence, not blind merges. Ops PR #4 is still governance-held; do not merge its self-hosted workflow or trust-admission policy without runner/approval. Work-branch patch remains isolated.
- Main/dev not advanced. Repository YAML contains test-only jobs; external host automation/webhooks have not been verified. No promotion or tag until all mandatory gates and external deployment risk are cleared.

## Independently reviewed slices published

- `c520f68c6e252a4d13085c103f3a030c1c7b5909` tree `bc6af992249881f9f8f4b99d60ad408930aee60e`: three WebSocket files, scoped independent score 9.3/10; direct remote exact ref/parent/path readback, hosted CI 51672503678 failed.
- `965579a51465fdde4e4f038214edfee722ccaf2f` tree `cf07d12a2c5ec3d9d88d6117ef0013c477253df9`: two workflow security hardening changes; exact GitHub commit readback, scoped independent score 9.3/10, hosted CI 51672539836 failed. Real actionlint 1.7.7 passes candidate-base, candidate-patched and held work workflows; shellcheck/pyflakes disabled because unavailable. No event/runner/job/command changes.
- Held OPS journal patch (40/40 including genuine two-process contention) not pushed to held branch; that would activate unverified configured runner. Store private patch for later review.
