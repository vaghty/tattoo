# Cross-lane contracts

Money: integer Rial internally, decimal strings in JSON; 10 Rial per Toman. Exact rational commission at 9000 basis points, half-up whole Toman, cumulative refund adjustments. No subscription or agent money becomes customer/provider wallet credit.

First verified Basic purchase consumes first-sale eligibility even without a referral; refund never resets it. Capture, grant and commission facts require atomic durable integration before qualifying sales. Unknown payment purposes must fail closed. Existing accepted holds preserve their original deadline after entitlement expiry.

Publication = owner intent + readiness + moderation + effective entitlement at database time. Preserve existing obligations separately; expiry must not call manual unpublish.

Agent rights: agent.overview.read, agent.links.read, agent.referrals.read, agent.commissions.read, agent.payouts.read; future scoped agent.links.manage. Scope derives only from authenticated staff principal. Super-admin management rights are separate. No global overview/customer/booking/wallet payload for agents.

Negotiations: immutable current quote revision, explicit full consent, one active checkout/confirmed appointment per request. Reuse appointments occupancy and money provenance. Retry after terminal expiry gets new attempt identity; old funding cannot confirm replacement. Private references never use portfolio storage. Detailed persistence/API schemas remain pending inspection; no frontend may invent them.

Migration registry: 001–041 baseline; existing untracked 042_notification_delivery.sql preserved. 043 reserved for explicit agent role constraint after inspection. Further numbers allocated by root only. Root owns router, OpenAPI, generated contracts and integration changes.
