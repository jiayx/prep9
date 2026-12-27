package app

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/jiayx/prep9/internal/pack"
	"github.com/jiayx/prep9/internal/state"
)

// A drop belongs to its question group even when several pools are visible.
type headingChoice struct {
	group *pack.QuestionGroup
	key   string
	from  int
}

// isHeadingDragGroup reports whether a Reading question group is a Paragraph-Heading drag-and-drop group.
func isHeadingDragGroup(g *pack.QuestionGroup, passage *pack.ReadingPassage) bool {
	if g == nil || passage == nil || g.ReferenceBox == nil || len(g.ReferenceBox.Items) == 0 || len(g.Questions) == 0 {
		return false
	}
	paraLabels := map[string]bool{}
	for _, p := range passage.Paragraphs {
		if l := strings.TrimSpace(p.Label); l != "" {
			paraLabels[strings.ToUpper(l)] = true
		}
	}
	if len(paraLabels) == 0 {
		return false
	}
	matched := 0
	for _, q := range g.Questions {
		if q.Type != "match" {
			return false
		}
		if lbl := extractParagraphLabel(q.Prompt); lbl != "" && paraLabels[lbl] {
			matched++
		}
	}
	return matched >= 2 && matched == len(g.Questions)
}

func extractParagraphLabel(prompt string) string {
	p := strings.TrimSpace(prompt)
	if !strings.HasPrefix(strings.ToLower(p), "paragraph ") {
		return ""
	}
	rest := strings.TrimSpace(p[len("paragraph "):])
	if len(rest) == 1 && rest[0] >= 'A' && rest[0] <= 'Z' {
		return rest
	}
	if len(rest) == 1 && rest[0] >= 'a' && rest[0] <= 'z' {
		return strings.ToUpper(rest)
	}
	return ""
}

// headingDropSlot pairs a passage paragraph label with its heading question & group.
type headingDropSlot struct {
	Group    *pack.QuestionGroup
	Question *pack.ExamQuestion
}

func findHeadingDropSlots(passage *pack.ReadingPassage) map[string]headingDropSlot {
	slots := map[string]headingDropSlot{}
	for gi := range passage.Groups {
		g := &passage.Groups[gi]
		if !isHeadingDragGroup(g, passage) {
			continue
		}
		for qi := range g.Questions {
			q := &g.Questions[qi]
			if lbl := extractParagraphLabel(q.Prompt); lbl != "" {
				slots[lbl] = headingDropSlot{Group: g, Question: q}
			}
		}
	}
	return slots
}

func headingLabelForKey(g *pack.QuestionGroup, key string) string {
	if g == nil || g.ReferenceBox == nil {
		return key
	}
	for _, it := range g.ReferenceBox.Items {
		if it.Key == key {
			return fmt.Sprintf("%s. %s", it.Key, it.Text)
		}
	}
	return key
}

// assignHeadingAnswer assigns key to qNum, clearing any prior question using the same key when !g.AllowReuse.
func (a *App) assignHeadingAnswer(g *pack.QuestionGroup, qNum int, key string, fromQNum int, answers map[int]string, att *state.Attempt) {
	if att == nil || g == nil || answers == nil {
		return
	}
	if fromQNum > 0 && fromQNum != qNum {
		delete(answers, fromQNum)
	}
	if key != "" && !g.AllowReuse {
		for _, q := range g.Questions {
			if q.Number != qNum && answers[q.Number] == key {
				delete(answers, q.Number)
			}
		}
	}
	if key == "" {
		delete(answers, qNum)
	} else {
		answers[qNum] = key
	}
	a.ActiveQuestion = qNum
	a.saveAttempt(att)
}

// viewParagraphHeadingDropzone renders the Official Inspera numbered drop box directly above a passage paragraph.
func (a *App) viewParagraphHeadingDropzone(pal ExamPalette, fs float32, slot headingDropSlot, att *state.Attempt) {

	q := slot.Question
	g := slot.Group
	curKey := strings.TrimSpace(att.ReadingAnswers[q.Number])
	isActive := a.ActiveQuestion == q.Number

	dzKey := fmt.Sprintf("hdz-%s-q%d", g.ID, q.Number)
	bdr := pal.BorderStrong
	bg := pal.SurfaceAlt
	if isActive {
		bdr = pal.ActiveBlue
	}
	if curKey != "" {
		bg = pal.SelectedRowBg
		bdr = pal.ActiveBlue
	}

	dz := ui.Row().Key(dzKey).Style(s.Width(s.Fill), s.MinHeight(38), s.Padding(6, 10), s.Radius(4), s.Background(bg), s.BorderWidth(1.5), s.BorderColor(bdr), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8))

	a.headingTarget(dz, pal, g, q.Number, curKey, att.ReadingAnswers, att)
	dz.Children(func() {
		ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Gap(8)).Children(func() {
			// Official Inspera question number box
			ui.Box().Style(s.MinWidth(24), s.Height(24), s.Padding(0, 5), s.Radius(3), s.Background(pal.Surface), s.BorderWidth(1), s.BorderColor(pal.Border), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true)).Children(func() {
				ui.Textf("%d", q.Number).Style(s.FontSize(12.5), s.FontWeight(s.Bold), s.TextColor(pal.Text))
			})
			if curKey != "" {
				ui.Text(headingLabelForKey(g, curKey)).Style(s.FontSize(fs-1), s.FontWeight(s.Bold), s.TextColor(pal.SelectedRowFg), s.Grow(1), s.MinWidth(0))
			} else {
				hint := "Drop heading here"
				if isActive {
					hint = "Drop heading here (or click a heading on the right)"
				}
				ui.Text(hint).Style(s.FontSize(fs-1.5), s.TextColor(pal.TextMuted), s.Grow(1), s.MinWidth(0))
			}
		})

		if curKey != "" {
			clearBtn := ui.ButtonBase().Key(fmt.Sprintf("hdz-clr-%d", q.Number)).Style(s.Padding(2, 6), s.Radius(4), s.Cursor(s.CursorPointer), s.NoShrink(true))
			clearBtn.Style(s.Hover(s.Background(pal.Surface)))
			clearBtn.Children(func() {
				ui.Text("×").Style(s.FontSize(13), s.FontWeight(s.Bold), s.TextColor(pal.TextSecondary))
			})
			clearBtn.OnClick(func() {
				a.assignHeadingAnswer(g, q.Number, "", 0, att.ReadingAnswers, att)

			})
		}
	})

}

// MyGo handles the drag preview, hit testing, threshold and edge scrolling.
func (a *App) headingTarget(dz ui.Element, pal ExamPalette, group *pack.QuestionGroup, qn int, key string, answers map[int]string, att *state.Attempt) {
	over := ui.NewSignal(false)
	dz.Style(s.When(over, s.Background(pal.SelectedRowBg), s.BorderColor(pal.ActiveBlue))).
		OnClick(func() { a.focusQuestion(qn) }).
		OnDragOver(func(choice headingChoice, active bool) { over.Set(active && choice.group == group) }).
		OnDrop(func(choice headingChoice, _ ui.Point) {
			if choice.group == group {
				a.assignHeadingAnswer(group, qn, choice.key, choice.from, answers, att)
			}
		})
	if key == "" {
		dz.Style(s.Cursor(s.CursorPointer))
		return
	}
	dz.Style(s.Cursor(s.CursorGrab)).
		Drag(headingChoice{group: group, key: key, from: qn}).DragStartDistance(4).
		OnDragMissed(func(ui.Point) { a.assignHeadingAnswer(group, qn, "", 0, answers, att) })
}

// viewHeadingDragPool renders the Official Inspera draggable options pool (used for both List of Headings and Right-Pane Drag-Match).
func (a *App) viewHeadingDragPool(pal ExamPalette, fs float32, g *pack.QuestionGroup, answers map[int]string, att *state.Attempt) {

	usedKeys := map[string]int{}
	if !g.AllowReuse {
		for _, q := range g.Questions {
			if v := strings.TrimSpace(answers[q.Number]); v != "" {
				usedKeys[v] = q.Number
			}
		}
	}

	ui.Column().Key("hpool-"+g.ID).Style(s.Width(s.Fill), s.Padding(14, 16), s.Background(pal.SurfaceAlt), s.BorderWidth(1), s.BorderColor(pal.Border), s.Radius(6), s.Gap(8)).Children(func() {
		ui.Text(g.ReferenceBox.Title).Style(s.FontSize(fs-0.5), s.FontWeight(s.Bold), s.TextColor(pal.Text), s.Width(s.Fill))

		for _, it := range g.ReferenceBox.Items {
			itemKey := it.Key
			fullLabel := fmt.Sprintf("%s. %s", it.Key, it.Text)
			if usedQ, used := usedKeys[itemKey]; used {
				ui.Row().Key("hused-"+g.ID+"-"+itemKey).Style(s.Width(s.Fill), s.Padding(7, 10), s.Radius(4), s.BorderWidth(1), s.BorderColor(pal.Border), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8)).Children(func() {
					ui.Text(fullLabel).Style(s.FontSize(fs-1), s.TextColor(pal.TextMuted), s.Grow(1), s.MinWidth(0))
					ui.Textf("Q%d", usedQ).Style(s.FontSize(11), s.FontWeight(s.Bold), s.TextColor(pal.TextMuted), s.NoShrink(true))
				})
				continue
			}

			card := ui.Row().Key("hcard-"+g.ID+"-"+itemKey).Style(s.Width(s.Fill), s.Padding(9, 12), s.Radius(5), s.Background(pal.Surface), s.BorderWidth(1), s.BorderColor(pal.BorderStrong), s.Align(s.Center), s.Gap(8), s.Cursor(s.CursorGrab))
			card.Style(s.Hover(s.Background(pal.SelectedRowBg), s.BorderColor(pal.ActiveBlue)))
			card.Children(func() {
				ui.Text("⋮⋮").Style(s.FontSize(12), s.TextColor(pal.TextMuted), s.NoShrink(true))
				ui.Text(fullLabel).Style(s.FontSize(fs-1), s.TextColor(pal.Text), s.Grow(1), s.MinWidth(0))
			})

			card.Drag(headingChoice{group: g, key: itemKey}).DragStartDistance(4).OnClick(func() {
				// Click assigns to the focused question, or the first empty one.
				targetQ := 0
				for _, q := range g.Questions {
					if q.Number == a.ActiveQuestion {
						targetQ = q.Number
						break
					}
				}
				if targetQ == 0 {
					for _, q := range g.Questions {
						if strings.TrimSpace(answers[q.Number]) == "" {
							targetQ = q.Number
							break
						}
					}
				}
				if targetQ > 0 {
					a.assignHeadingAnswer(g, targetQ, itemKey, 0, answers, att)
				}
			})
		}
	})
}

// viewDragMatchGroup renders Official Inspera right-pane drag-and-drop matching (Features / Sentence Endings / Word Bank):
// each statement has a numbered dropzone box, followed by the draggable options pool below.
func (a *App) viewDragMatchGroup(pal ExamPalette, fs float32, prefix string, g *pack.QuestionGroup, answers map[int]string, att *state.Attempt) {

	ui.Column().Key("dmatch-"+g.ID).Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
		for qi := range g.Questions {
			q := &g.Questions[qi]
			curKey := strings.TrimSpace(answers[q.Number])
			isActive := a.ActiveQuestion == q.Number

			ui.Column().Key(fmt.Sprintf("dmq-%s-%d", g.ID, q.Number)).Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
				// Statement row
				lineH := fs * 1.8
				ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Start)).Children(func() {
					bdr := s.RGBA(0, 0, 0, 0)
					if isActive {
						bdr = pal.ActiveBlue
					}
					ui.Box().Key(fmt.Sprintf("dmqn-%d", q.Number)).Style(s.MinWidth(28), s.Height(lineH), s.Padding(0, 5), s.BorderWidth(1.5), s.BorderColor(bdr), s.Radius(2), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true), s.Cursor(s.CursorPointer)).Children(func() {
						ui.Textf("%d", q.Number).Style(s.FontSize(fs), s.FontWeight(s.Bold), s.TextColor(pal.Text))
					}).OnClick(func() {
						a.focusQuestion(q.Number)
					})
					a.viewAnnotatableTextStyled(pal, fs, pal.Text, false, fmt.Sprintf("%s-qp-%d", prefix, q.Number), q.Prompt, att)
				})

				// Inline dropzone slot right under the statement
				dzBdr := pal.BorderStrong
				dzBg := pal.SurfaceAlt
				if isActive {
					dzBdr = pal.ActiveBlue
				}
				if curKey != "" {
					dzBg = pal.SelectedRowBg
					dzBdr = pal.ActiveBlue
				}
				dz := ui.Row().Key(fmt.Sprintf("dmdz-%s-%d", g.ID, q.Number)).Style(s.Width(s.Fill), s.MinHeight(34), s.Padding(5, 10), s.Radius(4), s.Background(dzBg), s.BorderWidth(1.5), s.BorderColor(dzBdr), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8))
				a.headingTarget(dz, pal, g, q.Number, curKey, answers, att)
				dz.Children(func() {
					if curKey != "" {
						ui.Text(headingLabelForKey(g, curKey)).Style(s.FontSize(fs-1), s.FontWeight(s.Bold), s.TextColor(pal.SelectedRowFg), s.Grow(1), s.MinWidth(0))
						clr := ui.ButtonBase().Key(fmt.Sprintf("dmclr-%d", q.Number)).Style(s.Padding(2, 6), s.Radius(4), s.Cursor(s.CursorPointer), s.NoShrink(true))
						clr.Style(s.Hover(s.Background(pal.Surface)))
						clr.Children(func() {
							ui.Text("×").Style(s.FontSize(13), s.FontWeight(s.Bold), s.TextColor(pal.TextSecondary))
						})
						clr.OnClick(func() {
							a.assignHeadingAnswer(g, q.Number, "", 0, answers, att)

						})
					} else {
						ui.Text("Drop option here (or click below)").Style(s.FontSize(fs-1.5), s.TextColor(pal.TextMuted))
					}
				})
			})
		}

		// Draggable options pool right below the questions
		if g.ReferenceBox != nil && len(g.ReferenceBox.Items) > 0 {
			a.viewHeadingDragPool(pal, fs, g, answers, att)
		}
	})
}

// isRadioMatrixGroup reports whether g should render as the Official Inspera Radio Matrix Table
// (left column: numbered statements; right columns: A..J radio cells).
// Applies to explicit layout="matrix" groups AND Reading matching groups (Matching Information A-G,
// Matching Features A-E, Matching Sentence Endings A-I) where all questions share 2..10 short option keys.
func isRadioMatrixGroup(g *pack.QuestionGroup, section string) bool {
	if g == nil || len(g.Questions) == 0 {
		return false
	}
	if g.Layout == "matrix" {
		return len(g.Questions[0].Options) > 0
	}
	if section != "reading" || len(g.Questions) < 2 {
		return false
	}
	baseOpts := g.Questions[0].Options
	if len(baseOpts) < 2 || len(baseOpts) > 10 {
		return false
	}
	for _, opt := range baseOpts {
		if len(strings.TrimSpace(opt.Value)) > 4 {
			return false
		}
	}
	for _, q := range g.Questions {
		if q.Type != "match" || len(q.Options) != len(baseOpts) {
			return false
		}
		for i := range baseOpts {
			if q.Options[i].Value != baseOpts[i].Value {
				return false
			}
		}
	}
	return true
}

// viewMatrixQuestionGroup renders the Official Inspera Radio Matrix Table (e.g. Which paragraph A-J contains...):
// left column shows numbered statements, right columns show A..J radio cells.
func (a *App) viewMatrixQuestionGroup(pal ExamPalette, fs float32, prefix string, g *pack.QuestionGroup, answers map[int]string, att *state.Attempt) {
	if len(g.Questions) == 0 || len(g.Questions[0].Options) == 0 {
		return
	}
	cols := g.Questions[0].Options

	ui.Column().Key("mat-tbl-"+g.ID).Style(s.Width(s.Fill), s.BorderWidth(1), s.BorderColor(pal.Border), s.Radius(4)).Children(func() {
		// Header Row
		ui.Row().Style(s.Width(s.Fill), s.Background(pal.SurfaceAlt), s.BorderColor(pal.Border), s.Padding(8, 10), s.Align(s.Center), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			ui.Text("").Style(s.FontSize(fs-1.5), s.Grow(1), s.MinWidth(0))
			for _, col := range cols {
				ui.Box().Style(s.Width(32), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Text(col.Value).Style(s.FontSize(fs-1), s.FontWeight(s.Bold), s.TextColor(pal.Text))
				})
			}
		})

		// Question Rows
		for qi := range g.Questions {
			q := &g.Questions[qi]
			curVal := strings.TrimSpace(answers[q.Number])
			isActive := a.ActiveQuestion == q.Number
			rowBg := pal.Surface
			if qi%2 == 1 {
				rowBg = pal.SurfaceAlt
			}
			ui.Row().Key(fmt.Sprintf("mat-row-%s-%d", g.ID, q.Number)).Style(s.Width(s.Fill), s.Background(rowBg), s.BorderColor(pal.Border), s.Padding(8, 10), s.Align(s.Center), s.BorderWidth(0, 0, 1, 0)).Children(func() {
				// Question number box (Inspera active blue border) + annotatable prompt
				ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(8), s.Align(s.Start), s.Padding(0, 8, 0, 0)).Children(func() {
					numBdr := s.RGBA(0, 0, 0, 0)
					if isActive {
						numBdr = pal.ActiveBlue
					}
					ui.Box().Key(fmt.Sprintf("mqnum-%d", q.Number)).Style(s.MinWidth(26), s.Height(fs*1.65), s.Padding(0, 4), s.BorderWidth(1.5), s.BorderColor(numBdr), s.Radius(2), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true), s.Cursor(s.CursorPointer)).Children(func() {
						ui.Textf("%d", q.Number).Style(s.FontSize(fs-1), s.FontWeight(s.Bold), s.TextColor(pal.Text))
					}).OnClick(func() {
						a.focusQuestion(q.Number)
					})
					a.viewAnnotatableTextStyled(pal, fs-1, pal.Text, false, fmt.Sprintf("%s-mqp-%d", prefix, q.Number), q.Prompt, att)
				})

				// Radio cells for each column A..J
				for _, col := range cols {
					colVal := col.Value
					selected := curVal == colVal
					cellBg := s.RGBA(0, 0, 0, 0)
					if selected {
						cellBg = pal.SelectedRowBg
					}
					cell := ui.Box().Key(fmt.Sprintf("mcell-%d-%s", q.Number, colVal)).Style(s.Width(32), s.Height(32), s.Radius(4), s.Background(cellBg), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true), s.Cursor(s.CursorPointer))
					if !selected {
						cell.Style(s.Hover(s.Background(pal.SelectedRowBg)))
					}
					cell.Children(func() {
						outerBdr := pal.BorderStrong
						if selected {
							outerBdr = pal.ActiveBlue
						}
						ui.Box().Style(s.Width(16), s.Height(16), s.Radius(999), s.BorderWidth(1.5), s.BorderColor(outerBdr), s.Background(pal.Surface), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
							if selected {
								ui.Box().Style(s.Width(8), s.Height(8), s.Radius(999), s.Background(pal.ActiveBlue))
							}
						})
					})
					cell.OnClick(func() {
						answers[q.Number] = colVal
						a.ActiveQuestion = q.Number
						a.saveAttempt(att)
					})
				}
			})
		}
	})
}
