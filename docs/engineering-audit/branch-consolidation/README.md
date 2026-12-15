# Branch consolidation record

This merge preserves all original branch tips and commit IDs as Git ancestry. It does not enable production deployment or remove any branch refs.

## Conflict resolutions

- Kept the complete current `mvp.yml` workflow. The incoming `test/` branches replace it with short, branch-specific diagnostic runs; using those replacements on `dev` or `main` would narrow the test gate. Exact variants remain in their parent snapshots.
- Kept the current booking history layout-effect implementation and its regression test. The incoming booking experiment changes when a history entry is written, and its diagnostic browser test instruments historical timing with long delays. Their exact versions remain in the parent commits.
- Kept the current customer shell with its origin check and lazy menu, rather than reverting to the probe's different rendering strategy. Kept the existing account-menu E2E suite instead of adding duplicate tests. The account-switch, customer-menu, customer navigation and provider-menu implementations from the probe are already present.
- The auth, review, and portfolio isolation fixes already match the consolidated tree.
- The four unique diagnostic helpers are preserved here as inert text copies, not default CI tests or executable deploy tools. A probe that patches test code is not safe to run on a working checkout.

## Incoming tips

- `test/customer-account-menu-lazy-probe-20261205`: `fe6c871a3f78e7fd625be929ef73ca4f39a0f635`
- `test/customer-account-menu-probe-20261205`: `5ef18887286d57a88b2dfe5c3edb7fe0cf301333`
- `test/marathon-booking-slots-20261205`: `d1dd3b82179beb78763b663d9a3f15f411ab3053`
- `test/marathon-booking-webkit-history-ab-20261205`: `8a1b85258ba488204353bd0ec451db7178d6e8da`
- `test/marathon-booking-webkit-history-diag-20261205`: `807e2bd099849bb0e9828baf97ddfd0cf06a7d1d`
- `test/marathon-calendar-latency-probe-20261204`: `63859e746f46d44bb66a7ba7d7d8ee538a9cf534`
- `test/marathon-dev-reconnect-qa-20261205`: `2af009c34fc9c230bd9742f826bf64eab7801f9c`
- `test/marathon-fixture-isolation-smoke-20261204`: `2a972dd4fc59faeb14a1d6ac448f442936ecb15a`
- `test/marathon-mobile-form-pwa-probe-20261205`: `40939aacfbfc9ced5a43f1cb882f8a5bf049a8b1`
- `test/marathon-mobile-sheet-probe-20261205`: `a0ef31281948fd43b419f2e28be7ce681364d602`
- `test/marathon-payment-offline-probe-20261204`: `b8ac19be8f5ba6c2d4f260c0dce6c4c2eb3bff6d`
- `test/marathon-pwa-warm-20261205`: `a92aac670774dfc3a86e93287d8378ebb72dce24`
- `test/marathon-webkit-offline-nav-probe-20261205`: `bf9403bfb58b59b9cf2c9483804dd78ec85dd407`
