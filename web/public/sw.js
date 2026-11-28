const CACHE = 'vaghty-offline-v4';
self.addEventListener('install', event => {
  // This worker caches no versioned app assets or private responses. Activate
  // updated notification handlers even while an older app tab remains open.
  event.waitUntil(caches.open(CACHE).then(cache => cache.add('/offline.html')).then(() => self.skipWaiting()));
});
self.addEventListener('activate', event => {
  event.waitUntil(Promise.all([
    caches.keys().then(keys => Promise.all(keys.filter(key => key.startsWith('vaghty-offline-') && key !== CACHE).map(key => caches.delete(key)))),
    self.registration.navigationPreload?.enable().catch(() => {}),
  ]).then(() => self.clients.claim()));
});
self.addEventListener('fetch', event => {
  const url = new URL(event.request.url);
  if (event.request.method !== 'GET' || event.request.mode !== 'navigate' || url.origin !== self.location.origin || url.pathname.startsWith('/v1/')) return;
  event.respondWith(Promise.resolve(event.preloadResponse).then(response => response || fetch(event.request)).catch(() => caches.match('/offline.html')));
});

// One worker owns offline fallback and push. Firebase getToken receives this
// registration explicitly. Do not also install Firebase's automatic display
// handler: a single incoming push must produce at most one system notification.
function notificationPath(value) {
  if (typeof value !== 'string' || !value.startsWith('/') || value.startsWith('//') || value.includes('\\')) return '/';
  const url = new URL(value, self.location.origin);
  const allowed = ['/', '/provider/', '/provider/calendar/', '/provider/services/', '/provider/hours/', '/provider/clients/', '/provider/profile/'];
  if (url.origin !== self.location.origin || !allowed.includes(url.pathname)) return '/';
  // Payload links are hints, never credentials or arbitrary navigation.
  const date = url.searchParams.get('date');
  const appointment = url.searchParams.get('appointment');
  const params = new URLSearchParams();
  if (date && /^\d{4}-\d{2}-\d{2}$/.test(date)) params.set('date', date);
  if (appointment && /^apt_[a-zA-Z0-9_-]{1,100}$/.test(appointment)) params.set('appointment', appointment);
  const query = params.toString();
  return url.pathname + (query ? '?' + query : '');
}
self.addEventListener('push', event => {
  event.waitUntil((async () => {
    let payload = {};
    try { payload = event.data?.json() || {}; } catch { /* Opaque push still invalidates the inbox. */ }
    const path = notificationPath(payload.data?.path);
    const clients = await self.clients.matchAll({ type: 'window', includeUncontrolled: true });
    for (const client of clients) client.postMessage({ type: 'barbers-notification' });
    // Keep names, appointment details and money off the device lock screen.
    // Every actual push shows once, including foreground, to honor WebKit's
    // userVisibleOnly contract. In-app realtime updates are not push events.
    await self.registration.showNotification('وقتی', {
      body: 'یک اعلان تازه در دفتر شماست. برای مشاهده وارد برنامه شوید.',
      icon: '/icon-192.png', badge: '/icon-192.png', tag: 'barbers-inbox',
      data: { path },
    });
  })());
});
self.addEventListener('notificationclick', event => {
  event.notification.close();
  const path = notificationPath(event.notification.data?.path);
  event.waitUntil((async () => {
    const clients = await self.clients.matchAll({ type: 'window', includeUncontrolled: true });
    const target = clients.find(client => new URL(client.url).origin === self.location.origin);
    if (target) { await target.navigate(path); await target.focus(); }
    else await self.clients.openWindow(path);
  })());
});
