# A05 preparatory execution — exact Android baseline main

Source: `55fad60e5fd166213747be0413f266515a4f653a`. No app process, hosted
CI, external provider, device, or native Android build. Reused installed
web/admin packages after checking their manifests and locks match byte-for-byte;
this was not a fresh dependency download. Backend Go tests used Go 1.26.11,
fresh loopback PostgreSQL 17.12 and local simulated S3 (Moto, not deployed MinIO).
Synthetic data only. Previous dev outcomes do not replace these observations.

| Check | Observed |
|---|---|
| Go race suite `go test -race -p 1 -count=1 -json -coverprofile=… ./...` | Exit 0: 361 top-level + 912 subtests, 21 packages, no failure or skip. Statement coverage 55.6%. [Package counts](A05-main-go-packages.csv). |
| Go vet `go vet ./...` | Exit 0. |
| Web `yarn test`, `yarn build`, `yarn typecheck` | All exit 0; 99 unit tests passed, zero skips. Static export prepared. |
| Web `yarn verify` | Exits 1 twice on the built baseline: `/login/` gzip JavaScript **163,568 bytes** vs **161,350 + 2,048** (170 bytes over). The preceding contract check passed (180 implemented operations, 45 planned groups). Do not increase the budget to hide the failure. |
| Web Firefox export fixtures: `payment-polling`, `premium`, `tenant-sites` | 36 pass, 1 fail; backup/PSP/network all synthetic. In `payment-polling.spec.ts:79–99` the stopped-payment polling check saw 5 reads when it expected 4. An isolated 3-repeat run passed twice and failed once with the same assertion. Intermittent on this setup; cause and staging incidence unknown. Do not waive. |
| Admin `yarn test`, `yarn lint`, `yarn build`, `yarn typecheck` | All exit 0; 15 unit tests passed, zero skips. This does not certify full admin browser E2E. |
| Ledger check and unit suite | Exact plan check and six tests passed. Includes all Q02 scenarios, dependency enforcement, self-review rejection, and no fabricated G0 pass. |

The browser and web-budget failures were observed on untouched baseline code,
before any Android implementation. Integrated real server/browser tests,
native Android build, on-device storage, field benchmarking, actual Iran
carrier behavior and release approvals were **not run**. A05 is not accepted
by this preparatory evidence.
