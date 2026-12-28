//go:build js && wasm

package app

import "github.com/jiayx/prep9/internal/pack"

func (a *App) loadAudioAsset(id, path string) error {
	raw, err := a.Packs.ReadAssetBytes(id, path)
	if err != nil {
		return err
	}
	return a.Audio.LoadBytes(a.Packs.ResolveAsset(id, path), raw)
}

// The browser loads metadata asynchronously for the selected part only.
func (a *App) listeningSeconds(t *pack.IeltsTest) int {
	return t.Listening.DurationMinutes * 60
}
