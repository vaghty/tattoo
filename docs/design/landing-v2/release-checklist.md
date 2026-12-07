# Landing V2 — release checklist

All checks below are pending until evidence identifies an exact candidate commit.
A passing fixture is not a field, vendor, Android handset, or rollout result.

- [ ] A00–A12 accepted by independent reviewers; regression failures accounted for.
- [ ] Actual candidate Git tree, immutable dependencies and reproducible export recorded.
- [ ] All unchanged route budgets and mandatory CI pass; no unresolved P0/P1.
- [ ] Mobile and desktop, 320/360/390/430/768/1024/1280/1440, light/dark,
      Firefox plus Android Chrome, keyboard/RTL/zoom/reduced motion and
      screen-reader smoke evidence on critical flows.
- [ ] Pending/error/guest/customer/provider/dual-realm/offline/stale controls;
      contextual destinations, no-JS, anchor/focus, no real demo writes;
      direct login, pricing/referral/terms/privacy/help verified.
- [ ] Identical cold baseline/candidate measurements (3–5 trials, median/worst);
      transfer, LCP and CLS, throttling/offline/save-data, image/demo/session failure.
- [ ] Unmeasured Iran networks and field LCP/INP/CLS explicitly marked unknown;
      no user-identifying telemetry, no new external scripts.
- [ ] Verified commercial/trust copy and unchanged production contracts;
      weighted independent quality score ≥90/100 and each dimension ≥4/5.
- [ ] Reviewable PR with SHA, screenshots, persona/a11y report and risks.
- [ ] Rollback plan: revert landing-only commits or redeploy last previously
      verified build through the approved operator path. Recheck manifest/cache
      compatibility and guest/authenticated root, landing and pricing. No data migration.
- [ ] Release/production permission separately requested and explicitly granted.
