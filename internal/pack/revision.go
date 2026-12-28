package pack

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/v2"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
)

// Revision separates an exact copy of the review material from the identity
// used for progress. A new explanation or frequency tag keeps the same questions.
type Revision struct {
	ContentSHA256   string `json:"contentSha256,omitempty"`
	QuestionsSHA256 string `json:"questionsSha256,omitempty"`
}

type Change int

const (
	Unchanged Change = iota
	DetailsChanged
	QuestionsChanged
)

func (p InstalledPack) Compare(e CatalogEntry) Change {
	m := p.Manifest
	if e.QuestionsSHA256 != "" && m.QuestionsSHA256 != "" && e.QuestionsSHA256 != m.QuestionsSHA256 {
		return QuestionsChanged
	}
	if e.Title != m.Title || e.Book != m.Book || !slices.Equal(e.Tags, m.Tags) || !maps.Equal(e.Facets, m.Facets) {
		return DetailsChanged
	}
	switch {
	case e.ContentSHA256 != "" && m.ContentSHA256 != "":
		if e.ContentSHA256 != m.ContentSHA256 {
			return DetailsChanged
		}
	case e.SHA256 != "" && p.ZipSHA256 != "":
		if !strings.EqualFold(e.SHA256, p.ZipSHA256) {
			return DetailsChanged
		}
	case e.Version != "" && e.Version != m.Version:
		return DetailsChanged
	}
	return Unchanged
}

type fileHashes map[string][sha256.Size]byte

func (files fileHashes) digest() string {
	h := sha256.New()
	for _, name := range slices.Sorted(maps.Keys(files)) {
		sum := files[name]
		h.Write([]byte(name))
		h.Write([]byte{0})
		h.Write(sum[:])
	}
	return hex.EncodeToString(h.Sum(nil))
}

var noteInstruction = regexp.MustCompile(`(?i)complete the (notes|flow[- ]?chart)\b`)

// Keep the reading projection in sync with question_digest in the publisher.
// Work on the wire representation so optional fields have identical semantics.
func revisionFor(test []byte, files fileHashes) (Revision, error) {
	return projectRevision(test, files, nil)
}

// DraftKey ignores only wording in unanswered slots. The passage, all answer
// keys, selected options, and every answered prompt must still match. We
// deliberately skip image-based exercises since their assets can also change.
func (m *Manager) DraftKey(id string, answers map[int]string) string {
	if answers == nil {
		return ""
	}
	raw, err := m.ReadAssetBytes(id, "test.json")
	if err != nil {
		return ""
	}
	r, err := projectRevision(raw, nil, answers)
	if err != nil {
		return ""
	}
	return r.QuestionsSHA256
}

func projectRevision(test []byte, files fileHashes, draft map[int]string) (Revision, error) {
	var doc map[string]any
	if err := json.Unmarshal(test, &doc); err != nil {
		return Revision{}, fmt.Errorf("test.json: %w", err)
	}
	reading, _ := doc["reading"].(map[string]any)
	passages, _ := reading["passages"].([]any)
	listening, _ := doc["listening"].(map[string]any)
	parts, _ := listening["parts"].([]any)
	for _, p := range passages {
		passage, _ := p.(map[string]any)
		if len(parts) == 0 {
			delete(passage, "subtitle")
		}
		groups, _ := passage["groups"].([]any)
		for _, g := range groups {
			group, _ := g.(map[string]any)
			if draft != nil && (group["imageUrl"] != nil || group["imageUrls"] != nil) {
				return Revision{}, errors.New("image-dependent question")
			}
			delete(group, "layout")
			delete(group, "id")
			blocks, _ := group["notesBlocks"].([]any)
			for _, item := range blocks {
				block, _ := item.(map[string]any)
				delete(block, "headingBoldRunes")
			}
			if draft != nil {
				delete(group, "notesBlocks")
				title, _ := group["title"].(string)
				instruction, _ := group["instruction"].(string)
				if noteInstruction.MatchString(title + " " + instruction) {
					const end = "for each answer."
					if prefix, _, found := strings.Cut(instruction, end); found {
						group["instruction"] = prefix + end
					}
				}
			}
			questions, _ := group["questions"].([]any)
			for _, v := range questions {
				q, _ := v.(map[string]any)
				delete(q, "explanation")
				if number, ok := q["number"].(float64); len(draft) > 0 && ok && strings.TrimSpace(draft[int(number)]) == "" {
					delete(q, "prompt")
				}
				if prompt, ok := q["prompt"].(string); ok && q["type"] == "match" {
					q["prompt"] = strings.TrimSuffix(prompt, " _____")
				}
			}
		}
	}
	questions := fileHashes{}
	for name, hash := range files {
		if strings.HasPrefix(name, "images/") {
			questions[name] = hash
		}
	}
	for _, key := range []string{"reading", "listening", "writing"} {
		section, _ := doc[key].(map[string]any)
		if len(section) == 0 {
			continue
		}
		if key == "listening" {
			parts, _ := section["parts"].([]any)
			if len(parts) == 0 {
				continue
			}
			// The transcript and timings belong to review, not to the answer sheet.
			for _, p := range parts {
				part, _ := p.(map[string]any)
				delete(part, "transcript")
				delete(part, "audioUrl")
			}
		}
		if key == "writing" && section["durationMinutes"] == float64(0) {
			continue
		}
		raw, err := json.Marshal(section, json.Deterministic(true))
		if err != nil {
			return Revision{}, err
		}
		questions[key] = sha256.Sum256(raw)
	}
	return Revision{ContentSHA256: files.digest(), QuestionsSHA256: questions.digest()}, nil
}

func (r Revision) check(expected Revision) error {
	if (expected.ContentSHA256 != "" && expected.ContentSHA256 != r.ContentSHA256) ||
		(expected.QuestionsSHA256 != "" && expected.QuestionsSHA256 != r.QuestionsSHA256) {
		return errors.New("pack contents do not match the published revision")
	}
	return nil
}

func verifyPack(man *Manifest, raw []byte, files fileHashes, expected CatalogEntry, timings func() ([]byte, error)) error {
	if man.ID == "" || sanitizeID(man.ID) != man.ID || expected.ID != "" && expected.ID != man.ID {
		return errors.New("invalid pack ID or catalog ID mismatch")
	}
	test, err := decodeTest(raw, timings)
	if err != nil {
		return err
	}
	if test.ID != man.ID {
		return errors.New("test ID does not match the manifest")
	}
	rev, err := revisionFor(raw, files)
	if err != nil {
		return err
	}
	if err = rev.check(man.Revision); err != nil {
		return err
	}
	if err = rev.check(expected.Revision); err != nil {
		return err
	}
	man.Revision = rev
	return nil
}

// Archived versions live outside the namespace of user-installable pack IDs.
func ArchiveID(hash string) string {
	if len(hash) != sha256.Size*2 {
		return ""
	}
	if _, err := hex.DecodeString(hash); err != nil {
		return ""
	}
	return ".history/" + hash
}

func assetID(id string) string {
	if sum, ok := strings.CutPrefix(id, ".history/"); ok && ArchiveID(sum) != "" {
		return id
	}
	return sanitizeID(id)
}
