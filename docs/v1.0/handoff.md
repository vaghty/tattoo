# Next-session handoff

## Copy this prompt

```text
Implement the next dependency-ready task in docs/v1.0/state.json for vaghty/barbers.
Read docs/v1.0/README.md, the selected card in tasks.md, verification.md, and only
the code/docs listed by that card. Read .agent/CONTEXT.md and .agent/MEMORY.md.
Treat docs/free-wallet-sms.md as the current standalone commercial policy.

First inspect git status and preserve unrelated edits (notes/ideas.txt was dirty
when this plan was created). Check for upstream changes without overwriting work.
Select ONE bounded task; state its acceptance conditions and owned files.
If an L card cannot fit safely, write dependent subcards with the same acceptance
gate before implementing the first. Do not declare the parent done early.

Inspect actual source before editing. Preserve money/tenant/idempotency invariants,
static export and applied migration checksums. Implement DB/API/UI/recovery/tests
together when the card requires a vertical slice. Do not broaden scope or rewrite
working modules. Never start backend/frontend servers; use non-server checks,
export-only browser fixtures, or services the user already runs.

Run the card's focused checks, then its required gate from verification.md.
Record commands, pass/fail/skips, commit or patch identity, remaining external
acceptance and rollback notes in docs/v1.0/evidence/<TASK-ID>.md. Update state.json.
If blocked, record the exact missing input and continue an independent ready task.
Do not change pending to verified because code compiles or a mock test passes.
Finish with changed behavior, evidence, risk and the exact next task. Do not deploy,
send messages/SMS, or perform live money actions without authorization for that action.
```

## Economical model routing

The plan does not depend on a particular model name or a changing model catalogue.

| Work | Suggested executor | Reviewer |
| --- | --- | --- |
| Documentation cleanup, CSS, labels, focused fixtures | Fast lower-cost coding model, one S card | Same-model fresh-context review plus deterministic checks |
| CRUD/search/pagination, API wiring, accessibility, scripts | General coding model, S/M card | Separate reviewer checks acceptance and diff |
| Money state transitions, concurrency, auth, migration design, unknown vendor outcomes, key/restore design | Strong reasoning model for the contract/design; implementation model for isolated approved subcards | Independent strong reviewer and real DB failure tests |
| Runtime/vendor/device verification | Operator plus execution model following exact runbook | Evidence review; model confidence is not evidence |

Reserve the strongest model for unresolved design questions and review of high-impact diffs, not repetitive formatting. A weaker model should escalate a precise question with a failing test and two bounded options. It must never invent a payment policy or repair a ledger to force tests green.

## Session protocol

1. Read ledger, select a task whose `depends_on` are verified. Statuses: `pending`, `in_progress`, `blocked`, `implemented`, `verified`, `deferred`. `implemented` still needs its gate. `deferred` is allowed only where the release scope explicitly permits it, with a reason and disabled product promise.
2. Add owner/session/branch to the chosen entry. If Git writes are restricted, request the tool's filesystem permission; do not bypass it. A branch/commit is useful but a reviewed local patch is acceptable until authorized Git access exists.
3. Scope one user-visible outcome or one integrity defect. For L tasks, create `V1-NN-a`, `V1-NN-b`, etc. and list parent acceptance; do not split UI from failure handling indefinitely.
4. Give workers disjoint files. The integrator alone edits OpenAPI/generated types/shared shell and assigns migration numbers. Do not run DB suites concurrently against one fixture: packages and agents may truncate tables.
5. Make the failing behavior observable, implement the smallest fix, test the invariant and negative paths. No mirror-the-code tests or screenshot-only claims.
6. Review the diff for secrets, unrelated edits, stale docs, disabled assertions, inappropriate storage/cache, PII logs and unsupported claims. Finance/auth changes require independent review.
7. Append evidence; update state with actual result. A blocked vendor/device gate stays blocked while other cards proceed.
8. Next-session note must contain: current SHA, changed files, selected card/subcard, checks and skips, reproduction details, unresolved input, next exact command. Keep it under 300 words; link evidence instead of repeating it.

## Evidence template

```markdown
# V1-NN — title
Date / owner / branch / base SHA / resulting SHA or patch:
Acceptance conditions:
Source inspected:
Behavior before / after:
Commands (cwd, relevant non-secret config), exit codes, passed/failed/skipped:
Real DB / browser fixtures / real browser / device / vendor evidence:
Concurrency, unknown outcome and cross-tenant cases:
Migration and rollback compatibility:
Remaining risks or external gates:
Reviewer and findings resolved:
Next task:
```

## Stop conditions

Stop only the dependent work for an unknown commercial rule, unknown external payment result, secret/host access, conflicting applied migration, or an external approval. Continue independent tasks. Do not stop merely because the full v1.0 programme cannot fit in one context window. Conversely, do not mark a whole phase complete from one green command.

Do not run `git reset --hard`, blanket checkout/stash, migration checksum normalization, production fixture setup, arbitrary wallet SQL, `docker compose down -v`, or automatic resubmission of uncertain financial/SMS operations. Existing `notes/ideas.txt` belongs to the user.
