//go:build !js

package app

import (
	"context"
	"image"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/jiayx/prep9/internal/coach"
	"github.com/jiayx/prep9/internal/pack"
	"github.com/jiayx/prep9/internal/state"
)

const testQuestion = "Should employees be allowed to work from home?"

func writingScreen(t *testing.T, mode string, ask coach.AskFunc) (*App, *ui.Tester) {
	t.Helper()
	a := New(&pack.Manager{RootDir: t.TempDir()}, &state.AppState{CandidateID: "Writer"})
	t.Cleanup(a.Audio.Close)
	a.ActiveTest = &pack.IeltsTest{ID: "writing", Writing: pack.WritingSection{
		Task1: pack.WritingTask1{Title: "Writing Task 1", Instruction: "Compare both cities.", MinWords: 150, RecommendedMinutes: 20, SampleAnswer: "secret sample 1", Visual: pack.WritingVisual{Caption: "private caption"}},
		Task2: pack.WritingTask2{Title: "Writing Task 2", Prompt: testQuestion, Instruction: "Give reasons.", MinWords: 250, RecommendedMinutes: 40, SampleAnswer: "secret sample 2", SampleNotes: []string{"not in a prompt"}},
	}}
	a.ActiveSection, a.ActivePart, a.ExamMode, a.Screen = "writing", 2, mode, ScreenExam
	a.writingCoach.ask = ask
	screen := ui.NewTester(a.View, 1320, 900)
	t.Cleanup(func() {
		screen.Close()
		if writes := screen.OwnedWrites(); len(writes) != 0 {
			t.Errorf("signal writes during rendering: %v", writes)
		}
		for _, at := range append(screen.Untracked(), screen.StaticEffects()...) {
			if strings.Contains(at, "writing_") {
				t.Errorf("non-reactive read or static effect at %s", at)
			}
		}
	})
	return a, screen
}

func coachClick(t *testing.T, s *ui.Tester, label string) {
	t.Helper()
	if err := s.Click(label); err != nil {
		t.Fatal(err)
	}
}

func coachType(t *testing.T, s *ui.Tester, label, text string) {
	t.Helper()
	if err := s.Focus(label); err != nil {
		t.Fatal(err)
	}
	s.Type(text)
}

func waitForCoach(t *testing.T, s *ui.Tester, done func() bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for !done() {
		if time.Now().After(deadline) {
			t.Fatalf("still waiting for coach, showing %q", s.Texts())
		}
		time.Sleep(time.Millisecond)
		s.Frame()
	}
}

func TestCoachIsOnlyInWritingPractice(t *testing.T) {
	a, s := writingScreen(t, "full", nil)
	if a.practiceCoach() != nil || s.HasText("Writing coach") || s.HasText("Check sentence") {
		t.Fatal("coach visible in full mock")
	}
	for _, section := range []string{"listening", "reading"} {
		a.ActiveSection, a.ExamMode = section, "single"
		if a.practiceCoach() != nil {
			t.Fatalf("coach visible for %s", section)
		}
	}
}

func checkWritingCopy(t *testing.T, s *ui.Tester, label, want string) {
	t.Helper()
	r, ok := s.Find(label)
	if !ok {
		t.Fatalf("missing question text %q", label)
	}
	s.SetClipboard("")
	s.ClickAt(ui.Point{X: r.X + 5, Y: r.Y + 9})
	s.Key(ui.Cmd, ui.KeyA)
	s.Key(ui.Cmd, ui.KeyC)
	if got := s.Clipboard(); got != want {
		t.Fatalf("copied %q, want %q", got, want)
	}
}

func TestWritingQuestionCopy(t *testing.T) {
	for _, mode := range []string{"single", "full"} {
		t.Run(mode, func(t *testing.T) {
			a, s := writingScreen(t, mode, nil)
			const draft = "Only my answer."
			coachType(t, s, "Writing response", draft)
			t2 := a.ActiveTest.Writing.Task2
			checkWritingCopy(t, s, t2.Prompt, t2.Title+"\n"+t2.Prompt+"\n"+t2.Instruction)
			start, ok := s.Find(t2.Prompt)
			end, found := s.Find(t2.Instruction)
			if !ok || !found {
				t.Fatal("missing Task 2 prompt or instruction")
			}
			s.Drag(ui.Point{X: start.X + 1, Y: start.Center().Y}, ui.Point{X: end.X + end.W - 1, Y: end.Center().Y})
			s.Command("copy")
			if got := s.Clipboard(); got != t2.Prompt+"\n"+t2.Instruction {
				t.Fatalf("drag across prompt and instruction copied %q", got)
			}
			if err := s.Focus("Writing response"); err != nil {
				t.Fatal(err)
			}
			s.Command("selectAll")
			s.Command("copy")
			if s.Clipboard() != draft || a.activeAttempt().WritingTask2 != draft {
				t.Fatal("question selection interfered with the response")
			}
			t1 := &a.ActiveTest.Writing.Task1
			t1.Visual.ImageURL = "chart.png"
			a.imgCache[a.Packs.ResolveAsset(a.ActiveTest.ID, t1.Visual.ImageURL)] = ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 120, 40)))
			coachClick(t, s, "Part 1")
			checkWritingCopy(t, s, t1.Instruction, t1.Title+"\n"+t1.Instruction+"\n"+t1.Visual.Caption)
			coachClick(t, s, "Click to zoom ⤢")
			if a.LightboxImageURL != t1.Visual.ImageURL {
				t.Fatal("copying the prompt disabled diagram zoom")
			}
		})
	}
}

func TestCoachOriginalQuestionCopy(t *testing.T) {
	a, s := writingScreen(t, "single", nil)
	coachClick(t, s, "Writing coach")
	p := a.practiceCoach()
	coachClick(t, s, "查看原题")
	s.Advance(350 * time.Millisecond)
	checkWritingCopy(t, s, p.question, p.question)
	coachClick(t, s, "Body 1")
	coachClick(t, s, "练习论证")
	coachClick(t, s, "查看原题")
	s.Advance(350 * time.Millisecond)
	checkWritingCopy(t, s, p.question, p.question)
	coachClick(t, s, "换题再练")
	question := p.training.Peek().current().Question
	checkWritingCopy(t, s, question, question)
	coachClick(t, s, "组织语言")
	coachClick(t, s, "附带题干")
	checkWritingCopy(t, s, p.question, p.question)
	coachClick(t, s, "Part 1")
	coachClick(t, s, "Writing coach")
	coachClick(t, s, "查看原题")
	s.Advance(350 * time.Millisecond)
	p = a.practiceCoach()
	checkWritingCopy(t, s, p.question, p.question+"\n"+a.ActiveTest.Writing.Task1.Visual.Caption)
}

func TestWritingQuestionCopyKeepsTableRows(t *testing.T) {
	a, s := writingScreen(t, "single", nil)
	task := &a.ActiveTest.Writing.Task1
	task.Visual = pack.WritingVisual{Tables: []pack.VisualTable{
		{Title: "Commuting", Headers: []string{"City", "Rail", "Bus"}, Rows: [][]string{{"Zürich", "21%", "14%"}, {"Paris", "17%", "21%"}}},
		{Title: "Walking", Headers: []string{"City", "On foot"}, Rows: [][]string{{"Paris", "9%"}}},
	}}
	const table = "Commuting\nCity\tRail\tBus\nZürich\t21%\t14%\nParis\t17%\t21%\nWalking\nCity\tOn foot\nParis\t9%"
	want := task.Title + "\n" + task.Instruction + "\n" + table
	coachClick(t, s, "Part 1")
	checkWritingCopy(t, s, "Rail", want)
	start, ok := s.Find("Rail")
	end, found := s.Find("14%")
	if !ok || !found {
		t.Fatal("missing table cells")
	}
	s.Drag(ui.Point{X: start.X + 1, Y: start.Center().Y}, ui.Point{X: end.X + end.W - 1, Y: end.Center().Y})
	s.Command("copy")
	if got := s.Clipboard(); got != "Rail\tBus\nZürich\t21%\t14%" {
		t.Fatalf("partial table copy %q", got)
	}
	coachClick(t, s, "Writing coach")
	coachClick(t, s, "查看原题和图表")
	s.Advance(350 * time.Millisecond)
	checkWritingCopy(t, s, "Zürich", want)
}

func TestCoachToolbarSelection(t *testing.T) {
	a, s := writingScreen(t, "single", func(context.Context, coach.Exercise) (coach.Hint, error) { panic("unexpected request") })
	s.Resize(980, 660)
	coachClick(t, s, "Writing coach")
	assertSelected := func(label string, mode coach.Mode) {
		t.Helper()
		if !s.Checked(label) || a.practiceCoach().exercise().Mode != mode {
			t.Fatalf("expected %s to be selected, mode %v", label, a.practiceCoach().exercise().Mode)
		}
	}
	assertSelected("本题练习", coach.Guided)
	tab, found := s.Find("检查句子")
	score, hasScore := s.Find("选择目标分数")
	if !found || !hasScore || tab.X+tab.W > score.X || tab.Y+tab.H <= score.Y || score.Y+score.H <= tab.Y {
		t.Fatalf("expected tabs and score menu on the same row: %+v, %+v", tab, score)
	}
	coachClick(t, s, "组织语言")
	assertSelected("组织语言", coach.Sentence)
	s.Key(0, ui.KeyRight)
	assertSelected("展开思路", coach.Develop)
	coachType(t, s, "Writing response", "A short sentence.")
	coachClick(t, s, "Check sentence")
	assertSelected("检查句子", coach.Review)
	coachClick(t, s, "Show question")
	coachClick(t, s, "Writing coach")
	assertSelected("检查句子", coach.Review)
	a.SplitPct.Set(30)
	s.Advance(250 * time.Millisecond)
	coachClick(t, s, "写作练习方式")
	coachClick(t, s, "组织语言")
	if a.practiceCoach().exercise().Mode != coach.Sentence {
		t.Fatal("narrow menu did not switch the active mode")
	}
	a.SplitPct.Set(50)
	s.Advance(250 * time.Millisecond)
	assertSelected("组织语言", coach.Sentence)
}

func TestCoachPreviewAndClipboard(t *testing.T) {
	called := make(chan struct{}, 1)
	a, s := writingScreen(t, "single", func(context.Context, coach.Exercise) (coach.Hint, error) {
		called <- struct{}{}
		return coach.Hint{}, nil
	})
	const idea = "新人需要更多帮助"
	const sentence = "New staff need help."
	const draft = "This sentence is private. " + sentence
	coachClick(t, s, "Writing coach")
	coachClick(t, s, "组织语言")
	coachType(t, s, "练习内容", idea)
	coachClick(t, s, "复制提问")
	if !strings.Contains(s.Clipboard(), idea) || strings.Contains(s.Clipboard(), testQuestion) || a.activeAttempt().WritingTask2 != "" {
		t.Fatalf("idea was saved to the answer or leaked a question: %q", s.Clipboard())
	}
	coachType(t, s, "Writing response", draft)
	coachClick(t, s, "Check sentence")
	p := a.practiceCoach()
	if input := p.exercise(); input.Mode != coach.Review || input.Text != sentence || input.Intent != "" || input.Question != "" {
		t.Fatalf("preview=%+v", input)
	}
	if !s.Focused("Writing response") {
		t.Error("lost editor focus")
	}
	coachClick(t, s, "对照原意")
	coachClick(t, s, "附带题干")
	coachClick(t, s, "复制提问")
	text := s.Clipboard()
	for _, part := range []string{sentence, idea, testQuestion} {
		if !strings.Contains(text, part) {
			t.Errorf("clipboard missing %q", part)
		}
	}
	for _, private := range []string{"secret sample", "not in a prompt", "private", "Compare both cities."} {
		if strings.Contains(text, private) {
			t.Errorf("clipboard includes %q", private)
		}
	}
	coachClick(t, s, "Show question")
	if !s.HasText(testQuestion) || a.activeAttempt().WritingTask2 != draft || len(called) > 0 {
		t.Fatal("coach changed the draft, question or contacted the model")
	}
}

func TestCoachRevealsFeedbackOnRequest(t *testing.T) {
	sent := make(chan coach.Exercise, 1)
	a, s := writingScreen(t, "single", func(_ context.Context, x coach.Exercise) (coach.Hint, error) {
		sent <- x
		return coach.Hint{Focus: "Check the contrast.", Frame: "Although [A], [B].", Next: "Try once.", Chunks: []string{"a phrase"}, Example: "A possible revision."}, nil
	})
	const trial = "Although A, but B."
	coachType(t, s, "Writing response", trial)
	s.Key(ui.Cmd, ui.KeyEnter)
	coachClick(t, s, "获取提示")
	waitForCoach(t, s, func() bool { return s.HasText("Check the contrast.") })
	if got := <-sent; got != (coach.Exercise{Mode: coach.Review, Task: 2, Band: 6, Text: trial}) {
		t.Fatalf("unexpected material: %+v", got)
	}
	if s.HasText("Although [A]") || s.HasText("possible revision") {
		t.Fatal("answers revealed before attempt")
	}
	coachClick(t, s, "参考句型")
	if !s.HasText("Although [A]") || !s.HasText("a phrase") || s.HasText("possible revision") {
		t.Fatal("frame was not independent")
	}
	coachClick(t, s, "修改示例")
	if !s.HasText("possible revision") || a.activeAttempt().WritingTask2 != trial {
		t.Fatal("reference changed the response")
	}
	coachType(t, s, "练习内容", " changed")
	if s.HasText("Check the contrast.") || s.HasText("possible revision") {
		t.Fatal("stale hint after edit")
	}
}

func TestCoachCanceledRequestCannotOverwriteEditedText(t *testing.T) {
	for _, action := range []string{"edit", "cancel", "tab", "exit"} {
		t.Run(action, func(t *testing.T) {
			started, stopped := make(chan struct{}), make(chan struct{})
			a, s := writingScreen(t, "single", func(ctx context.Context, _ coach.Exercise) (coach.Hint, error) {
				close(started)
				<-ctx.Done()
				defer close(stopped)
				return coach.Hint{Focus: "stale", Next: "discard me"}, nil
			})
			coachClick(t, s, "Writing coach")
			coachClick(t, s, "组织语言")
			p := a.practiceCoach()
			coachType(t, s, "练习内容", "first idea")
			coachClick(t, s, "获取提示")
			waitForCoach(t, s, func() bool {
				select {
				case <-started:
					return true
				default:
					return false
				}
			})
			coachType(t, s, "Writing response", "This stays editable.")
			if !s.HasText("取消") || a.activeAttempt().WritingTask2 != "This stays editable." {
				t.Fatal("writing interrupted during feedback")
			}
			switch action {
			case "edit":
				coachType(t, s, "练习内容", " added")
			case "cancel":
				coachClick(t, s, "取消")
			case "tab":
				coachClick(t, s, "Part 1")
			case "exit":
				coachClick(t, s, "IELTS")
			}
			waitForCoach(t, s, func() bool {
				select {
				case <-stopped:
					return true
				default:
					return false
				}
			})
			s.Frame()
			if p.entries[coach.Sentence].cancel != nil || p.entries[coach.Sentence].hint.Focus != "" || s.HasText("stale") {
				t.Fatal("late result shown")
			}
			if action == "exit" && a.writingCoach.tasks[1] != nil {
				t.Error("coach retained after leaving practice")
			}
		})
	}
}

func TestCoachSwitchTasksAndOptIn(t *testing.T) {
	a, s := writingScreen(t, "single", func(context.Context, coach.Exercise) (coach.Hint, error) { panic("unexpected request") })
	coachClick(t, s, "Writing coach")
	coachClick(t, s, "组织语言")
	coachType(t, s, "练习内容", "keep this idea")
	coachClick(t, s, "检查句子")
	coachType(t, s, "练习内容", "Keep this thought.")
	coachClick(t, s, "对照原意")
	coachClick(t, s, "Part 1")
	if a.ActivePart != 1 || !s.HasText("Compare both cities.") || s.HasText("keep this idea") {
		t.Fatal("task 1 mixed with task 2")
	}
	coachClick(t, s, "Writing coach")
	coachClick(t, s, "展开思路")
	coachClick(t, s, "附带题干")
	coachClick(t, s, "复制提问")
	prompt := s.Clipboard()
	if !strings.Contains(prompt, "Compare both cities.") || strings.Contains(prompt, testQuestion) || strings.Contains(prompt, "private caption") || strings.Contains(prompt, "secret sample") {
		t.Fatalf("wrong task 1 material: %s", prompt)
	}
	coachClick(t, s, "Part 2")
	if got := a.practiceCoach().exercise(); got.Intent != "keep this idea" || got.Text != "Keep this thought." || got.Question != "" {
		t.Fatalf("lost trial: %+v", got)
	}
	coachClick(t, s, "组织语言")
	coachType(t, s, "练习内容", " changed")
	coachClick(t, s, "检查句子")
	if a.practiceCoach().exercise().Intent != "" {
		t.Fatal("reused permission for edited idea")
	}
}

func TestCoachLocalDrillsAndInvalidInput(t *testing.T) {
	a, s := writingScreen(t, "single", func(context.Context, coach.Exercise) (coach.Hint, error) { panic("unexpected request") })
	a.writingCoach.ask = nil
	s.Resize(980, 660)
	coachClick(t, s, "Writing coach")
	if s.HasText("获取提示") {
		t.Fatal("offered unavailable model")
	}
	coachClick(t, s, "复制练习要求")
	if !strings.Contains(s.Clipboard(), testQuestion) || !strings.Contains(s.Clipboard(), "目标 6.0") {
		t.Fatal("missing guided copy")
	}
	coachClick(t, s, "组织语言")
	s.SetClipboard("")
	coachClick(t, s, "复制提问")
	if !s.HasText("先写下想法") || s.Clipboard() != "" {
		t.Fatal("empty prompt copied")
	}
	if s.HasText("I [立场]") {
		t.Fatal("frame already revealed")
	}
	coachClick(t, s, "参考句型")
	if !s.HasText("I [立场]") {
		t.Error("missing frame")
	}
}

func TestCoachNewTopicIsSeparateFromTheEssay(t *testing.T) {
	const original = "Although school was close, but I took a bus."
	const practice = "虽然公园很远，很多居民仍会去那里。"
	const trial = "Although the park is far away, many people visit it."
	sent := make(chan coach.Exercise, 2)
	a, s := writingScreen(t, "single", func(_ context.Context, x coach.Exercise) (coach.Hint, error) {
		sent <- x
		return coach.Hint{Focus: "Use one connector.", Frame: "Although [A], [B].", Next: "Try again.", Practice: practice}, nil
	})
	coachType(t, s, "Writing response", original)
	coachClick(t, s, "Writing coach")
	coachClick(t, s, "展开思路")
	if a.practiceCoach().exercise().Text != original {
		t.Fatal("develop did not preview the current sentence")
	}
	coachClick(t, s, "检查句子")
	coachClick(t, s, "附带题干")
	coachClick(t, s, "获取提示")
	waitForCoach(t, s, func() bool { return s.HasText("再练一句") })
	if in := <-sent; in.Text != original || !strings.Contains(in.Question, testQuestion) {
		t.Fatalf("first input: %+v", in)
	}
	coachClick(t, s, "再练一句")
	if !s.HasText(practice) || s.HasText(testQuestion) || s.HasText("Use one connector.") {
		t.Fatal("did not hide the original feedback")
	}
	coachType(t, s, "换题练习", trial)
	coachClick(t, s, "检查新句")
	waitForCoach(t, s, func() bool { return s.HasText("新句反馈") })
	if in := <-sent; in != (coach.Exercise{Task: 2, Mode: coach.Review, Band: 6, Text: trial, Intent: practice}) {
		t.Fatalf("follow-up leaked original material: %+v", in)
	}
	if s.HasText("再练一句") {
		t.Error("unexpected recursive exercise")
	}
	coachClick(t, s, "返回原句")
	if a.practiceCoach().exercise().Text != original || a.activeAttempt().WritingTask2 != original {
		t.Fatal("essay or previous exercise was overwritten")
	}
	coachClick(t, s, "再练一句")
	if !s.HasText("新句反馈") {
		t.Error("lost the follow-up")
	}
	coachClick(t, s, "Check sentence")
	coachType(t, s, "练习内容", "new")
	if a.practiceCoach().entries[coach.Review].extra != nil {
		t.Error("stale follow-up after changing the original trial")
	}
}

func TestCoachDoesNotReplaceDraftSelection(t *testing.T) {
	a, s := writingScreen(t, "single", func(context.Context, coach.Exercise) (coach.Hint, error) { panic("unexpected request") })
	const draft = "First thought. Second thought."
	coachType(t, s, "Writing response", draft)
	for range len("thought.") {
		s.Key(ui.Shift, ui.KeyLeft)
	}
	coachClick(t, s, "Check sentence")
	if got := a.practiceCoach().exercise().Text; got != "thought." {
		t.Errorf("selection %q", got)
	}
	s.Type("part.")
	if got := a.activeAttempt().WritingTask2; got != "First thought. Second part." {
		t.Errorf("lost selection after preview: %s", got)
	}
}

func TestCoachRestoresLongQuestionPosition(t *testing.T) {
	a, s := writingScreen(t, "single", nil)
	a.ActiveTest.Writing.Task1.Instruction = strings.Repeat("Compare both cities.\n", 65)
	coachClick(t, s, "Part 1")
	scroll := a.practiceCoach().questionScroll
	scroll.ScrollTo(0, 310)
	s.Frame()
	if scroll.Y() != 310 {
		t.Fatalf("failed to set up scroll, got %g", scroll.Y())
	}
	coachClick(t, s, "Writing coach")
	coachClick(t, s, "Show question")
	s.Frame()
	if scroll.Y() != 310 {
		t.Fatalf("coach lost the question position: %g", scroll.Y())
	}
	coachClick(t, s, "Part 2")
	if a.practiceCoach().questionScroll.Y() != 0 {
		t.Fatal("shared scroll between tasks")
	}
}
