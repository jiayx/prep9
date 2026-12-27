//go:build !js

package app

import (
	"fmt"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/egoist/mygo/audio"
	"github.com/egoist/mygo/ui"
	"github.com/jiayx/prep9/internal/pack"
	"github.com/jiayx/prep9/internal/scoring"
	"github.com/jiayx/prep9/internal/state"
)

func TestReviewTranscriptVisibility(t *testing.T) {
	a := New(&pack.Manager{RootDir: t.TempDir()}, &state.AppState{})
	defer a.Audio.Close()
	a.ActiveTest = &pack.IeltsTest{Listening: pack.ListeningSection{Parts: []pack.ListeningPart{{
		PartNumber: 1,
		Transcript: []pack.TranscriptLine{
			{Kind: pack.TranscriptInstruction, Speaker: "Narrator", Text: "Listen."},
			{Kind: pack.TranscriptExample, Speaker: "Caller", Text: "Hello."},
			{Speaker: "Caller", Text: "Hello."},
		},
	}}}}
	a.ActiveTimings = pack.TestTimings{"1": {
		{Start: 2, End: 3, Words: []pack.WordTiming{{2, 3}}},
		{Start: 5, End: 6, Words: []pack.WordTiming{{5, 6}}},
		{Start: 9, End: 10, Words: []pack.WordTiming{{9, 10}}},
	}}
	screen := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(appThemeFor("light"))
		a.viewResultsListening(c, scoring.SectionScore{})
	}, 1280, 780)
	for _, step := range []struct {
		click                 string
		instructions, example bool
	}{
		{"", true, true},
		{"Instructions", false, true},
		{"Example", false, false},
		{"Instructions", true, false},
		{"Example", true, true},
	} {
		if step.click != "" {
			if err := screen.Click(step.click); err != nil {
				t.Fatal(err)
			}
		}
		screen.Frame()
		for stamp, want := range map[string]bool{"00:02": step.instructions, "00:05": step.example, "00:09": true} {
			if _, visible := screen.Find(stamp); visible != want {
				t.Fatalf("after %q, expected %q visible=%t, rendered %v", step.click, stamp, want, screen.Texts())
			}
		}
	}
}

// Check the data a user will actually review. The client must not try to
// reconstruct missing dialogue or silently shift malformed timings at runtime.
func checkTranscript(lines []pack.TranscriptLine, timings []pack.AlignedLineTiming, duration float64) error {
	if len(lines) == 0 || len(lines) != len(timings) {
		return fmt.Errorf("%d transcript lines, %d timing rows", len(lines), len(timings))
	}
	var previousEnd float64
	for i, line := range lines {
		row := timings[i]
		n := len(strings.Fields(line.Text))
		if n == 0 || n != len(row.Words) {
			return fmt.Errorf("line %d has %d words and %d intervals", i+1, n, len(row.Words))
		}
		if row.Start != row.Words[0][0] || row.End != row.Words[n-1][1] {
			return fmt.Errorf("line %d bounds differ from its word timings", i+1)
		}
		for j, interval := range row.Words {
			start, end := interval[0], interval[1]
			if !(previousEnd <= start && start < end && end <= duration) {
				return fmt.Errorf("line %d word %d has interval %v after %.3fs in %.3fs of audio",
					i+1, j+1, interval, previousEnd, duration)
			}
			previousEnd = end
		}
	}
	return nil
}

func TestTranscriptTimingContract(t *testing.T) {
	lines := []pack.TranscriptLine{{Text: "One two"}, {Text: "Three"}}
	valid := []pack.AlignedLineTiming{
		{Start: 1, End: 2, Words: []pack.WordTiming{{1, 1.5}, {1.5, 2}}},
		{Start: 35, End: 36, Words: []pack.WordTiming{{35, 36}}},
	}
	if err := checkTranscript(lines, valid, 36); err != nil {
		t.Fatal(err)
	}
	for name, first := range map[string]pack.AlignedLineTiming{
		"missing word": {Start: 1, End: 2, Words: []pack.WordTiming{{1, 2}}},
		"zero length":  {Start: 1, End: 2, Words: []pack.WordTiming{{1, 1}, {1, 2}}},
		"overlap":      {Start: 1, End: 2, Words: []pack.WordTiming{{1, 1.6}, {1.5, 2}}},
		"wrong bounds": {Start: 1, End: 3, Words: valid[0].Words},
		"out of order": {Start: 1, End: 36, Words: []pack.WordTiming{{1, 2}, {2, 36}}},
		"invalid time": {Start: 1, End: 2, Words: []pack.WordTiming{{1, math.NaN()}, {1.5, 2}}},
	} {
		if err := checkTranscript(lines, []pack.AlignedLineTiming{first, valid[1]}, 36); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
	if checkTranscript(lines, valid[:1], 36) == nil || checkTranscript(lines, valid, 35) == nil {
		t.Error("missing row or timestamp beyond audio was accepted")
	}
}

// Sample actual frame times around each onset. A valid, positive interval
// can still be too short to reach the screen at a particular playback rate.
func checkHighlightFrames(t *testing.T, rows []pack.AlignedLineTiming) {
	t.Helper()
	const fps = 30
	for _, speed := range []float64{0.85, 1, 1.15, 1.25} {
		step := speed / fps
		for li, row := range rows {
			for wi, interval := range row.Words {
				start := interval[0]
				limit := start + maxWordDelay*speed + step
				for frame := math.Ceil(start / step); ; frame++ {
					position := frame * step
					line, word := transcriptHighlight(rows, position, speed)
					if line == li && word == wi {
						break
					}
					if position >= limit || line > li || (line == li && word > wi) {
						t.Errorf("line %d word %d at %.2fs missed at %gx, %d fps", li+1, wi+1, start, speed, fps)
						break
					}
				}
			}
		}
	}
}

// TestListeningPacks is opt-in. Point PREP9_LISTENING_PACKS at a directory of
// extracted, word-synced packs. No recordings or exam text belong in git.
func TestListeningPacks(t *testing.T) {
	root := os.Getenv("PREP9_LISTENING_PACKS")
	if root == "" {
		t.Skip("set PREP9_LISTENING_PACKS to check external listening packs")
	}
	mgr := &pack.Manager{RootDir: root}
	installed, err := mgr.ListInstalled()
	if err != nil {
		t.Fatal(err)
	}
	parts := 0
	for _, item := range installed {
		id := item.Manifest.ID
		test, err := mgr.LoadTest(id)
		if err != nil {
			t.Errorf("%s: %v", id, err)
			continue
		}
		timings, err := mgr.LoadTimings(id)
		if err != nil {
			t.Errorf("%s: %v", id, err)
			continue
		}
		details := scoring.ScoreListening(test, nil).Details
		for _, part := range test.Listening.Parts {
			parts++
			t.Run(fmt.Sprintf("%s/p%d", id, part.PartNumber), func(t *testing.T) {
				file, err := os.Open(mgr.ResolveAsset(id, part.AudioURL))
				if err != nil {
					t.Fatal(err)
				}
				defer file.Close()
				dec, _, err := audio.NewDecoder(file)
				if err != nil {
					t.Fatal(err)
				}
				duration := float64(dec.Len()) / float64(dec.SampleRate())
				t.Logf("decoded duration %.6fs", duration)
				rows := timings[strconv.Itoa(part.PartNumber)]
				if err := checkTranscript(part.Transcript, rows, duration); err != nil {
					t.Fatal(err)
				}
				checkHighlightFrames(t, rows)
				last := part.PartNumber * 10
				anchors, _, _, badges := locateListeningQuestions(part.Transcript, details, last-9, last, 0)
				samples := make([]float32, 2048*dec.Channels())
				for _, group := range part.Groups {
					for _, q := range group.Questions {
						a, ok := anchors[q.Number]
						if !ok || !slices.Contains(badges[a.LineIdx][a.WordStart], q.Number) {
							t.Errorf("Q%d has no transcript anchor", q.Number)
							continue
						}
						if part.Transcript[a.LineIdx].IsPrompt() {
							t.Errorf("Q%d points into instructions or a worked example", q.Number)
						}
						start := rows[a.LineIdx].Words[a.WordStart][0]
						frame := math.Round(start * float64(dec.SampleRate()))
						if err := dec.SetPosition(int64(frame)); err != nil {
							t.Errorf("Q%d seek: %v", q.Number, err)
							continue
						}
						if n, err := dec.Read(samples); n == 0 || err != nil {
							t.Errorf("Q%d decoded %d samples at %.2fs: %v", q.Number, n, start, err)
						}
						t.Logf("Q%d line %d word %d at %.2fs", q.Number, a.LineIdx+1, a.WordStart+1, start)
					}
				}
			})
		}
	}
	if parts == 0 {
		t.Fatal("no listening parts found")
	}
}
