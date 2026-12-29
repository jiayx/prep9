package app

import (
	"fmt"
	"strings"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/jiayx/prep9/internal/coach"
)

func (p *coachPanel) viewArgumentLink(pal ExamPalette, fs float32, practice *argumentPractice, role string) {
	if practice == nil {
		return
	}
	if role == "Introduction" {
		coachText("审题　"+practice.reading, fs-2, pal.TextSecondary)
		return
	}
	index := practice.index.Peek()
	tip := "先用中文把理由讲清楚，再试着写成英文。"
	if role != "" {
		for i, body := range practice.choices {
			if body.Role == role {
				index = i
			}
		}
		if practice.choices[index].Role != role {
			return
		}
		tip = practice.choices[index].Focus
	}
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
		ui.Dynamic(func() {
			owner := &p.entries[coach.Guided]
			owner.changed.Get()
			ui.Button("练习论证").Key("w-reason-open").Style(s.NoShrink(true)).Disabled(owner.cancel != nil).OnClick(func() {
				p.beginArguments(practice, index)
			})
		})
		ui.Text(tip).Style(s.Grow(1), s.MinWidth(0), s.FontSize(fs-2), s.LineHeight(1.4), s.TextColor(pal.TextSecondary))
	})
}

func (p *coachPanel) viewArguments(pal ExamPalette, fs float32, practice *argumentPractice, ask coach.AskFunc) {
	if practice.browsing.Get() {
		p.viewChains(pal, fs, practice)
		return
	}
	i, away := practice.index.Get(), practice.alternate.Get() != nil
	trial := practice.current()
	english := trial.writing.Get()
	back := "返回提纲"
	if coach.Mode(p.mode.Peek()) == coach.Develop {
		back = "返回展开思路"
	}
	if away {
		back = "返回原题"
	}
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Padding(12, 24, 0, 24), s.Gap(6), s.Wrap(true), s.NoShrink(true)).Children(func() {
		ui.Button(back).Key("w-reason-back").OnClick(func() {
			if away {
				trial.stop()
				practice.alternate.Set(nil)
				return
			}
			p.leaveArguments()
		})
		ui.Box().Style(s.Grow(1))
		ui.Button("12 组逻辑链").Key("w-reason-library").OnClick(func() {
			practice.stop()
			practice.browsing.Set(true)
		})
		if !away {
			ui.Button("换题再练").Key("w-reason-other").OnClick(func() {
				practice.practise(p.another(trial.Argument))
			})
		}
	})
	key := fmt.Sprintf("w-argument-%d-%t-%t", i, away, english)
	ui.ScrollView().Key(key).Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Padding(12, 24, 24, 24)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
			if away {
				ui.Text(trial.Source).Style(s.FontSize(14), s.TextColor(pal.ActiveBlue), s.FontWeight(s.Bold))
				coachText(trial.Question, fs-1, pal.Text).Selectable()
			} else {
				coachDetails("查看原题", false, func() { coachText(p.question, fs-1, pal.Text).Selectable() })
			}
			coachText("审题　"+trial.Reading, fs-2, pal.TextSecondary)
			if !away {
				viewParagraphs(pal, fs, practice.choices, trial.Role, func(next int) {
					if next != i {
						p.chooseArgument(practice, next)
					}
				})
			} else {
				paragraphLine(pal, fs, trial.Role, trial.Argument.Given(), true)
			}
			var para *coach.Paragraph
			if c := p.entries[coach.Guided].course.Peek(); !away && c != nil && c.arguments == practice {
				para = &c.lesson.Paragraphs[i+1]
			}
			trial.viewArgumentTask(pal, fs, p.target.Peek(), english, para)
			p.viewArgumentInput(pal, fs, trial, ask, english)
		})
	})
}

// Browsing is optional. Choosing a different chain opens a separate question
// so it never replaces the recommendation or the drafts on this essay.
func (p *coachPanel) viewChains(pal ExamPalette, fs float32, practice *argumentPractice) {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Padding(12, 24, 0, 24), s.Gap(12), s.NoShrink(true)).Children(func() {
		ui.Button("返回练习").OnClick(func() { practice.browsing.Set(false) })
		ui.Text("12 组逻辑链").Style(s.FontWeight(s.Bold), s.FontSize(fs), s.TextColor(pal.Text))
	})
	ui.ScrollView().Key("w-reason-chains").Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Padding(12, 24, 24, 24)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
			coachText("点一组，换一道题练习。本题的思路和试写会保留。", fs-2, pal.TextSecondary)
			coachBox(pal).Style(s.Padding(6), s.Gap(3)).Children(func() {
				for index, chain := range coach.Chains() {
					active := chain == practice.current().Argument.Chain
					row := ui.ButtonBase().Label(string(chain)).Key(fmt.Sprintf("w-chain-%d", index)).
						Style(s.Width(s.Fill), s.Radius(5), s.Cursor(s.CursorPointer)).
						OnClick(func() { practice.practise(p.another(coach.Argument{Chain: chain})) })
					if active {
						row.Style(s.Background(pal.SelectedRowBg))
					} else {
						row.Style(s.Hover(s.Background(pal.Border)))
					}
					row.Children(func() { paragraphLine(pal, fs, string(chain), chain.Pattern().Path, active) })
				}
			})
		})
	})
}

func (t *argumentTrial) viewArgumentTask(pal ExamPalette, fs float32, band float64, english bool, para *coach.Paragraph) {
	a := t.Argument
	model := a.Chain.Pattern()
	title := "先用中文想一想"
	if english {
		title = "把思路写成英文"
	}
	ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Wrap(true), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
		ui.Text(title).Style(s.FontWeight(s.Bold), s.FontSize(fs), s.TextColor(pal.Text))
		ui.Text(string(a.Chain)).Style(s.FontSize(13), s.TextColor(pal.ActiveBlue), s.FontWeight(s.Bold))
	})
	if english {
		if idea := strings.TrimSpace(t.chinese.text.Peek()); idea != "" {
			coachText("我的思路　"+idea, fs-1, pal.Text)
		}
		coachText(coach.Priority(band), fs-2, pal.TextSecondary)
		openingText(a.English(band), fs, pal.Text)
		coachDetails("常用搭配和例句", false, func() {
			if para != nil {
				openingText(para.Frame, fs, pal.Text)
				for _, verb := range para.Verbs {
					openingText(verb, fs-1, pal.Text)
				}
				openingText(para.Example, fs-1, pal.TextSecondary)
				return
			}
			openingText(model.Frame, fs, pal.Text)
			for _, phrase := range model.Phrases {
				openingText(phrase, fs-1, pal.Text)
			}
			openingText(model.Example, fs-1, pal.TextSecondary)
		})
	} else {
		if start := a.Premise(); start != "" {
			coachText("起点　"+start, fs-1, pal.Text)
		}
		coachText(a.Ask(band), fs-1, pal.Text)
	}
	coachDetails("看参考思路", false, func() {
		coachText(model.Path, fs-2, pal.ActiveBlue)
		for i, step := range []string{a.Start, a.Bridge, a.Result} {
			paragraphLine(pal, fs, []string{"具体情况", "中间一步", "扣回题目"}[i], step, false)
		}
		if model.Check != t.Reading {
			coachText(model.Check, fs-2, pal.TextSecondary)
		}
		coachText("写正文时，先用一句话概括结论，再解释这个结果是怎么来的。", fs-2, pal.TextSecondary)
	})
}

func (p *coachPanel) viewArgumentInput(pal ExamPalette, fs float32, t *argumentTrial, ask coach.AskFunc, english bool) {
	entry, edit := &t.chinese, t.editChinese
	label, action, next := "中文思路", "检查思路", "写成英文"
	placeholder := "先写几个短句，用箭头连接也可以。"
	if english {
		entry, edit = &t.english, t.english.clear
		label, action, next = "英文试写", "检查英文", "回到中文"
		placeholder = "用自己的话写一两句英文，不计入正文。"
	}
	exercise := func() coach.Exercise { return t.exercise(p.question, p.target.Peek()) }
	var actions ui.Element
	ui.TextArea(&entry.text).Placeholder(placeholder).Lines(2, 5).Label(label).Key("w-argument-text-"+label).
		Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(60), s.FontSize(fs-1), s.Background(pal.InputBg), s.TextColor(pal.Text)).
		OnChange(edit).OnFocus(func(focused bool) {
		if focused {
			actions.ScrollIntoView(ui.ScrollIntoViewOptions{NearestContainer: true})
		}
	})
	if english && strings.TrimSpace(t.chinese.text.Peek()) != "" {
		ui.Checkbox(&entry.intent, "对照我的中文思路").OnChange(entry.clear)
	}
	ui.Dynamic(func() {
		entry.changed.Get()
		actions = ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.Wrap(true))
		actions.Children(func() {
			if entry.cancel != nil {
				ui.Button("取消").OnClick(entry.stop)
				ui.Text("正在检查…").Style(s.FontSize(13), s.TextColor(pal.TextSecondary))
				return
			}
			copyPrompt := func() { entry.copyExercise(exercise()) }
			if ask != nil {
				ui.PrimaryButton(action).OnClick(func() { p.request(entry, ask, exercise()) })
				ui.Button("复制提问").OnClick(copyPrompt)
			} else {
				ui.PrimaryButton("复制提问").OnClick(copyPrompt)
			}
			ui.Button(next).OnClick(func() { t.writing.Set(!english) })
			ui.Box().Style(s.Grow(1))
			ui.Text(func() string { return fmt.Sprintf("%d / %d", utf8.RuneCountInString(entry.text.Get()), coach.MaxText) }).
				Style(s.NoShrink(true), s.FontSize(12), s.TextColor(pal.TextMuted))
		})
		if entry.problem != "" {
			coachText(entry.problem, 13, pal.AlertRed)
		} else if entry.copied {
			coachText("提问已复制，粘贴到你常用的 AI 对话即可。", 13, pal.ActiveBlue)
		} else if entry.cancel == nil {
			note := "只发送当前题目、目标分、本段任务和试写。"
			if ask == nil {
				note = "复制当前题目、目标分、本段任务和试写，粘贴到你常用的 AI 对话中。"
			}
			if english && entry.intent.Get() {
				note += "已附上本段中文思路。"
			}
			coachText(note, 12, pal.TextMuted)
		}
		if entry.hint.Focus != "" {
			viewCoachHint(pal, fs, label+"反馈", entry.hint, true, nil)
		}
	})
}
