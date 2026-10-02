# PWA notification adapter

The provider home inbox is the source of truth. Its authenticated fetch/realtime
connection works without browser permission. Device delivery is optional and never
requests permission on page load. This MVP does not send to Firebase or include
service-account credentials.

## Development

Build/run the frontend with `NEXT_PUBLIC_PUSH_MODE=mock` (the default for Next
development). The backend must enable its development notification mock. In the
home notification center:

1. Open **اعلان این دستگاه** and activate the mock device registration.
2. **آزمایش اعلان داخل برنامه** creates one durable inbox notification; every
   active provider home session receives it through the normal refresh channel.
   The returned device count represents registered sessions, not a claim of actual
   Firebase delivery. In-app reception also works without registering a device.
3. **آزمایش اعلان دستگاه** optionally asks for OS permission and shows one local
   service-worker notification. This is only a local display test, not a network
   push or a test of background delivery to another device.
4. Disable registration for this installation independently of other devices.

Production builds default to `NEXT_PUBLIC_PUSH_MODE=off`. The inbox continues to
work. Public Next configuration is compiled into the build; rebuild after changes.

## Firebase registration readiness

Set these public build variables to values from a dedicated Firebase web app:

```
NEXT_PUBLIC_PUSH_MODE=firebase
NEXT_PUBLIC_FIREBASE_API_KEY=...
NEXT_PUBLIC_FIREBASE_PROJECT_ID=...
NEXT_PUBLIC_FIREBASE_MESSAGING_SENDER_ID=...
NEXT_PUBLIC_FIREBASE_APP_ID=...
NEXT_PUBLIC_FIREBASE_VAPID_KEY=...
```

Use the public Web Push certificate key, never a private key. Enable the Firebase
Cloud Messaging registration API for the project. HTTPS is required except local
development on localhost. On supported iPhones, install the PWA to the home screen
and open that installed application before opting in. Unsupported or blocked
permissions leave in-app notifications available.

The SDK is loaded only when Firebase registration is requested or an already
registered device renews its token. `getToken` receives the existing `/sw.js`
registration. No second worker or Firebase automatic notification handler is
installed; the existing worker handles raw push events and displays exactly one
generic notification, including when a window is visible. This honors WebKit's
`userVisibleOnly` contract; actual push must always show a notification. Foreground
messages also invalidate the authenticated inbox. Normal in-app realtime events
do not trigger OS notifications. Client tokens are submitted through
the provider-authenticated, CSRF-protected device API and are never written to
application localStorage (Firebase manages its own browser token storage).

Worker installation calls `skipWaiting()` after caching the static offline page,
and activation claims open clients. This prevents an older offline-only worker
from keeping the new notification handlers waiting until every tab closes. It is
safe for this worker because it does not cache versioned application assets or
private/API responses; no old/new application asset set can be mixed.

For the later server sender, send only an opaque inbox hint with an optional
`data.path` such as `/provider/calendar/?date=2026-10-02&appointment=apt_example`; retrieve all private
content through the authenticated API. The worker restricts clicks to known local
provider pages, strips arbitrary query parameters, focuses an existing window or
opens the app, and lets the regular provider gate authenticate. Lock-screen copy
does not expose customer names, appointment details, or money.

Future delivery requires an authenticated server FCM adapter, delivery retries,
invalid-token cleanup, and active-session authorization before fanout. Customer
realm/device support must use separate customer routes and authorization. These
are intentionally not represented as live delivery in this MVP.

References: [Firebase web setup](https://firebase.google.com/docs/cloud-messaging/web/get-started)
and [Firebase web receive behavior](https://firebase.google.com/docs/cloud-messaging/web/receive-messages).
WebKit's [Web Push requirements](https://webkit.org/blog/12945/meet-web-push/)
require a visible notification for every actual push event.

Validation: `node --test web/tests/push-worker.test.mjs` verifies generic background
content, one foreground display, and safe click destinations without sending a
real push.
