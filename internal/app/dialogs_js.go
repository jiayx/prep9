//go:build js && wasm

package app

import (
	"fmt"
	"syscall/js"
	"time"
)

func pickBrowserFile(accept string, onLoaded func(name string, data []byte)) {
	doc := js.Global().Get("document")
	input := doc.Call("createElement", "input")
	input.Set("type", "file")
	input.Set("accept", accept)
	input.Get("style").Set("display", "none")

	var onChange js.Func
	onChange = js.FuncOf(func(_ js.Value, _ []js.Value) any {
		defer onChange.Release()
		defer func() {
			if p := input.Get("parentNode"); !p.IsNull() && !p.IsUndefined() {
				p.Call("removeChild", input)
			}
		}()
		files := input.Get("files")
		if files.IsNull() || files.IsUndefined() || files.Length() == 0 {
			return nil
		}
		file := files.Index(0)
		name := file.Get("name").String()
		promise := file.Call("arrayBuffer")

		var onThen, onCatch js.Func
		onThen = js.FuncOf(func(_ js.Value, args []js.Value) any {
			defer onThen.Release()
			defer onCatch.Release()
			u8 := js.Global().Get("Uint8Array").New(args[0])
			buf := make([]byte, u8.Get("byteLength").Int())
			js.CopyBytesToGo(buf, u8)
			go onLoaded(name, buf)
			return nil
		})
		onCatch = js.FuncOf(func(_ js.Value, _ []js.Value) any {
			defer onThen.Release()
			defer onCatch.Release()
			return nil
		})
		promise.Call("then", onThen, onCatch)
		return nil
	})

	input.Call("addEventListener", "change", onChange)
	doc.Get("body").Call("appendChild", input)
	input.Call("click")
}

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
	js.Global().Call("setTimeout", js.FuncOf(func(_ js.Value, _ []js.Value) any {
		js.Global().Get("URL").Call("revokeObjectURL", url)
		return nil
	}), 5000)
}

func (a *App) OpenImportDialog() {
	pickBrowserFile(".zip,.ielts", func(name string, data []byte) {
		p, err := a.Packs.InstallZipBytes(data)
		if a.Window != nil {
			a.Window.Update(func() {
				if err != nil {
					a.ShowToast(fmt.Sprintf("Import %s failed: %v", name, err), true)
					return
				}
				a.RefreshInstalled()
				a.ShowToast(fmt.Sprintf("Installed %s", p.Manifest.Title), false)
			})
		}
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

func (a *App) ImportBackupDialog() {
	pickBrowserFile(".json", func(_ string, data []byte) {
		err := a.State.ImportBytes(data)
		if a.Window != nil {
			a.Window.Update(func() {
				if err != nil {
					a.ShowToast(fmt.Sprintf("Import failed: %v", err), true)
				} else {
					a.RefreshCatalogs()
					a.ShowToast("Backup restored successfully", false)
				}
			})
		}
	})
}

func (a *App) saveMarkdownFile(defaultName, content string) {
	triggerBrowserDownload(defaultName, "text/markdown;charset=utf-8", []byte(content))
	a.ShowToast("Markdown review exported", false)
}
