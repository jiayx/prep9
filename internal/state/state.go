package state

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

type ContrastMode string

const (
	ContrastStandard      ContrastMode = "standard"
	ContrastWhiteOnBlack  ContrastMode = "white-on-black"
	ContrastYellowOnBlack ContrastMode = "yellow-on-black"
)

type TextSizeMode string

const (
	TextSizeRegular    TextSizeMode = "regular"
	TextSizeLarge      TextSizeMode = "large"
	TextSizeExtraLarge TextSizeMode = "extra-large"
)

type ThemeMode string

const (
	ThemeLight ThemeMode = "light"
	ThemeDark  ThemeMode = "dark"
)

type DisplaySettings struct {
	Contrast      ContrastMode `json:"contrast"`
	TextSize      TextSizeMode `json:"textSize"`
	Theme         ThemeMode    `json:"theme,omitempty"`
	WritingTarget float64      `json:"writingTarget,omitempty"`
}

type TypeStat struct {
	Correct int `json:"correct"`
	Total   int `json:"total"`
}

type PracticeRecord struct {
	ID              string              `json:"id"`
	TestID          string              `json:"testId"`
	Title           string              `json:"title"`
	Section         string              `json:"section"` // "reading" | "listening" | "writing" | "full"
	RawScore        int                 `json:"rawScore"`
	Total           int                 `json:"total"`
	Band            float64             `json:"band"`
	DurationSec     int                 `json:"durationSec"`
	CompletedAt     time.Time           `json:"completedAt"`
	ByType          map[string]TypeStat `json:"byType,omitempty"`
	QuestionsSHA256 string              `json:"questionsSha256,omitempty"`
	ContentSHA256   string              `json:"contentSha256,omitempty"`
	Submission      []byte              `json:"submission,omitempty"`
}

type VocabItem struct {
	ID        string    `json:"id"`
	Word      string    `json:"word"`
	Context   string    `json:"context,omitempty"`
	Note      string    `json:"note,omitempty"`
	TestID    string    `json:"testId,omitempty"`
	TestTitle string    `json:"testTitle,omitempty"`
	Mastered  bool      `json:"mastered,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
}

type Annotation struct {
	ID          string  `json:"id"`
	ContainerID string  `json:"containerId"`
	StartOffset int     `json:"startOffset"`
	EndOffset   int     `json:"endOffset"`
	Text        string  `json:"text"`
	Note        *string `json:"note,omitempty"` // nil = simple Highlight, non-nil = Note
}

type Attempt struct {
	TestID           string         `json:"testId"`
	ListeningAnswers map[int]string `json:"listeningAnswers"`
	ReadingAnswers   map[int]string `json:"readingAnswers"`
	WritingTask1     string         `json:"writingTask1"`
	WritingTask2     string         `json:"writingTask2"`
	Annotations      []Annotation   `json:"annotations"`
	RemainingSec     map[string]int `json:"remainingSec"`
	UpdatedAt        time.Time      `json:"updatedAt"`
}

type AppState struct {
	CandidateID string             `json:"candidateId"`
	CatalogURLs []string           `json:"catalogUrls"`
	Settings    DisplaySettings    `json:"settings"`
	Attempts    map[string]Attempt `json:"attempts"`
	Versions    map[string]string  `json:"versions,omitempty"`
	History     []PracticeRecord   `json:"history,omitempty"`
	Vocab       []VocabItem        `json:"vocab,omitempty"`
	filePath    string
	storage     stateStorage
}

func newDefaultState(path string) *AppState {
	return &AppState{
		CandidateID: "IELTS-001024",
		Settings: DisplaySettings{
			Contrast: ContrastStandard,
			TextSize: TextSizeRegular,
		},
		Attempts: map[string]Attempt{},
		filePath: path,
	}
}

func (s *AppState) FilePath() string {
	return s.filePath
}

func (s *AppState) DataDir() string {
	if s.filePath == "" {
		return ""
	}
	return filepath.Dir(s.filePath)
}

func (s *AppState) ExportBytes() ([]byte, error) {
	return json.MarshalIndent(s, "", "  ")
}

func (s *AppState) ImportFrom(path string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var incoming AppState
	if err := json.Unmarshal(raw, &incoming); err != nil {
		return err
	}
	if incoming.CandidateID != "" {
		s.CandidateID = incoming.CandidateID
	}
	if incoming.CatalogURLs != nil {
		s.CatalogURLs = incoming.CatalogURLs
	}
	if incoming.Settings.Contrast != "" {
		s.Settings.Contrast = incoming.Settings.Contrast
	}
	if incoming.Settings.TextSize != "" {
		s.Settings.TextSize = incoming.Settings.TextSize
	}
	if incoming.Settings.Theme != "" {
		s.Settings.Theme = incoming.Settings.Theme
	}
	if incoming.Settings.WritingTarget != 0 {
		s.Settings.WritingTarget = incoming.Settings.WritingTarget
	}
	if incoming.Attempts != nil {
		s.Attempts = incoming.Attempts
		s.Versions = incoming.Versions
	}
	if incoming.History != nil {
		s.History = incoming.History
	}
	if incoming.Vocab != nil {
		s.Vocab = incoming.Vocab
	}
	s.normalizeLocalTimes()
	return s.Save()
}

func (s *AppState) normalizeLocalTimes() {
	for k, a := range s.Attempts {
		if !a.UpdatedAt.IsZero() {
			a.UpdatedAt = a.UpdatedAt.Local()
			s.Attempts[k] = a
		}
	}
	for i := range s.History {
		if !s.History[i].CompletedAt.IsZero() {
			s.History[i].CompletedAt = s.History[i].CompletedAt.Local()
		}
	}
	for i := range s.Vocab {
		if !s.Vocab[i].CreatedAt.IsZero() {
			s.Vocab[i].CreatedAt = s.Vocab[i].CreatedAt.Local()
		}
	}
}

func (s *AppState) LatestRecord(testID string) *PracticeRecord {
	var best *PracticeRecord
	var previous *PracticeRecord
	for i := range s.History {
		rec := &s.History[i]
		if rec.TestID != testID {
			continue
		}
		if rec.QuestionsSHA256 == s.Versions[testID] && (best == nil || rec.CompletedAt.After(best.CompletedAt)) {
			best = rec
		}
		if len(rec.Submission) != 0 && (previous == nil || rec.CompletedAt.After(previous.CompletedAt)) {
			previous = rec
		}
	}
	// An unchanged sheet may have been carried across a layout correction.
	// Match the exact saved sheet, and never rewrite its original revision.
	if best == nil && previous != nil {
		if att, ok := s.Attempts[testID]; ok && !att.UpdatedAt.IsZero() {
			if saved, err := previous.Restore(); err == nil && saved.Attempt.UpdatedAt.Equal(att.UpdatedAt) {
				return previous
			}
		}
	}
	return best
}

func (s *AppState) GetOrCreateAttempt(testID string) *Attempt {
	return s.GetOrCreateAttemptWithDurations(testID, 30*60, 60*60, 60*60)
}

func (s *AppState) GetOrCreateAttemptWithDurations(testID string, listeningSec, readingSec, writingSec int) *Attempt {
	if listeningSec <= 0 {
		listeningSec = 30 * 60
	}
	if readingSec <= 0 {
		readingSec = 60 * 60
	}
	if writingSec <= 0 {
		writingSec = 60 * 60
	}
	a, ok := s.Attempts[testID]
	if !ok {
		if s.Attempts == nil {
			s.Attempts = make(map[string]Attempt)
		}
		a = Attempt{
			TestID:           testID,
			ListeningAnswers: map[int]string{},
			ReadingAnswers:   map[int]string{},
			RemainingSec: map[string]int{
				"listening": listeningSec,
				"reading":   readingSec,
				"writing":   writingSec,
			},
			UpdatedAt: time.Now(),
		}
		s.Attempts[testID] = a
	}
	if a.ListeningAnswers == nil {
		a.ListeningAnswers = map[int]string{}
	}
	if a.ReadingAnswers == nil {
		a.ReadingAnswers = map[int]string{}
	}
	if a.RemainingSec == nil {
		a.RemainingSec = map[string]int{"listening": listeningSec, "reading": readingSec, "writing": writingSec}
	}
	s.Attempts[testID] = a
	ret := s.Attempts[testID]
	return &ret
}

func (s *AppState) ResetAttempt(testID string) error {
	delete(s.Attempts, testID)
	return s.Save()
}
