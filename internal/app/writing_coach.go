package app

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/jiayx/prep9/internal/coach"
	"github.com/jiayx/prep9/internal/pack"
)

// All coaching state belongs to the active practice, never to the answer sheet.
type writingCoach struct {
	tasks [2]*coachPanel
	ask   coach.AskFunc
}

func (w *writingCoach) reset() {
	for i, p := range w.tasks {
		if p != nil {
			p.stop()
			w.tasks[i] = nil
		}
	}
}

type coachPanel struct {
	task           int
	question       string
	outline        coach.Outline
	viewChart      func(ExamPalette, float32, writingTableColumns)
	tables         string
	figures        *coach.Figures
	target         *ui.Signal[float64]
	setTarget      func(float64)
	questionScroll *ui.ScrollState
	open           ui.Signal[bool]
	mode           ui.Signal[int]
	entries        [coach.Review + 1]coachEntry
	arguments      *argumentPractice
	training       ui.Signal[*argumentPractice]
	another        func(coach.Argument) coach.Transfer
}

type coachEntry struct {
	text             ui.Signal[string]
	question, intent ui.Signal[bool]
	visual           *ui.Signal[bool]
	changed          ui.Signal[struct{}]
	cancel           context.CancelFunc
	hint             coach.Hint
	problem          string
	copied           bool
	practicing       ui.Signal[bool]
	extra            *coachEntry
	course           ui.Signal[*writingCourse]
	configuring      ui.Signal[bool]
	startRole        ui.Signal[string]
}

type writingCourse struct {
	lesson    *coach.Lesson
	band      float64
	index     ui.Signal[int]
	attempts  []coachEntry
	drafts    map[string]string
	arguments *argumentPractice
}

// Keep a trial with its paragraph even when adding or removing Body 3.
// Feedback depends on the old instructions and is intentionally not copied.
func newCourse(lesson *coach.Lesson, band float64, prev *writingCourse, selected string) *writingCourse {
	c := &writingCourse{lesson: lesson, band: band, attempts: make([]coachEntry, len(lesson.Paragraphs))}
	if prev == nil {
		c.drafts = make(map[string]string)
	} else {
		c.drafts = prev.drafts
		for j, old := range prev.lesson.Paragraphs {
			c.drafts[old.Role] = prev.attempts[j].text.Peek()
		}
		if selected == "" {
			selected = prev.lesson.Paragraphs[prev.index.Peek()].Role
		}
	}
	for i, para := range lesson.Paragraphs {
		c.attempts[i].visual = ui.NewSignal(false)
		c.attempts[i].text.Set(c.drafts[para.Role])
		if para.Role == selected {
			c.index.Set(i)
		}
	}
	return c
}

// Only carry visible, short skill labels into the next plan. The previous
// attempts and the full feedback are not part of the generation request.
func (c *writingCourse) focus() string {
	var topics []string
	passed := 0
	for i := range c.attempts {
		e := &c.attempts[i]
		point := strings.TrimSpace(e.hint.Practice)
		if e.hint.Focus != "" && point == "" && e.hint.Example == "" {
			passed++
		}
		if point != "" && utf8.RuneCountInString(point) <= 24 && !strings.ContainsAny(point, "\r\n") &&
			!strings.Contains(e.text.Peek(), point) && !slices.Contains(topics, point) {
			topics = append(topics, point)
		}
	}
	if len(topics) > 0 {
		return c.lesson.Title + "　需巩固 " + strings.Join(topics, "、")
	}
	if passed == len(c.attempts) {
		return c.lesson.Title + "　各段都已练过"
	}
	return c.lesson.Title
}

func (a *App) practiceCoach() *coachPanel {
	if a.ExamMode != "single" || a.ActiveSection != "writing" || a.ActiveTest == nil || a.ActivePart < 1 || a.ActivePart > 2 {
		return nil
	}
	w := &a.writingCoach
	slot := &w.tasks[a.ActivePart-1]
	if *slot == nil {
		if w.ask == nil {
			w.ask = coach.LocalCodex()
		}
		// Only use the visible question and its figures. The pack's sample
		// answers, the editor and practice history stay outside the request.
		task := a.ActiveTest.Writing
		p := &coachPanel{
			task:           a.ActivePart,
			questionScroll: ui.NewScrollState(),
			target:         ui.NewSignal(coach.Target(a.State.Settings.WritingTarget)),
			setTarget:      a.setWritingTarget,
		}
		p.question = strings.TrimSpace(task.Task2.Prompt + "\n" + task.Task2.Instruction)
		kind := ""
		if a.ActivePart == 1 {
			p.question = strings.TrimSpace(task.Task1.Title + "\n" + task.Task1.Instruction)
			visual := task.Task1.Visual
			kind = visual.Kind
			p.viewChart = func(pal ExamPalette, fs float32, columns writingTableColumns) {
				a.viewWritingVisual(pal, fs, visual, columns)
			}
			p.tables = writingTables(visual.Tables)
			urls := collectImageURLs(visual.ImageURL, visual.ImageURLs)
			if len(urls) > 0 {
				mgr, id := a.Packs, a.ActiveTest.ID
				p.figures = &coach.Figures{Count: len(urls), Read: func(i int) ([]byte, error) {
					return mgr.ReadAssetBytes(id, urls[i])
				}}
			}
		}
		for i := range p.entries {
			p.entries[i].visual = ui.NewSignal(i == int(coach.Guided) && (p.tables != "" || p.figures != nil))
		}
		p.outline = coach.OutlineFor(p.task, a.ActiveTest.ID, kind, p.question)
		if p.task == 2 {
			p.arguments = newArgumentPractice(p.outline.Reasoning, nil)
			p.another = a.anotherWritingQuestion
		}
		*slot = p
	}
	return *slot
}

func writingTables(tables []pack.VisualTable) string {
	var b strings.Builder
	for _, table := range tables {
		fmt.Fprintln(&b, table.Title)
		fmt.Fprintln(&b, strings.Join(table.Headers, " | "))
		for _, row := range table.Rows {
			fmt.Fprintln(&b, strings.Join(row, " | "))
		}
	}
	return strings.TrimSpace(b.String())
}

func (a *App) setWritingTarget(band float64) {
	target := coach.Target(band)
	a.State.Settings.WritingTarget = target
	for _, p := range a.writingCoach.tasks {
		if p == nil || p.target.Peek() == target {
			continue
		}
		if p.training.Peek() != p.arguments {
			p.leaveArguments()
		}
		p.arguments.resetFeedback()
		for i := range p.entries {
			e := &p.entries[i]
			if c := e.course.Peek(); c != nil {
				e.startRole.Set("")
				e.resetRequest()
			} else {
				e.clear()
			}
		}
		p.target.Set(target)
	}
	if err := a.State.Save(); err != nil {
		a.ShowToast("Could not save the writing target", true)
	}
}

// Preserve the current course while the learner adjusts a request. It is
// replaced only after the next lesson arrives successfully.
func (e *coachEntry) resetRequest() {
	e.stop()
	if e.problem != "" || e.copied {
		e.problem = ""
		e.copied = false
		e.changed.Notify()
	}
}

func (p *coachPanel) stop() {
	p.arguments.stop()
	for i := range p.entries {
		p.entries[i].stop()
	}
}

func (p *coachPanel) exercise() coach.Exercise {
	mode := coach.Mode(p.mode.Peek())
	e := &p.entries[mode]
	input := coach.Exercise{Task: p.task, Mode: mode, Band: p.target.Peek(), Text: strings.TrimSpace(e.text.Peek())}
	if mode == coach.Guided {
		input.Section = e.startRole.Peek()
	}
	if mode == coach.Guided || e.question.Peek() {
		input.Question = p.question
		input.Topic = p.outline.Topic
	}
	if e.visual.Peek() {
		input.Tables = p.tables
		input.Figures = p.figures
		input.Topic = p.outline.Topic
	}
	if c := e.course.Peek(); c != nil {
		input.Skill = c.focus()
	}
	if mode == coach.Review && e.intent.Peek() {
		input.Intent = strings.TrimSpace(p.entries[coach.Sentence].text.Peek())
	}
	return input
}

// Previewing or editing text never starts a model request.
func (p *coachPanel) preview(mode coach.Mode, text string) {
	p.leaveArguments()
	p.open.Set(true)
	p.mode.Set(int(mode))
	e := &p.entries[mode]
	e.practicing.Set(false)
	if text == "" {
		e.resetRequest()
		e.problem = "请在正文里点进一句话，或直接在这里输入。"
		if e.text.Peek() != "" {
			e.problem = "没有取到正文中的句子，已保留练习框里的内容。"
		}
		e.changed.Notify()
		return
	}
	if e.text.Peek() != text {
		e.text.Set(text)
		p.edited(mode)
	}
}

func (p *coachPanel) edited(mode coach.Mode) {
	p.entries[mode].clear()
	// A changed idea needs fresh consent before sending it with the trial.
	if review := &p.entries[coach.Review]; mode == coach.Sentence && review.intent.Peek() {
		review.intent.Set(false)
		review.clear()
	}
}

func (e *coachEntry) stop() {
	if c := e.course.Peek(); c != nil {
		c.arguments.stop()
		for i := range c.attempts {
			c.attempts[i].stop()
		}
	}
	if e.extra != nil {
		e.extra.stop()
	}
	if e.cancel != nil {
		e.cancel()
		e.cancel = nil
		e.changed.Notify()
	}
}

func (e *coachEntry) clear() {
	e.stop()
	e.practicing.Set(false)
	e.extra = nil
	if e.hint.Focus != "" || e.problem != "" || e.copied || e.course.Peek() != nil {
		e.hint = coach.Hint{}
		e.course.Set(nil)
		e.problem = ""
		e.copied = false
		e.changed.Notify()
	}
}

func (p *coachPanel) copyPrompt() {
	input := p.exercise()
	p.entries[input.Mode].copyExercise(input)
}

func (e *coachEntry) copyExercise(input coach.Exercise) {
	if err := input.Validate(); err != nil {
		e.problem = err.Error()
	} else {
		ui.Current().WriteClipboard(input.Prompt())
		e.problem = ""
		e.copied = true
	}
	e.changed.Notify()
}

func (p *coachPanel) request(e *coachEntry, ask coach.AskFunc, input coach.Exercise) {
	if input.Mode == coach.Guided {
		// Keep the last set and the learner's attempts if regeneration fails.
		e.stop()
		e.problem = ""
		e.copied = false
	} else {
		e.clear()
	}
	if err := input.Validate(); err != nil {
		e.problem = err.Error()
		e.changed.Notify()
		return
	}
	view := ui.Current()
	ctx, cancel := context.WithCancel(context.Background())
	e.cancel = cancel
	e.changed.Notify()
	go func() {
		hint, err := ask(ctx, input)
		if ctx.Err() != nil {
			return
		}
		view.Post(func() {
			// Navigation, cancellation and edits invalidate even a queued reply.
			if ctx.Err() != nil {
				return
			}
			cancel()
			e.cancel = nil
			switch {
			case errors.Is(err, context.DeadlineExceeded):
				e.problem = "等待超时。可以重试，或复制提问到 Codex。"
			case err != nil:
				e.problem = err.Error()
			case hint.Lesson != nil:
				course := newCourse(hint.Lesson, input.Band, e.course.Peek(), e.startRole.Peek())
				course.arguments = newArgumentPractice(hint.Lesson.Reasoning, p.arguments)
				e.startRole.Set("")
				e.course.Set(course)
				e.configuring.Set(false)
			default:
				e.hint = hint
			}
			e.changed.Notify()
		})
	}()
}
