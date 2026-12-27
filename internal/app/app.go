package app

import (
	"context"
	"fmt"
	"math"
	"runtime"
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
	SearchQuery           ui.Signal[string]
	LibraryStatus         string // "all" | "practiced" | "unstarted"
	LibraryPart           string // "All Parts" | "P1" | "P2" | "P3" | "Full"
	LibraryCompact        bool
	OverviewFilter        string // "all" | "reading" | "listening"
	OverviewTypeFilter    string // "all" | "reading" | "listening"
	VocabSearch           ui.Signal[string]
	VocabFilter           string // "all" | "learning" | "mastered"
	StoreSearch           ui.Signal[string]
	StoreSourceURL        string            // "" = All sources
	StoreCategory         string            // "All Categories" or specific Book
	StoreFacets           map[string]string // Generic facetKey -> selected value (empty = All)
	StoreStatus           string            // "all" | "not-installed" | "installed"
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
	ActiveTimings  pack.TestTimings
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
		PlayingPart:        1,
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

func (a *App) RefreshInstalled() {
	list, err := a.Packs.ListInstalled()
	if err == nil {
		a.Installed = list
		a.catalog.Notify()
	}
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
	p, err := a.Packs.InstallZip(zipPath)
	if err != nil {
		a.ShowToast(fmt.Sprintf("Import failed: %v", err), true)
		return
	}
	a.RefreshInstalled()
	a.ShowToast(fmt.Sprintf("Installed %s", p.Manifest.Title), false)
}

func (a *App) restoreBackup(err error) {
	if err != nil {
		a.ShowToast(fmt.Sprintf("Import failed: %v", err), true)
		return
	}
	ui.Current().SetTheme(appThemeFor(a.State.Settings.Theme))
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
	a.dlMu.Lock()
	if cur, ok := a.Downloads[entry.ID]; ok && cur.Active {
		a.dlMu.Unlock()
		return
	}
	dp := &DownloadProgress{Active: true, Total: entry.SizeBytes}
	a.Downloads[entry.ID] = dp
	a.dlMu.Unlock()
	a.downloads.Notify()

	go func() {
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
		a.dlMu.Lock()
		dp.Active = false
		if err != nil {
			dp.Err = err.Error()
		} else {
			dp.Err = ""
		}
		a.dlMu.Unlock()

		if a.Window != nil {
			a.Window.Update(func() {
				a.RefreshInstalled()
				if err == nil {
					a.ShowToast(fmt.Sprintf("Installed %s", entry.Title), false)
				} else {
					a.ShowToast(fmt.Sprintf("Download failed: %v", err), true)
				}
			})
		}
	}()
}

func (a *App) OpenTest(packID, section, mode string) {
	t, err := a.Packs.LoadTest(packID)
	if err != nil {
		a.ShowToast(fmt.Sprintf("Failed to load %s: %v", packID, err), true)
		return
	}
	tm, _ := a.Packs.LoadTimings(packID)
	a.ActiveTest = t
	a.ActiveTimings = tm
	a.ActiveSection = section
	a.ExamMode = mode
	a.ActivePart = 1
	a.PlayingPart = 1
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
	if section == "listening" {
		a.loadPartAudio(1)
	}
	a.Screen = ScreenExam
	a.syncPlayback()
	a.page.Notify()
}

// computeSectionDurations returns initial section timers in seconds.
// For Listening, it follows official IELTS on Computer (Inspera): actual Part 1-4 audio total + 2 minutes review time.
func (a *App) computeSectionDurations(t *pack.IeltsTest) (listeningSec, readingSec, writingSec int) {
	var totalAudio time.Duration
	for _, p := range t.Listening.Parts {
		rel := p.AudioURL
		if rel == "" {
			rel = fmt.Sprintf("audio/p%d.mp3", p.PartNumber)
		}
		abs := a.Packs.ResolveAsset(t.ID, rel)
		totalAudio += player.ProbeDuration(abs)
	}
	if totalAudio > 0 {
		listeningSec = int(math.Round(totalAudio.Seconds())) + 2*60
	} else if t.Listening.DurationMinutes > 0 {
		listeningSec = t.Listening.DurationMinutes * 60
	} else {
		listeningSec = 30 * 60
	}

	if t.Reading.DurationMinutes > 0 {
		readingSec = t.Reading.DurationMinutes * 60
	} else {
		readingSec = 60 * 60
	}

	if t.Writing.DurationMinutes > 0 {
		writingSec = t.Writing.DurationMinutes * 60
	} else {
		writingSec = 60 * 60
	}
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
	t, err := a.Packs.LoadTest(packID)
	if err != nil {
		a.ShowToast(fmt.Sprintf("Failed to load %s: %v", packID, err), true)
		return
	}
	tm, _ := a.Packs.LoadTimings(packID)
	a.ActiveTest = t
	a.ActiveTimings = tm
	if tab == "listening" && len(t.Listening.Parts) == 0 && len(t.Reading.Passages) > 0 {
		tab = "reading"
	}
	a.ResultsTab = tab
	a.Scrubbing, a.ScrubWasPlaying = false, false
	a.ReviewPart = 1
	a.ReviewReadingPart = 1
	a.ReviewFocusQ.Set(0)
	a.ReviewScrollPassageQ = 0
	a.ReviewScrollCardQ = 0
	a.ReviewWrongOnly = false
	a.State.GetOrCreateAttempt(t.ID)
	a.Audio.Close()
	if tab == "listening" && len(t.Listening.Parts) > 0 {
		a.loadPartAudio(1)
	}
	a.Screen = ScreenResults
	a.resetReviewScroll()
	a.syncPlayback()
	a.page.Notify()
}

func (a *App) loadPartAudio(partNum int) {
	defer a.syncPlayback()
	a.Scrubbing, a.ScrubWasPlaying = false, false
	if a.ActiveTest == nil {
		return
	}
	rel := fmt.Sprintf("audio/p%d.mp3", partNum)
	for _, p := range a.ActiveTest.Listening.Parts {
		if p.PartNumber == partNum && p.AudioURL != "" {
			rel = p.AudioURL
			break
		}
	}
	abs := a.Packs.ResolveAsset(a.ActiveTest.ID, rel)
	if runtime.GOOS == "js" {
		raw, err := a.Packs.ReadAssetBytes(a.ActiveTest.ID, rel)
		if err != nil {
			a.Audio.Close()
			a.ShowToast(fmt.Sprintf("Could not open Part %d audio: %v", partNum, err), true)
			return
		}
		if err := a.Audio.LoadBytes(abs, raw); err == nil {
			a.PlayingPart = partNum
		}
		return
	}
	if err := a.Audio.Load(abs); err == nil {
		a.PlayingPart = partNum
	} else {
		a.ShowToast(fmt.Sprintf("Could not open Part %d audio: %v", partNum, err), true)
	}
}

func (a *App) loadPackImage(packID, relPath string) ui.ImageSource {
	if relPath == "" {
		return nil
	}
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
	att := a.State.GetOrCreateAttempt(a.ActiveTest.ID)
	return att
}

func (a *App) saveAttempt(att *state.Attempt) {
	if a.ActiveTest == nil || att == nil {
		return
	}
	a.answers.Notify()
	att.UpdatedAt = time.Now()
	a.State.Attempts[a.ActiveTest.ID] = *att
	_ = a.State.Save()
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
	}, a.runExamClock)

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

func (a *App) RecordPracticeSubmission(section string) {
	if a.ActiveTest == nil {
		return
	}
	att := a.activeAttempt()
	if att == nil {
		return
	}
	lDur, rDur, wDur := a.computeSectionDurations(a.ActiveTest)
	var score scoring.SectionScore
	var totalSec int
	switch section {
	case "listening":
		score = scoring.ScoreListening(a.ActiveTest, att.ListeningAnswers)
		totalSec = lDur
	case "reading":
		score = scoring.ScoreReading(a.ActiveTest, att.ReadingAnswers)
		totalSec = rDur
	default:
		totalSec = wDur
	}
	elapsed := max(0, totalSec-att.RemainingSec[section])
	byType := map[string]state.TypeStat{}
	for _, d := range score.Details {
		qt := d.Type
		if qt == "" {
			qt = "other"
		}
		st := byType[qt]
		st.Total++
		if d.IsCorrect {
			st.Correct++
		}
		byType[qt] = st
	}
	rec := state.PracticeRecord{
		ID:          fmt.Sprintf("rec-%d", time.Now().UnixNano()),
		TestID:      a.ActiveTest.ID,
		Title:       a.ActiveTest.Title,
		Section:     section,
		RawScore:    score.RawScore,
		Total:       score.Total,
		Band:        score.Band,
		DurationSec: elapsed,
		CompletedAt: time.Now(),
		ByType:      byType,
	}
	a.State.History = append([]state.PracticeRecord{rec}, a.State.History...)
	_ = a.State.Save()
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
