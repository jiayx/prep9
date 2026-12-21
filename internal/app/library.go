package app

import (
	"fmt"
	"math"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/jiayx/prep9/internal/pack"
	"github.com/jiayx/prep9/internal/state"
)

func (a *App) viewHome(c *ui.Context) {
	t := c.Theme()
	bar := c.TitleBar()
	sidebarTop := max(bar.Bottom+12, 18)
	winW, _ := c.Size()
	narrow := winW > 0 && winW < 860
	if !narrow && a.SidebarOpen {
		a.SidebarOpen = false
	}

	isDark := a.State.Settings.Theme == state.ThemeDark
	sidebarBg := ui.Hex("#eef0f5")
	sidebarBdr := ui.Hex("#dfe3ec")
	if isDark {
		sidebarBg = ui.Hex("#131c2e")
		sidebarBdr = ui.Hex("#1e293b")
	}

	ui.Row(c).Fill().AlignItems(ui.Stretch).Background(t.Background).Children(func() {
		if !narrow {
			// Modern macOS-style tinted sidebar
			ui.Column(c).Width(238).Shrink(0).FillHeight().
				Background(sidebarBg).
				BorderWidth(0, 1, 0, 0).BorderColor(sidebarBdr).
				Children(func() {
					a.viewSidebarContent(c, sidebarTop, sidebarBdr, false)
				})
		}

		// Main Content Canvas
		ui.Column(c).Grow(1).MinWidth(0).FillHeight().Background(t.Background).Children(func() {
			switch HomeTab(a.HomeTab) {
			case HomeTabOverview:
				a.viewOverview(c)
			case HomeTabStore:
				a.viewStore(c)
			case HomeTabVocab:
				a.viewVocab(c)
			case HomeTabSettings:
				a.viewSettings(c)
			default:
				a.viewLibrary(c)
			}
		})
	})

	if narrow && a.SidebarOpen {
		if c.Shortcut(0, ui.KeyEscape) {
			a.SidebarOpen = false
		}
		ui.Overlay(c, func() {
			backdrop := ui.Box(c.Key("sidebar-drawer-backdrop")).Absolute().Top(0).Left(0).Fill().
				Background(ui.RGBA(15, 23, 42, 0.42))
			if backdrop.Clicked() {
				a.SidebarOpen = false
			}
			ui.Column(c.Key("sidebar-drawer-panel")).Absolute().Top(0).Left(0).Width(248).FillHeight().
				Background(sidebarBg).
				BorderWidth(0, 1, 0, 0).BorderColor(sidebarBdr).
				Shadow(6, 0, 24, 0, ui.RGBA(0, 0, 0, 0.22)).
				Children(func() {
					a.viewSidebarContent(c, sidebarTop, sidebarBdr, true)
				})
		})
	}
}

func (a *App) viewSidebarContent(c *ui.Context, sidebarTop float32, sidebarBdr ui.Color, isDrawer bool) {
	t := c.Theme()
	isDark := a.State.Settings.Theme == state.ThemeDark
	hoverBg := ui.Hex("#e3e6ee")
	if isDark {
		hoverBg = ui.Hex("#1e293b")
	}

	// Draggable top area clearing macOS traffic lights
	ui.Box(c).FillWidth().Height(sidebarTop).DragWindow()

	ui.Column(c).FillWidth().Grow(1).Padding(4, 14, 12, 14).Gap(18).Children(func() {
		// Brand mark
		ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Padding(2, 6).DragWindow().Children(func() {
			ui.Row(c).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "Prep").FontSize(22).Bold().TextColor(t.Text)
				ui.Text(c, "9").FontSize(22).Bold().TextColor(ui.Hex("#d92338"))
			})
			if isDrawer {
				closeBtn := ui.ButtonBase(c.Key("sidebar-drawer-close")).Width(28).Height(28).Radius(6).
					AlignItems(ui.Center).Justify(ui.Center).Cursor(ui.CursorPointer).Tooltip("Close sidebar")
				if closeBtn.Hovered() {
					closeBtn.Background(hoverBg)
				}
				closeBtn.Children(func() {
					ui.Text(c, "×").FontSize(18).TextColor(t.TextMuted)
				})
				if closeBtn.Clicked() {
					a.SidebarOpen = false
				}
			}
		})

		// Navigation section
		ui.Column(c).FillWidth().Gap(4).Children(func() {
			ui.Text(c, "WORKSPACE").FontSize(10.5).Bold().TextColor(t.TextMuted).Padding(0, 8, 4, 8)
			a.viewSidebarNavItem(c, "nav-overview", string(HomeTabOverview), "Overview", svgNavOverview, "")
			a.viewSidebarNavItem(c, "nav-library", string(HomeTabLibrary), "Library", svgNavLibrary, fmt.Sprintf("%d", len(a.Installed)))
			a.viewSidebarNavItem(c, "nav-store", string(HomeTabStore), "Pack Store", svgNavStore, "")
			vocabCnt := ""
			if len(a.State.Vocab) > 0 {
				vocabCnt = fmt.Sprintf("%d", len(a.State.Vocab))
			}
			a.viewSidebarNavItem(c, "nav-vocab", string(HomeTabVocab), "Vocabulary", svgNavVocab, vocabCnt)
			a.viewSidebarNavItem(c, "nav-settings", string(HomeTabSettings), "Settings", svgNavSettings, "")
		})

		ui.Spacer(c)
	})

	// Footer: quick Light/Dark theme toggle + version
	ui.Row(c).FillWidth().Padding(10, 14).BorderWidth(1, 0, 0, 0).BorderColor(sidebarBdr).
		AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
		toggleIcon := svgThemeMoon
		toggleLabel := "Dark"
		if isDark {
			toggleIcon = svgThemeSun
			toggleLabel = "Light"
		}
		themeBtn := ui.ButtonBase(c.Key("sidebar-theme-toggle")).Padding(5, 8).Radius(6).Cursor(ui.CursorPointer).
			Tooltip("Switch Light / Dark theme")
		if themeBtn.Hovered() {
			themeBtn.Background(hoverBg)
		}
		themeBtn.Children(func() {
			ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
				ui.Icon(c, toggleIcon).Size(14, 14).TextColor(t.TextMuted)
				ui.Text(c, toggleLabel).FontSize(12).FontWeight(500).TextColor(t.TextMuted)
			})
		})
		if themeBtn.Clicked() {
			if isDark {
				a.State.Settings.Theme = state.ThemeLight
			} else {
				a.State.Settings.Theme = state.ThemeDark
			}
			_ = a.State.Save()
		}

		ui.Text(c, appVersion).FontSize(11).TextColor(t.TextMuted)
	})
}

// viewHomeTopBar renders a unified 52px header toolbar across all Home tabs
// (flush with macOS traffic lights, and a clean sticky top bar on Windows, iPadOS & Web).
func (a *App) viewHomeTopBar(c *ui.Context, title string, leftExtra func(), rightActions func()) {
	t := c.Theme()
	wp := workspacePalette(c)
	bar := c.TitleBar()
	hdrH := max(bar.Height, 52)
	winW, _ := c.Size()
	narrow := winW > 0 && winW < 860
	leftPad := float32(24)
	rightPad := float32(24)
	if narrow {
		leftPad = max(bar.Left+12, 16)
		rightPad = 16
	}

	ui.Row(c).FillWidth().Height(hdrH).Shrink(0).Padding(0, rightPad, 0, leftPad).Background(t.Background).
		BorderWidth(0, 0, 1, 0).BorderColor(wp.Divider).AlignItems(ui.Center).Gap(12).DragWindow().Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(8).Shrink(0).Children(func() {
			if narrow {
				menuBtn := ui.ButtonBase(c.Key("home-sidebar-toggle")).Width(32).Height(32).Radius(6).
					AlignItems(ui.Center).Justify(ui.Center).Cursor(ui.CursorPointer).Tooltip("Toggle sidebar")
				if menuBtn.Hovered() {
					menuBtn.Background(wp.RowHover)
				}
				menuBtn.Children(func() {
					ui.Icon(c, svgMenuHamburger).Size(16, 16).TextColor(t.Text)
				})
				if menuBtn.Clicked() {
					a.SidebarOpen = !a.SidebarOpen
				}
			}
			ui.Text(c, title).FontSize(16.5).Bold().TextColor(t.Text)
			if leftExtra != nil {
				leftExtra()
			}
		})
		ui.Spacer(c).DragWindow()
		if rightActions != nil {
			ui.Row(c).AlignItems(ui.Center).Gap(8).Shrink(0).Children(rightActions)
		}
	})
}

// viewHomePage enforces identical 52px topbar across all Home tabs with full-bleed body
// so scrollbars sit flush against the window's right edge.
func (a *App) viewHomePage(c *ui.Context, title string, leftExtra func(), rightActions func(), body func()) {
	a.viewHomeTopBar(c, title, leftExtra, rightActions)
	ui.Column(c).FillWidth().Grow(1).MinHeight(0).Children(body)
}

func (a *App) viewSidebarNavItem(c *ui.Context, key, tabID, label string, icon *ui.SVG, count string) {
	t := c.Theme()
	isDark := a.State.Settings.Theme == state.ThemeDark
	active := a.HomeTab == tabID
	bg := ui.RGBA(0, 0, 0, 0)
	bdr := ui.RGBA(0, 0, 0, 0)
	fg := t.TextMuted
	if active {
		bg = t.Surface
		bdr = t.Border
		fg = t.Text
	}

	row := ui.Row(c.Key(key)).FillWidth().Padding(9, 12).Radius(8).Background(bg).Border(1, bdr).
		AlignItems(ui.Center).Justify(ui.SpaceBetween).Cursor(ui.CursorPointer)
	if !active && row.Hovered() {
		if isDark {
			row.Background(ui.Hex("#1e293b"))
		} else {
			row.Background(ui.Hex("#e3e6ee"))
		}
	}
	row.Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(9).Children(func() {
			ui.Icon(c, icon).Size(14, 14).TextColor(fg)
			ui.Text(c, label).FontSize(13.5).FontWeight(500).TextColor(fg)
		})
		if count != "" {
			pillBg := t.SurfaceHover
			pillFg := t.TextMuted
			if active {
				pillBg = ui.Hex("#eff6ff")
				pillFg = ui.Hex("#2563eb")
				if isDark {
					pillBg = ui.Hex("#1e3a5f")
					pillFg = ui.Hex("#93c5fd")
				}
			}
			ui.Box(c).Padding(1, 7).Radius(999).Background(pillBg).Children(func() {
				ui.Text(c, count).FontSize(11).Bold().TextColor(pillFg)
			})
		}
	})
	if row.Clicked() {
		a.HomeTab = tabID
		a.SidebarOpen = false
	}
}

func (a *App) viewLibrary(c *ui.Context) {
	wp := workspacePalette(c)

	a.viewHomePage(c, "Test Library", func() {
		if len(a.Installed) > 0 {
			lbl := fmt.Sprintf("%d packs", len(a.Installed))
			if len(a.Installed) == 1 {
				lbl = "1 pack"
			}
			ui.Box(c).Padding(2, 9).Radius(999).Background(wp.ChipBg).Children(func() {
				ui.Text(c, lbl).FontSize(11.5).Bold().TextColor(wp.ChipFg)
			})
		}
	}, func() {
		ui.TextInput(c.Key("lib-search"), &a.SearchQuery).Placeholder("Search packs...").Width(220)
		if ui.PrimaryButton(c.Key("lib-import"), "+ Import .zip").Clicked() {
			a.OpenImportDialog()
		}
	}, func() {
		a.viewLibraryBody(c)
	})
}

func (a *App) viewLibraryBody(c *ui.Context) {
	t := c.Theme()

	if len(a.Installed) == 0 {
		ui.Box(c).FillWidth().Grow(1).Padding(18, 24, 24, 24).Children(func() {
			ui.Column(c).Fill().Center().Gap(12).Background(t.Surface).Radius(12).
				Border(1, t.Border).Padding(48).Children(func() {
				ui.Text(c, "No IELTS Packs Installed Yet").FontSize(19).Bold().TextColor(t.Text)
				ui.Text(c, "This native client ships with zero bundled questions. Subscribe to a catalog.json URL in Pack Store, or drag a local .zip pack here.").FontSize(13.5).TextColor(t.TextMuted)
				ui.Row(c).Gap(10).Padding(8, 0, 0, 0).Children(func() {
					if ui.PrimaryButton(c.Key("empty-store"), "Browse Pack Store").Clicked() {
						a.HomeTab = string(HomeTabStore)
					}
					if ui.Button(c.Key("empty-import"), "Import Local .zip...").Clicked() {
						a.OpenImportDialog()
					}
				})
			})
		})
		return
	}

	// Compact Filter & View-Mode Bar
	ui.Row(c).FillWidth().Padding(16, 24, 12, 24).Wrap().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(10).Children(func() {
		ui.Row(c).Wrap().AlignItems(ui.Center).Gap(8).Children(func() {
			if picked := viewSegmentedTabs(c, "lib-stat", a.LibraryStatus, []segmentedTab{
				{ID: "all", Label: "All"},
				{ID: "practiced", Label: "Practiced"},
				{ID: "unstarted", Label: "Unstarted"},
			}, 12); picked != "" {
				a.LibraryStatus = picked
			}
			ui.Select(c.Key("lib-part"), &a.LibraryPart, []string{"All Parts", "P1", "P2", "P3", "Full"}).Width(112)
		})

		viewMode := "cards"
		if a.LibraryCompact {
			viewMode = "compact"
		}
		if picked := viewSegmentedTabs(c, "lib-view", viewMode, []segmentedTab{
			{ID: "cards", Label: "Cards"},
			{ID: "compact", Label: "List"},
		}, 12); picked != "" {
			a.LibraryCompact = picked == "compact"
		}
	})

	q := strings.ToLower(strings.TrimSpace(a.SearchQuery))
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
		ui.Box(c).FillWidth().Grow(1).Padding(2, 24, 24, 24).Children(func() {
			ui.Column(c).Fill().Center().Gap(8).Background(t.Surface).Radius(12).
				Border(1, t.Border).Padding(36).Children(func() {
				ui.Text(c, "No packs match the current filter.").FontSize(13.5).TextColor(t.TextMuted)
			})
		})
		return
	}

	if a.LibraryCompact {
		ui.Box(c).FillWidth().Grow(1).MinHeight(0).Padding(2, 24, 24, 24).Children(func() {
			ui.Column(c).Fill().Background(t.Surface).Radius(12).Border(1, t.Border).Clip().Children(func() {
				ui.Scroll(c.Key("lib-scroll")).TrackScroll(&a.LibraryScroll).Fill().Children(func() {
					ui.Column(c).FillWidth().Children(func() {
						for i, p := range filtered {
							a.viewInstalledCompactRow(c, p, i < len(filtered)-1)
						}
					})
				})
			})
		})
		return
	}

	// Responsive 2-column card grid (accounting for pinned 238px sidebar so card action buttons always fit)
	winW, _ := c.Size()
	availW := winW
	if availW >= 860 {
		availW -= 238
	}
	cols := 2
	if availW > 0 && availW < 920 {
		cols = 1
	}

	ui.Scroll(c.Key("lib-scroll")).TrackScroll(&a.LibraryScroll).FillWidth().Grow(1).Children(func() {
		ui.Column(c).FillWidth().Gap(14).Padding(2, 24, 28, 24).Children(func() {
			for i := 0; i < len(filtered); i += cols {
				ui.Row(c.Key(fmt.Sprintf("lib-grid-r-%d", i))).FillWidth().Gap(14).AlignItems(ui.Stretch).Children(func() {
					for j := 0; j < cols; j++ {
						idx := i + j
						if idx < len(filtered) {
							a.viewInstalledCard(c, filtered[idx])
						} else {
							// Empty spacer to keep odd last card aligned to half width
							ui.Box(c).Grow(1).MinWidth(0)
						}
					}
				})
			}
		})
	})
}

func (a *App) viewInstalledCompactRow(c *ui.Context, p pack.InstalledPack, withDivider bool) {
	t := c.Theme()
	wp := workspacePalette(c)
	isReadingOnly := p.Manifest.Kind == "reading-passage" || p.Manifest.Kind == "reading-only"
	rec := a.State.LatestRecord(p.Manifest.ID)

	row := ui.Row(c.Key("crow-"+p.Manifest.ID)).FillWidth().Padding(11, 22, 11, 18).
		AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(12)
	if withDivider {
		row.BorderWidth(0, 0, 1, 0).BorderColor(wp.Divider)
	}
	if row.Hovered() {
		row.Background(wp.RowHover)
	}
	row.Children(func() {
		ui.Row(c).Grow(1).MinWidth(0).AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Text(c, p.Manifest.Title).FontSize(13.5).Bold().TextColor(t.Text)
			if rec != nil && rec.Total > 0 {
				pct := int(math.Round(float64(rec.RawScore) * 100 / float64(rec.Total)))
				ui.Box(c).Padding(1, 7).Radius(999).Background(wp.GreenBg).Shrink(0).Children(func() {
					ui.Textf(c, "%d/%d · %d%%", rec.RawScore, rec.Total, pct).FontSize(10.5).Bold().TextColor(wp.GreenFg)
				})
			}
			if !p.InstalledAt.IsZero() {
				ui.Text(c, p.InstalledAt.Local().Format("01-02 15:04")).FontSize(11).TextColor(t.TextMuted).Shrink(0)
			}
		})
		ui.Row(c).AlignItems(ui.Center).Gap(6).Shrink(0).Children(func() {
			if isReadingOnly {
				if ui.PrimaryButton(c.Key("cr-open-"+p.Manifest.ID), "Start").Clicked() {
					a.OpenTest(p.Manifest.ID, "reading", "single")
				}
				if ui.Button(c.Key("cr-rev-"+p.Manifest.ID), "Review").Clicked() {
					a.OpenResults(p.Manifest.ID, "reading")
				}
			} else {
				if ui.PrimaryButton(c.Key("cr-full-"+p.Manifest.ID), "Mock").Clicked() {
					a.OpenTest(p.Manifest.ID, "listening", "full")
				}
				if ui.Button(c.Key("cr-rev-"+p.Manifest.ID), "Review").Clicked() {
					a.OpenResults(p.Manifest.ID, "listening")
				}
			}
		})
	})
}

func (a *App) viewInstalledCard(c *ui.Context, p pack.InstalledPack) {
	t := c.Theme()
	wp := workspacePalette(c)
	att, hasAttempt := a.State.Attempts[p.Manifest.ID]
	isReadingOnly := p.Manifest.Kind == "reading-passage" || p.Manifest.Kind == "reading-only"
	rec := a.State.LatestRecord(p.Manifest.ID)

	ui.Column(c.Key("card-"+p.Manifest.ID)).Grow(1).MinWidth(0).Padding(16, 18).Radius(12).
		Background(t.Surface).Border(1, t.Border).Justify(ui.SpaceBetween).Gap(14).Children(func() {
		// Top section: Title + Status Pill + ⋯ menu + single muted metadata line
		ui.Column(c).FillWidth().Gap(6).Children(func() {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
				ui.Row(c).Grow(1).MinWidth(0).AlignItems(ui.Center).Gap(8).Children(func() {
					ui.Text(c, p.Manifest.Title).FontSize(15).Bold().TextColor(t.Text)
					if rec != nil && rec.Total > 0 {
						pct := int(math.Round(float64(rec.RawScore) * 100 / float64(rec.Total)))
						ui.Box(c).Padding(1, 8).Radius(999).Background(wp.GreenBg).Shrink(0).Children(func() {
							ui.Textf(c, "%d/%d · %d%%", rec.RawScore, rec.Total, pct).FontSize(11).Bold().TextColor(wp.GreenFg)
						})
					} else if hasAttempt {
						ui.Box(c).Padding(1, 8).Radius(999).Background(wp.BlueBg).Shrink(0).Children(func() {
							ui.Text(c, "In Progress").FontSize(11).Bold().TextColor(wp.BlueFg)
						})
					}
				})

				moreBtn := ui.ButtonBase(c.Key("more-"+p.Manifest.ID)).Padding(3, 7).Radius(6).Cursor(ui.CursorPointer).Shrink(0)
				if moreBtn.Hovered() {
					moreBtn.Background(wp.RowHover)
				}
				moreBtn.PopoverMenuButton(func(m *ui.Menu) {
					if hasAttempt {
						if m.Item("Reset Progress").Chosen() {
							a.ResetTest(p.Manifest.ID, p.Manifest.Title)
						}
					}
					if m.Item("Remove Pack").Chosen() {
						_ = a.Packs.RemovePack(p.Manifest.ID)
						a.RefreshInstalled()
						a.ShowToast(fmt.Sprintf("Removed %s", p.Manifest.Title), false)
					}
				}).Children(func() {
					ui.Text(c, "⋯").FontSize(15).Bold().TextColor(t.TextMuted)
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
				ui.Text(c, strings.Join(meta, "  ·  ")).FontSize(12).TextColor(t.TextMuted).FillWidth()
			}
		})

		// Bottom action bar: Primary Start + quiet section quick links (L/R/W) + Review
		ui.Row(c).FillWidth().Wrap().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).
			Padding(10, 0, 0, 0).BorderWidth(1, 0, 0, 0).BorderColor(wp.Divider).Children(func() {
			ui.Row(c).Wrap().AlignItems(ui.Center).Gap(6).Children(func() {
				if isReadingOnly {
					startLbl := "Start"
					if hasAttempt {
						startLbl = "Continue"
					}
					if ui.PrimaryButton(c.Key("r-only-"+p.Manifest.ID), startLbl).Shrink(0).Clicked() {
						a.OpenTest(p.Manifest.ID, "reading", "single")
					}
				} else {
					startLbl := "Start Mock"
					if hasAttempt {
						startLbl = "Continue"
					}
					if ui.PrimaryButton(c.Key("full-"+p.Manifest.ID), startLbl).Shrink(0).Clicked() {
						a.OpenTest(p.Manifest.ID, "listening", "full")
					}
					for _, sec := range []struct {
						id, lbl string
					}{
						{"listening", "Listening"},
						{"reading", "Reading"},
						{"writing", "Writing"},
					} {
						sb := ui.ButtonBase(c.Key(sec.id+"-"+p.Manifest.ID)).Padding(5, 8).Radius(6).Cursor(ui.CursorPointer).Shrink(0)
						fg := t.TextMuted
						if sb.Hovered() {
							sb.Background(wp.RowHover)
							fg = t.Text
						}
						sb.Children(func() {
							ui.Text(c, sec.lbl).FontSize(12).FontWeight(500).TextColor(fg).SingleLine()
						})
						if sb.Clicked() {
							a.OpenTest(p.Manifest.ID, sec.id, "single")
						}
					}
				}
			})

			revTab := "listening"
			if isReadingOnly {
				revTab = "reading"
			}
			if ui.Button(c.Key("rev-"+p.Manifest.ID), "Review").Shrink(0).Clicked() {
				a.OpenResults(p.Manifest.ID, revTab)
			}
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
