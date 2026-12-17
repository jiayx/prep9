//go:build !js

package state

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"

	_ "modernc.org/sqlite"
)

type stateStorage struct {
	db *sql.DB
}

func (s *AppState) Close() error {
	if s.storage.db != nil {
		err := s.storage.db.Close()
		s.storage.db = nil
		return err
	}
	return nil
}

func (s *AppState) ExportTo(destPath string) error {
	raw, err := s.ExportBytes()
	if err != nil {
		return err
	}
	return os.WriteFile(destPath, raw, 0o644)
}

func (s *AppState) ImportFrom(srcPath string) error {
	raw, err := os.ReadFile(srcPath)
	if err != nil {
		return err
	}
	return s.ImportBytes(raw)
}

func DefaultPath() (string, error) {
	var dir string
	if runtime.GOOS == "ios" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		dir = filepath.Join(home, "Documents")
	} else {
		cfg, err := os.UserConfigDir()
		if err != nil {
			return "", err
		}
		dir = filepath.Join(cfg, "prep9")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return filepath.Join(dir, "prep9.db"), nil
}

const sqliteSchema = `
CREATE TABLE IF NOT EXISTS meta (
	key   TEXT PRIMARY KEY,
	value TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS attempts (
	test_id           TEXT PRIMARY KEY,
	listening_answers TEXT NOT NULL,
	reading_answers   TEXT NOT NULL,
	writing_task1     TEXT NOT NULL,
	writing_task2     TEXT NOT NULL,
	annotations       TEXT NOT NULL,
	remaining_sec     TEXT NOT NULL,
	updated_at        INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS practice_history (
	id           TEXT PRIMARY KEY,
	test_id      TEXT NOT NULL,
	title        TEXT NOT NULL,
	section      TEXT NOT NULL,
	raw_score    INTEGER NOT NULL,
	total        INTEGER NOT NULL,
	band         REAL NOT NULL,
	duration_sec INTEGER NOT NULL,
	completed_at INTEGER NOT NULL,
	by_type      TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_history_section_time ON practice_history(section, completed_at DESC);
CREATE INDEX IF NOT EXISTS idx_history_test_id ON practice_history(test_id);

CREATE TABLE IF NOT EXISTS vocab (
	id         TEXT PRIMARY KEY,
	word       TEXT NOT NULL,
	context    TEXT NOT NULL,
	note       TEXT NOT NULL,
	test_id    TEXT NOT NULL,
	test_title TEXT NOT NULL,
	mastered   INTEGER NOT NULL,
	created_at INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_vocab_mastered_time ON vocab(mastered, created_at DESC);
`

func openSQLite(dbPath string) (*sql.DB, error) {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		return nil, err
	}
	dsn := fmt.Sprintf("file:%s?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=synchronous(NORMAL)", dbPath)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(sqliteSchema); err != nil {
		_ = db.Close()
		return nil, err
	}
	return db, nil
}

func Load(path string) (*AppState, error) {
	if path == "" {
		var err error
		path, err = DefaultPath()
		if err != nil {
			return nil, err
		}
	}

	s := newDefaultState(path)

	db, err := openSQLite(path)
	if err != nil {
		return nil, err
	}
	s.storage.db = db

	var metaCount int
	_ = db.QueryRow(`SELECT COUNT(*) FROM meta`).Scan(&metaCount)
	if metaCount == 0 {
		return s, nil
	}

	if rows, qerr := db.Query(`SELECT key, value FROM meta`); qerr == nil {
		defer rows.Close()
		for rows.Next() {
			var k, v string
			if rows.Scan(&k, &v) == nil {
				switch k {
				case "candidate_id":
					if v != "" {
						s.CandidateID = v
					}
				case "catalog_urls":
					_ = json.Unmarshal([]byte(v), &s.CatalogURLs)
				case "settings":
					_ = json.Unmarshal([]byte(v), &s.Settings)
				}
			}
		}
	}
	if s.Settings.Contrast == "" {
		s.Settings.Contrast = ContrastStandard
	}
	if s.Settings.TextSize == "" {
		s.Settings.TextSize = TextSizeRegular
	}

	if rows, qerr := db.Query(`SELECT test_id, listening_answers, reading_answers, writing_task1, writing_task2, annotations, remaining_sec, updated_at FROM attempts`); qerr == nil {
		defer rows.Close()
		for rows.Next() {
			var (
				a      Attempt
				la, ra string
				ann    string
				rem    string
				upd    int64
			)
			if rows.Scan(&a.TestID, &la, &ra, &a.WritingTask1, &a.WritingTask2, &ann, &rem, &upd) == nil {
				_ = json.Unmarshal([]byte(la), &a.ListeningAnswers)
				_ = json.Unmarshal([]byte(ra), &a.ReadingAnswers)
				_ = json.Unmarshal([]byte(ann), &a.Annotations)
				_ = json.Unmarshal([]byte(rem), &a.RemainingSec)
				a.UpdatedAt = time.Unix(0, upd)
				s.Attempts[a.TestID] = a
			}
		}
	}

	if rows, qerr := db.Query(`SELECT id, test_id, title, section, raw_score, total, band, duration_sec, completed_at, by_type FROM practice_history ORDER BY completed_at DESC`); qerr == nil {
		defer rows.Close()
		for rows.Next() {
			var (
				rec PracticeRecord
				ts  int64
				bt  string
			)
			if rows.Scan(&rec.ID, &rec.TestID, &rec.Title, &rec.Section, &rec.RawScore, &rec.Total, &rec.Band, &rec.DurationSec, &ts, &bt) == nil {
				rec.CompletedAt = time.Unix(0, ts)
				if bt != "" && bt != "null" && bt != "{}" {
					_ = json.Unmarshal([]byte(bt), &rec.ByType)
				}
				s.History = append(s.History, rec)
			}
		}
	}

	if rows, qerr := db.Query(`SELECT id, word, context, note, test_id, test_title, mastered, created_at FROM vocab ORDER BY created_at DESC`); qerr == nil {
		defer rows.Close()
		for rows.Next() {
			var (
				v        VocabItem
				mastered int
				ts       int64
			)
			if rows.Scan(&v.ID, &v.Word, &v.Context, &v.Note, &v.TestID, &v.TestTitle, &mastered, &ts) == nil {
				v.Mastered = mastered != 0
				v.CreatedAt = time.Unix(0, ts)
				s.Vocab = append(s.Vocab, v)
			}
		}
	}

	return s, nil
}

func mustJSON(v any, fallback string) string {
	b, err := json.Marshal(v)
	if err != nil || string(b) == "null" {
		return fallback
	}
	return string(b)
}

func (s *AppState) Save() error {
	if s.filePath == "" {
		return nil
	}
	if s.storage.db == nil {
		db, err := openSQLite(s.filePath)
		if err != nil {
			return err
		}
		s.storage.db = db
	}

	tx, err := s.storage.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	metaPairs := [][2]string{
		{"schema_version", "1"},
		{"candidate_id", s.CandidateID},
		{"catalog_urls", mustJSON(s.CatalogURLs, "[]")},
		{"settings", mustJSON(s.Settings, "{}")},
	}
	for _, kv := range metaPairs {
		if _, err := tx.Exec(`INSERT INTO meta(key, value) VALUES(?, ?) ON CONFLICT(key) DO UPDATE SET value=excluded.value`, kv[0], kv[1]); err != nil {
			return err
		}
	}

	if _, err := tx.Exec(`DELETE FROM attempts`); err != nil {
		return err
	}
	for testID, a := range s.Attempts {
		if a.TestID == "" {
			a.TestID = testID
		}
		if _, err := tx.Exec(
			`INSERT INTO attempts(test_id, listening_answers, reading_answers, writing_task1, writing_task2, annotations, remaining_sec, updated_at) VALUES(?, ?, ?, ?, ?, ?, ?, ?)`,
			a.TestID,
			mustJSON(a.ListeningAnswers, "{}"),
			mustJSON(a.ReadingAnswers, "{}"),
			a.WritingTask1,
			a.WritingTask2,
			mustJSON(a.Annotations, "[]"),
			mustJSON(a.RemainingSec, "{}"),
			a.UpdatedAt.UnixNano(),
		); err != nil {
			return err
		}
	}

	if _, err := tx.Exec(`DELETE FROM practice_history`); err != nil {
		return err
	}
	for _, rec := range s.History {
		if _, err := tx.Exec(
			`INSERT INTO practice_history(id, test_id, title, section, raw_score, total, band, duration_sec, completed_at, by_type) VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			rec.ID, rec.TestID, rec.Title, rec.Section, rec.RawScore, rec.Total, rec.Band, rec.DurationSec, rec.CompletedAt.UnixNano(), mustJSON(rec.ByType, "{}"),
		); err != nil {
			return err
		}
	}

	if _, err := tx.Exec(`DELETE FROM vocab`); err != nil {
		return err
	}
	for _, v := range s.Vocab {
		m := 0
		if v.Mastered {
			m = 1
		}
		if _, err := tx.Exec(
			`INSERT INTO vocab(id, word, context, note, test_id, test_title, mastered, created_at) VALUES(?, ?, ?, ?, ?, ?, ?, ?)`,
			v.ID, v.Word, v.Context, v.Note, v.TestID, v.TestTitle, m, v.CreatedAt.UnixNano(),
		); err != nil {
			return err
		}
	}

	return tx.Commit()
}
