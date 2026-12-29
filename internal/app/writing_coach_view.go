package app

import (
	"fmt"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/jiayx/prep9/internal/coach"
)

// The exam contrast can differ from the workspace theme. Use it for native
// controls (including disclosure labels and the score menu) as well as text.
func coachTheme(pal ExamPalette) *ui.Theme {
	if !pal.IsDark {
		return modernAppTheme()
	}
	t := modernDarkTheme()
	t.Background, t.Surface, t.Border = pal.Surface, pal.SurfaceAlt, pal.Border
	t.Text, t.TextMuted = pal.Text, pal.TextSecondary
	t.SurfaceHover, t.SurfacePressed = pal.SelectedRowBg, pal.SelectedRowBg
	t.Accent, t.AccentText, t.Focus = pal.ActiveBlue, pal.Surface, pal.ActiveBlue
	t.AccentHover, t.AccentPressed = pal.TextSecondary, pal.Text
	return t
}

// The toolbar stays visible while the exercise and its feedback scroll.
func (p *coachPanel) view(pal ExamPalette, fs float32, excerpt func() string, ask coach.AskFunc) {
	ui.Themed(coachTheme(pal)).Style(s.Background(pal.Surface), s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		p.viewToolbar(pal, excerpt)
		ui.Dynamic(func() {
			mode := coach.Mode(p.mode.Get())
			p.target.Get()
			e := &p.entries[mode]
			if practice := p.training.Get(); practice != nil {
				p.viewArguments(pal, fs, practice, ask)
				return
			}
			gap := float32(12)
			if mode == coach.Guided {
				gap = 9
			}
			ui.ScrollView().Key(fmt.Sprintf("w-coach-left-%d-%d", p.task, mode)).Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Padding(16, 24, 32, 24)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(gap)).Children(func() {
					if mode == coach.Guided {
						p.viewGuided(pal, fs, e, excerpt, ask)
						return
					}
					if mode == coach.Review && e.practicing.Get() && e.extra != nil {
						p.viewFollowup(pal, fs, e, ask)
						return
					}
					if mode == coach.Develop && p.task == 2 {
						p.viewArgumentLink(pal, fs, p.currentArguments(), "")
					}
					p.viewInput(pal, fs, mode, e, excerpt)
					ui.Dynamic(func() {
						e.changed.Get()
						p.viewActions(pal, ask, e)
						if e.problem != "" {
							coachText(e.problem, 13, pal.AlertRed)
						}
						if e.copied {
							p.copiedNote(pal, e)
						}
						if e.hint.Focus != "" {
							viewCoachHint(pal, fs, "教练提示", e.hint, true, func() {
								if e.extra == nil {
									e.extra = &coachEntry{}
								}
								e.practicing.Set(true)
							})
						} else if e.cancel == nil && (ask == nil || e.problem != "") {
							p.viewWarmup(pal, fs)
						}
					})
				})
			})
			if mode == coach.Guided {
				ui.Dynamic(func() { p.viewGuidedActions(pal, e, ask) })
			}
		})
	})
}

func (p *coachPanel) viewToolbar(pal ExamPalette, excerpt func() string) {
	bar := ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center), s.Gap(8), s.Padding(10, 24), s.Wrap(true), s.NoShrink(true), s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border))
	size := bar.Size()
	// The four labels and the toolbar padding take 362 px at normal size.
	narrow := ui.NewMemo(func() bool { w := size.Get().Width; return w > 0 && w < 366 })
	labels := []string{"本题练习", "组织语言", "展开思路", "检查句子"}
	changed := func() {
		p.leaveArguments()
		mode := coach.Mode(p.mode.Peek())
		if (mode == coach.Develop || mode == coach.Review) && p.entries[mode].text.Peek() == "" {
			if text := excerpt(); text != "" {
				p.preview(mode, text)
			}
		}
	}
	bar.Children(func() {
		ui.Dynamic(func() {
			if !narrow.Get() {
				viewSegmentedControl("w-coach-modes", &p.mode, labels, 13, changed).Label("写作练习方式")
				return
			}
			selected := ui.NewSignal(labels[p.mode.Get()])
			ui.Select(selected, labels).Key("w-coach-mode-menu").Label("写作练习方式").Style(s.Width(110), s.MinWidth(110)).OnChange(func() {
				p.mode.Set(slices.Index(labels, selected.Peek()))
				changed()
			})
		})
		p.viewTarget(pal)
	})
}

func (p *coachPanel) viewTarget(pal ExamPalette) {
	ui.Row().Style(s.Align(s.Center), s.Gap(8), s.NoShrink(true)).Children(func() {
		ui.Text("目标分").Style(s.FontSize(13), s.TextColor(pal.TextSecondary))
		band := ui.NewSignal(fmt.Sprintf("%.1f", p.target.Peek()))
		options := make([]string, 0, 11)
		for b := 4.0; b <= 9; b += 0.5 {
			options = append(options, fmt.Sprintf("%.1f", b))
		}
		ui.Select(band, options).Key("w-coach-target").Label("选择目标分数").Style(s.Width(72), s.MinWidth(72)).OnChange(func() {
			if b, err := strconv.ParseFloat(band.Peek(), 64); err == nil {
				p.setTarget(b)
			}
		})
	})
}

func coachText(text string, size float32, fg s.Color) ui.Element {
	return ui.Text(text).Style(s.Width(s.Fill), s.FontSize(size), s.LineHeight(1.45), s.TextColor(fg))
}

func (p *coachPanel) viewInput(pal ExamPalette, fs float32, mode coach.Mode, e *coachEntry, excerpt func() string) {
	var label, placeholder string
	switch mode {
	case coach.Sentence:
		label, placeholder = "你想表达什么？", "写下你看到的变化或对比，中文、半句英文都可以。"
		if p.task == 2 {
			placeholder = "例如，远程办公省了通勤时间，但新人更难向同事学习。"
		}
	case coach.Develop:
		label, placeholder = "下一句怎么接？", "写下你的观点或上一句。还没想好？可以只勾选「附带题干」。"
	case coach.Review:
		label, placeholder = "这句话表达清楚了吗？", "输入你写的英文，或从右侧正文选一句。"
	}
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Wrap(true), s.Gap(6), s.Justify(s.SpaceBetween)).Children(func() {
		ui.Text(label).Style(s.FontSize(fs-1), s.FontWeight(s.Bold), s.TextColor(pal.Text))
		ui.Button("从正文选取").Key("w-coach-excerpt").KeepFocus().Tooltip("没有选中文字时，取光标所在的一句").
			OnClick(func() { p.preview(mode, excerpt()) })
	})
	ui.TextArea(&e.text).Placeholder(placeholder).Lines(3, 5).Label("练习内容").Key("w-coach-input-"+strconv.Itoa(int(mode))).
		Style(s.Width(s.Fill), s.MinWidth(0), s.FontSize(fs-1), s.Background(pal.InputBg), s.TextColor(pal.Text)).
		OnChange(func() { p.edited(mode) })
	idea := strings.TrimSpace(p.entries[coach.Sentence].text.Peek())
	ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Align(s.Center), s.Gap(10)).Children(func() {
		if p.question != "" {
			ui.Checkbox(&e.question, "附带题干").Key("w-coach-question").Style(s.FontSize(13), s.TextColor(pal.TextSecondary)).OnChange(e.clear)
		}
		p.visualToggle(pal, e, e.clear)
		if mode == coach.Review && idea != "" {
			ui.Checkbox(&e.intent, "对照原意").Key("w-coach-intent").Style(s.FontSize(13), s.TextColor(pal.TextSecondary)).OnChange(e.clear)
		}
		ui.Box().Style(s.Grow(1))
		ui.Text(func() string { return fmt.Sprintf("%d / %d", utf8.RuneCountInString(e.text.Get()), coach.MaxText) }).
			Style(s.TextColor(pal.TextMuted), s.FontSize(12))
	})
	ui.Dynamic(func() {
		if e.question.Get() {
			coachText(p.question, 13, pal.TextSecondary).Selectable()
		}
		if e.intent.Get() {
			coachText("我的原意　"+idea, 13, pal.TextSecondary)
		}
	})
	if p.task == 1 {
		ui.Show(func() bool { return !e.visual.Get() }, func() {
			coachText("未附图表时，请补充你观察到的变化、数值和单位。", 13, pal.TextMuted)
		})
	}
}

func (p *coachPanel) viewActions(pal ExamPalette, ask coach.AskFunc, e *coachEntry) {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Wrap(true), s.Gap(8)).Children(func() {
		switch {
		case e.cancel != nil:
			ui.Button("取消").Key("w-coach-cancel").OnClick(e.stop)
			ui.Text("Codex 正在整理提示，可以继续写作…").Style(s.FontSize(13), s.TextColor(pal.TextSecondary))
		case ask == nil:
			ui.PrimaryButton("复制提问").Key("w-coach-copy").OnClick(p.copyPrompt)
			label := "粘贴到 Codex 或你常用的 AI"
			if runtime.GOOS != "js" && runtime.GOOS != "ios" && runtime.GOOS != "android" {
				label = "未找到 Codex，可复制后提问"
			}
			ui.Text(label).Style(s.FontSize(13), s.TextColor(pal.TextMuted))
		default:
			ui.PrimaryButton("获取提示").Key("w-coach-ask").OnClick(func() { p.request(e, ask, p.exercise()) })
			ui.Button("复制提问").Key("w-coach-copy").OnClick(p.copyPrompt)
			ui.Text("只向 Codex 发送目标分、练习内容和勾选的资料").Style(s.FontSize(12), s.TextColor(pal.TextMuted))
		}
	})
}

func (p *coachPanel) viewWarmup(pal ExamPalette, fs float32) {
	h := coach.Warmup(p.task, p.outline.Topic, p.target.Peek())
	viewCoachHint(pal, fs, "先练一句 · "+string(p.outline.Topic), h, false, nil)
}

func (p *coachPanel) visualToggle(pal ExamPalette, e *coachEntry, changed func()) {
	if p.figures == nil && p.tables == "" {
		return
	}
	label := "附带表格"
	if p.figures != nil {
		label = fmt.Sprintf("附带 %d 张图", p.figures.Count)
		if p.tables != "" {
			label += "和表格"
		}
	}
	ui.Checkbox(e.visual, label).Key("w-coach-visual").Style(s.FontSize(13), s.TextColor(pal.TextSecondary)).OnChange(changed)
}

func (p *coachPanel) copiedNote(pal ExamPalette, e *coachEntry) {
	note := "提问已复制，可以粘贴到 Codex 或其他 AI。"
	if e.visual.Peek() && p.figures != nil {
		note = "已复制文字提问。请在 AI 对话中另附本题图片。"
	}
	coachText(note, 13, pal.ActiveBlue)
}

// A second try stays separate from the essay, original idea and feedback. The
// learner can return to the original at any point without another model call.
func (p *coachPanel) viewFollowup(pal ExamPalette, fs float32, parent *coachEntry, ask coach.AskFunc) {
	e := parent.extra
	ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(6), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
		ui.Text("换个话题，试试刚才的结构").Style(s.FontSize(fs-1), s.FontWeight(s.Bold), s.TextColor(pal.Text))
		ui.Button("返回原句").OnClick(func() { parent.practicing.Set(false) })
	})
	coachText(parent.hint.Practice, fs, pal.Text)
	p.viewAttempt(pal, fs, e, ask, coach.Paragraph{Task: parent.hint.Practice}, nil)
}

func coachBox(pal ExamPalette) ui.Element {
	return ui.Column().Style(s.Width(s.Fill), s.Padding(12, 14), s.Gap(7), s.Radius(8),
		s.Background(pal.SurfaceAlt), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
}

// A disclosure grows over several frames. Reveal its new content after
// layout, leaving the essay and the scroll position on first render alone.
func coachDetails(label string, expanded bool, body func()) ui.Element {
	open := ui.NewSignal(expanded)
	details := ui.Collapsible(label, open, body).Style(s.Width(s.Fill))
	size := details.Size()
	ui.Watch(size.Get, func(now, prev ui.Size) {
		if prev.Height > 0 && now.Width == prev.Width && now.Height > prev.Height && open.Peek() {
			details.ScrollIntoView(ui.ScrollIntoViewOptions{NearestContainer: true})
		}
	})
	return details
}

func viewCoachHint(pal ExamPalette, fs float32, title string, hint coach.Hint, reveal bool, practice func()) {
	card := coachBox(pal).Key("w-coach-hint")
	card.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Align(s.Center), s.Gap(6), s.Justify(s.SpaceBetween)).Children(func() {
			ui.Text(title).Style(s.FontSize(14), s.FontWeight(s.Bold), s.TextColor(pal.Text))
			if practice != nil && hint.Practice != "" {
				ui.Button("再练一句").OnClick(practice)
			}
		})
		coachText(hint.Focus, fs-1, pal.Text)
		coachText(hint.Next, fs-1, pal.TextSecondary)
		if hint.Frame != "" || len(hint.Chunks) > 0 {
			label := "参考句型"
			if hint.Frame == "" {
				label = "常用搭配"
			}
			coachDetails(label, false, func() {
				if hint.Frame != "" {
					coachText(hint.Frame, fs, pal.Text)
				}
				for _, phrase := range hint.Chunks {
					coachText(phrase, fs-2, pal.TextSecondary)
				}
			}).Key("w-coach-frame")
		}
		if hint.Example != "" {
			coachDetails("修改示例", false, func() {
				coachText(hint.Example, fs, pal.Text)
			}).Key("w-coach-example")
		}
	})
	if reveal {
		card.ScrollIntoView(ui.ScrollIntoViewOptions{NearestContainer: true})
	}
}
