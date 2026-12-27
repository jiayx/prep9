//go:build !js

package app

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/jiayx/prep9/internal/pack"
	"github.com/jiayx/prep9/internal/state"
)

func TestFullScreenFollowsWindowAndKeepsFocus(t *testing.T) {
	active := ui.NewSignal(false)
	requests := 0
	a := New(&pack.Manager{RootDir: t.TempDir()}, &state.AppState{})
	defer a.Audio.Close()
	a.fullScreen = &fullScreenControl{active: active, toggle: func() { requests++ }}
	screen := ui.NewTester(a.View, 600, 720)
	defer screen.Close()
	screen.SetTitleBar(ui.TitleBar{Height: 32, Right: 138})
	screen.Frame()
	search, ok := screen.AccessByRole(ui.RoleTextField, "")
	if !ok || search.Offscreen {
		t.Fatal("missing library search")
	}
	screen.ClickAt(search.Bounds.Center())
	screen.Type("a")
	before, ok := screen.Find("Enter full screen")
	if !ok {
		t.Fatal("missing full screen button")
	}
	if err := screen.Click("Enter full screen"); err != nil {
		t.Fatal(err)
	}
	if requests != 1 || active.Peek() {
		t.Fatal("the control must wait for window confirmation")
	}
	active.Set(true)
	screen.Frame()
	if after, ok := screen.Find("Exit full screen"); !ok || after != before {
		t.Fatalf("button moved from %v to %v", before, after)
	}
	// Entering full screen can change both the window controls and sidebar.
	screen.SetTitleBar(ui.TitleBar{})
	screen.Resize(1440, 900)
	screen.Frame()
	screen.Type("b")
	active.Set(false) // System exit without a button click.
	screen.Resize(600, 720)
	screen.SetTitleBar(ui.TitleBar{Height: 32, Right: 138})
	screen.Frame()
	screen.Type("c")
	if got := a.SearchQuery.Peek(); got != "abc" || requests != 1 {
		t.Fatalf("lost input or toggled again: query=%q, requests=%d", got, requests)
	}
	if err := screen.Focus("Enter full screen"); err != nil {
		t.Fatal(err)
	}
	screen.Key(0, ui.KeyEnter)
	if requests != 2 {
		t.Fatal("keyboard activation did not toggle full screen")
	}
}

func TestFullScreenInToolbars(t *testing.T) {
	a := New(&pack.Manager{RootDir: t.TempDir()}, &state.AppState{
		CandidateID: "IELTS-001024", Attempts: map[string]state.Attempt{},
		Vocab: []state.VocabItem{{ID: "a", Word: "first"}, {ID: "b", Word: "second"}},
	})
	defer a.Audio.Close()
	a.ActiveTest = &pack.IeltsTest{
		ID: "test", Title: strings.Repeat("Long test name ", 10),
		Listening: pack.ListeningSection{Parts: []pack.ListeningPart{{PartNumber: 1}}},
	}
	a.ExamMode = "single"
	active := ui.NewSignal(false)
	a.fullScreen = &fullScreenControl{active: active, toggle: func() { active.Set(!active.Peek()) }}
	screen := ui.NewTester(a.View, 980, 720)
	defer screen.Close()
	check := func(name string, width, inset float32) {
		t.Helper()
		a.page.Notify()
		screen.Frame()
		right := width - inset
		label := "Enter full screen"
		if active.Peek() {
			label = "Exit full screen"
		}
		r, ok := screen.Find(label)
		if !ok || r.W < 30 || r.H < 30 || r.Y < 0 || r.Y+r.H > 56 || r.X+r.W > right || right-r.X-r.W > 28 {
			t.Errorf("%s at width %g with inset %g: button at %v", name, width, inset, r)
			return
		}
		if screen.DragRegionAt(r.Center()) {
			t.Errorf("%s: full screen button is in a window drag region", name)
		}
		before := active.Peek()
		if err := screen.Click(label); err != nil || active.Peek() == before {
			t.Errorf("%s: cannot toggle full screen: %v", name, err)
		}
	}
	for _, size := range [][2]float32{{980, 138}, {768, 0}, {680, 0}, {390, 0}, {1280, 0}} {
		w, inset := size[0], size[1]
		screen.Resize(w, 720)
		screen.SetTitleBar(ui.TitleBar{Right: inset})
		a.Screen = ScreenHome
		for _, tab := range []HomeTab{HomeTabOverview, HomeTabLibrary, HomeTabStore, HomeTabVocab, HomeTabSettings} {
			a.HomeTab = string(tab)
			check(a.HomeTab, w, inset)
			if tab == HomeTabVocab {
				badge, hasBadge := screen.Find("2 words")
				search, hasSearch := screen.AccessByRole(ui.RoleTextField, "")
				if !hasBadge || !hasSearch || search.Offscreen || !badge.Intersect(search.Bounds).Empty() {
					t.Errorf("vocabulary at width %g: badge %v, search %v", w, badge, search.Bounds)
				}
			}
		}
		a.Screen = ScreenExam
		for _, section := range []string{"listening", "reading", "writing"} {
			a.ActiveSection = section
			check(section, w, inset)
		}
		a.ActiveSection = "listening"
		for _, panel := range []struct {
			name string
			open *bool
		}{{"notes", &a.NotesOpen}, {"options", &a.OptionsOpen}, {"privacy", &a.HideScreen}, {"submit", &a.ConfirmSubmit}} {
			*panel.open = true
			check(panel.name, w, inset)
			*panel.open = false
		}
		a.Screen = ScreenResults
		check("review", w, inset)
		a.ConfirmResetPackID = a.ActiveTest.ID
		check("restart", w, inset)
		a.ConfirmResetPackID = ""
	}
}
