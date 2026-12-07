# A00 exact-main browser baseline

Source and prior static export: commit 55fad60e5fd166213747be0413f266515a4f653a,
tree 8f4fec55259b2fc574755b01fe7e8da3cbef42e9. Existing export was built from
the clean exact tree; source lock and package manifest were checked before
using its installed dependencies. The original bundle is not a candidate build.

The first independent QA harness did not produce completed test results:
Firefox initialization started unwanted captive-portal checks and was not
retried in that lane. A separate orchestrator harness used cached Firefox
153, one worker, zero retries, a network namespace with no routes, explicit
browser connectivity/captive-portal checks off and intercepted static
assets and synthetic API responses. No app process or production request.

Result: exit 0, **37 pass, zero failures or skips** in 44.6 seconds
([reporter transcript](firefox-results.log)): 31 marketing and 6 perf fixtures.
Checks include light/dark RTL layouts, no-JS fallback, zero real demo writes,
service reset, persona and expired-session recovery, provider/customer,
deferred load/retry, and simulated Save-Data.

A single unthrottled Firefox estimate (not median or field data) reported
LCP **159 ms landing / 150 ms root**; instrumented CLS and long-task zeros
are not evidence without independently checking API support and entry counts.
Response-body script/font
bytes are in the log; these are not compressed transfer volumes. No browser
throttling, physical Android/Chrome, screen reader, carrier/real Iran or live
CI evidence here. Test screenshot samples are registered in the
[screenshot manifest](screenshot-manifest.sha256).

Observed desktop baseline: good literal local barber photography, but the
large guest heading leaves an isolated word on a line and pushes the action
down; the fallback largely repeats the hero profile. At 320 px proof follows
the content; preserve the reachable CTA and existing navigation semantics.
Static fallback at the below-fold demo may contain lazy photo placeholders
during a full-page screenshot; that is not evidence that the file is absent.
