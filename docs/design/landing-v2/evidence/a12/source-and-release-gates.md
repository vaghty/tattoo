# A12 · source review and public-release gates

Reviewed pinned landing candidate `a8d17a9f4da61a695cf176873b328886a6529be8`,
tree `34ac11c7311234c3b6ff51492b4c7d2a912ec0cf`, against
`main@55fad60e5fd166213747be0413f266515a4f653a`. This is a source review
with previously completed local fixtures, not a penetration test, legal
review, live authentication, live merchant acceptance or approval to deploy.

| Area | Source and local evidence | What it does not prove |
|---|---|---|
| Guest, owner, customer | `MarketingSession` still checks provider first; customer is checked only after provider resolves anonymous. The candidate changes marketing copy/presentation rather than the session/OTP code. Pending or failed verification is separate from signed out. Public workspace link remains gated by the existing published-workspace and known-origin URL helper. Static fixture covers guest and known provider/customer states, mixed realms, pending/error, renewal and account switching. | Actual production cookies, OTP, device privacy, offline leases and tenant host headers were not exercised. New independent custom subdomain deployments may need a separate link contract; this branch leaves the prior helper unchanged. |
| Login, referrals and money | Guest setup uses an internal `/login/?next=%2Fprovider%2Fsetup%2F`; provider workspace CTA goes to the existing owner root. Pricing uses the existing catalogue. No diff in checkout, OTP, settlement, receipts, auth code, API, route allowlist or deployment. Existing fixtures checked optional referral and synthetic checkout recovery without real charges. | Vandar, receipts on production hosts, fee/amount acceptance and finance approval are outside these tests. |
| Demo and privacy | Sample profile, selection, dates, preview prices and completion are local fixture data/state. Resume, retry and completion do not invoke booking, checkout or payment. The clipboard action copies only the current origin and fixed demo anchor. Existing Playwright tests saw no demo writes. No new remote script/analytics, production setting or dependency. | This does not claim that public landing causes zero requests: the ordinary identity check still uses the first-party session client, and the existing trust badge retains its dedicated third-party image request. |
| Free vs paid | The December 3 [commerce decision](../../../../pro-commerce/README.md) specifies free Basic; existing paid historical obligations remain. Landing describes Basic profile, scheduling, services and customer tools; optional consented promotional SMS is separate. FAQ says zero deposit is allowed, an applicable deposit forms part of the service total, and online payment depends on availability. No fixed Pro price, checkout promise or false testimonial added. | Source does not verify today's production availability or turn on sales; the existing pricing catalogue remains the source of offers. |
| Trust, policies and support | The Enamad destination, image URL, opener protection and referrer-policy attributes are unchanged in the frame; a label remains if the image is unavailable. Help, Privacy and Terms still explicitly say the support route/final procedures or policies are not announced. The existing noindex directives remain. | Trust status and issuer/domain record were not looked up in this run. Owner must verify the live badge and supply an approved public support channel, provider identity and final privacy/use/dispute terms before a public launch. No policy text or contact channel invented. |

## Repeat the immutable-path check

```sh
git diff --exit-code 55fad60e5fd166213747be0413f266515a4f653a \
  a8d17a9f4da61a695cf176873b328886a6529be8 -- \
  api deploy .github web/lib/api web/components/auth web/components/money \
  web/components/booking web/lib/public-site.ts web/lib/safe-next.ts \
  web/lib/provider-marketing-entry.ts web/app/help/page.tsx \
  web/app/privacy/page.tsx web/app/terms/page.tsx web/app/pricing/page.tsx \
  web/app/login/page.tsx web/package.json web/yarn.lock
```

This command returned zero with no changed paths. The source inspection looked
at changes in marketing frame/hero, session actions, the static walkthrough,
lazy demo and associated local controls. Byte equality is scope evidence,
not a proof that no defect exists in those unchanged paths.

The prior run's broader no-egress Firefox suite passed **91/91** with no
skips or retries (2.1 minutes). Its eight-file suite used the exact web
sources/tests now published at the candidate above, and synthetic responses.
Focused short viewports passed 3/3 in each Firefox and WebKit. Build,
typecheck, 99 units and 29 existing export budgets already passed. This
documentation does not turn earlier fixture results into live tests.

**Decision:** scoped review evidence recorded; A12 release acceptance and
A13 remain open. No merge, configuration, migration, hosted CI or rollout.
