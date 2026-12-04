const CACHE = 'vaghty-admin-public-v2';
const PUBLIC = ['/offline.html', '/logo.svg', '/icon-192.png', '/icon-512.png'];
self.addEventListener('install', event => {
  event.waitUntil(caches.open(CACHE).then(cache => cache.addAll(PUBLIC)).then(() => self.skipWaiting()));
});
self.addEventListener('activate', event => {
  event.waitUntil((async () => {
    // Disable legacy preload so an offline navigation has one network attempt,
    // with an explicit same-origin fallback owned by the service worker.
    await self.registration.navigationPreload?.disable().catch(() => {});
    const keys = await caches.keys();
    await Promise.all(keys.filter(key => key.startsWith('vaghty-admin-public-') && key !== CACHE).map(key => caches.delete(key)));
    await self.clients.claim();
  })());
});
self.addEventListener('fetch', event => {
  const url = new URL(event.request.url);
  // Staff data, credentials, API responses and app HTML always use the network.
  if (url.origin !== self.location.origin || event.request.method !== 'GET' || url.pathname.startsWith('/v1/')) return;
  if (event.request.mode === 'navigate') {
    event.respondWith((async () => {
      try {
        return await fetch(event.request);
      } catch {
        return (await (await caches.open(CACHE)).match('/offline.html')) ?? Response.error();
      }
    })());
  } else if (PUBLIC.includes(url.pathname) && !url.search) {
    event.respondWith(caches.open(CACHE).then(async cache => (await cache.match(url.pathname)) || fetch(event.request)));
  }
});
