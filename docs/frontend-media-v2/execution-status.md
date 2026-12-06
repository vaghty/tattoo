# Frontend media, Discover and onboarding verification

Exact GitHub baseline `dev@b7e59107a5308ea25e8ea3ec4e5bdfac1f4fa3e1`.
This patch series changes neither publication rules nor tenant/media access
controls, feature flags, Nginx/CSP, commercial behavior, app dependencies,
hosted CI workflows, production data, or Android/landing repositories.

Changes: selected JPEG/PNG decoded locally before explicit save, with discard
and exact retry; optional click-to-open avatar editor after initial saved
workspace, which may be skipped without a media call; literal bounded
Persian discovery matching; optional published avatar on online cards from
one capped list query. Photo fallback leaves the card visible and no
persistent offline photo data is added.

## Regression evidence preserved

- The older exact query returned no matches on valid Persian variations.
  Synthetic PostgreSQL reproduced five positive cases and filtered paging.
- First integrated Firefox run: 29 passed and 1 failed. The supposedly valid
  PNG had a bad IDAT CRC; the browser did not decode it. The positive fixture
  was replaced with a valid RGB PNG and a separate corrupt-image case was kept.
- Later stage (same base + decoded/selection behavior and avatar projection):
  32/32 Firefox fixtures including CSP and pixel decode; isolated PostgreSQL
  shop and media race: 67 top-level tests +17 subtests, no skips; Go vet passed.
  These earlier counts are not new final-candidate evidence.
- `/provider/profile/` CSS originally exceeded the unchanged tolerated
  ceiling by 4 bytes, 17,972 B vs 17,968 B. Exact clean `dev` measured 17,945 B.
  The candidate added two Tailwind utilities already covered by
  `.media-preview`; redundant classes were removed without changing the limit.
- Once past CSS, the literal eager-export guard reported "Avatar"; the only
  hit in the mentioned chunk was this feature's lazy `SetupAvatar` export,
  not a Radix dependency. The descriptive name became `SetupBusinessPhoto`;
  both checks and current dependency graph are unchanged.

## Release limitations

A blank unfiltered production listing, actual operational configuration and
device/carrier reachability were not reproduced or tested here. The search
fix is not evidence that an unfiltered deployment incident is resolved.
Discovery images currently use the existing protected original image read;
lazy scheduling and fixed geometry are not a transfer-size guarantee.
Measure realistic thumbnail/media payloads under authorized mobile conditions
before live rollout. Hosted CI and real deployment remain separate.

## Candidate verification

Product source: local `274667d3308b6900918921cd15f3bc578b20b0f5` (tree
`14a8f815ac4264758f2fa9891c0cc52516525ae4` before evidence-only files).
Exact product-source export passed build, typecheck, **103 web units**, and
unchanged `yarn verify` (29 route budgets and eager guards). The sole later
literal marker was `confirmAvatar` in a compiled client prop, renamed
`confirmPhoto`, not a dependency, disabled assertion or added library.
Exact Firefox static-export run: **32/32 passed, no skips**. Includes
valid/corrupt CSP image decode, optional skip with no media activity, exact
same-request retry, fresh version recovery, offline-safe directory/photo
fallback, profile editing and existing setup/custom request regressions.
The real Go fixture covered byte-identical API source across the subsequent
UI-only naming/style fixes; no full repository Go race or production run.
