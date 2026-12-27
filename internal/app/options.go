package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/jiayx/prep9/internal/state"
)

var svgClose = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" width="16" height="16" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round"><path d="M3.5 3.5l9 9m0-9l-9 9"/></svg>`))

var contrastLabels = map[state.ContrastMode]string{
	state.ContrastStandard:      "Black on white",
	state.ContrastWhiteOnBlack:  "White on black",
	state.ContrastYellowOnBlack: "Yellow on black",
}

var textSizeLabels = map[state.TextSizeMode]string{
	state.TextSizeRegular:    "Regular",
	state.TextSizeLarge:      "Large",
	state.TextSizeExtraLarge: "Extra large",
}

func (a *App) viewOptionsOverlay(pal ExamPalette) {
	closeOptions := func() {
		a.OptionsOpen = false
		a.page.Notify()
	}
	back := func() {
		a.OptionsSub = "root"
		a.page.Notify()
	}
	title := "Options"
	switch a.OptionsSub {
	case "contrast":
		title = "Contrast"
	case "size":
		title = "Text size"
	}
	if a.OptionsSub == "root" {
		ui.Shortcut(0, ui.KeyEscape, closeOptions)
	} else {
		ui.Shortcut(0, ui.KeyEscape, back)
	}

	iconButton := func(key, label string, icon *ui.SVG, click func()) {
		ui.ButtonBase().Key(key).Label(label).Tooltip(label).OnClick(click).
			Style(s.Width(32), s.Height(32), s.Radius(7), s.Cursor(s.CursorPointer), s.Hover(s.Background(pal.SurfaceAlt))).
			Children(func() {
				ui.Icon(icon).Style(s.Width(16), s.Height(16), s.TextColor(pal.TextSecondary))
			})
	}
	// Anchor all three panels in the same space so Close stays put.
	c := ui.Current()
	size, bar := c.Size(), c.TitleBar()
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Background(pal.SurfaceAlt),
		s.Padding(16), s.PaddingTop(func() float32 {
			// On wide screens the window controls fit alongside the panel.
			if size.Get().Width < 600 || bar.Get().Bottom > 0 {
				return 52
			}
			return 16
		})).Children(func() {
		ui.Column().Style(s.Width(480), s.MaxWidth(s.Percent(100)), s.Height(288), s.MaxHeight(s.Percent(100))).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.MinHeight(0), s.Radius(14), s.BorderWidth(1), s.BorderColor(pal.Border), s.Background(pal.Surface),
				s.Shadow(s.BoxShadow{Y: 8, Blur: 28, Color: s.RGBA(15, 23, 42, .09)})).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.NoShrink(true), s.Align(s.Center), s.Padding(16, 16, 12, 22), s.Gap(8)).Children(func() {
					if a.OptionsSub != "root" {
						iconButton("opt-back", "Back to options", svgBackArrow, back)
					}
					ui.Text(title).Style(s.FontSize(19), s.FontWeight(s.Bold), s.TextColor(pal.Text))
					ui.Spacer()
					iconButton("opt-close", "Close options", svgClose, closeOptions)
				})
				ui.ScrollView().Style(s.Width(s.Fill), s.MinHeight(0), s.Padding(0, 12, 12, 12)).Children(func() {
					a.viewOptionRows(pal)
				})
			})
		})
	})
}

func (a *App) viewOptionRows(pal ExamPalette) {
	// Each entire row is a keyboard- and pointer-accessible button.
	row := func(key, label, value string, selected bool, click func()) {
		button := ui.ButtonBase().Key(key).Label(label).OnClick(click).Style(s.Width(s.Fill), s.Height(48), s.Justify(s.Start), s.Gap(10),
			s.Padding(0, 10), s.Radius(7), s.Cursor(s.CursorPointer), s.Hover(s.Background(pal.SurfaceAlt)))
		if a.OptionsSub == "root" {
			button.Value(value)
		} else {
			button.Checked(selected).Style(s.Checked(s.Background(pal.Surface.Mix(pal.ActiveBlue, .08))))
		}
		button.Children(func() {
			ui.Text(label).Style(s.FontSize(14), s.FontWeight(500), s.TextColor(pal.Text))
			ui.Spacer()
			if value != "" {
				ui.Text(value).Style(s.FontSize(13), s.TextColor(pal.TextSecondary))
			}
			if a.OptionsSub == "root" {
				ui.Icon(svgArrowRight).Style(s.Width(14), s.Height(14), s.TextColor(pal.TextMuted))
			} else if selected {
				ui.Text("✓").Style(s.FontSize(15), s.FontWeight(s.Bold), s.TextColor(pal.ActiveBlue))
			}
		})
	}

	settings := &a.State.Settings
	switch a.OptionsSub {
	case "root":
		row("opt-contrast", "Contrast", contrastLabels[settings.Contrast], false, func() {
			a.OptionsSub = "contrast"
			a.page.Notify()
		})
		row("opt-size", "Text size", textSizeLabels[settings.TextSize], false, func() {
			a.OptionsSub = "size"
			a.page.Notify()
		})
		row("opt-hide", "Hide screen", "", false, func() {
			a.OptionsOpen = false
			a.HideScreen = true
			a.page.Notify()
		})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Padding(16, 8, 8, 8), s.MarginTop(8), s.BorderWidth(1, 0, 0, 0), s.BorderColor(pal.Border)).Children(func() {
			ui.ButtonBase().Key("opt-submit").Style(s.Height(36), s.Padding(0, 15), s.Radius(7), s.Background(s.Hex("#e31837")), s.Cursor(s.CursorPointer), s.Hover(s.Background(s.Hex("#c81130")))).OnClick(func() {
				a.OptionsOpen = false
				a.ConfirmSubmit = true
				a.page.Notify()
			}).Children(func() {
				ui.Text("Go to submission page").Style(s.FontSize(13), s.FontWeight(600), s.TextColor(s.Hex("#ffffff")))
			})
		})
	case "contrast":
		for _, v := range []state.ContrastMode{state.ContrastStandard, state.ContrastWhiteOnBlack, state.ContrastYellowOnBlack} {
			row("c-"+string(v), contrastLabels[v], "", settings.Contrast == v, func() {
				settings.Contrast = v
				a.page.Notify()
				_ = a.State.Save()
			})
		}
	case "size":
		for _, v := range []state.TextSizeMode{state.TextSizeRegular, state.TextSizeLarge, state.TextSizeExtraLarge} {
			row("s-"+string(v), textSizeLabels[v], "", settings.TextSize == v, func() {
				settings.TextSize = v
				a.page.Notify()
				_ = a.State.Save()
			})
		}
	}
}
