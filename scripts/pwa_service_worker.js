// build_web_pwa.sh supplies CACHE_PREFIX, CACHE_NAME, WASM_FILE and RUNTIME.
const root = new URL('./', self.registration.scope);
const index = new URL('index.html', root);
const offlinePage = index.href + '?build=' + CACHE_NAME;
const assets = new Set([WASM_FILE, RUNTIME, 'icon.png', 'manifest.webmanifest']
  .map(path => new URL(path, root).href));

async function install() {
  const cache = await caches.open(CACHE_NAME);
  // Revalidate assets. Chromium can fail addAll when it shares the page's
  // in-flight streaming WASM request during the first install.
  await cache.addAll([
    new Request(offlinePage, { cache: 'reload' }),
    ...Array.from(assets, url => new Request(url, { cache: 'no-cache' })),
  ]);
  const page = await cache.match(offlinePage);
  const html = await page.text();
  if (!html.includes(WASM_FILE) || !html.includes(RUNTIME)) {
    await caches.delete(CACHE_NAME);
    throw new Error('Prep9 is still deploying. Keeping the previous offline version.');
  }
  await self.skipWaiting();
}

self.addEventListener('install', event => event.waitUntil(install()));

async function activate() {
  await self.clients.claim();
  // Other apps on the same GitHub Pages origin share Cache Storage.
  const old = (await caches.keys()).filter(name => name.startsWith(CACHE_PREFIX) && name !== CACHE_NAME);
  await Promise.all(old.map(name => caches.delete(name)));
}

self.addEventListener('activate', event => event.waitUntil(activate()));

async function loadPage(request) {
  // Never overwrite the offline launcher independently of its WASM.
  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(), 4000);
  try {
    const response = await fetch(request, { cache: 'reload', signal: controller.signal });
    if (response.ok) return response;
    return (await caches.match(offlinePage, { cacheName: CACHE_NAME })) || response;
  } catch (error) {
    const offline = await caches.match(offlinePage, { cacheName: CACHE_NAME });
    if (offline) return offline;
    throw error;
  } finally {
    clearTimeout(timer);
  }
}

self.addEventListener('fetch', event => {
  const request = event.request;
  if (request.method !== 'GET') return;
  const url = new URL(request.url);
  if (url.origin !== root.origin) return;
  if (url.pathname === root.pathname || url.pathname === index.pathname) {
    event.respondWith(loadPage(request));
  } else if (assets.has(url.href)) {
    event.respondWith(caches.match(request, { cacheName: CACHE_NAME }).then(hit => hit || fetch(request)));
  }
});
