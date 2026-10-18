# Public discovery and privacy defaults

Go serves publication-aware `/robots.txt` and `/sitemap.xml`. The platform sitemap
index includes a small public marketing map and paginated published profile maps.
Each profile page holds at most 1,000 URLs; the index fails explicitly above 100,000
apex-canonical profiles rather than silently omitting results. Queries have 2-second
deadlines. Responses are no-store so publication changes are checked afresh.
That guard is an engineering bound, not a tested production capacity claim.

Sitemaps are host scoped, following the [Sitemaps protocol](https://www.sitemaps.org/protocol.html).
With tenant sites enabled, a DNS-safe business advertises a one-page canonical
sitemap on its own host. It is excluded from the apex profile map. Legacy names
that cannot be tenant hosts stay in the apex map. Retained tenant aliases redirect
their sitemap to the current tenant, or to the apex sitemap for a legacy canonical
name. Unpublished tenant profiles have no sitemap and robots disallows crawling.
Unknown hosts remain subject to the tenant boundary. No forwarded Host, query,
owner/customer contact or private record is placed in XML.

Private auth/provider/account/wallet/payment/booking/unsubscribe pages and the
generic business shell carry noindex/nofollow. Go replaces the latter with indexable
metadata only for a published, resolved public profile. Draft policies are noindex.
Robots allows public-page crawling so crawlers can read those noindex directives;
robots and noindex never replace actual authorization.

The former profile-view API is retained as 204/no-store for old clients. It does
not create identifiers or write measurements, and expires an old visitor cookie
if present. The public profile makes no automatic tracking request. Existing
historical rows remain; deletion requires the separate privacy lifecycle policy.
The approved optional collector/attribution contract still lives in V1-28; V1-29
implementation and V1-27 real-data activation decisions remain outstanding.

Before public acquisition: check raw HTTPS canonical/OG/sitemap responses on the
actual hosts, verify the owned domain property, and submit the appropriate
host-specific sitemap where authorized. Do not claim indexing or search ranking
from local tests. Keep draft policy pages out until their content is approved.
