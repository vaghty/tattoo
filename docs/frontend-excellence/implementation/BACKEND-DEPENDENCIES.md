# Frontend dependencies

## FE-P07-001 · Manual tattoo scheduling

The current OpenAPI definition for POST /v1/provider/appointments requires ManualBooking.service_id, date and start. Keep catalogue-free tattoo operators on consultation proposals. Calendar access and supported time blocks stay available. A future service-free operation would need an owned client or consultation, Tehran civil date and time, duration, explicit workspace authorization, current entitlement, conflict and availability checks, an idempotency key and an authoritative appointment receipt. A conflict or stale revision must never confirm a slot. No API or schema changes here.

## FE-P12-002 · Measurement

See [the local contract](MEASUREMENT.md). No approved ingestion or retention policy is assumed. The local functions have no production callers.
