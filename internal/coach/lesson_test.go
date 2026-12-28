package coach

import (
	"strings"
	"testing"
)

func TestExcerptUsesSelectionOrSentence(t *testing.T) {
	for _, tc := range []struct {
		draft      string
		start, end int
		want       string
	}{
		{"", 0, 0, ""},
		{"   ", 20, 20, ""},
		{"文字。The rate rose by 2.5%. More.", 4, 4, "The rate rose by 2.5%."},
		{"🍏 新人。Work from home.", 4, 2, "新人"},
		{"  Part of a thought  ", -2, 85, "Part of a thought"},
		{"Draft. Next?", 6, 6, "Draft."},
		{"Draft. Next?", 7, 7, "Next?"},
		{"First. Next!   ", 15, 15, "Next!"},
		{"First.\nSecond line", 10, 10, "Second line"},
		{"中文。第二句！", 3, 3, "第二句！"},
		{"First. Second.", 3, 12, "st. Secon"},
	} {
		if got := Excerpt(tc.draft, tc.start, tc.end); got != tc.want {
			t.Errorf("Excerpt(%q, %d, %d) = %q, want %q", tc.draft, tc.start, tc.end, got, tc.want)
		}
	}
}

func TestExerciseScopeAndLimits(t *testing.T) {
	for _, e := range []Exercise{
		{Task: 0, Text: "abc"}, {Task: 2, Mode: 9, Text: "abc"}, {Task: 1, Text: " \n "},
		{Task: 2, Text: strings.Repeat("文", MaxText+1)},
		{Task: 1, Mode: Review, Text: "只写中文"},
		{Task: 1, Mode: Develop, Question: " "},
		{Task: 2, Text: "abc", Intent: "a different mode"},
		{Task: 2, Mode: Review, Text: "abc", Intent: strings.Repeat("文", MaxText+1)},
		{Task: 1, Mode: Develop, Question: strings.Repeat("a", 3001)},
	} {
		if e.Validate() == nil {
			t.Errorf("accepted invalid task %d mode %d", e.Task, e.Mode)
		}
	}
	for _, e := range []Exercise{
		{Task: 1, Text: strings.Repeat("文", MaxText)}, {Task: 2, Mode: Develop, Question: "Give a reason."},
		{Task: 2, Mode: Review, Text: "I agree.", Intent: "同意"},
	} {
		if err := e.Validate(); err != nil {
			t.Fatal(err)
		}
	}
}

func TestPromptMatchesChosenExercise(t *testing.T) {
	for _, tc := range []struct {
		e    Exercise
		want string
	}{
		{Exercise{Task: 1, Mode: Sentence, Text: "城市之间的差异"}, "你看不到图表"},
		{Exercise{Task: 2, Mode: Develop, Text: "I agree."}, "下一句"},
		{Exercise{Task: 2, Mode: Review, Text: "Too many cars.", Intent: "私家车过多", Question: "Explain a cause."}, "对照原意"},
	} {
		e := tc.e
		for _, prompt := range []string{e.Prompt(), e.structuredPrompt()} {
			for _, word := range []string{tc.want, e.Text, e.Intent, e.Question} {
				if !strings.Contains(prompt, word) {
					t.Errorf("missing %q in %q", word, prompt)
				}
			}
		}
		if strings.Contains(e.Prompt(), "JSON") || strings.Contains(e.Prompt(), "learnerText") {
			t.Error("clipboard prompt requires internal format")
		}
		if !strings.Contains(e.structuredPrompt(), "example") {
			t.Error("missing reference rules")
		}
	}
}

func TestWarmupsArePickedByTaskAndBand(t *testing.T) {
	for task, topics := range map[int][]Topic{1: {Map, Process, Line, Bar, Pie, Table, Mixed, Data}, 2: {Essay, Opinion, Discuss, Solution, TwoPart, Balance, ProsCons, Evaluate}} {
		for _, topic := range topics {
			six, seven := Warmup(task, topic, 6), Warmup(task, topic, 7)
			if six.Focus == seven.Focus || six.Next == "" || !strings.Contains(six.Frame, "[") || !strings.Contains(six.Frame, "]") || len(six.Chunks) < 2 {
				t.Errorf("incomplete exercise: %s %+v", topic, six)
			}
		}
	}
}
