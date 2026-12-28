//go:build !js && !ios && !android

package coach

import (
	"os"
	"testing"
)

// Explicit opt-in. The normal test suite never contacts Codex or uses quota.
func TestLocalCodex(t *testing.T) {
	if os.Getenv("PREP9_TEST_CODEX") != "1" {
		t.Skip("set PREP9_TEST_CODEX=1 to test a synthetic exercise with the installed Codex CLI")
	}
	ask := LocalCodex()
	if ask == nil {
		t.Fatal("Codex not found")
	}
	for _, tc := range []struct {
		name     string
		exercise Exercise
	}{
		{"idea", Exercise{Task: 2, Mode: Sentence, Text: "远程办公节省通勤时间，但新人更难向同事学习。重点是新人的困难。"}},
		{"next", Exercise{Task: 2, Mode: Develop, Text: "New employees may find it harder to learn from their colleagues when working remotely."}},
		{"review", Exercise{Task: 2, Mode: Review, Intent: "远程办公虽然方便，却让新人少了学习的机会。", Text: "Although remote work is convenient, but new employees have fewer opportunities to learn."}},
		{"chart", Exercise{Task: 1, Mode: Sentence, Text: "我想比较两个地区的变化，写成一句。"}},
		{"table6", Exercise{Task: 1, Mode: Guided, Band: 6, Question: "The table shows how the proportion of visitors arriving by bus changed. Summarise the main features.", Tables: "Year | 2010 | 2020\nBus | 20% | 35%", Text: "我总是弄混上升到和上升了。"}},
		{"essay7", Exercise{Task: 2, Mode: Guided, Band: 7, Question: "Some cities want to make buses free. Why might cities do this? Do the advantages outweigh the disadvantages?"}},
		{"essay3", Exercise{Task: 2, Mode: Guided, Band: 6, Question: "More people now work from home. Why is this happening? What are the effects on families? How can employers support these workers?"}},
		{"idea6", Exercise{Task: 2, Mode: Review, Band: 6, Section: "Body 1", Skill: "解释原因", Intent: "解释免费公共交通如何减轻通勤压力。", Text: "交通免费了，对低收入家庭特别有帮助。"}},
		{"check6", Exercise{Task: 1, Mode: Review, Band: 6, Section: "Body 2", Skill: "描述比例变化", Intent: "2010 到 2020 年，坐公交的游客比例从 20% 增加到 35%。写出上升幅度和终值。", Text: "The proportion of visitors travelling by bus rose by 15% to 35% between 2010 and 2020."}},
		{"clear6", Exercise{Task: 2, Mode: Review, Band: 6, Section: "Introduction", Skill: "表态并给出一个理由", Intent: "用一句话说明你是否支持免费公交及一个原因。", Text: "I support free public transport because it helps low-income workers save money."}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h, err := ask(t.Context(), tc.exercise)
			if err != nil {
				t.Fatal(err)
			}
			if tc.exercise.Mode == Guided {
				if h.Lesson == nil || !h.Lesson.valid(tc.exercise.Task) {
					t.Fatal("invalid lesson")
				}
				expected := 4
				if tc.name == "essay3" {
					expected = 5
				}
				if len(h.Lesson.Paragraphs) != expected {
					t.Errorf("got %d paragraphs, want %d", len(h.Lesson.Paragraphs), expected)
				}
				t.Logf("%+v", *h.Lesson)
				return
			}
			if h.Focus == "" || h.Next == "" || tc.exercise.Mode != Review && h.Example != "" {
				t.Fatalf("invalid response: %+v", h)
			}
			t.Logf("%+v", h)
		})
	}
}
