//go:build !js

package app

import (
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
	if err := screen.Click("1x"); err != nil {
		t.Fatal(err)
	}
	screen.Key(0, ui.KeySpace)
	screen.Frame()
	if !space || a.Audio.Speed() != 1.15 {
		t.Fatal("clicking the speed button captured the playback shortcut")
	}
	a.playback.Set(playbackState{duration: 7 * time.Minute, speed: 1.15})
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
			owners: [][]int{{0, 22}}, badges: map[int]map[int][]int{0: {1: {22}}},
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
	if a.ReviewFocusQ != 22 {
		t.Fatal("evidence word lost its click target next to the badge")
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
	screen := ui.NewTester(func() {
		c := ui.Current()
		c.SetTheme(appThemeFor("light"))
		a.viewResultsListening(scoring.SectionScore{})
	}, 1280, 780)
	defer screen.Close()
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

func TestFollowTranscriptRespectsManualScroll(t *testing.T) {
	a := New(&pack.Manager{RootDir: t.TempDir()}, &state.AppState{})
	defer a.Audio.Close()
	var words []string
	row := pack.AlignedLineTiming{End: 200}
	for i := range 200 {
		words = append(words, fmt.Sprintf("word%03d", i))
		row.Words = append(row.Words, pack.WordTiming{float64(i), float64(i + 1)})
	}
	a.ActiveTest = &pack.IeltsTest{Listening: pack.ListeningSection{Parts: []pack.ListeningPart{{
		PartNumber: 1, Transcript: []pack.TranscriptLine{{Text: strings.Join(words, " ")}},
	}}}}
	a.ActiveTimings = pack.TestTimings{"1": {row}}
	screen := ui.NewTester(func() {
		ui.Current().SetTheme(appThemeFor("light"))
		a.viewResultsListening(scoring.SectionScore{})
	}, 980, 420)
	defer screen.Close()
	screen.Frame()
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
