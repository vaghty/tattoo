# A01 owner decision record — package, hostname and APK

Recorded 2026-12-06. The owner reports this app has not been registered in an
Android storefront. That is not independent confirmation that the proposed
application ID `com.vaghty.app` is available. It remains a candidate; no account
registration or signing credentials were requested.

The owner will add `app.vaghty.com` in Cloudflare personally. This is a separate
hostname from the Android application ID. The current source reserves `app`
against tenant claims (`api/internal/publicsite/context.go`), and the reviewed
production template does not name it as a dedicated host
(`deploy/production/nginx/site.conf`). DNS alone does not establish a working
HTTPS origin or App Links. Do not assign the mobile API to this hostname or
amend canonical tenant URLs until the routing/certificate/role design is accepted
and verified. Any future [Android App Links association](https://developer.android.com/training/app-links/about)
must be served for the approved host and match the accepted package ID and
certificate fingerprint. Do not commit dummy signing fingerprints as readiness
or expose a key to associate a link.

Preferred delivery is an APK after the final deployment. Recommend an
**internal test APK first**, with a separate nonproduction application identity
where needed, to verify installation, account isolation, and actual Iran-based
device reachability without requiring or authorizing production deploy. Final
APK requires accepted isolated native builds, target devices, signed artifact
provenance and approved signing; no owner credentials, registration, Cloudflare
change, build, merge or deployment was performed by this checkpoint.

Still needed: accessible build runner with pinned Android tooling, physical
test handset(s) and approved Wi-Fi/cellular operator path, independent package
availability checked by the owner at registration, and private offline
data/retention approval. A01/G0 remain blocked; the owner answer is recorded,
not substituted for measured evidence.
