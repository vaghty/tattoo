# G05 — honor the exact quoted booking default

Source baseline `ef9ac4f74d9d8254ebb36b8adc1d4925d5cdcaf7`.
The original browser fixture selected a valid signed 200,005-Rial
(20,000.5-Toman) full deposit: the only Continue action was disabled and
the optional amount editor was hidden. No real appointment or funds were
involved. The Go booking and offers code derives this exact default when
the request has no explicit amount; existing server rules allow only
whole Toman for an explicit override.

The web review now retains Rial as a string and compares amounts exactly.
A current signed/default fractional amount can proceed without supplying an
explicit override. Leaving review does not send an old quote's amount on a
new time request. A valid authenticated whole-Toman override stays intact
through repricing and the nested hold request; invalid, out-of-range or
fractional explicit overrides never become wire values. A reprice button
passes no click event as the booking start argument. Existing approval,
anonymous-to-authenticated revalidation, hold/idempotency and prices are
not changed.

Full payment for fractional-Rial due is **not part of this verification**:
the independent funding endpoint still applies the existing whole-Toman
validation to wallet/top-up amounts. Preserve that boundary until the
finance owner confirms the exact-wallet/whole-Toman-gateway handling and
tests it against approved fixtures. Do not equate a valid quote or hold
with collected payment.

No API, finance policy, provider, deployment, hosted Actions or merge
changed. The test validates a synthetic booking hold and not a real
payment, confirmation or receipt.

Planning only: [exact-Rial funding test matrix](exact-rial-funding-test-matrix.md). Its new finance cases are not a test execution or policy change.

## Verified candidate

[Commit b28902c](https://github.com/vaghty/barbers/commit/b28902c8ebd42ec10793ea99980df0709e850b04) matched tree `c921f9792ba7b5d0d36acd7c5c09fa31ddb6e149`. Static export, typecheck, API/export-budget checks and 105 unit tests passed. Firefox export fixtures: 22 passed, 0 failures or skips. The exact default case also covers changing the slot before re-review. The authenticated contrast verifies invalid fractional edit rejection, valid whole-Toman repricing with the original start, explicit account confirmation, and the unchanged exact override in the held booking request. Earlier locator and fixture-account-control adjustments are not hidden as product pass results. No real payment was attempted.
