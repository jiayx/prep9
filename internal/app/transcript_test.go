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
	targets, numbers, _, badges := locateListeningQuestions(lines, details, 1, 3)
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
	clock := playbackState{speed: 1}
	rows := []pack.AlignedLineTiming{
		{Start: 1, End: 2.7, Words: []pack.WordTiming{{1, 1.2}, {1.35, 1.6}, {2.3, 2.7}}},
		{Start: 2.8, End: 3, Words: []pack.WordTiming{{2.8, 3}}},
		{Start: 7, End: 9, Words: []pack.WordTiming{{7, 7.4}, {8.6, 9}}},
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
		{1.841, 0, -1}, // retain the line, clear the word in a long pause
		{2.299, 0, -1},
		{2.3, 0, 2},
		{2.799, 0, 2}, // short pause across speakers
		{2.8, 1, 0},
		{3.241, 1, -1},
		{7.2, 2, 0},
		{8.2, 2, -1},
		{8.6, 2, 1},
		{9.3, 2, -1},
		{1.4, 0, 1}, // seek back
	} {
		cursor := clock.transcriptAt(rows, tc.position)
		gotLine, gotWord := cursor.line, cursor.highlightedWord()
		if gotLine != tc.line || gotWord != tc.word {
			t.Errorf("at %.3fs got (%d,%d), want (%d,%d)", tc.position, gotLine, gotWord, tc.line, tc.word)
		}
	}
	if c := clock.transcriptAt(nil, 10); c.line != -1 || c.word != -1 {
		t.Fatal("highlight with no timings")
	}
	if c := clock.transcriptAt(rows, 2); !c.inGap || c.line != 0 || c.word != 1 {
		t.Fatalf("seek into silence lost the last spoken word: %+v", c)
	}
}

func TestTranscriptSeekSkipsPreviousHold(t *testing.T) {
	rows := []pack.AlignedLineTiming{
		{Start: 1, End: 1.5, Words: []pack.WordTiming{{1, 1.04}, {1.04, 1.5}}},
	}
	clock := playbackState{playing: true, speed: 1}
	if clock.transcriptAt(rows, 1.04).word != 0 {
		t.Fatal("continuous playback lost a short word")
	}
	clock.playing = false
	if clock.transcriptAt(rows, 1.04).word != 0 {
		t.Fatal("pausing moved the highlight")
	}
	clock.scrubbing = true
	if clock.transcriptAt(rows, 1.04).word != 1 {
		t.Fatal("scrub preview still highlights the previous word")
	}
	clock.scrubbing, clock.seekStart = false, 1.04
	if clock.transcriptAt(rows, 1.04).word != 1 {
		t.Fatal("paused seek still highlights the previous word")
	}
	clock.playing = true
	if clock.transcriptAt(rows, 1.05).word != 1 {
		t.Fatal("resuming playback moved back to a skipped word")
	}
}

func TestTranscriptHighlightShortWords(t *testing.T) {
	rows := []pack.AlignedLineTiming{
		{Start: 0.8, End: 1.02, Words: []pack.WordTiming{{0.8, 1}, {1, 1.02}}},
		{Start: 1.02, End: 2, Words: []pack.WordTiming{{1.02, 1.3}, {1.3, 1.301}, {1.301, 2}}},
	}
	for _, speed := range []float64{0.85, 1, 1.15, 1.25} {
		clock := playbackState{playing: true, speed: speed}
		// Vary the phase of frame presentation relative to word boundaries.
		for _, fps := range []float64{15, 30, 60} {
			for phase := range 10 {
				seen := map[[2]int]bool{}
				for frame := 0; frame < 3*int(fps); frame++ {
					position := (float64(frame) + float64(phase)/10) * speed / fps
					cursor := clock.transcriptAt(rows, position)
					line, word := cursor.line, cursor.highlightedWord()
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
	clock := playbackState{playing: true, speed: 1}
	if word := clock.transcriptAt([]pack.AlignedLineTiming{row}, 0.301).highlightedWord(); word != 20 {
		t.Fatalf("still on word %d after a burst of short words", word)
	}
}
