# Provider contacts and private client records

Implemented 2026-10-21 in the current workspace. The client list is a provider's
private address book; a customer does not need a Vaghty account to appear in it.

## Provider flow

Open **مشتری‌ها → وارد کردن مخاطب‌ها**. Choose phone contacts where the browser
supports the native picker, or import a UTF-8 CSV/vCard (`.vcf`) export. The
picker shares only contacts explicitly selected by the provider and is available
in supported secure, top-level browser contexts; see the
[browser capability reference](https://developer.chrome.com/docs/capabilities/web-apis/contact-picker).
The file option also works when direct selection is unavailable, including
desktop and iPhone workflows. Actual address-book UI remains device-dependent.

Before saving, review the ready names/numbers, exclude individual contacts or
select all, and inspect invalid rows. No data is uploaded during this preview.
Files are limited to 5 MiB and 10,000 contacts/mobile numbers per import; larger
address books can be split. Preview lists paginate 50 rows. Iranian mobile
numbers are normalized, including Persian/Arabic digits and `0098` variants.
Each different mobile number becomes one client. Entries without names use
their normalized number so they can be renamed later. Unsupported/invalid
numbers or details have visible reasons; source files are never silently cut off.

CSV supports the downloadable template, common Google Contacts headers, Persian
headers, comma/semicolon/tab separators and quoted multiline fields. vCard
supports names, multiple mobile numbers, email, organization, address, birthday,
notes/description, folded lines and UTF-8 quoted-printable text. Contact photos
and unknown properties are ignored. Birthdays must be complete Gregorian dates
(`YYYY-MM-DD`, or compact vCard dates); partial/invalid dates require correction.

Imports **preserve** existing normalized numbers, names, details, private notes,
archival state and SMS consent. Import is insert-only: reimporting a file cannot
replace a provider's carefully chosen aliases. No user account, OTP, SMS or
marketing consent is created. Archived matches stay archived.

Each request has at most 100 contacts and less than 64 KiB JSON. Requests run
sequentially with visible progress. Pause stops after the current committed
batch. Network uncertainty retains the exact batch and idempotency key; the
provider resolves it before continuing. Completed batches survive closing or
refreshing. A new import of the source safely skips existing numbers, while the
in-memory preview and unsubmitted work do not survive a refresh.

## Client details popup

**پرونده → ویرایش مشخصات** edits the provider's own name/alias, primary mobile,
alternate phone, email, company/workplace, address, birthday and description.
It does not edit a customer account or another provider's contact. If that person
later registers and books with the same number, the booking reuses this contact
and preserves its alias and details. Changing the CRM phone does not change a
customer login; later bookings match the number currently stored in the CRM.

The popup retains an independent private note, paginated appointment history,
last/next visit and exact recorded receipt totals. Its activity timeline shows
the latest 50 record changes, including imports, contact edits, notes and archive
actions, with an explicit truncation label. History records action/time rather
than retaining old private content. Old contacts have unknown creation times;
the migration does not invent historical timestamps.

Contact and note edits have separate version checks. A contact save preserves an
unsaved note and its original version, so another writer cannot be silently
overwritten. Unknown writes retain their original command; stale edits remain
visible until the provider explicitly reloads or revises them.

## API, storage and rollout

- `POST /v1/provider/clients/import`: `{contacts: [{name, phone, profile}]}`;
  per-row `created`, `existing`, `duplicate` or `invalid`, counts and resource IDs.
- `PATCH /v1/provider/clients/{id}/contact`: `{name, phone, profile}`;
  `If-Match` is the client version. An explicit profile object is required.
- Existing `GET /v1/provider/clients/{id}` additionally returns the encrypted
  profile's authorized plaintext, creation/update dates and recent activity.
- All mutations require provider authentication, exact Origin, CSRF and an
  idempotency key. Scope comes from the session, never supplied business IDs.
- Migration **034_client_contacts.sql** adds encrypted profile storage and
  timestamps plus a scoped activity index. Apply it before deploying this API.
  Existing migration bytes are unchanged. Earlier API builds can ignore these
  additive columns; rollback does not require dropping private data.
- Profile encryption has a distinct key purpose and business/client binding.
  Preserve the existing authentication encryption key with backups. Command
  responses and activity rows omit private content. Imports and profile details
  never enter browser localStorage, sessionStorage, service-worker caches or logs.
- OpenAPI/generated TypeScript include both new operations. The security matrix
  includes them in the provider authentication, Origin and CSRF gates.

## Verification

Real isolated PostgreSQL: full serial backend race suite and `go vet ./...`
passed at the contact implementation baseline. Subsequent shared migration 035
changes caused the checksum guard to reject a later check; no checksum was
rewritten. The later registration/booking regression passed against a fresh,
temporary schema containing the current migrations, then removed its own schema. Covers encrypted storage, foreign-owner denial, stale/concurrent edits,
normalized duplicate imports, replay without duplicate events, archived matches,
100-contact concurrency, pagination, no account/consent creation, HTTP Origin/CSRF,
unknown fields, payload bounds and fresh migration installation/replay.

Final local frontend checks passed:

- `yarn typecheck` and `yarn build` (production static export).
- `yarn test`: all 12 test files, including CSV/vCard parsing, UTF-8 batch bounds
  and the literal `=`/quoted-printable vCard regression.
- `yarn verify`: generated contract, all 25 routes and original performance
  budgets. Client import/editor remain lazy. Shared client CSS avoids an extra
  global loader entry; discovery keeps canonical username links and relies on
  the existing button loading/disposal behavior without duplicate work.
- `PLAYWRIGHT_EXPORT=1 yarn playwright test --config playwright.existing.config.ts
  contact-import.spec.ts client-reports.spec.ts client-search.spec.ts`: 14 passed.
  Covers large CSV imports, native-picker selection, vCard fallback, unknown
  import/contact recovery, provider renaming, unsaved-note preservation, version
  conflicts and 320/390px layouts. These fixtures do not certify a physical
  handset's picker.

Backend commands: `TEST_DATABASE_URL=<isolated test DSN> go test -race -p 1 ./...
-count=1` passed at the baseline described above; the later linked-registration
regression ran with `-race` in a fresh temporary schema. `go vet ./...` and the
updated private-route inventory check also passed. One parallel migration check
initially timed out waiting for the fixture; the serial full run passed. Browser
launch required running outside the sandbox; every browser run remained an
export fixture and launched no application server.

No app servers, live messages, payments or deployments were started for this task.
