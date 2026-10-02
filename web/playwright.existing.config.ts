import { defineConfig } from '@playwright/test';
// Uses an app the developer already started; never launches app processes.
export default defineConfig({testDir:'./e2e',testMatch:['home.spec.ts','customer-booking.spec.ts','dashboard.spec.ts'],workers:1,timeout:60000,use:{serviceWorkers:'block',baseURL:process.env.PLAYWRIGHT_BASE_URL||'http://127.0.0.1:3000',locale:'fa-IR',timezoneId:'Asia/Tehran',screenshot:'only-on-failure'},reporter:'list'});
