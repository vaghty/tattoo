import base from './playwright.provider-experience.config';

export default {
  ...base,
  workers: 1,
  testMatch: ['export-lab.spec.ts'],
  use: {...base.use, viewport: {width: 390, height: 844}, isMobile: true, hasTouch: true, deviceScaleFactor: 2},
};
