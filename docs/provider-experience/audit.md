# Frontend inventory and priorities

Baseline: Pro commerce 0557cbf; static Next web export, existing CSS tokens, Tailwind utility primitives, Lucide, Radix and existing motion. The separate operator app is not the merchant/customer frontend and is not changed here.

| Surface | Routes and shared entry | Finding and scope |
| --- | --- | --- |
| Provider workspace | /, /provider, /provider/calendar, /provider/services, /provider/profile | Four stable tabs. Keep their names and deep entry, distinguish active state, rank the next frequent action and reduce visual duplication. Each tab has its own design spec. |
| Account and management | /provider/account, clients, hours, reports, offers, money, campaigns, subscription, setup, calendar/history | A crowded profile exposed unrelated management destinations next to media. Move destinations into grouped navigation without breaking direct links; add local hierarchy to directory, reports and private account. Preserve hours, billing and marketing logic. |
| Guest entry and information | /landing, /pricing, /help, /privacy, /terms | These serve discovery, commercial info or legal content. Keep independent navigation, release copy, legal text and static SEO. Do not copy merchant chrome into them. |
| Public portfolio and discovery | /business, /discover, tenant root | Public portfolio has a different audience and primary action. Prioritize client booking while maintaining canonical links and existing media; public tenant identity and apex fallbacks must stay intact. |
| Customer actions | /booking, /offers, /account, /wallet | Keep customer navigation and account scope independent. Avoid decoration that delays booking; preserve confirmations, availability and pending/empty/error cases. |
| Authentication and financial bridges | /login, /payment, /unsubscribe | Keep realm, CSRF, safe return destinations and accessibility. No layout change is permitted to restart a Vandar checkout, lose an invite, or access provider-only content. |
| Shared foundation | Root layout, branding, PWA, error/offline, theme and fonts | Retain static export and RTL. Motion is local and reduced-motion safe; touch areas and contrast matter more than animation. No parallel component ecosystem or extra package requests. |

## QA and scope limits

Use the compiled static export with intercepted, synthetic provider and customer data; it is not evidence of production availability or a live merchant transaction. Run:

    cd web
    yarn test
    yarn build
    yarn typecheck
    yarn verify
    yarn playwright test --config playwright.provider-experience.config.ts

Check phone and tablet, both themes, keyboard-only operations, reduced motion and unchanged checkout/portfolio routes. Broad legacy app-server and cross-browser checks should be run on CI if the local environment does not provide those services or browsers. No deployment occurs in this milestone.
