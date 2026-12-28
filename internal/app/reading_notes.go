package app

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/jiayx/prep9/internal/pack"
	"github.com/jiayx/prep9/internal/state"
)

func forEachNoteLine(g *pack.QuestionGroup, visit func(key, line string, boldRunes int)) {
	for bi, block := range g.NotesBlocks {
		if block.Heading != "" {
			boldRunes := utf8.RuneCountInString(block.Heading)
			if block.HeadingBoldRunes != nil {
				boldRunes = *block.HeadingBoldRunes
			}
			visit(fmt.Sprintf("%s-nh-%d", g.ID, bi), block.Heading, boldRunes)
		}
		for li, text := range block.Bullets {
			marker := "• "
			if g.Layout == "flowchart" {
				marker = "↓ "
				if li == 0 {
					marker = ""
				}
			}
			visit(fmt.Sprintf("%s-nb-%d-%d", g.ID, bi, li), marker+text, 0)
		}
	}
}

// Changing a plain fill row to a note may add a bullet or move a heading.
// Attach a highlight only to a uniquely matching quote in the same question.
// Keep ambiguous notes in the notebook rather than highlighting unrelated text.
func alignReadingNotes(test *pack.IeltsTest, annotations []state.Annotation) {
	for _, passage := range test.Reading.Passages {
		for _, g := range passage.Groups {
			forEachNoteLine(&g, func(key, line string, _ int) {
				text, nums, _ := parseBlankTemplate(line)
				for _, n := range nums {
					fill := fmt.Sprintf("reading-p%d-fill-%d", passage.PartNumber, n)
					for i, ann := range annotations {
						if ann.ContainerID != fill && !strings.HasPrefix(ann.ContainerID, fill+"-s") {
							continue
						}
						quote := strings.TrimSpace(ann.Text)
						if quote == "" || strings.Count(text, quote) != 1 {
							continue
						}
						start := strings.Index(text, quote)
						annotations[i].ContainerID = key
						annotations[i].StartOffset = utf8.RuneCountInString(text[:start])
						annotations[i].EndOffset = annotations[i].StartOffset + utf8.RuneCountInString(quote)
					}
				}
			})
		}
	}
}
