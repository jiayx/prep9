package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const fullScreenSize = 32

type toolbarLayout struct {
	height, left, right float32
	compact             bool
}

func windowToolbar(bar ui.TitleBar) toolbarLayout {
	return toolbarLayout{height: max(bar.Height+12, 56), left: max(bar.Left+12, 20), right: max(bar.Right+12, 20)}
}

func (m toolbarLayout) fullScreenPosition() s.Attr {
	return s.Of(s.Position(s.Absolute), s.Top((m.height-fullScreenSize)/2), s.Right(m.right))
}

// Reserve the corner for the window control. Wrap actions as a group when
// they no longer fit alongside the title, keeping focused inputs mounted.
func (a *App) viewToolbar(bg, border, fg, hover s.Color, title, actions func()) {
	c := ui.Current()
	bar, size := c.TitleBar(), c.Size()
	var reserve float32
	if a.fullScreen != nil {
		reserve = fullScreenSize + 10
	}
	layout := ui.NewMemo(func() toolbarLayout {
		b := bar.Get()
		m := windowToolbar(b)
		m.compact = size.Get().Width < 600
		if a.Screen == ScreenHome {
			m.height = max(b.Height, 52)
			if !a.narrowHome.Get() {
				m.left = 24 // The sidebar already clears the macOS window controls.
			}
		}
		return m
	})
	ui.Row().Style(s.Width(s.Fill), s.NoShrink(true), s.Background(bg), s.BorderColor(border), s.BorderWidth(0, 0, 1, 0),
		s.Gap(10), s.Dynamic(func() s.Attr {
			m := layout.Get()
			pad := (m.height - fullScreenSize) / 2
			if m.compact {
				// Give the second row the entire width on small screens.
				return s.Of(s.Direction(s.Vertical), s.Align(s.Stretch), s.Padding(pad, m.right, pad-1, m.left))
			}
			return s.Of(s.Wrap(true), s.Justify(s.SpaceBetween), s.Align(s.Center), s.Padding(pad, m.right+reserve, pad-1, m.left))
		})).DragWindow().Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(10), s.MinWidth(0), s.MinHeight(fullScreenSize), s.Dynamic(func() s.Attr {
			if layout.Get().compact {
				return s.PaddingRight(reserve)
			}
			if a.Screen == ScreenResults {
				// Give a long test title the space left after the score and actions.
				return s.Of(s.Basis(156), s.Grow(1))
			}
			return s.Attr{}
		})).Children(title)
		if actions != nil {
			ui.Row().Style(s.Align(s.Center), s.Gap(8), s.MinWidth(0), s.Wrap(true)).Children(actions)
		}
		a.viewFullScreenButton(fg, hover, s.Dynamic(func() s.Attr { return layout.Get().fullScreenPosition() }))
	})
}
