import { defineConfig } from '@playwright/test';

// These tests intercept requests against the static export. No app is started.
process.env.PLAYWRIGHT_EXPORT = '1';
export default defineConfig({
  testDir: './e2e',
  testMatch: [
    'offers.spec.ts', 'money.spec.ts', 'marketing.spec.ts', 'profile-submit.spec.ts', 'studio-form.spec.ts',
    'offline-read.spec.ts', 'viewport-recovery.spec.ts', 'in-app-notifications.spec.ts', 'notification-preferences.spec.ts',
    'provider-*-redesign.spec.ts', 'provider-navigation.spec.ts', 'provider-enrollment.spec.ts',
    'public-experience.spec.ts', 'public-*-redesign.spec.ts',
    'premium.spec.ts', 'profile-editor.spec.ts', 'appointment-history.spec.ts',
    'appearance.spec.ts', 'share-kit.spec.ts', 'tenant-sites.spec.ts',
    'pro-commerce.spec.ts', 'campaign-recovery.spec.ts',
    'home.spec.ts', 'calendar.spec.ts', 'custom-booking.spec.ts', 'setup.spec.ts', 'refinement.spec.ts', 'session.spec.ts',
    'pricing-catalogue.spec.ts', 'subscription-status.spec.ts', 'payment-polling.spec.ts',
    'customer-booking.spec.ts', 'booking-funds-recovery.spec.ts', 'provider-receipt.spec.ts',
    'client-reports.spec.ts', 'client-search.spec.ts', 'contact-import.spec.ts',
  ],
  workers: 1,
  reporter: 'list',
  use: {
    baseURL: 'http://127.0.0.1:18080',
    locale: 'fa-IR',
    timezoneId: 'Asia/Tehran',
    serviceWorkers: 'block',
    launchOptions: process.env.PLAYWRIGHT_CHROMIUM_EXECUTABLE_PATH ? { executablePath: process.env.PLAYWRIGHT_CHROMIUM_EXECUTABLE_PATH } : undefined,
    screenshot: 'only-on-failure',
  },
});
