# Frontend loading and state conventions

The shared layer is CSS-only and uses the existing Fire palette, Persian RTL,
44px controls and local fonts. There is no canvas loader or animation dependency.
Existing `next/dynamic` boundaries still defer the calendar, date/time popovers,
service/hours editors, push settings and landing demo. Do not defer basic text,
labels or primary navigation.

## Components

```tsx
import { Loading, LoadingPanel, LoadingLayer } from '@/components/ui/loading';
import { Skeleton } from '@/components/ui/skeleton';

<Loading label="در حال ذخیره…" size="sm" layout="inline" align="start" />
<LoadingPanel label="در حال آماده‌کردن تقویم…" minHeight={320} />
<Skeleton variant="list" rows={3} minHeight={260} />
<LoadingLayer pending={refreshing} position="top">
  <ClientList items={items} />
</LoadingLayer>
<Button loading={saving} disabled={invalid}>ذخیره</Button>
```

- `Loading`: `size` sm/md/lg (16/24/32px), `layout` inline/stack,
  `align` start/center/end, `label`, `hideLabel`, `className`.
- `LoadingPanel`: the same options plus `minHeight` for stable lazy content.
- `LoadingLayer`: preserves children during refresh; top/center/bottom positioning,
  custom label/class, optional `blocking`. Blocking makes underlying content inert.
  Prefer a local layer; do not put an application-wide overlay over every fetch.
- `Skeleton`: list/profile/form/grid, 1–12 rows, custom class and minimum height.
- `Button`: use `loading` on actual action buttons. `asChild` is for navigation;
  it retains its single link child, so do not use it as a loading command button.
- `RequestState`: pending, error, explicit retry callback. Displays conflict and
  rate-limit guidance, honors numeric Retry-After on its retry button, and exposes
  the server request ID for support. It does not repeat mutations automatically.
- Next's provider-route loading fallback and route error boundary recover failed
  navigation/lazy chunks. Public landing remains server rendered without JavaScript.

## State rules

1. Unknown identity: neutral `SessionLoading`, no private navigation or cached data.
2. First read: geometry-matched skeleton. No empty-state claim before success.
3. Refresh: retain the existing list, mark the content region busy, show local status.
4. Empty success: explain what is missing with one next action. Filtered-empty and
   no-records are distinct states.
5. Save: disable repeat submission, keep input values, show an inline indicator.
6. Known offline: explain that nothing was sent; keep the form editable for retry.
7. Lost response after sending: keep the exact command body/key/version. Freeze
   edits until that command's outcome is checked; never create a new intent silently.
8. Version conflict: retain the draft and offer a fresh read/comparison; no blind overwrite.
9. Session change/logout: discard private caches and late responses. Hidden tabs
   conceal protected portals while retaining same-session drafts in memory.
10. Reconnect: revalidate identity and workspace; refresh calendar on worker events,
    realtime invalidations, return to the tab, and every 30 seconds while online.

Client-list reads cancel superseded requests, deduplicate pagination and ignore
late results. The customer editor guards both page navigation and dialog dismissal.
Other forms retain their existing guards; see the MVP report for remaining gaps.

## Accessibility and performance

Status announcements are polite and atomic. Skeleton geometry is decorative.
Do not mark the status node itself busy: that can defer its announcement. Busy
content and its status indicator are separate in `LoadingLayer`.

Animations use CSS transforms/opacity and honor `prefers-reduced-motion`. No
simulated progress percentages. No mandatory animation timer delays a finished
request. Calendar/form lazy boundaries reserve space; avoid full-page refresh flashes.
Safe-area insets apply to existing mobile navigation, with `viewport-fit=cover`.
Private responses and forms are never persisted by this loading layer.

Validation includes reduced-motion rendering at 320px, private-session loading,
offline/reconnect, calendar invalidation/polling, read-error recovery, client CRUD,
and unknown-write recovery. Browser screenshots are emitted under ignored
`web/test-results/` by the acceptance suite.
