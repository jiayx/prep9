package state

import (
	"bytes"
	"compress/gzip"
	"encoding/json/v2"
	"errors"
	"io"
)

// The exact exercise and its assets are stored once per content revision.
// The much smaller response is private to one submission, including its notes.
type Submission struct {
	Attempt Attempt      `json:"attempt"`
	Marks   map[int]Mark `json:"marks,omitempty"`
}

type Mark struct {
	Answers []string `json:"answers"`
	Correct bool     `json:"correct"`
}

func (r *PracticeRecord) Capture(data Submission) error {
	var buf bytes.Buffer
	writer := gzip.NewWriter(&buf)
	if err := json.MarshalWrite(writer, data); err != nil {
		return err
	}
	if err := writer.Close(); err != nil {
		return err
	}
	r.Submission = buf.Bytes()
	return nil
}

func (r PracticeRecord) Restore() (*Submission, error) {
	reader, err := gzip.NewReader(bytes.NewReader(r.Submission))
	if err != nil {
		return nil, err
	}
	defer reader.Close()
	var data Submission
	if err := json.UnmarshalRead(io.LimitReader(reader, 32<<20), &data); err != nil {
		return nil, err
	}
	if data.Attempt.TestID != r.TestID {
		return nil, errors.New("saved response belongs to another test")
	}
	return &data, nil
}

// A draft belongs to one question set. Park it when the questions change,
// and put it back if the same edition is installed again. '@' is not a pack ID character.
func (s *AppState) SelectVersion(id, questions string) bool {
	if questions == "" || s.Versions[id] == questions {
		return false
	}
	if s.Versions == nil {
		s.Versions = map[string]string{}
	}
	move := func(from, to string) {
		if attempt, ok := s.Attempts[from]; ok {
			delete(s.Attempts, from)
			attempt.TestID = to
			s.Attempts[to] = attempt
		}
	}
	if previous := s.Versions[id]; previous != "" {
		move(id, id+"@"+previous)
	}
	move(id+"@"+questions, id)
	s.Versions[id] = questions
	return true
}
