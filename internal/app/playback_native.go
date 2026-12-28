//go:build !js

package app

import (
	"math"
	"time"

	"github.com/jiayx/prep9/internal/pack"
	"github.com/jiayx/prep9/internal/player"
)

func (a *App) loadAudioAsset(id, path string) error {
	return a.Audio.Load(a.Packs.ResolveAsset(id, path))
}

// Use the recordings plus two review minutes only when every track is available.
func (a *App) listeningSeconds(t *pack.IeltsTest) int {
	var total time.Duration
	for _, p := range t.Listening.Parts {
		if p.AudioURL == "" {
			return t.Listening.DurationMinutes * 60
		}
		duration := player.ProbeDuration(a.Packs.ResolveAsset(t.ID, p.AudioURL))
		if duration <= 0 {
			return t.Listening.DurationMinutes * 60
		}
		total += duration
	}
	if total == 0 {
		return t.Listening.DurationMinutes * 60
	}
	return int(math.Round(total.Seconds())) + 2*60
}
