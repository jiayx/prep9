//go:build !js

package app

import (
	"bytes"
	"fmt"
	"io"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/audio"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/jiayx/prep9/internal/pack"
	"github.com/jiayx/prep9/internal/scoring"
	"github.com/jiayx/prep9/internal/state"
)

func TestPlaybackControls(t *testing.T) {
	a := New(&pack.Manager{RootDir: t.TempDir()}, &state.AppState{})
	defer a.Audio.Close()
	space := false
	screen := ui.NewTester(func() {
		ui.Current().SetTheme(appThemeFor("light"))
		ui.Shortcut(0, ui.KeySpace, func() { space = true })
		ui.Row().Style(style.Width(style.Fill)).Children(func() {
			a.viewSpeedButton("speed")
			a.viewAudioScrubSlider("seek", 0, style.Palette.Text, style.Palette.Text, true)
		})
	}, 620, 160)
	defer screen.Close()
	screen.Frame()
	button, ok := screen.Find("1x")
	if !ok {
		t.Fatal("missing playback speed button")
	}
	for _, label := range []string{"1x", "1.15x", "1.25x", "0.85x"} {
		if r, ok := screen.Find(label); !ok || r != button {
			t.Fatalf("speed %s changed button bounds from %v to %v", label, button, r)
		}
		if err := screen.Click(label); err != nil {
			t.Fatal(err)
		}
		space = false
		screen.Key(0, ui.KeySpace)
		screen.Frame()
		if !space {
			t.Fatalf("clicking %s captured the playback shortcut", label)
		}
	}
	if a.Audio.Speed() != 1 {
		t.Fatal("speed cycle did not return to 1x")
	}
	a.playback.Set(playbackState{duration: 7 * time.Minute, speed: 1})
	trackAt := func(seconds float64) ui.Rect {
		a.playTime.Set(seconds)
		screen.Frame()
		rect, ok := screen.Find("Playback position")
		if !ok || rect.W <= 0 {
			t.Fatal("missing seek slider")
		}
		return rect
	}
	if before, after := trackAt(79.47), trackAt(80.15); before != after {
		t.Fatalf("elapsed time moved the slider from %v to %v", before, after)
	}
}

func TestInlineTranscriptBadge(t *testing.T) {
	a := New(&pack.Manager{RootDir: t.TempDir()}, &state.AppState{})
	defer a.Audio.Close()
	var located int
	screen := ui.NewTester(func() {
		ui.Current().SetTheme(appThemeFor("light"))
		v := transcriptView{
			app: a, part: 3, palette: workspacePalette(),
			owners: [][]listeningEvidence{{{}, {primary: 22}}}, badges: map[int]map[int][]int{0: {1: {22}}},
			targets:      make([][]ui.Element, 1),
			locateAnswer: func(n int) { located = n },
		}
		active := ui.NewMemo(func() int { return -1 })
		v.words(0, pack.TranscriptLine{Text: "One two."}, nil, active)
	}, 300, 100)
	defer screen.Close()
	if err := screen.Click("Q22"); err != nil {
		t.Fatal(err)
	}
	if located != 22 {
		t.Fatalf("inline badge located Q%d, want Q22", located)
	}
	if err := screen.Click("two."); err != nil {
		t.Fatal(err)
	}
	if a.ReviewFocusQ.Peek() != 22 {
		t.Fatal("evidence word lost its click target next to the badge")
	}
}

func listeningReviewScreen(t *testing.T, a *App, score scoring.SectionScore, width, height float32) *ui.Tester {
	t.Helper()
	screen := ui.NewTester(func() {
		ui.Current().SetTheme(appThemeFor("light"))
		a.viewResultsListening(score)
	}, width, height)
	t.Cleanup(screen.Close)
	screen.Frame()
	return screen
}

func TestTranscriptCopySkipsControlsButKeepsSpokenNumbers(t *testing.T) {
	a := New(&pack.Manager{RootDir: t.TempDir()}, &state.AppState{})
	defer a.Audio.Close()
	const first = "Visit Café Central after lunch."
	const second = "Take the Q23 bus."
	a.ActiveTest = &pack.IeltsTest{Listening: pack.ListeningSection{Parts: []pack.ListeningPart{{
		PartNumber: 1,
		Transcript: []pack.TranscriptLine{
			{Speaker: "Rosa", Text: first},
			{Speaker: "Sam", Text: second},
		},
	}}}}
	score := scoring.SectionScore{Details: []scoring.QuestionResult{
		{Number: 1, CorrectAnswers: []string{"lunch"}, Explanation: "Rosa says “after lunch”."},
		{Number: 2, CorrectAnswers: []string{"bus"}, Explanation: "Sam says “the Q23 bus”."},
	}}
	screen := listeningReviewScreen(t, a, score, 1280, 680)
	start, startOK := screen.Find("Café")
	end, endOK := screen.Find("lunch.")
	if !startOK || !endOK {
		t.Fatalf("missing transcript words in %v", screen.Texts())
	}
	screen.Drag(ui.Point{X: start.X + 1, Y: start.Center().Y}, ui.Point{X: end.X + end.W - 1, Y: end.Center().Y})
	screen.Key(ui.Cmd, ui.KeyC)
	if got := screen.Clipboard(); got != "Café Central after lunch." {
		t.Fatalf("partial copy across an inline badge: %q", got)
	}
	screen.Command("selectAll")
	screen.Command("copy")
	if got := screen.Clipboard(); got != first+"\n"+second {
		t.Fatalf("copy across speakers: %q", got)
	}
}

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
	screen := listeningReviewScreen(t, a, scoring.SectionScore{}, 1280, 780)
	if _, found := screen.Find("Word-Synced"); found {
		t.Fatal("redundant sync label is visible")
	}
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
	screen.Key(0, ui.KeySpace)
	if !a.ShowExamples.Peek() {
		t.Fatal("Space toggled the clicked checkbox instead of playback")
	}
	for range 8 {
		screen.Key(0, ui.KeyTab)
		if screen.Focused("Example") {
			break
		}
	}
	if !screen.Focused("Example") {
		t.Fatal("cannot reach Example with Tab")
	}
	screen.Key(0, ui.KeySpace)
	if a.ShowExamples.Peek() {
		t.Fatal("Space should toggle a keyboard-focused checkbox")
	}
}

func TestPausedTranscriptKeepsItsPlace(t *testing.T) {
	a := New(&pack.Manager{RootDir: t.TempDir()}, &state.AppState{})
	defer a.Audio.Close()
	part := pack.ListeningPart{PartNumber: 2, Transcript: []pack.TranscriptLine{
		{Kind: pack.TranscriptInstruction}, {Kind: pack.TranscriptExample}, {}, {Kind: pack.TranscriptInstruction}, {},
	}}
	var rows []pack.AlignedLineTiming
	for _, start := range []float64{1, 3, 5, 7, 12} {
		rows = append(rows, pack.AlignedLineTiming{Start: start, End: start + 1, Words: []pack.WordTiming{{start, start + 1}}})
	}
	check := func(position float64, line, word int) {
		t.Helper()
		a.playTime.Set(position)
		got := a.reviewCursor(&part, rows)
		if got.line != line || got.highlightedWord() != word {
			t.Fatalf("at %gs, cursor %+v, want line %d and word %d", position, got, line, word)
		}
	}
	a.playback.Set(playbackState{part: 2, speed: 1, playing: true})
	check(5.5, 2, 0)
	a.playback.Set(playbackState{part: 2, speed: 1})
	check(5.5, 2, 0)
	check(6.1, 2, 0)
	check(6.8, 2, -1)
	check(7.1, 3, 0)
	a.ShowInstructions.Set(false)
	a.ShowExamples.Set(false)
	check(7.1, 2, -1)
	check(11.9, 2, -1)
	check(12.1, 4, 0)
	check(3.3, -1, -1)
	check(0, -1, -1)
	a.playback.Set(playbackState{part: 1, speed: 1})
	check(5.5, -1, -1)
}

func TestPausedScrubLandsAtWordBoundary(t *testing.T) {
	a := New(&pack.Manager{RootDir: t.TempDir()}, &state.AppState{})
	defer a.Audio.Close()
	const rate = 44100
	var wav bytes.Buffer
	if err := audio.NewSound(rate, 1, make([]float32, 3*rate)).WriteWAV(&wav); err != nil {
		t.Fatal(err)
	}
	if err := a.Audio.LoadBytes("boundary", wav.Bytes()); err != nil {
		t.Fatal(err)
	}
	// At 44.1 kHz, sample 88641 can round down to 2.009999999 seconds.
	rows := []pack.AlignedLineTiming{{Start: 1.97, End: 2.4, Words: []pack.WordTiming{{1.97, 2.01}, {2.01, 2.4}}}}
	a.scrub(true)
	a.playTime.Set(2.01)
	a.scrub(false)
	clock := a.playback.Peek()
	cur := clock.transcriptAt(rows, a.playTime.Peek())
	if clock.scrubbing || clock.playing || cur.highlightedWord() != 1 {
		t.Fatalf("scrub to 2.01s left clock %+v, cursor %+v", clock, cur)
	}
}

func TestLocateEvidenceWithFollowOff(t *testing.T) {
	a := New(&pack.Manager{RootDir: t.TempDir()}, &state.AppState{})
	defer a.Audio.Close()
	a.FollowTranscript.Set(false)
	a.ActiveTest = &pack.IeltsTest{Listening: pack.ListeningSection{Parts: []pack.ListeningPart{{
		PartNumber: 1,
		Transcript: []pack.TranscriptLine{{Text: strings.Repeat("Intro ", 300) + "End of discussion."}},
	}}}}
	score := scoring.SectionScore{Details: []scoring.QuestionResult{
		{Number: 1, CorrectAnswers: []string{"discussion"}, Explanation: "She says “End of discussion”."},
	}}
	screen := listeningReviewScreen(t, a, score, 960, 420)
	if err := screen.Click("定位音频 ↗"); err != nil {
		t.Fatal(err)
	}
	screen.Advance(250 * time.Millisecond)
	r, ok := screen.Find("End")
	if !ok || r.Y <= 0 || r.Y+r.H >= 420 || a.FollowTranscript.Peek() {
		t.Fatalf("question jump lost the end of a long paragraph: %v", r)
	}
}

func TestListeningFocusKeepsBothPanesInPlace(t *testing.T) {
	a := New(&pack.Manager{RootDir: t.TempDir()}, &state.AppState{})
	defer a.Audio.Close()
	a.ActiveTest = &pack.IeltsTest{Listening: pack.ListeningSection{Parts: []pack.ListeningPart{{
		PartNumber: 1,
		Transcript: []pack.TranscriptLine{
			{Text: "How about biology?"},
			{Text: "It was fascinating. Next comes history."},
		},
	}}}}
	score := scoring.SectionScore{Details: []scoring.QuestionResult{
		{Number: 1, Prompt: "First question", CorrectAnswers: []string{"A"}, Explanation: "She asks “How about biology?” He replies “It was fascinating.”"},
		{Number: 2, Prompt: "Second question", CorrectAnswers: []string{"B"}, Explanation: "He says “Next comes history.”"},
	}}
	builds := 0
	screen := ui.NewTester(func() {
		ui.Current().SetTheme(appThemeFor("light"))
		ui.Dynamic(func() {
			a.page.Get()
			builds++
			a.viewResultsListening(score)
		})
	}, 1280, 820)
	defer screen.Close()
	screen.Frame()
	bounds := func(text string) ui.Rect {
		t.Helper()
		r, ok := screen.Find(text)
		if !ok {
			t.Fatalf("missing %q", text)
		}
		return r
	}
	word, card := bounds("history."), bounds("Second question")
	for _, step := range []struct {
		label    string
		focus    int
		keywords bool
	}{
		{"biology?", 1, true},
		{"Keywords: On", 1, false},
		{"Second question", 2, true},
		{"biology?", 1, true},
		{"history.", 2, true},
	} {
		if err := screen.Click(step.label); err != nil {
			t.Fatal(err)
		}
		screen.Frame()
		if a.ReviewFocusQ.Peek() != step.focus || a.HighlightKeywords.Peek() != step.keywords {
			t.Fatalf("after %q: focus %d, keywords %v", step.label, a.ReviewFocusQ.Peek(), a.HighlightKeywords.Peek())
		}
		if builds != 1 || bounds("history.") != word || bounds("Second question") != card {
			t.Fatalf("clicking %q rebuilt or shifted the review", step.label)
		}
	}
}

func TestFollowTranscriptRespectsManualScroll(t *testing.T) {
	a := New(&pack.Manager{RootDir: t.TempDir()}, &state.AppState{})
	defer a.Audio.Close()
	var words []string
	row := pack.AlignedLineTiming{Start: 0.5, End: 200}
	for i := range 200 {
		words = append(words, fmt.Sprintf("word%03d", i))
		row.Words = append(row.Words, pack.WordTiming{float64(i), float64(i + 1)})
	}
	row.Words[0][0] = row.Start
	row.Words[110][1] = 110.3
	a.ActiveTest = &pack.IeltsTest{Listening: pack.ListeningSection{Parts: []pack.ListeningPart{{
		PartNumber: 1, Transcript: []pack.TranscriptLine{{Text: strings.Join(words, " ")}},
	}}}}
	a.ActiveTimings = pack.TestTimings{"1": {row}}
	screen := listeningReviewScreen(t, a, scoring.SectionScore{}, 980, 420)
	a.playback.Set(playbackState{part: 1, playing: true, duration: 200 * time.Second, speed: 1})
	a.playTime.Set(120.5)
	screen.Frame()
	screen.Advance(time.Second)
	first := a.reviewTextScroll.Y()
	word, ok := screen.Find("word120")
	if !ok || first <= 0 || word.Y <= 0 || word.Y+word.H >= 420 {
		t.Fatalf("long paragraph did not reveal spoken word: %v, scroll %g", word, first)
	}
	screen.Scroll(word.Center(), 0, -100)
	screen.Advance(time.Second)
	if a.FollowTranscript.Peek() {
		t.Fatal("manual scroll should turn off follow")
	}
	manual := a.reviewTextScroll.Y()
	a.playTime.Set(199.5)
	screen.Frame()
	screen.Advance(time.Second)
	if manual == first || a.reviewTextScroll.Y() != manual {
		t.Fatal("playback took over manual scrolling")
	}
	if err := screen.Click("Follow"); err != nil {
		t.Fatal(err)
	}
	screen.Advance(time.Second)
	if a.reviewTextScroll.Y() <= manual {
		t.Fatal("follow did not return to current word")
	}

	// During a scrub the preview can cross many pages. Land once, at the
	// final word, even when paused and the time doesn't change on release.
	last := a.reviewTextScroll.Y()
	paused := playbackState{part: 1, speed: 1, duration: 200 * time.Second, scrubbing: true}
	a.playback.Set(paused)
	a.playTime.Set(4.5)
	screen.Frame()
	if a.reviewTextScroll.Y() != last {
		t.Fatal("moved the page during a scrub")
	}
	inView := func(index int) {
		t.Helper()
		screen.Advance(250 * time.Millisecond)
		r, ok := screen.Find(words[index])
		if !ok || r.Y <= 0 || r.Y+r.H >= 420 {
			t.Fatalf("lost paused position at %s: %v", words[index], r)
		}
	}
	paused.scrubbing = false
	a.playback.Set(paused)
	screen.Frame()
	inView(4)
	for _, position := range []float64{185.5, 3.1, 110.8} {
		a.playTime.Set(position)
		screen.Frame()
	}
	inView(110) // long silence after word110
	screen.Resize(760, 420)
	inView(110)
	a.playTime.Set(0)
	screen.Frame()
	inView(0)
	if a.reviewTextScroll.Y() != 0 {
		t.Fatal("rewinding before the first word left the reader near the end")
	}
}

func TestFollowTranscriptWaitsForSelection(t *testing.T) {
	a := New(&pack.Manager{RootDir: t.TempDir()}, &state.AppState{})
	defer a.Audio.Close()
	part := pack.ListeningPart{PartNumber: 1}
	var timings []pack.AlignedLineTiming
	for i := range 20 {
		start := float64(i)
		part.Transcript = append(part.Transcript, pack.TranscriptLine{Text: fmt.Sprintf("Line%d of twenty.", i)})
		timings = append(timings, pack.AlignedLineTiming{
			Start: start, End: start + 1, Words: []pack.WordTiming{{start, start + 0.3}, {start + 0.3, start + 0.6}, {start + 0.6, start + 1}},
		})
	}
	a.ActiveTest = &pack.IeltsTest{Listening: pack.ListeningSection{Parts: []pack.ListeningPart{part}}}
	a.ActiveTimings = pack.TestTimings{"1": timings}
	a.playback.Set(playbackState{part: 1, playing: true, duration: 20 * time.Second, speed: 1})
	screen := listeningReviewScreen(t, a, scoring.SectionScore{}, 980, 420)
	first, ok := screen.Find("Line0")
	last, found := screen.Find("twenty.")
	if !ok || !found {
		t.Fatal("missing first line")
	}
	end := ui.Point{X: last.X + last.W - 1, Y: last.Center().Y}
	screen.PressButton(ui.Point{X: first.X + 1, Y: first.Center().Y}, 0, 1)
	screen.MoveTo(end)
	a.playTime.Set(11.5)
	screen.Frame()
	screen.Advance(250 * time.Millisecond)
	if a.reviewTextScroll.Y() != 0 {
		t.Fatal("follow interrupted a selection")
	}
	screen.ReleaseButton(end, 0)
	screen.Command("copy")
	if got := screen.Clipboard(); got != part.Transcript[0].Text {
		t.Fatalf("selection changed with playback: %q", got)
	}
	screen.Advance(250 * time.Millisecond)
	if a.reviewTextScroll.Y() == 0 {
		t.Fatal("follow did not resume after selecting text")
	}
	// When paused, reading and copying elsewhere should leave the page
	// alone until playback resumes or the listener seeks again.
	a.playback.Set(playbackState{part: 1, duration: 20 * time.Second, speed: 1})
	screen.Frame()
	a.reviewTextScroll.ScrollTo(0, 0)
	screen.Frame()
	screen.Drag(first.Center(), end)
	screen.Advance(250 * time.Millisecond)
	if a.reviewTextScroll.Y() != 0 {
		t.Fatal("copying while paused pulled the page back to the audio")
	}
	a.playback.Set(playbackState{part: 1, playing: true, duration: 20 * time.Second, speed: 1})
	screen.Frame()
	screen.Advance(250 * time.Millisecond)
	if a.reviewTextScroll.Y() == 0 {
		t.Fatal("resuming playback did not reveal the same word")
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
		clock := playbackState{playing: true, speed: speed}
		step := speed / fps
		for li, row := range rows {
			for wi, interval := range row.Words {
				start := interval[0]
				limit := start + maxWordDelay*speed + step
				for frame := math.Ceil(start / step); ; frame++ {
					position := frame * step
					cursor := clock.transcriptAt(rows, position)
					line, word := cursor.line, cursor.highlightedWord()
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

// A header can advertise a plausible duration even when the decoder drops
// a frame. The full check also catches broken first frames that can shift
// sequential playback relative to the same word reached by seeking.
func checkDecodedAudio(t *testing.T, dec audio.Decoder, full bool) {
	t.Helper()
	type probe struct {
		frame int64
		pcm   []float32
	}
	var probes []probe
	var pos int64
	if !full {
		pos = max(0, dec.Len()-3*int64(dec.SampleRate()))
		if err := dec.SetPosition(pos); err != nil {
			t.Fatal(err)
		}
	}
	ch := dec.Channels()
	buf := make([]float32, 4096*ch)
	for {
		n, err := dec.Read(buf)
		if n%ch != 0 {
			t.Fatalf("partial audio frame at %d", pos)
		}
		next := pos + int64(n/ch)
		if full && n > 0 && (pos == 0 || pos <= dec.Len()/2 && next > dec.Len()/2) {
			probes = append(probes, probe{pos, slices.Clone(buf[:n])})
		}
		pos = next
		if err == io.EOF {
			break
		}
		if err != nil || n == 0 {
			t.Fatalf("decoding at frame %d returned %d samples, error %v", pos, n, err)
		}
	}
	if pos != dec.Len() {
		t.Errorf("audio ends at frame %d, decoder reports %d", pos, dec.Len())
	}
	for _, p := range slices.Backward(probes) {
		if err := dec.SetPosition(p.frame); err != nil {
			t.Fatal(err)
		}
		got := buf[:len(p.pcm)]
		for read := 0; read < len(got); {
			n, err := dec.Read(got[read:])
			read += n
			if n == 0 || err != nil && !(err == io.EOF && read == len(got)) {
				t.Fatalf("read after seek to frame %d returned %d samples, error %v", p.frame, n, err)
			}
		}
		for i, sample := range p.pcm {
			if !(math.Abs(float64(sample-got[i])) <= 1e-5) {
				t.Errorf("seek to frame %d differs from sequential playback at sample %d", p.frame, i)
				break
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
	full := os.Getenv("PREP9_FULL_DECODE") == "1"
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
				checkDecodedAudio(t, dec, full)
				last := part.PartNumber * 10
				anchors, _, _, badges := locateListeningQuestions(part.Transcript, details, last-9, last)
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
