# Initial risk register

| ID | Evidence / risk | Required mitigation |
| --- | --- | --- |
| R01 | GitHub-hosted CI did not start because of billing or limits. | Verify an isolated `tattoo-ci` runner and exact CI pass. Do not activate billing. |
| R02 | Last supplied server3 inventory had live Compose references into the old checkout, including multiple release directories. | Collect mount/config/restart map under one stable lock; preserve resource identities and use a reversible path transition. |
| R03 | Explicit database session lock, immutable checksums and per-file transactions in `api/migrations/migrate.go`; no release-wide atomicity or proved online contract. | Bound SQL lock and statement time; classify and prove previous/candidate behavior before running any migration. |
| R04 | Legacy switch and handoff scripts use fixed targets and a separate Nginx lock; rollback trusts traps or legacy layout. | Adapt to observed pools with durable compensation and a common lock. Never run one-off handoff blindly. |
| R05 | Finance advisory fence and durable leases exist; cancellation does not prove a vendor request was not sent. | Verify release-scoped acquisition/drain and reconcile ambiguous side effects before retry. |
| R06 | Existing encrypted DB/media backup, isolated restore and retention guards do not prove off-host survivability or capacity. | Verify key custody and paired restore receipts in isolated recovery; measure RPO/RTO independently before cleanup. |
| R07 | Previous snapshot showed 6.4 GiB available memory and 44 GiB free disk on server3, no swap. | Measure representative peak load, disk/inodes and concurrent build/blue-green headroom; refuse co-location if unsupported. |
| R08 | No runtime-to-digest or approval binding exists on server3. | Verify package access from server3, exact bytes and publisher provenance, OCI-to-local IDs, and independent approval or authenticated direct transport. |
| R09 | Private Free repository may not support enforceable branch rules; current refs are not protected. | Verify actual capabilities without upgrades. Independently enforce release admission and trusted CI evidence locally regardless. |
| R10 | A single host can lose both colors and local backups; external HTTPS and monitoring have not been tested end-to-end. | Fail acceptance on unavailable monitoring and require independent recovery coverage. |
