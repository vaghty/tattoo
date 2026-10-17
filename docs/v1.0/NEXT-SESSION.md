# Continue the v1 plan

Implementation baseline `ef1de56a61db6e9f7ae8ac80c53554389b691e98`; use `git log -1`
for the current integration commit. Read handoff/state/tasks/verification and scoped
evidence. Preserve committed progress and any unrelated local user edits.
Initial unrelated diffs were checked byte-for-byte; original notes whitespace stays.
Never start app servers, deploy, send live SMS or perform live money actions.
Serialize PostgreSQL suites; browser fixtures are export-only.

Continuation verified in requested order: **05-c1,13-b,31-a**. Then verified
**05-c2a** actual outgoing SIGKILL recovery, **26-b2a** provider/public ownership
boundaries, and **13-c1** bounded payment polling. All have independent reviews
and scoped evidence. Parents05/05-c/05-c2,13/13-c,26/26-b/26-b2,31 remain unverified.
The large proof/poll cards were split before implementation; inspect their a/b/c
acceptance in tasks/state. No workers have unfinished source.

Latest checks: all12isolatedPG packages pass `go test -p 1 -race -count=1
-timeout 180s ./...`; vet0. Final export/typecheck/original budgets/35unit cases
pass. Latest focused export41pass/0skip includes10poll and21identity cases.
Earlier full export integration111pass/1development-only skip predates13-c1;
do not call it the exact latest full gate. Logs/artifacts:
`/tmp/barbers-v1/continuation-20261017/`.

Next recommended **05-c2b** payment verification/capture process-death proof;
independent ready tasks **26-b2b** customer money/booking ownership and **13-c2**
wallet polling. One bounded task per worker; root owns ledger and DB scheduling.
First exact command, cwd api: `TEST_DATABASE_URL= go test ./... -run '^$'`.
Use compose.test.yaml isolated localhost15432 only; user dev25432 untouched.
018 already applied, immutable SHA256
`890bf48a9e646920667911e6be6166017dcbc744d41b33f5ad2aaf3deb2f1cd4`.
Node24.22/Yarn4.18/Go1.26.9; isolated Node/Corepack in `/tmp/barbers-v1/`.

02 still needs npm gRPC disposition, actual application-image scan and exact-SHA
CI. Host/operator/vendor/device/privacy/crawler gates remain external and explicit.
