# Vaghty web design audit and refactor plan

Scope covers the Persian RTL application in `web/`, including the marketing and help pages, provider workspace, public shop profiles, customer booking, and recovery screens. The staff control center is a separately deployed app under `admin/`.

## Findings and implementation plan

| Area | Design finding | Refactor |
| --- | --- | --- |
| Shared UI and installed app | The palette is shared, but navigation and header styles have accumulated across global and workspace CSS. Surface treatments and heading scales vary by flow. | Consolidate provider chrome in one stylesheet. Use warm ivory, charcoal and terracotta theme tokens for surfaces, type, controls and browser chrome. Keep existing local Persian fonts, keyboard focus, safe-area insets, appearance controls and offline recovery. |
| Provider navigation | The bottom bar prioritizes Clients over the service catalog. Calendar, client, and business links are distributed inconsistently. | Make Today, Calendar, Services and My Page the primary destinations. Give each a distinct icon and clear active state. Place operational links in the desktop sidebar, with Clients available from My Page and the account menu on mobile. Add History to the Calendar toolbar. |
| Provider home | Daily status, next appointment, money collected, and available time compete for attention. The underlying home snapshot already contains most of the signals needed to run the day. | Show the next appointment and booking action first. Summarize today's appointment counts, capacity and money, then show the agenda, seven-day activity, and business links. Keep scheduled value, receipts and outstanding payments clearly labeled. |
| History | The calendar is a date-window view, and existing history is organized per client. | Create a full appointment history under Calendar. Add an authenticated, provider-scoped read with stable pagination. Show appointment status, customer, services, time, source, and price. Let providers search and filter the full record set by date and status. |
| Provider management | Services are stored in a shared setup form, and the published profile, client records, reports, offers, finance, SMS and account screens vary in density. | Give the service catalog a clear add action, active and archived counts, and cards with readable price, duration, and deposit terms. Apply shared cards, form controls and headings to the editing, CRM, reporting and financial surfaces. Retain confirmation, autosave, conflict and retry flows. |
| Public discovery and shop profile | Discovery is utilitarian. Portfolio, identity, services, and available dates each need an appropriate point in the customer's journey. | Give search and shop cards a clearer hierarchy. Highlight real shop photos and preserve access to portfolio, service prices and availability. Reuse existing media behavior and keep the booking action reachable on mobile. |
| Customer booking and account | The booking flow handles authentication, selection, review, payment and uncertain outcomes. Small differences between steps make it harder to see progress and the current action. | Use consistent step progress, service cards, selected slots and summaries. Carry the shared appearance into account, wallet, payments, offers and opt-out. Preserve quote values, appointment confirmation and retry meaning. |
| Marketing and support | The earlier landing page combines editorial headings with a dense sample profile. Legal, help and pricing share the same outer frame. | Use a clearer Persian typography scale, a stronger studio image treatment and a recognizable sample booking preview. Reuse the existing photography and interactive demo. Keep the plan, policy and help content readable through the shared frame. |

## Verification

Build the production static export and measure the route budgets. Run the frontend unit suite and provider history API tests. Exercise the main paths at mobile and desktop widths in both themes. Cover navigation, the calendar-to-history link, history paging and filtering, editing a service, the customer booking journey, and the appearance preference across reloads. Check keyboard focus, overflow at 320 px, and offline recovery. Use fixture data for screenshots and automated booking tests.

## Implementation notes

The provider archive includes confirmed, in-progress, completed, and cancelled bookings across the full date range. The API reads the existing appointment table, applies Tehran date boundaries, and signs cursors for the provider and active filters. The calendar remains the operational view for temporary checkout holds.

The production export passed the 29 route budgets. TypeScript, all 63 frontend unit tests, the Go suite, and focused PostgreSQL integration tests passed. Browser checks used fixture data for the provider dashboard, calendar, history, booking, marketing, and shared appearance controls.
