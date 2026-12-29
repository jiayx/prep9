package app

import (
	"fmt"
	"strings"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/jiayx/prep9/internal/coach"
)

func (p *coachPanel) viewGuided(pal ExamPalette, fs float32, e *coachEntry, excerpt func() string, ask coach.AskFunc) {
	c := e.course.Get()
	available := c != nil && c.band == p.target.Peek()
	if p.question != "" || p.viewChart != nil {
		label := "查看原题"
		if p.figures != nil || p.tables != "" {
			label = "查看原题和图表"
		}
		coachDetails(label, false, func() {
			writingQuestionBlock(8, func(columns writingTableColumns) {
				coachText(p.question, fs-1, pal.Text)
				if p.viewChart != nil {
					p.viewChart(pal, fs, columns)
				}
			})
		})
	}
	if !e.configuring.Get() && available {
		p.viewCourse(pal, fs, c, e, excerpt, ask)
		return
	}
	title, paragraphs := "四段提纲", p.outline.Paragraphs
	if available {
		title, paragraphs = "当前提纲", c.lesson.Paragraphs
	}
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Wrap(true), s.Justify(s.SpaceBetween), s.Gap(6)).Children(func() {
		ui.Text(title).Style(s.FontSize(fs), s.FontWeight(s.Bold), s.TextColor(pal.Text))
		ui.Text(string(p.outline.Topic)+" · 点选段落看开头").Style(s.FontSize(13), s.TextColor(pal.TextSecondary))
	})
	ui.Dynamic(func() {
		active := e.startRole.Get()
		if active == "" {
			active = paragraphs[0].Role
			if available {
				active = paragraphs[c.index.Peek()].Role
			}
		}
		viewParagraphs(pal, fs, paragraphs, active, func(i int) {
			if active == paragraphs[i].Role {
				return
			}
			if e.cancel == nil {
				e.resetRequest()
			}
			e.startRole.Set(paragraphs[i].Role)
		})
		p.viewArgumentLink(pal, fs, p.currentArguments(), active)
		openings := p.outline.Openings(active, p.target.Peek())
		ui.Column().Style(s.Width(s.Fill), s.Gap(5)).Children(func() {
			coachText(openings.Tip, fs-2, pal.TextSecondary)
			openingText(openings.Choices[0].Frame, fs, pal.Text)
			coachDetails("看例句和其他开头", false, func() { viewOpeningExamples(pal, fs, openings, true) })
		})
	})
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Wrap(true), s.Justify(s.SpaceBetween), s.Gap(6)).Children(func() {
		ui.Text("你的想法或难点").Style(s.FontSize(fs-1), s.FontWeight(s.Bold), s.TextColor(pal.Text))
		if available {
			ui.Button("返回练习").OnClick(func() { e.resetRequest(); e.startRole.Set(""); e.configuring.Set(false) })
		} else {
			ui.Text("选填").Style(s.FontSize(13), s.TextColor(pal.TextMuted))
		}
	})
	placeholder := "比如，我有一个观点，但不知道怎么解释。"
	if p.task == 1 {
		placeholder = "比如，我不知道怎么分组，想练习描述变化。"
	}
	ui.TextArea(&e.text).Placeholder(placeholder).Lines(2, 4).Label("练习要求").Key("w-coach-request").
		Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(60), s.FontSize(fs-1), s.Background(pal.InputBg), s.TextColor(pal.Text)).OnChange(e.resetRequest)
	if c != nil {
		coachText("上次练习　"+c.focus(), 13, pal.TextSecondary)
	}
	if example := p.outline.Example; example != nil {
		coachDetails("看看范文怎么分段", false, func() {
			coachText(example.Source, 13, pal.TextSecondary)
			for i, focus := range example.Focus {
				paragraphLine(pal, fs, p.outline.Paragraphs[i].Role, focus, false)
			}
			if example.URL != "" {
				ui.Button("查看 IDP 原文").OnClick(func() { ui.Current().OpenURL(example.URL) })
			}
		})
	}
}

// Keep generation and the attachment choice accessible while reading longer
// examples or inspecting a chart, including in a short split pane.
func (p *coachPanel) viewGuidedActions(pal ExamPalette, e *coachEntry, ask coach.AskFunc) {
	c := e.course.Get()
	if c != nil && c.band == p.target.Peek() && !e.configuring.Get() {
		return
	}
	ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Gap(6), s.Padding(12, 24, 16, 24),
		s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border), s.Background(pal.Surface)).Children(func() {
		ui.Dynamic(func() {
			e.changed.Get()
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Wrap(true), s.Gap(8)).Children(func() {
				switch {
				case e.cancel != nil:
					ui.Button("取消").Key("w-lesson-cancel").OnClick(e.stop)
					ui.Text("正在按题目准备每段的练习…").Style(s.FontSize(13), s.TextColor(pal.TextSecondary))
				case ask != nil:
					label := "生成分段练习"
					if c != nil {
						label = "重新生成练习"
					}
					ui.PrimaryButton(label).Key("w-lesson-generate").OnClick(func() { p.request(e, ask, p.exercise()) })
					ui.Button("复制提问").Key("w-coach-copy").OnClick(p.copyPrompt)
				default:
					ui.PrimaryButton("复制练习要求").Key("w-lesson-copy").OnClick(p.copyPrompt)
				}
				ui.Box().Style(s.Grow(1))
				p.visualToggle(pal, e, e.resetRequest)
			})
			if e.cancel == nil && !e.copied {
				ui.Dynamic(func() {
					note := "Codex 会收到题目、目标分和你的要求，不会收到正文。"
					if ask == nil {
						note = "复制后粘贴到 Codex 或其他 AI，按这道题逐段练习。"
						if e.visual.Get() && p.figures != nil {
							note = "复制后粘贴到 Codex 或其他 AI，并附上原图。"
						}
					} else if e.visual.Get() {
						note = "Codex 会收到题目、图表、目标分和你的要求，不会收到正文。"
					}
					coachText(note, 13, pal.TextMuted)
				})
			}
			if e.problem != "" {
				coachText(e.problem, 13, pal.AlertRed)
			} else if e.copied {
				p.copiedNote(pal, e)
			}
		})

	})
}

func openingText(text string, fs float32, color s.Color) {
	coachText(text, fs, color).Selectable()
}

// The first pattern is already visible before generation. Once practising,
// keep the same examples accessible alongside the question-specific hints.
func viewOpeningExamples(pal ExamPalette, fs float32, options coach.Openings, firstShown bool) {
	if !firstShown {
		coachText(options.Tip, fs-2, pal.TextSecondary)
	}
	for i, option := range options.Choices {
		ui.Column().Style(s.Width(s.Fill), s.Gap(4), s.Padding(6, 0)).Children(func() {
			ui.Text(option.Use).Style(s.Width(s.Fill), s.FontSize(fs-2), s.FontWeight(s.Bold), s.TextColor(pal.ActiveBlue))
			if !firstShown || i > 0 {
				openingText(option.Frame, fs-1, pal.Text)
			}
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Start), s.Gap(8)).Children(func() {
				ui.Text("例").Style(s.FontSize(fs-2), s.LineHeight(1.5), s.TextColor(pal.TextMuted), s.NoShrink(true))
				ui.Text(option.Example).Style(s.Grow(1), s.MinWidth(0), s.FontSize(fs-1), s.LineHeight(1.45), s.TextColor(pal.TextSecondary)).Selectable()
			})
		})
	}
	coachText("例句为自拟，写作时换成自己的观点或原图信息。", 12, pal.TextMuted)
}

func paragraphLine(pal ExamPalette, fs float32, role, focus string, active bool) {
	fg := pal.TextSecondary
	if active {
		fg = pal.ActiveBlue
	}
	size := min(fs-1, 16)
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Start), s.Gap(10), s.Padding(4, 8)).Children(func() {
		ui.Text(role).Style(s.Width(6.6*size), s.NoShrink(true), s.FontSize(size), s.LineHeight(1.4), s.FontWeight(s.Bold), s.TextColor(fg))
		ui.Text(focus).Style(s.Grow(1), s.MinWidth(0), s.FontSize(fs-1), s.LineHeight(1.4), s.TextColor(pal.Text))
	})
}

// Keep the task's entire structure visible. Selecting a row never starts an
// AI request or changes which part of the essay is being edited.
func viewParagraphs(pal ExamPalette, fs float32, paragraphs []coach.Paragraph, selected string, choose func(int)) {
	coachBox(pal).Style(s.Padding(6), s.Gap(1)).Children(func() {
		for i, para := range paragraphs {
			active := selected == para.Role
			row := ui.ButtonBase().Label(para.Role).Key(fmt.Sprintf("w-coach-para-%d", i)).
				Style(s.Width(s.Fill), s.Radius(5), s.Cursor(s.CursorPointer)).
				OnClick(func() { choose(i) })
			if active {
				row.Style(s.Background(pal.SelectedRowBg))
			} else {
				row.Style(s.Hover(s.Background(pal.Border)))
			}
			row.Children(func() { paragraphLine(pal, fs, para.Role, para.Focus, active) })
		}
	})
}

func (p *coachPanel) viewCourse(pal ExamPalette, fs float32, c *writingCourse, owner *coachEntry, excerpt func() string, ask coach.AskFunc) {
	l := c.lesson
	configure := func() { owner.stop(); owner.configuring.Set(true) }
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
		ui.Text(l.Title).Style(s.FontSize(fs), s.Grow(1), s.MinWidth(0), s.FontWeight(s.Bold), s.TextColor(pal.Text))
		ui.Button("调整练习").Style(s.NoShrink(true)).OnClick(configure)
	})
	ui.Dynamic(func() {
		i := c.index.Get()
		para := l.Paragraphs[i]
		viewParagraphs(pal, fs, l.Paragraphs, para.Role, func(next int) { c.index.Set(next) })
		if l.ThirdReason != "" {
			coachText(l.ThirdReason, 13, pal.TextSecondary)
		}
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6), s.Wrap(true)).Children(func() {
			ui.Textf("%d / %d　%s", i+1, len(l.Paragraphs), para.Role).Style(s.FontSize(14), s.FontWeight(s.Bold), s.TextColor(pal.ActiveBlue))
			ui.Box().Style(s.Grow(1))
			if i > 0 {
				ui.Button("上一段").OnClick(func() { c.index.Set(i - 1) })
			}
			if i+1 < len(l.Paragraphs) {
				ui.Button("下一段").OnClick(func() { c.index.Set(i + 1) })
			}
		})
		coachText(para.Task, fs-1, pal.Text)
		p.viewArgumentLink(pal, fs, c.arguments, para.Role)
		coachDetails("这段怎么开头", false, func() {
			viewOpeningExamples(pal, fs, p.outline.Openings(para.Role, c.band), false)
		})
		coachDetails("参考句型和常用动词", false, func() {
			coachText(para.Frame, fs, pal.Text)
			for _, v := range para.Verbs {
				coachText(v, fs-2, pal.TextSecondary)
			}
			coachDetails("看其他话题的例句", false, func() { coachText(para.Example, fs, pal.Text) })
		})
		p.viewAttempt(pal, fs, &c.attempts[i], ask, para, excerpt)
	})
}

// Check only this attempt. The essay, unrelated paragraphs and sample answers
// are never sent. A fresh checkbox controls attaching a chart to this review.
func (p *coachPanel) viewAttempt(pal ExamPalette, fs float32, e *coachEntry, ask coach.AskFunc, para coach.Paragraph, excerpt func() string) {
	label, action, title := "换题练习", "检查新句", "新句反馈"
	placeholder := "试着写一句英文，不计入正文。"
	guided := para.Role != ""
	if guided {
		label, action, title = "本段试写", "检查这段", "本段反馈"
		placeholder = "先写一句中文想法或英文试写，不计入正文。"
	}
	field := ui.TextArea(&e.text).Placeholder(placeholder).Lines(2, 6).Label(label)
	var actions ui.Element
	field.Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(60), s.FontSize(fs-1), s.Background(pal.InputBg), s.TextColor(pal.Text)).OnChange(e.clear).OnFocus(func(focused bool) {
		if focused {
			actions.ScrollIntoView(ui.ScrollIntoViewOptions{NearestContainer: true})
		}
	})
	ui.Dynamic(func() {
		e.changed.Get()
		actions = ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Wrap(true), s.Align(s.Center))
		actions.Children(func() {
			if e.cancel != nil {
				ui.Button("取消").OnClick(e.stop)
				ui.Text("正在检查…").Style(s.FontSize(13), s.TextColor(pal.TextSecondary))
			} else {
				ui.PrimaryButton(action).OnClick(func() {
					x := coach.Exercise{Task: p.task, Mode: coach.Review, Band: p.target.Peek(), Text: strings.TrimSpace(e.text.Peek()), Intent: para.Task}
					if guided {
						x.Section, x.Skill, x.Question, x.Topic = para.Role, para.Focus, p.question, p.outline.Topic
						if e.visual.Peek() {
							x.Figures, x.Tables = p.figures, p.tables
						}
					}
					p.request(e, ask, x)
				})
				if guided {
					ui.Button("从正文选取").KeepFocus().Tooltip("没有选中文字时，取光标所在的一句").OnClick(func() {
						if text := excerpt(); text != "" {
							if text != e.text.Peek() {
								e.clear()
								e.text.Set(text)
							}
						} else {
							e.problem = "请先在右侧正文里选一段，或把光标放进一句话。"
							e.changed.Notify()
						}
					})
					p.visualToggle(pal, e, e.clear)
				} else {
					ui.Text("只发送目标分、练习题和你的句子").Style(s.Grow(1), s.MinWidth(0), s.FontSize(12), s.TextColor(pal.TextMuted))
				}
			}
			ui.Box().Style(s.Grow(1))
			ui.Text(func() string { return fmt.Sprintf("%d / %d", utf8.RuneCountInString(e.text.Get()), coach.MaxText) }).Style(s.NoShrink(true), s.FontSize(12), s.TextColor(pal.TextMuted))
		})
		if guided && e.cancel == nil {
			note := "只发送目标分、题干、本段任务和试写。"
			if e.visual.Get() {
				note = "只发送目标分、题干、图表、本段任务和试写。"
			}
			coachText(note, 12, pal.TextMuted)
		}
		if e.problem != "" {
			coachText(e.problem, 13, pal.AlertRed)
		}
		if e.hint.Focus != "" {
			viewCoachHint(pal, fs, title, e.hint, true, nil)
		}
	})
}
