# Input needed to unblock live verification

## B01 — Server3 facts and access

The cloud execution environment could not route to the supplied SSH endpoint. No authentication or server write was attempted. GitHub connectivity is not evidence of server3 connectivity.

Run from the existing trusted server3 SSH session:

```sh
nproc
free -h
df -h / /var/lib/docker
df -i / /var/lib/docker
ls -l /dev/kvm 2>&1
docker compose ls
docker ps --format '{{.Names}} | {{.Image}} | {{.Status}}'
for url in https://github.com/ https://api.github.com/ https://ghcr.io/v2/; do
  printf '%s: ' "$url"
  curl --connect-timeout 4 --max-time 8 -sS -o /dev/null -w '%{http_code}\n' "$url" || true
done
```

Expected output: CPU count, memory/disk/inodes, KVM availability, Compose projects, running image IDs and HTTP status codes. An HTTP response such as 401 for GHCR only demonstrates network reachability, not an authorized image pull. Do not include production secrets or complete environment/config dumps. The committed `host_inventory.py` is a read-only alternative once retrieved from the work branch. No services are started, stopped or reconfigured.

## B02 — Zero-cost CI compute

GitHub hosted jobs cannot start with the current billing configuration. The latest owner direction is to evaluate server3 as an isolated guest only if B01 and load measurements allow it. There is no verified Docker-capable non-production runner. If co-location is unsafe, a spare isolated Linux VM/computer the owner already controls is needed. Register it only after readiness, using GitHub's short-lived registration flow on that machine, not a token in chat. Policy and network isolation must be confirmed before starting a job.

## B03 — Recoverability and initial cutover

Confirm an existing approved backup destination and that the recovery key can be accessed by its custodian. No real data or keys should be pasted. Production backup retention, directory migration, traffic switch, live rollback and automatic deploy remain disabled until isolated rehearsal, paired recovery evidence and separate initial cutover approval are recorded. The billing/host blockers do not prevent offline primitive and source work.

## B04 — Release trust roots and evidence

Before activating admission, establish where the independently controlled release signing key lives and install only its public key into the host policy. Confirm release evidence consumption (approved repository, exact commit and tree, workflow attempt, asserted check conclusion, OCI bytes and provenance). No credentials should be sent here or introduced into the PR. This is not a request to approve any live switch.
