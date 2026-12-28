package app

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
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

// The signal owns keyboard and pointer selection. Notify the caller only
// when the user actually chooses another tab.
func viewSegmentedTabs(key, active string, tabs []segmentedTab, size float32, pick func(string)) {
	if len(tabs) == 0 {
		return
	}
	idx := 0
	labels := make([]string, len(tabs))
	for i, tab := range tabs {
		labels[i] = tab.Label
		if tab.ID == active {
			idx = i
		}
	}
	selected := ui.NewSignal(idx)
	viewSegmentedControl(key, selected, labels, size, func() { pick(tabs[selected.Peek()].ID) })
}

// Keep the selection bound when another control can also change it.
func viewSegmentedControl(key string, selected *ui.Signal[int], labels []string, size float32, change func()) ui.Element {
	if size <= 0 {
		size = 12.5
	}
	track := s.RGBA(15, 23, 42, .055)
	bg, fg := s.Hex("#ffffff"), s.Palette.Text
	if workspacePalette().IsDark {
		track = s.RGBA(255, 255, 255, .07)
		bg, fg = s.Hex("#334155"), s.Hex("#f8fafc")
	}
	parts := ui.SegmentedBase(selected)
	parts.Group.Key(key).Style(s.Padding(3), s.Radius(8), s.Background(track), s.Gap(2), s.Align(s.Center)).
		OnChange(change).Children(func() {
		for _, label := range labels {
			parts.Segment().Label(label).Style(s.Padding(4, 12), s.Radius(6), s.Cursor(s.CursorPointer),
				s.TextColor(s.Palette.TextMuted), s.Hover(s.TextColor(s.Palette.Text)),
				s.Checked(s.TextColor(fg), s.Background(bg), s.Shadow(s.BoxShadow{Y: 1, Blur: 2, Color: s.RGBA(15, 23, 42, .12)}))).Children(func() {
				ui.Text(label).Style(s.FontSize(size), s.FontWeight(500), s.SingleLine(true))
			})
		}
	})
	return parts.Group
}

func viewBackIconButton(key string, bg, hoverBg, bdr, fg s.Color) ui.Element {
	btn := ui.ButtonBase().Key(key).Style(s.Padding(6, 8), s.Radius(6), s.BorderWidth(1), s.BorderColor(bdr), s.Background(bg), s.Cursor(s.CursorPointer), s.Hover(s.Background(hoverBg))).Tooltip("Back to Library")
	btn.Children(func() { ui.Icon(svgBackArrow).Style(s.Width(14), s.Height(14), s.TextColor(fg)) })
	return btn
}

func (a *App) viewPlayPauseButton(key string, bg, hoverBg, fg s.Color) {
	ui.ButtonBase().Key(key).KeepFocus().Label("Play / Pause").
		Style(s.Width(36), s.Height(30), s.Radius(6), s.Background(bg), s.Cursor(s.CursorPointer), s.Hover(s.Background(hoverBg))).
		Tooltip("Play / Pause (Space)").OnClick(a.toggleAudio).Children(func() {
		ui.Dynamic(func() {
			icon := svgPlayIcon
			if a.playback.Get().playing {
				icon = svgPauseIcon
			}
			ui.Icon(icon).Style(s.Width(14), s.Height(14), s.TextColor(fg))
		})
	})
}

func (a *App) viewAudioScrubSlider(key string, width float32, timeFg, durFg s.Color, boldTime bool) {
	// Changing digits must not move the track under a dragging pointer.
	clockStyle := s.Of(s.Width(39), s.NoShrink(true), s.SingleLine(true), s.FontSize(12))
	elapsed := ui.Text(func() string { return formatDuration(time.Duration(a.playTime.Get() * float64(time.Second))) }).Style(clockStyle, s.TextColor(timeFg))
	if boldTime {
		elapsed.Style(s.FontWeight(s.Bold))
	}
	duration := ui.NewMemo(func() time.Duration { return a.playback.Get().duration })
	ui.Dynamic(func() {
		slider := ui.Slider(a.playTime, 0, max(1, duration.Get().Seconds())).Key(key).KeepFocus().Label("Playback position")
		if width > 0 {
			slider.Style(s.Width(width))
		} else {
			slider.Style(s.Grow(1))
		}
		slider.OnPress(a.scrub).OnChange(func() {
			if !a.Scrubbing {
				a.seekTo(time.Duration(a.playTime.Peek()*float64(time.Second)), false)
			}
		})
	})
	ui.Text(func() string { return formatDuration(duration.Get()) }).Style(clockStyle, s.TextColor(durFg))
}

func (a *App) viewSpeedButton(key string) {
	// Mouse clicks on the transport keep Space bound to playback or to
	// the active answer field. The controls still accept keyboard focus.
	btn := ui.Button(func() string { return fmt.Sprintf("%gx", a.playback.Get().speed) }).Key(key).KeepFocus()
	// Leave space for the full 0.85x label inside the fixed-width button.
	btn.Style(s.Width(54), s.Padding(6, 5), s.TextAlign(s.Center)).OnClick(func() {
		speed := a.Audio.Speed()
		switch {
		case speed < .95:
			speed = 1
		case speed < 1.1:
			speed = 1.15
		case speed < 1.2:
			speed = 1.25
		default:
			speed = .85
		}
		a.Audio.SetSpeed(speed)
		a.syncPlayback()
	})
}

// viewKeywordsToggle renders the shared Review answer-keyword highlight pill toggle.
func (a *App) viewKeywordsToggle(key string) {
	wp := workspacePalette()
	on := a.HighlightKeywords
	btn := ui.Box().Key(key).Style(s.Padding(4, 10), s.Radius(999), s.Background(wp.ChipBg), s.BorderWidth(1), s.BorderColor(wp.SubtleBdr), s.Cursor(s.CursorPointer),
		s.When(on, s.Background(wp.AmberBg), s.BorderColor(wp.AmberBdr)))
	btn.Children(func() {
		ui.Text(func() string {
			if on.Get() {
				return "Keywords: On"
			}
			return "Keywords: Off"
		}).Style(s.FontSize(11), s.FontWeight(s.Bold), s.TextColor(wp.ChipFg), s.When(on, s.TextColor(wp.AmberFg)))
	})
	btn.OnClick(func() { on.Set(!on.Peek()) })
}

// viewToastOverlay renders a native floating bottom-right toast notification that auto-dismisses
// without shifting any page layout.
func (a *App) viewToastOverlay() {
	c := ui.Current()
	if a.ToastMsg == "" {
		return
	}
	dismiss := func() {
		a.ToastMsg = ""
		a.toast.Notify()
	}
	ui.OnCleanup(c.After(3500*time.Millisecond, dismiss))

	winW, winH := c.Size().Get().Width, c.Size().Get().Height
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

	dotColor := s.Hex("#16a34a")
	if a.ToastIsErr {
		dotColor = s.Hex("#dc2626")
	}

	wp := workspacePalette()
	toastBg := s.Hex("#0f172a")
	toastBdr := s.Hex("#1e293b")
	toastHover := s.Hex("#1e293b")
	if wp.IsDark {
		toastBg = s.Hex("#1e293b")
		toastBdr = s.Hex("#475569")
		toastHover = s.Hex("#334155")
	}

	ui.Overlay(func() {
		ui.Row().Key("app-toast").Style(s.Position(s.Absolute), s.Left(x), s.Top(y), s.Width(toastW), s.Padding(10, 14), s.Radius(10), s.Background(toastBg), s.BorderWidth(1), s.BorderColor(toastBdr), s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: s.RGBA(15, 23, 42, 0.28)}), s.Align(s.Center), s.Gap(10)).Children(func() {
			ui.Box().Style(s.Width(8), s.Height(8), s.Radius(999), s.Background(dotColor), s.NoShrink(true))
			ui.Text(a.ToastMsg).Style(s.FontSize(12.5), s.TextColor(s.Hex("#f8fafc")), s.Grow(1), s.MinWidth(0))
			closeBtn := ui.ButtonBase().Key("toast-close").Style(s.Padding(2, 6), s.Radius(4), s.Cursor(s.CursorPointer), s.NoShrink(true))
			closeBtn.Style(s.Hover(s.Background(toastHover)))
			closeBtn.Children(func() {
				ui.Text("×").Style(s.FontSize(13), s.TextColor(s.Hex("#94a3b8")))
			})
			closeBtn.OnClick(dismiss)
		})
	})
}
