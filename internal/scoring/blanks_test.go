package scoring

import (
	"testing"

	"github.com/jiayx/prep9/internal/pack"
)

func TestTwoInputsInOneScoreSlot(t *testing.T) {
	q := pack.ExamQuestion{Number: 6, Type: "fill", Prompt: "_____ or _____", Answers: []string{"blue", "green"}}
	value := SetBlankValue("", 1, 2, "green")
	if BlankValue(value, 0, 2) != "" || BlankValue(value, 1, 2) != "green" || !isCorrect(q, value) {
		t.Fatal("lost the second field or failed to accept one valid alternative")
	}
	value = SetBlankValue(value, 0, 2, "blue")
	details, correct := scoreGroup(pack.QuestionGroup{Questions: []pack.ExamQuestion{q}}, map[int]string{6: value})
	if correct != 1 || len(details) != 1 || details[0].UserAnswer != "blue / green" {
		t.Fatal("expected a single point and both values in review", details)
	}
	if isCorrect(q, SetBlankValue(value, 0, 2, "wrong")) {
		t.Fatal("ignored an incorrect input")
	}
	if SetBlankValue(SetBlankValue(value, 1, 2, ""), 0, 2, "") != "" {
		t.Fatal("clearing both inputs should leave the item unanswered")
	}
}
