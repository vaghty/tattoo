import { defineConfig } from '@playwright/test';
import experience from './playwright.provider-experience.config';

// Static export + intercepted APIs. Vendor verification is not performed here.
export default defineConfig({
  ...experience,
  testMatch: [
    ...(Array.isArray(experience.testMatch) ? experience.testMatch : []),
    'otp-experience.spec.ts',
    'offers.spec.ts',
  ],
});
