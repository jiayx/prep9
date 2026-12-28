//go:build !js

package app

import (
	"fmt"
	"os"
	"runtime"
	"time"

	"github.com/egoist/mygo"
)

func (a *App) OpenDataDir() {
	dir := a.State.DataDir()
	if dir == "" {
		return
	}
	if runtime.GOOS == "ios" {
		a.ShowToast("Open Files app → On My iPad → Prep9", false)
		return
	}
	if err := mygo.Shell.OpenPath(dir); err != nil {
		a.ShowToast("Could not open data folder: "+err.Error(), true)
	}
}

func (a *App) ExportBackupDialog() {
	go func() {
		name := fmt.Sprintf("prep9-backup-%s.json", time.Now().Format("2006-01-02"))
		dest, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Title:       "Export Prep9 Backup",
			DefaultPath: name,
			Filters:     []mygo.FileFilter{{Name: "JSON Backup", Extensions: []string{"json"}}},
		})
		if err != nil || dest == "" {
			return
		}
		if a.Window != nil {
			a.Window.Update(func() {
				if err := a.State.ExportTo(dest); err != nil {
					a.ShowToast(fmt.Sprintf("Export failed: %v", err), true)
				} else {
					a.ShowToast("Backup exported successfully", false)
				}
			})
		}
	}()
}

func (a *App) saveMarkdownFile(defaultName, content string) {
	go func() {
		dest, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Title:       "Export Review Report (Markdown)",
			DefaultPath: defaultName,
			Filters:     []mygo.FileFilter{{Name: "Markdown", Extensions: []string{"md"}}},
		})
		if err != nil || dest == "" {
			return
		}
		err = os.WriteFile(dest, []byte(content), 0o644)
		if a.Window != nil {
			a.Window.Update(func() {
				if err != nil {
					a.ShowToast(fmt.Sprintf("Export failed: %v", err), true)
				} else {
					a.ShowToast("Markdown review exported", false)
				}
			})
		}
	}()
}
