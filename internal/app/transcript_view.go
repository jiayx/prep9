package app

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/jiayx/prep9/internal/pack"
)

type spokenWord struct{ line, word int }

type transcriptView struct {
	app          *App
	part         int
	viewport     ui.Element
	palette      WorkspacePalette
	owners       [][]int
	badges       map[int]map[int][]int
	keywords     map[string]bool
	locateAnswer func(int)
}

func transcriptCardStyle(wp WorkspacePalette, playing, focused bool) s.Attr {
	bg, border := s.Palette.Surface, wp.Divider
	switch {
	case playing && wp.IsDark:
		bg, border = s.Hex("#231842"), s.Hex("#7c3aed")
	case playing:
		bg, border = s.Hex("#f5f3ff"), s.Hex("#c4b5fd")
	case focused:
		bg, border = wp.FocusCardBg, wp.FocusCardBdr
	}
	// Keep the available text width constant as playback moves between lines.
	return s.Of(s.Background(bg), s.BorderColor(border), s.BorderWidth(1))
}

// Use the text engine's own inline click targets. They stay under the exact
// glyphs when a line wraps, the user drags the split, or a badge precedes it.
func (v *transcriptView) words(li int, line pack.TranscriptLine, row *pack.AlignedLineTiming, active *ui.Memo[int]) {
	a, wp := v.app, v.palette
	owners, badges := v.owners[li], v.badges[li]
	words := strings.Fields(line.Text)
	hasWords := row != nil && len(row.Words) == len(words)
	highlight := s.Hex("#7c3aed")
	if wp.IsDark {
		highlight = s.Hex("#8b5cf6")
	}
	runs := make([]ui.Element, len(words))
	ui.RichText(func() {
		for wi, w := range words {
			if wi > 0 {
				ui.Text(" ")
			}
			for _, q := range badges[wi] {
				bg, fg := wp.EvBadgeBg, wp.EvBadgeFg
				if a.ReviewFocusQ == q {
					bg, fg = s.Palette.Accent, s.Palette.AccentText
				}
				ui.Textf("Q%d", q).Style(s.FontSize(10.5), s.FontWeight(700), s.TextColor(fg),
					s.Background(bg), s.Radius(4), s.Padding(1, 4)).OnClick(func() { v.locateAnswer(q) })
				ui.Text(" ")
			}
			q := 0
			if wi < len(owners) {
				q = owners[wi]
			}
			keyword := !line.IsPrompt() && v.keywords[normalizeKeywordToken(w)]
			run := ui.Text(w).Style(s.Radius(4), s.Dynamic(func() s.Attr {
				current := active.Get()
				switch {
				case hasWords && wi == current:
					return s.Of(s.Background(highlight), s.TextColor(s.Hex("#ffffff")))
				case q > 0 && q == a.ReviewFocusQ:
					return s.Of(s.Background(wp.EvFocusBg), s.TextColor(wp.EvFocusFg))
				case a.HighlightKeywords && (q > 0 || keyword):
					return s.Of(s.Background(wp.EvBg), s.TextColor(wp.EvFg))
				case hasWords && current >= 0 && wi > current:
					return s.TextColor(s.Palette.TextMuted)
				default:
					return s.TextColor(s.Palette.Text)
				}
			}))
			runs[wi] = run
			if row != nil || q > 0 {
				run.OnClick(func() {
					if q > 0 {
						a.ReviewFocusQ = q
						a.ReviewScrollCardQ = q
						a.page.Notify()
					}
					if hasWords {
						a.playFrom(row.Words[wi][0])
					} else if row != nil {
						a.playFrom(row.Start)
					}
				})
			}
		}
	}).Key(fmt.Sprintf("trw-%d-%d", v.part, li)).
		Style(s.FontSize(13.5), s.LineHeight(1.75), s.Width(s.Fill)).Selectable()
	if hasWords {
		a.followWords(v.viewport, runs, active)
	}
}

// Follow the spoken word even in a paragraph taller than the viewport.
// Leave the page still while the next line fits, and never fight a manual
// scroll or the animation to a question the listener just selected.
func (a *App) followWords(viewport ui.Element, runs []ui.Element, active *ui.Memo[int]) {
	ui.Watch(func() int {
		if i := active.Get(); i >= 0 && a.FollowTranscript.Get() {
			return i
		}
		return -1
	}, func(i, _ int) {
		if i < 0 || a.Scrubbing || a.reviewTextScroll.Scrolling() {
			return
		}
		view, word := viewport.Bounds(), runs[i].Bounds()
		if view.H == 0 || word.H == 0 {
			return
		}
		if word.Y < view.Y || word.Y+2*word.H > view.Y+view.H {
			runs[i].ScrollIntoView(ui.ScrollIntoViewOptions{Align: s.Center, NearestContainer: true, Animation: &ui.Smooth})
		}
	})
}
