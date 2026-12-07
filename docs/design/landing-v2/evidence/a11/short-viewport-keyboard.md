# A11 supplemental short-viewport and keyboard evidence

Test-only candidate local `fbe3e3b1376d0babbe792451b47a17e0317353b9`,
tree `11779cacdaf43b5b40d85f271b6c5fbe8021b6e3`. Its complete product code
matches the previously verified `caac4fe21187f34819b2627c05dbab5c45fda03e`
tree's app paths. The only test source delta is in `web/e2e/marketing.spec.ts`;
updating the ledger and this note does not change application or test bytes.

The sample booking is usable via keyboard on **568×320**, **640×360** and
**320×400** CSS pixel viewports. The probes check full visibility of the
focused final action after tabbing, a scrollable modal body without hiding
Close, no horizontal overflow, no focus leak, useful Escape return and zero
sample booking writes. Reduced-motion mode is selected during the probes to
make the keyboard assertions independent of transitions. The two wider
fixtures approximate short landscape. The 320×400 CSS viewport is a reflow
constraint: it does not simulate browser chrome, browser page zoom or device
font scaling.

Method: fresh `git archive` tree, repository pinned dependencies and
`PLAYWRIGHT_EXPORT=1`; fulfill requests from offline export and synthetic API
fixtures. Firefox uses the same no-egress config and eight-file test selection
as [keyboard-focus.md](../a09/keyboard-focus.md). WebKit uses the same export
with `marketing.spec.ts`. For both engines the new cases are selected by
`-g 'landing A11 reflow'`, all three passed on each engine, with zero skips
or retries. Fresh export, 99 unit tests, typecheck and all 29 route budgets
also passed. This note does not claim a broader suite result.
No hosted CI or server.

Remaining mandatory acceptance: independent physical Android Chrome/TalkBack,
actual browser zoom and device text size, Iran carrier tests and field/performance
checks. Prior paired timings are lab-only; do not treat viewport resizing as a
zoom result or mark release approved. See [release checklist](../../release-checklist.md).
