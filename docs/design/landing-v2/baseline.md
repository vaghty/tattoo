# Landing V2 — A00 baseline, collecting evidence

Pinned current GitHub `main` on 2026-12-06: commit
`55fad60e5fd166213747be0413f266515a4f653a`, tree
`8f4fec55259b2fc574755b01fe7e8da3cbef42e9`. The branch search returned no open
pull requests at pin time. Git reported a clean reference checkout with 1,206
tracked files. This is a landing-impact audit, not a claim that every repository
file was read line by line. Root `AGENTS.md` does not exist on this tree; the
tracked `.agent/CONTEXT.md`, `.agent/MEMORY.md`, CI workflow and product contracts
provide repository-specific constraints.

The supplied plan contained 210 lines, 24,840 bytes and SHA-256
`24287beb3ebd18e118ced898323cddf2e9ea09f18d88b67ce867c2dcf43ae5ea`.
Both supplied image references were read as visual references, not as evidence
of pricing, eligibility, or endorsements. Source, fixtures and measured
evidence remain separately identified in the ledger.

GitHub `feat/landing-v2` and isolated integration/audit/copy/design/QA worktrees
were created from the exact base in a landing-only Git repository. The source
and Android worktrees were not modified. Full applications, hosted CI,
live mutations and deployment were not run.

Independent A00 source and export-only baseline findings follow.
Earlier exact-main static builds used Node 24.22.3 (CI pins 24.22.0); fresh
baseline asset/route extraction and synthetic Firefox checks are tracked
separately. Do not equate manmade fixture evidence with live availability,
release pricing, real device performance or accessibility certification.

## A00 accepted baseline snapshot

- [Route, session and commercial review](evidence/a00/A00-route-session-commercial.md),
  [media/demo](evidence/a00/A00-media-demo.md),
  [CSS/theme and shared consumers](evidence/a00/A00-styles-cross-route.md).
  The earlier plan's 1,352 entries counted 1,206 files plus 146 tree entries.
- [Browser baseline](evidence/a00/browser.md): 37 recorded Firefox fixture
  passes, no skips. [All 29 route budgets](evidence/a00/gzip-all-routes.json).
  Go, admin and web units were not rerun by this fixture.
- Landing 150,197/17,618/14,608 and pricing 163,147/18,993/5,018 gzip
  JS/CSS/HTML bytes, both below tolerated caps but above some nominal caps.
  The exact baseline already exceeds the unchanged tolerance-inclusive JS
  limits at /login/ (+170 B) and /discover/ (+271 B).
  These are not landing regressions and remain release gates. The separate
  Android-related compatibility branch is not included.
- December Basic is free under the current repository contract; Pro checkout
  is gated. Fix obsolete FAQ interest-registration invite without changing
  the legacy withdraw-only flow. Real payment and certification not verified.
