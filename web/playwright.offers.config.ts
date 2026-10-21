import { defineConfig } from '@playwright/test';
import existing from './playwright.existing.config';
// Export-only fixtures, or an app already started by the developer. No server.
export default defineConfig({...existing,testMatch:['offers.spec.ts','customer-booking.spec.ts','client-reports.spec.ts'],workers:1});
