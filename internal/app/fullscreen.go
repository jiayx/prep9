package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	svgEnterFullScreen = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20" width="20" height="20" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M8 3H3V8M12 3H17V8M17 12V17H12M8 17H3V12"/></svg>`))
	svgExitFullScreen  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20" width="20" height="20" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M3 8H8V3M12 3V8H17M17 12H12V17M8 17V12H3"/></svg>`))
)

// A window owns one control across all screens. The platform reports the
// actual state, including changes made outside the app.
type fullScreenControl struct {
	active *ui.Signal[bool]
	toggle func()
}

func (a *App) viewFullScreenButton(fg, hover s.Color, position s.Attr) {
	fs := a.fullScreen
	if fs == nil {
		return
	}
	label := func() string {
		if fs.active.Get() {
			return "Exit full screen"
		}
		return "Enter full screen"
	}
	ui.ButtonBase().Key("hdr-fs").KeepFocus().Label(label).Tooltip(label).
		Style(s.Width(fullScreenSize), s.Height(fullScreenSize), s.NoShrink(true), s.Radius(6), s.Align(s.Center), s.Justify(s.Center),
			s.Cursor(s.CursorPointer), s.Hover(s.Background(hover)), position).
		OnClick(fs.toggle).Children(func() {
		ui.Icon(func() *ui.SVG {
			if fs.active.Get() {
				return svgExitFullScreen
			}
			return svgEnterFullScreen
		}).Style(s.Width(18), s.Height(18), s.TextColor(fg))
	})
}
