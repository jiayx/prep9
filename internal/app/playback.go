package app

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// The position changes each frame. Keep it separate so the controls, part
// labels and transcript layout don't have to be rebuilt as the recording plays.
type playbackState struct {
	part     int
	playing  bool
	duration time.Duration
	speed    float64
}

func (a *App) trackPlayback() *ui.FrameLoop {
	// Playing can turn false while the device still has samples queued.
	// Stop the controls immediately, but keep sampling the audible clock
	// until it has stayed still across several output buffers.
	var lastChange time.Time
	return ui.OnFrame(func(f ui.Frame) bool {
		if a.Scrubbing {
			return false
		}
		before := a.playTime.Peek()
		if a.advancePlayback() || before != a.playTime.Peek() {
			lastChange = f.Now
			return true
		}
		return !lastChange.IsZero() && f.Now.Sub(lastChange) < 50*time.Millisecond
	})
}

func (a *App) syncPlayback() bool {
	playing := a.Audio.Playing()
	a.playback.Set(playbackState{
		part:     a.PlayingPart,
		playing:  playing || a.Scrubbing && a.ScrubWasPlaying,
		duration: a.Audio.Duration(),
		speed:    a.Audio.Speed(),
	})
	if !a.Scrubbing {
		a.playTime.Set(a.Audio.Position().Seconds())
	}
	// The browser can still be fetching the duration of a paused track.
	keepRunning := playing || a.Audio.Loading()
	if keepRunning && a.audioLoop != nil {
		a.audioLoop.Start()
	}
	return keepRunning
}

func (a *App) advancePlayback() bool {
	// Use a single observation of the playing state per frame. The audio
	// thread can finish between two polls, leaving the last frame stale.
	wasPlaying := a.playback.Peek().playing
	if a.syncPlayback() {
		return true
	}
	// A manual pause already updated the state in its handler. Only a clean
	// end between frames advances the exam, never a pause or a decoder error.
	if a.Screen == ScreenExam && a.ActiveSection == "listening" && a.ActiveTest != nil &&
		wasPlaying && a.PlayingPart < len(a.ActiveTest.Listening.Parts) && a.Audio.CanAdvance() {
		next := a.PlayingPart + 1
		a.loadPartAudio(next)
		if a.PlayingPart == next {
			a.Audio.Play()
			return a.syncPlayback()
		}
	}
	return false
}

func (a *App) toggleAudio() {
	a.Audio.Toggle()
	a.syncPlayback()
}

func (a *App) seekBy(delta time.Duration) {
	a.Audio.Seek(a.Audio.Position() + delta)
	a.syncPlayback()
}

func (a *App) playFrom(seconds float64) {
	a.Audio.SeekAndPlay(time.Duration(seconds * float64(time.Second)))
	a.syncPlayback()
}

func (a *App) audioShortcuts() {
	ui.Shortcut(0, ui.KeySpace, a.toggleAudio)
	ui.Shortcut(0, ui.KeyLeft, func() { a.seekBy(-5 * time.Second) })
	ui.Shortcut(0, ui.KeyRight, func() { a.seekBy(5 * time.Second) })
}

func (a *App) scrub(down bool) {
	if a.Scrubbing == down {
		return
	}
	a.Scrubbing = down
	if down {
		a.ScrubWasPlaying = a.Audio.Playing()
		a.Audio.Pause()
	} else {
		target := time.Duration(a.playTime.Peek() * float64(time.Second))
		if a.ScrubWasPlaying {
			a.Audio.SeekAndPlay(target)
		} else {
			a.Audio.Seek(target)
		}
		a.ScrubWasPlaying = false
	}
	a.syncPlayback()
}
