package pack

import (
	"context"
	"encoding/json"
	"io"
	"net/url"
	"path/filepath"
	"sort"
	"strings"
)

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
