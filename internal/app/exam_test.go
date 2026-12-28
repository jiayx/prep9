package app

import (
	"image"
	"strings"
	"testing"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/jiayx/prep9/internal/pack"
	"github.com/jiayx/prep9/internal/state"
)

func TestPackImageFirstFrame(t *testing.T) {
	const path = "chart.png"
	a := &App{Packs: &pack.Manager{}, ActiveTest: &pack.IeltsTest{ID: "sample"}}
	a.imgCache = map[string]ui.ImageSource{
		a.Packs.ResolveAsset(a.ActiveTest.ID, path): ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 40, 60))),
	}
	screen := ui.NewTester(func() {
		ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			a.viewPackImage(paletteFor(state.ContrastStandard), path)
		})
	}, 400, 800)
	defer screen.Close()

	// The zoom link sits immediately below the picture, even when scrolled out of view.
	zoomY := func() float32 {
		t.Helper()
		first, ok := screen.Find("Click to zoom ⤢")
		if !ok {
			t.Fatal("missing diagram zoom link")
		}
		screen.Frame()
		if next, ok := screen.Find("Click to zoom ⤢"); !ok || next != first {
			t.Fatalf("diagram shifted after layout: %v -> %v", first, next)
		}
		return first.Y
	}
	initial := zoomY()
	screen.Resize(520, 800)
	if delta := zoomY() - initial; delta != 180 {
		t.Fatalf("a 2:3 diagram should grow 180 units when widened by 120, got %v", delta)
	}
	screen.Resize(120, 800)
	small := zoomY()
	screen.Resize(800, 800)
	if delta := zoomY() - small; delta != 960-180 {
		t.Fatalf("diagram height limits changed, got a range of %v", delta)
	}
}

func TestTimelineEmphasisDoesNotChangeAnswersOrHighlights(t *testing.T) {
	const date = "1911–1915"
	g := pack.QuestionGroup{ID: "journey", NotesBlocks: []pack.NotesBlock{
		{Heading: "Early years"},
		{Heading: "{{7}} — returned home", HeadingBoldRunes: new(0), Bullets: []string{"She went to {{8}}."}},
		{Heading: date + " — travelled abroad", HeadingBoldRunes: new(utf8.RuneCountInString(date))},
		{Heading: "1920", HeadingBoldRunes: new(0)},
	}}
	pal := paletteFor(state.ContrastStandard)
	want := map[string]string{
		"journey-nh-0":   "Early years",
		"journey-nh-1":   "",
		"journey-nb-1-0": "",
		"journey-nh-2":   date,
		"journey-nh-3":   "",
	}
	forEachNoteLine(&g, func(key, line string, boldRunes int) {
		expected, ok := want[key]
		if !ok {
			t.Fatalf("unexpected annotation anchor %q", key)
		}
		delete(want, key)
		flat, questions, blanks := parseBlankTemplate(line)
		var annotations []state.Annotation
		if key == "journey-nh-2" {
			// The same highlight crosses from the bold date to normal prose.
			annotations = []state.Annotation{{StartOffset: 5, EndOffset: 21}}
		}
		spans := buildInlineBlankSpans(flat, blanks, 16, pal.Text, boldRunes, 130, 25, 6, pal, annotations)
		var text, bold, highlighted strings.Builder
		objects := 0
		for _, span := range spans {
			text.WriteString(span.Text)
			if span.ObjectWidth > 0 {
				objects++
				continue
			}
			resolved := s.Resolve(span.Style)
			if resolved.FontWeight() == s.Bold {
				bold.WriteString(span.Text)
			}
			if resolved.Background() == pal.HighlightBg {
				highlighted.WriteString(span.Text)
			}
		}
		if text.String() != flat || objects != len(questions) || bold.String() != expected {
			t.Fatalf("%s: text %q, inputs %d, bold %q, expected bold %q", key, text.String(), objects, bold.String(), expected)
		}
		if len(annotations) > 0 && highlighted.String() != string([]rune(flat)[5:21]) {
			t.Fatalf("highlight moved or truncated: %q", highlighted.String())
		}
	})
	if len(want) != 0 {
		t.Fatalf("missing note rows: %v", want)
	}
}

func TestParseBlankTemplate(t *testing.T) {
	t.Run("plain text without blanks", func(t *testing.T) {
		flat, qNums, blankRunes := parseBlankTemplate("Simple heading without blanks")
		if flat != "Simple heading without blanks" {
			t.Fatalf("unexpected flatText: %q", flat)
		}
		if len(qNums) != 0 || len(blankRunes) != 0 {
			t.Fatalf("expected no blanks, got qNums=%v blankRunes=%v", qNums, blankRunes)
		}
	})

	t.Run("multiple blanks preserve unicode rune offsets", func(t *testing.T) {
		tmpl := "• The {{1}} was built in {{2}} near the river."
		flat, qNums, blankRunes := parseBlankTemplate(tmpl)
		if len(qNums) != 2 || qNums[0] != 1 || qNums[1] != 2 {
			t.Fatalf("unexpected qNums: %v", qNums)
		}
		runes := []rune(flat)
		for _, q := range qNums {
			found := false
			for rIdx, qn := range blankRunes {
				if qn == q {
					found = true
					if rIdx < 0 || rIdx >= len(runes) || runes[rIdx] != '\uFFFC' {
						t.Fatalf("blank Q%d rune index %d is not U+FFFC in %q", q, rIdx, flat)
					}
				}
			}
			if !found {
				t.Fatalf("missing blank rune offset for Q%d", q)
			}
		}
	})
}

func TestBuildInlineBlankSpans_LayoutWrapping(t *testing.T) {
	const (
		hPad       = float32(4)
		blankLineH = float32(2.05)
	)
	fs := float32(15)
	pal := paletteFor(state.ContrastStandard)

	// 1. Short prefix + blank + short suffix must stay on ONE single line when wide enough.
	t.Run("inline flow stays on single line", func(t *testing.T) {
		flat, qNums, blankRunes := parseBlankTemplate("The {{1}} is open.")
		inputW := max(float32(126), fs*8.4)
		inputH := float32(int(fs*1.25 + 10))
		objW := inputW + 2*hPad
		objD := (inputH - fs*0.72) / 2
		objH := inputH - objD

		spans := buildInlineBlankSpans(flat, blankRunes, fs, pal.Text, 0, objW, objH, objD, pal, nil)
		layout := ui.ShapeRichText(spans, s.Of(s.FontSize(fs), s.LineHeight(blankLineH)), 480)
		objs := inlineBoxes(layout)
		if len(objs) != len(qNums) {
			t.Fatalf("expected %d objects, got %d", len(qNums), len(objs))
		}
		if len(layout.Lines) != 1 {
			t.Fatalf("expected single line for short sentence with blank, got %d lines", len(layout.Lines))
		}
		if objs[0].X <= 0 {
			t.Fatalf("expected blank to flow after prefix text, got X=%v", objs[0].X)
		}
	})

	// 2. Long multi-blank paragraph wraps naturally across wide, medium, and narrow widths.
	t.Run("multi-blank wraps cleanly across widths", func(t *testing.T) {
		tmpl := "During the expedition, researchers observed a significant increase in {{11}} across the valley, followed by a gradual decline in {{12}} before winter arrived in {{13}}."
		flat, qNums, blankRunes := parseBlankTemplate(tmpl)
		anns := []state.Annotation{
			{ID: "a1", StartOffset: 11, EndOffset: 21, Text: "expedition"},
		}
		for _, width := range []float32{640, 360, 180} {
			inputW := max(float32(126), fs*8.4)
			if width < inputW+2*hPad {
				inputW = max(float32(72), width-2*hPad)
			}
			inputH := float32(int(fs*1.25 + 10))
			objW := inputW + 2*hPad
			objD := (inputH - fs*0.72) / 2
			objH := inputH - objD

			spans := buildInlineBlankSpans(flat, blankRunes, fs, pal.Text, 0, objW, objH, objD, pal, anns)
			layout := ui.ShapeRichText(spans, s.Of(s.FontSize(fs), s.LineHeight(blankLineH)), width)
			objs := inlineBoxes(layout)
			if len(objs) != len(qNums) {
				t.Fatalf("width=%v: expected %d objects, got %d", width, len(qNums), len(objs))
			}
			for i, o := range objs {
				if o.W <= 0 || o.H <= 0 {
					t.Fatalf("width=%v obj[%d]: invalid size %+v", width, i, o)
				}
				if o.X < 0 || o.X+o.W > width+2 {
					t.Fatalf("width=%v obj[%d]: overflows line width (rect=%+v)", width, i, o)
				}
			}
		}
	})
}

func inlineBoxes(layout *ui.TextLayout) []ui.Rect {
	var boxes []ui.Rect
	for _, line := range layout.Lines {
		for _, glyph := range line.Glyphs {
			if glyph.Object {
				boxes = append(boxes, ui.Rect{X: glyph.X, Y: line.Y, W: glyph.Advance, H: line.Height})
			}
		}
	}
	return boxes
}
