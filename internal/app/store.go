package app

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/jiayx/prep9/internal/pack"
)

var (
	yearMonthRe = regexp.MustCompile(`^\d{4}-\d{2}$`)
	partTagRe   = regexp.MustCompile(`(?i)^P[1-4]$`)
)

func frequencyLabel(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "高频", "high":
		return "高频"
	case "中频", "medium":
		return "中频"
	case "低频", "low":
		return "低频"
	}
	return ""
}

// The upstream ID is permanent even when a passage changes frequency.
func packFacets(facets map[string]string, tags []string) map[string]string {
	out := make(map[string]string, len(facets)+3)
	for k, v := range facets {
		if ks, vs := strings.TrimSpace(k), strings.TrimSpace(v); ks != "" && vs != "" {
			if label := frequencyLabel(vs); ks == "Frequency" && label != "" {
				vs = label
			}
			out[ks] = vs
		}
	}
	for _, raw := range tags {
		t := strings.TrimSpace(raw)
		if t == "" {
			continue
		}
		if _, ok := out["Part"]; !ok && partTagRe.MatchString(t) {
			out["Part"] = strings.ToUpper(t)
			continue
		}
		if _, ok := out["Month"]; !ok && yearMonthRe.MatchString(t) {
			out["Month"] = t
			continue
		}
		if label := frequencyLabel(t); label != "" && out["Frequency"] == "" {
			out["Frequency"] = label
		}
	}
	return out
}

func entryFacets(e pack.CatalogEntry) map[string]string {
	return packFacets(e.Facets, e.Tags)
}

func catalogTime(raw string) string {
	t, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return ""
	}
	return "Generated " + t.Local().Format("2006-01-02 15:04")
}

func (a *App) updateCount() int {
	changed := map[string]bool{}
	for _, u := range a.State.CatalogURLs {
		if cat := a.Catalogs[u]; cat != nil {
			for _, e := range cat.Packs {
				if p := a.InstalledByID(e.ID); p != nil && p.Compare(e) != pack.Unchanged {
					changed[e.ID] = true
				}
			}
		}
	}
	return len(changed)
}

type storeListItem struct {
	SourceURL  string
	SourceName string
	Entry      pack.CatalogEntry
	Change     pack.Change
}

// Only the filtered, explicitly selected updates are included. Keep the old
// pack on each failed install and refresh the library once after the batch.
func (a *App) updateShown(items []storeListItem) {
	if a.packChanges != 0 {
		a.ShowToast("Wait for the current download to finish.", false)
		return
	}
	var entries []pack.CatalogEntry
	seen := map[string]bool{}
	for _, item := range items {
		e := item.Entry
		if local := a.InstalledByID(e.ID); local == nil || local.Compare(e) == pack.Unchanged {
			continue
		}
		if seen[e.ID] {
			a.ShowToast("Select one source to resolve duplicate pack IDs.", false)
			return
		}
		seen[e.ID] = true
		entries = append(entries, e)
	}
	if len(entries) == 0 {
		return
	}
	for _, e := range entries {
		a.rememberDrafts(e.ID)
	}
	a.updateBatch = len(entries)
	a.page.Notify()
	a.changePack(func() (string, error) {
		var firstErr error
		count := 0
		for _, e := range entries {
			if _, err := a.Packs.DownloadAndInstall(context.Background(), e, nil); err != nil {
				if firstErr == nil {
					firstErr = fmt.Errorf("%s: %w", e.Title, err)
				}
				continue
			}
			count++
		}
		return fmt.Sprintf("Updated %d of %d packs", count, len(entries)), firstErr
	})
}

func (a *App) viewStore() {
	// Collect all packs & per-source counts
	type sourceMeta struct {
		url   string
		name  string
		count int
	}
	var sources []sourceMeta
	var allItems []storeListItem
	for _, u := range a.State.CatalogURLs {
		cat := a.Catalogs[u]
		if cat == nil {
			continue
		}
		name := strings.TrimSpace(cat.SourceName)
		if name == "" {
			name = u
		}
		sources = append(sources, sourceMeta{url: u, name: name, count: len(cat.Packs)})
		for _, entry := range cat.Packs {
			it := storeListItem{SourceURL: u, SourceName: name, Entry: entry}
			if p := a.InstalledByID(entry.ID); p != nil {
				it.Change = p.Compare(entry)
			}
			allItems = append(allItems, it)
		}
	}

	// Validate active source selection
	if a.StoreSourceURL != "" {
		found := false
		for _, s := range sources {
			if s.url == a.StoreSourceURL {
				found = true
				break
			}
		}
		if !found {
			a.StoreSourceURL = ""
		}
	}

	// Filter by active source first so category & generic facet dropdowns reflect the selected source
	sourceFiltered := make([]storeListItem, 0, len(allItems))
	updates := 0
	catSet := map[string]bool{}
	facetVals := map[string]map[string]bool{}
	for _, it := range allItems {
		if a.StoreSourceURL != "" && it.SourceURL != a.StoreSourceURL {
			continue
		}
		sourceFiltered = append(sourceFiltered, it)
		if it.Change != pack.Unchanged {
			updates++
		}
		if bk := strings.TrimSpace(it.Entry.Book); bk != "" {
			catSet[bk] = true
		}
		for fk, fv := range entryFacets(it.Entry) {
			if facetVals[fk] == nil {
				facetVals[fk] = map[string]bool{}
			}
			facetVals[fk][fv] = true
		}
	}
	categories := make([]string, 0, len(catSet)+1)
	categories = append(categories, "All Categories")
	var sortedCats []string
	for k := range catSet {
		sortedCats = append(sortedCats, k)
	}
	sort.Strings(sortedCats)
	categories = append(categories, sortedCats...)
	if a.StoreCategory == "" || (a.StoreCategory != "All Categories" && !catSet[a.StoreCategory]) {
		a.StoreCategory = "All Categories"
	}

	// Build sorted generic facet keys & option lists (only expose facets with >= 2 distinct values)
	var facetKeys []string
	facetOpts := map[string][]string{}
	for fk, vset := range facetVals {
		if len(vset) < 2 {
			continue
		}
		facetKeys = append(facetKeys, fk)
		vals := make([]string, 0, len(vset))
		for v := range vset {
			vals = append(vals, v)
		}
		if strings.EqualFold(fk, "Month") {
			// Newest month first
			sort.Sort(sort.Reverse(sort.StringSlice(vals)))
		} else {
			sort.Strings(vals)
		}
		allLabel := "All " + fk
		switch fk {
		case "Frequency":
			allLabel = allFrequencies
		case "Month", "Part":
			allLabel += "s"
		}
		facetOpts[fk] = append([]string{allLabel}, vals...)
	}
	sort.Strings(facetKeys)
	if a.StoreFacets == nil {
		a.StoreFacets = map[string]string{}
	}
	for fk, sel := range a.StoreFacets {
		if sel != "" && !facetVals[fk][sel] {
			delete(a.StoreFacets, fk)
		}
	}

	matches := ui.NewMemoFunc(func() []storeListItem {
		// Apply search, category, generic facets, and install-status filters
		q := strings.ToLower(strings.TrimSpace(a.StoreSearch.Get()))
		filtered := make([]storeListItem, 0, len(sourceFiltered))
		for _, it := range sourceFiltered {
			if a.StoreCategory != "All Categories" && strings.TrimSpace(it.Entry.Book) != a.StoreCategory {
				continue
			}
			if len(a.StoreFacets) > 0 {
				ef := entryFacets(it.Entry)
				matched := true
				for fk, want := range a.StoreFacets {
					if want != "" && ef[fk] != want {
						matched = false
						break
					}
				}
				if !matched {
					continue
				}
			}
			installed := a.IsInstalled(it.Entry.ID)
			if a.StoreStatus == "installed" && !installed {
				continue
			}
			if a.StoreStatus == "not-installed" && installed {
				continue
			}
			if a.StoreStatus == "updates" && it.Change == pack.Unchanged {
				continue
			}
			if q != "" {
				hay := strings.ToLower(it.Entry.Title + " " + it.Entry.Book + " " + it.Entry.ID + " " + strings.Join(it.Entry.Tags, " "))
				if !strings.Contains(hay, q) {
					continue
				}
			}
			filtered = append(filtered, it)
		}

		// Apply sorting
		switch a.StoreSort {
		case "Title A–Z":
			sort.SliceStable(filtered, func(i, j int) bool {
				return strings.ToLower(filtered[i].Entry.Title) < strings.ToLower(filtered[j].Entry.Title)
			})
		case "Title Z–A":
			sort.SliceStable(filtered, func(i, j int) bool {
				return strings.ToLower(filtered[i].Entry.Title) > strings.ToLower(filtered[j].Entry.Title)
			})
		case "Size ↑":
			sort.SliceStable(filtered, func(i, j int) bool {
				return filtered[i].Entry.SizeBytes < filtered[j].Entry.SizeBytes
			})
		case "Size ↓":
			sort.SliceStable(filtered, func(i, j int) bool {
				return filtered[i].Entry.SizeBytes > filtered[j].Entry.SizeBytes
			})
		case "Book / Part":
			sort.SliceStable(filtered, func(i, j int) bool {
				bi, bj := strings.ToLower(filtered[i].Entry.Book), strings.ToLower(filtered[j].Entry.Book)
				if bi != bj {
					return bi < bj
				}
				if filtered[i].Entry.TestNumber != filtered[j].Entry.TestNumber {
					return filtered[i].Entry.TestNumber < filtered[j].Entry.TestNumber
				}
				return strings.ToLower(filtered[i].Entry.Title) < strings.ToLower(filtered[j].Entry.Title)
			})
		}

		return filtered
	}, nil)
	// 1. Unified Top Toolbar
	wp := workspacePalette()
	hasFilters := a.StoreCategory != "All Categories" || a.StoreStatus != "all" || a.StoreSourceURL != "" || len(a.StoreFacets) > 0
	a.viewHomePage("Pack Store", func() {
		ui.Dynamic(func() {
			filtered := matches.Get()
			if len(allItems) > 0 {
				ui.Box().Style(style.Padding(2, 9), style.Radius(999), style.Background(wp.ChipBg)).Children(func() {
					ui.Textf("%d / %d", len(filtered), len(allItems)).Style(style.FontSize(11.5), style.FontWeight(style.Bold), style.TextColor(wp.ChipFg))
				})
			}
			if hasFilters || a.StoreSearch.Get() != "" {
				clrBtn := ui.ButtonBase().Key("store-clear-filters").Style(style.Padding(2, 9), style.Radius(999), style.Background(wp.BlueBg), style.BorderWidth(1), style.BorderColor(wp.BlueBdr), style.Cursor(style.CursorPointer))
				clrBtn.Style(style.Hover(style.Background(wp.RowHover)))
				clrBtn.Children(func() {
					ui.Text("Clear ×").Style(style.FontSize(11.5), style.FontWeight(style.Bold), style.TextColor(wp.BlueFg))
				})
				clrBtn.OnClick(func() {
					a.StoreSearch.Set("")
					a.page.Notify()
					a.StoreCategory = "All Categories"
					a.StoreStatus = "all"
					a.StoreSourceURL = ""
					a.StoreFacets = map[string]string{}
				})
			}
		})
	}, func() {
		ui.TextInput(&a.StoreSearch).Placeholder("Search title, book, tags...").Key("store-search").Style(style.Width(220))
		srcLbl := fmt.Sprintf("Sources (%d)", len(a.State.CatalogURLs))
		ui.Button(srcLbl).Key("toggle-sources").OnClick(func() {
			a.StoreSourcesOpen = !a.StoreSourcesOpen
			a.page.Notify()
		})
		refreshLbl := "Refresh"
		if a.CatalogLoading {
			refreshLbl = "Refreshing..."
		}
		ui.Button(refreshLbl).Key("cat-refresh").Disabled(a.CatalogLoading || len(a.State.CatalogURLs) == 0).OnClick(func() {
			a.RefreshCatalogs()
		})
	}, func() {
		ui.Column().Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0), style.Padding(14, 24, 24, 24), style.Gap(12)).Children(func() {
			// 2. Filter & Sort Bar (when packs are loaded)
			if len(sources) > 0 {
				ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(8)).Children(func() {
					viewSegmentedTabs("sstat", a.StoreStatus, []segmentedTab{
						{ID: "all", Label: "All"},
						{ID: "not-installed", Label: "Available"},
						{ID: "installed", Label: "Installed"},
						{ID: "updates", Label: fmt.Sprintf("Updates (%d)", updates)},
					}, 12, func(picked string) {
						a.StoreStatus = picked
						a.StoreScroll.ScrollTo(0, 0)
						a.page.Notify()
					})
					u := a.StoreSourceURL
					if len(sources) == 1 {
						u = sources[0].url
					}
					if cat := a.Catalogs[u]; cat != nil {
						if stamp := catalogTime(cat.UpdatedAt); stamp != "" {
							ui.Text(stamp).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted)).Tooltip(cat.SourceName + " · Local time")
						}
					}
				})
				ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(8)).Children(func() {
					ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(8)).Children(func() {
						// Source selector when multiple sources exist
						if len(sources) > 1 {
							srcOpts := make([]string, 0, len(sources)+1)
							srcOpts = append(srcOpts, fmt.Sprintf("All Sources (%d)", len(allItems)))
							curSrcLabel := srcOpts[0]
							labelToURL := map[string]string{srcOpts[0]: ""}
							for _, s := range sources {
								lbl := fmt.Sprintf("%s (%d)", s.name, s.count)
								srcOpts = append(srcOpts, lbl)
								labelToURL[lbl] = s.url
								if s.url == a.StoreSourceURL {
									curSrcLabel = lbl
								}
							}
							sel := ui.NewSignal(curSrcLabel)
							ui.Select(sel, srcOpts).Key("store-src-sel").Style(style.Width(190)).OnChange(func() {
								a.StoreSourceURL = labelToURL[sel.Peek()]
								a.StoreCategory = "All Categories"
								a.StoreFacets = map[string]string{}
								a.page.Notify()
							})
						}

						// Category / Book dropdown
						if len(categories) > 2 {
							category := ui.NewSignal(a.StoreCategory)
							ui.Select(category, categories).Key("store-cat-sel").Style(style.Width(160)).OnChange(func() { a.StoreCategory = category.Peek(); a.page.Notify() })
						}

						// Generic data-driven facet dropdowns (e.g. Frequency, Month, or any custom catalog facet)
						for _, fk := range facetKeys {
							opts := facetOpts[fk]
							allLbl := opts[0]
							cur := a.StoreFacets[fk]
							if cur == "" {
								cur = allLbl
							}
							sel := ui.NewSignal(cur)
							width := float32(120)
							if fk == "Frequency" {
								width = 150
							}
							ui.Select(sel, opts).Key("store-facet-" + fk).Style(style.Width(width)).OnChange(func() {
								if sel.Peek() == allLbl {
									delete(a.StoreFacets, fk)
								} else {
									a.StoreFacets[fk] = sel.Peek()
								}
								a.page.Notify()
							})
						}

					})

					ui.Row().Style(style.Align(style.Center), style.Gap(8)).Children(func() {
						ui.Text("Sort:").Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
						sortOrder := ui.NewSignal(a.StoreSort)
						ui.Select(sortOrder, []string{
							"Default",
							"Title A–Z",
							"Title Z–A",
							"Size ↑",
							"Size ↓",
							"Book / Part",
						}).Key("store-sort-sel").
							Style(style.Width(128)).OnChange(func() { a.StoreSort = sortOrder.Peek(); a.page.Notify() })
					})
				})
			}

			ui.Dynamic(func() {
				filtered := matches.Get()
				if a.updateBatch != 0 {
					ui.Textf("Updating %d packs…", a.updateBatch).Style(style.TextColor(wp.BlueFg), style.FontSize(12.5))
				} else if a.StoreStatus == "updates" && len(filtered) > 1 {
					confirm := ui.NewSignal(false)
					ui.Row().Style(style.Width(style.Fill), style.Gap(8), style.Align(style.Center), style.Justify(style.SpaceBetween)).Children(func() {
						ui.Text("Changes to a passage or answer key start a new attempt. Previous results stay in History.").
							Style(style.TextColor(style.Palette.TextMuted), style.FontSize(12), style.Grow(1), style.MinWidth(0))
						ui.Dynamic(func() {
							if confirm.Get() {
								ui.Button("Cancel").Key("cancel-batch").OnClick(func() { confirm.Set(false) })
								ui.PrimaryButton("Confirm update").Key("confirm-batch").OnClick(func() { a.updateShown(filtered) })
							} else {
								ui.PrimaryButton(fmt.Sprintf("Update %d packs", len(filtered))).Key("update-shown").OnClick(func() { confirm.Set(true) })
							}
						})
					})
				}
				if len(filtered) == 0 {
					ui.Column().Style(style.Width(style.Fill), style.Grow(1), style.Align(style.Center), style.Justify(style.Center), style.Background(style.Palette.Surface), style.Radius(12), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Padding(40), style.Gap(10)).Children(func() {
						if len(allItems) == 0 {
							ui.Text("No Catalog Packs Loaded").Style(style.FontSize(16), style.FontWeight(style.Bold), style.TextColor(style.Palette.Text))
							ui.Text("Subscribe to a catalog.json URL or local path to browse and download test packs.").Style(style.FontSize(13), style.TextColor(style.Palette.TextMuted))
							ui.PrimaryButton("+ Add Catalog Source").Key("empty-add-src").OnClick(func() {
								a.StoreSourcesOpen = true
								a.page.Notify()
							})
						} else if a.StoreStatus == "updates" && updates == 0 {
							ui.Text("All installed packs are up to date.").Style(style.FontSize(15), style.FontWeight(style.Bold), style.TextColor(style.Palette.Text))
						} else {
							ui.Text("No Matching Packs").Style(style.FontSize(16), style.FontWeight(style.Bold), style.TextColor(style.Palette.Text))
							ui.Text("Try clearing your search query or changing the category/status filter.").Style(style.FontSize(13), style.TextColor(style.Palette.TextMuted))
						}
					})
				} else {
					ui.Column().Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0), style.Background(style.Palette.Surface), style.Radius(12), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Overflow(style.Clip)).Children(func() {
						key := func(it storeListItem) string { return it.SourceURL + "|" + it.Entry.ID }
						last := key(filtered[len(filtered)-1])
						ui.List(filtered, key, func(item storeListItem, _ ui.ListRow) {
							ui.Dynamic(func() {
								a.downloads.Get()
								a.viewStoreCompactRow(item, key(item) != last)
							})
						}).EstimatedRowHeight(68).Key("store-vlist").TrackScroll(a.StoreScroll).Style(style.Width(style.Fill), style.Height(style.Fill))
					})
				}
			})
		})
	})

	if a.StoreSourcesOpen {
		a.viewSourcesModal()
	}
}

func (a *App) viewSourcesModal() {
	wp := workspacePalette()
	dismiss := func() { a.StoreSourcesOpen = false; a.page.Notify() }
	ui.Shortcut(0, ui.KeyEscape, dismiss)

	ui.Overlay(func() {
		// Soft dimmed backdrop; clicking outside closes modal cleanly
		backdrop := ui.Box().Key("src-modal-bg").Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(style.RGBA(15, 23, 42, 0.42)), style.Align(style.Center), style.Justify(style.Center))
		backdrop.Children(func() {
			// Stop click propagation by rendering sheet inside backdrop
			sheet := ui.Column().Key("src-modal-sheet").Style(style.Width(540), style.MaxWidth(style.Percent(90)), style.Background(style.Palette.Surface), style.Radius(14), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Shadow(style.BoxShadow{X: 0, Y: 16, Blur: 40, Spread: 0, Color: style.RGBA(15, 23, 42, 0.28)}))

			sheet.Children(func() {
				// Header
				ui.Row().Style(style.Width(style.Fill), style.Padding(16, 20), style.BorderColor(wp.Divider), style.Align(style.Center), style.Justify(style.SpaceBetween), style.BorderWidth(0, 0, 1, 0)).Children(func() {
					ui.Column().Style(style.Gap(2)).Children(func() {
						ui.Text("Catalog Sources").Style(style.FontSize(16), style.FontWeight(style.Bold), style.TextColor(style.Palette.Text))
						ui.Text("Subscribe to remote or local catalog.json feeds.").Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
					})
					closeBtn := ui.ButtonBase().Key("src-modal-close").Style(style.Width(28), style.Height(28), style.Radius(6), style.Cursor(style.CursorPointer))
					closeBtn.Style(style.Hover(style.Background(style.Palette.SurfaceHover)))
					closeBtn.Children(func() {
						ui.Text("×").Style(style.FontSize(16), style.TextColor(style.Palette.TextMuted))
					})
					closeBtn.OnClick(dismiss)
				})

				// Source List Body
				if len(a.State.CatalogURLs) == 0 {
					ui.Column().Style(style.Width(style.Fill), style.Padding(28, 20), style.Align(style.Center), style.Justify(style.Center), style.Gap(4)).Children(func() {
						ui.Text("No sources subscribed yet").Style(style.FontSize(13.5), style.FontWeight(style.Bold), style.TextColor(style.Palette.Text))
						ui.Text("Add a catalog.json URL or local file path below to get started.").Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
					})
				} else {
					ui.ScrollView().Key("src-modal-list").Style(style.Width(style.Fill), style.MaxHeight(300)).Children(func() {
						ui.Column().Style(style.Width(style.Fill)).Children(func() {
							for i, u := range a.State.CatalogURLs {
								errMsg := a.CatalogErrors[u]
								dotColor := style.Hex("#16a34a")
								if errMsg != "" {
									dotColor = style.Hex("#dc2626")
								}
								title := u
								packCount := 0
								if cat := a.Catalogs[u]; cat != nil {
									if strings.TrimSpace(cat.SourceName) != "" {
										title = cat.SourceName
									}
									packCount = len(cat.Packs)
								}
								itemCol := ui.Column().Key("msrc-"+u).Style(style.Width(style.Fill), style.Padding(12, 22, 12, 20), style.Gap(8))
								if i < len(a.State.CatalogURLs)-1 {
									itemCol.Style(style.BorderWidth(0, 0, 1, 0), style.BorderColor(wp.Divider))
								}
								errExpanded := errMsg != "" && a.ExpandedSourceErrURL == u
								itemCol.Children(func() {
									ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(12)).Children(func() {
										ui.Row().Style(style.Grow(1), style.MinWidth(0), style.Align(style.Center), style.Gap(10)).Children(func() {
											ui.Box().Style(style.Width(7), style.Height(7), style.Radius(999), style.Background(dotColor), style.NoShrink(true))
											ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(2)).Children(func() {
												ui.Row().Style(style.Align(style.Center), style.Gap(8)).Children(func() {
													ui.Text(title).Style(style.FontSize(13.5), style.FontWeight(style.Bold), style.TextColor(style.Palette.Text))
													if errMsg == "" {
														ui.Box().Style(style.Padding(1, 7), style.Radius(999), style.Background(wp.ChipBg), style.NoShrink(true)).Children(func() {
															ui.Textf("%d packs", packCount).Style(style.FontSize(10.5), style.TextColor(wp.ChipFg))
														})
													} else {
														badgeLbl := "! Error ▾"
														if errExpanded {
															badgeLbl = "! Error ▴"
														}
														errBadge := ui.ButtonBase().Key("src-err-btn-"+u).Style(style.Padding(2, 8), style.Radius(999), style.Background(wp.RedBg), style.BorderWidth(1), style.BorderColor(wp.RedBdr), style.Cursor(style.CursorPointer), style.NoShrink(true))
														errBadge.Children(func() {
															ui.Text(badgeLbl).Style(style.FontSize(10.5), style.FontWeight(style.Bold), style.TextColor(wp.RedFg))
														})
														errBadge.OnClick(func() {
															a.page.Notify()
															if errExpanded {
																a.ExpandedSourceErrURL = ""
															} else {
																a.ExpandedSourceErrURL = u
															}
														})
													}
												})
												if title != u {
													if cat := a.Catalogs[u]; cat != nil {
														if stamp := catalogTime(cat.UpdatedAt); stamp != "" {
															ui.Text(stamp).Style(style.FontSize(11.5), style.TextColor(style.Palette.TextMuted))
														}
													}
													ui.Text(u).Style(style.FontSize(11), style.TextColor(style.Palette.TextMuted), style.Width(style.Fill))
												}
											})
										})

										rmBtn := ui.ButtonBase().Key("rm-src-"+u).Style(style.Padding(4, 10), style.Radius(6), style.Cursor(style.CursorPointer), style.NoShrink(true))
										rmBtn.Style(style.TextColor(style.Palette.TextMuted), style.Hover(style.Background(wp.RedBg), style.TextColor(wp.RedFg)))
										rmBtn.Children(func() {
											ui.Text("Remove").Style(style.FontSize(12))
										})
										rmBtn.OnClick(func() {
											a.page.Notify()
											if a.ExpandedSourceErrURL == u {
												a.ExpandedSourceErrURL = ""
											}
											a.RemoveCatalogURL(u)
										})
									})

									if errExpanded {
										ui.Box().Key("src-err-box-"+u).Style(style.Width(style.Fill), style.Padding(8, 10), style.Radius(6), style.Background(wp.RedBg), style.BorderWidth(1), style.BorderColor(wp.RedBdr)).Children(func() {
											ui.Text(errMsg).Style(style.FontSize(11.5), style.TextColor(wp.RedFg), style.LineHeight(1.45), style.Width(style.Fill))
										})
									}
								})
							}
						})
					})
				}

				// Footer: Add Source Input
				ui.Row().Style(style.Width(style.Fill), style.Padding(14, 20), style.Background(wp.SubtleBg), style.BorderColor(wp.Divider), style.Align(style.Center), style.Gap(8), style.BorderWidth(1, 0, 0, 0), style.Radius(0, 0, 14, 14)).Children(func() {
					ui.TextInput(&a.CatalogURLInput).
						Placeholder("https://.../catalog.json or /path/to/catalog.json").Key("cat-url-input").
						Style(style.Grow(1))
					ui.PrimaryButton("Add Source").Key("cat-add").OnClick(func() {
						a.AddCatalogURL(a.CatalogURLInput.Peek())
					})
				})
			})

			sheet.OnPressOutside(dismiss)
		})
	})
}

func (a *App) viewStoreCompactRow(item storeListItem, withDivider bool) {
	wp := workspacePalette()
	entry := item.Entry
	inst := a.InstalledByID(entry.ID)
	installed := inst != nil

	a.dlMu.Lock()
	dp := a.Downloads[entry.ID]
	var active bool
	var done, total int64
	var dlErr string
	if dp != nil {
		active = dp.Active
		done = dp.Downloaded
		total = dp.Total
		dlErr = dp.Err
	}
	a.dlMu.Unlock()

	row := ui.Row().Key("srow-"+entry.ID).Style(style.Width(style.Fill), style.Padding(11, 22, 11, 16), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(14))
	if withDivider {
		row.Style(style.BorderWidth(0, 0, 1, 0), style.BorderColor(wp.Divider))
	}
	row.Style(style.Hover(style.Background(wp.RowHover)))

	row.Children(func() {
		// Left: Title + single compact metadata line
		dlErrExpanded := dlErr != "" && !active && a.ExpandedDownloadErrID == entry.ID
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(3)).Children(func() {
			ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(8)).Children(func() {
				ui.Text(entry.Title).Style(style.FontSize(14), style.FontWeight(style.Bold), style.TextColor(style.Palette.Text), style.MinWidth(0), style.SingleLine(true)).TooltipTruncated()
				if installed {
					label, bg, fg := "Installed", wp.GreenBg, wp.GreenFg
					switch item.Change {
					case pack.QuestionsChanged:
						label, bg, fg = "Questions changed", wp.AmberBg, wp.AmberFg
					case pack.DetailsChanged:
						label, bg, fg = "Details changed", wp.BlueBg, wp.BlueFg
					}
					ui.Box().Style(style.Padding(1, 7), style.Radius(999), style.Background(bg), style.NoShrink(true)).Children(func() {
						ui.Text(label).Style(style.FontSize(10.5), style.FontWeight(style.Bold), style.TextColor(fg))
					})
				}
				if dlErr != "" && !active {
					lbl := "! Failed ▾"
					if dlErrExpanded {
						lbl = "! Failed ▴"
					}
					eb := ui.ButtonBase().Key("dl-err-btn-"+entry.ID).Style(style.Padding(1, 7), style.Radius(999), style.Background(wp.RedBg), style.BorderWidth(1), style.BorderColor(wp.RedBdr), style.Cursor(style.CursorPointer), style.NoShrink(true))
					eb.Children(func() {
						ui.Text(lbl).Style(style.FontSize(10.5), style.FontWeight(style.Bold), style.TextColor(wp.RedFg))
					})
					eb.OnClick(func() {
						a.downloads.Notify()
						if dlErrExpanded {
							a.ExpandedDownloadErrID = ""
						} else {
							a.ExpandedDownloadErrID = entry.ID
						}
					})
				}
			})

			metaParts := make([]string, 0, 5)
			if entry.Book != "" {
				metaParts = append(metaParts, entry.Book)
			}
			if entry.SizeBytes > 0 {
				metaParts = append(metaParts, formatBytes(entry.SizeBytes))
			}
			facets := entryFacets(entry)
			for _, k := range []string{"Frequency", "Month"} {
				if v := facets[k]; v != "" {
					metaParts = append(metaParts, v)
				}
			}
			if len(a.Catalogs) > 1 && a.StoreSourceURL == "" {
				metaParts = append(metaParts, item.SourceName)
				if stamp := catalogTime(a.Catalogs[item.SourceURL].UpdatedAt); stamp != "" {
					metaParts = append(metaParts, stamp)
				}
			}
			ui.Text(strings.Join(metaParts, " · ")).Style(style.FontSize(11.5), style.TextColor(style.Palette.TextMuted), style.Width(style.Fill))
			if item.Change == pack.QuestionsChanged {
				if _, ok := a.State.Attempts[entry.ID]; ok || a.State.LatestRecord(entry.ID) != nil {
					ui.Text("Changes may start a new attempt. Previous results stay in History.").Style(style.FontSize(11.5), style.TextColor(wp.AmberFg), style.Width(style.Fill))
				}
			}

			if dlErrExpanded {
				ui.Box().Key("dl-err-box-"+entry.ID).Style(style.Width(style.Fill), style.Padding(6, 9), style.Radius(6), style.Background(wp.RedBg), style.BorderWidth(1), style.BorderColor(wp.RedBdr)).Children(func() {
					ui.Text(dlErr).Style(style.FontSize(11), style.TextColor(wp.RedFg), style.LineHeight(1.4), style.Width(style.Fill))
				})
			}
		})

		// Right: Compact progress or action buttons
		ui.Row().Style(style.Gap(8), style.Align(style.Center), style.NoShrink(true)).Children(func() {
			if active {
				pct := 0.0
				if total > 0 {
					pct = float64(done) / float64(total)
				}
				ui.ProgressBar(pct).Style(style.Width(110))
				ui.Textf("%.0f%%", pct*100).Style(style.FontSize(11), style.TextColor(style.Palette.TextMuted), style.Width(32))
			} else if installed {
				open := func() {
					if entry.Kind == "reading-passage" || entry.Kind == "reading-only" {
						a.OpenTest(entry.ID, "reading", "single")
					} else {
						a.OpenTest(entry.ID, "listening", "full")
					}
				}
				if item.Change != pack.Unchanged {
					ui.Button("Open").Key("open-" + entry.ID).OnClick(open)
					ui.PrimaryButton("Update").Key("update-" + entry.ID).Disabled(a.updateBatch > 0).OnClick(func() { a.StartDownload(entry) })
				} else {
					ui.PrimaryButton("Open").Key("open-" + entry.ID).OnClick(open)
				}
			} else {
				ui.Button("Download").Key("dl-" + entry.ID).OnClick(func() {
					a.StartDownload(entry)
				})
			}
		})
	})
}
