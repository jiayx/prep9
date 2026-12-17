#!/usr/bin/env bash
set -euo pipefail

# Build Prep9 as an offline-capable WebAssembly PWA (index.html + wasm + sw.js + manifest.webmanifest).
# Usage: scripts/build_web_pwa.sh [output.zip]

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT_DIR"

NAME="$(jq -r '.name' mygo.json)"
SLUG="$(jq -r '.slug' mygo.json)"
VERSION="$(jq -r '.version' mygo.json)"
OUT_ZIP="${1:-}"

echo "==> Building ${NAME} ${VERSION} for Web (WASM + Offline PWA)..."
go tool mygo build -platform web

WEB_DIR="$ROOT_DIR/build/web"
WASM_FILE="$(cd "$WEB_DIR" && ls ${SLUG}.*.wasm | head -n 1)"
if [ -z "$WASM_FILE" ]; then
  echo "error: wasm binary not found in $WEB_DIR" >&2
  exit 1
fi

# 1. Write Web App Manifest (for iPadOS Safari / Chrome / Edge "Add to Home Screen").
cat > "$WEB_DIR/manifest.webmanifest" << EOF
{
  "name": "${NAME} — IELTS Practice",
  "short_name": "${NAME}",
  "description": "Offline-first IELTS on Computer (Inspera) practice & review client",
  "start_url": "./",
  "scope": "./",
  "display": "standalone",
  "background_color": "#f5f5f7",
  "theme_color": "#b91c1c",
  "icons": [
    {
      "src": "icon.png",
      "sizes": "1024x1024",
      "type": "image/png",
      "purpose": "any maskable"
    }
  ]
}
EOF

# 2. Write Service Worker for full offline caching of app shell + WASM binary.
CACHE_NAME="${SLUG}-pwa-${VERSION}-${WASM_FILE%.wasm}"
cat > "$WEB_DIR/sw.js" << EOF
const CACHE_NAME = '${CACHE_NAME}';
const PRECACHE_URLS = [
  './',
  './index.html',
  './wasm_exec.js',
  './${WASM_FILE}',
  './icon.png',
  './manifest.webmanifest',
];

self.addEventListener('install', (event) => {
  event.waitUntil(
    caches.open(CACHE_NAME)
      .then((cache) => cache.addAll(PRECACHE_URLS))
      .then(() => self.skipWaiting())
  );
});

self.addEventListener('activate', (event) => {
  event.waitUntil(
    caches.keys()
      .then((keys) => Promise.all(keys.filter((k) => k !== CACHE_NAME).map((k) => caches.delete(k))))
      .then(() => self.clients.claim())
  );
});

self.addEventListener('fetch', (event) => {
  if (event.request.method !== 'GET') return;
  const url = new URL(event.request.url);
  if (url.origin !== self.location.origin) return;
  event.respondWith(
    caches.match(event.request).then((cached) => {
      if (cached) return cached;
      return fetch(event.request).then((resp) => {
        if (resp && resp.status === 200) {
          const copy = resp.clone();
          caches.open(CACHE_NAME).then((cache) => cache.put(event.request, copy));
        }
        return resp;
      });
    })
  );
});
EOF

# 3. Inject PWA meta tags + Service Worker registration into index.html.
python3 - "$WEB_DIR/index.html" << 'PYEOF'
import sys

path = sys.argv[1]
with open(path, "r", encoding="utf-8") as f:
    html = f.read()

pwa_head = """    <link rel="manifest" href="manifest.webmanifest" />
    <link rel="apple-touch-icon" href="icon.png" />
    <meta name="apple-mobile-web-app-capable" content="yes" />
    <meta name="apple-mobile-web-app-status-bar-style" content="default" />
    <meta name="apple-mobile-web-app-title" content="Prep9" />
    <meta name="theme-color" content="#b91c1c" />
  </head>"""

sw_script = """    <script>
      if ('serviceWorker' in navigator) {
        window.addEventListener('load', () => {
          navigator.serviceWorker.register('./sw.js').catch(() => {});
        });
      }
    </script>
  </body>"""

if 'rel="manifest"' not in html:
    html = html.replace("  </head>", pwa_head, 1)
if "serviceWorker" not in html:
    html = html.replace("  </body>", sw_script, 1)

with open(path, "w", encoding="utf-8") as f:
    f.write(html)
PYEOF

echo "==> Offline PWA ready in $WEB_DIR:"
ls -lh "$WEB_DIR"

if [ -n "$OUT_ZIP" ]; then
  mkdir -p "$(dirname "$OUT_ZIP")"
  OUT_ZIP="$(cd "$(dirname "$OUT_ZIP")" && pwd)/$(basename "$OUT_ZIP")"
  rm -f "$OUT_ZIP"
  (cd "$WEB_DIR" && zip -r -9 "$OUT_ZIP" .)
  echo "==> Packaged Web PWA archive: $OUT_ZIP"
  ls -lh "$OUT_ZIP"
fi
