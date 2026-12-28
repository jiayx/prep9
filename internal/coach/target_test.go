package coach

import (
	"fmt"
	"math"
	"strings"
	"testing"
)

func TestTargetAndPriorities(t *testing.T) {
	for _, b := range []float64{0, 3.5, 6.2, 9.5, math.NaN(), math.Inf(1)} {
		if Target(b) != 6 || Priority(b) != Priority(6) {
			t.Errorf("bad default for %v", b)
		}
	}
	seen := map[string]bool{}
	for b := 4.0; b <= 9; b += 0.5 {
		if Target(b) != b || Priority(b) == "" || seen[Priority(b)] {
			t.Errorf("missing distinct goal for %v", b)
		}
		seen[Priority(b)] = true
		for _, mode := range []Mode{Guided, Sentence, Develop, Review} {
			e := Exercise{Mode: mode, Task: 1, Band: b, Question: "Compare the two cities.", Text: "Bus fares rose."}
			for _, prompt := range []string{e.Prompt(), e.structuredPrompt()} {
				if !strings.Contains(prompt, fmt.Sprintf("目标 %.1f 分", b)) || !strings.Contains(prompt, Priority(b)) {
					t.Errorf("mode %d did not apply goal %g", mode, b)
				}
			}
		}
	}
	if !strings.Contains(targetBrief(6, 1), "常用动词") || !strings.Contains(targetBrief(6, 2), "一层从句") || strings.Contains(targetBrief(6, 2), "反例") {
		t.Fatal("wrong priorities for 6.0")
	}
}

func TestChooseTopic(t *testing.T) {
	for _, tc := range []struct {
		task    int
		kind, q string
		want    Topic
	}{
		{1, "image", "The charts below show how people travelled.", Data},
		{1, "image", "The graph shows stable growth.", Data},
		{1, "image", "The illustration below shows how glass bottles are reused.", Process},
		{1, "image", "The illustration shows how many bottles are reused.", Data},
		{1, "image", "The bar diagram shows manufactured goods.", Bar},
		{1, "", "The line graph illustrates bus journeys.", Line},
		{1, "pie", "Sales by category.", Pie},
		{1, "", "The tables and pie charts summarise sales.", Mixed},
		{1, "", "The first table shows exports.", Table},
		{1, "", "The diagram shows the floor plan of a library.", Map},
		{1, "", "The diagram below shows how a bottle is made.", Process},
		{2, "", "To what extent do you agree or disagree?", Opinion},
		{2, "", "Discuss both views and give your opinion.", Discuss},
		{2, "", "Do the advantages outweigh the disadvantages?", Balance},
		{2, "", "What are the advantages and disadvantages of this change?", ProsCons},
		{2, "", "Why is this happening? What can be done?", Solution},
		{2, "", "Why do cities do this? Do the advantages outweigh the disadvantages?", TwoPart},
		{2, "", "Is this a positive or a negative development?", Evaluate},
		{2, "", "Explain your answer.", Essay},
	} {
		if got := TopicFor(tc.task, tc.kind, tc.q); got != tc.want {
			t.Errorf("TopicFor(%q)=%s, want %s", tc.q, got, tc.want)
		}
	}
}

func TestGuidedMaterials(t *testing.T) {
	e := Exercise{Task: 1, Mode: Guided, Question: "Compare the two regions.", Topic: Mixed,
		Tables: "Sales | 25", Figures: &Figures{Count: 2, Read: func(int) ([]byte, error) { t.Fatal("preview read a file"); return nil, nil }}}
	if err := e.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, prompt := range []string{e.Prompt(), e.structuredPrompt()} {
		for _, part := range []string{e.Question, e.Tables, "2 张图", "Introduction → Overall → Body 1 → Body 2", "常用", "组合图表"} {
			if !strings.Contains(prompt, part) {
				t.Errorf("missing %q", part)
			}
		}
	}
	if strings.Contains(e.Prompt(), "JSON") || strings.Contains(e.Prompt(), "learnerText") || strings.Contains(e.structuredPrompt(), "Read") {
		t.Fatal("internal fields in prompt")
	}
	e.Task = 2
	if e.Validate() == nil {
		t.Fatal("allowed visual on essay")
	}
	e.Task = 1
	e.Tables = strings.Repeat("数", 12001)
	if e.Validate() == nil {
		t.Fatal("oversized table")
	}
	check := Exercise{Task: 1, Mode: Review, Band: 6, Text: "The rate rose by 20%.", Intent: "描述增加了几个百分点。", Section: "Body 1", Skill: "变化幅度"}
	for _, part := range []string{check.Text, check.Intent, check.Skill, "单位", "正确时 practice 必须为空"} {
		if !strings.Contains(check.structuredPrompt(), part) {
			t.Error("missing feedback instruction", part)
		}
	}
}
