# Wave D provisional independent integration review

**Disposition: HOLD.** Exact overlay provenance passed. Contract omission requires correction; actual full API suite initially red; foreground integration has a separate reported actual reviewer red. This is not a release or deployment certification. No source was edited, CI executed or external service contacted by this reviewer.

## Exact source overlay

- Base: local `integrated-final-candidate`, 1,682 regular source files; parent reports corresponding published Wave C source tree `69663b495fde38d17fb6607f2a623625a2915f27`. This review verified local preimages, not a new remote Git fetch.
- Five input manifests (independently hashed):

| Layer | Paths | SHA-256 |
|---|---:|---|
| paging-final-impl | 5 | cbb9442da50767fb5e64bb8cbe3c53658c88a0bb16e4705e05929aca282edff6 |
| preferences-impl | 6 | 91527f1281d95d96dcfcb26fab37860e1585b4b064fde70a666ac07fa57ecec0 |
| preferences-contract-impl | 4 | 61297c8ab511f503989944cffb5f2802bb89c90a7377de52c5c3d01c9b557f15 |
| security-notice-impl | 9 | 57c49c18b67056b4bc6d58ae0db8bd44ca8f2a35963bceabf9cf7f581f33cd47 |
| foreground-ack-impl | 10 | 7164ca3d8c1218a9dd677bcd1a8683176ca72195db58dc80650296f2e7a183c7 |

- Independently recomputed all 34 pre/post layer Git blob IDs, output SHA-256s/byte counts, all 33 unique assembled postimages, ownership sets, mode 100644 and filesystem permissions. Independently compared bytes of every one of the 1,682 base source files. Exactly 18 changed, 15 new, 1,697 expected source files; all expected exist, no unrelated source changes/deletions. Only generated ignored `web/next-env.d.ts`, `web/.next`, `web/out`, `web/node_modules` excluded from source count.
- Manifest SHA-256 `c1bc901ad9e1bfa685d89781c4e111b0701ab309c98f153d05f11fa10835c164`.
- Sole overlap `api/internal/push/store.go` SHA-256 `7eee797e2a2012a9501cf69b43929b0d875237678e97dc7629a1577ee9d2f572`: compared the security permutation relative to base with combined relative to paging; exact same deleted/added lines and two hunks: expanded comment plus `security.new_session` appended to existing remote deny switch. No paging lines altered. Migration087 adds same kind to existing SQL deny function. Existing denials preserved. New notice uses generic own inbox only, with no external sends enabled.

## Preference contract and route/security inventory

- OpenAPI 161→163 paths and 197→201 operations. All prior path payloads and all prior schemas identical; only six preference schemas added. TypeScript adds six declarations at EOF, preserving every old type. Generated contract check reads `201 implemented operations; 45 planned feature groups`.
- Exact live DTO field names and types checked: five response properties, all required; `schema_version:1`, positive int64 `version`, six boolean push settings, quiet-hours enabled/start/end/`Asia/Tehran`, explicit literal `dispatch_enforced:false`. Wire schema disallows extra properties; request accepts nonempty subset of push/quiet hours, strict HH:MM and no writable timezone. Actual persisted policy additionally rejects equal start/end and `subscriptions:true` for customers; recommended to document these contextual rules because shared TS shape cannot express them.
- Both routes use realm-specific session cookies; PATCH specifically checks single effective Origin, fetch-site guard, valid matching CSRF, exact strong quoted integer If-Match, supported Content-Type, bounded JSON, invalid query and CAS. GET/PATCH return ETag; store-only semantics explicit. No delivery-enforcement claim.
- **Correction needed:** provider GET `/v1/provider/notification-preferences` describes 200/400/401/500 only, but global existing ProviderBoundary (subscription-only mode) rejects unapproved/unpaid with 403 and capability lookup failure with 503. PATCH already describes 403 for Origin/CSRF but also needs provider eligibility description and 503. Recommend provider-specific response additions with existing APIError ref; no authorization code changes and no existing contracts modified. Parent notified immediately. Customer does not traverse provider-specific boundary.
- Route inventory TSV: 245→249 unique body rows (header excluded), sorted, all prior rows retained in order; exactly GET/PATCH for customer/provider added to all 3 existing profiles. Security inventory counts 158→162 private, 88→90 mutations; 4 explicit operation-ID/realm entries added. No assertions removed. Runtime API suite initial failure at old unpaid-provider exact count proves genuine gate.
- Reviewed prospective `wave-d-route-repair/api/internal/httpapi/provider_boundary_test.go` SHA-256 `0443c6f5bc544af779cbeb27bfe7aee13a7654ef45e803bc2ad8fe47b032cac5`: two explicit unpaid provider GET/PATCH preference-route 403 checks, count protected 97→99, forwarded=8 unchanged. Existing exceptions and behavior, prior no-store/403/204/HEAD assertions retained exactly. Good additive test repair, not a relaxation. Requires actual rerun.
- Existing shop/domain test changes preserve exact booking/review/reply scopes, routes, redaction and cross-owner read-state assertions while explicitly adding own generic baseline notice and foreign-distinct IDs. Push test adds security.new_session to the existing denied set; no prior cases removed.

## Local evidence readback, not whole-suite acceptance

- Frontend initial build, generated check and all 29 unchanged route budgets passed (exit 0; `web/budget.log` SHA-256 `236c6e5e2d5de749abe02fd2bf99d3407a4444415148533f43f6abcfc8696331`); 176/176 frontend unit tests passed (unit.log SHA-256 `b7278b512e11831280a4c9bef49af59de30033ff95d34bd972026bb01143d3ae`); generated contract receipt SHA-256 `128e5b23cdfc88e32367fa0201aaf45a2e87ab6d47999b99a4cd12de405ec1cd`. These are provisional initial bytes; not evidence for a later repaired candidate. Browser suite still running at readback. Parent reports separate independent reviewer caught false visible foreground ACK under opaque pointer-events:none overlay; thus frontend HOLD irrespective of earlier passing cases/budgets.
- Initial Go API full race test log contains actual `TestProviderBoundaryRejectsUnpaidOperations` fail + httpapi package fail; the run was unfinished at readback. No aggregate PASS asserted and old red evidence preserved. Root will rerun repaired exact source.
- No production Redis7, database least-privilege runtime, external push/SMS provider, real device, physical browser or staging parity was verified; no merge/deployment certification.

## Follow-up: backend-only corrected source

**Static overlay/contract scope PASS (9.4/10); full integration acceptance still pending actual fresh local suite.**

Independent local check of `wave-d-backend` with manifest SHA-256 `cc0728cc5575c308a0a26107ec9b6b9d40cde04c07cb49cc1d6d5e43584a32d3`: exact set of 24 paths, 13 modified + 11 new, 1,693 complete source files, no unexpected or missing files. All 10 held foreground-only paths reverted exactly to Wave C preimages. Each new Git blob/SHA-256/byte size/mode matched manifest; compared every base source byte and checked complete candidate file set. All 22 unchanged manifest rows remained exact; new provider boundary test matched reviewed additive repair bytes.

Revised `api/openapi.json` SHA-256 `b84e13e2dfd70df98412cc9b691113184a473014e9c64ffd7827b168928c791a`: independent deep-copy reconstruction of expected exact JSON object matched actual, adding only provider GET 403/503, PATCH 403 description clarifying eligibility +503, and two patch schema descriptions (customer subscription prohibition and unequal quiet endpoints). No old route/schema definition changed, no customer operation change, generated TS unchanged. Previous required contract correction resolved. Full fresh API suite must pass to accept beyond static provenance and contract review. Initial red is not discarded.

Initial full API run subsequently ended; independent parser of all 9,190 raw JSON records (SHA-256 `ea2d5757534b4ab0893532f4f8eac76378976183afc6ea4b8448ab5e4244a278`) exactly reproduced 552 primary pass + 1 fail; 2,014 inclusive pass + 1 fail; 20 packages pass, one package fail, two no-test packages. Sole failing test fixture was the known old provider-boundary inventory count. This initial RED remains evidence, not superseded by static correction alone.

## Final fresh backend-only suite admission (9.5/10 scoped)

**PASS for exact corrected 24-path backend source, local isolated integration and generated type contract.** Initial RED remained preserved. Independently parsed all 9,189 raw JSON records from `wave-d-backend-evidence/go-test.jsonl`, SHA-256 `325fa08f69a1556e2636096595c781efb9b6889cc5bd6df6267a0100d0f06c31`, reproducing 553 primary and 2,015 inclusive passes, 21 packages passed + two no-test packages, zero actual test fail/skip. Every one of 2,015 distinct raw `run` test IDs exactly matched terminal PASS IDs. No DATA RACE warning and zero stderr. First and fresh suite have identical top-level inventory and per-top-level child counts. Normalizing only the known randomly generated 23-hex `barber-*`, 26-character `biz_*` IDs within the tenant host test, and 19-digit timestamp suffixes in one push recovery test makes all 2,015 old/new test-ID multisets exactly identical; 1,994 raw names matched directly. Sole stable prior failed test `TestProviderBoundaryRejectsUnpaidOperations` became PASS. No original test omitted. Wrapper/go-test/vet exit0; module verify `all modules verified`.

Independently recomputed all 487 frozen API SHA-256 preimage file hashes against the posttest filesystem; complete source file set exact. Read completed web contract receipt: 201 implemented operations, 45 planned groups, 165/165 original unit cases passed, zero fail/cancel/skip, type/contract/unit aggregate exit0. Redacted scanner classification contains 21 baseline-identical findings; scanner exit1 is preserved. This demonstrates no new finding in the changed source, not a clean global scan or independent runtime credential verification.

Admission is for isolated release source only; foreground ACK and session UI held outside, separate pure optional-preference policy also not included. No hosted CI, staging/production parity, device or vendor operation, main merge or deployment authorized or certified by this review.
