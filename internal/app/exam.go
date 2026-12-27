package app

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/jiayx/prep9/internal/pack"
	"github.com/jiayx/prep9/internal/scoring"
	"github.com/jiayx/prep9/internal/state"
)

var (
	optPrefixRe        = regexp.MustCompile(`^[A-Za-z0-9]+\s*[.):-]\s+`)
	blankPlaceholderRe = regexp.MustCompile(`_{3,}`)
)

// stripOptionPrefix removes leading option keys such as "A. ", "A) ", or "A " when value == "A".
func stripOptionPrefix(value, label string) string {
	s := strings.TrimSpace(optPrefixRe.ReplaceAllString(strings.TrimSpace(label), ""))
	val := strings.TrimSpace(value)
	if val != "" && len(s) > len(val) && strings.EqualFold(s[:len(val)], val) {
		rest := s[len(val):]
		if len(rest) > 0 && (rest[0] == ' ' || rest[0] == '\t') {
			return strings.TrimSpace(rest)
		}
	}
	return s
}

var blankTokenRe = regexp.MustCompile(`(\{\{\d+\}\})`)

func (a *App) viewExam() {
	if a.ActiveTest == nil {
		a.Screen = ScreenHome
		return
	}

	// Official Inspera: block Cmd+F / Ctrl+F in-page find during active exam
	ui.Shortcut(ui.Cmd, ui.KeyF, func() {})
	ui.Shortcut(ui.Ctrl, ui.KeyF, func() {})

	pal := paletteFor(a.State.Settings.Contrast)
	fs := baseFontSize(a.State.Settings.TextSize)
	att := a.activeAttempt()

	if a.HideScreen {
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Center), style.Justify(style.Center), style.Gap(16), style.Background(style.Hex("#0f172a"))).Children(func() {
			ui.Text("IELTS").Style(style.FontSize(36), style.FontWeight(style.Bold), style.TextColor(style.Hex("#e31837")))
			ui.Text("Screen Hidden").Style(style.FontSize(22), style.FontWeight(style.Bold), style.TextColor(style.Hex("#ffffff")))
			ui.Text("Your test screen is hidden for privacy. The timer continues running.").Style(style.FontSize(14), style.TextColor(style.Hex("#cbd5e1")))
			ui.PrimaryButton("Resume Test").Key("resume-hide").OnClick(func() {
				a.HideScreen = false
				a.page.Notify()
			})
		})
		return
	}

	if a.OptionsOpen {
		a.viewOptionsOverlay(pal)
		return
	}

	if a.ConfirmSubmit {
		a.viewConfirmSubmit(pal, att)
		return
	}

	// Outer Inspera frame: shifts exam shell leftwards when 300px right-side Notes drawer opens
	examRoot := ui.Row().Key("exam-root").Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Stretch), style.Background(pal.Surface))
	examRoot.Children(func() {
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Height(style.Fill), style.Background(pal.Surface)).Children(func() {
			a.viewExamHeader(pal, att)

			// Main Section Body
			ui.Column().Style(style.Grow(1), style.MinHeight(0), style.Width(style.Fill)).Children(func() {
				switch a.ActiveSection {
				case "listening":
					a.viewListeningBody(pal, fs, att)
				case "reading":
					a.viewReadingBody(pal, fs, att)
				case "writing":
					a.viewWritingBody(pal, fs, att)
				}
			})

			ui.Dynamic(func() { a.answers.Get(); a.viewExamFooter(pal, att) })
		})

		// Right-side 300px docked Notes drawer (Reading & Listening only; hidden in Writing)
		if a.NotesOpen && a.ActiveSection != "writing" {
			a.viewNotesDrawer(pal, att)
		}
	})
	ui.Dynamic(func() { a.menus.Get(); a.viewAnnotationPopovers(pal, att) })
	if a.LightboxImageURL != "" {
		a.viewImageLightbox()
	}
}

func (a *App) viewExamHeader(pal ExamPalette, att *state.Attempt) {
	notesCount := 0
	if att != nil {
		for _, ann := range att.Annotations {
			if ann.Note != nil {
				notesCount++
			}
		}
	}

	bar := ui.Current().TitleBar()

	ui.Row().Style(style.Width(style.Fill), style.Dynamic(func() style.Attr {
		b := bar.Get()
		return style.Of(style.Height(max(b.Height+12, 56)), style.Padding(0, max(b.Right+12, 20), 0, max(b.Left+12, 20)))
	}), style.NoShrink(true), style.Background(pal.Surface), style.BorderColor(pal.Border), style.Align(style.Center), style.Justify(style.SpaceBetween), style.BorderWidth(0, 0, 1, 0)).DragWindow().Children(func() {
		// Left: Back button + Red IELTS mark + 2-line Candidate ID & Timer
		ui.Row().Style(style.Align(style.Center), style.Gap(14)).Children(func() {
			viewBackIconButton("exam-back-btn", pal.Surface, pal.SurfaceAlt, pal.Border, pal.TextSecondary).OnClick(func() {
				a.Audio.Close()
				a.syncPlayback()
				a.Screen = ScreenHome
				a.page.Notify()
			})
			ui.Text("IELTS").Key("brand-back").Style(style.FontSize(24), style.FontWeight(style.Bold), style.TextColor(pal.BrandRed), style.Cursor(style.CursorPointer)).OnClick(func() {
				a.Audio.Close()
				a.syncPlayback()
				a.Screen = ScreenHome
				a.page.Notify()
			})
			ui.Column().Style(style.Gap(1)).Children(func() {
				ui.Text(a.State.CandidateID).Style(style.FontSize(13), style.FontWeight(style.Bold), style.TextColor(pal.Text))
				ui.Dynamic(func() {
					a.examTime.Get()
					rem := 0
					if att != nil {
						rem = att.RemainingSec[a.ActiveSection]
					}
					isCritical := (a.ActiveSection == "listening" && rem <= 60) || (a.ActiveSection != "listening" && rem <= 300)
					isAlert := (a.ActiveSection == "listening" && rem <= 120) || (a.ActiveSection != "listening" && rem <= 600)

					var timerLabel string
					if isCritical || a.ShowExactSec {
						timerLabel = fmt.Sprintf("%02d:%02d remaining", rem/60, rem%60)
					} else {
						timerLabel = fmt.Sprintf("%d minutes left", (rem+59)/60)
					}
					timerColor := pal.TextSecondary
					if isAlert || isCritical {
						timerColor = pal.AlertRed
					}

					ui.Row().Style(style.Align(style.Center), style.Gap(8)).Children(func() {
						lbl := timerLabel
						if a.ExamMode == "single" && a.ExamPaused {
							lbl += " (Paused)"
						}
						ui.Text(lbl).Key("timer-toggle").Style(style.FontSize(12), style.TextColor(timerColor), style.Cursor(style.CursorPointer)).OnClick(func() {
							a.ShowExactSec = !a.ShowExactSec
							a.examTime.Notify()
						})
						if a.ExamMode == "single" {
							pLbl := "Pause"
							if a.ExamPaused {
								pLbl = "Resume"
							}
							pb := ui.ButtonBase().Key("timer-pause").Style(style.Padding(1, 7), style.Radius(4), style.Background(pal.SurfaceAlt), style.BorderWidth(1), style.BorderColor(pal.Border), style.Cursor(style.CursorPointer))
							pb.Children(func() {
								ui.Text(pLbl).Style(style.FontSize(10.5), style.FontWeight(style.Bold), style.TextColor(pal.TextSecondary))
							})
							pb.OnClick(func() {
								a.ExamPaused = !a.ExamPaused
								a.examTime.Notify()
							})
						}
					})
				})
			})
		})

		// Right: Official Inspera clean icon/action cluster
		ui.Row().Style(style.Align(style.Center), style.Gap(8)).Children(func() {
			if a.ActiveSection == "listening" {
				vol := ui.NewSignal(a.Audio.Volume())
				ui.Text("Vol").Style(style.FontSize(11), style.TextColor(pal.TextMuted))
				ui.Slider(vol, 0, 1).Key("hdr-vol").Style(style.Width(72)).OnChange(func() { a.Audio.SetVolume(vol.Peek()) })
			}
			if a.Window != nil {
				fsLabel := "Full"
				if a.Window.IsFullScreen() {
					fsLabel = "Exit"
				}
				ui.Button(fsLabel).Key("hdr-fs").OnClick(func() {
					a.Window.ToggleFullScreen()
				})
			}
			ui.Button("≡ Options").Key("hdr-opts").OnClick(func() {
				a.OptionsSub = "root"
				a.OptionsOpen = true
				a.page.Notify()
			})
			if a.ActiveSection != "writing" {
				nLabel := "Notes"
				if notesCount > 0 {
					nLabel = fmt.Sprintf("Notes (%d)", notesCount)
				}
				ui.Button(nLabel).Key("hdr-notes").OnClick(func() {
					a.NotesOpen = !a.NotesOpen
					a.page.Notify()
				})
			}
		})
	})
}

func (a *App) viewListeningBody(pal ExamPalette, fs float32, att *state.Attempt) {
	var part *pack.ListeningPart
	for i := range a.ActiveTest.Listening.Parts {
		if a.ActiveTest.Listening.Parts[i].PartNumber == a.ActivePart {
			part = &a.ActiveTest.Listening.Parts[i]
			break
		}
	}
	if part == nil && len(a.ActiveTest.Listening.Parts) > 0 {
		part = &a.ActiveTest.Listening.Parts[0]
	}
	if part == nil {
		return
	}

	if a.LightboxImageURL == "" {
		a.audioShortcuts()
	}

	// Merged Official Part Banner + Compact Inline Audio Player
	ui.Box().Style(style.Width(style.Fill), style.Padding(10, 16, 0, 16), style.NoShrink(true)).Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Padding(10, 16), style.Background(pal.PartBannerBg), style.BorderWidth(1), style.BorderColor(pal.PartBannerBdr), style.Radius(4), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(12)).Children(func() {
			ui.Column().Style(style.Gap(2)).Children(func() {
				ui.Textf("Part %d", part.PartNumber).Style(style.FontSize(14), style.FontWeight(style.Bold), style.TextColor(pal.Text))
				ui.Textf("Listen and answer questions %d–%d.", (part.PartNumber-1)*10+1, part.PartNumber*10).Style(style.FontSize(13), style.TextColor(pal.Text))
			})

			ui.Row().Style(style.Align(style.Center), style.Gap(8)).Children(func() {
				// Previewing questions in another part keeps the current recording playing.
				ui.Dynamic(func() {
					playingPart := a.playback.Get().part
					ui.Box().Style(style.Padding(2, 8), style.Radius(999), style.Background(pal.Surface), style.BorderWidth(1), style.BorderColor(pal.Border)).Children(func() {
						ui.Textf("Audio: Part %d", playingPart).Style(style.FontSize(11), style.FontWeight(style.Bold), style.TextColor(pal.TextSecondary))
					})
					if playingPart != part.PartNumber {
						ui.Button(fmt.Sprintf("Play Part %d", part.PartNumber)).Key("l-sync-audio").OnClick(func() {
							a.loadPartAudio(part.PartNumber)
							if a.PlayingPart == part.PartNumber {
								a.Audio.Play()
								a.syncPlayback()
							}
						})
					}

				})
				a.viewAudioScrubSlider("l-seek", 150, pal.TextSecondary, pal.TextSecondary, false)
				a.viewSpeedButton("l-spd")
				ui.Button("-5s").Key("l-back5").KeepFocus().Tooltip("Back 5s (←)").OnClick(func() {
					a.seekBy(-5 * time.Second)
				})
				a.viewPlayPauseButton("l-play", pal.ActiveBlue, style.Hex("#1d4ed8"))
				ui.Button("+5s").Key("l-fwd5").KeepFocus().Tooltip("Forward 5s (→)").OnClick(func() {
					a.seekBy(5 * time.Second)
				})
			})
		})
	})

	lScroll := ui.ScrollView().Key("l-scroll-"+strconv.Itoa(part.PartNumber)).
		TrackScroll(a.ListeningScroll).Style(style.Width(style.Fill), style.Grow(1), style.Padding(18, 28, 72, 28))
	lScroll.Children(func() {
		ui.Column().Style(style.Width(style.Fill), style.Align(style.Center)).Children(func() {
			ui.Column().Style(style.Width(style.Fill), style.MaxWidth(1160), style.Gap(18)).Children(func() {
				if part.Context != "" {
					ui.Box().Style(style.Width(style.Fill), style.Padding(10, 14), style.Background(pal.SurfaceAlt), style.BorderColor(pal.ActiveBlue), style.BorderWidth(0, 0, 0, 4)).Children(func() {
						a.viewAnnotatableBlock(pal, fs-1, pal.TextSecondary, false, fmt.Sprintf("listening-p%d-ctx", part.PartNumber), part.Context, att)
					})
				}
				for gi := range part.Groups {
					a.viewQuestionGroup(pal, fs, fmt.Sprintf("listening-p%d", part.PartNumber), &part.Groups[gi], att.ListeningAnswers, att)
				}
			})
		})
	})
}

func (a *App) viewReadingBody(pal ExamPalette, fs float32, att *state.Attempt) {
	var passage *pack.ReadingPassage
	for i := range a.ActiveTest.Reading.Passages {
		if a.ActiveTest.Reading.Passages[i].PartNumber == a.ActivePart {
			passage = &a.ActiveTest.Reading.Passages[i]
			break
		}
	}
	if passage == nil && len(a.ActiveTest.Reading.Passages) > 0 {
		passage = &a.ActiveTest.Reading.Passages[0]
	}
	if passage == nil {
		return
	}

	// Inset Official Inspera Part Banner
	ui.Box().Style(style.Width(style.Fill), style.Padding(10, 16, 0, 16), style.NoShrink(true)).Children(func() {
		ui.Column().Style(style.Width(style.Fill), style.Padding(10, 16), style.Background(pal.PartBannerBg), style.BorderWidth(1), style.BorderColor(pal.PartBannerBdr), style.Radius(4), style.Gap(2)).Children(func() {
			ui.Textf("Part %d", passage.PartNumber).Style(style.FontSize(14), style.FontWeight(style.Bold), style.TextColor(pal.Text), style.Width(style.Fill))
			ui.Text(passage.TimeAdvice).Style(style.FontSize(13), style.TextColor(pal.Text), style.Width(style.Fill))
		})
	})

	headingSlots := findHeadingDropSlots(passage)

	// Official 50/50 Resizable Split Pane
	ui.SplitPercent(a.SplitPct,
		func() {
			leftScroll := ui.ScrollView().Key("r-left-"+strconv.Itoa(passage.PartNumber)).
				TrackScroll(a.ReadingLeftScroll).Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(20, 24, 72, 24))
			leftScroll.Children(func() {
				ui.Column().Style(style.Width(style.Fill), style.Gap(18)).Children(func() {
					ui.Text(passage.Title).Style(style.FontSize(fs+5), style.FontWeight(style.Bold), style.LineHeight(1.35), style.TextColor(pal.Text), style.Width(style.Fill))
					if passage.Subtitle != "" {
						ui.Text(passage.Subtitle).Style(style.FontSize(fs), style.LineHeight(1.6), style.TextColor(pal.TextSecondary), style.Width(style.Fill))
					}
					for idx, para := range passage.Paragraphs {
						cid := fmt.Sprintf("reading-p%d-para-%d", passage.PartNumber, idx)
						ui.Column().Key(cid+"-wrap").Style(style.Width(style.Fill), style.Gap(8)).Children(func() {
							if slot, ok := headingSlots[strings.ToUpper(strings.TrimSpace(para.Label))]; ok {
								ui.Dynamic(func() { a.answers.Get(); a.viewParagraphHeadingDropzone(pal, fs, slot, att) })
							}
							ui.Row().Key(cid).Style(style.Width(style.Fill), style.Gap(12), style.Align(style.Start)).Children(func() {
								if para.Label != "" {
									ui.Text(para.Label).Style(style.FontSize(fs), style.FontWeight(style.Bold), style.LineHeight(1.8), style.TextColor(pal.Text), style.Width(22), style.NoShrink(true))
								}
								a.viewAnnotatableText(pal, fs, cid, para.Text, att)
							})
						})
					}
				})
			})
		},
		func() {
			rightScroll := ui.ScrollView().Key("r-right-"+strconv.Itoa(passage.PartNumber)).
				TrackScroll(a.ReadingRightScroll).Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(20, 24, 72, 24))
			rightScroll.Children(func() {
				ui.Column().Style(style.Width(style.Fill), style.Gap(18)).Children(func() {
					for gi := range passage.Groups {
						grp := &passage.Groups[gi]
						if isHeadingDragGroup(grp, passage) {
							ui.Column().Key("grp-"+grp.ID).Style(style.Width(style.Fill), style.Gap(10)).Children(func() {
								if grp.Title != "" {
									a.viewAnnotatableBlock(pal, fs+1, pal.Text, true, fmt.Sprintf("reading-p%d-gt-%s", passage.PartNumber, grp.ID), grp.Title, att)
								}
								if grp.Instruction != "" {
									a.viewAnnotatableBlock(pal, fs-0.5, pal.Text, false, fmt.Sprintf("reading-p%d-gi-%s", passage.PartNumber, grp.ID), grp.Instruction, att)
								}
								ui.Dynamic(func() { a.answers.Get(); a.viewHeadingDragPool(pal, fs, grp, att.ReadingAnswers, att) })
							})
						} else {
							a.viewQuestionGroup(pal, fs, fmt.Sprintf("reading-p%d", passage.PartNumber), grp, att.ReadingAnswers, att)
						}
					}
				})
			})
		},
	).Key("r-split").
		Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0))
}

func collectImageURLs(single string, multi []string) []string {
	var out []string
	seen := map[string]bool{}
	add := func(u string) {
		u = strings.TrimSpace(u)
		if u != "" && !seen[u] {
			seen[u] = true
			out = append(out, u)
		}
	}
	for _, u := range multi {
		add(u)
	}
	add(single)
	return out
}

// viewPackImage renders a pack diagram/chart/map at its natural aspect ratio across the
// target column width and opens a fullscreen zoom lightbox when clicked.
func (a *App) viewPackImage(pal ExamPalette, imgURL string) {
	img := a.loadPackImage(a.ActiveTest.ID, imgURL)
	box := ui.Column().Key("pimg-"+imgURL).Style(style.Width(style.Fill), style.Padding(8), style.Background(style.Hex("#ffffff")), style.BorderWidth(1), style.BorderColor(pal.Border), style.Radius(4), style.Gap(4))
	if img != nil {
		box.Style(style.Cursor(style.CursorPointer))
	}
	box.Children(func() {
		if img == nil {
			ui.Text("Diagram: "+imgURL).Style(style.FontSize(12), style.TextColor(pal.TextMuted))
			return
		}
		iw, ih := ui.ImageSize(img)
		size := box.Size()
		ui.Image(func() ui.ImageSource { return img }).Fit(ui.Contain).Style(style.Width(style.Fill), style.Height(func() float32 {
			if w := size.Get().Width - 18; w > 0 && iw > 0 && ih > 0 {
				return min(960, max(180, w*ih/iw))
			}
			return 420
		}))
		ui.Row().Style(style.Width(style.Fill), style.Justify(style.End)).Children(func() {
			ui.Text("Click to zoom ⤢").Style(style.FontSize(11), style.TextColor(style.Hex("#94a3b8")), style.Hover(style.TextColor(style.Hex("#2563eb"))))
		})
	})
	if img != nil {
		box.OnClick(func() { a.LightboxImageURL = imgURL; a.page.Notify() })
	}
}

func (a *App) viewImageLightbox() {
	if a.ActiveTest == nil || a.LightboxImageURL == "" {
		return
	}
	closeImage := func() { a.LightboxImageURL = ""; a.page.Notify() }
	ui.Shortcut(0, ui.KeyEscape, closeImage)
	img := a.loadPackImage(a.ActiveTest.ID, a.LightboxImageURL)
	if img == nil {
		a.LightboxImageURL = ""
		return
	}
	size := ui.Current().Size().Get()
	winW, winH := size.Width, size.Height
	if winW < 400 {
		winW = 1200
	}
	if winH < 300 {
		winH = 800
	}
	maxW := winW * 0.90
	maxH := winH * 0.86
	iw, ih := ui.ImageSize(img)
	dispW, dispH := maxW-32, maxH-64
	if iw > 0 && ih > 0 {
		scale := min((maxW-32)/iw, (maxH-64)/ih)
		if scale > 1.8 {
			scale = 1.8
		}
		dispW = iw * scale
		dispH = ih * scale
	}

	ui.Overlay(func() {
		backdrop := ui.Box().Key("img-lb-bg").Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(style.RGBA(15, 23, 42, 0.72)), style.Align(style.Center), style.Justify(style.Center))
		backdrop.Children(func() {
			sheet := ui.Column().Key("img-lb-sheet").
				Style(style.Padding(14, 16, 16, 16), style.Radius(12), style.Background(style.Hex("#ffffff")), style.Shadow(style.BoxShadow{X: 0, Y: 20, Blur: 48, Spread: 0, Color: style.RGBA(0, 0, 0, 0.35)}), style.Gap(10))
			sheet.Children(func() {
				ui.Row().Style(style.Width(dispW), style.Align(style.Center), style.Justify(style.SpaceBetween)).Children(func() {
					ui.Text("Diagram Zoom  ·  Press Esc or click outside to close").Style(style.FontSize(12), style.TextColor(style.Hex("#64748b")))
					ui.Button("Close ×").Key("img-lb-close").OnClick(closeImage)
				})
				ui.Image(func() ui.ImageSource { return img }).Fit(ui.Contain).Style(style.Width(dispW), style.Height(dispH))
			})
			sheet.OnPressOutside(closeImage)
		})
	})
}

func viewVisualTable(pal ExamPalette, fs float32, title string, headers []string, rows [][]string) {
	ui.Column().Style(style.Width(style.Fill), style.BorderWidth(1), style.BorderColor(pal.BorderStrong), style.Radius(4), style.Background(pal.Surface)).Children(func() {
		if title != "" {
			ui.Box().Style(style.Width(style.Fill), style.Padding(8, 12), style.Background(pal.PartBannerBg), style.BorderColor(pal.Border), style.BorderWidth(0, 0, 1, 0)).Children(func() {
				ui.Text(title).Style(style.FontSize(fs-0.5), style.FontWeight(style.Bold), style.TextColor(pal.Text), style.Width(style.Fill))
			})
		}
		if len(headers) > 0 {
			ui.Row().Style(style.Width(style.Fill), style.Background(pal.SurfaceAlt), style.BorderColor(pal.BorderStrong), style.Align(style.Stretch), style.BorderWidth(0, 0, 1, 0)).Children(func() {
				for hi, h := range headers {
					cell := ui.Box().Style(style.Grow(1), style.MinWidth(0), style.Padding(8, 10))
					if hi > 0 {
						cell.Style(style.BorderWidth(0, 0, 0, 1), style.BorderColor(pal.Border))
					}
					cell.Children(func() {
						ui.Text(h).Style(style.FontSize(fs-2), style.FontWeight(style.Bold), style.LineHeight(1.35), style.TextColor(pal.Text), style.Width(style.Fill))
					})
				}
			})
		}
		for ri, row := range rows {
			rowBg := pal.Surface
			if ri%2 == 1 {
				rowBg = pal.SurfaceAlt
			}
			ui.Row().Style(style.Width(style.Fill), style.Background(rowBg), style.BorderColor(pal.Border), style.Align(style.Stretch), style.BorderWidth(0, 0, 1, 0)).Children(func() {
				for ci, val := range row {
					cell := ui.Box().Style(style.Grow(1), style.MinWidth(0), style.Padding(7, 10))
					if ci > 0 {
						cell.Style(style.BorderWidth(0, 0, 0, 1), style.BorderColor(pal.Border))
					}
					cell.Children(func() {
						txt := ui.Text(val).Style(style.FontSize(fs-1.5), style.LineHeight(1.35), style.TextColor(pal.Text), style.Width(style.Fill))
						if ci == 0 {
							txt.Style(style.FontWeight(style.Bold))
						}
					})
				}
			})
		}
	})
}

func (a *App) viewWritingBody(pal ExamPalette, fs float32, att *state.Attempt) {
	isTask1 := a.ActivePart != 2
	minWords := a.ActiveTest.Writing.Task1.MinWords
	recMin := a.ActiveTest.Writing.Task1.RecommendedMinutes
	textPtr := &att.WritingTask1
	if !isTask1 {
		minWords = a.ActiveTest.Writing.Task2.MinWords
		recMin = a.ActiveTest.Writing.Task2.RecommendedMinutes
		textPtr = &att.WritingTask2
	}

	ui.Box().Style(style.Width(style.Fill), style.Padding(10, 16, 0, 16), style.NoShrink(true)).Children(func() {
		ui.Column().Style(style.Width(style.Fill), style.Padding(10, 16), style.Background(pal.PartBannerBg), style.BorderWidth(1), style.BorderColor(pal.PartBannerBdr), style.Radius(4), style.Gap(2)).Children(func() {
			ui.Textf("Part %d", a.ActivePart).Style(style.FontSize(14), style.FontWeight(style.Bold), style.TextColor(pal.Text), style.Width(style.Fill))
			ui.Textf("You should spend about %d minutes on this task. Write at least %d words.", recMin, minWords).Style(style.FontSize(13), style.TextColor(pal.Text), style.Width(style.Fill))
		})
	})

	ui.SplitPercent(a.SplitPct,
		func() {
			ui.ScrollView().Key("w-left-"+strconv.Itoa(a.ActivePart)).Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(20, 24, 72, 24)).Children(func() {
				ui.Column().Style(style.Width(style.Fill), style.Gap(12)).Children(func() {
					if isTask1 {
						t1 := a.ActiveTest.Writing.Task1
						ui.Text(t1.Title).Style(style.FontSize(fs+3), style.FontWeight(style.Bold), style.TextColor(pal.Text), style.Width(style.Fill))
						ui.Text(t1.Instruction).Style(style.FontSize(fs), style.LineHeight(1.55), style.TextColor(pal.Text), style.Width(style.Fill))
						w1Imgs := collectImageURLs(t1.Visual.ImageURL, t1.Visual.ImageURLs)
						for _, imgURL := range w1Imgs {
							a.viewPackImage(pal, imgURL)
						}
						if len(t1.Visual.Tables) > 0 {
							for _, tbl := range t1.Visual.Tables {
								viewVisualTable(pal, fs, tbl.Title, tbl.Headers, tbl.Rows)
							}
						} else if len(t1.Visual.Headers) > 0 || len(t1.Visual.Rows) > 0 {
							viewVisualTable(pal, fs, t1.Visual.Title, t1.Visual.Headers, t1.Visual.Rows)
						}
						if t1.Visual.Caption != "" {
							ui.Text(t1.Visual.Caption).Style(style.FontSize(fs-2), style.TextColor(pal.TextMuted), style.Width(style.Fill))
						}
					} else {
						t2 := a.ActiveTest.Writing.Task2
						ui.Text(t2.Title).Style(style.FontSize(fs+3), style.FontWeight(style.Bold), style.TextColor(pal.Text), style.Width(style.Fill))
						ui.Box().Style(style.Width(style.Fill), style.Padding(14, 16), style.Background(pal.SurfaceAlt), style.BorderWidth(1), style.BorderColor(pal.BorderStrong), style.Radius(4)).Children(func() {
							ui.Text(t2.Prompt).Style(style.FontSize(fs), style.FontWeight(style.Bold), style.LineHeight(1.55), style.TextColor(pal.Text), style.Width(style.Fill))
						})
						ui.Text(t2.Instruction).Style(style.FontSize(fs), style.LineHeight(1.55), style.TextColor(pal.Text), style.Width(style.Fill))
					}
				})
			})
		},
		func() {
			ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(20, 24, 72, 24), style.Gap(10)).Children(func() {
				draft := ui.NewSignal(*textPtr)
				ui.TextArea(draft).
					Placeholder(fmt.Sprintf("Type your IELTS Academic Writing Task %d response here...", a.ActivePart)).Key("w-editor-"+strconv.Itoa(a.ActivePart)).
					Style(style.Width(style.Fill), style.Grow(1), style.FontSize(fs)).OnChange(func() {
					*textPtr = draft.Peek()
					a.saveAttempt(att)
				})
				ui.Row().Style(style.Width(style.Fill), style.Justify(style.End)).Children(func() {
					ui.Text(func() string { return fmt.Sprintf("Words: %d", scoring.CountWords(draft.Get())) }).Style(style.FontSize(13), style.FontWeight(style.Bold), style.TextColor(pal.Text))
				})
			})
		},
	).Key("w-split").
		Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0))
}

func (a *App) viewQuestionGroup(
	pal ExamPalette,
	fs float32,
	prefix string,
	g *pack.QuestionGroup,
	answers map[int]string,
	att *state.Attempt,
) {
	ui.Column().Key("grp-"+g.ID).Style(style.Width(style.Fill), style.Gap(10)).Children(func() {
		if g.Title != "" {
			a.viewAnnotatableBlock(pal, fs+1, pal.Text, true, prefix+"-gt-"+g.ID, g.Title, att)
		}
		if g.Instruction != "" {
			a.viewAnnotatableBlock(pal, fs-0.5, pal.Text, false, prefix+"-gi-"+g.ID, g.Instruction, att)
		}
		if g.WordLimit != "" {
			ui.Textf("Write %s for each answer.", g.WordLimit).Style(style.FontSize(fs-1), style.FontWeight(style.Bold), style.TextColor(pal.BrandRed), style.Width(style.Fill))
		}

		renderQuestions := func() {
			if len(g.NotesBlocks) > 0 {
				ui.Column().Style(style.Width(style.Fill), style.Padding(14, 16), style.Background(pal.SurfaceAlt), style.BorderWidth(1), style.BorderColor(pal.Border), style.Radius(4), style.Gap(10)).Children(func() {
					for bi, blk := range g.NotesBlocks {
						if blk.Heading != "" {
							a.viewRichBlankLine(pal, fs, fmt.Sprintf("%s-nh-%d", g.ID, bi), blk.Heading, true, answers, att)
						}
						for li, b := range blk.Bullets {
							a.viewRichBlankLine(pal, fs, fmt.Sprintf("%s-nb-%d-%d", g.ID, bi, li), "• "+b, false, answers, att)
						}
					}
				})
				return
			}

			if g.TableData != nil {
				ui.Column().Style(style.Width(style.Fill), style.BorderWidth(1), style.BorderColor(pal.Border), style.Radius(4)).Children(func() {
					ui.Row().Style(style.Background(pal.SurfaceAlt), style.BorderColor(pal.Border), style.Padding(8, 10), style.Gap(12), style.BorderWidth(0, 0, 1, 0)).Children(func() {
						for _, h := range g.TableData.Headers {
							ui.Text(h).Style(style.FontSize(fs-1), style.FontWeight(style.Bold), style.TextColor(pal.Text), style.Grow(1))
						}
					})
					for ri, row := range g.TableData.Rows {
						ui.Row().Key(fmt.Sprintf("%s-tr-%d", g.ID, ri)).Style(style.BorderColor(pal.Border), style.Padding(8, 10), style.Gap(12), style.BorderWidth(0, 0, 1, 0)).Children(func() {
							for ci, cell := range row {
								ui.Column().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
									a.viewRichBlankLine(pal, fs-0.5, fmt.Sprintf("%s-td-%d-%d", g.ID, ri, ci), cell, false, answers, att)
								})
							}
						})
					}
				})
				return
			}

			if g.Layout == "drag-match" && g.ReferenceBox != nil && len(g.ReferenceBox.Items) > 0 {
				ui.Dynamic(func() { a.answers.Get(); a.viewDragMatchGroup(pal, fs, prefix, g, answers, att) })
				return
			}

			if isRadioMatrixGroup(g, a.ActiveSection) {
				if g.ReferenceBox != nil && len(g.ReferenceBox.Items) > 0 {
					ui.Column().Style(style.Width(style.Fill), style.Padding(12, 14), style.Background(pal.SurfaceAlt), style.BorderWidth(1), style.BorderColor(pal.Border), style.Radius(4), style.Gap(6)).Children(func() {
						ui.Text(g.ReferenceBox.Title).Style(style.FontSize(fs-0.5), style.FontWeight(style.Bold), style.TextColor(pal.Text), style.Width(style.Fill))
						for ri, it := range g.ReferenceBox.Items {
							a.viewAnnotatableBlock(pal, fs-0.5, pal.Text, false, fmt.Sprintf("%s-ref-%s-%d", prefix, g.ID, ri), fmt.Sprintf("%s   %s", it.Key, it.Text), att)
						}
					})
				}
				ui.Dynamic(func() { a.answers.Get(); a.viewMatrixQuestionGroup(pal, fs, prefix, g, answers, att) })
				return
			}

			if scoring.IsSharedMultiGroup(*g) {
				ui.Dynamic(func() { a.answers.Get(); a.viewSharedMultiGroup(pal, fs, prefix, g, answers, att) })
				return
			}

			if g.ReferenceBox != nil && len(g.ReferenceBox.Items) > 0 {
				renderRefBox := func(compactGrid bool) {
					ui.Column().Style(style.Width(style.Fill), style.Padding(12, 14), style.Background(pal.SurfaceAlt), style.BorderWidth(1), style.BorderColor(pal.Border), style.Radius(4), style.Gap(6)).Children(func() {
						ui.Text(g.ReferenceBox.Title).Style(style.FontSize(fs-0.5), style.FontWeight(style.Bold), style.TextColor(pal.Text), style.Width(style.Fill))
						if compactGrid && len(g.ReferenceBox.Items) >= 5 {
							// 2-column grid for narrow Reading pane so options box stays compact
							items := g.ReferenceBox.Items
							for ri := 0; ri < len(items); ri += 2 {
								ui.Row().Style(style.Width(style.Fill), style.Gap(12), style.Align(style.Start)).Children(func() {
									it1 := items[ri]
									ui.Column().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
										a.viewAnnotatableBlock(pal, fs-1, pal.Text, false, fmt.Sprintf("%s-ref-%s-%d", prefix, g.ID, ri), fmt.Sprintf("%s  %s", it1.Key, it1.Text), att)
									})
									ui.Column().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
										if ri+1 < len(items) {
											it2 := items[ri+1]
											a.viewAnnotatableBlock(pal, fs-1, pal.Text, false, fmt.Sprintf("%s-ref-%s-%d", prefix, g.ID, ri+1), fmt.Sprintf("%s  %s", it2.Key, it2.Text), att)
										}
									})
								})
							}
						} else {
							for ri, it := range g.ReferenceBox.Items {
								a.viewAnnotatableBlock(pal, fs-0.5, pal.Text, false, fmt.Sprintf("%s-ref-%s-%d", prefix, g.ID, ri), fmt.Sprintf("%s   %s", it.Key, it.Text), att)
							}
						}
					})
				}

				if a.ActiveSection == "listening" && g.ImageURL == "" {
					// Side-by-side: Topics/Options box on left (matching Listening map layout), Questions on right
					ui.Row().Style(style.Width(style.Fill), style.Gap(20), style.Align(style.Start)).Children(func() {
						ui.Column().Style(style.Width(340), style.NoShrink(true)).Children(func() {
							renderRefBox(false)
						})
						ui.Column().Style(style.Grow(1), style.MinWidth(300), style.Gap(6)).Children(func() {
							for qi := range g.Questions {
								a.viewSingleQuestion(pal, fs, prefix, &g.Questions[qi], answers, att)
							}
						})
					})
					return
				}

				renderRefBox(true)
			}

			for qi := range g.Questions {
				a.viewSingleQuestion(pal, fs, prefix, &g.Questions[qi], answers, att)
			}
		}

		// Side-by-side Map / Diagram + Questions for Listening maps
		grpImgs := collectImageURLs(g.ImageURL, g.ImageURLs)
		if len(grpImgs) > 0 && a.ActiveSection == "listening" {
			ui.Row().Style(style.Gap(20), style.Align(style.Start)).Children(func() {
				ui.Column().Style(style.Grow(1), style.MinWidth(280), style.Gap(10)).Children(func() {
					for _, imgURL := range grpImgs {
						a.viewPackImage(pal, imgURL)
					}
				})
				ui.Column().Style(style.Grow(1), style.MinWidth(280), style.Gap(10)).Children(renderQuestions)
			})
		} else {
			if len(grpImgs) > 0 {
				for _, imgURL := range grpImgs {
					a.viewPackImage(pal, imgURL)
				}
			}
			renderQuestions()
		}
	})
}

// parseBlankTemplate replaces each {{N}} placeholder with a single U+FFFC inline-object rune,
// returning the flattened text, ordered question numbers, and a set of object rune indices.
func parseBlankTemplate(tmpl string) (flatText string, qNums []int, blankRunes map[int]int) {
	parts := blankTokenRe.Split(tmpl, -1)
	matches := blankTokenRe.FindAllString(tmpl, -1)
	var b strings.Builder
	runePos := 0
	for i, seg := range parts {
		if seg != "" {
			b.WriteString(seg)
			runePos += len([]rune(seg))
		}
		if i < len(matches) {
			tok := matches[i]
			qNum, _ := strconv.Atoi(tok[2 : len(tok)-2])
			if blankRunes == nil {
				blankRunes = make(map[int]int, len(matches))
			}
			blankRunes[runePos] = qNum
			qNums = append(qNums, qNum)
			b.WriteRune('\uFFFC')
			runePos++
		}
	}
	return b.String(), qNums, blankRunes
}

// buildInlineBlankSpans splits flatText at annotation and inline-object (\uFFFC)
// boundaries so prose and inline input placeholders flow inside a single RichText paragraph.
func buildInlineBlankSpans(
	flatText string,
	blankRunes map[int]int,
	fs float32,
	fg style.Color,
	weight int,
	objW, objH, objD float32,
	pal ExamPalette,
	local []state.Annotation,

) []ui.Span {
	runes := []rune(flatText)
	nRunes := len(runes)
	if len(blankRunes) == 0 && len(local) == 0 {
		return []ui.Span{{Text: flatText, Style: style.Of(style.FontSize(fs), style.TextColor(fg), style.FontWeight(style.Weight(weight)))}}
	}

	ptSet := map[int]struct{}{0: {}, nRunes: {}}
	for rIdx := range blankRunes {
		if rIdx >= 0 && rIdx < nRunes {
			ptSet[rIdx] = struct{}{}
			ptSet[rIdx+1] = struct{}{}
		}
	}
	for _, ann := range local {
		s := max(0, min(ann.StartOffset, nRunes))
		e := max(s, min(ann.EndOffset, nRunes))
		ptSet[s] = struct{}{}
		ptSet[e] = struct{}{}
	}

	pts := make([]int, 0, len(ptSet))
	for p := range ptSet {
		pts = append(pts, p)
	}
	sort.Ints(pts)

	spans := make([]ui.Span, 0, len(pts))
	for i := 0; i < len(pts)-1; i++ {
		s, e := pts[i], pts[i+1]
		if e <= s {
			continue
		}
		if e == s+1 {
			if _, isBlank := blankRunes[s]; isBlank {
				spans = append(spans, ui.Span{
					Text:          "\uFFFC",
					ObjectWidth:   objW,
					ObjectHeight:  objH,
					ObjectDescent: objD,
					Style:         style.FontSize(fs),
				})
				continue
			}
		}

		hasNote := false
		count := 0
		for _, ann := range local {
			if ann.StartOffset <= s && ann.EndOffset >= e {
				count++
				if ann.Note != nil {
					hasNote = true
				}
			}
		}
		sp := ui.Span{Text: string(runes[s:e]), Style: style.Of(style.FontSize(fs), style.TextColor(fg), style.FontWeight(style.Weight(weight)))}
		if count > 0 {
			bg, fg := pal.HighlightBg, pal.HighlightFg
			if count > 1 {
				bg, fg = pal.OverlapBg, pal.OverlapFg
			} else if hasNote {
				bg, fg = pal.NoteBg, pal.NoteFg
			}
			sp.Style = style.Of(sp.Style, style.Background(bg), style.TextColor(fg), style.Radius(2), style.PaddingY(0.5))
		}
		spans = append(spans, sp)
	}
	return spans
}

func (a *App) viewRichBlankLine(
	pal ExamPalette,
	fs float32,
	keyPrefix, tmpl string,
	bold bool,
	answers map[int]string,
	att *state.Attempt,
) {
	if !blankTokenRe.MatchString(tmpl) {
		a.viewAnnotatableBlock(pal, fs, pal.Text, bold, keyPrefix+"-s0", tmpl, att)
		return
	}

	flatText, qNums, blankRunes := parseBlankTemplate(tmpl)
	runes := []rune(flatText)
	weight := 0
	if bold {
		weight = 700
	}

	const hPad = float32(4)
	const blankLineH = float32(2.05)

	box := ui.Box().Key(keyPrefix).Style(style.Width(style.Fill))
	inputW := max(float32(126), fs*8.4)
	inputH := float32(int(fs*1.25 + 10))
	objW := inputW + 2*hPad
	objD := (inputH - fs*0.72) / 2
	objH := inputH - objD

	local, selBg := a.collectAnnotatableState(keyPrefix, att)
	spans := buildInlineBlankSpans(flatText, blankRunes, fs, pal.Text, weight, objW, objH, objD, pal, local)

	box.Selectable().Children(func() {
		rt := ui.RichText(func() {
			i := 0
			for _, sp := range spans {
				if sp.ObjectWidth == 0 {
					ui.Text(sp.Text).Style(sp.Style)
					continue
				}
				qNum := qNums[i]
				i++
				val := ui.NewSignal(answers[qNum])
				// The wide line spacing is for the surrounding paragraph. An
				// inline input inherits it unless it sets its own line height.
				ui.TextInput(val).Placeholder(strconv.Itoa(qNum)).Key(fmt.Sprintf("%s-q%d", keyPrefix, qNum)).
					Style(style.FontSize(fs-0.5), style.LineHeight(1.2), style.Padding(2, 8), style.Margin(0, hPad), style.Width(inputW), style.MaxWidth(style.Fill), style.Height(inputH)).
					OnChange(func() { answers[qNum] = val.Peek(); a.ActiveQuestion = qNum; a.saveAttempt(att) }).
					OnFocus(func(in bool) {
						if in {
							a.focusQuestion(qNum)
						}
					})
			}
		}).Key("rt-"+keyPrefix).Style(style.FontSize(fs), style.LineHeight(blankLineH), style.Width(style.Fill), style.SelectionColor(selBg))
		a.wireAnnotatableElement(box, rt, spans, runes, local, fs, weight, blankLineH, keyPrefix, nil)
	})
}

func (a *App) focusQuestion(qn int) {
	if a.ActiveQuestion != qn {
		a.ActiveQuestion = qn
		a.answers.Notify()
	}

}

func (a *App) viewSingleQuestion(
	pal ExamPalette,
	fs float32,
	prefix string,
	q *pack.ExamQuestion,
	answers map[int]string,
	att *state.Attempt,
) {

	ui.Column().Key(fmt.Sprintf("%s-q-%d", prefix, q.Number)).Style(style.Width(style.Fill), style.Gap(6), style.Padding(4, 0, 8, 0)).Children(func() {
		// Question number box (Inspera blue rectangular outline when active) + prompt
		lineH := fs * 1.8
		ui.Row().Style(style.Width(style.Fill), style.Gap(10), style.Align(style.Start)).Children(func() {
			bdr := func() style.Color {
				a.answers.Get()
				if a.ActiveQuestion == q.Number {
					return pal.ActiveBlue
				}
				return style.RGBA(0, 0, 0, 0)
			}
			ui.Box().Key(fmt.Sprintf("qnum-%d", q.Number)).Style(style.MinWidth(28), style.Height(lineH), style.Padding(0, 5), style.BorderWidth(1.5), style.BorderColor(bdr), style.Radius(2), style.Align(style.Center), style.Justify(style.Center), style.NoShrink(true), style.Cursor(style.CursorPointer)).Children(func() {
				ui.Text(strconv.Itoa(q.Number)).Style(style.FontSize(fs), style.FontWeight(style.Bold), style.TextColor(pal.Text))
			}).OnClick(func() {
				a.focusQuestion(q.Number)
			})

			if q.Type == "fill" && blankPlaceholderRe.MatchString(q.Prompt) {
				ui.Column().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
					a.viewRichBlankLine(pal, fs, fmt.Sprintf("%s-fill-%d", prefix, q.Number), blankPlaceholderRe.ReplaceAllString(q.Prompt, fmt.Sprintf("{{%d}}", q.Number)), false, answers, att)
				})
			} else {
				a.viewAnnotatableTextStyled(pal, fs, pal.Text, false, fmt.Sprintf("%s-qp-%d", prefix, q.Number), q.Prompt, att)
			}
		})

		value := ui.NewMemo(func() string { a.answers.Get(); return answers[q.Number] })
		ui.Dynamic(func() {
			userVal := answers[q.Number]
			switch q.Type {
			case "tfng", "ynng", "mcq", "multi", "match":
				userVal = value.Get()
			}
			selVal := ui.NewSignal(userVal)
			switch q.Type {
			case "tfng", "ynng":
				choices := []string{"TRUE", "FALSE", "NOT GIVEN"}
				if q.Type == "ynng" {
					choices = []string{"YES", "NO", "NOT GIVEN"}
				}
				ui.Column().Style(style.Padding(0, 0, 0, 34), style.Gap(2)).Children(func() {
					for _, ch := range choices {
						selected := userVal == ch
						bg := style.RGBA(0, 0, 0, 0)
						fg := pal.Text
						if selected {
							bg = pal.SelectedRowBg
							fg = pal.SelectedRowFg
						}
						ui.Row().Key(fmt.Sprintf("tf-%d-%s", q.Number, ch)).Style(style.Padding(6, 10), style.Radius(2), style.Background(bg), style.Align(style.Center)).Children(func() {
							ui.Radio(selVal, ch, ch).Key(fmt.Sprintf("rad-%d-%s", q.Number, ch)).Style(style.TextColor(fg)).OnChange(func() {
								answers[q.Number] = selVal.Peek()
								a.ActiveQuestion = q.Number
								a.saveAttempt(att)
							})
						}).OnClick(func() {
							answers[q.Number] = ch
							a.ActiveQuestion = q.Number
							a.saveAttempt(att)
						})
					}
				})

			case "mcq":
				ui.Column().Style(style.Width(style.Fill), style.Padding(0, 0, 0, 34), style.Gap(3)).Children(func() {
					for _, opt := range q.Options {
						optVal := opt.Value
						selected := userVal == optVal
						bg := style.RGBA(0, 0, 0, 0)
						fg := pal.Text
						if selected {
							bg = pal.SelectedRowBg
							fg = pal.SelectedRowFg
						}
						cleanLabel := stripOptionPrefix(optVal, opt.Label)
						selectThis := func() {
							answers[q.Number] = optVal
							a.ActiveQuestion = q.Number
							a.saveAttempt(att)
						}
						ui.Row().Key(fmt.Sprintf("mcq-%d-%s", q.Number, optVal)).Style(style.Width(style.Fill), style.Padding(6, 10), style.Radius(3), style.Background(bg), style.Align(style.Center), style.Gap(8)).Children(func() {
							ui.Radio(selVal, optVal, optVal).Key(fmt.Sprintf("mrad-%d-%s", q.Number, optVal)).Style(style.FontSize(fs), style.TextColor(fg), style.NoShrink(true)).OnChange(func() {
								selectThis()
							})
							a.viewAnnotatableCore(pal, fs, fg, false, "grow", fmt.Sprintf("%s-q%d-opt-%s", prefix, q.Number, optVal), cleanLabel, att, selectThis)
						})
					}
				})

			case "multi":
				maxSel := max(1, len(q.Answers))
				curSet := map[string]bool{}
				for _, tok := range strings.Split(userVal, ",") {
					if s := strings.TrimSpace(tok); s != "" {
						curSet[s] = true
					}
				}
				ui.Column().Style(style.Width(style.Fill), style.Padding(0, 0, 0, 34), style.Gap(3)).Children(func() {
					for _, opt := range q.Options {
						optVal := opt.Value
						checked := curSet[optVal]
						bg := style.RGBA(0, 0, 0, 0)
						fg := pal.Text
						if checked {
							bg = pal.SelectedRowBg
							fg = pal.SelectedRowFg
						}
						cleanLabel := stripOptionPrefix(optVal, opt.Label)
						toggleThis := func(nextChecked bool) {
							if nextChecked && len(curSet) < maxSel {
								curSet[optVal] = true
							} else if !nextChecked {
								delete(curSet, optVal)
							}
							keys := make([]string, 0, len(curSet))
							for k := range curSet {
								keys = append(keys, k)
							}
							sort.Strings(keys)
							answers[q.Number] = strings.Join(keys, ",")
							a.ActiveQuestion = q.Number
							a.saveAttempt(att)
						}
						ui.Row().Key(fmt.Sprintf("mul-%d-%s", q.Number, optVal)).Style(style.Width(style.Fill), style.Padding(6, 10), style.Radius(3), style.Background(bg), style.Align(style.Center), style.Gap(8)).Children(func() {
							value := ui.NewSignal(checked)
							ui.Checkbox(value, optVal).Key(fmt.Sprintf("chk-%d-%s", q.Number, optVal)).Style(style.FontSize(fs), style.TextColor(fg), style.NoShrink(true)).OnChange(func() {
								if value.Peek() && len(curSet) >= maxSel {
									value.Set(false)
									return
								}
								toggleThis(value.Peek())
							})
							a.viewAnnotatableCore(pal, fs, fg, false, "grow", fmt.Sprintf("%s-q%d-mopt-%s", prefix, q.Number, optVal), cleanLabel, att, func() {
								toggleThis(!curSet[optVal])
							})
						})
					}
				})

			case "match":
				opts := q.Options
				// Generic fallback if a pack omitted q.Options on a match question:
				// infer from current passage paragraph labels (A..G) so options are never invisible.
				if len(opts) == 0 && a.ActiveSection == "reading" && a.ActiveTest != nil {
					for _, psg := range a.ActiveTest.Reading.Passages {
						if psg.PartNumber == a.ActivePart {
							for _, p := range psg.Paragraphs {
								if lbl := strings.TrimSpace(p.Label); lbl != "" {
									opts = append(opts, pack.QuestionOption{Value: lbl, Label: lbl})
								}
							}
							break
						}
					}
				}
				ui.Row().Style(style.Width(style.Fill), style.Padding(2, 0, 0, 34), style.Wrap(true), style.Gap(6)).Children(func() {
					for _, opt := range opts {
						optVal := opt.Value
						selected := userVal == optVal
						bg := pal.SurfaceAlt
						fg := pal.Text
						bdr := pal.BorderStrong
						if selected {
							bg = pal.ActiveBlue
							fg = style.Hex("#ffffff")
							bdr = pal.ActiveBlue
							if a.State.Settings.Contrast == state.ContrastYellowOnBlack {
								fg = style.Hex("#0a0a00")
							}
						}
						btn := ui.ButtonBase().Key(fmt.Sprintf("mat-%d-%s", q.Number, optVal)).
							Style(style.MinWidth(34), style.Height(32), style.Padding(0, 10), style.Radius(4), style.Background(bg), style.BorderWidth(1), style.BorderColor(bdr), style.Align(style.Center), style.Justify(style.Center), style.Cursor(style.CursorPointer))
						if !selected {
							btn.Style(style.Hover(style.Background(pal.SelectedRowBg)))
						}
						btn.Children(func() {
							ui.Text(optVal).Style(style.FontSize(fs-1), style.FontWeight(style.Bold), style.TextColor(fg))
						})
						btn.OnClick(func() {
							answers[q.Number] = optVal
							a.ActiveQuestion = q.Number
							a.saveAttempt(att)
						})
					}
				})

			default: // standalone fill
				if !blankPlaceholderRe.MatchString(q.Prompt) {
					val := ui.NewSignal(userVal)
					ui.Row().Style(style.Padding(0, 0, 0, 34)).Children(func() {
						ui.TextInput(val).Placeholder(fmt.Sprintf("Answer %d", q.Number)).Key(fmt.Sprintf("in-%d", q.Number)).Style(style.Width(220)).OnChange(func() {
							answers[q.Number] = val.Peek()
							a.ActiveQuestion = q.Number
							a.saveAttempt(att)
						}).OnFocus(func(in bool) {
							if in {
								a.focusQuestion(q.Number)
							}
						})
					})
				}
			}
		})
	})
}

// viewSharedMultiGroup renders an Official IELTS "Choose TWO/THREE letters" group
// as a single unified checkbox list with combined question number badges and live counter.
func (a *App) viewSharedMultiGroup(
	pal ExamPalette,
	fs float32,
	prefix string,
	g *pack.QuestionGroup,
	answers map[int]string,
	att *state.Attempt,
) {
	maxSel := len(g.Questions)
	opts := g.Questions[0].Options

	// Aggregate currently selected option values across all questions in this shared group
	curSet := map[string]bool{}
	for _, q := range g.Questions {
		for _, tok := range strings.Split(answers[q.Number], ",") {
			if v := strings.TrimSpace(tok); v != "" {
				curSet[v] = true
			}
		}
	}

	// Pick a clean shared question stem (ignore legacy polluted option-concatenation prompts or instruction duplicates)
	stem := ""
	normInstr := strings.ToLower(strings.TrimSpace(g.Instruction))
	for _, q := range g.Questions {
		p := strings.TrimSpace(q.Prompt)
		// Strip boilerplate "Choose the FIRST/SECOND correct letter (Q21 of 21–22): " prefix if present
		if idx := strings.Index(p, "):"); idx > 0 && strings.HasPrefix(strings.ToLower(p), "choose the ") {
			p = strings.TrimSpace(p[idx+2:])
		}
		if p == "" || strings.HasPrefix(p, "Question ") {
			continue
		}
		if len(opts) >= 2 && strings.Contains(p, opts[0].Label) && strings.Contains(p, opts[1].Label) {
			continue
		}
		if normInstr != "" && strings.Contains(normInstr, strings.ToLower(p)) {
			continue
		}
		stem = p
		break
	}

	applySet := func(next map[string]bool) {
		keys := make([]string, 0, len(next))
		for k := range next {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for i, q := range g.Questions {
			if i < len(keys) {
				answers[q.Number] = keys[i]
			} else {
				answers[q.Number] = ""
			}
		}
		if len(keys) > 0 && len(keys) <= len(g.Questions) {
			a.ActiveQuestion = g.Questions[len(keys)-1].Number
		} else {
			a.ActiveQuestion = g.Questions[0].Number
		}
		a.saveAttempt(att)
	}

	ui.Column().Key(fmt.Sprintf("%s-smul-%s", prefix, g.ID)).Style(style.Width(style.Fill), style.Gap(8), style.Padding(4, 0, 8, 0)).Children(func() {
		// Combined Q# badges + stem + selection counter
		lineH := fs * 1.8
		ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(10)).Children(func() {
			ui.Row().Style(style.Grow(1), style.MinWidth(0), style.Align(style.Start), style.Gap(8)).Children(func() {
				ui.Row().Style(style.Align(style.Center), style.Gap(4), style.NoShrink(true)).Children(func() {
					for _, q := range g.Questions {
						qn := q.Number
						bdr := pal.Border
						if a.ActiveQuestion == qn {
							bdr = pal.ActiveBlue
						}
						ui.Box().Key(fmt.Sprintf("smqn-%d", qn)).Style(style.MinWidth(28), style.Height(lineH), style.Padding(0, 5), style.BorderWidth(1.5), style.BorderColor(bdr), style.Radius(2), style.Align(style.Center), style.Justify(style.Center), style.NoShrink(true), style.Cursor(style.CursorPointer)).Children(func() {
							ui.Text(strconv.Itoa(qn)).Style(style.FontSize(fs), style.FontWeight(style.Bold), style.TextColor(pal.Text))
						}).OnClick(func() {
							a.focusQuestion(qn)
						})
					}
				})
				if stem != "" {
					a.viewAnnotatableTextStyled(pal, fs, pal.Text, false, fmt.Sprintf("%s-smstem-%s", prefix, g.ID), stem, att)
				}
			})

			cntBg := pal.SurfaceAlt
			cntFg := pal.TextSecondary
			if len(curSet) == maxSel {
				cntBg = style.Hex("#ecfdf5")
				cntFg = style.Hex("#047857")
			}
			ui.Box().Style(style.Padding(3, 9), style.Radius(999), style.Background(cntBg), style.NoShrink(true)).Children(func() {
				ui.Textf("%d / %d selected", len(curSet), maxSel).Style(style.FontSize(11.5), style.FontWeight(style.Bold), style.TextColor(cntFg))
			})
		})

		// Single unified checkbox option list
		ui.Column().Style(style.Width(style.Fill), style.Gap(3)).Children(func() {
			for _, opt := range opts {
				optVal := opt.Value
				checked := curSet[optVal]
				bg := style.RGBA(0, 0, 0, 0)
				fg := pal.Text
				if checked {
					bg = pal.SelectedRowBg
					fg = pal.SelectedRowFg
				}
				cleanLabel := stripOptionPrefix(optVal, opt.Label)
				toggleThis := func(nextChecked bool) {
					next := make(map[string]bool, len(curSet)+1)
					for k, v := range curSet {
						next[k] = v
					}
					if nextChecked && len(next) < maxSel {
						next[optVal] = true
					} else if !nextChecked {
						delete(next, optVal)
					}
					applySet(next)
				}
				ui.Row().Key(fmt.Sprintf("smul-%s-%s", g.ID, optVal)).Style(style.Width(style.Fill), style.Padding(7, 10), style.Radius(4), style.Background(bg), style.Align(style.Center), style.Gap(8)).Children(func() {
					value := ui.NewSignal(checked)
					ui.Checkbox(value, optVal).Key(fmt.Sprintf("smchk-%s-%s", g.ID, optVal)).Style(style.FontSize(fs), style.TextColor(fg), style.NoShrink(true)).OnChange(func() {
						if value.Peek() && len(curSet) >= maxSel {
							value.Set(false)
							return
						}
						toggleThis(value.Peek())
					})
					a.viewAnnotatableCore(pal, fs, fg, false, "grow", fmt.Sprintf("%s-smopt-%s-%s", prefix, g.ID, optVal), cleanLabel, att, func() {
						toggleThis(!curSet[optVal])
					})
				})
			}
		})
	})
}

func (a *App) viewExamFooter(pal ExamPalette, att *state.Attempt) {
	// Collect part groups
	type partNav struct {
		num   int
		label string
		qNums []int
	}
	var parts []partNav
	var answers map[int]string
	switch a.ActiveSection {
	case "listening":
		answers = att.ListeningAnswers
		for _, p := range a.ActiveTest.Listening.Parts {
			var qs []int
			for _, g := range p.Groups {
				for _, q := range g.Questions {
					qs = append(qs, q.Number)
				}
			}
			parts = append(parts, partNav{num: p.PartNumber, label: fmt.Sprintf("Part %d", p.PartNumber), qNums: qs})
		}
	case "reading":
		answers = att.ReadingAnswers
		for _, p := range a.ActiveTest.Reading.Passages {
			var qs []int
			for _, g := range p.Groups {
				for _, q := range g.Questions {
					qs = append(qs, q.Number)
				}
			}
			parts = append(parts, partNav{num: p.PartNumber, label: fmt.Sprintf("Part %d", p.PartNumber), qNums: qs})
		}
	default:
		parts = []partNav{
			{num: 1, label: "Part 1"},
			{num: 2, label: "Part 2"},
		}
	}

	ui.Row().Style(style.Width(style.Fill), style.Height(54), style.NoShrink(true), style.Background(pal.Surface), style.BorderColor(pal.Border), style.Align(style.Stretch), style.BorderWidth(1, 0, 0, 0)).Children(func() {
		ui.ScrollView().Style(style.Direction(style.Horizontal), style.Overflow(style.ScrollX), style.Grow(1), style.MinWidth(0), style.Padding(0, 8)).Children(func() {
			ui.Row().Style(style.Height(style.Fill), style.Align(style.Stretch), style.Gap(6)).Children(func() {
				for _, pn := range parts {
					isActivePart := pn.num == a.ActivePart
					topColor := style.RGBA(0, 0, 0, 0)
					if isActivePart {
						topColor = pal.ActiveBlue
					}
					switchToPart := func() {
						a.ActivePart = pn.num
						a.page.Notify()
						a.AnnUI.Reset()
						if len(pn.qNums) > 0 {
							a.ActiveQuestion = pn.qNums[0]
						}
						// Do NOT interrupt or reload currently playing Listening audio when previewing another Part!
					}

					// Whole Part tab is clickable when inactive OR in Writing mode
					wholeTabClickable := !isActivePart || a.ActiveSection == "writing"

					partRow := ui.Row().Key(fmt.Sprintf("fpart-%d", pn.num)).
						Style(style.Height(style.Fill), style.BorderColor(topColor), style.Padding(0, 14), style.Align(style.Center), style.Gap(10), style.BorderWidth(2.5, 0, 0, 0))
					if a.ActiveSection == "writing" {
						partRow.Style(style.MinWidth(168))
					} else if !isActivePart {
						partRow.Style(style.MinWidth(132))
					}
					if wholeTabClickable {
						partRow.Style(style.Cursor(style.CursorPointer))
						partRow.Style(style.Hover(style.Background(pal.SurfaceAlt)))
					}

					partRow.Children(func() {
						if wholeTabClickable {
							ui.Text(pn.label).Style(style.FontSize(13.5), style.FontWeight(style.Bold), style.TextColor(pal.Text))
						} else {
							lblPill := ui.Box().Key(fmt.Sprintf("ftab-%d", pn.num)).Style(style.Padding(6, 10), style.Radius(6), style.Cursor(style.CursorPointer))
							lblPill.Style(style.Hover(style.Background(pal.SurfaceAlt)))
							lblPill.Children(func() {
								ui.Text(pn.label).Style(style.FontSize(13.5), style.FontWeight(style.Bold), style.TextColor(pal.Text))
							})
							lblPill.OnClick(func() {
								switchToPart()
							})
						}

						if a.ActiveSection == "writing" {
							done := 0
							if (pn.num == 1 && scoring.CountWords(att.WritingTask1) > 0) || (pn.num == 2 && scoring.CountWords(att.WritingTask2) > 0) {
								done = 1
							}
							ui.Textf("%d of 1", done).Style(style.FontSize(12), style.TextColor(pal.TextSecondary))
						} else if isActivePart {
							ui.Row().Style(style.Gap(3), style.Align(style.Center)).Children(func() {
								for _, qn := range pn.qNums {
									answered := strings.TrimSpace(answers[qn]) != ""
									current := a.ActiveQuestion == qn
									barColor := pal.UnattemptedBar
									if answered {
										barColor = pal.AttemptedGreen
									}
									bdr := style.RGBA(0, 0, 0, 0)
									if current {
										bdr = pal.ActiveBlue
									}
									qTile := ui.Column().Key(fmt.Sprintf("qpill-%d", qn)).Style(style.MinWidth(26), style.Height(32), style.Align(style.Center), style.Justify(style.Center), style.Gap(2), style.BorderWidth(1.5), style.BorderColor(bdr), style.Radius(3), style.Cursor(style.CursorPointer))
									if !current {
										qTile.Style(style.Hover(style.Background(pal.SurfaceAlt)))
									}
									qTile.Children(func() {
										ui.Box().Style(style.Width(16), style.Height(2.5), style.Background(barColor), style.Radius(1))
										ui.Text(strconv.Itoa(qn)).Style(style.FontSize(12), style.TextColor(pal.Text))
									})
									qTile.OnClick(func() {
										a.focusQuestion(qn)
									})
								}
							})
						} else {
							ansCount := 0
							for _, qn := range pn.qNums {
								if strings.TrimSpace(answers[qn]) != "" {
									ansCount++
								}
							}
							ui.Textf("%d of %d", ansCount, len(pn.qNums)).Style(style.FontSize(12), style.TextColor(pal.TextSecondary))
						}
					})

					if wholeTabClickable {
						partRow.OnClick(switchToPart)
					}
				}
			})
		})

		// Prev / Next arrows + Official bottom-right ✓ submit tile
		type qRef struct {
			part int
			num  int
		}
		var allQs []qRef
		curIdx := -1
		for _, pn := range parts {
			for _, qn := range pn.qNums {
				if qn == a.ActiveQuestion {
					curIdx = len(allQs)
				}
				allQs = append(allQs, qRef{part: pn.num, num: qn})
			}
		}
		ui.Row().Style(style.NoShrink(true), style.Align(style.Center), style.Gap(6), style.Padding(0, 8)).Children(func() {
			canPrev := (a.ActiveSection == "writing" && a.ActivePart > 1) || (a.ActiveSection != "writing" && curIdx > 0)
			prevBg := pal.SurfaceAlt
			prevFg := pal.Text
			if !canPrev {
				prevFg = pal.TextMuted
			}
			prevBtn := ui.ButtonBase().Key("nav-prev").Style(style.Width(36), style.Height(34), style.Radius(6), style.Background(prevBg), style.BorderWidth(1), style.BorderColor(pal.Border), style.Align(style.Center), style.Justify(style.Center), style.Cursor(style.CursorPointer))
			if canPrev {
				prevBtn.Style(style.Hover(style.Background(pal.SelectedRowBg)))
			}
			prevBtn.Children(func() {
				ui.Icon(svgArrowLeft).Style(style.Width(15), style.Height(15), style.TextColor(prevFg))
			})
			prevBtn.OnClick(func() {
				part := a.ActivePart
				defer func() {
					if a.ActivePart != part {
						a.AnnUI.Reset()
						a.page.Notify()
					} else {
						a.answers.Notify()
					}
				}()
				if a.ActiveSection == "writing" {
					if a.ActivePart > 1 {
						a.ActivePart--
					}
				} else if curIdx > 0 {
					prev := allQs[curIdx-1]
					a.ActivePart = prev.part
					a.ActiveQuestion = prev.num
				}
			})

			canNext := (a.ActiveSection == "writing" && a.ActivePart < 2) || (a.ActiveSection != "writing" && ((curIdx >= 0 && curIdx+1 < len(allQs)) || (curIdx < 0 && len(allQs) > 0)))
			nextBg := pal.ActiveBlue
			nextFg := style.Hex("#ffffff")
			if a.State.Settings.Contrast == state.ContrastYellowOnBlack {
				nextFg = style.Hex("#0a0a00")
			}
			if !canNext {
				nextBg = pal.SurfaceAlt
				nextFg = pal.TextMuted
			}
			nextBtn := ui.ButtonBase().Key("nav-next").Style(style.Width(36), style.Height(34), style.Radius(6), style.Background(nextBg), style.BorderWidth(1), style.BorderColor(pal.Border), style.Align(style.Center), style.Justify(style.Center), style.Cursor(style.CursorPointer))
			nextBtn.Children(func() {
				ui.Icon(svgArrowRight).Style(style.Width(15), style.Height(15), style.TextColor(nextFg))
			})
			nextBtn.OnClick(func() {
				part := a.ActivePart
				defer func() {
					if a.ActivePart != part {
						a.AnnUI.Reset()
						a.page.Notify()
					} else {
						a.answers.Notify()
					}
				}()
				if a.ActiveSection == "writing" {
					if a.ActivePart < 2 {
						a.ActivePart++
					}
				} else if curIdx >= 0 && curIdx+1 < len(allQs) {
					next := allQs[curIdx+1]
					a.ActivePart = next.part
					a.ActiveQuestion = next.num
				} else if curIdx < 0 && len(allQs) > 0 {
					a.ActivePart = allQs[0].part
					a.ActiveQuestion = allQs[0].num
				}
			})
		})

		ui.Box().Key("footer-submit").Style(style.Width(68), style.Height(style.Fill), style.Background(pal.SubmitTileBg), style.BorderColor(pal.Border), style.Align(style.Center), style.Justify(style.Center), style.BorderWidth(0, 0, 0, 1)).Children(func() {
			ui.Text("✓").Style(style.FontSize(18), style.FontWeight(style.Bold), style.TextColor(pal.Text))
		}).OnClick(func() {
			a.ConfirmSubmit = true
			a.page.Notify()
		})
	})
}

func (a *App) viewOptionsOverlay(pal ExamPalette) {
	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(pal.Surface), style.Align(style.Center), style.Padding(28, 24)).Children(func() {
		ui.Column().Style(style.Width(640), style.MaxWidth(style.Percent(95)), style.Gap(20)).Children(func() {
			ui.Row().Style(style.Align(style.Center), style.Justify(style.SpaceBetween)).Children(func() {
				if a.OptionsSub != "root" {
					ui.Button("‹ Options").Key("opt-back").OnClick(func() {
						a.OptionsSub = "root"
						a.page.Notify()
					})
				} else {
					ui.Spacer()
				}
				title := "Options"
				if a.OptionsSub == "contrast" {
					title = "Contrast"
				} else if a.OptionsSub == "size" {
					title = "Text size"
				}
				ui.Text(title).Style(style.FontSize(22), style.FontWeight(style.Bold), style.TextColor(pal.Text))
				ui.Button("×").Key("opt-close").OnClick(func() {
					a.OptionsOpen = false
					a.page.Notify()
				})
			})

			switch a.OptionsSub {
			case "root":
				ui.Box().Key("opt-submit").Style(style.Width(style.Fill), style.Padding(13, 18), style.Radius(4), style.Background(style.Hex("#e31837"))).Children(func() {
					ui.Text("Go to submission page").Style(style.FontSize(14), style.FontWeight(style.Bold), style.TextColor(style.Hex("#ffffff")))
				}).OnClick(func() {
					a.OptionsOpen = false
					a.ConfirmSubmit = true
					a.page.Notify()
				})

				ui.Column().Style(style.BorderWidth(1), style.BorderColor(pal.Border), style.Radius(4)).Children(func() {
					ui.Row().Key("opt-contrast").Style(style.Padding(14, 16), style.Justify(style.SpaceBetween), style.BorderColor(pal.Border), style.BorderWidth(0, 0, 1, 0)).Children(func() {
						ui.Text("Contrast").Style(style.FontSize(14), style.TextColor(pal.Text))
						ui.Text(string(a.State.Settings.Contrast)+" ›").Style(style.FontSize(13), style.TextColor(pal.TextSecondary))
					}).OnClick(func() {
						a.OptionsSub = "contrast"
						a.page.Notify()
					})
					ui.Row().Key("opt-size").Style(style.Padding(14, 16), style.Justify(style.SpaceBetween), style.BorderColor(pal.Border), style.BorderWidth(0, 0, 1, 0)).Children(func() {
						ui.Text("Text size").Style(style.FontSize(14), style.TextColor(pal.Text))
						ui.Text(string(a.State.Settings.TextSize)+" ›").Style(style.FontSize(13), style.TextColor(pal.TextSecondary))
					}).OnClick(func() {
						a.OptionsSub = "size"
						a.page.Notify()
					})
					ui.Row().Key("opt-hide").Style(style.Padding(14, 16), style.Justify(style.SpaceBetween)).Children(func() {
						ui.Text("Hide screen").Style(style.FontSize(14), style.TextColor(pal.Text))
						ui.Text("›").Style(style.FontSize(13), style.TextColor(pal.TextSecondary))
					}).OnClick(func() {
						a.OptionsOpen = false
						a.HideScreen = true
						a.page.Notify()
					})
				})

			case "contrast":
				opts := []struct {
					v state.ContrastMode
					l string
				}{
					{state.ContrastStandard, "Black on white"},
					{state.ContrastWhiteOnBlack, "White on black"},
					{state.ContrastYellowOnBlack, "Yellow on black"},
				}
				ui.Column().Style(style.BorderWidth(1), style.BorderColor(pal.Border), style.Radius(4)).Children(func() {
					for _, o := range opts {
						sel := a.State.Settings.Contrast == o.v
						ui.Row().Key("c-"+string(o.v)).Style(style.Padding(14, 16), style.Justify(style.SpaceBetween), style.BorderColor(pal.Border), style.BorderWidth(0, 0, 1, 0)).Children(func() {
							ui.Text(o.l).Style(style.FontSize(14), style.TextColor(pal.Text))
							if sel {
								ui.Text("✓").Style(style.FontSize(14), style.FontWeight(style.Bold), style.TextColor(pal.ActiveBlue))
							}
						}).OnClick(func() {
							a.State.Settings.Contrast = o.v
							a.page.Notify()
							_ = a.State.Save()
						})
					}
				})

			case "size":
				opts := []struct {
					v state.TextSizeMode
					l string
				}{
					{state.TextSizeRegular, "Regular"},
					{state.TextSizeLarge, "Large"},
					{state.TextSizeExtraLarge, "Extra large"},
				}
				ui.Column().Style(style.BorderWidth(1), style.BorderColor(pal.Border), style.Radius(4)).Children(func() {
					for _, o := range opts {
						sel := a.State.Settings.TextSize == o.v
						ui.Row().Key("s-"+string(o.v)).Style(style.Padding(14, 16), style.Justify(style.SpaceBetween), style.BorderColor(pal.Border), style.BorderWidth(0, 0, 1, 0)).Children(func() {
							ui.Text(o.l).Style(style.FontSize(14), style.TextColor(pal.Text))
							if sel {
								ui.Text("✓").Style(style.FontSize(14), style.FontWeight(style.Bold), style.TextColor(pal.ActiveBlue))
							}
						}).OnClick(func() {
							a.State.Settings.TextSize = o.v
							a.page.Notify()
							_ = a.State.Save()
						})
					}
				})
			}
		})
	})
}

func (a *App) viewConfirmSubmit(pal ExamPalette, att *state.Attempt) {
	isFinal := a.ExamMode == "single" || a.ActiveSection == "writing"
	nextLabel := "Submit & View Results"
	if !isFinal {
		if a.ActiveSection == "listening" {
			nextLabel = "Proceed to Academic Reading"
		} else {
			nextLabel = "Proceed to Academic Writing"
		}
	}

	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Center), style.Justify(style.Center), style.Background(pal.Surface)).Children(func() {
		ui.Column().Style(style.Width(460), style.Padding(24), style.Radius(8), style.Background(pal.SurfaceAlt), style.BorderWidth(1), style.BorderColor(pal.Border), style.Gap(16)).Children(func() {
			ui.Text("Submit Section?").Style(style.FontSize(18), style.FontWeight(style.Bold), style.TextColor(pal.Text))
			ui.Text("Once you continue, you can review full answers, explanations, and word-synced audio on the Results screen.").Style(style.FontSize(13), style.TextColor(pal.TextSecondary))
			ui.Row().Style(style.Justify(style.End), style.Gap(8)).Children(func() {
				ui.Button("Return to Test").Key("sub-cancel").OnClick(func() {
					a.ConfirmSubmit = false
					a.page.Notify()
				})
				ui.PrimaryButton(nextLabel).Key("sub-ok").OnClick(func() {
					a.ConfirmSubmit = false
					a.page.Notify()
					a.ExamPaused = false
					a.Audio.Close()
					a.syncPlayback()
					a.saveAttempt(att)
					a.RecordPracticeSubmission(a.ActiveSection)
					if isFinal {
						a.ResultsTab = a.ActiveSection
						a.ReviewFocusQ.Set(0)
						a.ReviewWrongOnly = false
						a.ReviewReadingPart = 1
						a.resetReviewScroll()
						a.ReviewPart = 1
						if a.ResultsTab == "listening" {
							a.loadPartAudio(1)
						}
						a.Screen = ScreenResults
					} else if a.ActiveSection == "listening" {
						a.ActiveSection = "reading"
						a.ActivePart = 1
						a.ActiveQuestion = 1
					} else {
						a.ActiveSection = "writing"
						a.ActivePart = 1
						a.NotesOpen = false
					}
				})
			})
		})
	})
}
