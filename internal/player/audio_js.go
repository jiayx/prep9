//go:build js && wasm

package player

import (
	"errors"
	"math"
	"strings"
	"sync"
	"syscall/js"
	"time"
)

// AudioPlayer uses the browser's native HTMLAudioElement on js/wasm for low-memory
// streaming MP3/M4A/WAV playback with pitch-preserving speed control.
type AudioPlayer struct {
	mu       sync.Mutex
	key      string
	el       js.Value
	blobURL  string
	volume   float64
	speed    float64
	duration time.Duration
	lastErr  string
}

func New() *AudioPlayer {
	return &AudioPlayer{
		volume: 0.9,
		speed:  1.0,
	}
}

func (a *AudioPlayer) Load(_ string) error {
	return errors.New("use LoadBytes in browser build")
}

func (a *AudioPlayer) LoadBytes(key string, data []byte) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.key == key && !a.el.IsUndefined() && !a.el.IsNull() {
		return nil
	}
	a.closeLocked()

	mime := "audio/mpeg"
	low := strings.ToLower(key)
	switch {
	case strings.HasSuffix(low, ".m4a") || strings.HasSuffix(low, ".mp4"):
		mime = "audio/mp4"
	case strings.HasSuffix(low, ".wav"):
		mime = "audio/wav"
	case strings.HasSuffix(low, ".ogg"):
		mime = "audio/ogg"
	}

	u8 := js.Global().Get("Uint8Array").New(len(data))
	js.CopyBytesToJS(u8, data)
	parts := js.Global().Get("Array").New(u8)
	opts := js.Global().Get("Object").New()
	opts.Set("type", mime)
	blob := js.Global().Get("Blob").New(parts, opts)
	url := js.Global().Get("URL").Call("createObjectURL", blob).String()

	el := js.Global().Get("Audio").New(url)
	el.Set("preload", "metadata")
	el.Set("volume", a.volume)
	el.Set("playbackRate", a.speed)
	el.Set("preservesPitch", true)

	a.el = el
	a.blobURL = url
	a.key = key
	a.duration = 0
	a.lastErr = ""
	return nil
}

func (a *AudioPlayer) Close() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.closeLocked()
}

func (a *AudioPlayer) closeLocked() {
	if !a.el.IsUndefined() && !a.el.IsNull() {
		a.el.Call("pause")
		// An empty src starts a new, invalid media request. Detach the
		// source and release its decoder before revoking the blob URL.
		a.el.Call("removeAttribute", "src")
		a.el.Call("load")
		a.el = js.Undefined()
	}
	if a.blobURL != "" {
		js.Global().Get("URL").Call("revokeObjectURL", a.blobURL)
		a.blobURL = ""
	}
	a.key = ""
	a.duration = 0
}

func (a *AudioPlayer) Play() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.el.IsUndefined() && !a.el.IsNull() {
		a.el.Call("play")
	}
}

func (a *AudioPlayer) Pause() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.el.IsUndefined() && !a.el.IsNull() {
		a.el.Call("pause")
	}
}

func (a *AudioPlayer) Toggle() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.el.IsUndefined() || a.el.IsNull() {
		return
	}
	if a.el.Get("paused").Bool() {
		a.el.Call("play")
	} else {
		a.el.Call("pause")
	}
}

func (a *AudioPlayer) Playing() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.el.IsUndefined() || a.el.IsNull() {
		return false
	}
	return !a.el.Get("paused").Bool() && !a.el.Get("ended").Bool() && a.el.Get("error").IsNull()
}

// Loading keeps the frame loop alive until metadata arrives for the slider.
func (a *AudioPlayer) Loading() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.el.Truthy() && a.el.Get("readyState").Int() == 0 && a.el.Get("error").IsNull()
}

// Browser or OS interruptions can pause the element without a UI event.
// Only the element's ended flag is evidence that a part actually finished.
func (a *AudioPlayer) CanAdvance() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.el.Truthy() && a.el.Get("ended").Bool() && a.el.Get("error").IsNull()
}

func (a *AudioPlayer) Position() time.Duration {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.el.IsUndefined() || a.el.IsNull() {
		return 0
	}
	sec := a.el.Get("currentTime").Float()
	if math.IsNaN(sec) || math.IsInf(sec, 0) || sec < 0 {
		return 0
	}
	return time.Duration(sec * float64(time.Second))
}

func (a *AudioPlayer) Duration() time.Duration {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.el.IsUndefined() || a.el.IsNull() {
		return 0
	}
	sec := a.el.Get("duration").Float()
	if !math.IsNaN(sec) && !math.IsInf(sec, 0) && sec > 0 {
		a.duration = time.Duration(sec * float64(time.Second))
	}
	return a.duration
}

func (a *AudioPlayer) Seek(d time.Duration) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.el.IsUndefined() || a.el.IsNull() {
		return
	}
	if d < 0 {
		d = 0
	}
	a.el.Set("currentTime", d.Seconds())
}

func (a *AudioPlayer) SeekAndPlay(d time.Duration) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.el.IsUndefined() || a.el.IsNull() {
		return
	}
	if d < 0 {
		d = 0
	}
	a.el.Set("currentTime", d.Seconds())
	a.el.Call("play")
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
	if !a.el.IsUndefined() && !a.el.IsNull() {
		a.el.Set("volume", v)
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
	if !a.el.IsUndefined() && !a.el.IsNull() {
		a.el.Set("playbackRate", s)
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
	return a.lastErr
}

func ProbeDuration(_ string) time.Duration {
	return 0
}
