import { chromium, webkit } from '@playwright/test';
import { createServer } from 'node:http';
import { once } from 'node:events';
import assert from 'node:assert/strict';

const engine = process.argv[2];
const browser = await ({ chromium, webkit }[engine]).launch();
const pageText = '<!doctype html><h1>Isolated worker, installed</h1>';
const worker = `self.addEventListener('install', event => event.waitUntil(self.skipWaiting()));
self.addEventListener('activate', event => event.waitUntil(self.clients.claim()));
self.addEventListener('fetch', event => {
  if (new URL(event.request.url).pathname !== '/fixture-target/') return;
  event.respondWith(new Response('<!doctype html><h1>Literal offline response from worker</h1>', {
    headers: { 'Content-Type': 'text/html', 'X-Fixture-Literal': 'yes' },
  }));
});`;
async function compare(disruption, enabled = true) {
  let reachable = true, attempted = 0;
  const server = createServer((request, response) => {
    if (request.url === '/fixture-target/') attempted++;
    if (!reachable) { request.socket.destroy(); return; }
    response.setHeader('Cache-Control', 'no-store');
    if (request.url === '/worker.js') {
      response.writeHead(200, { 'Content-Type': 'text/javascript' }).end(worker);
    } else {
      response.writeHead(200, { 'Content-Type': 'text/html' }).end(pageText);
    }
  });
  server.listen(0, '127.0.0.1');
  await once(server, 'listening');
  const origin = 'http://127.0.0.1:' + server.address().port;
  const context = await browser.newContext({ serviceWorkers: enabled ? 'allow' : 'block' });
  let result;
  try {
    const page = await context.newPage();
    await page.goto(origin + '/start/');
    if (enabled) {
      await page.evaluate(async () => { await navigator.serviceWorker.register('/worker.js'); });
      await page.waitForFunction(() => !!navigator.serviceWorker.controller);
    }
    if (disruption === 'setOffline') await context.setOffline(true);
    else { reachable = false; server.closeAllConnections(); }
    try {
      const response = await page.goto(origin + '/fixture-target/', { timeout: 8000 });
      assert.equal(await response.headerValue('x-fixture-literal'), 'yes');
      assert.equal(await page.locator('h1').textContent(), 'Literal offline response from worker');
      result = 'worker-response';
    } catch (error) {
      if (error.code === 'ERR_ASSERTION') throw error;
      result = String(error.message).split('\n')[0];
    }
    console.log(JSON.stringify({ engine, version: browser.version(), disruption, enabled, attempted, result }));
    if (!enabled || (engine === 'webkit' && disruption === 'setOffline')) {
      assert.notEqual(result, 'worker-response');
    } else {
      assert.equal(result, 'worker-response');
      assert.equal(attempted, 0);
    }
  } finally { await context.close(); server.closeAllConnections(); server.close(); }
}
try {
  for (let run = 0; run < 3; run++) {
    await compare('setOffline');
    await compare('socket-drop');
  }
  await compare('socket-drop', false);
} finally { await browser.close(); }
