import { defineConfig } from '@playwright/test';
// Uses an app the developer already started; never launches app processes.
export default defineConfig({testDir:'./e2e',testMatch:['refinement.spec.ts','money.spec.ts','calendar.spec.ts','setup.spec.ts','home.spec.ts','customer-booking.spec.ts','dashboard.spec.ts','perf.spec.ts','session.spec.ts'],workers:1,timeout:60000,use:{serviceWorkers:'block',baseURL:process.env.PLAYWRIGHT_BASE_URL||'http://127.0.0.1:3000',locale:'fa-IR',timezoneId:'Asia/Tehran',screenshot:'only-on-failure'},reporter:'list'});
