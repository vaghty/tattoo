import { defineConfig } from '@playwright/test';
import base from './playwright.fast-start.config';

// Run the release checks against the export, including the loopback-only worker fixture.
// The separate backend journey requires its own test database and server configuration.
if (process.env.VAGHTY_REAL_MOBILE_CROSS_ROLE === '1') {
  throw new Error('Use playwright.config.ts for the isolated backend journey.');
}
export default defineConfig({
  ...base,
  testMatch: [
    ...(Array.isArray(base.testMatch) ? base.testMatch : []),
    'mobile-cross-role-journey.spec.ts',
    'export-matrix.spec.ts',
    'offline-shell.spec.ts',
    'cancellation-history.spec.ts', 'dashboard.spec.ts', 'mobile-forms.spec.ts',
    'read-identity.spec.ts', 'setup-avatar.spec.ts', 'custom-request-media.spec.ts',
    'mobile-overlays.spec.ts',
  ],
  timeout: 90_000,
});
