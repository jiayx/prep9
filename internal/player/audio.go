//go:build !js

package player

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"sync"
	"time"

	"github.com/egoist/mygo/audio"
	_ "github.com/egoist/mygo/audio/mp3"
)

// AudioPlayer wraps mygo/audio.Player with safe track switching, speed, volume, and seek.
type AudioPlayer struct {
	mu      sync.Mutex
	path    string
	p       *audio.Player
	volume  float64
	speed   float64
	lastErr string
}

func New() *AudioPlayer {
	return &AudioPlayer{
		volume: 0.9,
		speed:  1.0,
	}
}

func (a *AudioPlayer) Load(filePath string) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.path == filePath && a.p != nil {
		return nil
	}
	a.closeLocked()

	f, err := os.Open(filePath)
	if err != nil {
		a.lastErr = fmt.Sprintf("audio not found: %v", err)
		return err
	}
	if err := a.openLocked(filePath, f); err != nil {
		_ = f.Close()
		return err
	}
	return nil
}

func (a *AudioPlayer) LoadBytes(key string, data []byte) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.path == key && a.p != nil {
		return nil
	}
	a.closeLocked()
	return a.openLocked(key, bytes.NewReader(data))
}

// On success MyGo owns the stream. Its position, duration and seek targets
// all use the same playable timeline as the transcript.
func (a *AudioPlayer) openLocked(key string, r io.ReadSeeker) error {
	p, err := audio.OpenStream(r)
	if err != nil {
		a.lastErr = fmt.Sprintf("decode audio failed: %v", err)
		return err
	}
	p.SetPreservesPitch(true).SetVolume(a.volume).SetSpeed(a.speed)
	a.p = p
	a.path = key
	a.lastErr = ""
	return nil
}

func (a *AudioPlayer) Close() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.closeLocked()
}

func (a *AudioPlayer) closeLocked() {
	if a.p != nil {
		a.p.Close()
		a.p = nil
	}
	a.path = ""
}

func (a *AudioPlayer) Play() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.p == nil {
		return
	}
	a.p.Play()
}

func (a *AudioPlayer) Pause() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.p != nil {
		a.p.Pause()
	}
}

func (a *AudioPlayer) Toggle() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.p == nil {
		return
	}
	if a.p.Playing() {
		a.p.Pause()
	} else {
		a.p.Play()
	}
}

func (a *AudioPlayer) Playing() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.p != nil && a.p.Playing()
}

// Loading is always false for native streams. OpenStream reads the header
// before it returns, even though sample decoding runs in the background.
func (a *AudioPlayer) Loading() bool { return false }

// CanAdvance is called only after playback stops without a pause request.
// A native stream stops on either EOF or a decoder error.
func (a *AudioPlayer) CanAdvance() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.p != nil && !a.p.Playing() && a.p.Err() == nil
}

func (a *AudioPlayer) Position() time.Duration {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.p == nil {
		return 0
	}
	return clampPosition(a.p.Position(), a.p.Duration())
}

func (a *AudioPlayer) Duration() time.Duration {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.p == nil {
		return 0
	}
	return a.p.Duration()
}

func clampPosition(d, duration time.Duration) time.Duration {
	if duration > 0 {
		d = min(d, duration)
	}
	return max(0, d)
}

func (a *AudioPlayer) Seek(d time.Duration) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.p == nil {
		return
	}
	a.p.Seek(clampPosition(d, a.p.Duration()))
}

func (a *AudioPlayer) SeekAndPlay(d time.Duration) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.p == nil {
		return
	}
	a.p.Seek(clampPosition(d, a.p.Duration()))
	a.p.Play()
}

func (a *AudioPlayer) SetVolume(v float64) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if v < 0 {
		v = 0
	}
	if v > 1 {
		v = 1
	}
	a.volume = v
	if a.p != nil {
		a.p.SetVolume(v)
	}
}

func (a *AudioPlayer) Volume() float64 {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.volume
}

func (a *AudioPlayer) SetSpeed(s float64) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.speed = s
	if a.p != nil {
		a.p.SetSpeed(s)
	}
}

func (a *AudioPlayer) Speed() float64 {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.speed
}

func (a *AudioPlayer) Error() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.p != nil {
		if err := a.p.Err(); err != nil {
			return err.Error()
		}
	}
	return a.lastErr
}

// ProbeDuration inspects an audio file's duration without starting playback.
func ProbeDuration(filePath string) time.Duration {
	f, err := os.Open(filePath)
	if err != nil {
		return 0
	}
	p, err := audio.OpenStream(f)
	if err != nil {
		_ = f.Close()
		return 0
	}
	defer p.Close()
	return p.Duration()
}
