# CRM and business reports — local evidence

Date: 2026-10-18. Scope: GTM-06 and GTM-07. These are local implementation
checks, not live pilot, device, vendor-payment or production acceptance.

## Implemented contract

- Provider-owned client detail and archived-client history. History is ordered by
  appointment start/id descending, 50 rows per signed, owner/client-scoped cursor.
  Confirmed cancellations remain visible; abandoned checkout holds are excluded.
- One private note per client, up to 2,000 Unicode characters. AES-GCM uses a
  purpose-derived key and business/client authenticated data. A separate
  `note_version` handles concurrent edits without conflicting with contact edits.
  Exact command retries store only a keyed digest and an id/version response;
  note plaintext is absent from durable command responses and domain events.
- Note PATCH requires the explicit `private_note` field, If-Match version,
  Idempotency-Key, provider authentication, exact Origin and CSRF. An explicit
  empty string clears the note. Foreign-owner reads/writes are denied.
- The client record links to a preselected client in the existing calendar
  booking form. It does not commit a new appointment automatically.
- Reports work for an owned, unpublished workspace. Dates are inclusive Tehran
  service-start dates; default is 30 days, presets are 7/30/90, maximum is 366.
  Reads use one repeatable-read snapshot and zero-fill days with no appointments.
- Receipt totals use current collections against completed appointments in that
  service-date cohort. Scheduled value, online/offline receipts and outstanding
  amounts remain separate exact integer Rial strings. Later collection updates
  revise the original service cohort; these totals are not interval cashflow,
  profit, wallet transfers or marketing-attributed revenue.
- Simulated appointments are excluded from every report total, service selection
  and new/returning cohort, and from client visit/receipt summaries. They remain
  explicitly labelled in history. Archived/mixed service names use historical
  appointment snapshots; selections are not counted as additional appointments.
- Daily CSV is generated locally from an explicit aggregate-field allowlist.
  It includes date basis, timezone and generation time, with amounts in Rial;
  it includes no client names, phones, private notes or free-text service names.

## Backend verification

Focused real PostgreSQL race run passed on isolated port 15432:

```sh
TEST_DATABASE_URL='postgres://barbers_test:local-test-only@127.0.0.1:15432/barbers_test?sslmode=disable' go test -p 1 -race -count=1 -timeout 180s ./internal/identity ./internal/shop ./internal/httpapi -run 'Test(ClientNote|PrivateNote|ClientNotes|ClientHistory|ReportRange|BusinessReport|ClientReportsHTTP)'
```

The coordinated full API real-PostgreSQL race suite subsequently passed all
packages, including the final mock-exclusion and late-collection fixtures.
Migration `020_client_private_notes.sql` was applied and was not edited afterward.

Meaningful new coverage:

- `TestClientNoteEncryptionPurposeAndTenantBinding`: randomized encryption,
  business/client binding, incompatible encryption purpose, tampering.
- `TestPrivateNoteValidation`: Unicode bounds, permitted line breaks/tabs,
  rejected invalid UTF-8 and controls.
- `TestClientNotesEncryptionReplayAndOwnership`: ciphertext storage, no private
  command response, exact retry, reused key, stale/concurrent writes, contact
  edits, clear, ownership and nonduplicated domain event.
- `TestClientHistoryPagingArchiveAndScope`: 53-row history, insert between pages,
  no duplicate rows, cancellation, archive, foreign/tampered cursors.
- `TestReportRange`: Tehran day boundary, inclusive limit and invalid dates.
- `TestBusinessReportCohortsExactReceiptsAndIsolation`: independent expected
  arithmetic, day boundaries, zero days, paid cancellation, failed checkout,
  tenant isolation, mock exclusion and new/returning client partition.
- `TestBusinessReportLateCollectionsAndArchivedServiceSnapshots`: mixed service
  snapshots, archived names, one-appointment counts, later receipts and outstanding.
- `TestClientReportsHTTPRealSessionsAndBoundaries`: real provider/customer
  sessions, foreign ownership, Origin/CSRF, strict note body/version, replay,
  stale response, duplicate query parameters and no-store responses.

## Frontend verification

`yarn typecheck` passed after the final focus fix. The CSV unit test passed with
an amount above JavaScript's safe integer boundary (`9007199254740993`), exact
output bytes, BOM/CRLF and exclusion of extra contact/note/service properties.

Three browser scenarios passed against the shared static export before the final
CSV/focus assertions: lost-response note retry with the same command, paged and
archived history/error recovery, and 320px report/date/error recovery. Local and
session storage contained no private note text. Screenshots at 390px and 320px
were inspected for readable RTL layout and horizontal overflow.

A subsequent keyboard assertion reproduced that Escape closed the dialog
without restoring focus. `ClientDetail` now captures its opener and explicitly
restores focus when closing. The final browser replay against build4 is owned by
the release-check agent and remains pending in this evidence file until its
result is recorded; it includes that focus assertion and the CSV download.

Screenshot artifacts from the earlier passing export:

- `/tmp/vaghty-gtm-crm-results/client-reports-private-not-1c7cd-and-and-history-stays-paged/client-detail-390.png`
- `/tmp/vaghty-gtm-crm-results/client-reports-reports-exp-07717--and-recover-errors-at320px/reports-320.png`
- Initial dialog view: `/tmp/vaghty-gtm-crm-focus-results/client-reports-private-not-1c7cd-and-and-history-stays-paged/client-detail-top-390.png`

No frontend/backend server was started and no real customer records, messages or
external vendor operations were created by these checks.
