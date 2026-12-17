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
	"syscall/js"
	"time"
)

const (
	idbName       = "prep9_packs_v1"
	idbStorePacks = "packs"
	idbStoreFiles = "files"
)

// Manager handles pack storage in browser IndexedDB for offline WASM/PWA usage.
type Manager struct {
	RootDir    string
	HTTPClient *http.Client
	db         js.Value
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
	return &Manager{
		RootDir: "idb://" + idbName,
		HTTPClient: &http.Client{
			Timeout: 10 * time.Minute,
		},
		db: db,
	}, nil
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
	onUpgrade = js.FuncOf(func(_ js.Value, args []js.Value) any {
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

func (m *Manager) idbGet(storeName, key string) (js.Value, bool, error) {
	type res struct {
		val js.Value
		ok  bool
		err error
	}
	ch := make(chan res, 1)
	tx := m.db.Call("transaction", storeName, "readonly")
	req := tx.Call("objectStore", storeName).Call("get", key)

	var onSuccess, onError js.Func
	onSuccess = js.FuncOf(func(_ js.Value, _ []js.Value) any {
		v := req.Get("result")
		ch <- res{val: v, ok: !v.IsUndefined() && !v.IsNull()}
		return nil
	})
	onError = js.FuncOf(func(_ js.Value, _ []js.Value) any {
		ch <- res{err: fmt.Errorf("idb get %s/%s failed", storeName, key)}
		return nil
	})
	defer func() {
		onSuccess.Release()
		onError.Release()
	}()

	req.Set("onsuccess", onSuccess)
	req.Set("onerror", onError)
	r := <-ch
	return r.val, r.ok, r.err
}

func (m *Manager) idbGetAllValues(storeName string) ([]js.Value, error) {
	type res struct {
		vals []js.Value
		err  error
	}
	ch := make(chan res, 1)
	tx := m.db.Call("transaction", storeName, "readonly")
	req := tx.Call("objectStore", storeName).Call("getAll")

	var onSuccess, onError js.Func
	onSuccess = js.FuncOf(func(_ js.Value, _ []js.Value) any {
		arr := req.Get("result")
		n := arr.Length()
		out := make([]js.Value, n)
		for i := 0; i < n; i++ {
			out[i] = arr.Index(i)
		}
		ch <- res{vals: out}
		return nil
	})
	onError = js.FuncOf(func(_ js.Value, _ []js.Value) any {
		ch <- res{err: fmt.Errorf("idb getAll %s failed", storeName)}
		return nil
	})
	defer func() {
		onSuccess.Release()
		onError.Release()
	}()

	req.Set("onsuccess", onSuccess)
	req.Set("onerror", onError)
	r := <-ch
	return r.vals, r.err
}

func (m *Manager) ListInstalled() ([]InstalledPack, error) {
	vals, err := m.idbGetAllValues(idbStorePacks)
	if err != nil {
		return nil, err
	}
	out := make([]InstalledPack, 0, len(vals))
	for _, v := range vals {
		if v.Type() != js.TypeString {
			continue
		}
		var rec idbPackRecord
		if json.Unmarshal([]byte(v.String()), &rec) != nil || rec.Manifest.ID == "" {
			continue
		}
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
	val, ok, err := m.idbGet(idbStoreFiles, key)
	if err != nil {
		return nil, err
	}
	if !ok {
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
	var fileKeys []string
	if val, ok, err := m.idbGet(idbStorePacks, id); err == nil && ok && val.Type() == js.TypeString {
		var rec idbPackRecord
		if json.Unmarshal([]byte(val.String()), &rec) == nil {
			fileKeys = rec.FileKeys
		}
	}

	ch := make(chan error, 1)
	stores := js.Global().Get("Array").New(idbStorePacks, idbStoreFiles)
	tx := m.db.Call("transaction", stores, "readwrite")
	tx.Call("objectStore", idbStorePacks).Call("delete", id)
	fileStore := tx.Call("objectStore", idbStoreFiles)
	for _, fk := range fileKeys {
		fileStore.Call("delete", fk)
	}

	var onComplete, onError js.Func
	onComplete = js.FuncOf(func(_ js.Value, _ []js.Value) any {
		ch <- nil
		return nil
	})
	onError = js.FuncOf(func(_ js.Value, _ []js.Value) any {
		ch <- errors.New("failed to remove pack from IndexedDB")
		return nil
	})
	defer func() {
		onComplete.Release()
		onError.Release()
	}()
	tx.Set("oncomplete", onComplete)
	tx.Set("onerror", onError)
	return <-ch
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

	fileKeys := make([]string, 0, len(files))
	for rel := range files {
		fileKeys = append(fileKeys, id+"/"+rel)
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

	// Remove any previous version of this pack first so stale files don't linger.
	_ = m.RemovePack(id)

	ch := make(chan error, 1)
	stores := js.Global().Get("Array").New(idbStorePacks, idbStoreFiles)
	tx := m.db.Call("transaction", stores, "readwrite")
	tx.Call("objectStore", idbStorePacks).Call("put", string(recJSON), id)
	fileStore := tx.Call("objectStore", idbStoreFiles)
	u8Ctor := js.Global().Get("Uint8Array")
	for rel, raw := range files {
		u8 := u8Ctor.New(len(raw))
		js.CopyBytesToJS(u8, raw)
		fileStore.Call("put", u8, id+"/"+rel)
	}

	var onComplete, onError js.Func
	onComplete = js.FuncOf(func(_ js.Value, _ []js.Value) any {
		ch <- nil
		return nil
	})
	onError = js.FuncOf(func(_ js.Value, _ []js.Value) any {
		ch <- errors.New("failed to save pack to IndexedDB")
		return nil
	})
	defer func() {
		onComplete.Release()
		onError.Release()
	}()
	tx.Set("oncomplete", onComplete)
	tx.Set("onerror", onError)
	if err := <-ch; err != nil {
		return nil, err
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
