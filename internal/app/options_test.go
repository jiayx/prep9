//go:build !js

package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/jiayx/prep9/internal/pack"
	"github.com/jiayx/prep9/internal/state"
)

func TestExamOptions(t *testing.T) {
	a := New(&pack.Manager{RootDir: t.TempDir()}, &state.AppState{Attempts: map[string]state.Attempt{}})
	defer a.Audio.Close()
	a.Screen, a.ActiveSection, a.OptionsOpen = ScreenExam, "listening", true
	a.ActiveTest = &pack.IeltsTest{ID: "exam"}
	screen := ui.NewTester(a.View, 390, 640)
	defer screen.Close()
	screen.Frame()

	click := func(label string) {
		t.Helper()
		if err := screen.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	header := func(title string) ui.Rect {
		t.Helper()
		left, titleOK := screen.Find(title)
		right, closeOK := screen.Find("Close options")
		if !titleOK || !closeOK || left.X+left.W+32 > right.X || right.W < 32 || right.H < 32 {
			t.Fatalf("%q header at %v, close button at %v", title, left, right)
		}
		return right
	}
	closeBox := header("Options")
	click("Contrast")
	click("Yellow on black")
	if header("Contrast") != closeBox || !screen.Checked("Yellow on black") {
		t.Fatal("changing contrast moved the close button or lost the selection")
	}
	click("Back to options")
	click("Text size")
	click("Extra large")
	if header("Text size") != closeBox || !screen.Checked("Extra large") {
		t.Fatal("changing text size moved the close button or lost the selection")
	}
	screen.Key(0, ui.KeyEscape)
	if !a.OptionsOpen || a.OptionsSub != "root" || a.State.Settings.TextSize != state.TextSizeExtraLarge || a.State.Settings.Contrast != state.ContrastYellowOnBlack {
		t.Fatal("Escape should return to Options with both selections retained")
	}
	screen.Key(0, ui.KeyEscape)
	if a.OptionsOpen || a.ConfirmSubmit {
		t.Fatal("closing options must return to the test")
	}
	click("≡ Options")
	click("Hide screen")
	click("Resume Test")
	click("≡ Options")
	click("Close options")
	click("≡ Options")
	screen.Resize(620, 248)
	screen.Frame()
	screen.Scroll(ui.Point{X: 310, Y: 180}, 0, 240)
	click("Go to submission page")
	if a.OptionsOpen || !a.ConfirmSubmit || a.Screen != ScreenExam {
		t.Fatal("submission should still require confirmation")
	}
}
