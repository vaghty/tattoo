# I04 — preserve server-shaped booking notification click

Baseline `b28902c8ebd42ec10793ea99980df0709e850b04`. Backend notification
rows already supply `/booking/?realm=customer|provider&id=apt_...`.
The browser service worker did not recognize that path and opened `/`
instead. A local worker fixture reproduced the ordinary producer shape
for each independent realm. No live push provider or credentials were used.

The worker now permits that specific same-origin receipt path with exactly
one supported realm and one valid appointment ID. It discards unrelated
query fields and fragments, falls back for unsupported or incomplete receipt
inputs, and retains existing provider-calendar navigation behavior. This is
a navigation hint only. The destination still requires the correct session
and resource authorization. No booking details are added to the notification
banner or locked-screen body, and no server push settings were changed.

[Verified commit 1c9d4f2](https://github.com/vaghty/barbers/commit/1c9d4f233d424a832149d675575bc6d18383da48):
tree `714263371d6487068f60d36c943e57a3758d26d4`. Two new Firefox-independent
worker unit scenarios failed on the pinned original callback and passed on
the change. The full web unit suite passed 107 tests, no failures or skips;
production static export, typecheck and verify passed. No FCM service was
contacted and delivery remains unverified. The older routing limitation in
the disabled preflight no longer applies to this isolated candidate.
