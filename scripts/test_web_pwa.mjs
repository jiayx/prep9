// Run after scripts/build_web_pwa.sh with node --test scripts/test_web_pwa.mjs.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { runInNewContext } from 'node:vm';

const scope = 'https://example.org/prep9/';
const read = path => readFileSync(new URL('../build/web/' + path, import.meta.url), 'utf8');
const worker = read('sw.js');
const html = read('index.html');
const wasm = html.match(/fetch\("([^"]+\.wasm)"\)/)[1];
const runtime = html.match(/src="(wasm_exec\.js\?v=[a-f0-9]+)"/)[1];

function fixture(launcher = html) {
  const events = {};
  const previous = 'prep9-pwa-previous';
  const names = new Set([previous, 'another-site']);
  const files = new Map();
  const urlOf = key => key.url || key;
  const cache = {
    async addAll(requests) {
      for (const req of requests) {
        const url = new URL(req.url);
        if (url.pathname.endsWith('/index.html')) {
          assert.ok(url.searchParams.has('build'));
          assert.equal(req.cache, 'reload');
          files.set(req.url, launcher);
        } else {
          assert.equal(req.cache, 'no-cache');
          files.set(req.url, url.pathname);
        }
      }
    },
    async match(key) {
      const value = files.get(urlOf(key));
      if (value) return new Response(value);
    },
  };
  let current;
  const state = { names, previous, ready: false, online: true };
  const caches = {
    async open(name) { current = name; names.add(name); return cache; },
    async keys() { return [...names]; },
    async delete(name) { return names.delete(name); },
    async match(key, options) {
      assert.equal(options.cacheName, current);
      return cache.match(key);
    },
  };
  const self = {
    registration: { scope },
    addEventListener(type, handler) { events[type] = handler; },
    skipWaiting() { state.ready = true; },
    clients: { claim() {} },
  };
  async function fetch(request, options) {
    assert.equal(options.cache, 'reload');
    if (!state.online) throw new TypeError('offline');
    return new Response('new release', { status: state.status || 200 });
  }
  runInNewContext(worker, { self, caches, fetch, URL, Request, AbortController, setTimeout, clearTimeout });
  state.run = type => {
    let result;
    events[type]({ waitUntil(promise) { result = promise; } });
    return result;
  };
  state.get = path => {
    let result;
    events.fetch({ request: new Request(new URL(path, scope)), respondWith(promise) { result = promise; } });
    return result;
  };
  return state;
}

test('the launcher declares mobile support and checks for worker updates', () => {
  assert.match(html, /rel="manifest" href="manifest.webmanifest"/);
  assert.equal(JSON.parse(read('manifest.webmanifest')).display, 'standalone');
  assert.match(html, /name="mobile-web-app-capable" content="yes"/);
  assert.doesNotMatch(html, /apple-mobile-web-app-|apple-touch-icon/);
  assert.match(html, /register\('\.\/sw\.js', \{ updateViaCache: 'none' \}\)/);
});

test('a fresh launcher wins over the offline copy on the next navigation', async () => {
  const app = fixture();
  await app.run('install');
  assert.ok(app.ready);
  await app.run('activate');
  assert.ok(app.names.has('another-site'));
  assert.ok(!app.names.has(app.previous));
  for (const path of ['./', 'index.html', '?v=next']) {
    assert.equal(await (await app.get(path)).text(), 'new release');
  }
  for (const path of ['packs/catalog.json', '../', 'https://other.example/prep9/']) {
    assert.equal(app.get(path), undefined);
  }
});

test('a failed navigation falls back to the matching offline page and assets', async () => {
  const app = fixture();
  await app.run('install');
  await app.run('activate');
  app.status = 503;
  assert.equal(await (await app.get('./')).text(), html);
  app.online = false;
  assert.equal(await (await app.get('index.html?from=bookmark')).text(), html);
  for (const file of [wasm, runtime, 'icon.png', 'manifest.webmanifest']) {
    assert.equal(await (await app.get(file)).text(), new URL(file, scope).pathname);
  }
});

test('stale HTML cannot evict the last working build', async () => {
  for (const file of [wasm, runtime]) {
    const app = fixture(html.replace(file, 'stale'));
    await assert.rejects(app.run('install'), /previous offline version/);
    assert.equal(app.ready, false);
    assert.deepEqual([...app.names], [app.previous, 'another-site']);
  }
});
