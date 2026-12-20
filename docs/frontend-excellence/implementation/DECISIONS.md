# Decisions
The current founder policy supersedes older free-plan and deposit copy. Preserve historical read and recovery paths until each API boundary is checked. Subscription entitlement remains server-owned. Reuse the existing calendar request list for tattoo businesses. Never infer payment success from query parameters.

## Studio calendar
The Go shop Book input and TypeScript ManualBooking require service_id. Studio operators cannot supply a fabricated service. Use consultation proposals for scheduling. Direct manual studio creation remains BLOCKED_EXTERNAL under P07-001. A future authenticated provider command would need a workspace-scoped client or new contact, date, start, duration, summary and idempotency key. Require active entitlement and validate workspace access, client ownership, duration, conflicts and hours. Return the authoritative appointment and version, reject invalid fields, forbidden access and conflicting slots, and support reconciliation by command identity after timeout.

## Build dependencies
Yarn 4.18.0 why -R semver traces 7.8.5 through Playwright 1.62.1, optional macOS fsevents and node-gyp 13.0.2. Next 16.5.0 uses sharp 0.35.6 and already resolves 7.8.6. No evidence that this optional tooling dependency enters the browser. The separate lockfile change deduplicates the compatible ^7.3.5 range onto 7.8.6. Revert the isolated lockfile commit if macOS tooling fails. tw-animate-css 1.4.0 is a direct globals.css import. Its deprecation requires separate evaluation of generated motion and reduced-motion behavior before replacement. The lockfile candidate emitted identical CSS.

## V3 draft ownership

The mounted setup editor holds its base revision separately from live session updates. The revision owns both the tab draft and If-Match. Only a newer response for the same workspace can unlock conflict recovery. A stale or failed read allows another GET. Explicit reapplication compares each locally changed top-level field against the base. Arrays are indivisible. A conflicting field blocks reapplication. A service has to match its original ID and content, with its index resolved against the new list. Publication status comes from the latest workspace. An acknowledged username-only revision can advance an unchanged base without raising a false conflict. Review text stays in memory. A cancelled navigation retains it.
