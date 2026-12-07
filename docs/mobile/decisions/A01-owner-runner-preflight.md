# Vaghty Android — owner decisions and local runner preflight (draft)

**Status:** reversible planning and source/equipment inventory only. A01/G0 remain blocked. No external fetch, environment install, registration, application process, signed build, DNS change, live test, merge, or rollout was done here. Reference: supplied Android plan §1.2–1.3, §14 and §17/A01–A05/R03; source `main` `55fad60e5fd166213747be0413f266515a4f653a`.

## Owner report versus verification

- **Android package/application ID:** owner says no package is registered yet. `com.vaghty.app` is the proposed stable ID, not an accepted or independently verified registration. Confirm final ID and intended store/publisher accounts before permanently selecting signing/update identity. The package ID does not require the matching hostname, and registering a domain does not assign an Android package ID.
- **Website hostname:** owner plans to add `app.vaghty.com` in Cloudflare personally. Treat it as planned, not configured/verified or delegated to engineering. Only after owner configuration and explicit scoped verification, test DNS in/out of Iran, HTTPS certificates, redirect/fallback and service routing; an Android verified App Link also needs the correct package ID, release signing fingerprint association and an allowlisted verified domain/path. Existing apex/tenant and payment callbacks should not change merely because another hostname exists. Never trust a callback or notification as payment proof.
- **Artifact:** desired final deliverable is the APK after final deployment. After A01 acceptance and runner approval, an internal debug APK/hash can prove build reproducibility and assist controlled testing; it is not the final artifact, not release-signed, and not connected to production. Final delivery follows the approved verification, signing and deployment flow: owner-operated signing, clean pinned build, commit/version code and certificate verification, APK SHA-256, provenance and tested upgrade/rollback instructions. The desired delivery sequence does not authorize signing, pilot, deployment or store publication now. Deliver AAB only if a later approved distribution workflow calls for it.

## Actual environment and useful work before a bootstrap

A read-only check shows x86_64 managed environment, OpenJDK 21.0.13.1 **runtime** and `keytool`, Node 24.22.3/Corepack 0.36.0, roughly 2.6 GiB free when checked. No `javac`/`jarsigner`, Android SDK/CLI/emulator/Gradle tools, Android SDK/AVD paths or `/dev/kvm` were observed; only the managed environment surfaced. This is not a suitable Android build lab without a fresh capacity and toolchain check, nor proof that another owner machine does not exist. No device or Iran test access was supplied.

Safe to make progress now: prepare the local runner requirements/verified-cache manifest below; carry the exact-main contract/policy matrix into approval-ready ADR drafts; prepare fictional/synthetic device and endpoint test scenarios and map them to T01–T30 without executing them; leave the account/privacy lease, package, App Link origin and vendor choices explicitly scoped and pending. Keep the existing web/admin/Go build and auth/tenant rules intact. Do not scaffold product code or invoke hosted Actions to bypass the current gate.

| Item | Preflight evidence to collect on a confirmed candidate runner | Decision to carry forward |
|---|---|---|
| Isolation and capacity | `uname -sm`, read-only free disk and scratch ownership checks, cache policy and isolation; full compiler/JDK presence rather than only `java`, optional `/dev/kvm` if emulator is planned | Owner/infra designates an Android-capable environment or approves a bounded, pinned local bootstrap and trust sources; no install performed in A01 triage. |
| Toolchain integrity | Pin compatible Expo/RN/Hermes/React/Node/Yarn/Gradle/JDK/Android SDK/compiler tools at A03 against official sources and checked-in lock/wrapper. Record SDK/ABI/NDK as needed and binary/dependency digests; no floating or arbitrary bootstrap. | After dependency acceptance, build a detached synthetic native spike with locked caches, Gradle debug assemble and lint; record exit, exact versions and APK digest. Repeat from fresh project outputs with preloaded verified dependencies and network disabled; Gradle `--offline` alone does not prevent wrapper downloads. |
| Physical and carrier acceptance | At least one consenting handset and controlled Wi-Fi/mobile-carrier tester in Iran for first scoped independent reachability capture; identify minimum Android/cohort evidence, a low/mid-range handset and non-GMS case for later broader device acceptance. | No real PSP, live SMS or push test without separate approval and vendor-qualified fixtures; no VPN, cloud proxy, emulator or local HTTP can stand in for Iranian cellular reachability. |
| App links and release | Confirm intended stable app ID, host/path authority and signer identity with owner; share FCM service-account key only through approved backend secret handling if relevant, not a dependency for core no-GMS launch. | Allow verified links only after host association and signed-device proof. Keep internal test build, approved pilot, deploy and public release evidence distinct. |

**Unblock next:** confirm final package ID or explicitly retain `com.vaghty.app` as proposed; designate existing runner/verified mirror (or state none yet), name the supported OS/device cohort or a way to measure it, and identify an authorized Iran handset/network test scope. Do not request signing keys or private Firebase credentials in chat.

Read-only preflight: run `python3 docs/mobile/verify-runner.py` from the
candidate runner. It checks executable/file presence and configured disk
headroom, never installs, invokes adb, or starts a service. Exit 2 means
missing prerequisites (as observed in [this environment](../evidence/A03-runner-presence.json)).
Exit 0 means presence only, never SDK compatibility, build success or device
validation. The check's two synthetic unit cases passed. Use
`PYTHONDONTWRITEBYTECODE=1 python3 docs/mobile/test-runner.py` to repeat them.
