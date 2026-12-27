#!/usr/bin/env bash
set -euo pipefail

# Build Prep9 as an offline-capable WebAssembly PWA for GitHub Pages / static HTTPS hosting.
# Usage: scripts/build_web_pwa.sh

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT_DIR"

NAME="$(jq -r '.name' mygo.json)"
SLUG="$(jq -r '.slug' mygo.json)"
VERSION="$(jq -r '.version' mygo.json)"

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

# 2. Keep the launcher, Go runtime and offline shell on the same build.
python3 - "$WEB_DIR" "$SLUG" "$VERSION" "$WASM_FILE" <<'PYEOF'
import hashlib
import json
import sys
from pathlib import Path

web = Path(sys.argv[1])
slug, version, wasm = sys.argv[2:]
html = (web / "index.html").read_text(encoding="utf-8")
runtime = "wasm_exec.js?v=" + hashlib.sha256((web / "wasm_exec.js").read_bytes()).hexdigest()[:12]
html = html.replace('src="wasm_exec.js"', f'src="{runtime}"')

pwa_head = """    <link rel="manifest" href="manifest.webmanifest" />
    <link rel="apple-touch-icon" href="icon.png" />
    <meta name="mobile-web-app-capable" content="yes" />
    <meta name="apple-mobile-web-app-capable" content="yes" />
    <meta name="apple-mobile-web-app-status-bar-style" content="default" />
    <meta name="apple-mobile-web-app-title" content="Prep9" />
    <meta name="theme-color" content="#b91c1c" />
  </head>"""

sw_script = """    <script>
      if ('serviceWorker' in navigator) {
        window.addEventListener('load', () => {
          navigator.serviceWorker.register('./sw.js', { updateViaCache: 'none' }).catch(() => {});
        });
      }
    </script>
  </body>"""

if 'rel="manifest"' not in html:
    html = html.replace("  </head>", pwa_head, 1)
if "serviceWorker" not in html:
    html = html.replace("  </body>", sw_script, 1)

if wasm not in html or runtime not in html:
    raise SystemExit("Prep9 launcher does not reference its compiled WASM and Go runtime")
(web / "index.html").write_text(html, encoding="utf-8")

# Even an HTML-only change must produce a new worker and offline snapshot.
worker = Path("scripts/pwa_service_worker.js").read_text(encoding="utf-8")
digest = hashlib.sha256(html.encode("utf-8"))
for filename in ("icon.png", "manifest.webmanifest"):
    digest.update((web / filename).read_bytes())
digest.update(worker.encode("utf-8"))
prefix = f"{slug}-pwa-"
cache = f"{prefix}{version}-{Path(wasm).stem}-{digest.hexdigest()[:12]}"
config = {"CACHE_PREFIX": prefix, "CACHE_NAME": cache, "WASM_FILE": wasm, "RUNTIME": runtime}
header = "".join(f"const {name} = {json.dumps(value)};\n" for name, value in config.items())
(web / "sw.js").write_text(header + worker, encoding="utf-8")
PYEOF

# Prevent GitHub Pages Jekyll from ignoring any files.
touch "$WEB_DIR/.nojekyll"

echo "==> Offline PWA ready in $WEB_DIR:"
ls -lh "$WEB_DIR"
