//go:build js && wasm

package app

import (
	"syscall/js"

	"github.com/egoist/mygo/ui"
)

// The browser can decline a request or leave full screen independently of
// MyGo's window flag, e.g. when the user presses Escape.
func (a *App) bindFullScreen() {
	doc := js.Global().Get("document")
	if !doc.Truthy() || !doc.Get("fullscreenEnabled").Truthy() {
		return
	}

	c := ui.Current()
	isFullScreen := func() bool { return doc.Get("fullscreenElement").Truthy() }
	active := ui.NewSignal(isFullScreen())
	changed := js.FuncOf(func(js.Value, []js.Value) any {
		c.Post(func() { active.Set(isFullScreen()) })
		return nil
	})
	denied := js.FuncOf(func(js.Value, []js.Value) any {
		c.Post(func() { a.ShowToast("The browser blocked the full screen request.", true) })
		return nil
	})
	doc.Call("addEventListener", "fullscreenchange", changed)
	ui.OnCleanup(func() {
		doc.Call("removeEventListener", "fullscreenchange", changed)
		changed.Release()
		denied.Release()
	})

	a.fullScreen = &fullScreenControl{active: active, toggle: func() {
		if isFullScreen() {
			doc.Call("exitFullscreen").Call("catch", denied)
		} else {
			doc.Get("documentElement").Call("requestFullscreen").Call("catch", denied)
		}
	}}
}
