# Active implementation checkpoint

HEAD remains `0cb6eabd785aeaa401efaa86a69b969da0cc613c` on main with preserved prior work. Read tasks.md, decisions.md, contracts.md and verification.md first. User authorized the full relaunch and Sol Ultra subagents; this checkpoint is partial implementation, not release completion.

Implemented slices: Basic public catalogue + disabled purchase UI; private provider subscription status/history; subscription domain/calendar/campaign/refund arithmetic and immutable/RLS persistence migration044; explicit scoped agent role migration043; unknown-purpose payment guard; shared web palette; provider receipt realm repair. Existing initial changes are listed separately in evidence/initial-status.txt.

Tools: native Go/Node absent. Cached Go image vaghty-payment-checks:20261107; Node/browser image vaghty-audit-browser:20261109. Synthetic PostgreSQL is loopback25432, container vaghty-relaunch-test-postgres-20261114. Do not use production DB or start app processes. Retained export fixture is /tmp/barbers-relaunch-v2/experience/web; use UID1000 and installed node binaries, not uncached Corepack. Test results/artifacts under the same parent directory.

Next exact backend check: from api, isolated TEST_DATABASE_URL on25432, `go test -p 1 -race -count=1 ./internal/subscription ./internal/httpapi ./migrations` then `go vet ./...`. Read latest verification before repeating passed checks. Subscription UI grant temporal labels have a pending focused browser rerun.

Next implementation dependency: V2-06 + V2-09 atomic subscription capture/first-sale/referral ledger and dedicated refunds, then V2-07 full publication gating. New commercial money purpose must remain unsupported until its dispatcher/recovery path and old-worker fencing are complete. Live policy gates stay off; implement independent work without inventing approval. No deployment performed.
