//go:build js && wasm

package app

import (
	"fmt"
	"syscall/js"
	"time"
)

func triggerBrowserDownload(filename, mime string, data []byte) {
	u8 := js.Global().Get("Uint8Array").New(len(data))
	js.CopyBytesToJS(u8, data)
	parts := js.Global().Get("Array").New(u8)
	opts := js.Global().Get("Object").New()
	opts.Set("type", mime)
	blob := js.Global().Get("Blob").New(parts, opts)
	url := js.Global().Get("URL").Call("createObjectURL", blob).String()

	doc := js.Global().Get("document")
	anchor := doc.Call("createElement", "a")
	anchor.Set("href", url)
	anchor.Set("download", filename)
	anchor.Get("style").Set("display", "none")
	doc.Get("body").Call("appendChild", anchor)
	anchor.Call("click")
	doc.Get("body").Call("removeChild", anchor)
	time.AfterFunc(5*time.Second, func() {
		js.Global().Get("URL").Call("revokeObjectURL", url)
	})
}

func (a *App) OpenDataDir() {
	a.ShowToast("Stored offline in browser (IndexedDB & localStorage)", false)
}

func (a *App) ExportBackupDialog() {
	raw, err := a.State.ExportBytes()
	if err != nil {
		a.ShowToast(fmt.Sprintf("Export failed: %v", err), true)
		return
	}
	name := fmt.Sprintf("prep9-backup-%s.json", time.Now().Format("2006-01-02"))
	triggerBrowserDownload(name, "application/json", raw)
	a.ShowToast("Backup exported successfully", false)
}

func (a *App) saveMarkdownFile(defaultName, content string) {
	triggerBrowserDownload(defaultName, "text/markdown;charset=utf-8", []byte(content))
	a.ShowToast("Markdown review exported", false)
}
