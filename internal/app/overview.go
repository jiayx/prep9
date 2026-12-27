package app

import (
	"fmt"
	"math"
	"slices"
	"sort"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/jiayx/prep9/internal/state"
)

func questionTypeDisplayName(qt string) string {
	switch qt {
	case "mcq":
		return "Multiple Choice"
	case "multi":
		return "Multi-Select"
	case "tfng":
		return "True / False / NG"
	case "ynng":
		return "Yes / No / NG"
	case "fill":
		return "Fill / Completion"
	case "match":
		return "Matching / Headings"
	default:
		return "Other"
	}
}

func (a *App) viewOverview() {
	wp := workspacePalette()
	hist := a.State.History

	// Compute aggregate stats (split Listening vs Reading accuracy)
	totalSessions := len(hist)
	totalQ, totalSec := 0, 0
	listenCorrect, listenTotal := 0, 0
	readCorrect, readTotal := 0, 0
	dayCounts := map[string]int{}
	allByType := map[string]state.TypeStat{}
	listenByType := map[string]state.TypeStat{}
	readByType := map[string]state.TypeStat{}

	for _, rec := range hist {
		totalQ += rec.Total
		totalSec += rec.DurationSec
		switch rec.Section {
		case "listening":
			listenCorrect += rec.RawScore
			listenTotal += rec.Total
		case "reading":
			readCorrect += rec.RawScore
			readTotal += rec.Total
		}
		dayKey := rec.CompletedAt.Local().Format("2006-01-02")
		dayCounts[dayKey]++
		for qt, st := range rec.ByType {
			cur := allByType[qt]
			cur.Correct += st.Correct
			cur.Total += st.Total
			allByType[qt] = cur

			if rec.Section == "listening" {
				lc := listenByType[qt]
				lc.Correct += st.Correct
				lc.Total += st.Total
				listenByType[qt] = lc
			} else if rec.Section == "reading" {
				rc := readByType[qt]
				rc.Correct += st.Correct
				rc.Total += st.Total
				readByType[qt] = rc
			}
		}
	}

	// Compute current streak (days)
	streak := 0
	day := time.Now()
	if dayCounts[day.Format("2006-01-02")] == 0 {
		day = day.AddDate(0, 0, -1)
	}
	for dayCounts[day.Format("2006-01-02")] > 0 {
		streak++
		day = day.AddDate(0, 0, -1)
	}

	// Unified Home Page Shell
	a.viewHomePage("Learning Overview", nil, func() {
		ui.Text("Practice statistics, weak question-type radar & history").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	}, func() {
		ui.ScrollView().Key("ov-scroll").TrackScroll(a.OverviewScroll).Style(s.Width(s.Fill), s.Grow(1)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(16), s.Padding(18, 24, 28, 24)).Children(func() {
				// 1. 4 Stat Cards (Listening & Reading accuracy split)
				purpleFg := s.Hex("#7c3aed")
				if wp.IsDark {
					purpleFg = s.Hex("#c084fc")
				}
				listenAccStr := "—"
				if listenTotal > 0 {
					listenAccStr = fmt.Sprintf("%d%%", int(math.Round(float64(listenCorrect)*100/float64(listenTotal))))
				}
				readAccStr := "—"
				if readTotal > 0 {
					readAccStr = fmt.Sprintf("%d%%", int(math.Round(float64(readCorrect)*100/float64(readTotal))))
				}
				studyMin := totalSec / 60
				studyLbl := fmt.Sprintf("%d min", studyMin)
				if studyMin >= 60 {
					studyLbl = fmt.Sprintf("%.1f hr", float64(studyMin)/60.0)
				}

				ui.Row().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
					viewStatCard("Listening Accuracy", listenAccStr, fmt.Sprintf("%d / %d correct", listenCorrect, listenTotal), wp.BlueFg)
					viewStatCard("Reading Accuracy", readAccStr, fmt.Sprintf("%d / %d correct", readCorrect, readTotal), wp.GreenFg)
					viewStatCard("Sessions", fmt.Sprintf("%d", totalSessions), fmt.Sprintf("%d d streak · %d Qs", streak, totalQ), wp.AmberFg)
					viewStatCard("Study Time", studyLbl, fmt.Sprintf("%d vocab saved", len(a.State.Vocab)), purpleFg)
				})

				// 2. Heatmap + Weak Question-Type Breakdown side-by-side
				ui.Row().Style(s.Width(s.Fill), s.Gap(14), s.Align(s.Stretch)).Children(func() {
					// 22-week Heatmap
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Padding(16, 18), s.Radius(12), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Gap(10)).Children(func() {
						const heatmapWeeks = 22
						ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center)).Children(func() {
							ui.Text("Practice Activity (Last 22 Weeks)").Style(s.FontSize(14), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text))
							ui.Textf("%d active days", len(dayCounts)).Style(s.FontSize(11.5), s.TextColor(s.Palette.TextMuted))
						})
						now := time.Now()
						today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
						todayDow := (int(today.Weekday()) + 6) % 7 // Mon=0..Sun=6
						start := today.AddDate(0, 0, -(heatmapWeeks-1)*7-todayDow)

						heatmapColor := func(cnt int) s.Color {
							if wp.IsDark {
								if cnt >= 3 {
									return s.Hex("#4ade80")
								} else if cnt == 2 {
									return s.Hex("#16a34a")
								} else if cnt == 1 {
									return s.Hex("#14532d")
								}
								return s.Palette.SurfaceHover
							}
							if cnt >= 3 {
								return s.Hex("#15803d")
							} else if cnt == 2 {
								return s.Hex("#22c55e")
							} else if cnt == 1 {
								return s.Hex("#86efac")
							}
							return s.Palette.SurfaceHover
						}

						ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Align(s.Start)).Children(func() {
							// Weekday row labels (Mon / Wed / Fri)
							ui.Column().Style(s.Width(26), s.NoShrink(true), s.Gap(3)).Children(func() {
								labels := [7]string{"Mon", "", "Wed", "", "Fri", "", ""}
								for _, lbl := range labels {
									ui.Row().Style(s.Height(13), s.Align(s.Center)).Children(func() {
										if lbl != "" {
											ui.Text(lbl).Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted))
										}
									})
								}
							})

							ui.Row().Style(s.Gap(3)).Children(func() {
								for w := 0; w < heatmapWeeks; w++ {
									ui.Column().Style(s.Gap(3)).Children(func() {
										for d := 0; d < 7; d++ {
											dt := start.AddDate(0, 0, w*7+d)
											if dt.After(today) {
												ui.Box().Style(s.Width(13), s.Height(13))
												continue
											}
											cnt := dayCounts[dt.Format("2006-01-02")]
											cellBg := heatmapColor(cnt)
											dateStr := dt.Format("Mon, Jan 2, 2006")
											tip := fmt.Sprintf("%s · No sessions", dateStr)
											if cnt == 1 {
												tip = fmt.Sprintf("%s · 1 session", dateStr)
											} else if cnt > 1 {
												tip = fmt.Sprintf("%s · %d sessions", dateStr, cnt)
											}
											ui.Box().Key(fmt.Sprintf("hm-%d-%d", w, d)).Style(s.Width(13), s.Height(13), s.Radius(3), s.Background(cellBg)).Tooltip(tip)
										}
									})
								}
							})
						})

						// Date range & Less -> More legend
						ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center), s.Padding(2, 0, 0, 0)).Children(func() {
							ui.Textf("%s – Today", start.Format("Jan 2")).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
							ui.Row().Style(s.Align(s.Center), s.Gap(4)).Children(func() {
								ui.Text("Less").Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted), s.Padding(0, 2, 0, 0))
								for _, lvl := range []int{0, 1, 2, 3} {
									ui.Box().Style(s.Width(10), s.Height(10), s.Radius(2), s.Background(heatmapColor(lvl)))
								}
								ui.Text("More").Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted), s.Padding(0, 0, 0, 2))
							})
						})
					})

					// Weak Question-Type Accuracy Bars (split by All / Listening / Reading)
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Padding(16, 18), s.Radius(12), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Gap(10)).Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center), s.Gap(8)).Children(func() {
							ui.Text("Accuracy by Question Type").Style(s.FontSize(14), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text))
							if a.OverviewTypeFilter == "" {
								a.OverviewTypeFilter = "all"
							}
							viewSegmentedTabs("ov-tflt", a.OverviewTypeFilter, []segmentedTab{
								{ID: "all", Label: "All"},
								{ID: "listening", Label: "Listening"},
								{ID: "reading", Label: "Reading"},
							}, 11, func(picked string) {
								a.OverviewTypeFilter = picked
								a.page.Notify()
							})
						})
						typeTotals := allByType
						if a.OverviewTypeFilter == "listening" {
							typeTotals = listenByType
						} else if a.OverviewTypeFilter == "reading" {
							typeTotals = readByType
						}
						if len(typeTotals) == 0 {
							ui.Text("No graded questions for this section yet.").Style(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted), s.Width(s.Fill))
						} else {
							type rowStat struct {
								qt   string
								stat state.TypeStat
								pct  float64
							}
							rows := make([]rowStat, 0, len(typeTotals))
							for qt, st := range typeTotals {
								p := 0.0
								if st.Total > 0 {
									p = float64(st.Correct) / float64(st.Total)
								}
								rows = append(rows, rowStat{qt: qt, stat: st, pct: p})
							}
							// Weakest first so you immediately spot what to drill
							sort.Slice(rows, func(i, j int) bool {
								if rows[i].pct != rows[j].pct {
									return rows[i].pct < rows[j].pct
								}
								return rows[i].stat.Total > rows[j].stat.Total
							})
							for _, r := range rows {
								pctInt := int(math.Round(r.pct * 100))
								ui.Column().Style(s.Width(s.Fill), s.Gap(3)).Children(func() {
									ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center)).Children(func() {
										ui.Text(questionTypeDisplayName(r.qt)).Style(s.FontSize(12), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text))
										ui.Textf("%d%%  (%d/%d)", pctInt, r.stat.Correct, r.stat.Total).Style(s.FontSize(11.5), s.TextColor(s.Palette.TextMuted))
									})
									ui.ProgressBar(r.pct).Style(s.Width(s.Fill))
								})
							}
						}
					})
				})

				// 3. Recent Practice History (flat rows inside a single card container)
				ui.Column().Style(s.Width(s.Fill), s.Radius(12), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Overflow(s.Clip)).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Padding(14, 18), s.BorderColor(wp.Divider), s.Justify(s.SpaceBetween), s.Align(s.Center), s.Gap(10), s.BorderWidth(0, 0, 1, 0)).Children(func() {
						ui.Text("Practice History").Style(s.FontSize(15), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text))
						viewSegmentedTabs("ov-flt", a.OverviewFilter, []segmentedTab{
							{ID: "all", Label: "All"},
							{ID: "reading", Label: "Reading"},
							{ID: "listening", Label: "Listening"},
						}, 12, func(picked string) {
							a.OverviewFilter = picked
							a.page.Notify()
						})
					})

					var filteredHist []state.PracticeRecord
					for _, rec := range hist {
						if a.OverviewFilter != "all" && rec.Section != a.OverviewFilter {
							continue
						}
						filteredHist = append(filteredHist, rec)
					}

					for i, r := range filteredHist {
						pct := 0
						if r.Total > 0 {
							pct = int(math.Round(float64(r.RawScore) * 100 / float64(r.Total)))
						}
						installed := a.IsInstalled(r.TestID)
						row := ui.Row().Key("hrec-"+r.ID).Style(s.Width(s.Fill), s.Padding(11, 18), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(12))
						if i < len(filteredHist)-1 {
							row.Style(s.BorderWidth(0, 0, 1, 0), s.BorderColor(wp.Divider))
						}
						if installed {
							row.Style(s.Cursor(s.CursorPointer))
						}
						row.Style(s.Hover(s.Background(wp.RowHover)))

						row.Children(func() {
							ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
								ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
									ui.Text(r.Title).Style(s.FontSize(13.5), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text))
									ui.Box().Style(s.Padding(1, 7), s.Radius(999), s.Background(wp.BlueBg), s.NoShrink(true)).Children(func() {
										ui.Text(r.Section).Style(s.FontSize(10.5), s.FontWeight(s.Bold), s.TextColor(wp.BlueFg))
									})
								})
								ui.Textf("%s  ·  Duration %dm %02ds", r.CompletedAt.Local().Format("2006-01-02 15:04"), r.DurationSec/60, r.DurationSec%60).
									Style(s.FontSize(11.5), s.TextColor(s.Palette.TextMuted))
							})

							ui.Row().Style(s.Align(s.Center), s.Gap(10), s.NoShrink(true)).Children(func() {
								if r.Total > 0 {
									scoreBg := wp.GreenBg
									scoreFg := wp.GreenFg
									if pct < 60 {
										scoreBg = wp.RedBg
										scoreFg = wp.RedFg
									} else if pct < 80 {
										scoreBg = wp.AmberBg
										scoreFg = wp.AmberFg
									}
									ui.Box().Style(s.Padding(3, 9), s.Radius(999), s.Background(scoreBg)).Children(func() {
										ui.Textf("%d/%d · %d%%", r.RawScore, r.Total, pct).Style(s.FontSize(11.5), s.FontWeight(s.Bold), s.TextColor(scoreFg))
									})
								}
								if installed {
									ui.Text("Review ›").Style(s.FontSize(12.5), s.FontWeight(500), s.TextColor(wp.BlueFg))
								}
								ui.Button("×").Key("hdel-" + r.ID).Tooltip("Delete record").OnClick(func() {
									a.State.History = slices.DeleteFunc(a.State.History, func(rec state.PracticeRecord) bool { return rec.ID == r.ID })
									_ = a.State.Save()
									a.page.Notify()
								})
							})
						})
						if installed {
							row.OnClick(func() { a.OpenResults(r.TestID, r.Section) })
						}
					}
					if len(filteredHist) == 0 {
						ui.Text("No practice records yet. Complete and submit any test to track your progress here.").
							Style(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted), s.Padding(16, 18))
					}
				})
			})
		})
	})
}

func viewStatCard(title, value, sub string, accent s.Color) {
	ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Padding(14, 16), s.Radius(12), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Gap(4)).Children(func() {
		ui.Text(title).Style(s.FontSize(12), s.FontWeight(s.Bold), s.TextColor(s.Palette.TextMuted))
		ui.Text(value).Style(s.FontSize(24), s.FontWeight(s.Bold), s.TextColor(accent))
		ui.Text(sub).Style(s.FontSize(11.5), s.TextColor(s.Palette.TextMuted))
	})
}
