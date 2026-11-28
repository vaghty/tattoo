// Anonymous browser check for the user-visible availability of the public entry point.
import { chromium } from '@playwright/test';

const origin = new URL(process.argv[2] ?? 'https://vaghty.com');
if (origin.protocol !== 'https:' || origin.pathname !== '/' || origin.search || origin.hash || origin.username || origin.password) {
  throw new Error('Provide an HTTPS origin without credentials, a path, or a query.');
}
const deadline = 30000;
const checkedAt = new Date().toISOString();
const browser = await chromium.launch({
  executablePath: process.env.CHROMIUM_PATH || undefined,
  args: ['--no-proxy-server'],
});
try {
  const page = await browser.newPage({ viewport: { width: 320, height: 640 }, locale: 'fa-IR', serviceWorkers: 'block' });
  const started = Date.now();
  const sessionStatus = {};
  const pending = new Set();
  page.on('request', request => {
    if (request.resourceType() === 'script' && new URL(request.url()).origin === origin.origin) pending.add(request.url());
  });
  page.on('requestfinished', request => pending.delete(request.url()));
  page.on('response', response => {
    const { origin: host, pathname } = new URL(response.url());
    if (host === origin.origin && /^\/v1\/(provider|customer)\/profile$/.test(pathname)) sessionStatus[pathname] = response.status();
  });
  let usable = false;
  try {
    await page.goto(origin.href, { waitUntil: 'commit', timeout: deadline });
    await page.locator('.mkt-hero a[data-marketing-primary][href^="/login/"]').waitFor({
      state: 'visible', timeout: Math.max(1, deadline - (Date.now() - started)),
    });
    usable = sessionStatus['/v1/provider/profile'] === 401 && sessionStatus['/v1/customer/profile'] === 401;
  } catch { /* Keep the timing and pending-resource evidence for a failed sample. */ }
  const elapsedMs = Date.now() - started;
  const network = await page.evaluate(() => {
    const nav = performance.getEntriesByType('navigation')[0];
    const assets = performance.getEntriesByType('resource').filter(entry =>
      entry.name.startsWith(location.origin + '/_next/static/'));
    return {
      protocol: nav?.nextHopProtocol || null,
      firstByteMs: nav?.responseStart ? Math.round(nav.responseStart) : null,
      completedStaticResources: assets.length,
      staticEncodedBytes: assets.reduce((n, entry) => n + entry.encodedBodySize, 0),
    };
  }).catch(() => ({}));
  console.log(JSON.stringify({ checkedAt, origin: origin.origin, usable, elapsedMs, sessionStatus, pendingScripts: pending.size, ...network }));
  if (!usable) process.exitCode = 1;
} finally {
  await browser.close();
}
