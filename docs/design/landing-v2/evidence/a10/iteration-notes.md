# A10 controlled integration iterations

This evidence is a test history, not overall acceptance.

- The first local composition at `3e68c45` built successfully, passed unit
  tests/typecheck, and passed all 29 unchanged export budgets. The working
  comparison found the existing shared-client startup re-packing also shrank
  JavaScript on login/Discover, without shipping the separate Android fix
  or touching those source paths.
- Independent source review corrected duplicate close/no-JS styles, caption
  size, Basic badge typography and unintended sticky changes on nonlanding
  routes. Trust link, role/session check, original live pricing catalogue,
  app entry and demo zero-write logic unchanged.
- `dcb05b2` had **83/85** Firefox fixture passes. The two failures were 320
  and 390 CSS pixel tap-target assertions, recorded without weakening the
  assertions. The 320 probe measured a computed 44px availability target as
  43.9999847 by browser geometry. Raised its real minimum to 48px.
- The next stage `de3f62c` still failed 390; debug capture measured a 44px
  computed reset button as 43.9999962. Raised both reset and share hit areas
  to a real 48px square. No test threshold was changed.
- Eight width × two theme anonymous visual and explicit-demo keyboard checks
  passed on `de3f62c` before the final reset/share CSS correction. The
  fallback reserve measured 740px and interactive region 843–869px. This is
  geometry evidence, not proof of no CLS; Firefox did not expose LayoutShift
  entries. Physical screen-reader, zoom and real Android Chrome acceptance
  are separate gates.
- The next broad run preserved 84 passes; one catalogue Retry fixture
  still failed. Separate untouched main and candidate isolated repeats
  both passed 5/5. Instrumented reproduction showed the initial 503,
  pointer-down dispatched to the Retry button, pointer-up and click to
  main (not the button), and no retry GET. Applied only a stationary error
  action inside the pricing catalogue. This does not isolate entry motion
  as the exclusive cause or guarantee behavior on every other browser.
- Pinned source candidate d026d69f1c53dc92be683017fd3c37bf22952601, tree
  b12e6ea981fd973dde1e596c373f7a6d25909ea7 before evidence-only changes:
  fresh static export, typecheck, 99 units and unchanged verify passed.
  All 29 budgets pass; the 85-case Firefox synthetic suite passed in 2.0m
  with no retries, failures or skips. No app process or hosted CI ran.
  Unmodified route budgets are measured in [all-route gzip](all-route-gzip.json).
- Prior exact cold 390px sample median image LCP was 1,345 ms at original
  main vs 1,367 ms at de3f62c; under the lab target, but runs were not
  serialized head-to-head and do not prove no regression or a field metric.
  Complete exact candidate and physical field/accessibility gates independently;
  no signed phone, real networks, or production-ready label from this result.
