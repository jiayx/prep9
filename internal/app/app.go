package app

import (
	"context"
	"fmt"
	"math"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/jiayx/prep9/internal/pack"
	"github.com/jiayx/prep9/internal/player"
	"github.com/jiayx/prep9/internal/scoring"
	"github.com/jiayx/prep9/internal/state"
)

type Screen string

const appVersion = "v0.1.4"

const (
	ScreenHome    Screen = "home"
	ScreenExam    Screen = "exam"
	ScreenResults Screen = "results"
)

type HomeTab string

const (
	HomeTabOverview HomeTab = "overview"
	HomeTabLibrary  HomeTab = "library"
	HomeTabStore    HomeTab = "store"
	HomeTabVocab    HomeTab = "vocab"
	HomeTabSettings HomeTab = "settings"
)

type DownloadProgress struct {
	Active     bool
	Downloaded int64
	Total      int64
	Err        string
}

type App struct {
	Window *mygo.Window
	Packs  *pack.Manager
	State  *state.AppState
	Audio  *player.AudioPlayer

	// Navigation
	Screen  Screen
	HomeTab string // "library" | "store"

	// Library & Store state
	Installed             []pack.InstalledPack
	CatalogURLInput       ui.Signal[string]
	Catalogs              map[string]*pack.Catalog
	CatalogErrors         map[string]string
	CatalogLoading        bool
	lastCatalogCheck      time.Time
	pendingDrafts         map[string]string
	packChanges           int
	localChanges          int
	updateBatch           int
	SearchQuery           ui.Signal[string]
	LibraryStatus         string // "all" | "practiced" | "unstarted"
	LibraryPart           string // "All Parts" | "P1" | "P2" | "P3" | "Full"
	LibraryFrequency      string
	LibraryCompact        bool
	OverviewFilter        string // "all" | "reading" | "listening"
	OverviewTypeFilter    string // "all" | "reading" | "listening"
	VocabSearch           ui.Signal[string]
	VocabFilter           string // "all" | "learning" | "mastered"
	StoreSearch           ui.Signal[string]
	StoreSourceURL        string            // "" = All sources
	StoreCategory         string            // "All Categories" or specific Book
	StoreFacets           map[string]string // Generic facetKey -> selected value (empty = All)
	StoreStatus           string            // "all" | "not-installed" | "installed" | "updates"
	StoreSort             string            // "Default" | "Title A–Z" | "Title Z–A" | "Size ↑" | "Size ↓" | "Book / Part"
	StoreSourcesOpen      bool
	ExpandedSourceErrURL  string
	ExpandedDownloadErrID string
	StoreScroll           *ui.ScrollState
	ToastMsg              string
	ToastIsErr            bool

	ConfirmResetPackID string

	dlMu      sync.Mutex
	Downloads map[string]*DownloadProgress

	// Active Exam / Results state
	ActiveTest     *pack.IeltsTest
	historyReview  *historicalReview
	writingCoach   writingCoach
	ActiveSection  string // "listening" | "reading" | "writing"
	ExamMode       string // "full" | "single"
	ActivePart     int
	PlayingPart    int // audio track currently loaded/playing in Listening exam (decoupled from ActivePart)
	ActiveQuestion int
	ShowExactSec   bool
	ExamPaused     bool
	SidebarOpen    bool
	SplitPct       *ui.Signal[float32]
	ReviewSplitPct *ui.Signal[float32]
	Scrubbing      bool

	ScrubWasPlaying      bool
	NotesOpen            bool
	LightboxImageURL     string
	FocusedNoteID        string
	OptionsOpen          bool
	OptionsSub           string // "root" | "contrast" | "size"
	HideScreen           bool
	ConfirmSubmit        bool
	ResultsTab           string // "listening" | "reading" | "writing"
	ReviewPart           int
	ReviewReadingPart    int
	HighlightKeywords    *ui.Signal[bool]
	ShowInstructions     *ui.Signal[bool]
	ShowExamples         *ui.Signal[bool]
	FollowTranscript     *ui.Signal[bool]
	ReviewWrongOnly      bool
	ReviewFocusQ         *ui.Signal[int]
	ReviewScrollPassageQ int
	ReviewScrollCardQ    int
	AnnUI                AnnotationUI

	ReadingLeftScroll  *ui.ScrollState
	ReadingRightScroll *ui.ScrollState
	ListeningScroll    *ui.ScrollState
	LibraryScroll      *ui.ScrollState
	OverviewScroll     *ui.ScrollState
	VocabScroll        *ui.ScrollState

	// Structural changes and live values have separate subscribers. Audio
	// frames, timer ticks and text edits must leave the page and focus intact.
	page, toast, catalog, downloads, examTime, answers, menus ui.Signal[struct{}]
	playback                                                  *ui.Signal[playbackState]
	playTime                                                  *ui.Signal[float64]
	narrowHome                                                *ui.Memo[bool]
	fullScreen                                                *fullScreenControl
	audioLoop                                                 *ui.FrameLoop
	reviewTextScroll, reviewCardsScroll                       *ui.ScrollState

	// Decoded image cache (path -> ImageSource)
	imgCache map[string]ui.ImageSource
}

func New(packs *pack.Manager, st *state.AppState) *App {
	a := &App{
		Packs:              packs,
		State:              st,
		Audio:              player.New(),
		playback:           ui.NewSignal(playbackState{speed: 1}),
		playTime:           ui.NewSignal(0.0),
		ReadingLeftScroll:  ui.NewScrollState(),
		ReadingRightScroll: ui.NewScrollState(),
		ListeningScroll:    ui.NewScrollState(),
		OverviewScroll:     ui.NewScrollState(),
		LibraryScroll:      ui.NewScrollState(),
		StoreScroll:        ui.NewScrollState(),
		VocabScroll:        ui.NewScrollState(),
		reviewTextScroll:   ui.NewScrollState(),
		reviewCardsScroll:  ui.NewScrollState(),
		Screen:             ScreenHome,
		HomeTab:            string(HomeTabLibrary),
		Catalogs:           map[string]*pack.Catalog{},
		CatalogErrors:      map[string]string{},
		Downloads:          map[string]*DownloadProgress{},
		LibraryStatus:      "all",
		LibraryPart:        "All Parts",
		OverviewFilter:     "all",
		OverviewTypeFilter: "all",
		VocabFilter:        "all",
		StoreCategory:      "All Categories",
		StoreFacets:        map[string]string{},
		StoreStatus:        "all",
		StoreSort:          "Default",
		SplitPct:           ui.NewSignal(float32(50)),
		ReviewSplitPct:     ui.NewSignal(float32(60)),
		ActivePart:         1,
		ActiveQuestion:     1,
		OptionsSub:         "root",
		ResultsTab:         "listening",
		ReviewPart:         1,
		ReviewReadingPart:  1,
		HighlightKeywords:  ui.NewSignal(true),
		ReviewFocusQ:       ui.NewSignal(0),
		ShowInstructions:   ui.NewSignal(true),
		ShowExamples:       ui.NewSignal(true),
		FollowTranscript:   ui.NewSignal(true),
		imgCache:           map[string]ui.ImageSource{},
	}
	a.RefreshInstalled()
	return a
}

func (a *App) RefreshInstalled() bool {
	list, err := a.Packs.ListInstalled()
	if err != nil {
		a.ShowToast("Could not read library: "+err.Error(), true)
		return false
	}
	a.Installed = list
	clear(a.imgCache)
	if err := a.bindInstalledVersions(); err != nil {
		a.ShowToast("Could not save review history: "+err.Error(), true)
		a.catalog.Notify()
		return false
	}
	a.catalog.Notify()
	return true
}

func (a *App) InstalledByID(packID string) *pack.InstalledPack {
	for i := range a.Installed {
		if a.Installed[i].Manifest.ID == packID {
			return &a.Installed[i]
		}
	}
	return nil
}

func (a *App) IsInstalled(packID string) bool {
	return a.InstalledByID(packID) != nil
}

func (a *App) postDownloadProgress() {
	if a.Window != nil {
		a.Window.Update(a.downloads.Notify)
	}
}

func (a *App) ShowToast(msg string, isErr bool) {
	a.ToastMsg = msg
	a.ToastIsErr = isErr
	a.toast.Notify()
}

func (a *App) ImportLocalZip(zipPath string) {
	if a.updateBatch != 0 {
		a.ShowToast("Wait for the pack update to finish.", false)
		return
	}
	if a.Screen != ScreenHome {
		a.ShowToast("Return to the library before importing a pack.", true)
		return
	}
	a.rememberDrafts("")
	a.changePack(func() (string, error) {
		p, err := a.Packs.InstallZip(zipPath)
		if err != nil {
			return "Import failed", err
		}
		return "Installed " + p.Manifest.Title, nil
	})
}

func (a *App) changePack(run func() (string, error)) {
	a.packChanges++
	a.localChanges++
	finish := func(msg string, err error) {
		a.localChanges--
		defer a.finishPackChange()
		a.updateBatch = 0
		if !a.RefreshInstalled() {
			return
		}
		if err != nil {
			a.ShowToast(msg+": "+err.Error(), true)
		} else {
			a.ShowToast(msg, false)
		}
	}
	if a.Window == nil {
		finish(run())
		return
	}
	go func() {
		msg, err := run()
		a.Window.Update(func() { finish(msg, err) })
	}()
}

func (a *App) finishPackChange() {
	a.packChanges--
	if a.packChanges == 0 {
		clear(a.pendingDrafts)
	}
}

func (a *App) packBusy(id string) bool {
	a.dlMu.Lock()
	dp := a.Downloads[id]
	active := dp != nil && dp.Active
	a.dlMu.Unlock()
	if active || a.localChanges > 0 {
		a.ShowToast("Wait for the pack update to finish.", false)
		return true
	}
	return false
}

func (a *App) restoreBackup(path string) {
	if a.packChanges > 0 {
		a.ShowToast("Wait for the pack update to finish.", false)
		return
	}
	if err := a.State.ImportFrom(path); err != nil {
		a.ShowToast(fmt.Sprintf("Import failed: %v", err), true)
		return
	}
	ui.Current().SetTheme(appThemeFor(a.State.Settings.Theme))
	if !a.RefreshInstalled() {
		return
	}
	a.RefreshCatalogs()
	a.page.Notify()
	a.ShowToast("Backup restored successfully", false)
}

func (a *App) AddCatalogURL(rawURL string) {
	u := strings.TrimSpace(rawURL)
	if u == "" {
		return
	}
	for _, existing := range a.State.CatalogURLs {
		if existing == u {
			a.RefreshCatalogs()
			return
		}
	}
	a.State.CatalogURLs = append(a.State.CatalogURLs, u)
	_ = a.State.Save()
	a.CatalogURLInput.Set("")
	a.RefreshCatalogs()
}

func (a *App) RemoveCatalogURL(u string) {
	next := make([]string, 0, len(a.State.CatalogURLs))
	for _, x := range a.State.CatalogURLs {
		if x != u {
			next = append(next, x)
		}
	}
	a.State.CatalogURLs = next
	delete(a.Catalogs, u)
	delete(a.CatalogErrors, u)
	a.catalog.Notify()
	_ = a.State.Save()
}

func (a *App) RefreshCatalogs() {
	a.lastCatalogCheck = time.Now()
	urls := append([]string(nil), a.State.CatalogURLs...)
	if len(urls) == 0 {
		return
	}
	a.CatalogLoading = true
	a.catalog.Notify()
	go func() {
		cats := map[string]*pack.Catalog{}
		errs := map[string]string{}
		for _, u := range urls {
			cat, err := a.Packs.FetchCatalog(context.Background(), u)
			if err != nil {
				errs[u] = err.Error()
			} else {
				cats[u] = cat
			}
		}
		if a.Window != nil {
			a.Window.Update(func() {
				a.Catalogs = cats
				a.CatalogErrors = errs
				a.CatalogLoading = false
				a.catalog.Notify()
			})
		}
	}()
}

func (a *App) StartDownload(entry pack.CatalogEntry) {
	if a.localChanges > 0 {
		a.ShowToast("Wait for the pack update to finish.", false)
		return
	}
	a.dlMu.Lock()
	if cur := a.Downloads[entry.ID]; cur != nil && cur.Active {
		a.dlMu.Unlock()
		return
	}
	dp := &DownloadProgress{Active: true, Total: entry.SizeBytes}
	a.Downloads[entry.ID] = dp
	a.dlMu.Unlock()
	a.rememberDrafts(entry.ID)
	a.packChanges++
	a.downloads.Notify()

	run := func() error {
		lastPush := time.Now()
		_, err := a.Packs.DownloadAndInstall(context.Background(), entry, func(done, total int64) {
			a.dlMu.Lock()
			dp.Downloaded = done
			if total > 0 {
				dp.Total = total
			}
			a.dlMu.Unlock()
			if time.Since(lastPush) >= 80*time.Millisecond {
				lastPush = time.Now()
				a.postDownloadProgress()
			}
		})
		return err
	}
	finish := func(err error) {
		defer a.finishPackChange()
		a.dlMu.Lock()
		dp.Active = false
		if err != nil {
			dp.Err = err.Error()
		}
		a.dlMu.Unlock()
		a.downloads.Notify()
		if err != nil {
			a.ShowToast(fmt.Sprintf("Download failed: %v", err), true)
			return
		}
		action := "Installed "
		if a.IsInstalled(entry.ID) {
			action = "Updated "
		}
		if a.RefreshInstalled() {
			a.ShowToast(action+entry.Title, false)
		}
	}
	if a.Window == nil {
		finish(run())
		return
	}
	go func() {
		err := run()
		a.Window.Update(func() { finish(err) })
	}()
}

func (a *App) OpenTest(packID, section, mode string) {
	if a.packBusy(packID) {
		return
	}
	t, err := a.Packs.LoadTest(packID)
	if err != nil {
		a.ShowToast(fmt.Sprintf("Failed to load %s: %v", packID, err), true)
		return
	}
	a.historyReview = nil
	a.writingCoach.reset()
	a.ActiveTest = t
	if p := a.InstalledByID(packID); p != nil {
		a.State.SelectVersion(packID, p.Manifest.QuestionsSHA256)
	}
	a.ActiveSection = section
	a.ExamMode = mode
	a.ActivePart = 1
	a.PlayingPart = 0
	a.ActiveQuestion = 1
	a.Scrubbing, a.ScrubWasPlaying = false, false
	a.NotesOpen = false
	a.LightboxImageURL = ""
	a.OptionsOpen = false
	a.HideScreen = false
	a.ConfirmSubmit = false
	a.ConfirmResetPackID = ""
	a.AnnUI.Reset()

	a.ExamPaused = false
	lSec, rSec, wSec := a.computeSectionDurations(t)
	a.State.GetOrCreateAttemptWithDurations(t.ID, lSec, rSec, wSec)
	a.Audio.Close()
	if section == "listening" && len(t.Listening.Parts) > 0 {
		a.ActivePart = t.Listening.Parts[0].PartNumber
		a.loadPartAudio(a.ActivePart)
	}
	a.Screen = ScreenExam
	a.syncPlayback()
	a.page.Notify()
}

// computeSectionDurations returns initial section timers in seconds.
func (a *App) computeSectionDurations(t *pack.IeltsTest) (listeningSec, readingSec, writingSec int) {
	seconds := func(value, defaultMinutes int) int {
		if value <= 0 {
			return defaultMinutes * 60
		}
		return value
	}
	listeningSec = seconds(a.listeningSeconds(t), 30)
	readingSec = seconds(t.Reading.DurationMinutes*60, 60)
	writingSec = seconds(t.Writing.DurationMinutes*60, 60)
	return listeningSec, readingSec, writingSec
}

func (a *App) ResetTest(packID, title string) {
	_ = a.State.ResetAttempt(packID)
	a.ConfirmResetPackID = ""
	a.page.Notify()
	if a.ActiveTest != nil && a.ActiveTest.ID == packID {
		a.AnnUI.Reset()
		a.FocusedNoteID = ""
		a.NotesOpen = false
		a.LightboxImageURL = ""
	}
	if title != "" {
		a.ShowToast(fmt.Sprintf("Reset progress for %s", title), false)
	}
}

func (a *App) RestartTest(packID string) {
	_ = a.State.ResetAttempt(packID)
	a.ConfirmResetPackID = ""
	a.OpenTest(packID, "listening", "full")
}

func (a *App) OpenResults(packID, tab string) {
	if a.packBusy(packID) {
		return
	}
	t, err := a.Packs.LoadTest(packID)
	if err != nil {
		a.ShowToast(fmt.Sprintf("Failed to load %s: %v", packID, err), true)
		return
	}
	a.historyReview = nil
	a.ActiveTest = t
	a.startReview(tab)
}

func (a *App) startReview(tab string) {
	a.ConfirmResetPackID = ""
	a.Scrubbing, a.ScrubWasPlaying = false, false
	a.Audio.Close()
	a.PlayingPart = 0
	if parts := a.ActiveTest.Listening.Parts; len(parts) > 0 {
		a.ReviewPart = parts[0].PartNumber
		if tab == "listening" {
			a.loadPartAudio(a.ReviewPart)
		}
	} else if tab == "listening" {
		tab = "reading"
	}
	a.ResultsTab = tab
	a.ReviewReadingPart = 1
	a.ReviewFocusQ.Set(0)
	a.ReviewScrollPassageQ = 0
	a.ReviewScrollCardQ = 0
	a.ReviewWrongOnly = false
	a.Screen = ScreenResults
	a.resetReviewScroll()
	a.syncPlayback()
	a.page.Notify()
}

func (a *App) loadPartAudio(partNum int) {
	defer a.syncPlayback()
	a.Scrubbing, a.ScrubWasPlaying = false, false
	a.PlayingPart = 0
	if a.ActiveTest == nil {
		a.Audio.Close()
		return
	}
	part := a.ActiveTest.Listening.Part(partNum)
	if part == nil || part.AudioURL == "" {
		a.Audio.Close()
		return
	}
	if err := a.loadAudioAsset(a.reviewSource(a.ActiveTest.ID), part.AudioURL); err != nil {
		a.Audio.Close()
		a.ShowToast(fmt.Sprintf("Could not open Part %d audio: %v", partNum, err), true)
		return
	}
	a.PlayingPart = partNum
}

func (a *App) loadPackImage(packID, relPath string) ui.ImageSource {
	if relPath == "" {
		return nil
	}
	packID = a.reviewSource(packID)
	abs := a.Packs.ResolveAsset(packID, relPath)
	if src, ok := a.imgCache[abs]; ok {
		return src
	}
	raw, err := a.Packs.ReadAssetBytes(packID, relPath)
	if err != nil {
		return nil
	}
	src, err := ui.DecodeImage(raw)
	if err != nil {
		return nil
	}
	a.imgCache[abs] = src
	return src
}

func (a *App) activeAttempt() *state.Attempt {
	if a.ActiveTest == nil {
		return nil
	}
	if a.historyReview != nil {
		return &a.historyReview.response.Attempt
	}
	if a.Screen == ScreenResults {
		att := a.State.Attempts[a.ActiveTest.ID]
		return &att
	}
	return a.State.GetOrCreateAttempt(a.ActiveTest.ID)
}

func (a *App) saveAttempt(att *state.Attempt) {
	if a.ActiveTest == nil || att == nil || a.historyReview != nil {
		return
	}
	a.answers.Notify()
	att.UpdatedAt = time.Now()
	a.State.Attempts[a.ActiveTest.ID] = *att
	if err := a.State.Save(); err != nil {
		a.ShowToast("Could not save progress: "+err.Error(), true)
	}
}

func (a *App) View() {
	c := ui.Current()
	c.SetTheme(appThemeFor(a.State.Settings.Theme))
	a.bindFullScreen()
	a.narrowHome = ui.NewMemo(func() bool { w := c.Size().Get().Width; return w > 0 && w < 860 })
	a.audioLoop = a.trackPlayback()
	ui.OnCleanup(func() {
		a.audioLoop = nil
		a.narrowHome = nil
		a.fullScreen = nil
	})
	ui.Show(func() bool {
		a.page.Get()
		return a.Screen == ScreenExam && a.ActiveTest != nil
	}, func() {
		ui.OnCleanup(a.writingCoach.reset)
		a.runExamClock()
	})

	ui.Dynamic(func() {
		a.page.Get()
		switch a.Screen {
		case ScreenExam:
			a.viewExam()
		case ScreenResults:
			a.viewResults()
		default:
			a.catalog.Get()
			a.viewHome()
		}
	})
	ui.Dynamic(func() {
		a.toast.Get()
		a.viewToastOverlay()
	})
}

// runExamClock accounts for elapsed time even when a window is hidden.
func (a *App) runExamClock() {
	c := ui.Current()
	lastTick := c.Now()
	var tick func()
	var cancel func()
	tick = func() {
		now := c.Now()
		steps := int(now.Sub(lastTick) / time.Second)
		if steps > 0 {
			lastTick = lastTick.Add(time.Duration(steps) * time.Second)
			if !(a.ExamMode == "single" && a.ExamPaused) {
				if att := a.activeAttempt(); att != nil && att.RemainingSec[a.ActiveSection] > 0 {
					att.RemainingSec[a.ActiveSection] = max(0, att.RemainingSec[a.ActiveSection]-steps)
					a.State.Attempts[a.ActiveTest.ID] = *att
					a.examTime.Notify()
				}
			}
		}
		cancel = c.After(lastTick.Add(time.Second).Sub(now), tick)
	}
	cancel = c.After(time.Second, tick)
	ui.OnCleanup(func() { cancel() })
}

func (a *App) resetReviewScroll() {
	a.reviewTextScroll.ScrollTo(0, 0)
	a.reviewCardsScroll.ScrollTo(0, 0)
}

func formatBytes(b int64) string {
	if b <= 0 {
		return "—"
	}
	const mb = 1024 * 1024
	if b >= mb {
		return fmt.Sprintf("%.1f MB", float64(b)/float64(mb))
	}
	return fmt.Sprintf("%d KB", b/1024)
}

func formatDuration(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	sec := int(d.Seconds())
	return fmt.Sprintf("%02d:%02d", sec/60, sec%60)
}

func (a *App) AddVocabWord(word, contextText string) {
	word = strings.TrimSpace(word)
	if word == "" {
		return
	}
	for _, v := range a.State.Vocab {
		if strings.EqualFold(v.Word, word) {
			a.ShowToast(fmt.Sprintf("“%s” is already in Vocabulary", word), false)
			return
		}
	}
	item := state.VocabItem{
		ID:        fmt.Sprintf("voc-%d", time.Now().UnixNano()),
		Word:      word,
		Context:   strings.TrimSpace(contextText),
		CreatedAt: time.Now(),
	}
	if a.ActiveTest != nil {
		item.TestID = a.ActiveTest.ID
		item.TestTitle = a.ActiveTest.Title
	}
	a.State.Vocab = append([]state.VocabItem{item}, a.State.Vocab...)
	_ = a.State.Save()
	a.ShowToast(fmt.Sprintf("Saved “%s” to Vocabulary", word), false)
}

func (a *App) ExportReviewMarkdown(title, section string, score scoring.SectionScore) {
	var b strings.Builder
	secTitle := section
	if len(secTitle) > 0 {
		secTitle = strings.ToUpper(secTitle[:1]) + secTitle[1:]
	}
	fmt.Fprintf(&b, "# %s — %s Review\n\n", title, secTitle)
	pct := 0
	if score.Total > 0 {
		pct = int(math.Round(float64(score.RawScore) * 100 / float64(score.Total)))
	}
	fmt.Fprintf(&b, "- **Score**: %d / %d (%d%%)\n", score.RawScore, score.Total, pct)
	if score.Total >= 35 {
		fmt.Fprintf(&b, "- **Estimated Band**: %.1f\n", score.Band)
	}
	fmt.Fprintf(&b, "- **Exported**: %s\n\n---\n\n", time.Now().Format("2006-01-02 15:04"))
	for _, d := range score.Details {
		status := "❌ Wrong"
		if d.IsCorrect {
			status = "✅ Correct"
		} else if strings.TrimSpace(d.UserAnswer) == "" {
			status = "⬜ Blank"
		}
		fmt.Fprintf(&b, "### Question %d (%s)\n", d.Number, status)
		if d.Prompt != "" {
			fmt.Fprintf(&b, "> %s\n\n", d.Prompt)
		}
		ua := formatOptionLabel(d.UserAnswer, d.Options)
		if strings.TrimSpace(ua) == "" {
			ua = "—"
		}
		keyParts := make([]string, 0, len(d.CorrectAnswers))
		for _, ans := range d.CorrectAnswers {
			keyParts = append(keyParts, formatOptionLabel(ans, d.Options))
		}
		fmt.Fprintf(&b, "- **Your Answer**: %s\n- **Key**: %s\n", ua, strings.Join(keyParts, " / "))
		if strings.TrimSpace(d.Explanation) != "" {
			fmt.Fprintf(&b, "\n%s\n", d.Explanation)
		}
		b.WriteString("\n---\n\n")
	}
	md := b.String()
	safeName := strings.ReplaceAll(strings.ToLower(section), " ", "-")
	defaultName := fmt.Sprintf("prep9-%s-review-%s.md", safeName, time.Now().Format("2006-01-02"))
	a.saveMarkdownFile(defaultName, md)
}
