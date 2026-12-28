//go:build !js

package app

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/jiayx/prep9/internal/coach"
	"github.com/jiayx/prep9/internal/pack"
)

func practiceLesson() *coach.Lesson {
	l := &coach.Lesson{Title: "远程办公能带来哪些好处"}
	for i, name := range []string{"Introduction", "Body 1", "Body 2", "Conclusion"} {
		p := coach.Paragraph{
			Role: name, Focus: []string{"说明你的观点", "从通勤时间说起", "再说照顾家人的便利", "总结理由，重申观点"}[i],
			Task:  []string{"你是否支持远程办公？先写一句话表态。", "解释员工能省下哪些时间。", "举一个方便照顾家人的例子。", "用自己的话重申观点。"}[i],
			Frame: "[谁] can [结果] because [原因].", Verbs: []string{"reduce costs", "save time"}, Example: "I can read more because I take the train.",
		}
		l.Paragraphs = append(l.Paragraphs, p)
	}
	return l
}

func TestGuidedParagraphsAndPrivateAttempts(t *testing.T) {
	lesson := practiceLesson()
	sent := make(chan coach.Exercise, 4)
	a, s := writingScreen(t, "single", func(_ context.Context, x coach.Exercise) (coach.Hint, error) {
		sent <- x
		if x.Mode == coach.Review {
			return coach.Hint{Focus: "解释原因。", Next: "再试一次。", Practice: "补充原因"}, nil
		}
		if x.Skill != "" {
			return coach.Hint{}, errors.New("稍后重试")
		}
		return coach.Hint{Lesson: lesson}, nil
	})
	const draft = "My draft stays here."
	const attempt = "员工能省下在路上的时间。"
	coachType(t, s, "Writing response", draft)
	coachClick(t, s, "Writing coach")
	if !s.HasText("生成分段练习") || !s.HasText("Introduction") || !s.HasText("Conclusion") || s.HasText("Overall") || len(sent) > 0 {
		t.Fatal("missing local four-paragraph outline or unexpected request")
	}
	coachClick(t, s, "生成分段练习")
	waitForCoach(t, s, func() bool { return s.HasText(lesson.Title) })
	question := testQuestion + "\nGive reasons."
	if q := <-sent; q != (coach.Exercise{Task: 2, Mode: coach.Guided, Topic: coach.Opinion, Band: 6, Question: question}) {
		t.Fatalf("first request %+v", q)
	}
	first := lesson.Paragraphs[0]
	if !s.HasText(first.Task) || s.HasText(first.Frame) || s.HasText(first.Example) {
		t.Fatal("should show only the first task without hints")
	}
	coachClick(t, s, "参考句型和常用动词")
	if !s.HasText(first.Frame) || !s.HasText(first.Verbs[0]) || s.HasText(first.Example) {
		t.Fatal("missing frame or revealed example early")
	}
	s.Advance(400 * time.Millisecond)
	coachClick(t, s, "看其他话题的例句")
	if !s.HasText(first.Example) {
		t.Fatal("missing example")
	}
	coachClick(t, s, "下一段")
	second := lesson.Paragraphs[1]
	if !s.HasText(second.Task) || s.HasText(first.Example) || s.HasText(first.Task) {
		t.Fatal("unrelated help on paragraph change")
	}
	coachType(t, s, "本段试写", attempt)
	coachClick(t, s, "检查这段")
	waitForCoach(t, s, func() bool { return s.HasText("本段反馈") })
	if q := <-sent; q != (coach.Exercise{Task: 2, Mode: coach.Review, Band: 6, Topic: coach.Opinion, Question: question, Section: second.Role, Intent: second.Task, Skill: second.Focus, Text: attempt}) {
		t.Fatalf("check leaked other material: %+v", q)
	}
	coachClick(t, s, "上一段")
	if s.HasText("本段反馈") || !s.HasText(first.Task) {
		t.Fatal("feedback followed learner to a different paragraph")
	}
	coachClick(t, s, "Body 1")
	if !s.HasText("本段反馈") || a.practiceCoach().entries[coach.Guided].course.Peek().attempts[1].text.Peek() != attempt {
		t.Fatal("lost work on return")
	}
	coachClick(t, s, "Conclusion")
	if !s.HasText(lesson.Paragraphs[3].Task) || s.HasText("下一段") {
		t.Fatal("wrong conclusion state")
	}
	coachClick(t, s, "调整练习")
	coachType(t, s, "练习要求", "请换个例子")
	coachClick(t, s, "重新生成练习")
	waitForCoach(t, s, func() bool { return s.HasText("稍后重试") })
	if q := <-sent; !strings.Contains(q.Skill, "补充原因") || q.Text != "请换个例子" || strings.Contains(q.Prompt(), attempt) || strings.Contains(q.Prompt(), draft) {
		t.Fatalf("next lesson %+v", q)
	}
	coachClick(t, s, "返回练习")
	if !s.HasText(lesson.Paragraphs[3].Task) || a.activeAttempt().WritingTask2 != draft {
		t.Fatal("failed request destroyed practice or draft")
	}
}

func TestGuidedTargetAndTaskChanges(t *testing.T) {
	a, s := writingScreen(t, "single", func(context.Context, coach.Exercise) (coach.Hint, error) {
		return coach.Hint{Lesson: practiceLesson()}, nil
	})
	coachClick(t, s, "Writing coach")
	coachType(t, s, "练习要求", "我想练解释")
	coachClick(t, s, "生成分段练习")
	waitForCoach(t, s, func() bool { return s.HasText("远程办公能带来哪些好处") })
	coachType(t, s, "本段试写", "It helps.")
	coachClick(t, s, "选择目标分数")
	coachClick(t, s, "7.0")
	p := a.practiceCoach()
	if p.exercise().Band != 7 || a.State.Settings.WritingTarget != 7 || p.exercise().Text != "我想练解释" || s.HasText("本段试写") || !s.HasText("重新生成练习") {
		t.Fatalf("changed goal %+v", p.exercise())
	}
	coachClick(t, s, "Part 1")
	coachClick(t, s, "Writing coach")
	if q := a.practiceCoach().exercise(); q.Band != 7 || q.Text != "" || q.Skill != "" {
		t.Fatalf("leaked other task or wrong target %+v", q)
	}
	coachClick(t, s, "选择目标分数")
	coachClick(t, s, "6.0")
	coachClick(t, s, "Part 2")
	if p.exercise().Band != 6 || !s.HasText("远程办公能带来哪些好处") || p.entries[coach.Guided].course.Peek().attempts[0].text.Peek() != "It helps." {
		t.Fatal("lost previous lesson on return")
	}
}

func TestGuidedTargetCancelsPreviousRequest(t *testing.T) {
	started, stopped := make(chan struct{}), make(chan struct{})
	a, s := writingScreen(t, "single", func(ctx context.Context, x coach.Exercise) (coach.Hint, error) {
		close(started)
		<-ctx.Done()
		close(stopped)
		return coach.Hint{Lesson: practiceLesson()}, nil
	})
	coachClick(t, s, "Writing coach")
	coachType(t, s, "练习要求", "只练主语和动词")
	coachClick(t, s, "生成分段练习")
	waitForCoach(t, s, func() bool {
		select {
		case <-started:
			return true
		default:
			return false
		}
	})
	coachClick(t, s, "选择目标分数")
	coachClick(t, s, "5.5")
	waitForCoach(t, s, func() bool {
		select {
		case <-stopped:
			return true
		default:
			return false
		}
	})
	s.Frame()
	p := a.practiceCoach()
	if x := p.exercise(); x.Band != 5.5 || x.Text != "只练主语和动词" || p.entries[coach.Guided].course.Peek() != nil || s.HasText("远程办公能带来哪些好处") {
		t.Fatalf("late result or lost input %+v", x)
	}
}

func TestGuidedFocusAfterCorrections(t *testing.T) {
	c := newCourse(practiceLesson(), 6, nil, "")
	for i := range c.attempts {
		c.attempts[i].hint = coach.Hint{Focus: "给出原因", Practice: "因果衔接"}
	}
	if strings.Count(c.focus(), "因果衔接") != 1 {
		t.Fatal("duplicate skill")
	}
	c.attempts[0].text.Set("Personal detail")
	c.attempts[0].hint.Practice = "Personal detail"
	if strings.Contains(c.focus(), "Personal") {
		t.Fatal("attempt in follow-up")
	}
	for i := range c.attempts {
		c.attempts[i].hint = coach.Hint{Focus: "这句话清楚。"}
	}
	if !strings.Contains(c.focus(), "各段都已练过") {
		t.Fatal("did not progress after successful revisions")
	}
	c.attempts[1].clear()
	if c.focus() != c.lesson.Title {
		t.Fatal("an edited attempt was still marked as checked")
	}
}

func TestGuidedVisualControl(t *testing.T) {
	a, s := writingScreen(t, "single", func(context.Context, coach.Exercise) (coach.Hint, error) { panic("unexpected request") })
	a.ActiveTest.Writing.Task1.Visual = pack.WritingVisual{Kind: "table", Tables: []pack.VisualTable{{Title: "Trips", Headers: []string{"East", "West"}, Rows: [][]string{{"10%", "25%"}}}}}
	coachClick(t, s, "Part 1")
	coachClick(t, s, "Writing coach")
	coachClick(t, s, "复制提问")
	if !strings.Contains(s.Clipboard(), "Trips\nEast | West\n10% | 25%") || strings.Contains(s.Clipboard(), "secret sample") {
		t.Fatal("missing or excessive context")
	}
	coachClick(t, s, "附带表格")
	coachClick(t, s, "复制提问")
	if strings.Contains(s.Clipboard(), "10%") || !strings.Contains(s.Clipboard(), "你看不到图表") {
		t.Fatal("table sent after opt out")
	}
	coachClick(t, s, "组织语言")
	if in := a.practiceCoach().exercise(); in.Tables != "" || in.Question != "" || in.Topic != "" {
		t.Fatal("free exercise shared other context")
	}
}

func TestSelectedParagraphAndOptionalThirdBody(t *testing.T) {
	sent := make(chan coach.Exercise, 3)
	a, s := writingScreen(t, "single", func(_ context.Context, x coach.Exercise) (coach.Hint, error) {
		sent <- x
		l := practiceLesson()
		if x.Skill == "" {
			l.ThirdReason = "第三个设问需要单独解释。"
			para := l.Paragraphs[2]
			para.Role, para.Focus, para.Task = "Body 3", "雇主可以做什么", "给雇主提一个建议。"
			l.Paragraphs = append(l.Paragraphs[:3], para, l.Paragraphs[3])
		}
		return coach.Hint{Lesson: l}, nil
	})
	coachClick(t, s, "Writing coach")
	p := a.practiceCoach()
	coachClick(t, s, "Conclusion")
	starter := p.outline.Openings("Conclusion", 6)
	if !s.HasText(starter.Choices[0].Frame) || !s.HasText(starter.Tip) || len(sent) != 0 {
		t.Fatal("missing instant sentence support")
	}
	coachClick(t, s, "复制提问")
	if !strings.Contains(s.Clipboard(), "从 Conclusion 开始") || len(sent) != 0 {
		t.Fatal("wrong starting paragraph for copied prompt")
	}
	coachClick(t, s, "生成分段练习")
	waitForCoach(t, s, func() bool { return s.HasText("第三个设问需要单独解释。") })
	if x := <-sent; x.Section != "Conclusion" || !s.HasText("5 / 5") || !s.HasText("用自己的话重申观点。") {
		t.Fatalf("wrong selected paragraph %+v", x)
	}
	coachType(t, s, "本段试写", "My conclusion.")
	coachClick(t, s, "上一段")
	if !s.HasText("给雇主提一个建议。") {
		t.Fatal("missed third body")
	}
	coachType(t, s, "本段试写", "Third body only.")
	coachClick(t, s, "下一段")
	coachClick(t, s, "调整练习")
	coachClick(t, s, "重新生成练习")
	waitForCoach(t, s, func() bool { return s.HasText("4 / 4") })
	c := p.entries[coach.Guided].course.Peek()
	if c.index.Peek() != 3 || len(c.attempts) != 4 || c.attempts[3].text.Peek() != "My conclusion." || s.HasText("Body 3") {
		t.Fatal("the old Body 3 displaced the conclusion")
	}
	if x := <-sent; strings.Contains(x.Prompt(), "My conclusion.") || strings.Contains(x.Prompt(), "Third body only.") {
		t.Fatal("draft included in new generation")
	}
}

func TestGuidedTaskOneReviewsOnlyExplicitMaterial(t *testing.T) {
	sent := make(chan coach.Exercise, 3)
	a, s := writingScreen(t, "single", func(_ context.Context, x coach.Exercise) (coach.Hint, error) {
		sent <- x
		if x.Mode == coach.Review {
			return coach.Hint{Focus: "方向清楚。", Next: "补充第二项变化。"}, nil
		}
		l := practiceLesson()
		l.Title = "比较两地"
		l.Paragraphs[1].Role, l.Paragraphs[2].Role, l.Paragraphs[3].Role = "Overall", "Body 1", "Body 2"
		l.Paragraphs[1].Focus, l.Paragraphs[1].Task = "概括差异", "哪一地的比例更高？"
		return coach.Hint{Lesson: l}, nil
	})
	a.ActiveTest.Writing.Task1.Visual = pack.WritingVisual{Kind: "table", Tables: []pack.VisualTable{{Title: "Trips", Headers: []string{"East", "West"}, Rows: [][]string{{"10%", "25%"}}}}}
	coachClick(t, s, "Part 1")
	coachType(t, s, "Writing response", "First private thought. Overall, the proportion was higher in the west.")
	coachClick(t, s, "Writing coach")
	coachClick(t, s, "查看原题和图表")
	s.Advance(400 * time.Millisecond)
	if !s.HasText("Trips") || !s.HasText("25%") || len(sent) != 0 {
		t.Fatal("chart preview missing or triggered a request")
	}
	coachClick(t, s, "查看原题和图表")
	s.Advance(400 * time.Millisecond)
	coachClick(t, s, "Overall")
	coachClick(t, s, "生成分段练习")
	waitForCoach(t, s, func() bool { return s.HasText("哪一地的比例更高？") })
	if x := <-sent; x.Tables == "" || strings.Contains(x.Prompt(), "private") || strings.Contains(x.Prompt(), "secret sample") {
		t.Fatal("bad initial generation context")
	}
	coachClick(t, s, "从正文选取")
	if len(sent) != 0 {
		t.Fatal("preview started a review")
	}
	for _, optIn := range []bool{false, true} {
		if optIn {
			coachClick(t, s, "附带表格")
		}
		coachClick(t, s, "检查这段")
		waitForCoach(t, s, func() bool { return s.HasText("本段反馈") })
		if x := <-sent; (x.Tables != "") != optIn || x.Section != "Overall" || x.Text != "Overall, the proportion was higher in the west." || strings.Contains(x.Prompt(), "private") {
			t.Fatalf("bad review context %+v", x)
		}
	}
	coachClick(t, s, "下一段")
	if a.practiceCoach().entries[coach.Guided].course.Peek().attempts[2].visual.Peek() {
		t.Fatal("another paragraph inherited chart permission")
	}
}

func TestOptionalBodyDraftSurvivesAChangeOfPlan(t *testing.T) {
	short := practiceLesson()
	long := practiceLesson()
	long.Paragraphs = append(long.Paragraphs[:3], coach.Paragraph{Role: "Body 3"}, long.Paragraphs[3])
	c := newCourse(long, 6, nil, "Body 3")
	c.attempts[3].text.Set("My additional argument.")
	c.attempts[3].hint = coach.Hint{Focus: "Earlier review"}
	c.attempts[4].text.Set("My own conclusion.")
	c = newCourse(short, 6, c, "Conclusion")
	if c.index.Peek() != 3 || c.attempts[3].text.Peek() != "My own conclusion." {
		t.Fatal("lost conclusion when removing Body 3")
	}
	c = newCourse(long, 6, c, "")
	if c.index.Peek() != 4 || c.attempts[3].text.Peek() != "My additional argument." || c.attempts[3].hint.Focus != "" || c.attempts[4].text.Peek() != "My own conclusion." {
		t.Fatal("did not restore trials by role independently of old feedback")
	}
}

func TestExamplePlanIsOptionalAndStaysLocal(t *testing.T) {
	a, s := writingScreen(t, "single", func(context.Context, coach.Exercise) (coach.Hint, error) { panic("unexpected request") })
	a.ActiveTest.Writing.Task1.Visual = pack.WritingVisual{Kind: "table"}
	coachClick(t, s, "Part 1")
	coachClick(t, s, "Writing coach")
	p := a.practiceCoach()
	example := p.outline.Example
	if example == nil || s.HasText(example.Source) || len(s.OpenedURLs()) != 0 {
		t.Fatal("unexpected example on open")
	}
	coachClick(t, s, "看看范文怎么分段")
	s.Advance(400 * time.Millisecond)
	if !s.HasText(example.Source) || len(s.OpenedURLs()) != 0 {
		t.Fatal("missing local reference or external access")
	}
	for _, line := range example.Focus {
		if !s.HasText(line) || strings.Contains(p.exercise().Prompt(), line) {
			t.Fatal("reference not displayed locally or leaked into prompt")
		}
	}
	coachClick(t, s, "查看 IDP 原文")
	if urls := s.OpenedURLs(); len(urls) != 1 || urls[0] != example.URL {
		t.Fatal("wrong example article")
	}
}

func TestOpeningLibraryDoesNotChangeDraftOrAsk(t *testing.T) {
	requests := make(chan coach.Exercise, 1)
	a, s := writingScreen(t, "single", func(_ context.Context, x coach.Exercise) (coach.Hint, error) {
		requests <- x
		return coach.Hint{Lesson: practiceLesson()}, nil
	})
	const draft = "My draft belongs here."
	coachType(t, s, "Writing response", draft)
	coachClick(t, s, "Writing coach")
	o := a.practiceCoach().outline
	first := o.Openings("Introduction", 6).Choices
	if !s.HasText(first[0].Frame) || s.HasText(first[1].Frame) || s.HasText(first[0].Example) {
		t.Fatal("the first introduction should be immediately available on its own")
	}
	coachClick(t, s, "看例句和其他开头")
	s.Advance(420 * time.Millisecond)
	for _, op := range first {
		if !s.HasText(op.Frame) || !s.HasText(op.Example) || !s.HasText(op.Use) {
			t.Fatal("missing example", op.Use)
		}
	}
	coachClick(t, s, "Body 2")
	body := o.Openings("Body 2", 6).Choices
	if !s.HasText(body[0].Frame) || s.HasText(first[0].Example) || len(requests) != 0 || a.activeAttempt().WritingTask2 != draft {
		t.Fatal("selecting paragraph had side effects")
	}
	coachClick(t, s, "生成分段练习")
	waitForCoach(t, s, func() bool { return s.HasText("这段怎么开头") })
	q := <-requests
	if q.Section != "Body 2" || strings.Contains(q.Prompt(), draft) || strings.Contains(q.Prompt(), body[0].Example) {
		t.Fatal("unexpected prompt contents")
	}
	coachClick(t, s, "这段怎么开头")
	s.Advance(420 * time.Millisecond)
	for _, op := range body {
		if !s.HasText(op.Frame) || !s.HasText(op.Example) {
			t.Fatal("missing course opening", op.Use)
		}
	}
	coachClick(t, s, "下一段")
	if s.HasText(body[0].Example) || a.activeAttempt().WritingTask2 != draft || len(requests) != 0 {
		t.Fatal("unexpectedly reused material")
	}
}
