package app

import (
	"fmt"
	"math"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/jiayx/prep9/internal/pack"
	"github.com/jiayx/prep9/internal/state"
)

func (a *App) viewHome() {
	c := ui.Current()
	bar := c.TitleBar().Get()
	sidebarTop := max(bar.Bottom+12, 18)
	narrow := a.narrowHome.Get()
	if !narrow && a.SidebarOpen {
		a.SidebarOpen = false
	}

	isDark := a.State.Settings.Theme == state.ThemeDark
	sidebarBg := s.Hex("#eef0f5")
	sidebarBdr := s.Hex("#dfe3ec")
	if isDark {
		sidebarBg = s.Hex("#131c2e")
		sidebarBdr = s.Hex("#1e293b")
	}

	ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch), s.Background(s.Palette.Background)).Children(func() {
		if !narrow {
			// Modern macOS-style tinted sidebar
			ui.Column().Style(s.Width(238), s.NoShrink(true), s.Height(s.Fill), s.Background(sidebarBg), s.BorderColor(sidebarBdr), s.BorderWidth(0, 1, 0, 0)).
				Children(func() {
					a.viewSidebarContent(sidebarTop, sidebarBdr, false)
				})
		}

		// Main Content Canvas
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill), s.Background(s.Palette.Background)).Children(func() {
			switch HomeTab(a.HomeTab) {
			case HomeTabOverview:
				a.viewOverview()
			case HomeTabStore:
				a.viewStore()
			case HomeTabVocab:
				a.viewVocab()
			case HomeTabSettings:
				a.viewSettings()
			default:
				a.viewLibrary()
			}
		})
	})

	if narrow && a.SidebarOpen {
		ui.Shortcut(0, ui.KeyEscape, func() {
			a.SidebarOpen = false
			a.page.Notify()
		})
		ui.Overlay(func() {
			backdrop := ui.Box().Key("sidebar-drawer-backdrop").Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Width(s.Fill), s.Height(s.Fill), s.Background(s.RGBA(15, 23, 42, 0.42)))
			backdrop.OnClick(func() {
				a.SidebarOpen = false
				a.page.Notify()
			})
			ui.Column().Key("sidebar-drawer-panel").Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Width(248), s.Height(s.Fill), s.Background(sidebarBg), s.BorderColor(sidebarBdr), s.Shadow(s.BoxShadow{X: 6, Y: 0, Blur: 24, Spread: 0, Color: s.RGBA(0, 0, 0, 0.22)}), s.BorderWidth(0, 1, 0, 0)).
				Children(func() {
					a.viewSidebarContent(sidebarTop, sidebarBdr, true)
				})
		})
	}
}

func (a *App) viewSidebarContent(sidebarTop float32, sidebarBdr s.Color, isDrawer bool) {
	isDark := a.State.Settings.Theme == state.ThemeDark
	hoverBg := s.Hex("#e3e6ee")
	if isDark {
		hoverBg = s.Hex("#1e293b")
	}

	// Draggable top area clearing macOS traffic lights
	ui.Box().Style(s.Width(s.Fill), s.Height(sidebarTop)).DragWindow()

	ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.Padding(4, 14, 12, 14), s.Gap(18)).Children(func() {
		// Brand mark
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Padding(2, 6)).DragWindow().Children(func() {
			ui.Row().Style(s.Align(s.Center)).Children(func() {
				ui.Text("Prep").Style(s.FontSize(22), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text))
				ui.Text("9").Style(s.FontSize(22), s.FontWeight(s.Bold), s.TextColor(s.Hex("#d92338")))
			})
			if isDrawer {
				closeBtn := ui.ButtonBase().Key("sidebar-drawer-close").Style(s.Width(28), s.Height(28), s.Radius(6), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer)).Tooltip("Close sidebar")
				closeBtn.Style(s.Hover(s.Background(hoverBg)))
				closeBtn.Children(func() {
					ui.Text("×").Style(s.FontSize(18), s.TextColor(s.Palette.TextMuted))
				})
				closeBtn.OnClick(func() {
					a.SidebarOpen = false
					a.page.Notify()
				})
			}
		})

		// Navigation section
		ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
			ui.Text("WORKSPACE").Style(s.FontSize(10.5), s.FontWeight(s.Bold), s.TextColor(s.Palette.TextMuted), s.Padding(0, 8, 4, 8))
			a.viewSidebarNavItem("nav-overview", string(HomeTabOverview), "Overview", svgNavOverview, "")
			a.viewSidebarNavItem("nav-library", string(HomeTabLibrary), "Library", svgNavLibrary, fmt.Sprintf("%d", len(a.Installed)))
			a.viewSidebarNavItem("nav-store", string(HomeTabStore), "Pack Store", svgNavStore, "")
			vocabCnt := ""
			if len(a.State.Vocab) > 0 {
				vocabCnt = fmt.Sprintf("%d", len(a.State.Vocab))
			}
			a.viewSidebarNavItem("nav-vocab", string(HomeTabVocab), "Vocabulary", svgNavVocab, vocabCnt)
			a.viewSidebarNavItem("nav-settings", string(HomeTabSettings), "Settings", svgNavSettings, "")
		})

		ui.Spacer()
	})

	// Footer: quick Light/Dark theme toggle + version
	ui.Row().Style(s.Width(s.Fill), s.Padding(10, 14), s.BorderColor(sidebarBdr), s.Align(s.Center), s.Justify(s.SpaceBetween), s.BorderWidth(1, 0, 0, 0)).Children(func() {
		toggleIcon := svgThemeMoon
		toggleLabel := "Dark"
		if isDark {
			toggleIcon = svgThemeSun
			toggleLabel = "Light"
		}
		themeBtn := ui.ButtonBase().Key("sidebar-theme-toggle").Style(s.Padding(5, 8), s.Radius(6), s.Cursor(s.CursorPointer)).
			Tooltip("Switch Light / Dark theme")
		themeBtn.Style(s.Hover(s.Background(hoverBg)))
		themeBtn.Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
				ui.Icon(toggleIcon).Style(s.Width(14), s.Height(14), s.TextColor(s.Palette.TextMuted))
				ui.Text(toggleLabel).Style(s.FontSize(12), s.FontWeight(500), s.TextColor(s.Palette.TextMuted))
			})
		})
		themeBtn.OnClick(func() {
			if isDark {
				a.State.Settings.Theme = state.ThemeLight
			} else {
				a.State.Settings.Theme = state.ThemeDark
			}
			ui.Current().SetTheme(appThemeFor(a.State.Settings.Theme))
			a.page.Notify()
			_ = a.State.Save()
		})

		ui.Text(appVersion).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
	})
}

// viewHomeTopBar renders a unified 52px header toolbar across all Home tabs
// (flush with macOS traffic lights, and a clean sticky top bar on Windows, iPadOS & Web).
func (a *App) viewHomeTopBar(title string, leftExtra func(), rightActions func()) {
	c := ui.Current()
	wp := workspacePalette()
	bar := c.TitleBar().Peek()
	hdrH := max(bar.Height, 52)
	narrow := a.narrowHome.Peek()
	leftPad := float32(24)
	rightPad := max(float32(24), bar.Right+12)
	if narrow {
		leftPad = max(bar.Left+12, 16)
		rightPad = max(float32(16), bar.Right+12)
	}

	ui.Row().Style(s.Width(s.Fill), s.Height(hdrH), s.NoShrink(true), s.Padding(0, rightPad, 0, leftPad), s.Background(s.Palette.Background), s.BorderColor(wp.Divider), s.Align(s.Center), s.Gap(12), s.BorderWidth(0, 0, 1, 0)).DragWindow().Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(8), s.NoShrink(true)).Children(func() {
			if narrow {
				menuBtn := ui.ButtonBase().Key("home-sidebar-toggle").Style(s.Width(32), s.Height(32), s.Radius(6), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer)).Tooltip("Toggle sidebar")
				menuBtn.Style(s.Hover(s.Background(wp.RowHover)))
				menuBtn.Children(func() {
					ui.Icon(svgMenuHamburger).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.Text))
				})
				menuBtn.OnClick(func() {
					a.SidebarOpen = !a.SidebarOpen
					a.page.Notify()
				})
			}
			ui.Text(title).Style(s.FontSize(16.5), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text))
			if leftExtra != nil {
				leftExtra()
			}
		})
		ui.Spacer().DragWindow()
		if rightActions != nil {
			ui.Row().Style(s.Align(s.Center), s.Gap(8), s.NoShrink(true)).Children(rightActions)
		}
	})
}

// viewHomePage enforces identical 52px topbar across all Home tabs with full-bleed body
// so scrollbars sit flush against the window's right edge.
func (a *App) viewHomePage(title string, leftExtra func(), rightActions func(), body func()) {
	a.viewHomeTopBar(title, leftExtra, rightActions)
	ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(body)
}

func (a *App) viewSidebarNavItem(key, tabID, label string, icon *ui.SVG, count string) {
	isDark := a.State.Settings.Theme == state.ThemeDark
	active := a.HomeTab == tabID
	bg := s.RGBA(0, 0, 0, 0)
	bdr := s.RGBA(0, 0, 0, 0)
	fg := s.Palette.TextMuted
	if active {
		bg = s.Palette.Surface
		bdr = s.Palette.Border
		fg = s.Palette.Text
	}

	row := ui.Row().Key(key).Style(s.Width(s.Fill), s.Padding(9, 12), s.Radius(8), s.Background(bg), s.BorderWidth(1), s.BorderColor(bdr), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Cursor(s.CursorPointer))
	if !active {
		row.Style(s.Hover(s.Background(s.LightDark(s.Hex("#e3e6ee"), s.Hex("#1e293b")))))
	}
	row.Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(9)).Children(func() {
			ui.Icon(icon).Style(s.Width(14), s.Height(14), s.TextColor(fg))
			ui.Text(label).Style(s.FontSize(13.5), s.FontWeight(500), s.TextColor(fg))
		})
		if count != "" {
			pillBg := s.Palette.SurfaceHover
			pillFg := s.Palette.TextMuted
			if active {
				pillBg = s.Hex("#eff6ff")
				pillFg = s.Hex("#2563eb")
				if isDark {
					pillBg = s.Hex("#1e3a5f")
					pillFg = s.Hex("#93c5fd")
				}
			}
			ui.Box().Style(s.Padding(1, 7), s.Radius(999), s.Background(pillBg)).Children(func() {
				ui.Text(count).Style(s.FontSize(11), s.FontWeight(s.Bold), s.TextColor(pillFg))
			})
		}
	})
	row.OnClick(func() {
		a.HomeTab = tabID
		a.SidebarOpen = false
		a.page.Notify()
	})
}

func (a *App) viewLibrary() {
	wp := workspacePalette()

	a.viewHomePage("Test Library", func() {
		if len(a.Installed) > 0 {
			lbl := fmt.Sprintf("%d packs", len(a.Installed))
			if len(a.Installed) == 1 {
				lbl = "1 pack"
			}
			ui.Box().Style(s.Padding(2, 9), s.Radius(999), s.Background(wp.ChipBg)).Children(func() {
				ui.Text(lbl).Style(s.FontSize(11.5), s.FontWeight(s.Bold), s.TextColor(wp.ChipFg))
			})
		}
	}, func() {
		ui.TextInput(&a.SearchQuery).Placeholder("Search packs...").Key("lib-search").Style(s.Width(220))
		ui.PrimaryButton("+ Import .zip").Key("lib-import").OnClick(func() {
			a.OpenImportDialog()
		})
	}, func() {
		ui.Dynamic(a.viewLibraryBody)
	})
}

func (a *App) viewLibraryBody() {
	c := ui.Current()
	if len(a.Installed) == 0 {
		ui.Box().Style(s.Width(s.Fill), s.Grow(1), s.Padding(18, 24, 24, 24)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(12), s.Background(s.Palette.Surface), s.Radius(12), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Padding(48)).Children(func() {
				ui.Text("No IELTS Packs Installed Yet").Style(s.FontSize(19), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text))
				ui.Text("This native client ships with zero bundled questions. Subscribe to a catalog.json URL in Pack Store, or drag a local .zip pack here.").Style(s.FontSize(13.5), s.TextColor(s.Palette.TextMuted))
				ui.Row().Style(s.Gap(10), s.Padding(8, 0, 0, 0)).Children(func() {
					ui.PrimaryButton("Browse Pack Store").Key("empty-store").OnClick(func() {
						a.HomeTab = string(HomeTabStore)
						a.page.Notify()
					})
					ui.Button("Import Local .zip...").Key("empty-import").OnClick(func() {
						a.OpenImportDialog()
					})
				})
			})
		})
		return
	}

	// Compact Filter & View-Mode Bar
	ui.Row().Style(s.Width(s.Fill), s.Padding(16, 24, 12, 24), s.Wrap(true), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(10)).Children(func() {
		ui.Row().Style(s.Wrap(true), s.Align(s.Center), s.Gap(8)).Children(func() {
			viewSegmentedTabs("lib-stat", a.LibraryStatus, []segmentedTab{
				{ID: "all", Label: "All"},
				{ID: "practiced", Label: "Practiced"},
				{ID: "unstarted", Label: "Unstarted"},
			}, 12, func(picked string) {
				a.LibraryStatus = picked
				a.page.Notify()
			})
			part := ui.NewSignal(a.LibraryPart)
			ui.Select(part, []string{"All Parts", "P1", "P2", "P3", "Full"}).Key("lib-part").Style(s.Width(112)).OnChange(func() { a.LibraryPart = part.Peek(); a.page.Notify() })
		})

		viewMode := "cards"
		if a.LibraryCompact {
			viewMode = "compact"
		}
		viewSegmentedTabs("lib-view", viewMode, []segmentedTab{
			{ID: "cards", Label: "Cards"},
			{ID: "compact", Label: "List"},
		}, 12, func(picked string) {
			a.LibraryCompact = picked == "compact"
			a.page.Notify()
		})
	})

	q := strings.ToLower(strings.TrimSpace(a.SearchQuery.Get()))
	var filtered []pack.InstalledPack
	for _, p := range a.Installed {
		if q != "" && !strings.Contains(strings.ToLower(p.Manifest.Title+" "+p.Manifest.Book+" "+strings.Join(p.Manifest.Tags, " ")), q) {
			continue
		}
		_, hasAttempt := a.State.Attempts[p.Manifest.ID]
		hasHist := a.State.LatestRecord(p.Manifest.ID) != nil
		practiced := hasAttempt || hasHist
		if a.LibraryStatus == "practiced" && !practiced {
			continue
		}
		if a.LibraryStatus == "unstarted" && practiced {
			continue
		}
		if a.LibraryPart != "" && a.LibraryPart != "All Parts" {
			isFull := p.Manifest.Kind != "reading-passage" && p.Manifest.Kind != "reading-only"
			if a.LibraryPart == "Full" {
				if !isFull {
					continue
				}
			} else {
				partVal := p.Manifest.Facets["Part"]
				if partVal == "" {
					for _, tg := range p.Manifest.Tags {
						if tg == "P1" || tg == "P2" || tg == "P3" {
							partVal = tg
							break
						}
					}
				}
				if partVal != a.LibraryPart {
					continue
				}
			}
		}
		filtered = append(filtered, p)
	}

	if len(filtered) == 0 {
		ui.Box().Style(s.Width(s.Fill), s.Grow(1), s.Padding(2, 24, 24, 24)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(8), s.Background(s.Palette.Surface), s.Radius(12), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Padding(36)).Children(func() {
				ui.Text("No packs match the current filter.").Style(s.FontSize(13.5), s.TextColor(s.Palette.TextMuted))
			})
		})
		return
	}

	if a.LibraryCompact {
		ui.Box().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Padding(2, 24, 24, 24)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Surface), s.Radius(12), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Overflow(s.Clip)).Children(func() {
				ui.ScrollView().Key("lib-scroll").TrackScroll(a.LibraryScroll).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					ui.Column().Style(s.Width(s.Fill)).Children(func() {
						for i, p := range filtered {
							a.viewInstalledCompactRow(p, i < len(filtered)-1)
						}
					})
				})
			})
		})
		return
	}

	// Responsive 2-column card grid (accounting for pinned 238px sidebar so card action buttons always fit)
	winW := c.Size().Get().Width
	availW := winW
	if availW >= 860 {
		availW -= 238
	}
	cols := 2
	if availW > 0 && availW < 920 {
		cols = 1
	}

	ui.ScrollView().Key("lib-scroll").TrackScroll(a.LibraryScroll).Style(s.Width(s.Fill), s.Grow(1)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(14), s.Padding(2, 24, 28, 24)).Children(func() {
			for i := 0; i < len(filtered); i += cols {
				ui.Row().Key(fmt.Sprintf("lib-grid-r-%d", i)).Style(s.Width(s.Fill), s.Gap(14), s.Align(s.Stretch)).Children(func() {
					for j := 0; j < cols; j++ {
						idx := i + j
						if idx < len(filtered) {
							a.viewInstalledCard(filtered[idx])
						} else {
							// Empty spacer to keep odd last card aligned to half width
							ui.Box().Style(s.Grow(1), s.MinWidth(0))
						}
					}
				})
			}
		})
	})
}

func (a *App) viewInstalledCompactRow(p pack.InstalledPack, withDivider bool) {
	wp := workspacePalette()
	isReadingOnly := p.Manifest.Kind == "reading-passage" || p.Manifest.Kind == "reading-only"
	rec := a.State.LatestRecord(p.Manifest.ID)

	row := ui.Row().Key("crow-"+p.Manifest.ID).Style(s.Width(s.Fill), s.Padding(11, 22, 11, 18), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(12))
	if withDivider {
		row.Style(s.BorderWidth(0, 0, 1, 0), s.BorderColor(wp.Divider))
	}
	row.Style(s.Hover(s.Background(wp.RowHover)))
	row.Children(func() {
		ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(p.Manifest.Title).Style(s.FontSize(13.5), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text))
			if rec != nil && rec.Total > 0 {
				pct := int(math.Round(float64(rec.RawScore) * 100 / float64(rec.Total)))
				ui.Box().Style(s.Padding(1, 7), s.Radius(999), s.Background(wp.GreenBg), s.NoShrink(true)).Children(func() {
					ui.Textf("%d/%d · %d%%", rec.RawScore, rec.Total, pct).Style(s.FontSize(10.5), s.FontWeight(s.Bold), s.TextColor(wp.GreenFg))
				})
			}
			if !p.InstalledAt.IsZero() {
				ui.Text(p.InstalledAt.Local().Format("01-02 15:04")).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
			}
		})
		ui.Row().Style(s.Align(s.Center), s.Gap(6), s.NoShrink(true)).Children(func() {
			if isReadingOnly {
				ui.PrimaryButton("Start").Key("cr-open-" + p.Manifest.ID).OnClick(func() {
					a.OpenTest(p.Manifest.ID, "reading", "single")
				})
				ui.Button("Review").Key("cr-rev-" + p.Manifest.ID).OnClick(func() {
					a.OpenResults(p.Manifest.ID, "reading")
				})
			} else {
				ui.PrimaryButton("Mock").Key("cr-full-" + p.Manifest.ID).OnClick(func() {
					a.OpenTest(p.Manifest.ID, "listening", "full")
				})
				ui.Button("Review").Key("cr-rev-" + p.Manifest.ID).OnClick(func() {
					a.OpenResults(p.Manifest.ID, "listening")
				})
			}
		})
	})
}

func (a *App) viewInstalledCard(p pack.InstalledPack) {
	wp := workspacePalette()
	att, hasAttempt := a.State.Attempts[p.Manifest.ID]
	isReadingOnly := p.Manifest.Kind == "reading-passage" || p.Manifest.Kind == "reading-only"
	rec := a.State.LatestRecord(p.Manifest.ID)

	ui.Column().Key("card-"+p.Manifest.ID).Style(s.Grow(1), s.MinWidth(0), s.Padding(16, 18), s.Radius(12), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Justify(s.SpaceBetween), s.Gap(14)).Children(func() {
		// Top section: Title + Status Pill + ⋯ menu + single muted metadata line
		ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8)).Children(func() {
				ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Gap(8)).Children(func() {
					ui.Text(p.Manifest.Title).Style(s.FontSize(15), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text))
					if rec != nil && rec.Total > 0 {
						pct := int(math.Round(float64(rec.RawScore) * 100 / float64(rec.Total)))
						ui.Box().Style(s.Padding(1, 8), s.Radius(999), s.Background(wp.GreenBg), s.NoShrink(true)).Children(func() {
							ui.Textf("%d/%d · %d%%", rec.RawScore, rec.Total, pct).Style(s.FontSize(11), s.FontWeight(s.Bold), s.TextColor(wp.GreenFg))
						})
					} else if hasAttempt {
						ui.Box().Style(s.Padding(1, 8), s.Radius(999), s.Background(wp.BlueBg), s.NoShrink(true)).Children(func() {
							ui.Text("In Progress").Style(s.FontSize(11), s.FontWeight(s.Bold), s.TextColor(wp.BlueFg))
						})
					}
				})

				moreBtn := ui.ButtonBase().Key("more-"+p.Manifest.ID).Style(s.Padding(3, 7), s.Radius(6), s.Cursor(s.CursorPointer), s.NoShrink(true))
				moreBtn.Style(s.Hover(s.Background(wp.RowHover)))
				moreBtn.PopoverMenuButton(func(m *ui.Menu) {
					if hasAttempt {
						m.Item("Reset Progress").OnClick(func() {
							a.ResetTest(p.Manifest.ID, p.Manifest.Title)
						})
					}
					m.Item("Remove Pack").OnClick(func() {
						_ = a.Packs.RemovePack(p.Manifest.ID)
						a.RefreshInstalled()
						a.ShowToast(fmt.Sprintf("Removed %s", p.Manifest.Title), false)
					})
				}).Children(func() {
					ui.Text("⋯").Style(s.FontSize(15), s.FontWeight(s.Bold), s.TextColor(s.Palette.TextMuted))
				})
			})

			meta := make([]string, 0, 5)
			if p.Manifest.Book != "" {
				meta = append(meta, p.Manifest.Book)
			}
			if p.SizeOnDisk > 0 {
				meta = append(meta, formatBytes(p.SizeOnDisk))
			}
			if hasAttempt {
				rAnswered := countValidAnswers(att.ReadingAnswers, p.ReadingQNums)
				rTotal := len(p.ReadingQNums)
				if rTotal == 0 {
					rTotal = 40
				}
				if isReadingOnly {
					meta = append(meta, fmt.Sprintf("Reading %d/%d", rAnswered, rTotal))
				} else {
					lAnswered := countValidAnswers(att.ListeningAnswers, p.ListeningQNums)
					lTotal := len(p.ListeningQNums)
					if lTotal == 0 {
						lTotal = 40
					}
					meta = append(meta, fmt.Sprintf("L %d/%d · R %d/%d", lAnswered, lTotal, rAnswered, rTotal))
				}
				meta = append(meta, "Saved "+att.UpdatedAt.Local().Format("01-02 15:04"))
			}
			if len(meta) > 0 {
				ui.Text(strings.Join(meta, "  ·  ")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.Width(s.Fill))
			}
		})

		// Bottom action bar: Primary Start + quiet section quick links (L/R/W) + Review
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8), s.Padding(10, 0, 0, 0), s.BorderColor(wp.Divider), s.BorderWidth(1, 0, 0, 0)).Children(func() {
			ui.Row().Style(s.Wrap(true), s.Align(s.Center), s.Gap(6)).Children(func() {
				if isReadingOnly {
					startLbl := "Start"
					if hasAttempt {
						startLbl = "Continue"
					}
					ui.PrimaryButton(startLbl).Key("r-only-" + p.Manifest.ID).Style(s.NoShrink(true)).OnClick(func() {
						a.OpenTest(p.Manifest.ID, "reading", "single")
					})
				} else {
					startLbl := "Start Mock"
					if hasAttempt {
						startLbl = "Continue"
					}
					ui.PrimaryButton(startLbl).Key("full-" + p.Manifest.ID).Style(s.NoShrink(true)).OnClick(func() {
						a.OpenTest(p.Manifest.ID, "listening", "full")
					})
					for _, sec := range []struct {
						id, lbl string
					}{
						{"listening", "Listening"},
						{"reading", "Reading"},
						{"writing", "Writing"},
					} {
						sb := ui.ButtonBase().Key(sec.id+"-"+p.Manifest.ID).Style(s.Padding(5, 8), s.Radius(6), s.Cursor(s.CursorPointer), s.NoShrink(true))
						sb.Style(s.TextColor(s.Palette.TextMuted), s.Hover(s.Background(wp.RowHover), s.TextColor(s.Palette.Text)))
						sb.Children(func() {
							ui.Text(sec.lbl).Style(s.FontSize(12), s.FontWeight(500), s.SingleLine(true))
						})
						sb.OnClick(func() {
							a.OpenTest(p.Manifest.ID, sec.id, "single")
						})
					}
				}
			})

			revTab := "listening"
			if isReadingOnly {
				revTab = "reading"
			}
			ui.Button("Review").Key("rev-" + p.Manifest.ID).Style(s.NoShrink(true)).OnClick(func() {
				a.OpenResults(p.Manifest.ID, revTab)
			})
		})
	})
}

func countValidAnswers(answers map[int]string, validNums map[int]bool) int {
	n := 0
	for qNum, val := range answers {
		if strings.TrimSpace(val) == "" {
			continue
		}
		if len(validNums) > 0 && !validNums[qNum] {
			continue
		}
		n++
	}
	return n
}
