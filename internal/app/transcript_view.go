package app

import (
	"fmt"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"github.com/jiayx/prep9/internal/pack"
)

type transcriptView struct {
	app          *App
	part         int
	viewport     ui.Element
	palette      WorkspacePalette
	owners       [][]listeningEvidence
	badges       map[int]map[int][]int
	keywords     map[string]bool
	locateAnswer func(int)
	cursor       *ui.Memo[transcriptCursor]
	targets      [][]ui.Element
	cards        map[int]ui.Element
}

// Rebuilding either pane on a word click can hide the first few frames
// after a seek. The existing card, badges and text follow the focus signal.
func (v *transcriptView) focusAnswer(q int) {
	v.app.ReviewFocusQ.Set(q)
	if card, ok := v.cards[q]; ok {
		card.ScrollIntoView(ui.ScrollIntoViewOptions{NearestContainer: true})
	}
}

func (v *transcriptView) reveal(anchor listeningQAnchor) {
	at := v.target(anchor.LineIdx, anchor.WordStart)
	at.ScrollIntoView(ui.ScrollIntoViewOptions{Align: s.Center, NearestContainer: true})
}

func (a *App) reviewCursor(part *pack.ListeningPart, timings []pack.AlignedLineTiming) transcriptCursor {
	clock := a.playback.Get()
	if clock.part != part.PartNumber {
		return transcriptCursor{line: -1, word: -1}
	}
	cur := clock.transcriptAt(timings, a.playTime.Get())
	// A hidden announcement leaves the reader at the last visible line.
	for cur.line >= 0 && cur.line < len(part.Transcript) {
		kind := part.Transcript[cur.line].Kind
		hidden := kind == pack.TranscriptInstruction && !a.ShowInstructions.Get() ||
			kind == pack.TranscriptExample && !a.ShowExamples.Get()
		if !hidden {
			break
		}
		cur.line--
		cur.word, cur.inGap = -1, true
		if cur.line >= 0 {
			cur.word = len(timings[cur.line].Words) - 1
		}
	}
	return cur
}

// The only inline objects in a transcript are question buttons. Slice the
// selection first, while offsets still include their replacement characters.
// A spoken "Q23" in the actual text should be copied like any other word.
func copyTranscript(parts []ui.SelectedText) transfer.Data {
	var lines []string
	for _, part := range parts {
		text := string([]rune(part.Text)[part.Start:part.End])
		if text = strings.ReplaceAll(text, "\ufffc", ""); text != "" {
			lines = append(lines, text)
		}
	}
	return transfer.TextData(strings.Join(lines, "\n"))
}

func transcriptCardStyle(wp WorkspacePalette, current, focused bool) s.Attr {
	bg, border := s.Palette.Surface, wp.Divider
	switch {
	case current && wp.IsDark:
		bg, border = s.Hex("#231842"), s.Hex("#7c3aed")
	case current:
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
	paragraph := ui.RichText(func() {
		for wi, w := range words {
			if wi > 0 {
				ui.Text(" ")
			}
			for _, q := range badges[wi] {
				focused := func() bool { return a.ReviewFocusQ.Get() == q }
				label := fmt.Sprintf("Q%d", q)
				ui.ButtonBase().Label(label).KeepFocus().Style(s.Background(wp.EvBadgeBg),
					s.When(focused, s.Background(s.Palette.Accent)), s.Radius(4),
					s.Padding(1, 4), s.MarginRight(4), s.Cursor(s.CursorPointer)).Children(func() {
					ui.Text(label).Style(s.FontSize(10.5), s.LineHeight(1.25), s.FontWeight(700),
						s.TextColor(wp.EvBadgeFg), s.When(focused, s.TextColor(s.Palette.AccentText)))
				}).OnClick(func() { v.locateAnswer(q) })
			}
			var evidence listeningEvidence
			if wi < len(owners) {
				evidence = owners[wi]
			}
			hasEvidence := evidence.primary > 0 || len(evidence.additional) > 0
			keyword := !line.IsPrompt() && v.keywords[normalizeKeywordToken(w)]
			run := ui.Text(w).Style(s.Radius(4), s.Dynamic(func() s.Attr {
				current := active.Get()
				var focus, q int
				if hasEvidence {
					focus = a.ReviewFocusQ.Get()
					q = evidence.question(focus)
				}
				switch {
				case hasWords && wi == current:
					return s.Of(s.Background(highlight), s.TextColor(s.Hex("#ffffff")))
				case q > 0 && q == focus:
					return s.Of(s.Background(wp.EvFocusBg), s.TextColor(wp.EvFocusFg))
				case (q > 0 || keyword) && a.HighlightKeywords.Get():
					return s.Of(s.Background(wp.EvBg), s.TextColor(wp.EvFg))
				case hasWords && current >= 0 && wi > current:
					return s.TextColor(s.Palette.TextMuted)
				default:
					return s.TextColor(s.Palette.Text)
				}
			}))
			// Without explicit padding MyGo extends a rounded run's paint
			// into both spaces. The next evidence word can then cover the
			// playing word's right edge. Reserve the same room in every state.
			if hasEvidence || keyword {
				run.Style(s.Padding(0.5, 1.5))
			}
			runs[wi] = run
			if row != nil || hasEvidence {
				run.Style(s.Hover(s.Underline(false))).OnClick(func() {
					if hasWords {
						a.playFrom(row.Words[wi][0])
					} else if row != nil {
						a.playFrom(row.Start)
					}
					if q := evidence.question(a.ReviewFocusQ.Peek()); q > 0 {
						v.focusAnswer(q)
					}
				})
			}
		}
	}).Key(fmt.Sprintf("trw-%d-%d", v.part, li)).
		Style(s.FontSize(13.5), s.LineHeight(1.75), s.Width(s.Fill))
	if row != nil && !hasWords {
		runs = []ui.Element{paragraph}
	}
	v.targets[li] = runs
}

func (v *transcriptView) target(line, word int) ui.Element {
	if line < 0 || line >= len(v.targets) || len(v.targets[line]) == 0 {
		return ui.Element{}
	}
	runs := v.targets[line]
	// A pack with only line timestamps has a single target per line.
	return runs[max(0, min(word, len(runs)-1))]
}

// Follow the spoken word even in a paragraph taller than the viewport.
// Leave the page still while the next line fits, and never fight a manual
// scroll, a selection, or a scroll animation already in progress.
func (v *transcriptView) follow(body ui.Element) {
	a := v.app
	// A paused word must still come back into view after a resize, a
	// collapsed section or a scrub that finished during a scroll animation.
	type target struct {
		line, word int
		playing    bool
		size       ui.Size
		maxY       float32
	}
	size := v.viewport.Size()
	ui.Watch(func() target {
		clock := a.playback.Get()
		if clock.part != v.part || !a.FollowTranscript.Get() || clock.scrubbing ||
			clock.playing && body.Selecting() || a.reviewTextScroll.Scrolling() {
			return target{}
		}
		cur := v.cursor.Get()
		return target{cur.line, cur.word, clock.playing, size.Get(), a.reviewTextScroll.MaxY()}
	}, func(t, _ target) {
		if t.size.Height == 0 {
			return
		}
		if t.line < 0 {
			// Rewinding into the silence before the first visible word.
			a.reviewTextScroll.ScrollTo(0, 0)
			return
		}
		at := v.target(t.line, t.word)
		view, word := v.viewport.Bounds(), at.Bounds()
		if view.H == 0 || word.H == 0 {
			return
		}
		if word.Y < view.Y || word.Y+2*word.H > view.Y+view.H {
			// A long seek or a paused scrub should land directly. A short
			// glide keeps continuous reading smooth near a viewport edge.
			options := ui.ScrollIntoViewOptions{Align: s.Center, NearestContainer: true}
			if t.playing && word.Y+word.H >= view.Y && word.Y <= view.Y+view.H {
				options.Animation = &ui.Animation{Duration: 160 * time.Millisecond}
			}
			at.ScrollIntoView(options)
		}
	})
}
