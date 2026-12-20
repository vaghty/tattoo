import {test, expect} from '@playwright/test';
import {premiumFixture, settled} from './helpers/premium-fixture';

// Route interception disables the HTTP cache. Reload retains tab state only.
// These synthetic traces contain no user data, URLs, query strings or text.
const routes = {
  discovery: '/discover/', profile: '/business/@arad', booking: '/booking/?business=arad',
  today: '/', calendar: '/provider/calendar/', setup: '/provider/setup/',
};

// The static shell and the authenticated route can both render a main landmark.
const ready: Record<keyof typeof routes, string> = {
  discovery: '.discover-card', profile: '.business-actions', booking: '.booking-service',
  today: '.dh-overview', calendar: '.calendar-workspace', setup: '.fast-setup-address',
};

for (const journey of Object.keys(routes) as Array<keyof typeof routes>) {
  const path = routes[journey];
  for (let run = 1; run <= 5; run++) {
    test(journey + ' sample ' + run, async ({page, browserName}, info) => {
      test.skip(browserName !== 'chromium' || process.env.PLAYWRIGHT_EXPORT !== '1');
      await premiumFixture(page);
      const origin = new URL(info.project.use.baseURL!).origin;
      await page.route('**/*', route => new URL(route.request().url()).origin === origin ? route.fallback() : route.abort());
      const cdp = await page.context().newCDPSession(page);
      await cdp.send('Emulation.setCPUThrottlingRate', {rate: 4});
      await page.addInitScript(() => {
        const sample = {lcp: 0, shift: 0, windowedShift: 0, blocking: 0, hero: ''};
        let first = 0, last = 0, burst = 0;
        Object.assign(window, {exportSample: sample});
        for (const type of ['largest-contentful-paint', 'layout-shift', 'longtask']) {
          new PerformanceObserver(list => {
            for (const entry of list.getEntries()) {
              if (type === 'largest-contentful-paint') {
                sample.lcp = entry.startTime;
                sample.hero = (entry as PerformanceEntry & {element?: Element}).element?.tagName ?? '';
              } else if (type === 'layout-shift') {
                const shift = entry as PerformanceEntry & {hadRecentInput: boolean; value: number};
                if (shift.hadRecentInput) continue;
                // Keep the historical sum separate from the largest session window.
                const t = shift.startTime;
                if (!burst || t - last >= 1000 || t - first >= 5000) {
                  first = t;
                  burst = 0;
                }
                last = t;
                burst += shift.value;
                sample.windowedShift = Math.max(sample.windowedShift, burst);
                sample.shift += shift.value;
              } else sample.blocking += Math.max(0, entry.duration - 50);
            }
          }).observe({type, buffered: true});
        }
      });
      for (const mode of ['fresh', 'reload']) {
        if (mode === 'fresh') await page.goto(path);
        else await page.reload();
        await expect(page.locator(ready[journey]).first()).toBeVisible({timeout: 15000});
        await settled(page);
        await page.waitForLoadState('networkidle');
        expect(new URL(page.url()).pathname.replace(/\/$/, '')).toEqual(path.split('?')[0].replace(/\/$/, ''));
        const sample = await page.evaluate(() => {
          const values = (window as Window & typeof globalThis & {exportSample: {lcp:number; shift:number; windowedShift:number; blocking:number; hero:string}}).exportSample;
          const resources = performance.getEntriesByType('resource') as PerformanceResourceTiming[];
          return {...values, resources: resources.length, images: resources.filter(r=>r.initiatorType==='img').length};
        });
        expect(sample.lcp).toBeGreaterThan(0);
        expect(sample.windowedShift).toBeLessThanOrEqual(sample.shift);
        console.log('LAB '+JSON.stringify({journey, run, mode, ...sample}));
      }
    });
  }
}
