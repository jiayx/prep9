package coach

import (
	"strings"
	"testing"
)

func TestArgumentLibrary(t *testing.T) {
	if len(essays) != 44 || len(patterns) != 13 || len(Chains()) != 12 {
		t.Fatalf("got %d tasks and %d paths including open reasoning", len(essays), len(patterns))
	}
	coverage := map[Chain]int{}
	for id, c := range essays {
		question := "Sample " + strings.ToUpper(c.match) + "."
		r := OutlineFor(2, id, "", question).Reasoning
		if !r.valid(2) || r.Reading != c.reading {
			t.Fatalf("missing reasoning for %s: %+v", id, r)
		}
		if OutlineFor(1, id, "", question).Reasoning != nil || OutlineFor(2, id, "", "An unrelated question").Reasoning.Reading == c.reading {
			t.Fatal("matched unrelated question", id)
		}
		for _, arg := range r.Bodies {
			if _, ok := arg.WithQuestion(id, "Unrelated"); ok {
				t.Fatal("unrelated transfer", id)
			}
			other := ""
			for next, entry := range essays {
				if next == id || !arg.CanPractiseWith(next) {
					continue
				}
				x, ok := arg.WithQuestion(next, entry.match)
				if ok && x.Argument.Chain == arg.Chain && x.Argument != arg && x.Question == entry.match && x.Reading == entry.reading && x.Role != "" && strings.HasPrefix(x.Source, "Cam ") {
					if arg.Chain == direct && arg.FromResult != x.Argument.FromResult {
						t.Errorf("lost the reasoning direction for %s", id)
					}
					other = next
					break
				}
			}
			if other == "" {
				t.Fatalf("no different real question for %s / %s", id, arg.Chain)
			}
			coverage[arg.Chain]++
		}
	}
	seen := map[Chain]bool{}
	for _, name := range chainNames() {
		pat := name.Pattern()
		a := pat.Practice
		if seen[name] || name != a.Chain || coverage[name] < 2 || pat.Phrases[0] == "" || pat.Phrases[1] == "" ||
			strings.Count(pat.Path, "→") != 2 || pat.Check == "" || pat.Example == "" || !strings.Contains(pat.Frame, "[") ||
			a.Transfer().Source != "自拟练习" || a.Transfer().Question == "" {
			t.Errorf("incomplete pattern %s", name)
		}
		seen[name] = true
		if a.Ask(6) == a.Ask(7) || a.English(6) == a.English(7) || !strings.Contains(a.English(6), "[") {
			t.Errorf("no band adaptation %s", name)
		}
	}
}

func TestUnknownEssayStartsWithTheQuestion(t *testing.T) {
	q := "Why do some people change jobs? What are the effects on families?"
	r := OutlineFor(2, "cam20-t2", "", q).Reasoning
	for _, a := range r.Bodies {
		e := a.Exercise(Reason, 6, q, "Body 1", "先分析原因。")
		if a.Chain != direct || a.Premise() != "" || !strings.Contains(e.Skill, "本段任务") || strings.Contains(e.Skill, "暑假") ||
			strings.Contains(e.Skill, "居家办公") || !strings.Contains(a.Ask(6), "具体") {
			t.Fatalf("invented facts on an unknown topic: %+v", e)
		}
	}
	q = "Some companies let employees work from home. Do the benefits outweigh the costs?"
	r = OutlineFor(2, "custom", "", q).Reasoning
	if !r.valid(2) || r.Bodies[0].Chain != teamwork || r.Bodies[1].Chain != timeSaved {
		t.Fatalf("wrong order for weighing costs against benefits: %+v", r)
	}
}

func TestArgumentQuestionDirections(t *testing.T) {
	for _, chain := range Chains() {
		a := chain.Pattern().Practice
		for _, backwards := range []bool{false, true} {
			a.FromResult = backwards
			x := a.Exercise(Reason, 6, a.Transfer().Question, "Body 1", "试试这条思路")
			for _, prompt := range []string{x.Prompt(), x.structuredPrompt()} {
				if !strings.Contains(prompt, a.Start) || strings.Contains(prompt, a.Bridge) || strings.Contains(prompt, a.Result) != backwards {
					t.Fatalf("%s backwards=%v shared the wrong steps", chain, backwards)
				}
			}
		}
	}
}

func TestArgumentExercises(t *testing.T) {
	arg := patterns[timeSaved].Practice
	q := "Should employees work from home?"
	zh := arg.Exercise(Reason, 6, q, "Body 1", "居家办公能让一家人相处更久。")
	en := arg.Exercise(Express, 7, q, "Body 2", "There is more time for family meals.")
	en.Intent = zh.Text
	for _, e := range []Exercise{zh, en} {
		if err := e.Validate(); err != nil {
			t.Fatal(err)
		}
		for _, prompt := range []string{e.Prompt(), e.structuredPrompt()} {
			for _, s := range []string{q, e.Text, e.Section, string(arg.Chain), arg.Given(), e.Intent, "中间"} {
				if !strings.Contains(prompt, s) {
					t.Errorf("missing %q in %s", s, prompt)
				}
			}
			if strings.Contains(prompt, arg.Bridge) {
				t.Fatal("included hidden solution")
			}
		}
	}
	if !strings.Contains(zh.Prompt(), "不做英译") || !strings.Contains(en.Prompt(), "对照") || strings.Contains(en.Prompt(), "JSON") {
		t.Fatal("wrong step guidance")
	}
	for _, change := range []func(*Exercise){
		func(e *Exercise) { e.Task = 1 }, func(e *Exercise) { e.Section = "Introduction" }, func(e *Exercise) { e.Section = "" },
		func(e *Exercise) { e.Question = "" }, func(e *Exercise) { e.Text = " " }, func(e *Exercise) { e.Text = strings.Repeat("文", 801) },
		func(e *Exercise) { e.Intent = "should not be included" }, func(e *Exercise) { e.Step = Express }, func(e *Exercise) { e.Step = "other" },
		func(e *Exercise) { e.Mode = Guided }, func(e *Exercise) { e.Skill = "" },
	} {
		bad := zh
		change(&bad)
		if bad.Validate() == nil {
			t.Errorf("accepted %+v", bad)
		}
	}
}

func TestArgumentCoachingOnlyForTaskTwo(t *testing.T) {
	for _, mode := range []Mode{Guided, Develop} {
		e := Exercise{Task: 2, Mode: mode, Question: "Discuss both views.", Band: 6}
		for _, prompt := range []string{e.Prompt(), e.structuredPrompt()} {
			for name := range patterns {
				if !strings.Contains(prompt, string(name)) {
					t.Errorf("missing %s", name)
				}
			}
		}
		e.Task = 1
		if strings.Contains(e.Prompt(), "逻辑链") || strings.Contains(e.structuredPrompt(), "reasoning.reading") {
			t.Fatal("included essay material in chart task")
		}
	}
}
