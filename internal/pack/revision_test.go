//go:build !js

package pack

import (
	"crypto/sha256"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTimelineEmphasisDoesNotChangeQuestionIdentity(t *testing.T) {
	identify := func(block string) string {
		t.Helper()
		raw := []byte(`{"reading":{"passages":[{"groups":[{"notesBlocks":[` + block + `]}]}]}}`)
		r, err := revisionFor(raw, nil)
		if err != nil {
			t.Fatal(err)
		}
		return r.QuestionsSHA256
	}
	original := identify(`{"heading":"1910 — moved"}`)
	if original != identify(`{"heading":"1910 — moved","headingBoldRunes":0}`) ||
		original != identify(`{"heading":"1910 — moved","headingBoldRunes":4}`) {
		t.Fatal("font weight changed the question identity")
	}
	if original == identify(`{"heading":"1911 — moved","headingBoldRunes":4}`) {
		t.Fatal("missed changed note text")
	}
}

func TestRevisionComparison(t *testing.T) {
	manifest := Manifest{
		ID: "reading", Title: "Travel",
		Revision: Revision{ContentSHA256: "material1", QuestionsSHA256: "questions1"},
	}
	local := InstalledPack{Manifest: manifest, ZipSHA256: "zip1"}
	entry := CatalogEntry{ID: manifest.ID, Title: manifest.Title, Revision: manifest.Revision, SHA256: "zip2", Version: "rebuilt"}
	if local.Compare(entry) != Unchanged {
		t.Fatal("re-zipping identical files must not trigger updates")
	}
	entry.Facets = map[string]string{"Frequency": "high"}
	if local.Compare(entry) != DetailsChanged {
		t.Fatal("missed a frequency update")
	}
	entry.Facets = nil
	entry.ContentSHA256 = "material2"
	if local.Compare(entry) != DetailsChanged {
		t.Fatal("missed an explanation update")
	}
	entry.QuestionsSHA256 = "questions2"
	if local.Compare(entry) != QuestionsChanged {
		t.Fatal("missed an assessment update")
	}
	entry.Revision = Revision{}
	if local.Compare(entry) == Unchanged {
		t.Fatal("a catalog with only archive checksums can still report changes")
	}
}

func TestFailedUpdateKeepsPreviousEdition(t *testing.T) {
	dir := t.TempDir()
	m, err := NewManager(filepath.Join(dir, "packs"))
	if err != nil {
		t.Fatal(err)
	}
	path, digest := createSampleZip(t, dir, "original")
	p, err := m.InstallZip(path)
	if err != nil {
		t.Fatal(err)
	}
	if p.ZipSHA256 != digest || p.Manifest.ContentSHA256 == "" || p.Manifest.QuestionsSHA256 == "" {
		t.Fatal("missing local revision")
	}
	old, err := m.ReadAssetBytes("original", "test.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range []CatalogEntry{
		{ID: "original", SHA256: strings.Repeat("0", 64)},
		{ID: "original", SHA256: digest, Revision: Revision{ContentSHA256: strings.Repeat("b", 64)}},
		{ID: "original", SHA256: digest, Revision: Revision{QuestionsSHA256: strings.Repeat("a", 64)}},
		{ID: "incorrect", SHA256: digest},
	} {
		e.DownloadURL = path
		if _, err := m.DownloadAndInstall(t.Context(), e, nil); err == nil {
			t.Fatal("accepted mismatched catalog")
		}
	}
	if _, err := m.InstallZip(filepath.Join(dir, "not-found.zip")); err == nil {
		t.Fatal("accepted missing archive")
	}
	if err := os.WriteFile(path, []byte("truncated"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := m.InstallZip(path); err == nil {
		t.Fatal("accepted a truncated archive")
	}
	now, err := m.ReadAssetBytes("original", "test.json")
	if err != nil || sha256.Sum256(old) != sha256.Sum256(now) {
		t.Fatal("failure damaged original pack")
	}
	entries, err := m.ListInstalled()
	if err != nil || len(entries) != 1 || entries[0].Manifest.Revision != p.Manifest.Revision {
		t.Fatal("incorrect library after failed upgrade")
	}
	if err := m.ForgetRevision("../original"); err == nil {
		t.Fatal("invalid archive path accepted")
	}
	if _, err := m.LoadTest("original"); err != nil {
		t.Fatal(err)
	}
}
