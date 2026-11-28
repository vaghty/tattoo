const CACHE = 'vaghty-admin-public-v1';
const PUBLIC = ['/offline.html', '/logo.svg', '/icon-192.png', '/icon-512.png'];
self.addEventListener('install', event => {
  event.waitUntil(caches.open(CACHE).then(cache => cache.addAll(PUBLIC)).then(() => self.skipWaiting()));
});
self.addEventListener('activate', event => {
  event.waitUntil(Promise.all([
    caches.keys().then(keys => Promise.all(keys.filter(key => key.startsWith('vaghty-admin-public-') && key !== CACHE).map(key => caches.delete(key)))),
    self.registration.navigationPreload?.enable().catch(() => {}),
  ]).then(() => self.clients.claim()));
});
self.addEventListener('fetch', event => {
  const url = new URL(event.request.url);
  // Staff data, credentials, API responses and app HTML always use the network.
  if (url.origin !== self.location.origin || event.request.method !== 'GET' || url.pathname.startsWith('/v1/')) return;
  if (event.request.mode === 'navigate') {
    event.respondWith(Promise.resolve(event.preloadResponse).then(response => response || fetch(event.request)).catch(async () => (await caches.open(CACHE)).match('/offline.html')));
  } else if (PUBLIC.includes(url.pathname) && !url.search) {
    event.respondWith(caches.open(CACHE).then(async cache => (await cache.match(url.pathname)) || fetch(event.request)));
  }
});
