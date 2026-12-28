//go:build !js

package app

import (
	"archive/zip"
	"encoding/json/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/jiayx/prep9/internal/pack"
	"github.com/jiayx/prep9/internal/state"
)

const demoID = "p1-high-100"

func readingFixture(t *testing.T, frequency, prompt, answer string) pack.CatalogEntry {
	t.Helper()
	return readingEdition(t, demoID, frequency, prompt, answer)
}

func readingEdition(t *testing.T, id, frequency, prompt, answer string) pack.CatalogEntry {
	t.Helper()
	path := filepath.Join(t.TempDir(), id+".zip")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	w := zip.NewWriter(file)
	write := func(name string, value any) {
		t.Helper()
		f, err := w.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.MarshalWrite(f, value); err != nil {
			t.Fatal(err)
		}
	}
	manifest := pack.Manifest{ID: id, Kind: "reading-passage", Title: "Short journey", Book: "Reading P1", Facets: map[string]string{"Frequency": frequency, "Part": "P1"}}
	write("manifest.json", manifest)
	group := pack.QuestionGroup{ID: "g", Instruction: "Complete the notes. Write one word for each answer.", Questions: []pack.ExamQuestion{
		{Number: 7, Type: "fill", Prompt: prompt, Answers: []string{answer}},
		{Number: 8, Type: "fill", Prompt: "She visited _____.", Answers: []string{"town"}},
	}}
	if prompt != "_____" {
		group.Layout = "notes"
		group.NotesBlocks = []pack.NotesBlock{{Heading: strings.Replace(prompt, "_____", "{{7}}", 1), Bullets: []string{"She visited {{8}}."}}}
	}
	write("test.json", pack.IeltsTest{ID: id, Title: manifest.Title, Tags: []string{frequency},
		Reading: pack.ReadingSection{DurationMinutes: 20, Passages: []pack.ReadingPassage{{
			PartNumber: 1, Title: "The journey", Paragraphs: []pack.Paragraph{{Text: "A short story."}}, Groups: []pack.QuestionGroup{group},
		}}},
	})
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	return pack.CatalogEntry{ID: id, Title: manifest.Title, Kind: manifest.Kind, Book: manifest.Book, DownloadURL: path, Facets: manifest.Facets}
}

func TestBatchExcludesNewPacksAndIsolatesFailures(t *testing.T) {
	a := readingApp(t, t.TempDir())
	for _, id := range []string{"one", "two", "other"} {
		a.StartDownload(readingEdition(t, id, "low", "Arrived in _____.", "1900"))
	}
	var items []storeListItem
	for _, id := range []string{"one", "two", "new"} {
		items = append(items, storeListItem{Entry: readingEdition(t, id, "high", "Arrived in _____.", "1900")})
	}
	items[0].Entry.SHA256 = strings.Repeat("0", 64)
	a.updateShown(items)
	if !a.ToastIsErr || !strings.Contains(a.ToastMsg, "Updated 1 of 2") || a.updateBatch != 0 || a.packChanges != 0 {
		t.Fatal(a.ToastMsg)
	}
	if a.IsInstalled("new") || a.InstalledByID("other").Manifest.Facets["Frequency"] != "low" ||
		a.InstalledByID("one").Manifest.Facets["Frequency"] != "low" || a.InstalledByID("two").Manifest.Facets["Frequency"] != "high" {
		t.Fatal("batch must leave failed, unselected and uninstalled packs alone")
	}
}

func readingApp(t *testing.T, root string) *App {
	t.Helper()
	mgr, err := pack.NewManager(filepath.Join(root, "packs"))
	if err != nil {
		t.Fatal(err)
	}
	st, err := state.Load(filepath.Join(root, "state.db"))
	if err != nil {
		t.Fatal(err)
	}
	a := New(mgr, st)
	t.Cleanup(func() { a.Audio.Close(); _ = st.Close() })
	if a.ToastIsErr {
		t.Fatal(a.ToastMsg)
	}
	return a
}

func TestReadingHistoryPinsOriginalPaperAndEachSubmission(t *testing.T) {
	root := t.TempDir()
	a := readingApp(t, root)
	first := readingFixture(t, "high", "Arrived in _____.", "1900")
	a.StartDownload(first)
	a.OpenTest(demoID, "reading", "single")
	if a.ActiveTest == nil {
		t.Fatal(a.ToastMsg)
	}
	att := a.activeAttempt()
	note := "first note"
	att.Annotations = []state.Annotation{{Text: "journey", Note: &note}}
	att.ReadingAnswers[7], att.ReadingAnswers[8] = "1900", "town"
	att.RemainingSec["reading"] = 933
	a.saveAttempt(att)
	if !a.RecordPracticeSubmission("reading") {
		t.Fatal(a.ToastMsg)
	}
	one := a.State.History[0]
	note = "second note"
	att.ReadingAnswers[7] = "1980"
	a.saveAttempt(att)
	if !a.RecordPracticeSubmission("reading") {
		t.Fatal(a.ToastMsg)
	}
	two := a.State.History[0]
	if two.ID == one.ID || one.ContentSHA256 == "" || one.ContentSHA256 != two.ContentSHA256 {
		t.Fatal("the same exercise must have two independent records sharing one revision")
	}
	a.Screen = ScreenHome
	a.StartDownload(readingFixture(t, "低频", "Arrived in _____.", "1900"))
	if a.ToastIsErr || a.State.LatestRecord(demoID) == nil || a.State.Attempts[demoID].ReadingAnswers[7] != "1980" {
		t.Fatal("a frequency update changed the active sheet", a.ToastMsg)
	}
	a.StartDownload(readingFixture(t, "低频", "Returned in _____.", "1920"))
	if a.ToastIsErr || a.State.LatestRecord(demoID) != nil {
		t.Fatal("a different exam must start fresh", a.ToastMsg)
	}
	if _, exists := a.State.Attempts[demoID]; exists {
		t.Fatal("reused answers for a changed key")
	}
	if err := a.State.Close(); err != nil {
		t.Fatal(err)
	}
	a = readingApp(t, root)
	a.ResetTest(demoID, "")
	if err := a.Packs.RemovePack(demoID); err != nil {
		t.Fatal(err)
	}
	a.RefreshInstalled()
	for _, tc := range []struct {
		record       state.PracticeRecord
		score        int
		answer, note string
	}{{one, 2, "1900", "first note"}, {two, 1, "1980", "second note"}} {
		a.OpenHistory(tc.record.ID)
		if a.historyReview == nil || a.historyReview.record.ID != tc.record.ID {
			t.Fatal(a.ToastMsg)
		}
		saved := a.activeAttempt()
		r := a.reviewScore("reading", saved)
		if r.RawScore != tc.score || r.Total != 2 || r.Details[0].UserAnswer != tc.answer || r.Details[0].CorrectAnswers[0] != "1900" ||
			*saved.Annotations[0].Note != tc.note || saved.RemainingSec["reading"] != 933 {
			t.Fatal("historical answers, key, grade, note or timer changed")
		}
	}
	a.Screen = ScreenHome
	a.StartDownload(first)
	if a.State.Attempts[demoID].ReadingAnswers[7] != "1980" {
		t.Fatal("reinstalling the original edition should restore its draft")
	}
	a.deleteHistory(one)
	key := pack.ArchiveID(one.ContentSHA256)
	if _, err := a.Packs.LoadTest(key); err != nil {
		t.Fatal("removed shared review files too early", err)
	}
	a.deleteHistory(two)
	if _, err := a.Packs.LoadTest(key); err == nil {
		t.Fatal("unused revision was not released")
	}
	if _, err := a.Packs.LoadTest(demoID); err != nil {
		t.Fatal("deleting a record removed installed files")
	}
}

func TestDraftKeepsOnlyVerifiedProgress(t *testing.T) {
	a := readingApp(t, t.TempDir())
	a.StartDownload(readingFixture(t, "high", "_____", "1900"))
	a.OpenTest(demoID, "reading", "single")
	att := a.activeAttempt()
	att.ReadingAnswers[8] = "town"
	att.Annotations = []state.Annotation{{ContainerID: "reading-p1-fill-8", Text: "visited", StartOffset: 4, EndOffset: 11}}
	a.saveAttempt(att)
	a.Screen = ScreenHome
	a.ImportLocalZip(readingFixture(t, "medium", "_____ — arrived", "1900").DownloadURL)
	now := a.State.Attempts[demoID]
	if a.ToastIsErr || now.ReadingAnswers[8] != "town" || len(now.Annotations) != 1 {
		t.Fatal("lost compatible draft", a.ToastMsg)
	}
	ann := now.Annotations[0]
	if ann.ContainerID != "g-nb-0-0" || ann.StartOffset != 6 || ann.EndOffset != 13 {
		t.Fatalf("note did not move with its original words: %+v", ann)
	}
	a.StartDownload(readingFixture(t, "medium", "_____ — arrived", "1982"))
	if _, ok := a.State.Attempts[demoID]; ok {
		t.Fatal("a changed answer key must not reuse even a partial attempt")
	}
}

func TestOlderSummaryRecoveryRequiresEvidence(t *testing.T) {
	a := readingApp(t, t.TempDir())
	a.StartDownload(readingFixture(t, "high", "_____ — arrived", "1900"))
	now := time.Now()
	att := a.State.GetOrCreateAttempt(demoID)
	att.ReadingAnswers[8] = "town"
	att.UpdatedAt = now
	a.State.Attempts[demoID] = *att
	recent := state.PracticeRecord{ID: "new", TestID: demoID, Section: "reading", RawScore: 1, Total: 2,
		CompletedAt: now.Add(10 * time.Millisecond), ByType: map[string]state.TypeStat{"fill": {Correct: 1, Total: 2}}}
	older := recent
	older.ID, older.CompletedAt = "old", now.Add(-time.Hour)
	a.State.History = []state.PracticeRecord{recent, older}
	a.RefreshInstalled()
	if len(a.State.History[0].Submission) == 0 || len(a.State.History[1].Submission) != 0 {
		t.Fatal("only the matching last submission should be restored")
	}
	a.OpenHistory(older.ID)
	if a.historyReview != nil || !strings.Contains(a.ToastMsg, "original score") {
		t.Fatal("a score alone is not a review")
	}
	a.ResetTest(demoID, "")
	a.OpenHistory(recent.ID)
	if a.historyReview == nil || a.activeAttempt().ReadingAnswers[8] != "town" {
		t.Fatal("recovered sheet unavailable after reset")
	}
}

func TestLibraryFrequencyAndCatalogUpdates(t *testing.T) {
	a := readingApp(t, t.TempDir())
	entry := readingFixture(t, "low", "_____ — arrived", "1900")
	a.StartDownload(entry)
	// The permanent source ID says high, while this month's ranking says low.
	if got := libraryFrequencies(a.Installed); !slices.Equal(got, []string{allFrequencies, "低频"}) {
		t.Fatal(got)
	}
	when := "2026-12-21T09:58:17.350371+00:00"
	entry.QuestionsSHA256 = strings.Repeat("a", 64)
	a.State.CatalogURLs = []string{"demo"}
	a.Catalogs["demo"] = &pack.Catalog{SourceName: "Reading", UpdatedAt: when, Packs: []pack.CatalogEntry{entry}}
	if a.updateCount() != 1 || catalogTime("bad") != "" || !strings.HasPrefix(catalogTime(when), "Generated ") {
		t.Fatal("incorrect update status")
	}
	win := ui.NewTester(a.View, 1100, 780)
	defer win.Close()
	win.Frame()
	if !slices.Contains(win.Texts(), "低频") {
		t.Fatal("missing frequency on card")
	}
	a.LibraryCompact = true
	a.page.Notify()
	win.Frame()
	if !slices.Contains(win.Texts(), "低频") {
		t.Fatal("missing frequency in list")
	}
	a.HomeTab, a.StoreStatus = string(HomeTabStore), "updates"
	a.page.Notify()
	win.Frame()
	for _, want := range []string{"Questions changed", "Update", catalogTime(when)} {
		if !slices.Contains(win.Texts(), want) {
			t.Fatalf("missing %q in %q", want, win.Texts())
		}
	}
}
