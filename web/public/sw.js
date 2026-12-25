// Filled only by prepare-export, never by looking at a visitor's requests.
const BUILD = null;
const shellPrefix = 'vaghty-shell-';
const cacheName = shellPrefix + (BUILD?.revision || 'fallback');
const offlinePath = '/offline.html';
const shellHost = /^(?:vaghty\.com|localhost|127\.0\.0\.1|\[::1\])$/.test(new URL(self.location.origin).hostname);
const entries = BUILD?.entries || {};
const documents = new Set(Object.keys(entries).filter(path => path.endsWith('/')));
const cached = (cache, path) => cache.match(new URL(path, self.location.origin).href);
const validRoute = path => documents.has(path) || /^\/business\/@[a-zA-Z][a-zA-Z0-9_]{2,29}\/?$/.test(path);

function ownEntry(path) {
  return Object.prototype.hasOwnProperty.call(entries, path);
}
async function matchesBuild(bytes, embedded) {
  if (!embedded || bytes.byteLength !== embedded[1]) return false;
  const digest = new Uint8Array(await crypto.subtle.digest('SHA-256', bytes));
  return btoa(String.fromCharCode(...digest)) === embedded[0];
}
function apexTag(text) {
  const tags = [...text.matchAll(/<script id="vaghty-site" type="application\/json">([^<]+)<\/script>/g)];
  if (tags.length !== 1) return null;
  try {
    const tag = tags[0];
    const site = JSON.parse(tag[1]);
    return { html: text.replace(tag[0], ''), publicApex:
      Object.keys(site).length === 4 && site.tenant === false &&
      site.apex_origin === self.location.origin && site.request_origin === self.location.origin &&
      site.tenant_base_domain === new URL(self.location.origin).hostname };
  } catch { return null; }
}
// Fetch canonical paths without credentials, redirects or visitor headers. A
// hash mismatch safely leaves a cache miss, including during deployment skew.
async function retrieve(path) {
  const url = new URL(path, self.location.origin);
  const controller = new AbortController();
  const deadline = setTimeout(() => controller.abort(), 9500);
  try {
    if (!ownEntry(path)) return null;
    const template = documents.has(path) || path === offlinePath;
    const response = await fetch(url.href, { credentials: 'omit', redirect: 'error',
      cache: template || path.endsWith('.txt') ? 'no-cache' : 'default', signal: controller.signal });
    if (response.status !== 200 || response.redirected || response.url !== url.href) return null;
    if (template && !response.headers.get('Content-Type')?.startsWith('text/html')) return null;
    // Keep a hard body limit even if an intermediary returns unexpected bytes.
    const expected = entries[path];
    const limit = expected[1] + (template ? 2048 : 0);
    const reader = response.clone().body?.getReader();
    if (!reader) return null;
    const buffer = new Uint8Array(limit);
    let offset = 0;
    for (;;) {
      const { done, value } = await reader.read();
      if (done) break;
      if (offset + value.byteLength > limit) { controller.abort(); return null; }
      buffer.set(value, offset);
      offset += value.byteLength;
    }
    const bytes = buffer.subarray(0, offset);
    if (!template) return await matchesBuild(bytes, expected) ? response : null;
    let html = new TextDecoder().decode(bytes);
    if (!(await matchesBuild(bytes, expected))) {
      // Go adds only this one documented inert tag on canonical apex pages.
      // Verify the exact rest; never persist personalized metadata or a tenant.
      const tag = apexTag(html);
      if (!tag || (path !== offlinePath && !tag.publicApex) ||
        !(await matchesBuild(new TextEncoder().encode(tag.html), expected))) return null;
      if (path === offlinePath) html = tag.html;
    }
    const headers = new Headers({ 'Content-Type': 'text/html; charset=utf-8', 'Cache-Control': 'no-store',
      'X-Content-Type-Options': 'nosniff', 'X-Vaghty-Shell': BUILD?.revision || 'fallback' });
    for (const name of ['Content-Security-Policy', 'Referrer-Policy', 'Permissions-Policy',
      'X-Frame-Options', 'Cross-Origin-Opener-Policy', 'Cross-Origin-Embedder-Policy',
      'Cross-Origin-Resource-Policy']) {
      const value = response.headers.get(name);
      if (value) headers.set(name, value);
    }
    return new Response(html, { headers });
  } finally { clearTimeout(deadline); }
}

let inFlight = new Map();
async function fill(cache, path) {
  const same = inFlight.get(path);
  if (same) return same.then(response => response?.clone() || null);
  const work = (async () => {
    const previous = await cached(cache, path);
    if (previous) return previous;
    const response = await retrieve(path);
    if (!response) return null;
    try { await cache.put(new URL(path, self.location.origin).href, response.clone()); }
    catch { /* Caching is optional: storage may be full or denied. */ }
    return response;
  })().finally(() => inFlight.delete(path));
  inFlight.set(path, work);
  return work.then(response => response?.clone() || null);
}
self.addEventListener('install', event => {
  event.waitUntil((async () => {
    const cache = await caches.open(cacheName);
    if (!(await fill(cache, offlinePath)) || !(await cached(cache, offlinePath))) {
      throw new Error('Offline safe fallback did not install.');
    }
    // Never swap the worker beneath an open tab with an editor or payment.
    if (!self.registration.active) await self.skipWaiting();
  })());
});
self.addEventListener('activate', event => {
  event.waitUntil(Promise.all([
    caches.keys().then(keys => Promise.all(keys.filter(key =>
      (key.startsWith(shellPrefix) || key.startsWith('vaghty-offline-')) && key !== cacheName).map(key => caches.delete(key)))),
    (shellHost && BUILD ? self.registration.navigationPreload?.disable() :
      self.registration.navigationPreload?.enable())?.catch(() => {}),
  ]).then(() => self.clients.claim()));
});

let warming;
let warmAfter = 0;
async function warmBatch() {
  const cache = await caches.open(cacheName);
  const all = Object.keys(entries);
  const present = new Set((await cache.keys()).map(request => new URL(request.url).pathname));
  const missing = all.length - all.filter(path => present.has(path)).length;
  if (!missing) return { remaining: 0, failed: false };
  const candidates = [...all.slice(warmAfter), ...all.slice(0, warmAfter)].filter(path => !present.has(path)).slice(0, 9);
  warmAfter = (all.indexOf(candidates.at(-1)) + 1) % all.length;
  for (let i = 0; i < candidates.length; i += 3) {
    await Promise.all(candidates.slice(i, i + 3).map(path => fill(cache, path).catch(() => null)));
  }
  const cachedAfter = new Set((await cache.keys()).map(request => new URL(request.url).pathname));
  const remaining = all.filter(path => !cachedAfter.has(path)).length;
  return { remaining, failed: remaining > missing - candidates.length };
}
self.addEventListener('message', event => {
  if (!shellHost || !BUILD || event.data?.type !== 'vaghty-shell-warm' || !event.ports?.[0]) return;
  if (!warming) warming = warmBatch().finally(() => { warming = undefined; });
  event.waitUntil(warming.then(result => event.ports[0].postMessage(result),
    () => event.ports[0].postMessage({ remaining: 1, failed: true })));
});
const fallback = () => caches.open(cacheName).then(cache => cached(cache, offlinePath))
  .then(response => response || Response.error()).catch(() => Response.error());
self.addEventListener('fetch', event => {
  const { request } = event;
  const url = new URL(request.url);
  const { pathname, search } = url;
  if (request.method !== 'GET' || url.origin !== self.location.origin ||
    pathname === '/v1' || pathname.startsWith('/v1/') || request.headers.get('Range')) return;
  if (request.mode === 'navigate') {
    // No visits or query-bearing documents are written into cache. Preserve
    // real online redirects (e.g. active branded booking) and any 4xx/5xx.
    const canUseShell = shellHost && BUILD && validRoute(pathname);
    const cachedPage = () => canUseShell ? caches.open(cacheName).then(cache =>
      cached(cache, documents.has(pathname) ? pathname : '/business/')).catch(() => null) : Promise.resolve(null);
    const network = () => Promise.resolve(event.preloadResponse).then(response => response || fetch(request));
    event.respondWith((async () => {
      // Query-specific online booking context can be server dependent. Keep
      // its original navigation online, and never cache its response.
      if (canUseShell && !search && documents.has(pathname)) {
        const hit = await cachedPage();
        if (hit) return hit;
      }
      try { return await network(); }
      catch { return await cachedPage() || await fallback(); }
    })());
    return;
  }
  if (!shellHost || !BUILD || documents.has(pathname) || !ownEntry(pathname) || pathname === offlinePath) return;
  // Only ignore build-router query values for known static resources. The
  // canonical request itself always has no query or credentials.
  event.respondWith(caches.open(cacheName).then(cache => fill(cache, pathname))
    .catch(() => null).then(response => response || fetch(request)));
});

// One worker owns offline fallback and push. Firebase getToken receives this
// registration explicitly. Do not also install Firebase's automatic display
// handler: a single incoming push must produce at most one system notification.
// Legacy path-only messages (including the local mock test) are normalized to a
// safe allowlist; never forward extra data. A real FCM message must use the
// strict realm/id/path/tag envelope below, with no arbitrary route or parameters.
function legacyNotificationPath(value) {
  if (typeof value !== 'string' || value.length > 512 || !value.startsWith('/') ||
      value.startsWith('//') || /[\\\s\u0000-\u001f]/.test(value)) return '/';
  let url;
  try { url = new URL(value, self.location.origin); } catch { return '/'; }
  if (url.origin !== self.location.origin || value.split(/[?#]/, 1)[0] !== url.pathname) return '/';
  if (url.pathname === '/booking/') {
    if (!value.startsWith('/booking/?')) return '/';
    const realms = url.searchParams.getAll('realm'), ids = url.searchParams.getAll('id');
    if (realms.length !== 1 || !['customer', 'provider'].includes(realms[0]) ||
        ids.length !== 1 || !/^apt_[a-zA-Z0-9_]{1,97}$/.test(ids[0])) return '/';
    return '/booking/?' + new URLSearchParams({ realm: realms[0], id: ids[0] }).toString();
  }
  if (url.pathname === '/account/') return '/account/';
  const allowed = ['/', '/provider/', '/provider/calendar/', '/provider/services/', '/provider/hours/', '/provider/clients/', '/provider/profile/'];
  if (!allowed.includes(url.pathname)) return '/';
  const date = url.searchParams.get('date');
  const appointment = url.searchParams.get('appointment');
  const params = new URLSearchParams();
  if (url.pathname === '/provider/calendar/' && date && /^\d{4}-\d{2}-\d{2}$/.test(date)) params.set('date', date);
  if (url.pathname === '/provider/calendar/' && appointment && /^apt_[a-zA-Z0-9_-]{1,100}$/.test(appointment)) params.set('appointment', appointment);
  const query = params.toString();
  return url.pathname + (query ? '?' + query : '');
}
const notificationRealm = value => value === 'customer' || value === 'provider' ? value : null;
const inboxPath = realm => realm === 'customer' ? '/account/' : '/';
// Keep this intentionally narrow and synchronized with the Go FCM adapter.
// Historical date/handle details are removed by the sender, not exposed to FCM.
function strictNotificationPath(path, realm) {
  if (typeof path !== 'string' || path.length > 512 || /[\\\s\u0000-\u001f\u007f]/.test(path)) return null;
  if (realm === 'customer' && path === '/account/') return path;
  if (realm === 'provider' && ['/', '/provider/account/', '/provider/subscription/'].includes(path)) return path;
  const appointment = /^\/booking\/\?realm=(customer|provider)&id=apt_[a-zA-Z0-9_-]{1,96}$/.exec(path);
  if (appointment && appointment[1] === realm) return path;
  if (realm === 'customer' && /^\/booking\/\?request=breq_[a-zA-Z0-9_-]{1,96}$/.test(path)) return path;
  if (realm === 'provider' && /^\/provider\/calendar\/\?request=breq_[a-zA-Z0-9_-]{1,96}$/.test(path)) return path;
  if (realm === 'provider' && /^\/provider\/profile\/\?review=cmt_[a-zA-Z0-9_-]{1,76}$/.test(path)) return path;
  return null;
}
function notificationEnvelope(data) {
  const realm = notificationRealm(data?.realm);
  const id = data?.notification_id;
  const keys = data && typeof data === 'object' && !Array.isArray(data) ? Object.keys(data) : [];
  if (keys.length === 1 && keys[0] === 'path') return { path: legacyNotificationPath(data.path), tag: 'barbers-inbox' };
  const path = realm && strictNotificationPath(data?.path, realm);
  const validID = typeof id === 'string' && !/\D/.test(id) && /^[1-9][0-9]{0,18}$/.test(id) &&
    (id.length < 19 || id <= '9223372036854775807');
  const tag = realm && validID ? 'vaghty-' + realm + '-' + id : null;
  if (keys.length === 4 && ['realm', 'notification_id', 'path', 'tag'].every(key => keys.includes(key)) &&
      path && tag && data.tag === tag) return { realm, notification_id: id, path, tag };
  // Actual pushes must still be user visible, even if their payload cannot be
  // decoded. Fall back only to a harmless same-origin authenticated inbox.
  return { ...(realm ? { realm } : {}), path: inboxPath(realm), tag: 'barbers-inbox' };
}
self.addEventListener('push', event => {
  event.waitUntil((async () => {
    let payload = {};
    try { payload = event.data?.json() || {}; } catch { /* Opaque push still invalidates the inbox. */ }
    const data = notificationEnvelope(payload.data);
    const clients = await self.clients.matchAll({ type: 'window', includeUncontrolled: true }).catch(() => []);
    for (const client of clients) {
      try { client.postMessage({ type: 'barbers-notification', ...(data.realm ? { realm: data.realm } : {}) }); } catch { /* Another tab closed. Still show the OS notification. */ }
    }
    // Keep names, appointment details and money off the device lock screen.
    // Every actual push shows once, including foreground, to honor WebKit's
    // userVisibleOnly contract. In-app realtime updates are not push events.
    await self.registration.showNotification('وقتی', {
      body: 'یک اعلان تازه در دفتر شماست. برای مشاهده وارد برنامه شوید.',
      icon: '/icon-192.png', badge: '/icon-192.png', tag: data.tag,
      data: data.notification_id ? data : { path: data.path, ...(data.realm ? { realm: data.realm } : {}) },
    });
  })());
});
self.addEventListener('notificationclick', event => {
  event.notification.close();
  const path = notificationEnvelope(event.notification.data).path;
  event.waitUntil((async () => {
    const clients = await self.clients.matchAll({ type: 'window', includeUncontrolled: true });
    // Do not navigate an arbitrary open tab (it may contain an unsaved editor
    // or another realm). Focus the exact destination if already open; otherwise
    // request a new window. The actual page reauthorizes the resource.
    const expected = new URL(path, self.location.origin).href;
    const target = clients.find(client => client.url === expected);
    if (target) { await target.focus(); }
    else await self.clients.openWindow(path);
  })());
});
