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
	"time"
)

// Manager handles local pack storage, remote catalog fetching, and ZIP pack installation.
type Manager struct {
	RootDir    string
	HTTPClient *http.Client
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
		if err := json.Unmarshal(raw, &man); err != nil || man.ID == "" {
			continue
		}
		var installedAt time.Time
		if info, statErr := os.Stat(manPath); statErr == nil {
			installedAt = info.ModTime().Local()
		}
		var lNums, rNums map[int]bool
		if tRaw, tErr := os.ReadFile(filepath.Join(dir, "test.json")); tErr == nil {
			lNums, rNums = collectTestQuestionNums(tRaw)
		}
		out = append(out, InstalledPack{
			Manifest:       man,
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

// LoadTest reads test.json for an installed pack ID.
func (m *Manager) LoadTest(packID string) (*IeltsTest, error) {
	path := filepath.Join(m.RootDir, sanitizeID(packID), "test.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var t IeltsTest
	if err := json.Unmarshal(raw, &t); err != nil {
		return nil, err
	}
	return &t, nil
}

// LoadTimings reads optional timings.json for an installed pack ID.
func (m *Manager) LoadTimings(packID string) (TestTimings, error) {
	path := filepath.Join(m.RootDir, sanitizeID(packID), "timings.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	var tm TestTimings
	if err := json.Unmarshal(raw, &tm); err != nil {
		return nil, err
	}
	return tm, nil
}

// ResolveAsset returns the safe absolute path of a pack-relative asset (e.g. "audio/p1.mp3").
func (m *Manager) ResolveAsset(packID, relPath string) string {
	clean := cleanAssetRelPath(relPath)
	return filepath.Join(m.RootDir, sanitizeID(packID), filepath.FromSlash(clean))
}

// ReadAssetBytes reads raw bytes of a pack-relative asset.
func (m *Manager) ReadAssetBytes(packID, relPath string) ([]byte, error) {
	return os.ReadFile(m.ResolveAsset(packID, relPath))
}

// RemovePack deletes an installed pack directory.
func (m *Manager) RemovePack(packID string) error {
	id := sanitizeID(packID)
	if id == "" {
		return errors.New("invalid pack id")
	}
	return os.RemoveAll(filepath.Join(m.RootDir, id))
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

	if expected := strings.ToLower(strings.TrimSpace(entry.SHA256)); expected != "" {
		got := hex.EncodeToString(hasher.Sum(nil))
		if got != expected {
			return nil, fmt.Errorf("sha256 mismatch: expected %s, got %s", expected, got)
		}
	}

	return m.InstallZip(tmpPath)
}

// InstallZip validates and extracts a local .zip/.ielts pack archive into RootDir.
func (m *Manager) InstallZip(zipPath string) (*InstalledPack, error) {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return nil, fmt.Errorf("open zip: %w", err)
	}
	defer zr.Close()

	var manifest *Manifest
	hasTest := false
	for _, f := range zr.File {
		name := filepath.ToSlash(strings.TrimPrefix(f.Name, "./"))
		if name == "manifest.json" {
			rc, err := f.Open()
			if err != nil {
				return nil, err
			}
			raw, err := io.ReadAll(io.LimitReader(rc, 2<<20))
			rc.Close()
			if err != nil {
				return nil, err
			}
			var man Manifest
			if err := json.Unmarshal(raw, &man); err != nil {
				return nil, fmt.Errorf("parse manifest.json: %w", err)
			}
			manifest = &man
		} else if name == "test.json" {
			hasTest = true
		}
	}
	if manifest == nil || sanitizeID(manifest.ID) == "" {
		return nil, errors.New("invalid pack: missing manifest.json or id")
	}
	if !hasTest {
		return nil, errors.New("invalid pack: missing test.json")
	}

	id := sanitizeID(manifest.ID)
	stageDir := filepath.Join(m.RootDir, ".tmp-"+id)
	finalDir := filepath.Join(m.RootDir, id)
	_ = os.RemoveAll(stageDir)
	if err := os.MkdirAll(stageDir, 0o755); err != nil {
		return nil, err
	}

	for _, f := range zr.File {
		rel := filepath.Clean(f.Name)
		if strings.HasPrefix(rel, "..") || filepath.IsAbs(rel) {
			_ = os.RemoveAll(stageDir)
			return nil, fmt.Errorf("unsafe zip entry: %s", f.Name)
		}
		dest := filepath.Join(stageDir, rel)
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(dest, 0o755); err != nil {
				_ = os.RemoveAll(stageDir)
				return nil, err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			_ = os.RemoveAll(stageDir)
			return nil, err
		}
		rc, err := f.Open()
		if err != nil {
			_ = os.RemoveAll(stageDir)
			return nil, err
		}
		out, err := os.Create(dest)
		if err != nil {
			rc.Close()
			_ = os.RemoveAll(stageDir)
			return nil, err
		}
		_, copyErr := io.Copy(out, rc)
		rc.Close()
		closeErr := out.Close()
		if copyErr != nil || closeErr != nil {
			_ = os.RemoveAll(stageDir)
			if copyErr != nil {
				return nil, copyErr
			}
			return nil, closeErr
		}
	}

	_ = os.RemoveAll(finalDir)
	if err := os.Rename(stageDir, finalDir); err != nil {
		_ = os.RemoveAll(stageDir)
		return nil, err
	}
	return &InstalledPack{
		Manifest:   *manifest,
		Dir:        finalDir,
		SizeOnDisk: dirSize(finalDir),
	}, nil
}

// InstallZipBytes writes raw bytes to a temp file and installs via InstallZip.
func (m *Manager) InstallZipBytes(data []byte) (*InstalledPack, error) {
	tmpFile, err := os.CreateTemp("", "ielts-pack-bytes-*.zip")
	if err != nil {
		return nil, err
	}
	tmpPath := tmpFile.Name()
	defer os.Remove(tmpPath)
	if _, err := tmpFile.Write(data); err != nil {
		tmpFile.Close()
		return nil, err
	}
	if err := tmpFile.Close(); err != nil {
		return nil, err
	}
	return m.InstallZip(tmpPath)
}

func dirSize(dir string) int64 {
	var total int64
	_ = filepath.WalkDir(dir, func(_ string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if info, err := d.Info(); err == nil {
			total += info.Size()
		}
		return nil
	})
	return total
}
