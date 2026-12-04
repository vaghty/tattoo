# Verification gates

The user required strict serial delivery: handshake first; service portfolio
starts only after required handshake verification; business reviews start
only after portfolio verification. Each release stays off main and production
unless independently authorized. All databases, SMS and PSP fixtures here
are isolated. Never run these tests against vendor/live transactions.

## Stage 1: Handshake booking

1. Replay migrations in disposable PostgreSQL 17 and verify the preceding
   commit still passes the baseline Go race and vet suites.
2. Run the integrated Go race suite and vet, including request admission,
   ownership, revision races, slot collisions, replays, deadlines, cancellation,
   existing instant bookings, and finance. Verify both on-time and late capture
   with the existing in-memory PSP: eligible hold confirms exactly once; expired
   hold never confirms and its incoming funds follow existing wallet recovery.
3. Build the production static export, run TypeScript, unit tests,
   generated contracts and existing route asset budgets; do not widen budgets.
4. Exercise customer and owner in separate real browser sessions against the
   locally running application, with PostgreSQL and test-only OTP. Assert
   request + offer do not occupy the time; no mixed-role session, stale
   acceptance, excess width or duplicate confirmed appointment.
5. Exercise fixture browser recovery cases and regression suite, including
   refresh, tenant entry and fallback, instant checkout and subscription.
6. Compare standing GitHub check failures to the parent instead of treating
   skipped downstream checks as passes. Production PSP/device acceptance
   is a separate release requirement and is not inferred from fixtures.

Stage 2 and 3 acceptance criteria are in [proposal.fa.md](proposal.fa.md).
