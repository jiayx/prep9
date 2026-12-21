package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/jiayx/prep9/internal/state"
)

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

		spans := buildInlineBlankSpans(flat, blankRunes, fs, pal.Text, 0, objW, objH, objD, pal, nil, false, 0, 0, ui.RGBA(0, 0, 0, 0))
		layout := ui.ShapeRichText(spans, ui.Font{Size: fs, LineHeight: blankLineH}, 480)
		objs := layout.Objects()
		if len(objs) != len(qNums) {
			t.Fatalf("expected %d objects, got %d", len(qNums), len(objs))
		}
		if len(layout.Lines()) != 1 {
			t.Fatalf("expected single line for short sentence with blank, got %d lines", len(layout.Lines()))
		}
		if objs[0].Rect.X <= 0 {
			t.Fatalf("expected blank to flow after prefix text, got X=%v", objs[0].Rect.X)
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

			spans := buildInlineBlankSpans(flat, blankRunes, fs, pal.Text, 0, objW, objH, objD, pal, anns, true, 0, 6, ui.RGBA(59, 130, 246, 0.28))
			layout := ui.ShapeRichText(spans, ui.Font{Size: fs, LineHeight: blankLineH}, width)
			objs := layout.Objects()
			if len(objs) != len(qNums) {
				t.Fatalf("width=%v: expected %d objects, got %d", width, len(qNums), len(objs))
			}
			for i, o := range objs {
				if o.Rect.W <= 0 || o.Rect.H <= 0 {
					t.Fatalf("width=%v obj[%d]: invalid size %+v", width, i, o.Rect)
				}
				if o.Rect.X < 0 || o.Rect.X+o.Rect.W > width+2 {
					t.Fatalf("width=%v obj[%d]: overflows line width (rect=%+v)", width, i, o.Rect)
				}
			}
		}
	})
}
