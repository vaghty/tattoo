# V1-05 worker safety contract

This is the implementation contract for V1-05, based on source inspected on
2026-10-17 at baseline `ef1de56a61db6e9f7ae8ac80c53554389b691e98` plus the
current reviewed local patches. It specifies proposed changes. It does **not**
claim that the controls, shutdown behavior, topology or load proof below exist.
Progress remains in [state.json](state.json); the parent keeps every acceptance
condition in [tasks.md](tasks.md) and [verification.md](verification.md).

## Current connection ownership

| Path | Connection retained across external I/O | Additional connection needed while retained | Current bound |
| --- | --- | --- | --- |
| Money `Process` | One for `money-worker:<kind>:<id>` session advisory lock | One for inner SQL/transaction **or** credential access | One `Run` loop per app; exported direct `Process` calls have no shared guard |
| Campaign `Process` | One for `sms-worker:<id>` session advisory lock | One for inner SQL/transaction | One `Run` loop per app; direct `Process` calls have no shared guard |
| `TokenSource` | One for `gateway-credentials:<business>` session advisory lock, including refresh HTTP | Zero: credential reads/writes use that same acquired connection | Can be called independently of worker loops |
| Durable jobs | No lease-claim connection retained during handler execution | Handler/ack each acquire ordinary DB capacity | One current loop; 20 s handler, 5 s ack, 45 s lease |
| HTTP, operator report/reset, migrations | Ordinary query/transaction connections | No worker-style nested pool acquisition identified | HTTP has admission limits; operator/migration processes have separate pools |

Source: `api/internal/money/{worker,credentials,gateway,outgoing,payments}.go`,
`api/internal/campaign/store.go`, `api/internal/jobs/worker.go`,
`api/internal/postgres/{jobs,command}.go`, `api/money_operator.go` and
`api/main.go`.

One money operation needs at most **two simultaneous connections**, not three.
Its inner SQL releases the temporary connection before calling the gateway.
Business API calls can then enter `TokenSource`, which owns another connection
and performs credential SQL on that connection. Refresh clears the adapter's
`TokenSource` callback, so renewal does not recursively acquire a third one.
Collection request/verification use the IPG endpoint and do not call that
business-token callback. Session locks still cover the complete operation.

Pool size one can self-deadlock one money/campaign operation. With size two,
both current loops can retain their operation-lock connection and wait for a
third connection. Merely increasing the default or limiting the `Run` loops
does not protect direct `Process`/operator reconciliation calls.

## V1-05-b: bounded work and drain

Retain the current binary and shared application pool. Introduce one shared
worker admission guard owned with the runtime's money store and used by both
money and campaign `Process`, **before** either acquires its session-lock
connection. Every direct call, including `Reconcile`, follows that entrypoint.
Guard cancellation and release cover every return path. The current audited
construction creates one `*money.Store` in `authConfig` and gives that same
pointer to campaign and all reconciliation calls. A guard initializes once on
that owner, validates capacity before any acquisition, and rejects replacing
its DB pointer after initialization. Independent money-store literals sharing
one pool are unsupported internal construction; this is an audited lifetime
invariant, not a universal runtime prohibition or an untrusted API boundary.
Do not add a global pool registry. Keep the guard/`sync.Once` owner behind a
pointer and do not copy it or introduce value receivers.

For a pool of `N` connections:

```text
N >= 2 for any command/process capable of running Process
retained operation-lock owners <= min(2, N - 1)
pool size 2: one money/campaign operation at a time
pool size 3 or more: at most two combined operations
```

Serve mode and money CLI paths must reject an impossible pool before work
starts. `Process` must also fail clearly for pool size one, including direct
library callers that bypass startup. Migration-only execution may use one
connection. Validation must not confuse the current `runtime=false` branch,
which currently covers both migrations and money CLI, with migration-only
execution. Keep the existing maximum of 128 and default of 16.

This reserves capacity outside retained operation locks, not a dedicated HTTP
throughput allowance. Independent `TokenSource` calls, HTTP transactions and jobs
can temporarily consume the spare connection. They may cause bounded waiting;
they must not retain a connection while waiting for another connection from
the same pool. Credential renewal uses its already-held connection throughout.
Every pool acquisition, query and external attempt needs an enclosing deadline,
including operator/direct calls made with `context.Background()`. Retain the
existing 25 s money and 15 s campaign attempt ceilings; make credential callback
and job claim/ack waits bounded even when called independently. A saturated
request is allowed to fail with the existing retryable busy/unavailable result;
it cannot create a second remote submission to compensate for waiting.

Preserve PostgreSQL **session** advisory locks from operation acquisition
through remote I/O and durable result handling. Release the lock on the same
physical connection before returning it to the pool. If unlock fails, close
that physical connection. Token renewal and credentials reset continue to use
the same credential-lock namespace. A transaction-only advisory lock released
before remote I/O is not an equivalent substitute. These paths require direct
or session-affine PostgreSQL; transaction-mode poolers are prohibited.
Deployment certification belongs to V1-05-d/V1-07, not an inference from a URL.

Fair selection must replace the money worker's unordered `UNION ALL ... LIMIT
20`. Use bounded oldest-first picks within payment, outgoing and KYC, with a
fixed round-robin batch of at most one eligible item per kind before repeating.
Each nonempty kind receives an attempted slot before another full batch of one
kind. Preserve stable operation identities and existing eligibility delays.
Paused `created` outgoing rows must not crowd out submitted inquiries once the
freeze exists. Preserve the campaign selector's exclusion of paused queued
recipients. Jobs keep an independent bounded loop so booking expiry is not
behind a financial/vendor batch. This is an attempt-fairness contract; actual
queue-lag targets still require measured database/vendor availability.

Shutdown must have an owner and completion barrier for money, campaign and
jobs, including an HTTP listen failure. Proposed timing contract:

1. Mark the runtime draining, stop new claims, and stop accepting HTTP. Cancel
   long-lived streams explicitly; process liveness remains independent.
2. Run HTTP shutdown (10 s maximum) concurrently with draining the attempts
   already admitted. No next item from a previously fetched batch may start.
   Each existing attempt keeps its original finite deadline, at most 25 s.
3. Wait on a worker completion barrier for at most 30 s. After all workers and
   HTTP handlers release ownership, close Redis and the DB pool.
4. At the drain deadline, cancel remaining attempts and force-close HTTP; allow
   at most 1 s for lock cleanup. Exit nonzero if work still refuses to finish.
   Do not enter an unbounded deferred `pgxpool.Close` after this failure: process
   exit must release remaining OS/session resources. Preserve unknown operation
   states for restart rather than clearing reservations or fabricating failure.

This proposes a maximum 31 s application stop path. Add/document a container
stop grace of at least 40 s when implementing it; current deployment timing is
not evidence that the host honors this contract. Tests must inject stuck and
context-aware callbacks to prove both normal and deadline paths. They must not
start the normal backend/frontend application services.

Owned files for V1-05-b: `api/performance_config.go` and tests; runtime/worker
manager in `api/main.go` or a small new lifecycle file and tests;
`api/internal/money/{store,worker,credentials}.go`; campaign/jobs worker
entrypoints; `api/money_operator.go` startup validation as needed; Compose/env
stop timing documentation. Keep new shared infrastructure limited to this
guard/lifecycle contract. No schema or finance state transition is required by
this subcard.

Required focused verification before completion:
- Reproduce the existing small-pool failure before changing behavior. Prove
  pool one fails immediately in serve, money CLI and direct `Process` paths;
  migration-only pool one remains usable.
- Real PG pool two: concurrent distinct money and campaign operations complete
  or return their bounded retryable error, with no retained-lock starvation.
  Exercise direct `Process` and `Reconcile`, not only the polling loop.
- Hold a fake refresh request while independently exercising `TokenSource`,
  money, campaign, HTTP-sized transactions and jobs. Assert bounded connection
  counts and recovery after release; a busy spare may cause waiting.
- Two independent instances use independent pool budgets while sharing DB
  operation/credential locks. Verify one refresh and no duplicate external work.
- Overfill payment work and prove outgoing/KYC each receive attempted slots;
  cover paused outgoing and campaign queues, error/backoff and cancellation.
- Stop while idle, waiting for guard/pool, in gateway I/O and acknowledging a
  job. Verify no new claim, completion barrier, same-session lock release,
  unacknowledged job recovery, bounded exit and no pool close before ownership
  ends. Test both signal and listener-error cleanup paths under `-race`.

## V1-05-c: durable submission freeze

Add an audited, persistent, deployment-wide freeze for **new payout/refund
submission authorizations**, separate from admission switches. Store the state
in a singleton DB row with a version; use an additive migration whose number
the integrator assigns immediately before implementation. Migration 017 is
already allocated. Never modify an applied migration or put authoritative
freeze state in env, Redis or a local process flag.

The freeze setter and a worker's `created` → `submitting` authorization
transaction lock the same control row with `SELECT ... FOR UPDATE`. The worker
reads `frozen` while holding that row lock and conditionally changes an outgoing
operation still in `created` in the same transaction. Commit before network I/O.
Check affected rows/state, not only a prior read. If the control row cannot be
read, fail closed for new authorizations. Submitted inquiry does not require
this control row and must remain available.

The **atomic cutoff is the commit of the durable submission authorization**:

| Transaction order | Required outcome |
| --- | --- |
| Freeze commits before authorization | No new submission; operation remains `created`, funds remain reserved |
| Authorization commits before freeze | Operation is already in flight; its one remote attempt may occur or finish after freeze |
| Process dies after authorization, before/during/after the remote call | Operation remains potentially submitted; restart only inquires using its original identity |
| Operation already `submitting`/`pending` when frozen | Inquiry, terminal settlement, source returns and required credential access continue |

This deliberately does not promise that no remote request can start after the
freeze command returns. Such a promise requires an additional shared/exclusive
session-lock drain protocol. The proposed cutoff has a bounded short DB
transaction and no network I/O inside a transaction. Do not describe an
authorized-but-not-yet-called operation as safely unsent or automatically
release its reservation. Show/list potentially in-flight outgoing operations
and the freeze version to the operator. Already accepted transfers cannot be
undone by toggling the freeze.

Perform local destination decoding and original-payment lookup before the
authorization where practical. After authorization commits, any lost response,
timeout or crash preserves an unknown result and cannot trigger a fresh
submission. Neither freeze nor resume creates money, changes balances,
releases funds, changes an accepted external reference or bypasses normal
source-refund/partial-payout accounting. A new admission may still queue a
reserved operation while frozen if its admission switch permits it; admission
and submission remain distinct controls.

Expose restricted operator CLI freeze/resume/status actions. State change and
append-only audit entry commit atomically, containing operation, prior/new
state/version, operator label, bounded reason and request identifier. Apply
stale-version protection for conflicting freeze/resume commands. Reject invalid
arguments without mutation. A supplied `OPERATOR` string is a label, **not an
authenticated permission**. Coordinate trusted operator access, identity and
audit requirements with V1-26/V1-22 before live use. No public HTTP control or
claim of authenticated administration is authorized by this design.

Owned files for V1-05-c: a small control implementation/tests in
`api/internal/money/`; `outgoing.go`, pending-work selection and operator
report/reconciliation as needed; `api/money_operator.go`; one integrator-numbered
new migration; focused real-PG concurrency/process-interruption fixtures and
operator runbook updates. Preserve source lots and immutable ledger SQL.

Required focused verification before completion:
- Deterministic two-connection/instance races place freeze before and after
  authorization commit; assert exactly the outcomes in the table above for
  both payouts and original-source refunds.
- Frozen `created` operations make zero gateway submission calls across restart;
  `submitting`/`pending` operations continue inquiries, including token renewal.
- Duplicate commands, stale control versions and audit-write failure cannot
  alter state partially. Resume is separately audited and does not resend an
  unknown operation. Control DB failures block new submission only.
- Parent-controlled fake vendor plus short-lived test worker subprocesses prove
  process death before authorization, after authorization/before HTTP, after
  remote acceptance/before local result and during capture verification.
  Restart preserves identities, reservations and exactly-once ledger effects.
- Kill during token renewal after `rotating=true`, and after remote acceptance
  but before replacement persistence. The uncertain state blocks blind renewal
  and stale env reseeding until the existing audited reset procedure supplies
  operator-confirmed credentials. Do not invent a successful refresh result.
- Verify operation and credential session locks become reclaimable after the
  killed process exits. Retain explicit cross-owner/realm and journal/source
  conservation assertions; process interruption is not proven by a returned
  timeout from an in-memory mock.

Only disposable PG fixtures and fake vendor transports are permitted in these
automated checks. A short-lived unit-test worker helper and ephemeral test HTTP
listener are distinct from starting the normal application services. The root
integrator schedules DB suites serially.

### V1-05-c1 / c2 implementation boundaries

The integrator allocated additive `018_money_submission_control.sql` to c1.
It adds the singleton control and immutable `money_submission_changes`, linked
one-to-one to the existing append-only `audit_entries`. A setter commits control,
structured prior/new bool/version, operator label, reason, request identifier
and ordinary audit together. Globally unique request identifiers return the
original command result on an exact retry, even after a later command advances
the current version. Reusing an identifier with different arguments fails;
new commands must present the current expected version. A replay result is
historical and must not be presented as current control status.

Control and authorization transactions have a 5 s ceiling. Worker selection
reads the control with its own short child timeout; error or a missing row
disables only `created` picks. The combined bounded selector still permits
payment/KYC work and outgoing `submitting`/`pending` inquiry using the surviving
parent context. The authorization transaction rechecks control under the row
lock, so a selector snapshot cannot grant permission. Payout decoding and
original-source refund lookup precede authorization. Status/report output adds
safe freeze state/version and bounded potentially-in-flight identifiers/counts;
it contains no protected destination or credentials.

c1 owns schema, CLI, authorization, selector and real-PG row-order/race,
replay/stale-version, missing-control and audit-rollback tests. c2 separately
owns actual short-lived test-process death around authorization, submission,
capture and credential rotation. Returned cancellation errors and a freshly
constructed Store do not satisfy c2. Both subcards and the parent's original
acceptance remain required; host authorization still joins V1-22/V1-26.

## V1-05-d: multi-instance and resource proof

Verify V1-05-b/c under a documented two-instance synthetic fixture and the
capacity workload. Record hardware, image/patch/schema IDs, each pool maximum,
worker/vendor budgets, HTTP/SSE counts, dataset, DB wait and worker backlog.
The server connection envelope is:

```text
sum(application replica pool maxima)
+ concurrently running operator/migration/monitoring pool maxima
+ explicit PostgreSQL administrative reserve
<= configured PostgreSQL connection capacity
```

Operators and migrations open separate pools even when invoked from the same
image. Include their maxima rather than counting them as a free application
connection. If a future implementation adds dedicated pools, add every one to
this sum and revise the ownership proof first.

Acceptance: no duplicated external effects or money/SMS corruption, bounded
overload, recoverable interruption, measured queue drain and HTTP/jobs progress
with slow vendor/renewal contention. Confirm direct/session-affine database
access and configured stop grace on the actual deployment before live release.
No V1-07 staging topology or deployment certification exists merely because
this design refers to it. Q6 evidence remains pending until measured.

The parent V1-05 cannot become verified from the ADR or compilation alone.
V1-35 harness preparation may depend on verified implementation subcards rather
than the parent Q6 gate to avoid a dependency cycle; the root integrator owns
that ledger adjustment and preserves the parent's full acceptance.
