//go:build !js

package pack

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

// Manager handles local pack storage, remote catalog fetching, and ZIP pack installation.
type Manager struct {
	RootDir    string
	HTTPClient *http.Client
	revisions  sync.Map
	writeMu    sync.Mutex
}

// NewManager creates a Manager rooted at the OS application data directory (or custom dir).
func NewManager(rootDir string) (*Manager, error) {
	if rootDir == "" {
		if runtime.GOOS == "ios" {
			home, err := os.UserHomeDir()
			if err != nil {
				return nil, err
			}
			rootDir = filepath.Join(home, "Documents", "packs")
		} else {
			cfg, err := os.UserConfigDir()
			if err != nil {
				return nil, err
			}
			rootDir = filepath.Join(cfg, "prep9", "packs")
		}
	}
	if err := os.MkdirAll(rootDir, 0o755); err != nil {
		return nil, err
	}
	return &Manager{
		RootDir: rootDir,
		HTTPClient: &http.Client{
			Timeout: 10 * time.Minute,
		},
	}, nil
}

// ListInstalled scans RootDir and returns all valid installed packs sorted by Book + TestNumber.
func (m *Manager) ListInstalled() ([]InstalledPack, error) {
	m.writeMu.Lock()
	defer m.writeMu.Unlock()
	entries, err := os.ReadDir(m.RootDir)
	if err != nil {
		return nil, err
	}
	var out []InstalledPack
	for _, e := range entries {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		dir := filepath.Join(m.RootDir, e.Name())
		manPath := filepath.Join(dir, "manifest.json")
		raw, err := os.ReadFile(manPath)
		if err != nil {
			continue
		}
		var man Manifest
		if err := json.Unmarshal(raw, &man); err != nil || man.ID != e.Name() || sanitizeID(man.ID) != man.ID {
			continue
		}
		var installedAt time.Time
		if info, statErr := os.Stat(manPath); statErr == nil {
			installedAt = info.ModTime().Local()
		}
		tRaw, err := os.ReadFile(filepath.Join(dir, "test.json"))
		if err != nil {
			continue
		}
		info, err := m.installedRevision(dir, tRaw)
		if err != nil {
			continue
		}
		man.Revision = info.Revision
		lNums, rNums := collectTestQuestionNums(tRaw)
		out = append(out, InstalledPack{
			Manifest:       man,
			ZipSHA256:      info.Zip,
			Dir:            dir,
			SizeOnDisk:     dirSize(dir),
			InstalledAt:    installedAt,
			ListeningQNums: lNums,
			ReadingQNums:   rNums,
		})
	}
	sortInstalledPacks(out)
	return out, nil
}

// ResolveAsset returns the safe absolute path of a pack-relative asset (e.g. "audio/p1.mp3").
func (m *Manager) ResolveAsset(packID, relPath string) string {
	clean := cleanAssetRelPath(relPath)
	return filepath.Join(m.RootDir, assetID(packID), filepath.FromSlash(clean))
}

// ReadAssetBytes reads raw bytes of a pack-relative asset.
func (m *Manager) ReadAssetBytes(packID, relPath string) ([]byte, error) {
	return os.ReadFile(m.ResolveAsset(packID, relPath))
}

// RemovePack deletes an installed pack directory.
func (m *Manager) RemovePack(packID string) error {
	m.writeMu.Lock()
	defer m.writeMu.Unlock()
	id := sanitizeID(packID)
	if id == "" || id != packID {
		return errors.New("invalid pack id")
	}
	dir := filepath.Join(m.RootDir, id)
	m.revisions.Delete(dir)
	return os.RemoveAll(dir)
}

// FetchCatalog downloads and parses a catalog.json from a remote HTTP(S) URL or local file path.
func (m *Manager) FetchCatalog(ctx context.Context, sourceURL string) (*Catalog, error) {
	sourceURL = strings.TrimSpace(sourceURL)
	if sourceURL == "" {
		return nil, errors.New("empty catalog URL")
	}
	var raw []byte
	var err error
	if strings.HasPrefix(sourceURL, "http://") || strings.HasPrefix(sourceURL, "https://") {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, sourceURL, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Cache-Control", "no-cache")
		req.Header.Set("Pragma", "no-cache")
		resp, err := m.HTTPClient.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("catalog HTTP %d", resp.StatusCode)
		}
		raw, err = io.ReadAll(io.LimitReader(resp.Body, 10<<20))
		if err != nil {
			return nil, err
		}
	} else {
		localPath := strings.TrimPrefix(sourceURL, "file://")
		raw, err = os.ReadFile(localPath)
		if err != nil {
			return nil, err
		}
	}
	var cat Catalog
	if err := json.Unmarshal(raw, &cat); err != nil {
		return nil, fmt.Errorf("invalid catalog.json: %w", err)
	}
	resolveCatalogDownloadURLs(&cat, sourceURL)
	return &cat, nil
}

// DownloadAndInstall downloads a pack .zip from entry.DownloadURL, verifies optional SHA256,
// and installs it into RootDir. onProgress receives (downloadedBytes, totalBytes).
func (m *Manager) DownloadAndInstall(
	ctx context.Context,
	entry CatalogEntry,
	onProgress func(downloaded, total int64),
) (*InstalledPack, error) {
	tmpFile, err := os.CreateTemp("", "ielts-pack-*.zip")
	if err != nil {
		return nil, err
	}
	tmpPath := tmpFile.Name()
	defer os.Remove(tmpPath)

	hasher := sha256.New()
	var total int64 = entry.SizeBytes

	if strings.HasPrefix(entry.DownloadURL, "http://") || strings.HasPrefix(entry.DownloadURL, "https://") {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, entry.DownloadURL, nil)
		if err != nil {
			tmpFile.Close()
			return nil, err
		}
		req.Header.Set("Cache-Control", "no-cache")
		req.Header.Set("Pragma", "no-cache")
		resp, err := m.HTTPClient.Do(req)
		if err != nil {
			tmpFile.Close()
			return nil, err
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			tmpFile.Close()
			return nil, fmt.Errorf("download HTTP %d", resp.StatusCode)
		}
		if resp.ContentLength > 0 {
			total = resp.ContentLength
		}
		if err := copyWithProgress(ctx, io.MultiWriter(tmpFile, hasher), resp.Body, total, onProgress); err != nil {
			tmpFile.Close()
			return nil, err
		}
	} else {
		srcPath := strings.TrimPrefix(entry.DownloadURL, "file://")
		f, err := os.Open(srcPath)
		if err != nil {
			tmpFile.Close()
			return nil, err
		}
		defer f.Close()
		if st, err := f.Stat(); err == nil {
			total = st.Size()
		}
		if err := copyWithProgress(ctx, io.MultiWriter(tmpFile, hasher), f, total, onProgress); err != nil {
			tmpFile.Close()
			return nil, err
		}
	}
	if err := tmpFile.Close(); err != nil {
		return nil, err
	}

	got := hex.EncodeToString(hasher.Sum(nil))
	if expected := strings.ToLower(strings.TrimSpace(entry.SHA256)); expected != "" {
		if got != expected {
			return nil, fmt.Errorf("sha256 mismatch: expected %s, got %s", expected, got)
		}
	}

	entry.SHA256 = got
	return m.openZip(tmpPath, entry)
}

func (m *Manager) installZip(zr *zip.Reader, expected CatalogEntry) (*InstalledPack, error) {
	stage, err := os.MkdirTemp(m.RootDir, ".tmp-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(stage)
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		rel := filepath.FromSlash(f.Name)
		if !filepath.IsLocal(rel) || filepath.Clean(rel) == ".zip-sha256" {
			return nil, fmt.Errorf("unsafe zip entry: %s", f.Name)
		}
		dst := filepath.Join(stage, rel)
		if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
			return nil, err
		}
		if err := extractFile(dst, f); err != nil {
			return nil, err
		}
	}
	read := func(name string) ([]byte, error) { return os.ReadFile(filepath.Join(stage, name)) }
	meta, err := read("manifest.json")
	if err != nil {
		return nil, err
	}
	var man Manifest
	if err := json.Unmarshal(meta, &man); err != nil {
		return nil, fmt.Errorf("manifest.json: %w", err)
	}
	raw, err := read("test.json")
	if err != nil {
		return nil, err
	}
	files, err := hashDirectory(stage)
	if err != nil {
		return nil, err
	}
	if err := verifyPack(&man, raw, files, expected, func() ([]byte, error) { return read("timings.json") }); err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(stage, ".zip-sha256"), []byte(expected.SHA256), 0644); err != nil {
		return nil, err
	}
	m.writeMu.Lock()
	defer m.writeMu.Unlock()
	dir := filepath.Join(m.RootDir, man.ID)
	previous := stage + ".previous"
	if err := os.Rename(dir, previous); err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	if err := os.Rename(stage, dir); err != nil {
		if restore := os.Rename(previous, dir); restore != nil && !os.IsNotExist(restore) {
			return nil, errors.Join(err, restore)
		}
		return nil, err
	}
	_ = os.RemoveAll(previous)
	m.revisions.Delete(dir)
	l, r := collectTestQuestionNums(raw)
	return &InstalledPack{Manifest: man, ZipSHA256: expected.SHA256, Dir: dir, SizeOnDisk: dirSize(dir), InstalledAt: time.Now(), ListeningQNums: l, ReadingQNums: r}, nil
}

func extractFile(path string, f *zip.File) error {
	rc, err := f.Open()
	if err != nil {
		return err
	}
	defer rc.Close()
	out, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, rc)
	return errors.Join(err, out.Close())
}

type cachedRevision struct {
	Revision
	Zip  string
	Test [sha256.Size]byte
}

func hashDirectory(dir string) (fileHashes, error) {
	hashes := fileHashes{}
	err := filepath.WalkDir(dir, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.Type().IsRegular() {
			return nil
		}
		name, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		if name == "manifest.json" || strings.HasPrefix(name, ".") {
			return nil
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		h := sha256.New()
		if _, err := io.Copy(h, f); err != nil {
			return err
		}
		hashes[filepath.ToSlash(name)] = [sha256.Size]byte(h.Sum(nil))
		return nil
	})
	return hashes, err
}

func (m *Manager) installedRevision(dir string, test []byte) (cachedRevision, error) {
	key := sha256.Sum256(test)
	if saved, ok := m.revisions.Load(dir); ok && saved.(cachedRevision).Test == key {
		return saved.(cachedRevision), nil
	}
	files, err := hashDirectory(dir)
	if err != nil {
		return cachedRevision{}, err
	}
	rev, err := revisionFor(test, files)
	if err != nil {
		return cachedRevision{}, err
	}
	archive, _ := os.ReadFile(filepath.Join(dir, ".zip-sha256"))
	info := cachedRevision{Revision: rev, Zip: string(archive), Test: key}
	m.revisions.Store(dir, info)
	return info, nil
}

// Preserve keeps an immutable review copy. Managed installs replace whole
// directories, so linking recordings does not duplicate large MP3s.
func (m *Manager) Preserve(p InstalledPack) error {
	m.writeMu.Lock()
	defer m.writeMu.Unlock()
	key := ArchiveID(p.Manifest.ContentSHA256)
	if key == "" {
		return errors.New("missing revision")
	}
	dst := filepath.Join(m.RootDir, key)
	if _, err := os.Stat(filepath.Join(dst, "test.json")); err == nil {
		return nil
	}
	src := filepath.Join(m.RootDir, sanitizeID(p.Manifest.ID))
	if p.Manifest.ID == "" || sanitizeID(p.Manifest.ID) != p.Manifest.ID {
		return errors.New("invalid source pack")
	}
	test, err := os.ReadFile(filepath.Join(src, "test.json"))
	if err != nil {
		return err
	}
	current, err := m.installedRevision(src, test)
	if err != nil {
		return err
	}
	if current.ContentSHA256 != p.Manifest.ContentSHA256 {
		return errors.New("pack changed during submission")
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}
	tmp, err := os.MkdirTemp(filepath.Dir(dst), ".save-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	err = filepath.WalkDir(src, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(tmp, rel)
		if entry.IsDir() {
			return os.MkdirAll(target, 0755)
		}
		if !entry.Type().IsRegular() || strings.HasPrefix(rel, ".") {
			return nil
		}
		if strings.EqualFold(filepath.Ext(path), ".mp3") && os.Link(path, target) == nil {
			return nil
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		out, err := os.Create(target)
		if err != nil {
			return err
		}
		_, err = io.Copy(out, f)
		return errors.Join(err, out.Close())
	})
	if err != nil {
		return err
	}
	return os.Rename(tmp, dst)
}

func (m *Manager) ForgetRevision(hash string) error {
	key := ArchiveID(hash)
	if key == "" {
		return errors.New("invalid revision")
	}
	m.writeMu.Lock()
	defer m.writeMu.Unlock()
	return os.RemoveAll(filepath.Join(m.RootDir, key))
}

func dirSize(dir string) int64 {
	var total int64
	_ = filepath.WalkDir(dir, func(_ string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || d.Name() == ".zip-sha256" {
			return nil
		}
		if info, err := d.Info(); err == nil {
			total += info.Size()
		}
		return nil
	})
	return total
}
