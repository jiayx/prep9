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
	if !doc.Truthy() {
		return
	}
	root := doc.Get("documentElement")
	enabled, element, change := "fullscreenEnabled", "fullscreenElement", "fullscreenchange"
	enter, exit := "requestFullscreen", "exitFullscreen"
	if doc.Get(enabled).IsUndefined() {
		enabled, element, change = "webkitFullscreenEnabled", "webkitFullscreenElement", "webkitfullscreenchange"
		enter, exit = "webkitRequestFullscreen", "webkitExitFullscreen"
	}
	if !doc.Get(enabled).Truthy() || root.Get(enter).Type() != js.TypeFunction || doc.Get(exit).Type() != js.TypeFunction {
		return
	}

	c := ui.Current()
	active := ui.NewSignal(doc.Get(element).Truthy())
	changed := js.FuncOf(func(js.Value, []js.Value) any {
		c.Post(func() { active.Set(doc.Get(element).Truthy()) })
		return nil
	})
	denied := js.FuncOf(func(js.Value, []js.Value) any {
		c.Post(func() { a.ShowToast("The browser blocked the full screen request.", true) })
		return nil
	})
	doc.Call("addEventListener", change, changed)
	ui.OnCleanup(func() {
		doc.Call("removeEventListener", change, changed)
		changed.Release()
		denied.Release()
	})

	a.fullScreen = &fullScreenControl{active: active, toggle: func() {
		// Keep this call inside the user gesture. Older WebKit returns void.
		var result js.Value
		if doc.Get(element).Truthy() {
			result = doc.Call(exit)
		} else {
			result = root.Call(enter)
		}
		if result.Truthy() {
			result.Call("catch", denied)
		}
	}}
}
