package app

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/jiayx/prep9/internal/coach"
)

// Each body owns a pair of drafts. Changing the example or the language
// leaves the other side intact and never writes to a timed response.
type argumentPractice struct {
	*argumentNotes
	reading   string
	choices   []coach.Paragraph
	bodies    []*argumentTrial
	index     ui.Signal[int]
	browsing  ui.Signal[bool]
	alternate ui.Signal[*argumentTrial]
}

// Local and generated outlines both refer to the same essay. Keep each
// draft for the entire practice, even when a plan temporarily omits Body 3.
type argumentNotes struct {
	drafts   [3]argumentDraft
	examples map[coach.Transfer]*argumentTrial
}

type argumentDraft struct {
	chinese, english coachEntry
}

type argumentTrial struct {
	coach.Transfer
	*argumentDraft
	writing ui.Signal[bool]
}

func newArgumentPractice(plan *coach.Reasoning, previous *argumentPractice) *argumentPractice {
	if plan == nil || len(plan.Bodies) == 0 {
		return nil
	}
	p := &argumentPractice{reading: plan.Reading}
	if previous == nil {
		p.argumentNotes = &argumentNotes{examples: make(map[coach.Transfer]*argumentTrial)}
	} else {
		p.argumentNotes = previous.argumentNotes
		p.resetFeedback()
	}
	for i, a := range plan.Bodies {
		role := fmt.Sprintf("Body %d", i+1)
		p.choices = append(p.choices, coach.Paragraph{Role: role, Focus: a.Given()})
		p.bodies = append(p.bodies, &argumentTrial{
			Transfer:      coach.Transfer{Role: role, Argument: a, Reading: plan.Reading},
			argumentDraft: &p.drafts[i],
		})
	}
	return p
}

func (p *argumentPractice) current() *argumentTrial {
	if other := p.alternate.Peek(); other != nil {
		return other
	}
	return p.bodies[p.index.Peek()]
}

func (p *argumentPractice) practise(transfer coach.Transfer) {
	p.stop()
	trial := p.examples[transfer]
	if trial == nil {
		trial = &argumentTrial{Transfer: transfer, argumentDraft: &argumentDraft{}}
		p.examples[transfer] = trial
	}
	p.alternate.Set(trial)
	p.browsing.Set(false)
}

func (p *argumentPractice) stop() {
	if p != nil {
		p.current().stop()
	}
}

func (t *argumentTrial) stop() {
	t.chinese.stop()
	t.english.stop()
}

func (p *argumentPractice) resetFeedback() {
	if p != nil {
		for i := range p.drafts {
			p.drafts[i].resetFeedback()
		}
		for _, trial := range p.examples {
			trial.resetFeedback()
		}
	}
}

func (t *argumentDraft) resetFeedback() {
	t.chinese.clear()
	t.english.clear()
	t.english.intent.Set(false)
}

func (t *argumentTrial) editChinese() {
	t.chinese.clear()
	if t.english.intent.Peek() {
		t.english.intent.Set(false)
		t.english.clear()
	}
}

func (t *argumentTrial) exercise(question string, band float64) coach.Exercise {
	if t.Question != "" {
		question = t.Question
	}
	if !t.writing.Peek() {
		return t.Argument.Exercise(coach.Reason, band, question, t.Role, t.chinese.text.Peek())
	}
	x := t.Argument.Exercise(coach.Express, band, question, t.Role, t.english.text.Peek())
	if t.english.intent.Peek() {
		x.Intent = strings.TrimSpace(t.chinese.text.Peek())
	}
	return x
}

func (p *coachPanel) currentArguments() *argumentPractice {
	if c := p.entries[coach.Guided].course.Get(); c != nil && c.band == p.target.Peek() && c.arguments != nil {
		return c.arguments
	}
	return p.arguments
}

func (p *coachPanel) beginArguments(practice *argumentPractice, index int) {
	practice.index.Set(index)
	practice.browsing.Set(false)
	practice.alternate.Set(nil)
	p.training.Set(practice)
}

// Stay on the selected body when going back to the outline.
func (p *coachPanel) chooseArgument(practice *argumentPractice, index int) {
	practice.stop()
	practice.index.Set(index)
	e := &p.entries[coach.Guided]
	if c := e.course.Peek(); c != nil && c.arguments == practice && !e.configuring.Peek() {
		c.index.Set(index + 1)
	} else {
		e.resetRequest()
		e.startRole.Set(practice.bodies[index].Role)
	}
}

func (p *coachPanel) leaveArguments() {
	if practice := p.training.Peek(); practice != nil {
		practice.stop()
		p.training.Set(nil)
	}
}

// Only read a second question when the learner requests it. This neither
// opens a new attempt nor shares the current question with the next check.
func (a *App) anotherWritingQuestion(arg coach.Argument) coach.Transfer {
	for _, pack := range a.Installed {
		id := pack.Manifest.ID
		if id == a.ActiveTest.ID || !arg.CanPractiseWith(id) {
			continue
		}
		test, err := a.Packs.LoadTest(id)
		if err != nil || test.ID != id {
			continue
		}
		task := test.Writing.Task2
		question := strings.TrimSpace(task.Prompt + "\n" + task.Instruction)
		if next, ok := arg.WithQuestion(id, question); ok {
			return next
		}
	}
	return arg.Transfer()
}
