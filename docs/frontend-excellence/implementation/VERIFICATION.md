# Verification
Run in web with repository lockfile dependencies. Use npm run build, npm run typecheck, npm test and npm run verify. Run node_modules/.bin/playwright test -c playwright.provider-experience.config.ts --workers=4 with PLAYWRIGHT_CHROMIUM_EXECUTABLE_PATH pointing to a compatible Chromium. No application server.
- 6c87022 passed 298 Chromium export tests with one development-only skip.
- 2df7288 passed five Studio export scenarios including lost response, replay, 412 and invalid payload.
- d1e14da passed three additional tattoo Today scenarios at 320, 390 and 1440. Inspected screenshots at all three sizes. A first assertion targeted the nested label instead of its link and was fixed.
- 9293bbe rebuilt 29 static shells and passed the contract check for 189 operations and all unchanged budgets. Expanded suite pending.
- Installed dependencies reused. Clean install, real device, Firefox, WebKit, hosted CI and API-backed acceptance outstanding. No field vitals collected.

## Subsequent export checkpoints
- After removal of orphan modules, 344 Chromium passed with one development-only skip. Selected booking, consultation, profile, Studio, enrollment and provider controls passed 51 each on Firefox 153 and WebKit 26.5.
- f9c08c5 passed 115 unit and 352 Chromium with one development-only skip. Selected history, receipt and narrow entry cases passed 19 each on Firefox and WebKit. Axe 4.14.1 reported no violations on nine synthetic states at 360×800 using WCAG A and AA tags. Manual accessibility evaluation remains open.
- b743fa9 passed build, typecheck, unit, verify and 15 focused enrollment and session browser cases. Reproduced 29 shells, 189 API operations and unchanged budgets. Aggregate gzip JS 1,787,079 bytes and CSS 73,832 bytes. Baseline 1,769,141 and 73,610. No field measurements.
- Run npm run build, npm run verify, npm run typecheck and npm test from web. Use the export-only playwright.provider-experience.config.ts for Chromium and playwright.matrix.config.ts for reflow. Browser checks use synthetic routes.
- b743fa9 full export Chromium passed 354 with one development-only skip.
- 76c565b passed typecheck, production build, verify, 116 unit and 70 focused Chromium tests covering calendar, clients, home, offline reads, discovery, Studio and premium surfaces. Aggregate gzip JS 1,789,328 bytes, CSS 73,832. Discovery 164,389 of 164,448 JS bytes. See route-bytes.tsv for route breakdown.
