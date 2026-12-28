//go:build !js && !ios && !android

package coach

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"image"
	"image/png"
	"os"
	"strings"
	"testing"
)

func TestLessonRequiresOrderedParagraphs(t *testing.T) {
	makeLesson := func(task int, third bool) Lesson {
		l := Lesson{Title: "  分组  "}
		if task == 2 {
			l.Reasoning = essays["cam11-t1"].plan()
			if third {
				l.Reasoning.Bodies = append(l.Reasoning.Bodies, patterns[community].Practice)
			}
		}
		if third {
			l.ThirdReason = "第三个独立设问需要回应。"
		}
		for _, name := range roles(task, third) {
			l.Paragraphs = append(l.Paragraphs, Paragraph{Role: name, Focus: "比较", Task: "练习 " + name, Frame: "[A] exceeds [B].", Verbs: []string{"exceed", "stand at"}, Example: "Sales exceeded 500."})
		}
		return l
	}
	decode := func(l Lesson, task int) (Hint, error) {
		raw, err := json.Marshal(l)
		if err != nil {
			t.Fatal(err)
		}
		return decodeHint(raw, Exercise{Mode: Guided, Task: task})
	}
	for _, tc := range []struct {
		task  int
		third bool
	}{{1, false}, {2, false}, {2, true}} {
		l := makeLesson(tc.task, tc.third)
		h, err := decode(l, tc.task)
		if err != nil || h.Lesson == nil || h.Lesson.Title != "分组" || len(h.Lesson.Paragraphs) != len(l.Paragraphs) {
			t.Fatalf("incomplete lesson %+v, %v", h, err)
		}
		if _, err := decode(l, 3-tc.task); !errors.Is(err, errFormat) {
			t.Fatal("cross-task structure accepted")
		}
	}
	for _, change := range []func(*Lesson){
		func(l *Lesson) { l.Paragraphs = l.Paragraphs[:3] },
		func(l *Lesson) { l.Paragraphs[1], l.Paragraphs[3] = l.Paragraphs[3], l.Paragraphs[1] },
		func(l *Lesson) { l.Paragraphs[2].Task = l.Paragraphs[1].Task + " " },
		func(l *Lesson) { l.Paragraphs[3].Verbs = []string{"exceed"} },
		func(l *Lesson) { l.Paragraphs[0].Frame = " " },
		func(l *Lesson) { l.Paragraphs[1].Focus = strings.Repeat("长", 101) },
		func(l *Lesson) { l.Paragraphs[2].Example = "Line.\nAnother line." },
		func(l *Lesson) { l.ThirdReason = "不需要的第三段" },
	} {
		bad := makeLesson(1, false)
		change(&bad)
		if _, err := decode(bad, 1); !errors.Is(err, errFormat) {
			t.Fatal("invalid lesson accepted")
		}
	}
	l := makeLesson(2, true)
	l.ThirdReason = " "
	if _, err := decode(l, 2); !errors.Is(err, errFormat) {
		t.Fatal("third body without reason accepted")
	}
	for _, change := range []func(*Lesson){
		func(l *Lesson) { l.Reasoning = nil },
		func(l *Lesson) { l.Reasoning.Reading = " " },
		func(l *Lesson) { l.Reasoning.Bodies = l.Reasoning.Bodies[:1] },
		func(l *Lesson) { l.Reasoning.Bodies = append(l.Reasoning.Bodies, patterns[community].Practice) },
		func(l *Lesson) { l.Reasoning.Bodies[0].Chain = "unknown" },
		func(l *Lesson) { l.Reasoning.Bodies[0].Start = strings.Repeat("文", 101) },
		func(l *Lesson) { l.Reasoning.Bodies[0].Bridge = " \n" },
		func(l *Lesson) { l.Reasoning.Bodies[0].Result = l.Reasoning.Bodies[0].Start },
		func(l *Lesson) { l.Reasoning.Bodies[1] = l.Reasoning.Bodies[0] },
	} {
		bad := makeLesson(2, false)
		change(&bad)
		if _, err := decode(bad, 2); !errors.Is(err, errFormat) {
			t.Errorf("bad reasoning accepted: %+v", bad.Reasoning)
		}
	}
}

func TestArgumentFeedbackMatchesTheStep(t *testing.T) {
	raw := []byte(`{"focus":"省了时间。","next":"谁用这段时间做了什么？","frame":"[Someone] can ...","chunks":["save time"],"example":"A sentence.","practice":"Unrelated practice."}`)
	ex := Exercise{Mode: Review, Step: Reason}
	h, err := decodeHint(raw, ex)
	if err != nil || h.Focus == "" || h.Next == "" || h.Frame != "" || h.Practice != "" || h.Example != "" || len(h.Chunks) > 0 {
		t.Fatalf("wrong Chinese feedback %+v %v", h, err)
	}
	ex.Step = Express
	h, err = decodeHint(raw, ex)
	if err != nil || h.Frame == "" || len(h.Chunks) == 0 || h.Example == "" || h.Practice != "" {
		t.Fatalf("wrong English feedback %+v %v", h, err)
	}
}

func TestFigurePreparation(t *testing.T) {
	const suffix = "unrelated metadata"
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 7, 4))); err != nil {
		t.Fatal(err)
	}
	buf.WriteString(suffix)
	reads := 0
	f := Figures{Count: 2, Read: func(i int) ([]byte, error) {
		if reads != i {
			t.Errorf("read %d, expected %d", i, reads)
		}
		reads++
		return buf.Bytes(), nil
	}}
	files, err := f.prepare(t.Context(), t.TempDir())
	if err != nil || len(files) != 2 || reads != 2 {
		t.Fatalf("figures %v, %v", files, err)
	}
	for _, name := range files {
		data, err := os.ReadFile(name)
		if err != nil || bytes.Contains(data, []byte(suffix)) {
			t.Fatal("expected only the chart pixels", err)
		}
		im, err := png.Decode(bytes.NewReader(data))
		if err != nil || im.Bounds().Dx() != 7 || im.Bounds().Dy() != 4 {
			t.Fatal("bad output", err)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := f.prepare(ctx, t.TempDir()); !errors.Is(err, context.Canceled) || reads != 2 {
		t.Fatal("read on cancellation")
	}
	f.Read = func(i int) ([]byte, error) {
		if i == 0 {
			return buf.Bytes(), nil
		}
		return []byte("not a chart"), nil
	}
	if files, err := f.prepare(t.Context(), t.TempDir()); !errors.Is(err, errFigure) || len(files) != 0 {
		t.Fatal("allowed partial chart")
	}
}

func TestOnlyReviewRevealsReference(t *testing.T) {
	in := Hint{Focus: "  Use one contrast. ", Frame: "Although [A], [B].", Example: "The sample sentence.", Chunks: []string{"", strings.Repeat("x", 111), " A ", "B", "C", "D"}, Next: "Try it."}
	raw, err := json.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []Mode{Sentence, Develop, Review} {
		h, err := decodeHint(raw, Exercise{Mode: mode})
		if err != nil {
			t.Fatal(err)
		}
		if h.Focus != "Use one contrast." || strings.Join(h.Chunks, ",") != "A,B,C" || (h.Example != "") != (mode == Review) {
			t.Fatalf("unexpected hint for %v: %+v", mode, h)
		}
	}
	in.Example = "A paragraph.\nAnother paragraph."
	raw, _ = json.Marshal(in)
	if h, err := decodeHint(raw, Exercise{Mode: Review}); err != nil || h.Example != "" {
		t.Error("accepted multiple paragraphs")
	}
}

func TestDecodeIncompleteReply(t *testing.T) {
	for _, raw := range []string{"", "not json", "{}", `{"focus":"tip","next":""}`, strings.Repeat("x", 33<<10)} {
		if _, err := decodeHint([]byte(raw), Exercise{Mode: Sentence}); !errors.Is(err, errFormat) {
			t.Error("invalid response accepted")
		}
	}
	if _, err := decodeHint([]byte(`{"focus":"Please compare.","next":"What did you observe?","frame":"","chunks":[],"example":""}`), Exercise{Mode: Sentence}); err != nil {
		t.Fatal("clarification without a frame", err)
	}
}

func TestCodexCancellationAndSanitizedErrors(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := codexCLI("missing").ask(ctx, Exercise{Task: 1, Text: "try"}); !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}
	for _, detail := range []string{"401 unauthorized", "usage limit", "unexpected argument", "network failure"} {
		if err := cliError(detail + " - private learner text"); strings.Contains(err.Error(), "private learner text") {
			t.Fatal("raw diagnostic leaked")
		}
	}
}
