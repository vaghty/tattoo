# C02 / CORE-07 — Pro checkout and settlement serialization

Narrow fix based on `1c9d4f233d424a832149d675575bc6d18383da48`. Pro checkout
for an existing workspace and Pro settlement now enter the same transaction
guard as workspace edits, before taking owner and business row locks. A
non-locking existence check keeps first-time workspace creation (which can hold
the provider row before the guard) off the guarded checkout path when there is
no existing workspace. The locked eligibility checks are still authoritative.
Settlement still performs the existing gateway inquiry outside the guarded
local transaction. No schema, entitlement, gateway payload, refund, or API
contract change.

## Observations

- On the pre-fix copy, the initial checkout and settlement controls failed
  because both ordinary operations returned despite the fixture holding the
  workspace guard. This was a wait-order regression, not a demonstrated
  production deadlock.
- A strengthened candidate control initially reported `idempotency.in_flight`
  once on immediate same-key retry after deliberately cancelling a waiting
  transaction. The test now bounds its retry to three seconds and retries only
  that documented outcome; no production automatic retry or assertion was
  removed.
- The final focused Go race run passed three times on isolated PostgreSQL 17
  using synthetic owners and a fake gateway: six top-level tests and nine
  subtests, no skips. Ordinary checkout, paid capture, and definitive failure
  wait for guard release with no partial writes; post-release checks cover
  the resulting records and fake gateway request counts. Missing workspace
  returns without waiting.
- No live gateway, deadlock-induction stress, multiple application replicas, or
  production exercise. This does not close C02 as a whole, FIN-03 refund/expiry,
  or any release gate. The source change is revertible without schema changes.

Published [`c6be61e`](https://github.com/vaghty/barbers/commit/c6be61e0988fd48fa2d631ec8cd0b5b32bdb93ad);
remote tree `fa867f8270da73df60d358358f216048bccc0b56` equals the tested
candidate. The scoped race run passed **182 top-level tests and 95 subtests**
across money, shop, identity, and admin; zero failures and zero skips.
`go vet ./...` passed. [Package counts](c02-pro-owner-go-packages.csv).
The full Go race suite was not rerun at this cut; the scoped race run did
not produce a new coverage measurement.
