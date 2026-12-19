import {test, expect} from '@playwright/test';
import {premiumFixture, settled} from './helpers/premium-fixture';

// Route interception disables the HTTP cache. Reload retains tab state only.
// These synthetic traces contain no user data, URLs, query strings or text.
const routes = {
  discovery: '/discover/', profile: '/business/@arad', booking: '/booking/?business=arad',
  today: '/', calendar: '/provider/calendar/', setup: '/provider/setup/',
};

for (const [journey, path] of Object.entries(routes)) {
  for (let run = 1; run <= 5; run++) {
    test(journey + ' sample ' + run, async ({page, browserName}, info) => {
      test.skip(browserName !== 'chromium' || process.env.PLAYWRIGHT_EXPORT !== '1');
      await premiumFixture(page);
      const origin = new URL(info.project.use.baseURL!).origin;
      await page.route('**/*', route => new URL(route.request().url()).origin === origin ? route.fallback() : route.abort());
      const cdp = await page.context().newCDPSession(page);
      await cdp.send('Emulation.setCPUThrottlingRate', {rate: 4});
      await page.addInitScript(() => {
        const sample = {lcp: 0, shift: 0, blocking: 0, hero: ''};
        Object.assign(window, {exportSample: sample});
        for (const type of ['largest-contentful-paint', 'layout-shift', 'longtask']) {
          new PerformanceObserver(list => {
            for (const entry of list.getEntries()) {
              if (type === 'largest-contentful-paint') {
                sample.lcp = entry.startTime;
                sample.hero = (entry as PerformanceEntry & {element?: Element}).element?.tagName ?? '';
              } else if (type === 'layout-shift') {
                const shift = entry as PerformanceEntry & {hadRecentInput: boolean; value: number};
                if (!shift.hadRecentInput) sample.shift += shift.value;
              } else sample.blocking += Math.max(0, entry.duration - 50);
            }
          }).observe({type, buffered: true});
        }
      });
      for (const mode of ['fresh', 'reload']) {
        if (mode === 'fresh') await page.goto(path);
        else await page.reload();
        await settled(page);
        await page.waitForLoadState('networkidle');
        expect(new URL(page.url()).pathname.replace(/\/$/, '')).toEqual(path.split('?')[0].replace(/\/$/, ''));
        const sample = await page.evaluate(() => {
          const values = (window as Window & typeof globalThis & {exportSample: {lcp:number; shift:number; blocking:number; hero:string}}).exportSample;
          const resources = performance.getEntriesByType('resource') as PerformanceResourceTiming[];
          return {...values, resources: resources.length, images: resources.filter(r=>r.initiatorType==='img').length};
        });
        expect(sample.lcp).toBeGreaterThan(0);
        console.log('LAB '+JSON.stringify({journey, run, mode, ...sample}));
      }
    });
  }
}
