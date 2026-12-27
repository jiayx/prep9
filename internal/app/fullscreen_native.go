//go:build !js

package app

import (
	"runtime"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func (a *App) bindFullScreen() {
	// MyGo's mobile windows are managed by the OS and cannot toggle.
	w := mygo.CurrentWindow()
	if w == nil || runtime.GOOS == "ios" || runtime.GOOS == "android" {
		return
	}
	c := ui.Current()
	active := ui.NewSignal(w.IsFullScreen())
	changed := func() { c.Post(func() { active.Set(w.IsFullScreen()) }) }
	ui.OnCleanup(w.OnEnterFullScreen(changed))
	ui.OnCleanup(w.OnLeaveFullScreen(changed))
	a.fullScreen = &fullScreenControl{active: active, toggle: w.ToggleFullScreen}
}
