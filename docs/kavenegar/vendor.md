# Kavenegar capability and integration review

Source: [official REST reference](https://kavenegar.com/rest.html), reviewed 2026-10-21, including general encoding/response rules, every method family, error/status tables and change notes. This is a project applicability inventory, not a replacement API manual. Follow the source for full parameter schemas. All URLs below are paths relative to the documented versioned API; secrets must never appear in evidence or logs.

## Complete feature inventory

| Capability / path | Project use and implementation disposition |
|---|---|
| `utils/getdate` | Optional clock diagnostic. Database clock/NTP remains authoritative for appointments and deadlines. |
| `sms/send` | Same-body sends to one/multiple recipients; local IDs for recovery. Use for homogeneous notification batches. |
| `sms/sendarray` | Different bodies/senders per recipient; POST arrays. Primary campaign batch transport because personal opt-out links differ. |
| `sms/status` | Lightweight delivery inquiry by vendor IDs; scheduled polling and callback confirmation. |
| `sms/statuslocalmessageid` | Recover unknown submissions using original local IDs. Fundamental duplicate prevention after a lost response. |
| `sms/statusbyreceptor` | Operator investigation by destination and time. Not safe automatic matching when several messages share a phone. |
| `sms/select` | Message details and reported cost for known IDs. Restricted reconciliation worker, allowed egress IP. |
| `sms/selectoutbox` | Time-window reconciliation aid; bounded output means it cannot be the sole accounting journal. |
| `sms/latestoutbox` | Operational spot check, not reliable full history. |
| `sms/countoutbox` | Cross-check counts, segments and aggregate cost; separate from per-provider attribution. |
| `sms/cancel` | Vendor-scheduled-send cancellation only. Keep scheduling locally for eligibility/version checks; never promise recall of delivered/submitted SMS. |
| `sms/receive` | Incoming replies, optional opt-out support. Fetch marks messages read; ingest durably and deduplicate. |
| `sms/inboxpaged` | Paged inbound recovery; better for time-bounded catch-up. Reading has side effects; recover read records after an ingest crash. |
| `sms/countinbox` | Inbound completeness/operational checks if inbound support is enabled. |
| `line/blocked/list` | Import line-level suppressions with a durable cursor/overlap. Applies to the shared sender, not just one tenant. |
| `line/blocked/exists` | Batch preflight for line blocks; cache with timestamp and apply local opt-outs immediately. |
| `line/blocked/add` | Restricted operator action for genuine line-wide blocks; not automatic for a tenant-only opt-out. |
| `line/blocked/remove` | Restricted re-consent recovery only where permitted. Never use to bypass recipient/operator blocks. |
| `verify/lookup` | Existing OTP; optional approved transactional templates. Treat lost-response recovery differently because no local-ID argument is documented. |
| `verify/templatelist` | Deployment preflight of approved template names/statuses; snapshot approved versions. |
| `verify/gettemplate` | Verify expected text, approval and fallback settings. |
| `verify/addtemplate` | Operator-controlled setup, versioned and reviewed. Not provider-authored arbitrary templates. |
| `verify/updatetemplate` | Controlled template maintenance; approval drift blocks affected route until validated. |
| `verify/clonetemplate` | Optional staging/version preparation; never copy secrets into application reports. |
| `verify/deletetemplate` | Operator-only cleanup after no active routing references remain. |
| `call/maketts` | Voice capability reviewed; out of initial scope. Adds cost/consent/fallback complexity. No silent voice fallback. |
| `account/info` | Remaining vendor credit in Rial; cached balance and runway monitoring. Does not give exact future message tariffs. |
| `account/config` | Read-only production preflight; operator-managed debug/default sender/logging/low-credit/automatic-resend settings. Never toggle globally from an ordinary send request. |
| `media/upload`, `media/list`, `media/get`, `media/delete` | Reviewed; intended for supported domestic messenger lines, not ordinary SMS. Excluded from booking/campaign v1. |
| Delivery/inbound callback configuration | Line settings support callbacks. Use as hints plus authenticated inquiry until authenticity/retry contract is certified. |
| Sender/type/date/hide/tag/policy/media options | Explicit sender; ordinary SMS type; local scheduling; pre-created operational tags; validated routing policy only. `hide` is not encryption. Media option not used for ordinary SMS. |
| JSON/XML, GET/POST, SDK links | Choose JSON and form POST where supported; SendArray requires POST. No need to adopt a new SDK over the current small Go HTTP adapter. |
| Child-account parameters in template tools | Reviewed; not a need for tenant SMS wallets. Platform uses a shared vendor account and internal tenant attribution. Reseller account administration is linked separately and is not specified by this REST page. |
| Removed postal-code sending/counting | Not an available targeting feature; do not design geographic spam campaigns around removed endpoints. |

## Limits and ambiguities to encode/test

The reference has internal contradictions. Keep a conservative client profile and a vendor-certification record rather than guessing a larger limit.

| Operation | Documented constraints / conservative project setting |
|---|---|
| Send / SendArray | At most 200 recipients. Arrays and local IDs must align. Normal SMS message ceiling 1,800 characters; enforce final rendered size, not just composer body. |
| Status | At most 500 IDs, with a 48-hour inquiry window. Persist evidence locally before expiry. |
| Local-ID status | Intro says 3,000 IDs, error table says 500; use ≤500. Inquiry window 12 hours; internal review cutoff 11 hours from first submission. |
| Select | Main section says 500 IDs; use ≤200 initially because change notes reduce some other page sizes. Requires IP configuration; certify exact retention. |
| Outbox / latest | Main tables mention 500 results, change notes mention 200; request ≤200 where supported. Time queries span ≤1 day; prose says lookback 3 days, change notes 4. Run well inside 3 days. |
| CountOutbox | ≤1-day windows with short lookback. Schedule hourly/daily and store results before expiry. |
| Cancel | Prose says 500, method error says 200; use ≤200. Only scheduled messages are cancellable. |
| Receive / InboxPaged | Receive returns 100 per call; paged inbox 200 with ≤2-day windows. Unread fetch marks rows read. |
| CountInbox | ≤1-day windows, historical lookback described as 60 days. |
| Block list / add / exists / remove | List/add/exists up to 200; remove up to 50. Remove is DELETE with query parameters; special redaction required. |
| Lookup tokens | Ordinary tokens have no spaces; extended token10/token20 allow limited spaces; 100-character bounds. Validate approved slot mapping with long Persian names. No arbitrary free-form template replacement. |
| Templates | Paginated list 200; approval state explicit. Names/text/fallback have validation constraints; fetch current schema rather than inventing numeric enum meanings. |
| TTS | Up to 200 recipients; repeat option is described as currently disabled despite retry prose. Exclude from implementation pending separate requirement. |
| Media | Documented image/video formats, review states, size/duration limits and automatic cleanup after 30 days unused; not an SMS attachment capability. |

Persian rendering follows the project's existing UTF-16 calculation: 70 units for a single segment, otherwise ceil(units/67). Include supplementary characters, ZWNJ and newlines in tests. The source's Latin single-message description conflicts with usual encoding expectations; all current templates include Persian branding, so do not add unverified Latin/GSM optimization. Changing encoding, vendor route or long-token behavior requires handset and cost evidence.

The page does not establish an account-wide requests/second quota, guaranteed callback authentication mechanism, permanent local-ID deduplication lifetime, a pre-send exact-tariff endpoint, or a per-segment discount for SendArray. These remain unknown. Application rate settings and estimates are explicitly proposals.

## Adapter outcome taxonomy

Preserve HTTP status, vendor `return.status`, delivery numeric status and sanitized reason separately. HTTP 200 is not sufficient acceptance evidence. Validate identity/count/shape and bounds before finalizing a recipient.

| Vendor delivery status | Local meaning |
|---|---|
| 1, 2 | Accepted, vendor queued/scheduled; not delivered |
| 4, 5 | Handed to telecom; not handset proof |
| 10 | Delivered |
| 6 | Send failure; preserve actual cost separately |
| 11 | Undelivered; current retail policy remains charged after acceptance |
| 13 | Cancelled/error with documented vendor cost-return behavior; reconcile reversal |
| 14 | Blocked with documented vendor cost-return behavior; suppress future promo, reconcile reversal |
| 100 | Invalid/not found/expired lookup; not proof of nonacceptance |

Error groups for project handling:

- Invalid inputs/method/shape (400/404/405/406/411/412/413/414/415/417/419/422): surface sanitized validation/configuration cause. Only evidence of **no acceptance** permits releasing a send reservation. Interpret method-specific codes; 412 also appears for batch size/cancellation errors.
- Account/key/permission/IP/sender capability (401/403/407/416/426/427/501): pause affected route, alert operator; do not mark every client invalid.
- Vendor busy/failure (402/409), HTTP transport/5xx: preserve uncertainty when a submission may have reached vendor; inquiry before any retry.
- 418 insufficient credit: pause submissions, operator top-up; reconcile existing sends. Confirm explicit rejection before reauthorizing unchanged unsent work.
- 429/451: IP restriction or excess traffic; global backoff and operator alert, not a tight retry loop. Respect HTTP Retry-After if supplied.
- Link/template/token/tag errors (420/424/428/431/432/607): fix approved route/content; never strip consent footer to make ads pass.
- Blocklist-specific 604 and media 800–813: method-specific handling only if those capabilities are introduced; no generic financial interpretation.

## Cost and reconciliation safeguards

Vendor reported cost is observed after submission, not a quote. The project must preserve per-message cost and vendor account context; spend totals alone cannot attribute margin to providers. Retain both gross reported charge and later adjustment evidence.

Outbox endpoints can truncate and lack dependable pagination. Query narrow overlapping time windows with deduplication, cross-check count totals, and flag possible saturation. If even a one-second interval is saturated, do not declare complete reconciliation: use known message IDs and request vendor export/support for unmatched activity. A count/balance difference is an exception, not an automatic ledger repair.

Deployment certification must resolve: actual sender tariffs/operator differences/taxes; cost on rejected/blocked/undelivered sends; reversal timing; response mapping for repeated recipients; accepted duplicate local-ID behavior and lifetime; shared-account rate quota; static egress IP requirements; template permission and token limits; callback origin/auth/retries; block-list scope; outbound/inbound truncation; and `debugmode`/`resendfailed` semantics. Record redacted evidence and effective dates. No production sending is enabled solely on this reference review.
