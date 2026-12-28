package app

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/jiayx/prep9/internal/pack"
	"github.com/jiayx/prep9/internal/scoring"
	"github.com/jiayx/prep9/internal/state"
)

type historicalReview struct {
	record   state.PracticeRecord
	response *state.Submission
	source   string
}

func submissionScore(t *pack.IeltsTest, att *state.Attempt, section string) scoring.SectionScore {
	switch section {
	case "listening":
		return scoring.ScoreListening(t, att.ListeningAnswers)
	case "reading":
		return scoring.ScoreReading(t, att.ReadingAnswers)
	default:
		return scoring.SectionScore{}
	}
}

func scoreByType(score scoring.SectionScore) map[string]state.TypeStat {
	result := map[string]state.TypeStat{}
	for _, d := range score.Details {
		kind := d.Type
		if kind == "" {
			kind = "other"
		}
		n := result[kind]
		n.Total++
		if d.IsCorrect {
			n.Correct++
		}
		result[kind] = n
	}
	return result
}

func (a *App) capture(rec *state.PracticeRecord, p *pack.InstalledPack, att *state.Attempt, score scoring.SectionScore) error {
	if p == nil {
		return errors.New("original pack unavailable")
	}
	if err := a.Packs.Preserve(*p); err != nil {
		return err
	}
	data := state.Submission{Attempt: *att, Marks: make(map[int]state.Mark, len(score.Details))}
	for _, d := range score.Details {
		data.Marks[d.Number] = state.Mark{Answers: d.CorrectAnswers, Correct: d.IsCorrect}
	}
	if err := rec.Capture(data); err != nil {
		return err
	}
	rec.ContentSHA256 = p.Manifest.ContentSHA256
	rec.QuestionsSHA256 = p.Manifest.QuestionsSHA256
	return nil
}

func (a *App) RecordPracticeSubmission(section string) bool {
	if a.ActiveTest == nil || a.historyReview != nil {
		return false
	}
	att := a.activeAttempt()
	p := a.InstalledByID(a.ActiveTest.ID)
	score := submissionScore(a.ActiveTest, att, section)
	l, r, w := a.computeSectionDurations(a.ActiveTest)
	duration := map[string]int{"listening": l, "reading": r, "writing": w}[section]
	now := time.Now()
	rec := state.PracticeRecord{
		ID: fmt.Sprintf("rec-%d", now.UnixNano()), TestID: a.ActiveTest.ID, Title: a.ActiveTest.Title,
		Section: section, RawScore: score.RawScore, Total: score.Total, Band: score.Band,
		DurationSec: max(0, duration-att.RemainingSec[section]), CompletedAt: now, ByType: scoreByType(score),
	}
	if err := a.capture(&rec, p, att, score); err != nil {
		a.ShowToast("Could not save submission: "+err.Error(), true)
		return false
	}
	a.State.History = append([]state.PracticeRecord{rec}, a.State.History...)
	if err := a.State.Save(); err != nil {
		a.State.History = a.State.History[1:]
		a.ShowToast("Could not save submission: "+err.Error(), true)
		return false
	}
	return true
}

func (a *App) readingDraftKey(id string) string {
	att, ok := a.State.Attempts[id]
	if !ok || len(att.ReadingAnswers) == 0 {
		return ""
	}
	if a.State.LatestRecord(id) != nil {
		// A submitted paper must match all prompts, even unanswered questions.
		return a.Packs.DraftKey(id, map[int]string{})
	}
	return a.Packs.DraftKey(id, att.ReadingAnswers)
}

// Capture the part of a reading exercise already answered before replacing the
// files. Imports can include multiple packs, for which the IDs aren't known yet.
func (a *App) rememberDrafts(onlyID string) {
	if a.pendingDrafts == nil {
		a.pendingDrafts = map[string]string{}
	}
	for _, p := range a.Installed {
		id := p.Manifest.ID
		if onlyID != "" && onlyID != id || p.Manifest.Kind != "reading-passage" || a.pendingDrafts[id] != "" {
			continue
		}
		if key := a.readingDraftKey(id); key != "" {
			a.pendingDrafts[id] = key
		}
	}
}

// Only recover an old summary when the last saved sheet is contemporaneous
// with that submission and reproduces its full score breakdown.
func (a *App) bindInstalledVersions() error {
	changed := false
	referenced := map[string]bool{}
	for _, rec := range a.State.History {
		if len(rec.Submission) != 0 {
			referenced[rec.ContentSHA256] = true
		}
	}
	for i := range a.Installed {
		p := &a.Installed[i]
		id := p.Manifest.ID
		if referenced[p.Manifest.ContentSHA256] {
			if err := a.Packs.Preserve(*p); err != nil {
				return err
			}
		}
		if a.State.Versions[id] == "" {
			att, ok := a.State.Attempts[id]
			last := a.State.LatestRecord(id)
			if !ok && last == nil {
				continue
			}
			if last != nil && ok && len(last.Submission) == 0 {
				delta := last.CompletedAt.Sub(att.UpdatedAt)
				if delta >= 0 && delta < time.Second {
					test, err := a.Packs.LoadTest(id)
					if err != nil {
						return err
					}
					score := submissionScore(test, &att, last.Section)
					if score.RawScore == last.RawScore && score.Total == last.Total && maps.Equal(scoreByType(score), last.ByType) {
						if err := a.capture(last, p, &att, score); err != nil {
							return err
						}
					}
				}
			}
		}
		if prev := a.pendingDrafts[id]; prev != "" && a.State.Versions[id] != p.Manifest.QuestionsSHA256 {
			if _, parked := a.State.Attempts[id+"@"+p.Manifest.QuestionsSHA256]; !parked &&
				prev == a.readingDraftKey(id) {
				test, err := a.Packs.LoadTest(id)
				if err != nil {
					return err
				}
				alignReadingNotes(test, a.State.Attempts[id].Annotations)
				a.State.Versions[id] = p.Manifest.QuestionsSHA256
				changed = true
			}
		}
		if a.State.SelectVersion(id, p.Manifest.QuestionsSHA256) {
			changed = true
		}
	}
	if changed {
		return a.State.Save()
	}
	return nil
}

func (a *App) deleteHistory(record state.PracticeRecord) {
	if a.packBusy(record.TestID) {
		return
	}
	original := a.State.History
	a.State.History = slices.DeleteFunc(slices.Clone(original), func(rec state.PracticeRecord) bool {
		return rec.ID == record.ID
	})
	if err := a.State.Save(); err != nil {
		a.State.History = original
		a.ShowToast("Could not delete record: "+err.Error(), true)
		return
	}
	if record.ContentSHA256 != "" && !slices.ContainsFunc(a.State.History, func(rec state.PracticeRecord) bool {
		return rec.ContentSHA256 == record.ContentSHA256
	}) {
		if err := a.Packs.ForgetRevision(record.ContentSHA256); err != nil {
			a.ShowToast("Could not remove unused review files: "+err.Error(), true)
		}
	}
	a.page.Notify()
}

func (a *App) reviewSource(id string) string {
	if h := a.historyReview; h != nil && h.record.TestID == id {
		return h.source
	}
	return id
}

func (a *App) OpenHistory(recordID string) {
	for _, rec := range a.State.History {
		if rec.ID != recordID {
			continue
		}
		if a.packBusy(rec.TestID) {
			return
		}
		if len(rec.Submission) == 0 {
			a.ShowToast("Only the original score was saved for this attempt.", false)
			return
		}
		response, err := rec.Restore()
		if err != nil {
			a.ShowToast("Cannot restore submission: "+err.Error(), true)
			return
		}
		source := pack.ArchiveID(rec.ContentSHA256)
		if p := a.InstalledByID(rec.TestID); p != nil && p.Manifest.ContentSHA256 == rec.ContentSHA256 {
			source = rec.TestID
		}
		if source == "" {
			a.ShowToast("Missing original pack revision", true)
			return
		}
		test, err := a.Packs.LoadTest(source)
		if err != nil || test.ID != rec.TestID {
			a.ShowToast("Original pack unavailable. Reinstall the version used for this attempt.", true)
			return
		}
		a.historyReview = &historicalReview{record: rec, response: response, source: source}
		a.ActiveTest = test
		a.startReview(rec.Section)
		return
	}
}

func (a *App) reviewScore(section string, att *state.Attempt) scoring.SectionScore {
	score := submissionScore(a.ActiveTest, att, section)
	h := a.historyReview
	if h == nil || h.record.Section != section {
		return score
	}
	score.RawScore, score.Total, score.Band = h.record.RawScore, h.record.Total, h.record.Band
	for i, d := range score.Details {
		if mark, ok := h.response.Marks[d.Number]; ok {
			score.Details[i].CorrectAnswers = mark.Answers
			score.Details[i].IsCorrect = mark.Correct
		}
	}
	return score
}
