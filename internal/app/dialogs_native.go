//go:build !js

package app

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"time"

	"github.com/egoist/mygo"
)

func (a *App) OpenImportDialog() {
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Title: "Import IELTS Pack (.zip / .ielts)",
			Filters: []mygo.FileFilter{
				{Name: "IELTS Pack", Extensions: []string{"zip", "ielts"}},
			},
		})
		if err != nil || len(paths) == 0 {
			return
		}
		if a.Window != nil {
			a.Window.Update(func() {
				a.ImportLocalZip(paths[0])
			})
		}
	}()
}

func (a *App) OpenDataDir() {
	dir := a.State.DataDir()
	if dir == "" {
		return
	}
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "ios":
		a.ShowToast("Open Files app → On My iPad → Prep9", false)
		return
	case "darwin":
		cmd = exec.Command("open", dir)
	case "windows":
		cmd = exec.Command("explorer", dir)
	default:
		cmd = exec.Command("xdg-open", dir)
	}
	_ = cmd.Start()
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
		err = a.State.ExportTo(dest)
		if a.Window != nil {
			a.Window.Update(func() {
				if err != nil {
					a.ShowToast(fmt.Sprintf("Export failed: %v", err), true)
				} else {
					a.ShowToast("Backup exported successfully", false)
				}
			})
		}
	}()
}

func (a *App) ImportBackupDialog() {
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Title:   "Import Prep9 Backup (.json)",
			Filters: []mygo.FileFilter{{Name: "JSON Backup", Extensions: []string{"json"}}},
		})
		if err != nil || len(paths) == 0 {
			return
		}
		err = a.State.ImportFrom(paths[0])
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
