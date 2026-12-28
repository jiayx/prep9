package app

import "github.com/egoist/mygo"

func (a *App) OpenImportDialog() {
	a.openFile("Import IELTS Pack (.zip / .ielts)", mygo.FileFilter{
		Name: "IELTS Pack", Extensions: []string{"zip", "ielts"},
	}, a.ImportLocalZip)
}

func (a *App) ImportBackupDialog() {
	a.openFile("Import Prep9 Backup (.json)", mygo.FileFilter{
		Name: "JSON Backup", Extensions: []string{"json"},
	}, a.restoreBackup)
}

func (a *App) openFile(title string, filter mygo.FileFilter, open func(string)) {
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Title: title, Filters: []mygo.FileFilter{filter},
		})
		if err != nil {
			a.Window.Update(func() { a.ShowToast("Import failed: "+err.Error(), true) })
		} else if len(paths) > 0 {
			a.Window.Update(func() { open(paths[0]) })
		}
	}()
}
