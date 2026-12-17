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

	mu    sync.RWMutex
	packs map[string]idbPackRecord
	files map[string]js.Value // key "<packID>/<relPath>" -> JS Uint8Array
}

type idbPackRecord struct {
	Manifest       Manifest     `json:"manifest"`
	SizeOnDisk     int64        `json:"sizeOnDisk"`
	InstalledAt    time.Time    `json:"installedAt"`
	ListeningQNums map[int]bool `json:"listeningQNums,omitempty"`
	ReadingQNums   map[int]bool `json:"readingQNums,omitempty"`
	FileKeys       []string     `json:"fileKeys,omitempty"`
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
	return nil
}

func (m *Manager) ListInstalled() ([]InstalledPack, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	out := make([]InstalledPack, 0, len(m.packs))
	for _, rec := range m.packs {
		out = append(out, InstalledPack{
			Manifest:       rec.Manifest,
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

func (m *Manager) LoadTest(packID string) (*IeltsTest, error) {
	raw, err := m.ReadAssetBytes(packID, "test.json")
	if err != nil {
		return nil, err
	}
	var t IeltsTest
	if err := json.Unmarshal(raw, &t); err != nil {
		return nil, err
	}
	return &t, nil
}

func (m *Manager) LoadTimings(packID string) (TestTimings, error) {
	raw, err := m.ReadAssetBytes(packID, "timings.json")
	if err != nil {
		return nil, nil
	}
	var tm TestTimings
	if err := json.Unmarshal(raw, &tm); err != nil {
		return nil, err
	}
	return tm, nil
}

func (m *Manager) ResolveAsset(packID, relPath string) string {
	return sanitizeID(packID) + "/" + cleanAssetRelPath(relPath)
}

func (m *Manager) ReadAssetBytes(packID, relPath string) ([]byte, error) {
	key := m.ResolveAsset(packID, relPath)
	m.mu.RLock()
	val, ok := m.files[key]
	m.mu.RUnlock()
	if !ok || val.IsUndefined() || val.IsNull() {
		return nil, fmt.Errorf("asset not found: %s", key)
	}
	u8 := js.Global().Get("Uint8Array").New(val)
	buf := make([]byte, u8.Get("byteLength").Int())
	js.CopyBytesToGo(buf, u8)
	return buf, nil
}

func (m *Manager) RemovePack(packID string) error {
	id := sanitizeID(packID)
	if id == "" {
		return errors.New("invalid pack id")
	}

	m.mu.Lock()
	var oldKeys []string
	if rec, ok := m.packs[id]; ok {
		oldKeys = rec.FileKeys
		for _, fk := range oldKeys {
			delete(m.files, fk)
		}
		delete(m.packs, id)
	}
	m.mu.Unlock()

	// Persist deletion asynchronously to IndexedDB (fire-and-forget, never blocks UI).
	stores := js.Global().Get("Array").New(idbStorePacks, idbStoreFiles)
	tx := m.db.Call("transaction", stores, "readwrite")
	tx.Call("objectStore", idbStorePacks).Call("delete", id)
	fileStore := tx.Call("objectStore", idbStoreFiles)
	for _, fk := range oldKeys {
		fileStore.Call("delete", fk)
	}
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
	return m.InstallZipBytes(buf.Bytes())
}

func (m *Manager) InstallZip(_ string) (*InstalledPack, error) {
	return nil, errors.New("use Import .zip button in browser")
}

func (m *Manager) InstallZipBytes(data []byte) (*InstalledPack, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("open zip: %w", err)
	}

	var manifest *Manifest
	var testRaw []byte
	files := map[string][]byte{}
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
		totalSize += int64(len(raw))
	}

	if manifest == nil || sanitizeID(manifest.ID) == "" {
		return nil, errors.New("invalid pack: missing manifest.json or id")
	}
	if len(testRaw) == 0 {
		return nil, errors.New("invalid pack: missing test.json")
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
		SizeOnDisk:     totalSize,
		InstalledAt:    now,
		ListeningQNums: lNums,
		ReadingQNums:   rNums,
		FileKeys:       fileKeys,
	}
	recJSON, err := json.Marshal(rec)
	if err != nil {
		return nil, err
	}

	m.mu.Lock()
	var staleKeys []string
	if prev, ok := m.packs[id]; ok {
		staleKeys = prev.FileKeys
		for _, fk := range staleKeys {
			delete(m.files, fk)
		}
	}
	m.packs[id] = rec
	for fk, u8 := range jsFiles {
		m.files[fk] = u8
	}
	m.mu.Unlock()

	// Persist to IndexedDB asynchronously (never blocks UI event loop).
	stores := js.Global().Get("Array").New(idbStorePacks, idbStoreFiles)
	tx := m.db.Call("transaction", stores, "readwrite")
	tx.Call("objectStore", idbStorePacks).Call("put", string(recJSON), id)
	fileStore := tx.Call("objectStore", idbStoreFiles)
	for _, fk := range staleKeys {
		fileStore.Call("delete", fk)
	}
	for fk, u8 := range jsFiles {
		fileStore.Call("put", u8, fk)
	}

	return &InstalledPack{
		Manifest:       *manifest,
		Dir:            "idb://" + id,
		SizeOnDisk:     totalSize,
		InstalledAt:    now,
		ListeningQNums: lNums,
		ReadingQNums:   rNums,
	}, nil
}
