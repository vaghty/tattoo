# Frontend rendering and loading audit

MVP changes preserve the static export, Persian/RTL visual language, and separate provider/customer session gates. No protected API responses are stored in service-worker caches or persisted by these UI changes.

| Surface | Finding | Implemented change |
| --- | --- | --- |
| Landing and signed-out home | Interactive demo imports animation, dialogs, and mock booking logic before the visitor reaches it | Small viewport observer imports the demo within 200px of visibility; 650px placeholder reserves the demonstration area. Static marketing copy remains server-rendered. |
| Public business | Imported the provider shell merely for date formatting; Discover shared the same module and its auth-bearing app shell | Framework-free shared date formatters, separate Discover component. No profile/session reads added to the public page. |
| Public profile media | Native images lacked decoding hints; stories downloaded eagerly | Avatar dimensions; asynchronous decoding and lazy story/grid images. Existing square image layout reserves grid space. Media request legitimately depends on resolved business ID, so that dependency remains sequential. |
| Discover | Text-only initial wait | Accessible list skeleton; existing results remain during subsequent fetches. |
| Provider routes (home, calendar, clients, profile, setup, services, hours) | Authentication/workspace gate had text-only initial loading | Shared geometry skeleton in the existing privacy gate. Authenticated content still hides during session revalidation. Setup/services/hours continue to use their existing draft/version state; no global draft cache. |
| Provider calendar | Every same-date refresh erased both calendar and statistics | Retain same-date data until successful replacement. Changing date clears old data, and errors stay visible. Existing request generation guard rejects older responses. |
| Provider profile and clients | Text-only content waits | First-load media/list skeleton; loaded content stays present during subsequent refreshes. |
| Account and customer checkout | Text-only waits during protected data reads | Form skeletons respecting current session gates; receipt/customer privacy guards remain intact. |
| Login | Small synchronous form, countdown and explicit mutation pending text | Existing state retained: skeletons are for data geometry, not replacements for usable OTP controls. |
| Home realtime | Bursts of invalidations caused repeated refetches; every live poll also refetched notification history | Coalesce invalidations for 150ms. Retain bounded single-flight plus one queued refresh. While SSE is live, 30-second clock/stat refresh reads home only; inbox follows invalidations. Poll fallback continues refreshing both and reconnect triggers recovery. Hidden/offline pages do not poll. |
| Notification inbox | First-load text and repeated invalidation refresh | Shared accessible skeleton; prior inbox data remains while fetching; home scheduler reduces unrelated history fetches. |

Skeletons expose one polite status and `aria-busy`, hide decorative bars from assistive technology, animate opacity only, and disable animation under reduced-motion preferences. No invented appointment/stat values appear while loading.

Shared Tehran date/time formatter instances avoid rebuilding ICU formatters for every appointment render. Money behavior was intentionally preserved in the shared extraction.

## Validation

`yarn --cwd web typecheck` passes. Added browser checks in `web/e2e/home.spec.ts` verify invalidation burst coalescing, retained totals during slow refresh, loading geometry, reduced motion, and transition from protected skeleton to authenticated home. Run browser tests against the final export with `PLAYWRIGHT_EXPORT=1` and the existing-server config; no application server is needed for that mode.

Real device/network performance remains dependent on production media sizes, actual payloads, and traffic. This change does not claim a measured Core Web Vitals improvement or a new capacity number. Capture production p75 LCP/INP/CLS before expanding scope to image derivatives, virtualization, or additional client cache libraries.
