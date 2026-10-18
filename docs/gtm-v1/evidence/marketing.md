# Marketing implementation evidence

Recorded 2026-10-18 against the local static export. These are fixture and source
review results, not evidence of deployment, customer adoption or production SLOs.

## Focused browser verification

Command, from `web/`:

```sh
PLAYWRIGHT_EXPORT=1 yarn playwright test --config playwright.existing.config.ts marketing.spec.ts perf.spec.ts --output=/tmp/vaghty-gtm-marketing-results
```

Result: **15 passed in 50.3 seconds**. The run served exported assets through
Playwright interception with synthetic API responses; it started no application
server and sent no real bookings, messages, purchases or interest registrations.

Coverage:

- Landing, pricing, help, privacy and terms at 320, 390, 768 and 1280 pixels:
  one main/heading, privacy-link destination and no horizontal overflow.
- A readable, explicitly fictional hero poster and working start link without
  JavaScript; privacy and terms remain marked as unfinished and noindex.
- Anonymous plan selection survives the login return URL without saving interest;
  the selected plan receives focus after authenticated loading.
- Interest requires an explicit click, can be withdrawn, reloads correctly and
  clears between accounts. An uncertain save retries the same key and value.
- Subdomain pricing copy appears only with trusted runtime site capability.
- Demo keyboard tabs, illustrative booking and absence of real booking mutations.
- First-paint checks on landing/root and deferred loading of the offscreen demo.

Lab observations from this run: landing LCP 304 ms / CLS 0.0001; signed-out root
LCP 632 ms / CLS 0. These local interception measurements are not real-user metrics.
Landing exported gzip bytes were JS 144,532; CSS 16,748; HTML 13,265. Moving the
demo stylesheet into its lazy module resolved the landing CSS budget failure
without increasing its budget. At this checkpoint `yarn verify` still reported
unrelated route JavaScript overages; the final verification ledger owns their
resolution and the later broad regression result.

Screenshots are local run artifacts in `/tmp/vaghty-gtm-marketing-results`, including
`marketing-marketing-routes-stay-readable-at-390px/landing-390.png` and the equivalent
320/768/1280 landing and pricing images. Desktop landing, mobile landing and tablet
pricing were visually reviewed for type hierarchy, Fire identity and overflow.

## Broad export regression checkpoint

After the third coordinated build, the full `playwright.existing.config.ts` suite
completed **138 passed, 1 skipped, 1 failed in 4.3 minutes**. Command:

```sh
PLAYWRIGHT_EXPORT=1 yarn playwright test --config playwright.existing.config.ts --output=/tmp/vaghty-gtm-final-results
```

The skipped scenario requires development effect replay, which a static production
export cannot provide. The failure was the newly asserted CRM dialog return focus
after Escape (`client-reports.spec.ts:67`); its source repair was awaiting the next
coordinated build. All other cases passed, including tenant footer links, local QR
decoding, note retry semantics, private aggregate CSV, provider profile naming,
account isolation and booking/payment recovery. This checkpoint is not a clean
final release result; the final verification ledger records the repair replay.
Log: `/tmp/vaghty-gtm-final-browser.log`; screenshots: `/tmp/vaghty-gtm-final-results`.

## Independent security source review

Read-only second review covered `api/internal/publicsite/context.go`,
`api/internal/httpapi/site.go`, booking and money transport changes, public HTML
metadata/context injection, host cookies, payment return persistence and scoped
money reads. It checked exact configured host resolution, sibling Origin rejection,
customer authentication before opaque record lookup, business/customer ownership,
safe alias/unpublished recovery and server-selected payment return origins.

It also covered `identity/client_notes.go`, `shop/client_detail.go`, `shop/reports.go`
and `httpapi/client_reports.go`: purpose-separated note encryption and command
digest; business/client authenticated data; randomized nonces; metadata-only
durable command results/events; owner predicates; note-version locking; signed
actor/client-scoped history cursors; bounded Tehran date cohorts; exact Rial strings;
private JSON no-store and exclusion of bodies/cookies/queries from request logs.

No critical finding was identified within this scope. One functional finding was
reported separately: public-profile footer links were relative on tenant hosts and
needed to point to the platform origin. Relevant integration tests were inspected;
this review did not independently execute a penetration test, production DNS/TLS,
live gateways, deployment configuration or a comprehensive cryptographic audit.

## Release limits

Draft policy/support copy deliberately makes no invented retention, deletion or
response-time commitments. Final approved policies, verified support contacts,
live host/payment/device checks and real barber/customer usability evidence remain
launch gates in [verification.md](../verification.md).
