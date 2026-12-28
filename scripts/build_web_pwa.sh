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
python3 - "$WEB_DIR" "$SLUG" "$VERSION" <<'PYEOF'
import hashlib
import json
import sys
from pathlib import Path

web = Path(sys.argv[1])
slug, version = sys.argv[2:]
wasm, = (p.name for p in web.glob(f"{slug}.*.wasm"))
html = (web / "index.html").read_text(encoding="utf-8")
runtime = "wasm_exec.js?v=" + hashlib.sha256((web / "wasm_exec.js").read_bytes()).hexdigest()[:12]
html = html.replace('src="wasm_exec.js"', f'src="{runtime}"')

pwa_head = """    <link rel="manifest" href="manifest.webmanifest" />
    <meta name="mobile-web-app-capable" content="yes" />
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

html = html.replace("  </head>", pwa_head, 1).replace("  </body>", sw_script, 1)

if not all(part in html for part in (wasm, runtime, pwa_head, sw_script)):
    raise SystemExit("Prep9 launcher is missing a required build asset or PWA tag")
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
