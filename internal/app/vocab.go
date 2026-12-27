package app

import (
	"fmt"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/jiayx/prep9/internal/state"
)

// buildVocabContextSpans highlights all case-insensitive occurrences of word inside ctx.
func buildVocabContextSpans(ctx, word string, fs float32, fg, hlBg, hlFg s.Color) []ui.Span {
	w := strings.TrimSpace(word)
	if w == "" || ctx == "" {
		return []ui.Span{{Text: ctx, Style: s.Of(s.FontSize(fs), s.TextColor(fg))}}
	}
	lowerCtx := strings.ToLower(ctx)
	lowerW := strings.ToLower(w)
	var spans []ui.Span
	pos := 0
	for {
		idx := strings.Index(lowerCtx[pos:], lowerW)
		if idx < 0 {
			if pos < len(ctx) {
				spans = append(spans, ui.Span{Text: ctx[pos:], Style: s.Of(s.FontSize(fs), s.TextColor(fg))})
			}
			break
		}
		matchStart := pos + idx
		matchEnd := matchStart + len(w)
		if matchStart > pos {
			spans = append(spans, ui.Span{Text: ctx[pos:matchStart], Style: s.Of(s.FontSize(fs), s.TextColor(fg))})
		}
		if matchEnd <= len(ctx) {
			spans = append(spans, ui.Span{
				Text:  ctx[matchStart:matchEnd],
				Style: s.Of(s.FontSize(fs), s.FontWeight(700), s.Background(hlBg), s.TextColor(hlFg), s.Radius(3), s.Padding(0.5, 0)),
			})
		}
		pos = matchEnd
	}
	if len(spans) == 0 {
		return []ui.Span{{Text: ctx, Style: s.Of(s.FontSize(fs), s.TextColor(fg))}}
	}
	return spans
}

func (a *App) viewVocab() {
	wp := workspacePalette()

	totalCount := len(a.State.Vocab)
	masteredCount := 0
	for _, v := range a.State.Vocab {
		if v.Mastered {
			masteredCount++
		}
	}
	learningCount := totalCount - masteredCount

	// Unified Home Page Shell
	a.viewHomePage("Vocabulary", func() {
		if totalCount > 0 {
			ui.Box().Style(s.Padding(2, 9), s.Radius(999), s.Background(wp.BlueBg), s.BorderWidth(1), s.BorderColor(wp.BlueBdr)).Children(func() {
				ui.Textf("%d words", totalCount).Style(s.FontSize(11.5), s.FontWeight(s.Bold), s.TextColor(wp.BlueFg))
			})
		}
	}, func() {
		ui.TextInput(&a.VocabSearch).Placeholder("Search words, notes...").Key("voc-search").Style(s.Width(200))
		viewSegmentedTabs("voc-flt", a.VocabFilter, []segmentedTab{
			{ID: "all", Label: fmt.Sprintf("All (%d)", totalCount)},
			{ID: "learning", Label: fmt.Sprintf("Learning (%d)", learningCount)},
			{ID: "mastered", Label: fmt.Sprintf("Mastered (%d)", masteredCount)},
		}, 12, func(picked string) {
			a.VocabFilter = picked
			a.page.Notify()
		})
	}, func() {
		ui.Dynamic(func() { a.viewVocabBody(totalCount, learningCount, masteredCount) })
	})
}

func (a *App) viewVocabBody(totalCount, learningCount, masteredCount int) {
	wp := workspacePalette()

	if totalCount == 0 {
		ui.Box().Style(s.Width(s.Fill), s.Grow(1), s.Padding(18, 24, 24, 24)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(10), s.Background(s.Palette.Surface), s.Radius(12), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Padding(48)).Children(func() {
				ui.Box().Style(s.Padding(6, 14), s.Radius(999), s.Background(wp.BlueBg), s.BorderWidth(1), s.BorderColor(wp.BlueBdr)).Children(func() {
					ui.Text("+ Vocab").Style(s.FontSize(13), s.FontWeight(s.Bold), s.TextColor(wp.BlueFg))
				})
				ui.Text("Your Vocabulary Notebook is Empty").Style(s.FontSize(18), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text))
				ui.Text("Highlight any unfamiliar word or phrase during a Reading test and click “+ Vocab” to save it with its original sentence.").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
			})
		})
		return
	}

	// Mastery Progress Banner
	masteryPct := float64(masteredCount) / float64(totalCount)
	ui.Box().Style(s.Width(s.Fill), s.Padding(16, 24, 12, 24)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Padding(10, 16), s.Radius(10), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(16)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(8), s.NoShrink(true)).Children(func() {
				ui.Box().Style(s.Padding(3, 10), s.Radius(999), s.Background(wp.AmberBg), s.BorderWidth(1), s.BorderColor(wp.AmberBdr)).Children(func() {
					ui.Textf("Learning · %d", learningCount).Style(s.FontSize(11.5), s.FontWeight(s.Bold), s.TextColor(wp.AmberFg))
				})
				ui.Box().Style(s.Padding(3, 10), s.Radius(999), s.Background(wp.GreenBg), s.BorderWidth(1), s.BorderColor(wp.GreenBdr)).Children(func() {
					ui.Textf("Mastered · %d", masteredCount).Style(s.FontSize(11.5), s.FontWeight(s.Bold), s.TextColor(wp.GreenFg))
				})
			})
			ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Gap(10)).Children(func() {
				ui.ProgressBar(masteryPct).Style(s.Grow(1))
				ui.Textf("%.0f%% mastered", masteryPct*100).Style(s.FontSize(12), s.FontWeight(s.Bold), s.TextColor(wp.GreenFg), s.NoShrink(true))
			})
		})
	})

	q := strings.ToLower(strings.TrimSpace(a.VocabSearch.Get()))
	var matched []*state.VocabItem
	for i := range a.State.Vocab {
		item := &a.State.Vocab[i]
		if a.VocabFilter == "learning" && item.Mastered {
			continue
		}
		if a.VocabFilter == "mastered" && !item.Mastered {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(item.Word+" "+item.Context+" "+item.Note+" "+item.TestTitle), q) {
			continue
		}
		matched = append(matched, item)
	}

	if len(matched) == 0 {
		ui.Box().Style(s.Width(s.Fill), s.Grow(1), s.Padding(2, 24, 24, 24)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(36), s.Radius(12), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Gap(8)).Children(func() {
				ui.Text("No Matching Words").Style(s.FontSize(15), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text))
				ui.Text("Try clearing your search or switching the filter tab.").Style(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted))
				ui.Button("Show All Words").Key("voc-clr-flt").OnClick(func() {
					a.VocabSearch.Set("")
					a.page.Notify()
					a.VocabFilter = "all"
				})
			})
		})
		return
	}

	ui.ScrollView().Key("voc-scroll").TrackScroll(a.VocabScroll).Style(s.Width(s.Fill), s.Grow(1)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(10), s.Padding(2, 24, 28, 24)).Children(func() {
			for _, item := range matched {
				wordColor := wp.BlueFg
				statusBg, statusFg, statusBdr, statusLbl := wp.AmberBg, wp.AmberFg, wp.AmberBdr, "Learning"
				if item.Mastered {
					wordColor = wp.GreenFg
					statusBg, statusFg, statusBdr, statusLbl = wp.GreenBg, wp.GreenFg, wp.GreenBdr, "✓ Mastered"
				}

				ui.Column().Key("voc-"+item.ID).Style(s.Width(s.Fill), s.Padding(14, 18), s.Radius(12), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Gap(10)).Children(func() {
					// Top row: Prominent Headword + Status Pill + Actions
					ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center), s.Gap(10)).Children(func() {
						ui.Row().Style(s.Align(s.Center), s.Gap(9), s.Grow(1), s.MinWidth(0), s.Wrap(true)).Children(func() {
							ui.Text(item.Word).Style(s.FontSize(17), s.FontWeight(s.Bold), s.TextColor(wordColor))
							ui.Box().Style(s.Padding(2, 8), s.Radius(999), s.Background(statusBg), s.BorderWidth(1), s.BorderColor(statusBdr), s.NoShrink(true)).Children(func() {
								ui.Text(statusLbl).Style(s.FontSize(10.5), s.FontWeight(s.Bold), s.TextColor(statusFg))
							})
							if item.TestTitle != "" {
								ui.Box().Style(s.Padding(2, 8), s.Radius(6), s.Background(wp.ChipBg), s.NoShrink(true)).Children(func() {
									ui.Text(item.TestTitle).Style(s.FontSize(11), s.TextColor(wp.ChipFg))
								})
							}
						})

						ui.Row().Style(s.Align(s.Center), s.Gap(6), s.NoShrink(true)).Children(func() {
							mBg, mFg, mBdr, mLbl := wp.GreenBg, wp.GreenFg, wp.GreenBdr, "✓ Mastered"
							if item.Mastered {
								mBg, mFg, mBdr, mLbl = wp.ChipBg, wp.ChipFg, wp.SubtleBdr, "To Learning"
							}
							mBtn := ui.ButtonBase().Key("voc-m-"+item.ID).Style(s.Padding(5, 10), s.Radius(6), s.Background(mBg), s.BorderWidth(1), s.BorderColor(mBdr), s.Cursor(s.CursorPointer))
							mBtn.Style(s.Hover(s.Background(wp.RowHover)))
							mBtn.Children(func() {
								ui.Text(mLbl).Style(s.FontSize(11.5), s.FontWeight(s.Bold), s.TextColor(mFg))
							})
							mBtn.OnClick(func() {
								item.Mastered = !item.Mastered
								a.page.Notify()
								_ = a.State.Save()
							})

							delBtn := ui.ButtonBase().Key("voc-del-"+item.ID).Style(s.Padding(5, 8), s.Radius(6), s.Cursor(s.CursorPointer))
							delBtn.Style(s.TextColor(s.Palette.TextMuted), s.Hover(s.Background(wp.RedBg), s.TextColor(wp.RedFg)))
							delBtn.Children(func() {
								ui.Text("×").Style(s.FontSize(14), s.FontWeight(s.Bold))
							})
							delBtn.OnClick(func() {
								a.State.Vocab = slices.DeleteFunc(a.State.Vocab, func(v state.VocabItem) bool { return v.ID == item.ID })
								_ = a.State.Save()
								a.page.Notify()
							})
						})
					})

					// Original sentence context with target word highlighted inline
					if item.Context != "" {
						ui.Column().Style(s.Width(s.Fill), s.Padding(8, 12), s.Radius(8), s.Background(wp.SubtleBg), s.BorderWidth(1), s.BorderColor(wp.SubtleBdr), s.Gap(3)).Children(func() {
							ui.Text("CONTEXT").Style(s.FontSize(10), s.FontWeight(s.Bold), s.TextColor(s.Palette.TextMuted))
							spans := buildVocabContextSpans(item.Context, item.Word, 13, wp.BodyText, wp.EvBg, wp.EvFg)
							ui.Spans(spans).Key("voc-ctx-"+item.ID).Style(s.FontSize(13), s.LineHeight(1.55), s.Width(s.Fill))
						})
					}

					// Editable study note + saved timestamp
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(12)).Children(func() {
						noteVal := ui.NewSignal(item.Note)
						ui.TextInput(noteVal).Placeholder("Add meaning, synonyms, or memory tip...").Key("voc-note-"+item.ID).Style(s.Grow(1), s.MinWidth(0)).OnChange(func() {
							item.Note = noteVal.Peek()
							_ = a.State.Save()
						})
						ui.Text(item.CreatedAt.Local().Format("2006-01-02 15:04")).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
					})
				})
			}
		})
	})

}
