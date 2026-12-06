# Exact integrated candidate — local visual, navigation and slow-response evidence

Product SHA d026d69f1c53dc92be683017fd3c37bf22952601, identical product
files to pushed commit 4ff8371993e8d11aa850152f9f980d68be35f29a. Evidence and
docs are the only differences in this subsequent checkpoint. Compared
untouched main 55fad60 with the same Firefox 153 no-egress local fixture.

- Anonymous Persian RTL at eight widths 320/360/390/430/768/1024/1280/1440
  in both themes: 16/16 cases passed exact landmarks, no overflow, one demo
  anchor, primary-action minimum height, no browser errors, and explicit
  keyboard activation/focus retained at the demo region. Anonymous only,
  synthetic Save-Data, actual screenshot provenance in the manifest.
- Real no-script click through static fallback to the expected setup next
  on the local login shell; third-party trust image aborted with the
  configured link intact, and no mutations. Not working OTP without JS.
- Slow-response fixture: 390 × 844, DPR 2, fresh contexts, three serialized
  trials per side, 250 ms + response bytes / 200 ms independently, synthetic
  900 ms anonymous API delay and Save-Data/2g signal. Captured LCP image and
  assets, not real HTTP compressed transfer, mobile carrier or device CPU.
  Base LCP 1591/1336/1335 ms (median 1336; worst 1591); candidate
  1448/1294/1363 ms (median 1363; worst 1448). Both medians below proposed
  2.5 seconds under this simulation. Small +27 ms median / -143 ms worst
  do not prove a no-regression claim; retain monitored gate. Actual selected
  hero AVIF bodies totalled 18,361 bytes in all six trials. Firefox did not
  expose LayoutShift/LongTask here; no CLS or field INP certification.
- Unchanged separate 85/85 exact broad fixture results include existing
  pending, provider/customer roles, no-write demo, retry, pricing and
  home flows; they do not prove actual Iran access, WebKit/physical Android
  Chrome, screen reader, complete alert/contrast/zoom or hosted CI.

A09 and A11 release acceptance remain open. No user/production/merchant
access, app process, or real credential was used. Candidate works in an
intercepted static test, not a deployed result.

Second engine: cached WebKit on the same local Linux/no-egress static export
passed 7/7 combined fixtures (no retries/skips, 13.9 seconds): four
public/shared layouts, no-JS landing, failed demo download/retry, and the
pricing 503/retry pointer path. [WebKit transcript](webkit-transcript.txt).
This is a WebKit engine fixture, not Safari/iOS, physical Android/Chrome,
screen-reader, field or host CI evidence.
