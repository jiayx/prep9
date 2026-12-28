//go:build !js

package state

import (
	"path/filepath"
	"testing"
	"time"
)

func TestSQLiteRoundTrip(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "prep9.db")

	st, err := Load(dbPath)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	st.CandidateID = "IELTS-888888"
	st.CatalogURLs = []string{"https://example.com/catalog.json"}
	st.Settings = DisplaySettings{
		Contrast:      ContrastWhiteOnBlack,
		TextSize:      TextSizeLarge,
		Theme:         ThemeDark,
		WritingTarget: 6.5,
	}
	st.Attempts["cam15-t1"] = Attempt{
		TestID:           "cam15-t1",
		ListeningAnswers: map[int]string{1: "Jamieson"},
		ReadingAnswers:   map[int]string{1: "TRUE"},
		WritingTask1:     "Sample essay",
		RemainingSec:     map[string]int{"reading": 3200},
		UpdatedAt:        time.Now().Truncate(time.Millisecond),
	}
	st.History = []PracticeRecord{
		{
			ID:          "rec-1",
			TestID:      "cam15-t1",
			Title:       "Cambridge 15 Test 1",
			Section:     "reading",
			RawScore:    34,
			Total:       40,
			Band:        7.5,
			DurationSec: 2800,
			CompletedAt: time.Now().Add(-time.Hour).Truncate(time.Millisecond),
			ByType:      map[string]TypeStat{"tfng": {Correct: 8, Total: 10}},
		},
	}
	st.SelectVersion("cam15-t1", "first-edition")
	st.History[0].ContentSHA256 = "original"
	st.History[0].QuestionsSHA256 = "first-edition"
	if err := st.History[0].Capture(Submission{
		Attempt: st.Attempts["cam15-t1"],
		Marks:   map[int]Mark{1: {Correct: true, Answers: []string{"TRUE"}}},
	}); err != nil {
		t.Fatal(err)
	}
	st.Attempts["cam15-t1"].ReadingAnswers[1] = "FALSE"
	st.SelectVersion("cam15-t1", "second-edition")
	st.Vocab = []VocabItem{
		{
			ID:        "voc-1",
			Word:      "disinfectant",
			Context:   "widely used to make a disinfectant.",
			Note:      "消毒剂",
			TestID:    "cam15-t1",
			TestTitle: "Cambridge 15 Test 1",
			Mastered:  true,
			CreatedAt: time.Now().Truncate(time.Millisecond),
		},
	}
	if err := st.Save(); err != nil {
		t.Fatalf("Save failed: %v", err)
	}
	_ = st.Close()

	st2, err := Load(dbPath)
	if err != nil {
		t.Fatalf("re-Load failed: %v", err)
	}
	defer st2.Close()

	backup := filepath.Join(t.TempDir(), "backup.json")
	if err := st2.ExportTo(backup); err != nil {
		t.Fatal(err)
	}
	st2.CandidateID = "temporary"
	st2.Attempts = nil
	st2.History = nil
	st2.Versions = nil
	if err := st2.ImportFrom(backup); err != nil {
		t.Fatal(err)
	}

	if st2.CandidateID != "IELTS-888888" || st2.Settings.Theme != ThemeDark || st2.Settings.WritingTarget != 6.5 {
		t.Fatalf("SQLite settings mismatch: %+v", st2)
	}
	if st2.Versions["cam15-t1"] != "second-edition" || st2.LatestRecord("cam15-t1") != nil {
		t.Fatal("the old submission must not mark a new edition complete")
	}
	st2.SelectVersion("cam15-t1", "first-edition")
	if st2.Attempts["cam15-t1"].ReadingAnswers[1] != "FALSE" {
		t.Fatalf("SQLite attempts mismatch: %+v", st2.Attempts)
	}
	if len(st2.History) != 1 || st2.History[0].ByType["tfng"].Correct != 8 {
		t.Fatalf("SQLite history mismatch: %+v", st2.History)
	}
	rec := st2.LatestRecord("cam15-t1")
	if rec == nil || rec.ContentSHA256 != "original" {
		t.Fatal("missing original submission after backup import")
	}
	data, err := rec.Restore()
	if err != nil || data.Attempt.ReadingAnswers[1] != "TRUE" || !data.Marks[1].Correct {
		t.Fatalf("submitted responses changed after editing the draft: %+v (%v)", data, err)
	}
	if len(st2.Vocab) != 1 || !st2.Vocab[0].Mastered || st2.Vocab[0].Note != "消毒剂" {
		t.Fatalf("SQLite vocab mismatch: %+v", st2.Vocab)
	}
}

func TestFailedSaveDoesNotReplaceSubmission(t *testing.T) {
	path := filepath.Join(t.TempDir(), "prep9.db")
	st, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	st.History = []PracticeRecord{{ID: "a", TestID: "p1", QuestionsSHA256: "v1", CompletedAt: time.Now()}}
	if err := st.History[0].Capture(Submission{Attempt: Attempt{TestID: "p1"}}); err != nil {
		t.Fatal(err)
	}
	if err := st.Save(); err != nil {
		t.Fatal(err)
	}
	st.History[0].QuestionsSHA256 = "overwritten"
	st.History = append(st.History, st.History[0]) // duplicate primary key fails mid-transaction
	if err := st.Save(); err == nil {
		t.Fatal("expected duplicate history ID to fail")
	}
	reopened, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	if len(reopened.History) != 1 || reopened.History[0].QuestionsSHA256 != "v1" {
		t.Fatal("partial submission changes survived rollback")
	}
	if _, err := reopened.History[0].Restore(); err != nil {
		t.Fatal(err)
	}
}
