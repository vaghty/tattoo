# A09/A11 — static keyboard and control semantics

**Compared trees.** Prior remote product and evidence tip
`a3f9c1ba5e16d38fcdd61fc4f1080715cc81e0a9`.
Baseline with tests only: local `fad32335f5eee54beb8c7687cf78be43438c1db1`,
tree `797f46b6cb5a0cda83776cf18eb398c11490b752`.
Fixed product plus the same tests: local `fd7fc40febbf27262c983149f838985172240287`,
tree `773d6913766be9711e16674a228e6c1c239a788b`. This evidence-only note
does not change that implementation or the tests.

**Observed first.** On the previous demo, the services tab advertised an
`aria-controls` target absent until activation. Choosing “دیدن خدمات این
صفحه” from the media modal focused neither the now-removed thumbnail nor
the selected Services tab. Before the fix, two new Firefox regressions
failed on those exact conditions; the existing no-JavaScript skip path passed.

**Changed.** Keep real DOM targets for all tab controls; inactive panels are
hidden and do not render their contents. Moving from one demo step to another
focuses the selected tab. Closing media with Escape returns to its opener;
continuing into services moves to Services. The sample booking review traps
keyboard focus, Escape returns to its button, completion refocuses the renamed
dialog, and resetting from completion moves to Portfolio. No shared dialog,
auth, payment, Android, asset, or route contract changes.

**Method.** Both trees were freshly exported from `git archive` with
identical pinned dependencies (Node 24.22.3, Yarn 4.18). No app/server was
started. The provider-experience Playwright config was used with
`testMatch: ['marketing.spec.ts', 'perf.spec.ts', 'home.spec.ts',
'session.spec.ts', 'pricing-catalogue.spec.ts', 'pro-commerce.spec.ts',
'otp-experience.spec.ts', 'offline-read.spec.ts']`, retries 0 and
`browserName: 'firefox'` (built-in connectivity/captive-portal checks off).
Routes were fulfilled from static output and synthetic sessions in a no-egress
namespace. Baseline filter: `-g 'landing A11:'`; fixed-tree subset:
`-g 'landing A11:|marketing|demo|mobile first impression'`.
WebKit used the same fixed export with only `marketing.spec.ts` and the
three-case A11 filter.

**Checks.** All 99 unit tests, fresh static export, typecheck, and 29
unchanged per-route gzip limits passed on the fixed tree. Eager landing JS
was 149,690 → 149,689 bytes gzip (CSS 18,707 in both); this is a build
measurement, not an observed latency change. No-JS focus traverses the
Persian RTL document skip link, main, and first main control. The RTL tab
test also checks Home/End, wrap, one keyboard stop and reduced-motion style.
Firefox passed all 36 selected cases; cached Linux WebKit passed the three
focused A11 checks. Both suites had zero skips and retries.

**Not accepted yet.** This is automated keyboard/DOM evidence, not a
screen-reader, effective browser zoom, small-landscape, physical
Android Chrome/TalkBack, Iranian-carrier, or field LCP/INP/CLS result.
Prior full-suite/paired network numbers describe their older pinned tree.
Release gates remain open; no hosted CI, merge, or deployment.
