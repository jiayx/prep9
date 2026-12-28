//go:build js && wasm

package state

import (
	"encoding/json"
	"fmt"
	"syscall/js"
)

const webStateStorageKey = "prep9_state_v1"

type stateStorage struct{}

func (s *AppState) Close() error {
	return nil
}

func DefaultPath() (string, error) {
	return "browser://localStorage/" + webStateStorageKey, nil
}

func defaultWebCatalogURL() string {
	loc := js.Global().Get("location")
	if loc.IsUndefined() || loc.IsNull() {
		return ""
	}
	href := loc.Get("href").String()
	if href == "" {
		return ""
	}
	u := js.Global().Get("URL").New("packs/catalog.json", href)
	if u.IsUndefined() || u.IsNull() {
		return ""
	}
	return u.Get("href").String()
}

func Load(path string) (*AppState, error) {
	if path == "" {
		path, _ = DefaultPath()
	}
	s := newDefaultState(path)

	ls := js.Global().Get("localStorage")
	if ls.IsUndefined() || ls.IsNull() {
		if u := defaultWebCatalogURL(); u != "" {
			s.CatalogURLs = []string{u}
		}
		return s, nil
	}
	val := ls.Call("getItem", webStateStorageKey)
	if val.IsNull() || val.IsUndefined() {
		if u := defaultWebCatalogURL(); u != "" {
			s.CatalogURLs = []string{u}
		}
		return s, nil
	}
	raw := val.String()
	if raw == "" {
		if u := defaultWebCatalogURL(); u != "" {
			s.CatalogURLs = []string{u}
		}
		return s, nil
	}
	if err := json.Unmarshal([]byte(raw), s); err != nil {
		return nil, fmt.Errorf("load local practice history: %w", err)
	}
	s.filePath = path
	if s.CandidateID == "" {
		s.CandidateID = "IELTS-001024"
	}
	if s.Settings.Contrast == "" {
		s.Settings.Contrast = ContrastStandard
	}
	if s.Settings.TextSize == "" {
		s.Settings.TextSize = TextSizeRegular
	}
	if s.Attempts == nil {
		s.Attempts = map[string]Attempt{}
	}
	s.normalizeLocalTimes()
	return s, nil
}

func (s *AppState) Save() (err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("browser storage: %v", p)
		}
	}()
	ls := js.Global().Get("localStorage")
	if ls.IsUndefined() || ls.IsNull() {
		return fmt.Errorf("local storage unavailable")
	}
	raw, err := json.Marshal(s)
	if err != nil {
		return err
	}
	ls.Call("setItem", webStateStorageKey, string(raw))
	return nil
}
