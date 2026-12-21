package app

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
)

var (
	svgPlayIcon      = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 16 16"><path d="M4.5 2.8l9 5.2-9 5.2V2.8z" fill="currentColor"/></svg>`))
	svgPauseIcon     = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 16 16"><rect x="3.5" y="2.8" width="3.2" height="10.4" rx="0.8" fill="currentColor"/><rect x="9.3" y="2.8" width="3.2" height="10.4" rx="0.8" fill="currentColor"/></svg>`))
	svgArrowLeft     = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 16 16"><path d="M10.5 3.2L5.7 8l4.8 4.8" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`))
	svgArrowRight    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 16 16"><path d="M5.5 3.2L10.3 8l-4.8 4.8" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`))
	svgNavOverview   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><rect x="2" y="2" width="5" height="5" rx="1"/><rect x="9" y="2" width="5" height="5" rx="1"/><rect x="2" y="9" width="5" height="5" rx="1"/><rect x="9" y="9" width="5" height="5" rx="1"/></svg>`))
	svgNavLibrary    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><path d="M2 3h4a2 2 0 0 1 2 2v8.5A1.5 1.5 0 0 0 6.5 12H2V3z"/><path d="M14 3h-4a2 2 0 0 0-2 2v8.5A1.5 1.5 0 0 1 9.5 12H14V3z"/></svg>`))
	svgNavStore      = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><path d="M2.5 5.5L8 2.5l5.5 3v5L8 13.5l-5.5-3v-5z"/><path d="M2.5 5.5L8 8.5l5.5-3"/><path d="M8 8.5v5"/></svg>`))
	svgNavVocab      = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><path d="M4 2.5h8a1 1 0 0 1 1 1v10l-5-3-5 3v-10a1 1 0 0 1 1-1z"/></svg>`))
	svgNavSettings   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><path d="M2 4h7"/><path d="M12 4h2"/><circle cx="10.5" cy="4" r="1.5"/><path d="M2 8h2"/><path d="M7 8h7"/><circle cx="5.5" cy="8" r="1.5"/><path d="M2 12h7"/><path d="M12 12h2"/><circle cx="10.5" cy="12" r="1.5"/></svg>`))
	svgThemeSun      = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><circle cx="8" cy="8" r="2.75"/><path d="M8 1.5v1.5M8 13v1.5M1.5 8H3M13 8h1.5M3.4 3.4l1.1 1.1M11.5 11.5l1.1 1.1M12.6 3.4l-1.1 1.1M4.5 11.5l-1.1 1.1"/></svg>`))
	svgThemeMoon     = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><path d="M13.2 9.8A5.5 5.5 0 0 1 6.2 2.8a5.5 5.5 0 1 0 7 7z"/></svg>`))
	svgMenuHamburger = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><path d="M2.5 4h11"/><path d="M2.5 8h11"/><path d="M2.5 12h11"/></svg>`))
	svgBackArrow     = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round"><path d="M13 8H3.5"/><path d="M7.5 4L3.5 8l4 4"/></svg>`))
)

type segmentedTab struct {
	ID    string
	Label string
}

// viewSegmentedTabs renders a borderless Apple/macOS-style segmented control:
// clearly contrasted tinted track + crisp white active pill, constant font weight (zero click jitter).
func viewSegmentedTabs(c *ui.Context, keyPrefix, activeID string, tabs []segmentedTab, fontSize float32) string {
	if len(tabs) == 0 {
		return ""
	}
	t := c.Theme()
	wp := workspacePalette(c)
	if fontSize <= 0 {
		fontSize = 12.5
	}
	idx := 0
	for i, tab := range tabs {
		if tab.ID == activeID {
			idx = i
			break
		}
	}
	trackBg := ui.RGBA(15, 23, 42, 0.055)
	activeBg := ui.Hex("#ffffff")
	activeFg := t.Text
	if wp.IsDark {
		trackBg = ui.RGBA(255, 255, 255, 0.07)
		activeBg = ui.Hex("#334155")
		activeFg = ui.Hex("#f8fafc")
	}

	parts := ui.SegmentedBase(c.Key(keyPrefix), &idx, len(tabs))
	parts.Track.Padding(3).Radius(8).Background(trackBg).Gap(2).AlignItems(ui.Center).Children(func() {
		for i, tab := range tabs {
			active := i == idx
			seg := parts.Segment(i).Padding(4, 12).Radius(6).Cursor(ui.CursorPointer)
			fg := t.TextMuted
			if active {
				fg = activeFg
				seg.Background(activeBg).Shadow(0, 1, 2, 0, ui.RGBA(15, 23, 42, 0.12))
			} else if seg.Hovered() {
				fg = t.Text
			}
			seg.Children(func() {
				ui.Text(c, tab.Label).FontSize(fontSize).FontWeight(500).TextColor(fg).SingleLine()
			})
		}
	})
	if parts.Track.Changed() && idx >= 0 && idx < len(tabs) {
		return tabs[idx].ID
	}
	return ""
}

// viewBackIconButton renders a compact unified back-arrow icon button for Exam and Review headers.
func viewBackIconButton(c *ui.Context, key string, bg, hoverBg, bdr, fg ui.Color) bool {
	btn := ui.ButtonBase(c.Key(key)).Padding(6, 8).Radius(6).
		Border(1, bdr).Background(bg).Cursor(ui.CursorPointer).Tooltip("Back to Library")
	if btn.Hovered() {
		btn.Background(hoverBg)
	}
	btn.Children(func() {
		ui.Icon(c, svgBackArrow).Size(14, 14).TextColor(fg)
	})
	return btn.Clicked()
}

// viewPlayPauseButton renders a fixed-width icon play/pause button so toggling never shifts neighbor layout.
func (a *App) viewPlayPauseButton(c *ui.Context, key string, bg, hoverBg ui.Color) {
	showPause := a.Audio.Playing() || (a.Scrubbing && a.ScrubWasPlaying)
	btn := ui.ButtonBase(c.Key(key)).Width(36).Height(30).Radius(6).Background(bg).Cursor(ui.CursorPointer).Tooltip("Play / Pause (Space)")
	if btn.Hovered() {
		btn.Background(hoverBg)
	}
	btn.Children(func() {
		if showPause {
			ui.Icon(c, svgPauseIcon).Size(14, 14).TextColor(ui.Hex("#ffffff"))
		} else {
			ui.Icon(c, svgPlayIcon).Size(14, 14).TextColor(ui.Hex("#ffffff"))
		}
	})
	if btn.Clicked() {
		a.Audio.Toggle()
	}
}

// viewAudioScrubSlider renders a glitch-free audio timeline slider (pauses while dragging, seeks once on release).
// If width > 0 it uses a fixed width; otherwise it grows to fill remaining row space.
func (a *App) viewAudioScrubSlider(c *ui.Context, key string, width float32, timeFg, durFg ui.Color, boldTime bool) {
	pos := a.Audio.Position()
	dur := a.Audio.Duration()
	durSec := dur.Seconds()
	if durSec < 1 {
		durSec = 1
	}
	displaySec := pos.Seconds()
	if a.Scrubbing {
		displaySec = a.ScrubPos
	}

	tEl := ui.Text(c, formatDuration(time.Duration(displaySec*float64(time.Second)))).FontSize(12).TextColor(timeFg)
	if boldTime {
		tEl.Bold()
	}

	slVal := displaySec
	sl := ui.Slider(c.Key(key), &slVal, 0, durSec)
	if width > 0 {
		sl.Width(width)
	} else {
		sl.Grow(1)
	}

	_, pressing := sl.PressedButton()
	if pressing || sl.Pressed() {
		if !a.Scrubbing {
			a.Scrubbing = true
			a.ScrubWasPlaying = a.Audio.Playing()
			a.Audio.Pause()
		}
		a.ScrubPos = slVal
	} else if a.Scrubbing {
		a.Scrubbing = false
		target := time.Duration(a.ScrubPos * float64(time.Second))
		if a.ScrubWasPlaying {
			a.Audio.SeekAndPlay(target)
		} else {
			a.Audio.Seek(target)
		}
	} else if sl.Changed() {
		a.Audio.Seek(time.Duration(slVal * float64(time.Second)))
	}

	ui.Text(c, formatDuration(dur)).FontSize(12).TextColor(durFg)
}

// viewSpeedButton cycles playback speed cleanly across 0.85x -> 1x -> 1.15x -> 1.25x with fixed width.
func (a *App) viewSpeedButton(c *ui.Context, key string) {
	spd := fmt.Sprintf("%.2gx", a.Audio.Speed())
	if ui.Button(c.Key(key), spd).Width(48).Clicked() {
		next := 1.0
		switch {
		case a.Audio.Speed() < 0.95:
			next = 1.0
		case a.Audio.Speed() < 1.1:
			next = 1.15
		case a.Audio.Speed() < 1.2:
			next = 1.25
		default:
			next = 0.85
		}
		a.Audio.SetSpeed(next)
	}
}

// viewKeywordsToggle renders the shared Review answer-keyword highlight pill toggle.
func (a *App) viewKeywordsToggle(c *ui.Context, key string) {
	wp := workspacePalette(c)
	kwBg := wp.ChipBg
	kwFg := wp.ChipFg
	kwBdr := wp.SubtleBdr
	lbl := "Keywords: Off"
	if a.HighlightKeywords {
		kwBg = wp.AmberBg
		kwFg = wp.AmberFg
		kwBdr = wp.AmberBdr
		lbl = "Keywords: On"
	}
	btn := ui.Box(c.Key(key)).Padding(4, 10).Radius(999).Background(kwBg).Border(1, kwBdr).Cursor(ui.CursorPointer)
	btn.Children(func() {
		ui.Text(c, lbl).FontSize(11).Bold().TextColor(kwFg)
	})
	if btn.Clicked() {
		a.HighlightKeywords = !a.HighlightKeywords
	}
}

// viewToastOverlay renders a native floating bottom-right toast notification that auto-dismisses
// without shifting any page layout.
func (a *App) viewToastOverlay(c *ui.Context) {
	if a.ToastMsg == "" {
		return
	}
	now := c.Now()
	if !a.ToastUntil.IsZero() {
		rem := a.ToastUntil.Sub(now)
		if rem <= 0 {
			a.ToastMsg = ""
			return
		}
		c.After(rem)
	}

	winW, winH := c.Size()
	const toastW float32 = 340
	const toastH float32 = 44
	x := winW - toastW - 22
	if x < 16 {
		x = 16
	}
	y := winH - toastH - 22
	if y < 64 {
		y = 64
	}

	dotColor := ui.Hex("#16a34a")
	if a.ToastIsErr {
		dotColor = ui.Hex("#dc2626")
	}

	wp := workspacePalette(c)
	toastBg := ui.Hex("#0f172a")
	toastBdr := ui.Hex("#1e293b")
	toastHover := ui.Hex("#1e293b")
	if wp.IsDark {
		toastBg = ui.Hex("#1e293b")
		toastBdr = ui.Hex("#475569")
		toastHover = ui.Hex("#334155")
	}

	ui.Overlay(c, func() {
		ui.Row(c.Key("app-toast")).Absolute().Left(x).Top(y).Width(toastW).
			Padding(10, 14).Radius(10).Background(toastBg).
			Border(1, toastBdr).Shadow(0, 8, 24, 0, ui.RGBA(15, 23, 42, 0.28)).
			AlignItems(ui.Center).Gap(10).Children(func() {
			ui.Box(c).Width(8).Height(8).Radius(999).Background(dotColor).Shrink(0)
			ui.Text(c, a.ToastMsg).FontSize(12.5).TextColor(ui.Hex("#f8fafc")).Grow(1).MinWidth(0)
			closeBtn := ui.ButtonBase(c.Key("toast-close")).Padding(2, 6).Radius(4).Cursor(ui.CursorPointer).Shrink(0)
			if closeBtn.Hovered() {
				closeBtn.Background(toastHover)
			}
			closeBtn.Children(func() {
				ui.Text(c, "×").FontSize(13).TextColor(ui.Hex("#94a3b8"))
			})
			if closeBtn.Clicked() {
				a.ToastMsg = ""
			}
		})
	})
}
