//go:build !js

package pack_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jiayx/prep9/internal/pack"
	"github.com/jiayx/prep9/internal/scoring"
)

// The publisher runs this against the complete locally built catalog before
// uploading any assets. No upstream passages or answers live in this repository.
func TestGeneratedReadingCatalog(t *testing.T) {
	path := os.Getenv("PREP9_READING_CATALOG")
	if path == "" {
		t.Skip("set PREP9_READING_CATALOG to the generated catalog.json")
	}
	manager, err := pack.NewManager(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	cat, err := manager.FetchCatalog(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := time.Parse(time.RFC3339, cat.UpdatedAt); err != nil || len(cat.Packs) == 0 {
		t.Fatal("empty catalog or invalid update time")
	}
	seen := map[string]bool{}
	total := 0
	for _, entry := range cat.Packs {
		if seen[entry.ID] || entry.ID == "" || entry.DownloadURL != filepath.Join(filepath.Dir(path), entry.ID+".zip") {
			t.Fatalf("unrecognized or duplicate entry %q", entry.ID)
		}
		seen[entry.ID] = true
		if entry.QuestionsSHA256 == "" || entry.ContentSHA256 == "" || entry.SHA256 == "" {
			t.Fatalf("%s: missing checksums", entry.ID)
		}
		p, err := manager.DownloadAndInstall(t.Context(), entry, nil)
		if err != nil {
			t.Fatalf("%s: %v", entry.ID, err)
		}
		if p.Compare(entry) != pack.Unchanged {
			t.Fatalf("%s: an installed pack must match its own catalog", entry.ID)
		}
		test, err := manager.LoadTest(entry.ID)
		if err != nil || len(test.Reading.Passages) != 1 || len(test.Reading.Passages[0].Paragraphs) == 0 {
			t.Fatalf("%s: missing reading passage (%v)", entry.ID, err)
		}
		answers := map[int]string{}
		for _, g := range test.Reading.Passages[0].Groups {
			shared := scoring.IsSharedMultiGroup(g)
			for i, q := range g.Questions {
				if q.Number <= 0 || answers[q.Number] != "" || len(q.Answers) == 0 || strings.TrimSpace(q.Prompt) == "" {
					t.Fatalf("%s Q%d: duplicate, missing prompt or empty key", entry.ID, q.Number)
				}
				answer := q.Answers[0]
				if shared && len(q.Answers) == len(g.Questions) {
					answer = q.Answers[i]
				} else if !shared && q.Type == "multi" {
					answer = strings.Join(q.Answers, ",")
				}
				if q.Type == "match" || q.Type == "mcq" || q.Type == "multi" {
					for _, key := range q.Answers {
						if !slices.ContainsFunc(q.Options, func(opt pack.QuestionOption) bool {
							return strings.EqualFold(opt.Value, key)
						}) {
							t.Fatalf("%s Q%d: answer unavailable in controls", entry.ID, q.Number)
						}
					}
				}
				answers[q.Number] = answer
			}
		}
		result := scoring.ScoreReading(test, answers)
		if result.Total == 0 || result.Total != len(answers) || result.RawScore != result.Total {
			t.Fatalf("%s: official keys yield %d/%d for %d items", entry.ID, result.RawScore, result.Total, len(answers))
		}
		total += result.Total
	}
	t.Logf("Installed and scored %d questions across %d reading packs", total, len(cat.Packs))
}
