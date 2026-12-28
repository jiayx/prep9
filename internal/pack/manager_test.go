package pack

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func createSampleZip(t *testing.T, dir, id string) (string, string) {
	t.Helper()
	zipPath := filepath.Join(dir, id+".zip")
	f, err := os.Create(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)

	writeJSON := func(name string, v any) {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.NewEncoder(w).Encode(v); err != nil {
			t.Fatal(err)
		}
	}

	writeJSON("manifest.json", Manifest{
		SchemaVersion: SchemaVersion,
		ID:            id,
		Kind:          "full-test",
		Book:          "Sample Book",
		TestNumber:    1,
		Title:         "Sample Test 1",
		Year:          2026,
		Version:       "1.0.0",
	})
	writeJSON("test.json", IeltsTest{
		ID:         id,
		Book:       "Sample Book",
		TestNumber: 1,
		Title:      "Sample Test 1",
		Listening: ListeningSection{DurationMinutes: 30, Parts: []ListeningPart{{
			PartNumber: 1, Transcript: []TranscriptLine{{Text: "Hello."}},
		}}},
		Reading: ReadingSection{DurationMinutes: 60},
		Writing: WritingSection{DurationMinutes: 60},
	})
	writeJSON("timings.json", map[int][]AlignedLineTiming{
		1: {{Start: 1.0, End: 2.0, Words: []WordTiming{{1.0, 2.0}}}},
	})

	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(zipPath)
	sum := sha256.Sum256(raw)
	return zipPath, hex.EncodeToString(sum[:])
}

func TestInstallLoadAndCatalog(t *testing.T) {
	tmp := t.TempDir()
	storeDir := filepath.Join(tmp, "installed")
	mgr, err := NewManager(storeDir)
	if err != nil {
		t.Fatal(err)
	}

	zipPath, sum := createSampleZip(t, tmp, "sample-t1")

	// Write a local catalog.json pointing to the zip
	catPath := filepath.Join(tmp, "catalog.json")
	cat := Catalog{
		SchemaVersion: SchemaVersion,
		SourceName:    "Local Test Catalog",
		Packs: []CatalogEntry{{
			ID:          "sample-t1",
			Kind:        "full-test",
			Book:        "Sample Book",
			TestNumber:  1,
			Title:       "Sample Test 1",
			Version:     "1.0.0",
			SHA256:      sum,
			DownloadURL: zipPath,
		}},
	}
	rawCat, _ := json.Marshal(cat)
	if err := os.WriteFile(catPath, rawCat, 0o644); err != nil {
		t.Fatal(err)
	}

	loadedCat, err := mgr.FetchCatalog(context.Background(), catPath)
	if err != nil {
		t.Fatalf("FetchCatalog failed: %v", err)
	}
	if len(loadedCat.Packs) != 1 || loadedCat.Packs[0].ID != "sample-t1" {
		t.Fatalf("unexpected catalog: %+v", loadedCat)
	}

	var sawProgress bool
	installed, err := mgr.DownloadAndInstall(context.Background(), loadedCat.Packs[0], func(d, tot int64) {
		if d > 0 && tot > 0 {
			sawProgress = true
		}
	})
	if err != nil {
		t.Fatalf("DownloadAndInstall failed: %v", err)
	}
	if !sawProgress || installed.Manifest.ID != "sample-t1" {
		t.Fatalf("unexpected install result: progress=%v id=%s", sawProgress, installed.Manifest.ID)
	}

	list, err := mgr.ListInstalled()
	if err != nil || len(list) != 1 {
		t.Fatalf("expected 1 installed pack, got %d (err=%v)", len(list), err)
	}

	testObj, err := mgr.LoadTest("sample-t1")
	if err != nil || testObj.Title != "Sample Test 1" {
		t.Fatalf("LoadTest failed: %+v err=%v", testObj, err)
	}

	if rows := testObj.Listening.Parts[0].Timings; len(rows) != 1 || rows[0].Words[0] != (WordTiming{1, 2}) {
		t.Fatalf("wrong timings attached to part 1: %+v", rows)
	}

	if err := mgr.RemovePack("sample-t1"); err != nil {
		t.Fatalf("RemovePack failed: %v", err)
	}
	listAfter, _ := mgr.ListInstalled()
	if len(listAfter) != 0 {
		t.Fatalf("expected 0 packs after remove, got %d", len(listAfter))
	}
}

func TestLoadTestWordTimings(t *testing.T) {
	m := &Manager{RootDir: t.TempDir()}
	dir := filepath.Join(m.RootDir, "demo")
	if err := os.Mkdir(dir, 0755); err != nil {
		t.Fatal(err)
	}
	write := func(name, data string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("test.json", `{"listening":{"parts":[{"partNumber":3,"transcript":[{"text":"One two"},{"text":"Three"}]}]}}`)
	test, err := m.LoadTest("demo")
	if err != nil || test.Listening.Parts[0].Timings != nil {
		t.Fatalf("untimed transcript: test=%v err=%v", test, err)
	}
	for name, rows := range map[string]string{
		"missing row":  `[]`,
		"line only":    `[{"s":1,"e":2},{"s":3,"e":4}]`,
		"missing word": `[{"s":1,"e":2,"w":[[1,2]]},{"s":3,"e":4,"w":[[3,4]]}]`,
		"zero length":  `[{"s":1,"e":2,"w":[[1,1],[1,2]]},{"s":3,"e":4,"w":[[3,4]]}]`,
		"overlap":      `[{"s":1,"e":2,"w":[[1,1.6],[1.5,2]]},{"s":3,"e":4,"w":[[3,4]]}]`,
		"wrong bounds": `[{"s":1,"e":3,"w":[[1,1.5],[1.5,2]]},{"s":3,"e":4,"w":[[3,4]]}]`,
		"out of order": `[{"s":1,"e":2,"w":[[1,1.5],[1.5,2]]},{"s":1,"e":4,"w":[[1,4]]}]`,
	} {
		write("timings.json", `{"3":`+rows+`}`)
		if _, err := m.LoadTest("demo"); err == nil || !strings.Contains(err.Error(), "timings.json part 3") {
			t.Errorf("%s: expected a timing error for part 3, got %v", name, err)
		}
	}
}
