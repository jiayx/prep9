package coach

import (
	"slices"
	"strings"
	"testing"
)

func TestAcademicOutlines(t *testing.T) {
	for _, tc := range []struct {
		task           int
		kind, question string
		topic          Topic
	}{
		{1, "line", "", Line}, {1, "bar", "", Bar}, {1, "pie", "", Pie},
		{1, "table", "", Table}, {1, "map", "", Map}, {1, "mixed", "", Mixed},
		{1, "process", "", Process}, {1, "image", "Compare the two cities.", Data},
		{2, "", "Do you agree or disagree?", Opinion},
		{2, "", "Discuss both views.", Discuss},
		{2, "", "What are the advantages and disadvantages?", ProsCons},
		{2, "", "Do the benefits outweigh the costs?", Balance},
		{2, "", "What are the problems? What can be done?", Solution},
		{2, "", "Is it a positive or negative change?", Evaluate},
		{2, "", "Why is that? How does it affect people?", TwoPart},
		{2, "", "Explain your answer.", Essay},
	} {
		t.Run(string(tc.topic), func(t *testing.T) {
			o := OutlineFor(tc.task, "", tc.kind, tc.question)
			want := []string{"Introduction", "Overall", "Body 1", "Body 2"}
			if tc.task == 2 {
				want = []string{"Introduction", "Body 1", "Body 2", "Conclusion"}
			}
			if o.Topic != tc.topic || len(o.Paragraphs) != len(want) {
				t.Fatalf("outline %+v", o)
			}
			for i, p := range o.Paragraphs {
				if want[i] != p.Role || p.Focus == "" {
					t.Errorf("missing step %d %+v", i, p)
				}
				verifyOpenings(t, o, p.Role)
			}
			if tc.task == 2 {
				verifyOpenings(t, o, "Body 3")

			}
		})
	}
}

func TestCambridgePlansRequireIDAndQuestion(t *testing.T) {
	if len(charts) != 44 {
		t.Fatal("missing Cambridge task")
	}
	for id, c := range charts {
		q := "The " + strings.ToUpper(c.match) + "  in question."
		o := OutlineFor(1, id, "image", q)
		if o.Topic != c.topic || o.Paragraphs[1].Focus != c.overall || o.Paragraphs[2].Focus != c.first ||
			o.Paragraphs[3].Focus != c.second || c.first == "" || c.second == "" || c.first == c.second || c.overall == "" {
			t.Errorf("incomplete groupings for %s", id)
		}
		for _, other := range []Outline{
			OutlineFor(1, id, "image", "Compare the cities."),
			OutlineFor(1, "different-test", "image", q),
			OutlineFor(2, id, "", q),
		} {
			if other.Paragraphs[1].Focus == c.overall {
				t.Fatalf("used unrelated task %s", id)
			}
		}
		if o.Example != nil && (o.Example.Source == "" || slices.Contains(o.Example.Focus[:], "")) {
			t.Fatal("incomplete example", id)
		}
	}
	if o := OutlineFor(1, "cam18-t3", "image", "The floor plan of a public library"); o.Example == nil || !strings.Contains(o.Example.Source, "132") {
		t.Fatal("missing matching library example")
	}
	if o := OutlineFor(1, "cam14-t4", "image", "A public park"); o.Example != nil {
		t.Fatal("unrelated example")
	}
}

func TestGuidedPracticeStartsAtChosenParagraph(t *testing.T) {
	for _, tc := range []struct {
		task    int
		section string
		allowed bool
	}{
		{1, "Overall", true}, {1, "Body 2", true}, {1, "Body 3", false}, {1, "Conclusion", false}, {2, "Overall", false}, {2, "Body 3", true}, {2, "Conclusion", true}, {2, "Free text", false},
	} {
		q := Exercise{Task: tc.task, Mode: Guided, Section: tc.section, Band: 6, Question: "Present the main points."}
		if (q.Validate() == nil) != tc.allowed {
			t.Fatalf("invalid role in exercise %+v", q)
		}
		if tc.allowed {
			if !strings.Contains(q.Prompt(), "从 "+tc.section+" 开始") || !strings.Contains(q.structuredPrompt(), tc.section) {
				t.Error("lost start paragraph", tc.section)
			}
			q.Mode, q.Text, q.Skill, q.Intent = Review, "不知道怎么比较这两个对象。", "练习比较", "比较两个对象。"
			if q.Validate() != nil || !strings.Contains(q.structuredPrompt(), "中文想法") {
				t.Error("Chinese trial rejected", tc.section)
			}
		}
	}
	e := Exercise{Task: 2, Mode: Guided, Question: "Why is it useful? Who benefits?"}
	for _, prompt := range []string{e.Prompt(), e.structuredPrompt()} {
		for _, part := range []string{"Introduction → Body 1 → Body 2 → Conclusion", "第三个", "Body 3", "不引入新论点", "不擅自替我决定"} {
			if !strings.Contains(prompt, part) {
				t.Error("missing", part)
			}
		}
	}
}

func TestTwoPartOutlinesMatchEachQuestion(t *testing.T) {
	for _, tt := range []struct{ q, first, second string }{
		{"Some people agree. Why is this happening? Is it a positive or negative change?", "One reason", "positive / negative"},
		{"What are the reasons for this? How can people find out more?", "One reason", "by ["},
		{"What is the value of this activity? What are the arguments in favour of less time on it?", "allows", "Supporters"},
		{"Why might this be the case? What are the disadvantages?", "One reason", "drawback"},
		{"To what extent do you agree? How important is exercise?", "partly agree", "important for"},
		{"Why do cities do this? Do its benefits outweigh the costs?", "One reason", "outweigh"},
	} {
		o := OutlineFor(2, "", "", tt.q)
		if o.Topic != TwoPart || !strings.Contains(o.Openings("Body 1", 6).Choices[0].Frame, tt.first) || !strings.Contains(o.Openings("Body 2", 6).Choices[0].Frame, tt.second) {
			t.Errorf("wrong division of %q, %+v", tt.q, o)
		}
	}
}

func verifyOpenings(t *testing.T, o Outline, role string) {
	t.Helper()
	for _, band := range []float64{4, 6, 6.5, 7, 9} {
		h := o.Openings(role, band)
		if strings.TrimSpace(h.Tip) == "" || len(h.Choices) != 3 {
			t.Fatalf("%s missing guidance", role)
		}
		for i, c := range h.Choices {
			if c.Use == "" || !strings.Contains(c.Frame, "[") || strings.Count(c.Frame, "[") != strings.Count(c.Frame, "]") ||
				strings.ContainsAny(c.Example, "[]{}") || !strings.HasSuffix(c.Example, ".") || len(strings.Fields(c.Example)) < 4 {
				t.Errorf("%s %g has incomplete opening %+v", role, band, c)
			}
			for _, prev := range h.Choices[:i] {
				if prev.Use == c.Use || prev.Frame == c.Frame || prev.Example == c.Example {
					t.Errorf("%s has duplicate alternatives %+v", role, c)
				}
			}
		}
	}
}

func TestOpeningChoicesReflectQuestion(t *testing.T) {
	for _, tt := range []struct {
		task                       int
		kind, question, role, part string
	}{
		{1, "line", "Prices in three sectors during 2014.", "Introduction", "during [年份]"},
		{1, "line", "Figures for five countries from 2000 to 2020.", "Introduction", "compares"},
		{1, "line", "Estimated trends with projections for 2040.", "Introduction", "projected"},
		{1, "pie", "The charts show current spending by group.", "Introduction", "charts compare"},
		{1, "pie", "The charts show shares in 2001 and 2019.", "Introduction", "breakdown"},
		{1, "map", "The maps show a village in 1990 and 2010.", "Introduction", "as it was"},
		{1, "map", "The town now and its proposed layout.", "Introduction", "proposed layout"},
		{1, "map", "The planned expansion of a sports centre.", "Body 2", "will be converted"},
		{1, "map", "The map shows two possible sites.", "Introduction", "possible sites"},
		{1, "process", "The diagram shows the life cycle of an insect.", "Introduction", "life cycle"},
		{1, "process", "The diagram shows the life cycle of a butterfly.", "Overall", "cycle repeats"},
		{1, "process", "The formation of a desert.", "Body 1", "begins when"},
		{1, "process", "The diagram shows how solar energy is used to produce electricity.", "Introduction", "is used to produce"},
		{1, "process", "The diagram shows how glass is recycled.", "Introduction", "stages involved"},
		{1, "table", "The first table shows totals.", "Introduction", "other tables"},
		{1, "mixed", "The table gives totals. The charts show the breakdown.", "Introduction", "charts compare"},
		{2, "", "What problems does this cause? What solutions can you suggest?", "Body 1", "problem caused"},
		{2, "", "What are the reasons for this? How can people do it?", "Introduction", "by ["},
		{2, "", "Why is this happening? Do the advantages outweigh the disadvantages?", "Introduction", "outweigh"},
		{2, "", "Is it positive or negative?", "Conclusion", "development"},
		{2, "", "Discuss both views and give your opinion.", "Body 2", "Others, however,"},
		{2, "", "Do the benefits outweigh the costs?", "Conclusion", "On balance"},
	} {
		o := OutlineFor(tt.task, "", tt.kind, tt.question)
		verifyOpenings(t, o, tt.role)
		if got := o.Openings(tt.role, 6).Choices[0].Frame; !strings.Contains(got, tt.part) {
			t.Errorf("%q %s first suggested %q, expected %q", tt.question, tt.role, got, tt.part)
		}
	}
}
