# Last-known reads on mobile

App-shell code is not login, a private database replica or booking availability. Account previews are display-only projections, independent of the service worker.

| Surface | Shown offline after an eligible read | Excluded |
| --- | --- | --- |
| Provider Today/Calendar | Historic appointment counts and dates, ordinary weekly working hours | Client identities, IDs/details, exceptions/free slots, financials, inferred availability |
| Provider Services/Hours | Previously published non-archived service names/durations and nominal hours | Drafts, archived items, owners, clients, addresses, media |
| Customer Account/Wallet and first request-list page | Count by coarse state in the last observed list; the response and verified profile must identify the same public account | Individual bookings/times, messages, media, receipts, pending payment links and balances |
| Public Discover | First unfiltered public page, max 20 published name/handle cards, active service count, first service's published name/minutes | Searches, visited-profile history, prices, contact details, owner/address, images, credentials |
| Other pages / cold or unknown private actor | Navigation plus an explanation where supported | OTP/profile credentials, PII-rich clients, all private messages and media, money/admin and command bodies |

Private summaries are in RAM only; two view kinds per realm. Maximum proof 15 min and projection 30 min. Proof is bound to the current HTTPS-verified profile, full membership, realm, origin and tenant. Backgrounding locks the proof until same-account HTTPS verification. Logout, 401/403, rotation, account/membership/tenant change or a new non-secret cross-tab fence invalidate it. Concurrent/late results cannot resurrect a revoked/superseded view. Older backends lacking the optional authenticated owner response header still work online; they cannot create customer offline previews. A cold offline session cannot identify a previous account from a cookie or browser storage. Public cards alone can survive restart: 24h max, at most 32,000 text units and schema validation. Disabling storage disables the preview, not live use. No authenticated API response in CacheStorage, localStorage or IndexedDB.

Visible, connected tabs reconcile previously seen reviewed GETs on navigation, focus/reachability, reconnection, a coalesced notification hint, and a 75s timer. Public Discover refreshes its default page every 90s without replacing search results. The service form consumes a newer revision when pristine and uses the existing conflict path for drafts, with no silent write or mutation replay. Hidden/sleeping/terminated processes do not promise continuous background work; HTTPS catches up on return. No stale free time may initiate a booking, deposit or payment.

Use the unit suite `web/tests/offline-views.test.mjs`, 360px static Chromium fixtures in `web/e2e/offline-read.spec.ts`, and the disposable PostgreSQL test `go test -race ./internal/httpapi -run '^TestOfflineListAttestsOnlyOwnPublicCustomerID$' -count=1 -v` with TEST_DATABASE_URL. Frontend fixtures simulate API failure separately from static asset warming; the PWA worker has its own integration cases. Mobile physical devices, origin deployment and long-term storage eviction require separate release checks.
