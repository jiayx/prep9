//go:build !js

package player

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/audio"
)

func TestPausedSeeksUsePlayableTime(t *testing.T) {
	// A generated stream keeps the player test independent of installed packs
	// and audio devices. All targets fall on exact sample boundaries.
	const rate = 44100
	var buf bytes.Buffer
	if err := audio.NewSound(rate, 1, make([]float32, rate*2)).WriteWAV(&buf); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "sample.wav")
	if err := os.WriteFile(path, buf.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	const duration = 2 * time.Second
	if got := ProbeDuration(path); got != duration {
		t.Fatalf("probe duration = %v, want %v", got, duration)
	}
	p := New()
	defer p.Close()
	p.SetVolume(.35)
	p.SetSpeed(1.25)
	for _, key := range []string{path, "memory", path} {
		var err error
		if key == path {
			err = p.Load(path)
		} else {
			err = p.LoadBytes(key, buf.Bytes())
		}
		if err != nil {
			t.Fatal(err)
		}
		if p.Duration() != duration || p.Position() != 0 || p.Playing() {
			t.Fatalf("unexpected initial state for %q", key)
		}
		if p.p.Volume() != .35 || p.p.Speed() != 1.25 || !p.p.PreservesPitch() {
			t.Fatalf("playback settings lost on load of %q", key)
		}
		for _, target := range []time.Duration{
			time.Second, 20 * time.Millisecond, 0, duration + time.Second, -time.Second,
		} {
			p.Seek(target)
			want := max(0, min(duration, target))
			if got := p.Position(); got != want || p.Playing() || p.p.Err() != nil {
				t.Fatalf("paused seek to %v returned %v (want %v), playing=%v, error=%v", target, got, want, p.Playing(), p.p.Err())
			}
		}
	}
}
