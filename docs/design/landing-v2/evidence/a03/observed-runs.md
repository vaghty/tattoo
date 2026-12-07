# A03 supplemental exact-main Firefox baseline

Run against the prior clean static export of main 55fad60. Firefox 153 cached,
only intercepted resources, network namespace had no usable routes,
no real service and no app process. This supplements, not replaces,
the baseline matrix and 37 focused fixtures in A00.

Three new independent contexts at 390 × 844, DPR 2, fresh browser contexts,
Save-Data true and simulated 2g signal. The static route added 250 ms plus
body bytes / 200 ms per response (separate responses can overlap) and
anonymous API fixture delay was 900 ms. Not a real handset, ISP, shared-bottleneck
test, compressed transfer, or production performance check. Screenshots
were captured and hashed.

All three runs showed the expected exact signup href with no page errors
and no horizontal overflow. LCP candidate was an IMG each time;
observations 1419, 1325, 1345 ms; median **1345 ms**, worst **1419 ms**.
The measured hero image body sum was **18,361 bytes** per run, four actual
AVIF variants; actual CSS, script and other response observations are
separately listed. Firefox did not expose LayoutShift or LongTask in this run.
CLS, INP and long-task assertions therefore remain unmeasured, not zero.

The separate JS-disabled 390px experiment clicked the real no-script
fallback into the intercepted login shell with the exact next query.
The trust verification link remained reachable when only its remote image
could not load; eNamad request was aborted locally. No vendor or non-GET
actions executed. This does not imply usable login without JS, an active
certificate or an accessible screen-reader workflow.

For isolated reproduction, copy the harness scripts to the pinned checkout's
web directory so Node can resolve its installed Playwright. Launch with the
cached PLAYWRIGHT_BROWSERS_PATH and a verified no-egress network namespace; capture from the served static export.
For the slow harness, set LANDING_EXPORT if the export is not that directory’s out.
