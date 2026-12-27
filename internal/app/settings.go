package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/jiayx/prep9/internal/state"
)

func (a *App) viewSettings() {
	var totalBytes int64
	for _, p := range a.Installed {
		totalBytes += p.SizeOnDisk
	}

	a.viewHomePage("Settings", nil, func() {
		ui.Text("Appearance, local storage & backup").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	}, func() {
		ui.ScrollView().Key("set-scroll").Style(s.Width(s.Fill), s.Grow(1)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(14), s.Padding(18, 24, 28, 24)).Children(func() {
				// 1. Appearance
				ui.Column().Style(s.Width(s.Fill), s.Padding(18, 22), s.Radius(12), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Gap(12)).Children(func() {
					ui.Text("Appearance").Style(s.FontSize(15), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text))
					ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center), s.Gap(16)).Children(func() {
						ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
							ui.Text("Workspace Theme").Style(s.FontSize(13.5), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text))
							ui.Text("Applies to Overview, Library, Pack Store, Vocabulary, and Review.").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
						})
						curTheme := string(a.State.Settings.Theme)
						if curTheme == "" {
							curTheme = string(state.ThemeLight)
						}
						viewSegmentedTabs("set-theme", curTheme, []segmentedTab{
							{ID: string(state.ThemeLight), Label: "Light"},
							{ID: string(state.ThemeDark), Label: "Dark"},
						}, 12.5, func(picked string) {
							a.State.Settings.Theme = state.ThemeMode(picked)
							ui.Current().SetTheme(appThemeFor(a.State.Settings.Theme))
							_ = a.State.Save()
							a.page.Notify()
						})
					})
				})

				// 2. Data & Backup
				ui.Column().Style(s.Width(s.Fill), s.Padding(18, 22), s.Radius(12), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Gap(12)).Children(func() {
					ui.Text("Data & Backup").Style(s.FontSize(15), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text))
					ui.Textf("Database: %s", a.State.FilePath()).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.Width(s.Fill))
					ui.Textf("%d packs installed (%s)  ·  %d practice records  ·  %d vocabulary items",
						len(a.Installed), formatBytes(totalBytes), len(a.State.History), len(a.State.Vocab)).
						Style(s.FontSize(12.5), s.TextColor(s.Palette.Text), s.Width(s.Fill))

					ui.Row().Style(s.Wrap(true), s.Gap(10), s.Padding(4, 0, 0, 0)).Children(func() {
						ui.PrimaryButton("Export Backup (.json)").Key("set-exp").OnClick(func() {
							a.ExportBackupDialog()
						})
						ui.Button("Import Backup (.json)").Key("set-imp").OnClick(func() {
							a.ImportBackupDialog()
						})
						ui.Button("Open Data Folder").Key("set-open-dir").OnClick(func() {
							a.OpenDataDir()
						})
					})
				})

				// 3. Profile
				ui.Column().Style(s.Width(s.Fill), s.Padding(18, 22), s.Radius(12), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Gap(10)).Children(func() {
					ui.Text("Candidate Profile").Style(s.FontSize(15), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text))
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(12)).Children(func() {
						ui.Text("Candidate ID").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted), s.Width(110))
						candidate := ui.NewSignal(a.State.CandidateID)
						ui.TextInput(candidate).Placeholder("IELTS-001024").Key("set-cand-id").Style(s.Width(240)).OnChange(func() {
							a.State.CandidateID = candidate.Peek()
							_ = a.State.Save()
						})
					})
					ui.Textf("Subscribed catalog sources: %d (manage in Pack Store → Sources)", len(a.State.CatalogURLs)).
						Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
				})
			})
		})
	})
}
