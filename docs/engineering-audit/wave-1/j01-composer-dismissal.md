# J01/G06 — provider media composer dismissal

Baseline: `8959f4b7bfcb1077555d981843aecf4b46182c0e`. [Verified candidate: ef9ac4f](https://github.com/vaghty/barbers/commit/ef9ac4f74d9d8254ebb36b8adc1d4925d5cdcaf7). Work confined to the
provider profile editor and export-only browser tests; no new UX architecture,
dependency, API, payment, plan, pricing or tenant behavior.

## Failure on the pinned build

The new Firefox fixture selected an in-memory PNG and filled a draft caption,
then clicked Close, without invoking Save. It failed the zero-upload
assertion: the intercepted API logged one multipart upload attempt.
The fixture aborted that upload to model an unknown outcome; a prior
component stub separately observed both upload and publish callbacks.
Neither test published real media or touched a vendor.

## Change and expected behavior

Closing the dialog now only considers dismissal: a clean form closes; a
dirty form asks whether to discard. Declining preserves the draft; accepting
discards it without uploading. A backdrop click remains disabled while
dirty/locked. Already-running or unknown submissions cannot be interrupted
by a dismissal, and the same-command retry behavior is unchanged. The
on-screen Save form remains the explicit write path. Existing explicit
avatar selection and delete/restore behaviors are not changed.

## Evidence scope

The regressions exercise the X button, Escape, backdrop and focus restoration
with synthetic API interceptions. Existing retry cases cover the explicit
successful post result plus the same upload/create/delete/avatar identity
after lost responses, not a real vendor, device gesture, or publication.
No application processes, hosted Actions, merge or deployment.

## Local check results

- `yarn build`, `yarn typecheck`, `yarn verify`: each exit 0. Verify
  checked 184 implemented API operations and all 29 static route budgets.
- `yarn test`: 103 passed, no failures or skips.
- `profile-editor.spec.ts` against the fixed Firefox export with fake API:
  four passed, no failures or skips, including the new independent red/green
  regression. A separate exact-diff reviewer confirmed the shared close
  paths in source and the limits of the fixture evidence.
- Expanded fresh Firefox export run (`profile-editor`,
  `provider-profile-redesign`, and `share-kit`): 12 passed, no failures or
  skips. This includes provider profile on two viewport sizes and synthetic
  QR/PDF/Story export checks, not a physical print or installed-app test.
- The local combined checkout wrote Git tree
  `d74c2da488b520ff6ce48cac0a20820e6203a163`. No backend source was changed.
