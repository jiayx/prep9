package app

import (
	"testing"

	"github.com/jiayx/prep9/internal/pack"
	"github.com/jiayx/prep9/internal/scoring"
)

func TestTranscriptQuestionsSkipInstructionsAndWorkedExample(t *testing.T) {
	lines := []pack.TranscriptLine{
		{Kind: pack.TranscriptInstruction, Text: "You will hear about the orchard."},
		{Kind: pack.TranscriptExample, Text: "The orchard opens on Monday."},
		{Text: "The orchard opens on Monday."},
		{Kind: pack.TranscriptInstruction, Text: "Check your answers now."},
	}
	details := []scoring.QuestionResult{
		{Number: 1, Explanation: "The speaker says “The orchard opens”."},
		{Number: 2, CorrectAnswers: []string{"Monday"}},
		{Number: 3, CorrectAnswers: []string{"answers"}},
	}
	targets, numbers, _, badges := locateListeningQuestions(lines, details, 1, 3, 1)
	if len(targets) != 2 || targets[1].LineIdx != 2 || targets[2].LineIdx != 2 || targets[2].WordStart != 4 {
		t.Fatalf("incorrect evidence positions: %+v", targets)
	}
	for _, li := range []int{0, 1, 3} {
		if len(numbers[li]) != 0 || len(badges[li]) != 0 {
			t.Errorf("unassessed line %d has question markers", li)
		}
	}
}

func TestTranscriptHighlightPauses(t *testing.T) {
	rows := []pack.AlignedLineTiming{
		{Start: 1, End: 2.7, Words: []pack.WordTiming{{1, 1.2}, {1.35, 1.6}, {2.3, 2.7}}},
		{Start: 2.8, End: 3, Words: []pack.WordTiming{{2.8, 3}}},
		{Start: 7, End: 9},
	}
	for _, tc := range []struct {
		position   float64
		line, word int
	}{
		{0.999, -1, -1}, // no advance before speech
		{1, 0, 0},
		{1.349, 0, 0}, // short pause
		{1.35, 0, 1},
		{1.839, 0, 1},
		{1.841, -1, -1}, // clear both word and line in a long pause
		{2.299, -1, -1},
		{2.3, 0, 2},
		{2.799, 0, 2}, // short pause across speakers
		{2.8, 1, 0},
		{3.241, -1, -1},
		{7.2, 2, -1}, // line timings only
		{9.3, -1, -1},
		{1.4, 0, 1}, // seek back
	} {
		gotLine, gotWord := transcriptHighlight(rows, tc.position, 1)
		if gotLine != tc.line || gotWord != tc.word {
			t.Errorf("at %.3fs got (%d,%d), want (%d,%d)", tc.position, gotLine, gotWord, tc.line, tc.word)
		}
	}
	if line, word := transcriptHighlight(nil, 10, 1); line != -1 || word != -1 {
		t.Fatal("highlight with no timings")
	}
}

func TestTranscriptHighlightShortWords(t *testing.T) {
	rows := []pack.AlignedLineTiming{
		{Start: 0.8, End: 1.02, Words: []pack.WordTiming{{0.8, 1}, {1, 1.02}}},
		{Start: 1.02, End: 2, Words: []pack.WordTiming{{1.02, 1.3}, {1.3, 1.3}, {1.3, 2}}},
	}
	for _, speed := range []float64{0.85, 1, 1.15, 1.25} {
		// Vary the phase of frame presentation relative to word boundaries.
		for _, fps := range []float64{15, 30, 60} {
			for phase := range 10 {
				seen := map[[2]int]bool{}
				for frame := 0; frame < 3*int(fps); frame++ {
					position := (float64(frame) + float64(phase)/10) * speed / fps
					line, word := transcriptHighlight(rows, position, speed)
					if word < 0 {
						continue
					}
					if position < rows[line].Words[word][0] {
						t.Fatalf("early highlight at %.3fs, line %d word %d", position, line, word)
					}
					seen[[2]int{line, word}] = true
				}
				if len(seen) != 5 {
					t.Errorf("at %gx, %g fps, phase %d, saw %v", speed, fps, phase, seen)
				}
			}
		}
	}
}

func TestTranscriptHighlightCatchesUp(t *testing.T) {
	row := pack.AlignedLineTiming{End: 2}
	for i := range 20 {
		row.Words = append(row.Words, pack.WordTiming{float64(i) / 100, float64(i+1) / 100})
	}
	row.Words = append(row.Words, pack.WordTiming{0.2, 2})
	if _, word := transcriptHighlight([]pack.AlignedLineTiming{row}, 0.301, 1); word != 20 {
		t.Fatalf("still on word %d after a burst of short words", word)
	}
}
