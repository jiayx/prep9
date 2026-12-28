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
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// InstallZip opens a local file or a MyGo browser file from the picker or a drop.
func (m *Manager) InstallZip(path string) (*InstalledPack, error) {
	return m.openZip(path, CatalogEntry{})
}

func (m *Manager) openZip(path string, expected CatalogEntry) (*InstalledPack, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open zip: %w", err)
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	zr, err := zip.NewReader(f, info.Size())
	if err != nil {
		return nil, err
	}
	if expected.SHA256 == "" {
		hash := sha256.New()
		if _, err := io.Copy(hash, f); err != nil {
			return nil, err
		}
		expected.SHA256 = hex.EncodeToString(hash.Sum(nil))
	}
	return m.installZip(zr, expected)
}

// LoadTest attaches the optional word timings once, before any view can use them.
func (m *Manager) LoadTest(packID string) (*IeltsTest, error) {
	raw, err := m.ReadAssetBytes(packID, "test.json")
	if err != nil {
		return nil, err
	}
	return decodeTest(raw, func() ([]byte, error) { return m.ReadAssetBytes(packID, "timings.json") })
}

func decodeTest(raw []byte, timingsData func() ([]byte, error)) (*IeltsTest, error) {
	var t IeltsTest
	if err := json.Unmarshal(raw, &t); err != nil {
		return nil, fmt.Errorf("test.json: %w", err)
	}
	if len(t.Listening.Parts) == 0 {
		return &t, nil
	}
	raw, err := timingsData()
	if errors.Is(err, fs.ErrNotExist) {
		return &t, nil
	}
	if err != nil {
		return nil, err
	}
	var timings map[int][]AlignedLineTiming
	if err := json.Unmarshal(raw, &timings); err != nil {
		return nil, fmt.Errorf("timings.json: %w", err)
	}
	for i := range t.Listening.Parts {
		part := &t.Listening.Parts[i]
		part.Timings = timings[part.PartNumber]
		if err := part.validateTimings(); err != nil {
			return nil, fmt.Errorf("timings.json part %d: %w", part.PartNumber, err)
		}
	}
	return &t, nil
}

func (p *ListeningPart) validateTimings() error {
	if len(p.Transcript) == 0 || len(p.Transcript) != len(p.Timings) {
		return fmt.Errorf("%d transcript lines, %d timing rows", len(p.Transcript), len(p.Timings))
	}
	var previousEnd float64
	for i, row := range p.Timings {
		n := len(strings.Fields(p.Transcript[i].Text))
		if n == 0 || n != len(row.Words) {
			return fmt.Errorf("line %d has %d words and %d intervals", i+1, n, len(row.Words))
		}
		if row.Start != row.Words[0][0] || row.End != row.Words[n-1][1] {
			return fmt.Errorf("line %d bounds differ from its word timings", i+1)
		}
		for j, interval := range row.Words {
			start, end := interval[0], interval[1]
			if !(previousEnd <= start && start < end) {
				return fmt.Errorf("line %d word %d has interval %v after %.3fs", i+1, j+1, interval, previousEnd)
			}
			previousEnd = end
		}
	}
	return nil
}

func collectTestQuestionNums(testRaw []byte) (map[int]bool, map[int]bool) {
	var test IeltsTest
	if json.Unmarshal(testRaw, &test) != nil {
		return nil, nil
	}
	var lNums, rNums map[int]bool
	for _, pt := range test.Listening.Parts {
		for _, g := range pt.Groups {
			for _, q := range g.Questions {
				if lNums == nil {
					lNums = map[int]bool{}
				}
				lNums[q.Number] = true
			}
		}
	}
	for _, ps := range test.Reading.Passages {
		for _, g := range ps.Groups {
			for _, q := range g.Questions {
				if rNums == nil {
					rNums = map[int]bool{}
				}
				rNums[q.Number] = true
			}
		}
	}
	return lNums, rNums
}

func sortInstalledPacks(out []InstalledPack) {
	sort.Slice(out, func(i, j int) bool {
		if out[i].Manifest.Book != out[j].Manifest.Book {
			return out[i].Manifest.Book < out[j].Manifest.Book
		}
		if out[i].Manifest.TestNumber != out[j].Manifest.TestNumber {
			return out[i].Manifest.TestNumber < out[j].Manifest.TestNumber
		}
		return out[i].Manifest.ID < out[j].Manifest.ID
	})
}

func cleanAssetRelPath(relPath string) string {
	clean := filepath.ToSlash(filepath.Clean("/" + strings.TrimPrefix(relPath, "/")))
	return strings.TrimPrefix(clean, "/")
}

// resolveCatalogDownloadURLs resolves relative entry.DownloadURL paths against the catalog's own
// HTTP(S) URL or local directory so catalogs stay portable without hardcoding absolute prefixes.
func resolveCatalogDownloadURLs(cat *Catalog, sourceURL string) {
	isHTTP := strings.HasPrefix(sourceURL, "http://") || strings.HasPrefix(sourceURL, "https://")
	var baseURL *url.URL
	var localDir string
	if isHTTP {
		baseURL, _ = url.Parse(sourceURL)
	} else {
		localDir = filepath.Dir(strings.TrimPrefix(sourceURL, "file://"))
	}

	for i := range cat.Packs {
		dl := strings.TrimSpace(cat.Packs[i].DownloadURL)
		if dl == "" ||
			strings.HasPrefix(dl, "http://") ||
			strings.HasPrefix(dl, "https://") ||
			strings.HasPrefix(dl, "file://") ||
			filepath.IsAbs(dl) {
			continue
		}
		if isHTTP && baseURL != nil {
			if ref, err := url.Parse(dl); err == nil {
				cat.Packs[i].DownloadURL = baseURL.ResolveReference(ref).String()
			}
		} else if localDir != "" {
			cat.Packs[i].DownloadURL = filepath.Join(localDir, dl)
		}
	}
}

func copyWithProgress(ctx context.Context, dst io.Writer, src io.Reader, total int64, onProgress func(int64, int64)) error {
	buf := make([]byte, 32*1024)
	var written int64
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		n, err := src.Read(buf)
		if n > 0 {
			if _, werr := dst.Write(buf[:n]); werr != nil {
				return werr
			}
			written += int64(n)
			if onProgress != nil {
				onProgress(written, total)
			}
		}
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
	}
}

func sanitizeID(id string) string {
	id = strings.TrimSpace(id)
	var b strings.Builder
	for _, r := range id {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			b.WriteRune(r)
		}
	}
	return b.String()
}
