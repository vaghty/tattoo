# Backend implementation ledger

Roadmap [e2aa5bd](https://github.com/vaghty/tattoo/tree/e2aa5bd98934c40aa4045aca24c7e0a1f7ab9704/docs/backend-enhancement). Base 07b270776ca85bbf6bf06a1c0fab0e52cb042859. Code 9f5bf9971c232738ba14a3681b7e3bb9f4582586.

|Task|Progress|Evidence and outstanding gates|
|---|---|---|
|A00|Partial|Go 1.26.11, PostgreSQL 17.12 loopback, disposable Moto S3 fixture. Go vet and ordinary Go test passed. Before readiness optimization 441 top-level PostgreSQL tests passed and two required S3. Both media tests subsequently passed with Moto. Full race summary lost on workspace cleanup. Rerun CI before integration.|
|A01/A02|Partial|Seven admin operations documented. Go ServeMux matched 237 explicit non-probe operations. Subscription-only regression guards against customer finance registration. Need reverse manifest and full per-role response checks.|
|A03/A07|Partial|One snapshot query replaces 79 checksum reads. Only embedded digests cached. Isolated 100 paired samples recorded p95 0.430 ms vs 6.954 ms for a local file-based legacy approximation. No production extrapolation. Verify latest readiness regression in CI and rehearse paired restore.|
|A05/A06|Partial|Always-sampled test recorder independent of environment. WS and SSE active, checks, hints and closure counters. Heartbeat no longer triggers another check. Synthetic real socket delivered comment and reply hints in about three seconds each. No claim of sub-two-second latency.|
|A07|Partial|Four Grafana panels and internal stream closure warning. promtool 2.53.3 checked 13 rules and passed suite with local rule path. Verify OTLP metric translation and receiver in staging.|
|A11|Partial|Booking registration owns private detail and calendar download routes. Admin routing isolated for contract tests.|

## Next execution

Run CI with isolated fixtures and inspect skips. Compare both API specifications in both directions with generated route manifests for each mode. Verify business and customer policy fixtures and paired restore before advancing A04 and A08. Do not enable customer payments. No production changes made.

For repeated internal errors group closures by realm, transport and reason. Check session service, subscription capability lookup and PostgreSQL pool first. Session expiration and client disconnects do not count toward this alarm. Revert monitoring separately from Go changes. No schema rollback needed.

## Follow-up verification at 6c5363a6d2d5ae3390de442daa972c7ac891219f

Merged dev 7faab470b95afcd1a8b2f18ec90660dc3c9735bf. This entry supersedes the earlier missing local race summary. Verified 435 api files against the Git tree. Go 1.26.11, PostgreSQL 17.12 loopback, disposable Moto S3 and ffmpeg. go vet ./... passed. go test -race -count=1 -p 2 -json ./... passed 445 top-level tests. After adding final policy checks reran ./internal/httpapi with the same flags and fresh fixtures, 56 passed. Replacing the earlier package results yields 446 top-level tests, 1727 including subtests, zero skips or failures. Readiness regression passed. Hosted workflow 50670349887 had no recorded steps and missing logs. Root cause unknown.

A01 bidirectional registration comparison covers 237 explicit operations outside the two main probes. Run go test ./internal/httpapi -run TestRouteProfiles -v and review testdata/route_profiles.tsv before accepting intentional changes. Synthetic mode counts overlap across profiles. Scheduling 144, subscription 151, full 184, admin 53. A02 tested 158 non-auth customer/provider routes with no cookie and with the opposite realm cookie. All returned 401. These checks do not prove ownership for valid sessions. Next cover valid cross-business records, row scopes, response schemas and paired restore. Keep production unchanged.
