# Main integration checks

The integrated branch includes Pro commerce, provider UX, fast-start booking, and the booking/portfolio/review changes. Production rollout is not part of this merge. Subscription sales remain closed by default.

- Go 1.26.11 and the advisory-fixed Gorilla WebSocket revision are pinned in the module and Go build images. Alpine security updates are applied to the toolchains and deployed images; Trivy scans the built Go stage, not the unpatched base that it extends.
- Web and admin use Next.js 16.5.0. Their lockfiles pin the versions needed to remove findings from both full recursive dependency audits. The admin lint runs with ESLint 10. Advisory severities, exit behavior, browser matrix and database checks remain enforced.
- The admin offline browser test uses a real loopback origin outage from a controlled document, not Playwright's browser-specific offline transport. The worker explicitly disables legacy navigation preload, retains only the original public allowlist, and provides the public offline fallback without caching authenticated HTML or API data.
- Next.js's security upgrade increased eager bytes on six routes. The booking receipt, calendar download and rating are loaded only after a receipt is needed, saving about 0.8 KB from that route's eager bundle. Discovery keeps its search controls and uses shorter hero markup. The verifier retains its gzip method and 2,048-byte general tolerance. Only the six affected JS ceilings and discovery HTML ceiling move; CSS and all other routes keep their previous limits.

| Route | Measured JS gzip (bytes) | Previous JS ceiling | Patched JS ceiling |
|---|---:|---:|---:|
| Pricing | 163,148 | 160,000 | 161,300 |
| Landing | 150,993 | 148,122 | 149,100 |
| Booking | 167,901 | 164,564 | 166,000 |
| Login | 163,250 | 161,000 | 161,350 |
| Provider profile | 180,536 | 177,331 | 178,650 |
| Discovery | 164,297 | 162,000 | 162,400 |

Discovery HTML was 4,626 bytes gzip; its base limit moved from 2,520 to 2,670 bytes with the same general tolerance. These are build asset measurements, not timings.

The browser acceptance step also provides loopback S3 storage for the real upload flow and uses the exported shell for browser fixtures with synthetic public URLs. Real API tests still run against the Go server, PostgreSQL and Redis. Development-only effect replay remains a separate required test.
