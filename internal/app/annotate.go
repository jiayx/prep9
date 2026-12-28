package app

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/jiayx/prep9/internal/state"
)

var (
	svgNoteIcon      = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 16 16"><path d="M3 2.5h10v8.5l-2.5 2.5H3V2.5zm2.5 3.5h5m-5 2.8h3.5" fill="none" stroke="currentColor" stroke-width="1.35" stroke-linecap="round" stroke-linejoin="round"/></svg>`))
	svgHighlightIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 16 16"><path d="M10.8 2.2l3 3-6.6 6.6-3.4.8.8-3.4 6.2-7zM2 13.8h12" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round"/></svg>`))
	svgTrashIcon     = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 16 16"><path d="M3 4.5h10M6 4.5V3h4v1.5m-5.5 0l.7 8.5h5.6l.7-8.5" fill="none" stroke="currentColor" stroke-width="1.35" stroke-linecap="round" stroke-linejoin="round"/></svg>`))
)

type PendingSelection struct {
	ContainerID   string
	Start         int
	End           int
	Text          string
	Context       string
	AnchorX       float32
	AnchorTopY    float32
	AnchorBottomY float32
}

func extractSentenceContext(runes []rune, s, e int) string {
	n := len(runes)
	if n == 0 || s < 0 || e > n || s >= e {
		return ""
	}
	left := s
	for left > 0 && runes[left-1] != '.' && runes[left-1] != '!' && runes[left-1] != '?' && runes[left-1] != '\n' {
		left--
	}
	right := e
	for right < n && runes[right] != '.' && runes[right] != '!' && runes[right] != '?' && runes[right] != '\n' {
		right++
	}
	if right < n && (runes[right] == '.' || runes[right] == '!' || runes[right] == '?') {
		right++
	}
	return strings.TrimSpace(string(runes[left:right]))
}

type HighlightMenu struct {
	ContainerID   string
	AnnotationID  string
	AnchorX       float32
	AnchorTopY    float32
	AnchorBottomY float32
}

// AnnotationUI encapsulates all transient text-selection & highlight-popover state in one place.
type AnnotationUI struct {
	Pending       *PendingSelection
	HighlightMenu *HighlightMenu
}

func (u *AnnotationUI) Reset() { *u = AnnotationUI{} }

func (a *App) dismissAnnotation() {
	a.AnnUI.Reset()
	a.menus.Notify()
}

// clampPopover positions a floating bubble cleanly above [topY, bottomY] (or below if near the top bar).
func clampPopover(anchorX, topY, bottomY, popW, popH float32) (x, y float32) {
	c := ui.Current()
	winW, winH := c.Size().Get().Width, c.Size().Get().Height
	x = anchorX - popW/2
	if x < 12 {
		x = 12
	}
	if winW > popW+24 && x > winW-popW-12 {
		x = winW - popW - 12
	}
	y = topY - popH - 10
	if y < 64 {
		y = bottomY + 10
	}
	if winH > popH+70 && y > winH-popH-64 {
		y = winH - popH - 64
	}
	return x, y
}

func (a *App) viewAnnotationPopovers(pal ExamPalette, att *state.Attempt) {
	if a.ActiveSection == "writing" || (a.AnnUI.Pending == nil && a.AnnUI.HighlightMenu == nil) {
		return
	}
	ui.Shortcut(0, ui.KeyEscape, func() { ui.Current().Blur(); a.dismissAnnotation() })
	// A selection menu is anchored in window coordinates. Dismiss it if
	// its paragraph moves under it while scrolling.
	first := true
	ui.Watch(func() [3]float32 {
		return [3]float32{a.ListeningScroll.Y(), a.ReadingLeftScroll.Y(), a.ReadingRightScroll.Y()}
	}, func(_, _ [3]float32) {
		if !first {
			a.dismissAnnotation()
		}
		first = false
	})
	if a.AnnUI.Pending != nil {
		a.viewSelectionPopover(pal, att)
	} else if a.AnnUI.HighlightMenu != nil {
		a.viewHighlightDeletePopover(pal, att)
	}
}

func (a *App) viewHighlightDeletePopover(pal ExamPalette, att *state.Attempt) {
	hm := a.AnnUI.HighlightMenu
	if hm == nil {
		return
	}

	x, y := clampPopover(hm.AnchorX, hm.AnchorTopY, hm.AnchorBottomY, 128, 54)
	bdrColor := style.Hex("#cbd5e1")
	if a.State.Settings.Contrast != state.ContrastStandard {
		bdrColor = pal.BorderStrong
	}

	ui.Overlay(func() {
		ui.Row().Key("hl-del-popover").OnPressOutside(a.dismissAnnotation).Style(style.Position(style.Absolute), style.Left(x), style.Top(y), style.Radius(6), style.Background(pal.Surface), style.BorderWidth(1), style.BorderColor(bdrColor), style.Shadow(style.BoxShadow{X: 0, Y: 4, Blur: 16, Spread: 0, Color: style.RGBA(15, 23, 42, 0.14)}), style.Align(style.Stretch)).Children(func() {
			delBtn := ui.ButtonBase().Key("pop-del-hl").Style(style.MinWidth(104), style.Padding(8, 14), style.Radius(5), style.Cursor(style.CursorPointer))
			hoverBg := style.Hex("#fef2f2")
			if a.State.Settings.Contrast != state.ContrastStandard {
				hoverBg = pal.SurfaceAlt
			}
			delBtn.Style(style.TextColor(pal.Text), style.Hover(style.Background(hoverBg), style.TextColor(pal.AlertRed)))
			delBtn.Children(func() {
				ui.Column().Style(style.Align(style.Center), style.Gap(4)).Children(func() {
					ui.Icon(svgTrashIcon).Style(style.Width(17), style.Height(17))
					ui.Text("Delete Highlight").Style(style.FontSize(12))
				})
			})
			delBtn.OnClick(func() {
				a.removeAnnotation(att, hm.AnnotationID)
			})
		})
	})
}

func (a *App) viewSelectionPopover(pal ExamPalette, att *state.Attempt) {
	sel := a.AnnUI.Pending
	if sel == nil {
		return
	}

	x, y := clampPopover(sel.AnchorX, sel.AnchorTopY, sel.AnchorBottomY, 224, 56)
	bdrColor := style.Hex("#cbd5e1")
	divColor := style.Hex("#e2e8f0")
	hoverBg := style.Hex("#eff6ff")
	hoverFg := style.Hex("#0066b3")
	if a.State.Settings.Contrast != state.ContrastStandard {
		bdrColor = pal.BorderStrong
		divColor = pal.Border
		hoverBg = pal.SurfaceAlt
		hoverFg = pal.ActiveBlue
	}

	ui.Overlay(func() {
		ui.Row().Key("sel-popover").OnPressOutside(a.dismissAnnotation).Style(style.Position(style.Absolute), style.Left(x), style.Top(y), style.Radius(6), style.Background(pal.Surface), style.BorderWidth(1), style.BorderColor(bdrColor), style.Shadow(style.BoxShadow{X: 0, Y: 4, Blur: 16, Spread: 0, Color: style.RGBA(15, 23, 42, 0.14)}), style.Align(style.Stretch)).Children(func() {
			// + Vocab button (leftmost)
			vocBtn := ui.ButtonBase().Key("pop-voc").Style(style.MinWidth(68), style.Padding(8, 12), style.Cursor(style.CursorPointer), style.Radius(5, 0, 0, 5))
			vocBtn.Style(style.TextColor(pal.Text), style.Hover(style.Background(hoverBg), style.TextColor(hoverFg)))
			vocBtn.Children(func() {
				ui.Column().Style(style.Align(style.Center), style.Gap(4)).Children(func() {
					ui.Text("+").Style(style.FontSize(17), style.FontWeight(style.Bold))
					ui.Text("Vocab").Style(style.FontSize(12))
				})
			})
			vocBtn.OnClick(func() {
				a.AddVocabWord(sel.Text, sel.Context)
				a.dismissAnnotation()
			})

			ui.Box().Style(style.Width(1), style.Background(divColor))

			// Note button
			noteBtn := ui.ButtonBase().Key("pop-note").Style(style.MinWidth(70), style.Padding(8, 14), style.Cursor(style.CursorPointer))
			noteBtn.Style(style.TextColor(pal.Text), style.Hover(style.Background(hoverBg), style.TextColor(hoverFg)))
			noteBtn.Children(func() {
				ui.Column().Style(style.Align(style.Center), style.Gap(4)).Children(func() {
					ui.Icon(svgNoteIcon).Style(style.Width(17), style.Height(17))
					ui.Text("Note").Style(style.FontSize(12))
				})
			})
			noteBtn.OnClick(func() {
				empty := ""
				id := fmt.Sprintf("ann-%d", time.Now().UnixNano())
				att.Annotations = append(att.Annotations, state.Annotation{
					ID:          id,
					ContainerID: sel.ContainerID,
					StartOffset: sel.Start,
					EndOffset:   sel.End,
					Text:        sel.Text,
					Note:        &empty,
				})
				a.saveAttempt(att)
				a.page.Notify()
				a.dismissAnnotation()
				a.NotesOpen = true
				a.FocusedNoteID = id
			})

			ui.Box().Style(style.Width(1), style.Background(divColor))

			// Highlight button
			hlBtn := ui.ButtonBase().Key("pop-hl").Style(style.MinWidth(74), style.Padding(8, 12), style.Cursor(style.CursorPointer), style.Radius(0, 5, 5, 0))
			hlBtn.Style(style.TextColor(pal.Text), style.Hover(style.Background(hoverBg), style.TextColor(hoverFg)))
			hlBtn.Children(func() {
				ui.Column().Style(style.Align(style.Center), style.Gap(4)).Children(func() {
					ui.Icon(svgHighlightIcon).Style(style.Width(17), style.Height(17))
					ui.Text("Highlight").Style(style.FontSize(12))
				})
			})
			hlBtn.OnClick(func() {
				att.Annotations = append(att.Annotations, state.Annotation{
					ID:          fmt.Sprintf("ann-%d", time.Now().UnixNano()),
					ContainerID: sel.ContainerID,
					StartOffset: sel.Start,
					EndOffset:   sel.End,
					Text:        sel.Text,
				})
				a.saveAttempt(att)
				a.page.Notify()
				a.dismissAnnotation()
			})
		})
	})
}

func (a *App) viewAnnotatableText(pal ExamPalette, fs float32, containerID, text string, att *state.Attempt) {
	a.viewAnnotatableCore(pal, fs, pal.Text, 0, "grow", containerID, text, att, nil)
}

func boldTextLength(text string, bold bool) int {
	if bold {
		return utf8.RuneCountInString(text)
	}
	return 0
}

func (a *App) viewAnnotatableBlock(pal ExamPalette, fs float32, fg style.Color, bold bool, containerID, text string, att *state.Attempt) {
	a.viewAnnotatableCore(pal, fs, fg, boldTextLength(text, bold), "block", containerID, text, att, nil)
}

func (a *App) viewAnnotatableTextStyled(pal ExamPalette, fs float32, fg style.Color, bold bool, containerID, text string, att *state.Attempt) {
	a.viewAnnotatableCore(pal, fs, fg, boldTextLength(text, bold), "grow", containerID, text, att, nil)
}

func (a *App) collectAnnotatableState(containerID string, att *state.Attempt) (local []state.Annotation, selBg style.Color) {
	if att != nil {
		for _, ann := range att.Annotations {
			if ann.ContainerID == containerID {
				local = append(local, ann)
			}
		}
	}
	selBg = style.RGBA(59, 130, 246, 0.28)
	if a.State.Settings.Contrast != state.ContrastStandard {
		selBg = style.RGBA(96, 165, 250, 0.42)
	}
	return local, selBg
}

func (a *App) viewAnnotatableCore(pal ExamPalette, fs float32, fg style.Color, boldRunes int, layoutMode, containerID, text string, att *state.Attempt, onPlainClick func()) {
	runes := []rune(text)

	local, selBg := a.collectAnnotatableState(containerID, att)
	spans := buildInlineBlankSpans(text, nil, fs, fg, boldRunes, 0, 0, 0, pal, local)
	box := ui.Box().Selectable()
	switch layoutMode {
	case "grow":
		box.Style(style.Grow(1), style.MinWidth(0))
	case "block":
		box.Style(style.Width(style.Fill), style.NoShrink(true))
	}
	box.Children(func() {
		el := ui.Spans(spans).Key("rt-"+containerID).Style(style.Width(style.Fill), style.FontSize(fs), style.LineHeight(1.8), style.SelectionColor(selBg))
		a.wireAnnotatableElement(box, el, spans, runes, local, fs, 1.8, containerID, onPlainClick)
	})
}

func sanitizeObjectText(s string) string {
	return strings.ReplaceAll(s, "\uFFFC", " ___ ")
}

// The selection scope and the layout both use rune offsets, including
// one U+FFFC for each inline answer. Read the final range on release.
func (a *App) wireAnnotatableElement(box, el ui.Element, spans []ui.Span, runes []rune, local []state.Annotation, fs float32, lineHeight float32, containerID string, onPlainClick func()) {
	layoutAt := func(b ui.Rect) *ui.TextLayout {
		return ui.ShapeRichText(spans, style.Of(style.Font(ui.Current().Theme().Font), style.FontSize(fs), style.LineHeight(lineHeight)), b.W)
	}
	ui.Watch(func() ui.RuneRange {
		if !box.Selecting() {
			if parts := box.SelectedTexts(); len(parts) > 0 {
				return ui.RuneRange{Start: max(0, parts[0].Start), End: min(len(runes), parts[0].End)}
			}
		}
		return ui.RuneRange{}
	}, func(selection, _ ui.RuneRange) {
		start, end := selection.Start, selection.End
		if start >= end {
			return
		}
		str := strings.TrimSpace(sanitizeObjectText(string(runes[start:end])))
		if str == "" {
			return
		}
		b := el.Bounds()
		x, y, bottom := b.X+b.W/2, b.Y, b.Y+b.H
		l := layoutAt(b)
		if rects := l.Selection(start, end); len(rects) > 0 && l.Height > 0 {
			first, last := rects[0], rects[len(rects)-1]
			scale := b.H / l.Height
			x = b.X + first.X + first.W/2
			y = b.Y + first.Y*scale
			bottom = b.Y + (last.Y+last.H)*scale
		}
		a.AnnUI = AnnotationUI{Pending: &PendingSelection{
			ContainerID: containerID, Start: start, End: end, Text: str,
			Context: sanitizeObjectText(extractSentenceContext(runes, start, end)),
			AnchorX: x, AnchorTopY: y, AnchorBottomY: bottom,
		}}
		a.menus.Notify()
	})
	if len(local) == 0 && onPlainClick == nil {
		return
	}
	var point ui.Point
	box.OnPointer(func(e ui.PointerEvent) {
		if e.Kind == ui.PointerPress {
			point = e.Window
		}
	})
	box.OnClick(func() {
		if len(box.SelectedTexts()) > 0 {
			return
		}
		if len(local) > 0 {
			b := el.Bounds()
			l := layoutAt(b)
			for i := len(local) - 1; i >= 0; i-- {
				ann := local[i]
				start, end := max(ann.StartOffset, 0), min(ann.EndOffset, len(runes))
				if start >= end || l.Height <= 0 {
					continue
				}
				for _, r := range l.Selection(start, end) {
					scale := b.H / l.Height
					rect := ui.Rect{X: b.X + r.X, Y: b.Y + r.Y*scale, W: r.W, H: r.H * scale}
					if !rect.Contains(point) {
						continue
					}
					if ann.Note != nil {
						a.NotesOpen = true
						a.FocusedNoteID = ann.ID
						a.page.Notify()
					} else {
						a.AnnUI = AnnotationUI{HighlightMenu: &HighlightMenu{ContainerID: containerID, AnnotationID: ann.ID, AnchorX: rect.X + rect.W/2, AnchorTopY: rect.Y, AnchorBottomY: rect.Y + rect.H}}
						a.menus.Notify()
					}
					return
				}
			}
		}
		if onPlainClick != nil {
			onPlainClick()
		}
	})
}

func (a *App) removeAnnotation(att *state.Attempt, id string) {
	if att == nil {
		return
	}
	next := make([]state.Annotation, 0, len(att.Annotations))
	for _, ann := range att.Annotations {
		if ann.ID != id {
			next = append(next, ann)
		}
	}
	att.Annotations = next
	if a.FocusedNoteID == id {
		a.FocusedNoteID = ""
	}
	a.saveAttempt(att)
	a.dismissAnnotation()
	a.page.Notify()
}

func (a *App) viewNotesDrawer(pal ExamPalette, att *state.Attempt) {
	ui.Column().Style(style.Width(300), style.NoShrink(true), style.Height(style.Fill), style.Background(pal.Surface), style.BorderColor(pal.Border), style.BorderWidth(0, 0, 0, 1)).Children(func() {
		ui.Row().Style(style.Height(56), style.NoShrink(true), style.Padding(0, 16), style.BorderColor(pal.Border), style.Align(style.Center), style.Justify(style.SpaceBetween), style.BorderWidth(0, 0, 1, 0)).Children(func() {
			ui.Text("Notes").Style(style.FontSize(15), style.FontWeight(style.Bold), style.TextColor(pal.Text))
			ui.Button("×").Key("close-notes").OnClick(func() {
				a.NotesOpen = false
				a.page.Notify()
			})
		})

		ui.ScrollView().Style(style.Width(style.Fill), style.Grow(1), style.Padding(12, 16, 12, 14)).Children(func() {
			ui.Column().Style(style.Width(style.Fill), style.Gap(10)).Children(func() {
				count := 0
				if att != nil {
					for i := range att.Annotations {
						ann := &att.Annotations[i]
						if ann.Note == nil {
							continue
						}
						count++
						focused := a.FocusedNoteID == ann.ID
						cardBg := pal.Surface
						cardFg := pal.Text
						bdr := pal.Border
						if focused {
							cardBg = pal.NoteBg
							cardFg = pal.NoteFg
							bdr = pal.NoteBg
						}
						quote := ann.Text
						if len([]rune(quote)) > 42 {
							quote = string([]rune(quote)[:42]) + "…"
						}
						annID := ann.ID
						ui.Column().Key("ncard-"+annID).Style(style.Width(style.Fill), style.Padding(10, 12), style.Radius(4), style.Background(cardBg), style.BorderWidth(1), style.BorderColor(bdr), style.Gap(6)).Children(func() {
							ui.Textf("Note: %s", quote).Style(style.FontSize(12), style.FontWeight(style.Bold), style.TextColor(cardFg), style.Width(style.Fill))
							noteVal := ui.NewSignal(*ann.Note)
							ui.TextArea(noteVal).Placeholder("Start typing your note").Key("nta-"+annID).Style(style.Width(style.Fill), style.Height(68)).OnChange(func() {
								*ann.Note = noteVal.Peek()
								a.FocusedNoteID = annID
								a.saveAttempt(att)
							})
							ui.Row().Style(style.Width(style.Fill), style.Justify(style.End)).Children(func() {
								ui.Button("Delete").Key("ndel-" + annID).OnClick(func() {
									a.removeAnnotation(att, annID)
								})
							})
						})
					}

				}
				if count == 0 {
					ui.Text("Select text in the passage and click Note to attach a note here.").Style(style.FontSize(13), style.TextColor(pal.TextMuted), style.Width(style.Fill))
				}
			})
		})
	})
}
