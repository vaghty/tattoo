# Provider MVP review iterations

These scores cover this provider slice, not the entire three-phase paid-booking
launch. Independent agents score observable implementation candidly. A score is
not a substitute for runtime proof or external SMS/HTTPS/payment acceptance.

| Section | Round 1 | Round 2 | Round 3 | Round 4 |
|---|---:|---:|---:|---:|
| Auth/session/menu | 8 | 8 | 9 | pending |
| Dashboard/stats/recommendations | 3 | 9 | 8 | pending |
| Calendar/appointments | 7 | 8 | 9 | pending |
| Services/availability | 7 | 9 | 8 | pending |
| Profile/media | 2 | 8 | 9 | pending |
| Reliability/security/accessibility | 6 | 7 | 8 | pending |

## Round 1 — review_round_1

Findings: price exponent could crash BigInt display; tab hiding discarded drafts;
no lifecycle/stats/media; no meaningful provider tests; elapsed free time shown.
Changes: integer-only price editor and defensive formatter, retained hidden editor
state with session revalidation, explicit lifecycle and measured stats, media
backend/frontend, server-clock clipping and real-Postgres tests.

## Round 2 — review_round_2

Findings: aborting pending mutations on tab hide could drop command identity;
stale-version recovery actions missing; client archive absent.
Changes: hide without aborting same-session mutations; retain exact uncertain
commands even on AbortError; explicit reload actions; client archive/restore with
history retained. Tests exercise uncertain responses after real commits.

## Runtime gates

Go tests, race suite, frontend checks and browser screenshots are recorded after
execution in `docs/execution.md`. No real customer data or SMS is used in tests.

## Round 3 — review_round_3

Findings: old-day stats could persist under a newly selected date; unsaved setup
edits had no leave warning. Changes: clear the whole date payload while loading;
warn before link navigation or reload with dirty drafts/uncertain mutations.
Provider drafts remain memory-only. Runtime tests verify these behaviors.
