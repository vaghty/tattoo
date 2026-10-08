# Dependency audit — 8 October 2026

Command: `yarn --cwd web npm audit --all --recursive --json`. Yarn exited 1 because the registry returned advisories. This scan concerns the existing pinned dependency graph; it is not proof of runtime exploitability.

13 advisories: 3 critical, 4 high, 4 moderate, 2 low. Do not suppress them in CI or describe the dependency graph as cleared.

| Package | Installed version | Severity | Advisory |
| --- | --- | --- | --- |
| @grpc/grpc-js | 1.9.16 | high | [@grpc/grpc-js: In certain configurations, getAuthContext can return unauthorized certificates as though they were authorized](https://github.com/advisories/GHSA-m9gg-hp2v-232j) |
| @grpc/grpc-js | 1.9.16 | low | [@grpc/grpc-js: The server transmits some error messages thrown by method handlers to the client in status messages](https://github.com/advisories/GHSA-f596-whhp-79r4) |
| next | 16.3.2 | critical | [Next.js: Unauthenticated Remote Code Execution on windows-hosted servers](https://github.com/advisories/GHSA-p293-qw3h-jr36) |
| next | 16.3.2 | critical | [Next.js: Unauthenticated Remote Code Execution in Image Optimization API when AVIF files are used](https://github.com/advisories/GHSA-2xp9-vwfh-vxw4) |
| next | 16.3.2 | critical | [Next.js: Remote Code Execution in next/og ImageResponse](https://github.com/advisories/GHSA-vcvr-r3jv-pc5j) |
| next | 16.3.2 | moderate | [Next.js: Pending `use cache` fill can leak Draft Mode content into regular responses and persisted pages](https://github.com/advisories/GHSA-3w37-wq28-93x7) |
| next | 16.3.2 | moderate | [Next.js has cache poisoning of SSG and ISR pages in self-hosted applications](https://github.com/advisories/GHSA-4jqv-mc3x-m676) |
| next | 16.3.2 | low | [Next.js has information disclosure in development server's Model Context Protocol endpoint](https://github.com/advisories/GHSA-39w2-rjm5-chcv) |
| next | 16.3.2 | moderate | [Next.js has information disclosure in App Router metadata image routes via dynamicParams bypass](https://github.com/advisories/GHSA-f87g-xv8r-7p7x) |
| next | 16.3.2 | moderate | [Next.js has cache poisoning in SSG/ISR rendering that leads to cross-user content substitution and persistent denial of service](https://github.com/advisories/GHSA-mcj8-r9mp-w47p) |
| next | 16.3.2 | high | [Next.js has Server-Side Request Forgery in Image Optimization](https://github.com/advisories/GHSA-cjq9-62q9-8jv4) |
| sharp | 0.35.4 | high | [sharp : Vulnerability in librsvg dependency CVE-2026-96889](https://github.com/advisories/GHSA-wq5f-xc86-pv6w) |
| source-map-js | 1.2.1 | high | [source-map-js allows event-loop denial of service through indexed source-map section offsets](https://github.com/advisories/GHSA-68fv-2mgg-jv7q) |

## Deployment reachability and next step

The production Docker final stage contains the Go binary and static export; it does not run a Next.js server. The Windows server, image-optimization, next/og, ISR/Draft Mode and development-MCP advisories therefore do not establish exposure through that selected production process. The development environment does run Next.js, and build-time tooling still needs review. Keep development private.

Firebase messaging is loaded on demand; Firestore/gRPC are transitive dependencies, not the Go API transport. Verify bundled/browser and build-tool reachability before classifying each finding. Sharp and source-map processing require their own build/input review.

Upgrade affected pinned packages/transitives to authoritative patched versions in a dedicated dependency change, rerun immutable installation, this audit, all builds and browser acceptance, and refresh byte budgets only with evidence. No blanket overrides, disabled verification or claim of a clean security audit was made in this refinement.
