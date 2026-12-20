# Realtime implementation plan

## RT1 • Freeze v1 and measure it

Read api/internal/httpapi/{notifications,notification_stream,budget}.go, api/runtime_lifecycle.go, api/internal/shop/{notifications,customer_notifications}.go, deploy/production/nginx/{site.conf,proxy.inc}, web/lib/provider-notification-stream.ts and web/components/notifications/runtime.tsx together. Exercise through the proxy as well as direct Go.

Existing GET /v1/{customer|provider}/notifications/stream uses session cookies, exact Origin for WS, Gorilla upgrade, 5 s handshake and write deadlines, 256 byte inbound limit and disconnect on application message. Keep the application channel server-to-client. Preserve SSE comments, invalidate and session-expired events. HTTP ack, mark-read and notification device registration stay distinct. Keep ordinary vs stream budgets and six connections per realm/principal per process. Two replicas can admit more than six in total. Specify whether the product needs a cluster cap before adding distributed leases.

Record session checks, capability checks, revision lookups, pool wait, bytes, live goroutines and disconnect cause independently. The 3 s poll and 15 s heartbeat both wake the loop. At 3,000 active sockets the poll alone schedules roughly 1,000 cycles/s, excluding connects and heartbeat. This is a workload estimate. Count SQL and cache operations per cycle by realm. The 10 minute lifetime can synchronize reconnects. Browser guards currently use 6 s for opening and 40 s after open. Include sleep and wake on a real mobile browser.

## RT2 • Publish committed changes

1. Trace every mutation below through its transaction, including expiry jobs and administrative edits. Identify existing revision bumps and database triggers before adding writes. Map recipient IDs from persisted relationships. Do not accept client-selected topics, user IDs or arbitrary peer subscriptions.
2. First implement a process-local registry keyed by realm and authorized principal, with independent session checks per connection. Share revision reads for identical audiences within a tick. Cancel unused readers. Benchmark against RT1 before adding infrastructure.
3. If horizontal delivery needs it, reuse a transactional jobs primitive only if it supports durable replay and independent retry. Otherwise add a compact outbox with event UUID, realm, internal audience key, topic, version, created/available time, attempts, lease expiry and published time. Unique domain transition key includes recipient and topic. Allocate audience version atomically in the business transaction. No vendor calls or fan-out under the business lock.
4. Claim bounded batches with leased rows and SKIP LOCKED. Commit claims before publishing. Use existing Redis pub/sub as wake-up for all replicas after approval of its capacity. Each replica reads authoritative versions for its local audiences. A single competing consumer cannot reach every socket. Mark published after broker acceptance. Retries with jitter, age alarm, quarantine and replay by event ID. Expire published rows in batches after the agreed diagnostic window. Never delete unprocessed rows on age alone.
5. Subscribe before snapshot, buffer changes, then compare version after snapshot. On reconnect, broker reset, gap or periodic reconciliation force scoped HTTPS refresh. Publication success does not prove browser receipt. Test duplicate, reordered, dropped and rolled-back events. No financial or appointment mutation on socket delivery.
6. Preserve time-based changes. Provider revision includes business version, earliest future held expiry and Tehran day. Customer revision includes Tehran day. Schedule deadline refresh and midnight rollover even with no writes. Keep reconciliation until silence tests pass.

|Transition|Authorized refresh|UX invariant|
|---|---|---|
|Hold, release, reschedule, completion|Owner home, day/range and affected customer's bookings|Revalidate selected slot before submit, retain draft on conflict|
|Custom request, proposal, response, expiry|Assigned business queue and submitting customer detail|Show authoritative state and available actions, no attachment hints|
|Review, reply, moderation|Participant inbox and visible thread|Deleted or hidden target recovers safely|
|Subscription change or business suspension|Current owner's capabilities and workspace|Recheck policy before delivery, close unauthorized streams|
|Public availability or portfolio|Short-lived public HTTP cache plus focus refresh|Never broadcast customer activity to visitors|
|Delivery receipt/read|Same actor inbox and device state|Do not mark read on toast dismissal|

## RT3 • Versioned wire and UI

Keep v1 unchanged. Negotiate an opt-in v2 on the same path using a validated version parameter for WS and SSE. Unknown versions return a documented error before upgrade. Keep tokens out of URLs. Example proposed hint

    {"event":"invalidate","v":2,"topic":"calendar","revision":"48","id":"opaque-event-id"}

Revision here is an audience/topic decimal counter encoded as a string. Never parse v1 composite revisions as counters. Compare with BigInt after bounds checks. Drop duplicates, coalesce one pending refresh per topic, force full read on gaps. Only advance applied revision after successful read of a snapshot carrying that version or newer. Until versioned reads exist treat hints as dirty flags and re-read if invalidated in flight. Unknown topic triggers bounded full refresh. Keep one writer with a bounded queue, replace repeated hints per topic and close slow readers on overflow. Cancel reader, writer and leases on drain.

In web/lib/api/{session-fence,read-cache,visible-refresh}.ts clear only affected actor/business keys. Fence old promises by session generation. On role change close both transports before opening the next one. Preserve temporary branded booking scope. Back off with full jitter capped at 30 s, honor Retry-After on HTTP, avoid reconnect loops on expired sessions. Reconnect to WS after a healthy fallback interval. Display stale time, reconnecting and retry actions in Persian with polite announcements. Never overwrite unsaved forms or replay an offline mutation automatically.

## RT4 • Connectivity and rollback

Use server ping/pong for WS transport liveness, observe SSE write success separately. Proposed 15 s ping and 45 s stale threshold. Track per-connection random lease, expire after 60 s without evidence, aggregate multiple tabs by actor internally. SSE delivery cannot establish user attention. Keep presence private to operations, show aggregate counts only. No public last-seen or location. Verify logout, account change and subscription revocation on every node. Retain the existing auth cadence or faster revocation with fail-closed fallback. Target no later than one existing poll plus measured check latency. Never send queued private data.

Roll out writer-only, shadow comparison, staff pilot, 5%, 25%, all. Compare lost updates, denial behavior, pool wait, reconnects and hint-to-render. Revert client negotiation then publisher independently, keep v1 polling and SSE. A broker outage must leave CRUD and inbox recovery working. See [OWASP WebSocket guidance](https://cheatsheetseries.owasp.org/cheatsheets/WebSocket_Security_Cheat_Sheet.html).
