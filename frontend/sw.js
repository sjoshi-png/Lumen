// Lumen Service Worker — v2 (network-first for HTML, cache-first for assets)
const CACHE = 'lumen-v2';
const ASSETS = ['/manifest.json', '/live_companion.js'];

self.addEventListener('install', e => {
  self.skipWaiting();
  e.waitUntil(
    caches.open(CACHE).then(c => c.addAll(ASSETS).catch(() => {}))
  );
});

self.addEventListener('activate', e => {
  e.waitUntil(
    caches.keys().then(keys => Promise.all(
      keys.filter(k => k !== CACHE).map(k => caches.delete(k))
    )).then(() => self.clients.claim())
  );
});

self.addEventListener('fetch', e => {
  const url = new URL(e.request.url);
  const isApi = url.pathname.startsWith('/api/') || url.pathname.startsWith('/auth/') ||
                url.pathname.startsWith('/air-quality') || url.pathname.startsWith('/pollen') ||
                url.pathname.startsWith('/tips') || url.pathname.startsWith('/emergency') ||
                url.pathname.startsWith('/config');
  const isHTML = e.request.mode === 'navigate' || (e.request.headers.get('accept') || '').includes('text/html');

  // Network-first for API + HTML (so the app always picks up new code when online)
  if (isApi || isHTML) {
    e.respondWith(
      fetch(e.request).then(res => {
        const clone = res.clone();
        caches.open(CACHE).then(c => c.put(e.request, clone)).catch(() => {});
        return res;
      }).catch(() => caches.match(e.request).then(r => r || new Response(
        isHTML ? '<h1>Offline</h1><p>Reconnect to load Lumen.</p>' : JSON.stringify({ offline: true }),
        { headers: { 'Content-Type': isHTML ? 'text/html' : 'application/json' } }
      )))
    );
    return;
  }

  // Cache-first for static assets (fonts, JS, images)
  e.respondWith(
    caches.match(e.request).then(r => r || fetch(e.request).then(res => {
      const clone = res.clone();
      caches.open(CACHE).then(c => c.put(e.request, clone)).catch(() => {});
      return res;
    }))
  );
});
