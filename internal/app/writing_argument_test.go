//go:build !js

package app

import (
	"context"
	"encoding/json/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jiayx/prep9/internal/coach"
	"github.com/jiayx/prep9/internal/pack"
)

func TestArgumentStepsAndPrivacy(t *testing.T) {
	sent := make(chan coach.Exercise, 8)
	a, s := writingScreen(t, "single", func(_ context.Context, e coach.Exercise) (coach.Hint, error) {
		sent <- e
		return coach.Hint{Focus: "从时间到家庭之间还缺一个动作。", Next: "你举得出一个具体例子吗？"}, nil
	})
	const essay = "Private essay only."
	const idea = "少通勤，可以陪孩子。"
	const english = "I have more time with my children."
	coachType(t, s, "Writing response", essay)
	coachClick(t, s, "Writing coach")
	p := a.practiceCoach()
	practice := p.arguments
	first := practice.bodies[0]
	if s.HasText("练习论证") || !s.HasText(practice.reading) {
		t.Fatal("wrong introduction state")
	}
	coachClick(t, s, "Body 1")
	coachClick(t, s, "练习论证")
	if !s.HasText(first.Argument.Given()) || s.HasText(first.Argument.Bridge) || s.HasText("生成分段练习") {
		t.Fatal("did not start with just the premise")
	}
	coachClick(t, s, "看参考思路")
	s.Advance(380 * time.Millisecond)
	if !s.HasText(first.Argument.Bridge) || !s.HasText(first.Argument.Result) || len(sent) != 0 {
		t.Fatal("missing worked reasoning or automatic request")
	}
	coachClick(t, s, "看参考思路")
	s.Advance(380 * time.Millisecond)
	coachType(t, s, "中文思路", idea)
	coachClick(t, s, "检查思路")
	waitForCoach(t, s, func() bool { return s.HasText("中文思路反馈") })
	if x := <-sent; x.Step != coach.Reason || x.Text != idea || x.Section != "Body 1" || x.Intent != "" || strings.Contains(x.Prompt(), essay) || strings.Contains(x.Prompt(), "secret sample") {
		t.Fatalf("bad scope %+v", x)
	}
	coachClick(t, s, "写成英文")
	if !s.HasText(idea) || s.HasText("中文思路反馈") || s.Checked("对照我的中文思路") {
		t.Fatal("lost local idea or implied sharing")
	}
	coachType(t, s, "英文试写", english)
	coachClick(t, s, "复制提问")
	if strings.Contains(s.Clipboard(), idea) || !strings.Contains(s.Clipboard(), english) || strings.Contains(s.Clipboard(), essay) {
		t.Fatal("unexpected clipboard context")
	}
	coachClick(t, s, "对照我的中文思路")
	coachClick(t, s, "检查英文")
	waitForCoach(t, s, func() bool { return s.HasText("英文试写反馈") })
	if x := <-sent; x.Step != coach.Express || x.Text != english || x.Intent != idea || strings.Contains(x.Prompt(), essay) {
		t.Fatalf("comparison scope %+v", x)
	}
	coachClick(t, s, "Body 2")
	if s.HasText(english) || s.HasText(idea) || !s.HasText("检查思路") {
		t.Fatal("trials mixed across paragraphs")
	}
	coachClick(t, s, "Body 1")
	if !s.HasText("英文试写反馈") {
		t.Fatal("feedback missing on return")
	}
	coachClick(t, s, "回到中文")
	coachType(t, s, "中文思路", "放学可以接孩子。")
	coachClick(t, s, "写成英文")
	if s.HasText("英文试写反馈") || s.Checked("对照我的中文思路") || first.english.text.Peek() != english {
		t.Fatal("changed idea reused permission or destroyed English")
	}
	coachClick(t, s, "返回提纲")
	coachClick(t, s, "展开思路")
	coachClick(t, s, "练习论证")
	if !s.HasText("回到中文") || a.activeAttempt().WritingTask2 != essay {
		t.Fatal("lost exercise or changed draft")
	}
	coachClick(t, s, "返回展开思路")
	coachClick(t, s, "Part 1")
	coachClick(t, s, "Writing coach")
	coachClick(t, s, "Body 1")
	if s.HasText("练习论证") || s.HasText("检查思路") || len(sent) != 0 {
		t.Fatal("leaked to Task 1")
	}
}

func TestArgumentTransfer(t *testing.T) {
	a, s := writingScreen(t, "single", func(context.Context, coach.Exercise) (coach.Hint, error) { panic("clipboard exercise called Codex") })
	for _, packID := range []string{"cam11-t1", "cam20-t2"} {
		dir := filepath.Join(a.Packs.RootDir, packID)
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
		other := pack.IeltsTest{ID: packID}
		other.Writing.Task2 = pack.WritingTask2{Prompt: "A different topic: summer holidays. What is their value? Why shorten them?", Instruction: "Explain both sides.", SampleAnswer: "OTHER ANSWER"}
		raw, err := json.Marshal(other)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "test.json"), raw, 0600); err != nil {
			t.Fatal(err)
		}
		a.Installed = append(a.Installed, pack.InstalledPack{Manifest: pack.Manifest{ID: packID, Kind: "full-test"}})
	}
	coachClick(t, s, "Writing coach")
	coachClick(t, s, "Body 1")
	coachClick(t, s, "练习论证")
	coachType(t, s, "中文思路", "私人原题草稿")
	coachClick(t, s, "换题再练")
	p := a.practiceCoach()
	original := p.arguments.bodies[0]
	if !s.HasText("Cam 20 Test 2") || !s.HasText("summer holidays") || p.arguments.current().Argument.Chain != original.Argument.Chain {
		t.Fatal("wrong transfer", s.Texts())
	}
	coachType(t, s, "中文思路", "缩短复习时间")
	coachClick(t, s, "复制提问")
	clip := s.Clipboard()
	for _, secret := range []string{"OTHER ANSWER", testQuestion, "私人原题草稿", "secret sample"} {
		if strings.Contains(clip, secret) {
			t.Fatalf("leaked %q in transfer", secret)
		}
	}
	if !strings.Contains(clip, "缩短复习时间") || !strings.Contains(clip, "summer holidays") || !strings.Contains(clip, "Body 2") {
		t.Error("missing transfer context")
	}
	coachClick(t, s, "返回原题")
	if p.arguments.current() != original || original.chinese.text.Peek() != "私人原题草稿" || a.ActiveTest.ID != "writing" {
		t.Fatal("transfer changed original")
	}
	coachClick(t, s, "换题再练")
	if p.arguments.current().chinese.text.Peek() != "缩短复习时间" {
		t.Fatal("lost transfer draft")
	}
	coachClick(t, s, "返回原题")
	coachClick(t, s, "Body 2")
	coachClick(t, s, "换题再练")
	if !s.HasText("自拟练习") {
		t.Error("expected labelled fallback without matching pack")
	}
}

func TestArgumentLibraryIsOptional(t *testing.T) {
	a, s := writingScreen(t, "single", func(context.Context, coach.Exercise) (coach.Hint, error) {
		panic("opening a worked example should be local")
	})
	coachClick(t, s, "Writing coach")
	coachClick(t, s, "Body 1")
	coachClick(t, s, "练习论证")
	coachType(t, s, "中文思路", "我的起点")
	p := a.practiceCoach().arguments
	original := p.current()
	coachClick(t, s, "12 组逻辑链")
	if s.HasText("就题分析") || !s.HasText("返回练习") {
		t.Fatal("should show only the twelve reusable paths")
	}
	for i, chain := range coach.Chains() {
		pattern := chain.Pattern()
		if !s.HasText(pattern.Path) {
			t.Fatal("missing path", chain)
		}
		coachClick(t, s, string(chain))
		alt := p.current()
		if alt.Argument != pattern.Practice || !s.HasText(pattern.Question) || s.HasText(testQuestion) || s.HasText(alt.Argument.Bridge) {
			t.Fatal("wrong practice prompt", chain)
		}
		if alt.Argument.FromResult && (!s.HasText(alt.Argument.Start) || !s.HasText(alt.Argument.Result)) {
			t.Fatal("a bridge exercise should supply both endpoints", chain)
		}
		if alt.chinese.text.Peek() != "" {
			t.Fatal("reused a draft from another example")
		}
		coachType(t, s, "中文思路", "试写"+string(chain))
		coachClick(t, s, "写成英文")
		coachClick(t, s, "常用搭配和例句")
		s.Advance(380 * time.Millisecond)
		if !s.HasText(pattern.Example) || !s.HasText(pattern.Phrases[0]) || !s.HasText(pattern.Frame) {
			t.Fatal("missing English guidance", chain)
		}
		if i+1 < len(coach.Chains()) {
			coachClick(t, s, "12 组逻辑链")
		}
	}
	coachClick(t, s, "12 组逻辑链")
	coachClick(t, s, string(coach.Chains()[0]))
	if !s.HasText("试写"+string(coach.Chains()[0])) || !s.HasText("回到中文") {
		t.Fatal("lost example on return")
	}
	coachClick(t, s, "返回原题")
	coachClick(t, s, "12 组逻辑链")
	coachClick(t, s, "返回练习")
	if p.current() != original || original.chinese.text.Peek() != "我的起点" || a.activeAttempt().WritingTask2 != "" {
		t.Fatal("browsing changed the original")
	}
}

func TestArgumentCancellationAndTarget(t *testing.T) {
	for _, nav := range []string{"Body 2", "12 组逻辑链", "换题再练", "返回提纲", "检查句子", "Part 1", "目标分"} {
		t.Run(nav, func(t *testing.T) {
			done := make(chan struct{})
			a, s := writingScreen(t, "single", func(ctx context.Context, x coach.Exercise) (coach.Hint, error) {
				<-ctx.Done()
				close(done)
				return coach.Hint{Focus: "旧的反馈", Next: "旧的提示"}, nil
			})
			coachClick(t, s, "Writing coach")
			coachClick(t, s, "Body 1")
			coachClick(t, s, "练习论证")
			coachType(t, s, "中文思路", "我的理由")
			coachClick(t, s, "检查思路")
			p := a.practiceCoach()
			trial := p.arguments.current()
			if nav == "目标分" {
				coachClick(t, s, "选择目标分数")
				coachClick(t, s, "7.0")
				if !s.HasText(trial.Argument.Ask(7)) || p.training.Peek() != p.arguments {
					t.Fatal("band change did not update the exercise")
				}
			} else {
				coachClick(t, s, nav)
			}
			waitForCoach(t, s, func() bool {
				select {
				case <-done:
					return true
				default:
					return false
				}
			})
			s.Frame()
			if trial.chinese.cancel != nil || trial.chinese.hint.Focus != "" || trial.chinese.text.Peek() != "我的理由" {
				t.Fatal("stale feedback or lost trial")
			}
			if nav == "Body 2" {
				coachClick(t, s, "返回提纲")
				if p.exercise().Section != "Body 2" {
					t.Fatal("outline went back to the wrong body")
				}
			}
		})
	}
}

func TestArgumentUsesGeneratedPlan(t *testing.T) {
	l := practiceLesson()
	l.Reasoning = &coach.Reasoning{Reading: "先分清选择权和义务。"}
	for _, chain := range coach.Chains()[:3] {
		l.Reasoning.Bodies = append(l.Reasoning.Bodies, chain.Pattern().Practice)
	}
	third := l.Paragraphs[2]
	third.Role, third.Task, third.Frame = "Body 3", "最后一问", "The third [example]."
	l.ThirdReason = "补充第三问。"
	l.Paragraphs = append(l.Paragraphs[:3], third, l.Paragraphs[3])
	sent := make(chan coach.Exercise, 1)
	a, s := writingScreen(t, "single", func(_ context.Context, e coach.Exercise) (coach.Hint, error) {
		if e.Mode != coach.Guided {
			panic("automatic request")
		}
		sent <- e
		return coach.Hint{Lesson: l}, nil
	})
	coachClick(t, s, "Writing coach")
	coachClick(t, s, "Body 1")
	coachClick(t, s, "练习论证")
	coachType(t, s, "中文思路", "先在离线提纲里写")
	coachClick(t, s, "写成英文")
	coachType(t, s, "英文试写", "My first trial.")
	coachClick(t, s, "对照我的中文思路")
	coachClick(t, s, "返回提纲")
	coachClick(t, s, "Introduction")
	coachClick(t, s, "生成分段练习")
	waitForCoach(t, s, func() bool { return s.HasText(l.Reasoning.Reading) })
	if prompt := (<-sent).Prompt(); strings.Contains(prompt, "先在离线提纲里写") || strings.Contains(prompt, "My first trial.") {
		t.Fatal("local drafts sent when generating")
	}
	coachClick(t, s, "Body 1")
	coachClick(t, s, "练习论证")
	first := a.practiceCoach().training.Peek().current()
	if first.chinese.text.Peek() != "先在离线提纲里写" || first.english.text.Peek() != "My first trial." || first.english.intent.Peek() {
		t.Fatal("drafts must carry over to the generated plan, consent must not")
	}
	coachClick(t, s, "Body 3")
	p := a.practiceCoach()
	course := p.entries[coach.Guided].course.Peek()
	if p.training.Peek() != course.arguments || !s.HasText(l.Reasoning.Bodies[2].Given()) {
		t.Fatal("missing generated third recommendation")
	}
	coachType(t, s, "中文思路", "第三段的私人想法")
	coachClick(t, s, "写成英文")
	coachType(t, s, "英文试写", "My private trial.")
	coachClick(t, s, "常用搭配和例句")
	s.Advance(380 * time.Millisecond)
	if !s.HasText(third.Frame) || !s.HasText(third.Verbs[1]) {
		t.Fatal("not using the generated frame")
	}
	coachClick(t, s, "返回提纲")
	if !s.HasText(third.Task) || strings.Contains(p.exercise().Prompt(), "私人想法") || strings.Contains(p.exercise().Prompt(), "private trial") {
		t.Fatal("wrong paragraph or included drafts in regeneration")
	}
	short := practiceLesson()
	short.Reasoning = &coach.Reasoning{Reading: "两个问题", Bodies: l.Reasoning.Bodies[:2]}
	two := newArgumentPractice(short.Reasoning, p.arguments)
	three := newArgumentPractice(l.Reasoning, two)
	got := three.bodies[2]
	if got.chinese.text.Peek() != "第三段的私人想法" || got.english.text.Peek() != "My private trial." || got.english.intent.Peek() {
		t.Fatal("lost the third trial or carried over consent")
	}
}
