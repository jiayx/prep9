//go:build js && wasm

package pack

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"syscall/js"
	"time"
)

const (
	idbName       = "prep9_packs_v1"
	idbStorePacks = "packs"
	idbStoreFiles = "files"
)

// Manager handles pack storage in browser IndexedDB for offline WASM/PWA usage.
// All packs and file Uint8Arrays are hydrated once during NewManager() (before the UI
// event loop starts) so subsequent UI callbacks (Start Exam, Render images, Audio load,
// Remove pack) are 100% synchronous and never block on JS callbacks inside js.FuncOf
// (which would deadlock the single-threaded Go/WASM runtime).
type Manager struct {
	RootDir    string
	HTTPClient *http.Client
	db         js.Value

	mu      sync.RWMutex
	writeMu sync.Mutex
	packs   map[string]idbPackRecord
	files   map[string]js.Value // key "<packID>/<relPath>" -> JS Uint8Array
}

type idbPackRecord struct {
	Manifest       Manifest     `json:"manifest"`
	ZipSHA256      string       `json:"zipSha256,omitempty"`
	SizeOnDisk     int64        `json:"sizeOnDisk"`
	InstalledAt    time.Time    `json:"installedAt"`
	ListeningQNums map[int]bool `json:"listeningQNums,omitempty"`
	ReadingQNums   map[int]bool `json:"readingQNums,omitempty"`
	FileKeys       []string     `json:"fileKeys,omitempty"`
	Preserved      bool         `json:"-"` // Reconstructed from saved submissions on startup.
}

func NewManager(_ string) (*Manager, error) {
	db, err := openPackIDB()
	if err != nil {
		return nil, err
	}
	m := &Manager{
		RootDir: "idb://" + idbName,
		HTTPClient: &http.Client{
			Timeout: 10 * time.Minute,
		},
		db:    db,
		packs: map[string]idbPackRecord{},
		files: map[string]js.Value{},
	}
	if err := m.hydrateFromIDB(); err != nil {
		return nil, err
	}
	return m, nil
}

func openPackIDB() (js.Value, error) {
	idb := js.Global().Get("indexedDB")
	if idb.IsUndefined() || idb.IsNull() {
		return js.Undefined(), errors.New("IndexedDB is not available in this browser")
	}

	type res struct {
		db  js.Value
		err error
	}
	ch := make(chan res, 1)
	req := idb.Call("open", idbName, 1)

	var onUpgrade, onSuccess, onError js.Func
	onUpgrade = js.FuncOf(func(_ js.Value, _ []js.Value) any {
		db := req.Get("result")
		stores := db.Get("objectStoreNames")
		if !stores.Call("contains", idbStorePacks).Bool() {
			db.Call("createObjectStore", idbStorePacks)
		}
		if !stores.Call("contains", idbStoreFiles).Bool() {
			db.Call("createObjectStore", idbStoreFiles)
		}
		return nil
	})
	onSuccess = js.FuncOf(func(_ js.Value, _ []js.Value) any {
		ch <- res{db: req.Get("result")}
		return nil
	})
	onError = js.FuncOf(func(_ js.Value, _ []js.Value) any {
		ch <- res{err: fmt.Errorf("open IndexedDB: %v", req.Get("error"))}
		return nil
	})
	defer func() {
		onUpgrade.Release()
		onSuccess.Release()
		onError.Release()
	}()

	req.Set("onupgradeneeded", onUpgrade)
	req.Set("onsuccess", onSuccess)
	req.Set("onerror", onError)

	r := <-ch
	return r.db, r.err
}

func (m *Manager) idbReadStore(storeName string) ([]string, []js.Value, error) {
	type res struct {
		keys []string
		vals []js.Value
		err  error
	}
	ch := make(chan res, 1)
	tx := m.db.Call("transaction", storeName, "readonly")
	store := tx.Call("objectStore", storeName)
	reqKeys := store.Call("getAllKeys")
	reqVals := store.Call("getAll")

	var keysArr, valsArr js.Value
	var gotKeys, gotVals bool
	finish := func() {
		if !gotKeys || !gotVals {
			return
		}
		n := keysArr.Length()
		if valsArr.Length() < n {
			n = valsArr.Length()
		}
		keys := make([]string, n)
		vals := make([]js.Value, n)
		for i := 0; i < n; i++ {
			keys[i] = keysArr.Index(i).String()
			vals[i] = valsArr.Index(i)
		}
		ch <- res{keys: keys, vals: vals}
	}

	var onKeys, onVals, onErr js.Func
	onKeys = js.FuncOf(func(_ js.Value, _ []js.Value) any {
		keysArr = reqKeys.Get("result")
		gotKeys = true
		finish()
		return nil
	})
	onVals = js.FuncOf(func(_ js.Value, _ []js.Value) any {
		valsArr = reqVals.Get("result")
		gotVals = true
		finish()
		return nil
	})
	onErr = js.FuncOf(func(_ js.Value, _ []js.Value) any {
		ch <- res{err: fmt.Errorf("idb read %s failed", storeName)}
		return nil
	})
	defer func() {
		onKeys.Release()
		onVals.Release()
		onErr.Release()
	}()

	reqKeys.Set("onsuccess", onKeys)
	reqVals.Set("onsuccess", onVals)
	tx.Set("onerror", onErr)

	r := <-ch
	return r.keys, r.vals, r.err
}

func (m *Manager) hydrateFromIDB() error {
	pKeys, pVals, err := m.idbReadStore(idbStorePacks)
	if err != nil {
		return err
	}
	fKeys, fVals, err := m.idbReadStore(idbStoreFiles)
	if err != nil {
		return err
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	for i, k := range pKeys {
		if pVals[i].Type() != js.TypeString {
			continue
		}
		var rec idbPackRecord
		if json.Unmarshal([]byte(pVals[i].String()), &rec) == nil && rec.Manifest.ID != "" {
			m.packs[k] = rec
		}
	}
	for i, k := range fKeys {
		if !fVals[i].IsUndefined() && !fVals[i].IsNull() {
			m.files[k] = fVals[i]
		}
	}
nextPack:
	for id, rec := range m.packs {
		if rec.Manifest.ContentSHA256 != "" && rec.Manifest.QuestionsSHA256 != "" {
			continue
		}
		hashes := fileHashes{}
		var test []byte
		for _, fk := range rec.FileKeys {
			rel := strings.TrimPrefix(fk, id+"/")
			if rel == "manifest.json" || strings.HasPrefix(rel, ".") {
				continue
			}
			raw, err := bytesFromIDB(m.files[fk])
			if err != nil {
				delete(m.packs, id)
				continue nextPack
			}
			if rel == "test.json" {
				test = raw
			}
			hashes[rel] = sha256.Sum256(raw)
		}
		rev, err := revisionFor(test, hashes)
		if err != nil {
			delete(m.packs, id)
			continue
		}
		rec.Manifest.Revision = rev
		m.packs[id] = rec
	}
	return nil
}

func (m *Manager) ListInstalled() ([]InstalledPack, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	out := make([]InstalledPack, 0, len(m.packs))
	for _, rec := range m.packs {
		out = append(out, InstalledPack{
			Manifest:       rec.Manifest,
			ZipSHA256:      rec.ZipSHA256,
			Dir:            "idb://" + sanitizeID(rec.Manifest.ID),
			SizeOnDisk:     rec.SizeOnDisk,
			InstalledAt:    rec.InstalledAt.Local(),
			ListeningQNums: rec.ListeningQNums,
			ReadingQNums:   rec.ReadingQNums,
		})
	}
	sortInstalledPacks(out)
	return out, nil
}

func (m *Manager) ResolveAsset(packID, relPath string) string {
	return assetID(packID) + "/" + cleanAssetRelPath(relPath)
}

func (m *Manager) ReadAssetBytes(packID, relPath string) ([]byte, error) {
	key := m.ResolveAsset(packID, relPath)
	m.mu.RLock()
	val, ok := m.files[key]
	m.mu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("%s: %w", key, fs.ErrNotExist)
	}
	return bytesFromIDB(val)
}

func bytesFromIDB(u8 js.Value) ([]byte, error) {
	if u8.IsUndefined() || u8.IsNull() {
		return nil, fs.ErrNotExist
	}
	buf := make([]byte, u8.Get("byteLength").Int())
	js.CopyBytesToGo(buf, u8)
	return buf, nil
}

// Pin the live files instead of duplicating audio in IndexedDB. replacePack
// moves pinned files into the archive in the same transaction as an update.
func (m *Manager) Preserve(p InstalledPack) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	rec, ok := m.packs[p.Manifest.ID]
	if !ok || rec.Manifest.ContentSHA256 != p.Manifest.ContentSHA256 {
		return errors.New("pack changed during submission")
	}
	if rec.Preserved {
		return nil
	}
	rec.Preserved = true
	m.packs[p.Manifest.ID] = rec
	return nil
}

func (m *Manager) ForgetRevision(hash string) error {
	key := ArchiveID(hash)
	if key == "" {
		return errors.New("invalid revision")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for id, rec := range m.packs {
		if rec.Manifest.ContentSHA256 == hash {
			rec.Preserved = false
			m.packs[id] = rec
		}
	}
	store := m.db.Call("transaction", idbStoreFiles, "readwrite").Call("objectStore", idbStoreFiles)
	for k := range m.files {
		if strings.HasPrefix(k, key+"/") {
			store.Call("delete", k)
			delete(m.files, k)
		}
	}
	return nil
}

func (m *Manager) RemovePack(id string) error {
	if id == "" || id != sanitizeID(id) {
		return errors.New("invalid pack id")
	}
	return m.replacePack(id, nil, nil)
}

// Run on the download/import goroutine, never in a browser event callback.
// Do not publish the new in-memory library until IndexedDB has committed.
func (m *Manager) replacePack(id string, next *idbPackRecord, files map[string]js.Value) error {
	m.writeMu.Lock()
	defer m.writeMu.Unlock()
	m.mu.RLock()
	prev := m.packs[id]
	archive := map[string]js.Value{}
	if prev.Preserved {
		if next != nil && next.Manifest.ContentSHA256 == prev.Manifest.ContentSHA256 {
			next.Preserved = true
		} else {
			prefix := ArchiveID(prev.Manifest.ContentSHA256) + "/"
			for _, k := range prev.FileKeys {
				archive[prefix+strings.TrimPrefix(k, id+"/")] = m.files[k]
			}
		}
	}
	m.mu.RUnlock()
	raw, err := json.Marshal(next)
	if err != nil {
		return err
	}
	stores := js.Global().Get("Array").New(idbStorePacks, idbStoreFiles)
	tx := m.db.Call("transaction", stores, "readwrite")
	done := make(chan error, 1)
	complete := js.FuncOf(func(_ js.Value, _ []js.Value) any { done <- nil; return nil })
	abort := js.FuncOf(func(_ js.Value, _ []js.Value) any { done <- fmt.Errorf("saving pack: %v", tx.Get("error")); return nil })
	defer complete.Release()
	defer abort.Release()
	tx.Set("oncomplete", complete)
	tx.Set("onabort", abort)
	store := tx.Call("objectStore", idbStorePacks)
	if next == nil {
		store.Call("delete", id)
	} else {
		store.Call("put", string(raw), id)
	}
	fs := tx.Call("objectStore", idbStoreFiles)
	for _, k := range prev.FileKeys {
		fs.Call("delete", k)
	}
	for k, v := range archive {
		fs.Call("put", v, k)
	}
	for k, v := range files {
		fs.Call("put", v, k)
	}
	if err := <-done; err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, k := range prev.FileKeys {
		delete(m.files, k)
	}
	if next == nil {
		delete(m.packs, id)
	} else {
		m.packs[id] = *next
	}
	maps.Copy(m.files, archive)
	maps.Copy(m.files, files)
	return nil
}

func (m *Manager) FetchCatalog(ctx context.Context, sourceURL string) (*Catalog, error) {
	sourceURL = strings.TrimSpace(sourceURL)
	if sourceURL == "" {
		return nil, errors.New("empty catalog URL")
	}
	if !strings.HasPrefix(sourceURL, "http://") && !strings.HasPrefix(sourceURL, "https://") {
		return nil, errors.New("web build only supports HTTP(S) catalog URLs (or use Import .zip)")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, sourceURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Cache-Control", "no-cache")
	resp, err := m.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("catalog HTTP %d", resp.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 10<<20))
	if err != nil {
		return nil, err
	}
	var cat Catalog
	if err := json.Unmarshal(raw, &cat); err != nil {
		return nil, fmt.Errorf("invalid catalog.json: %w", err)
	}
	resolveCatalogDownloadURLs(&cat, sourceURL)
	return &cat, nil
}

func (m *Manager) DownloadAndInstall(
	ctx context.Context,
	entry CatalogEntry,
	onProgress func(downloaded, total int64),
) (*InstalledPack, error) {
	if !strings.HasPrefix(entry.DownloadURL, "http://") && !strings.HasPrefix(entry.DownloadURL, "https://") {
		return nil, errors.New("unsupported download URL in browser")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, entry.DownloadURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Cache-Control", "no-cache")
	resp, err := m.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download HTTP %d", resp.StatusCode)
	}
	total := entry.SizeBytes
	if resp.ContentLength > 0 {
		total = resp.ContentLength
	}
	var buf bytes.Buffer
	hasher := sha256.New()
	if err := copyWithProgress(ctx, io.MultiWriter(&buf, hasher), resp.Body, total, onProgress); err != nil {
		return nil, err
	}
	if expected := strings.ToLower(strings.TrimSpace(entry.SHA256)); expected != "" {
		got := hex.EncodeToString(hasher.Sum(nil))
		if got != expected {
			return nil, fmt.Errorf("sha256 mismatch: expected %s, got %s", expected, got)
		}
	}
	zr, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		return nil, fmt.Errorf("open zip: %w", err)
	}
	entry.SHA256 = hex.EncodeToString(hasher.Sum(nil))
	return m.installZip(zr, entry)
}

func (m *Manager) installZip(zr *zip.Reader, expected CatalogEntry) (*InstalledPack, error) {
	var manifest *Manifest
	var testRaw []byte
	files := map[string][]byte{}
	hashes := fileHashes{}
	var totalSize int64

	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		rel := filepath.ToSlash(filepath.Clean(f.Name))
		if strings.HasPrefix(rel, "..") || strings.HasPrefix(rel, "/") {
			return nil, fmt.Errorf("unsafe zip entry: %s", f.Name)
		}
		rel = strings.TrimPrefix(rel, "./")
		if _, dup := files[rel]; dup {
			return nil, fmt.Errorf("duplicate zip entry: %s", rel)
		}
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		raw, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			return nil, err
		}
		if rel == "manifest.json" {
			var man Manifest
			if err := json.Unmarshal(raw, &man); err != nil {
				return nil, fmt.Errorf("parse manifest.json: %w", err)
			}
			manifest = &man
		} else if rel == "test.json" {
			testRaw = raw
		}
		files[rel] = raw
		if rel != "manifest.json" && !strings.HasPrefix(rel, ".") {
			hashes[rel] = sha256.Sum256(raw)
		}
		totalSize += int64(len(raw))
	}

	if manifest == nil || sanitizeID(manifest.ID) == "" {
		return nil, errors.New("invalid pack: missing manifest.json or id")
	}
	if len(testRaw) == 0 {
		return nil, errors.New("invalid pack: missing test.json")
	}

	if err := verifyPack(manifest, testRaw, hashes, expected, func() ([]byte, error) {
		if raw, ok := files["timings.json"]; ok {
			return raw, nil
		}
		return nil, fs.ErrNotExist
	}); err != nil {
		return nil, err
	}

	id := sanitizeID(manifest.ID)
	lNums, rNums := collectTestQuestionNums(testRaw)
	now := time.Now().Local()

	u8Ctor := js.Global().Get("Uint8Array")
	jsFiles := make(map[string]js.Value, len(files))
	fileKeys := make([]string, 0, len(files))
	for rel, raw := range files {
		fk := id + "/" + rel
		u8 := u8Ctor.New(len(raw))
		js.CopyBytesToJS(u8, raw)
		jsFiles[fk] = u8
		fileKeys = append(fileKeys, fk)
	}

	rec := idbPackRecord{
		Manifest:       *manifest,
		ZipSHA256:      expected.SHA256,
		SizeOnDisk:     totalSize,
		InstalledAt:    now,
		ListeningQNums: lNums,
		ReadingQNums:   rNums,
		FileKeys:       fileKeys,
	}
	if err := m.replacePack(id, &rec, jsFiles); err != nil {
		return nil, err
	}

	return &InstalledPack{
		Manifest:       *manifest,
		ZipSHA256:      expected.SHA256,
		Dir:            "idb://" + id,
		SizeOnDisk:     totalSize,
		InstalledAt:    now,
		ListeningQNums: lNums,
		ReadingQNums:   rNums,
	}, nil
}
