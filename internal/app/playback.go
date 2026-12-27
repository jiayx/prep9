package app

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// The position changes each frame. Keep it separate so the controls, part
// labels and transcript layout don't have to be rebuilt as the recording plays.
type playbackState struct {
	part      int
	playing   bool
	scrubbing bool
	duration  time.Duration
	speed     float64
	seekStart float64 // first audible position after the most recent seek
}

func (a *App) trackPlayback() *ui.FrameLoop {
	// Stop the controls immediately, but let the audible clock settle.
	// A device may have queued samples, and WebKit can update currentTime
	// again about 100 ms after a pause following a seek.
	var stillSince time.Time
	return ui.OnFrame(func(f ui.Frame) bool {
		if a.Scrubbing {
			stillSince = time.Time{}
			return false
		}
		before := a.playTime.Peek()
		if a.advancePlayback() || before != a.playTime.Peek() {
			stillSince = time.Time{}
			return true
		}
		if stillSince.IsZero() {
			stillSince = f.Now
		}
		if f.Now.Sub(stillSince) < 150*time.Millisecond {
			return true
		}
		stillSince = time.Time{}
		return false
	})
}

func (a *App) syncPlayback() bool {
	return a.samplePlayback(false)
}

func (a *App) samplePlayback(afterSeek bool) bool {
	playing := a.Audio.Playing()
	previous := a.playback.Peek()
	// A sample-exact seek through floating point seconds can lose one
	// nanosecond when converted to a duration. Keep the display clock at
	// microsecond precision so that a click lands on the word's boundary.
	position := a.Audio.Position().Round(time.Microsecond).Seconds()
	start := previous.seekStart
	if afterSeek {
		start = position
	} else if previous.part != a.PlayingPart || position < start {
		start = 0
	}
	a.playback.Set(playbackState{
		part:      a.PlayingPart,
		playing:   playing || a.Scrubbing && a.ScrubWasPlaying,
		scrubbing: a.Scrubbing,
		duration:  a.Audio.Duration(),
		speed:     a.Audio.Speed(),
		seekStart: start,
	})
	if !a.Scrubbing {
		a.playTime.Set(position)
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
	a.seekTo(a.Audio.Position()+delta, false)
}

func (a *App) playFrom(seconds float64) {
	a.seekTo(time.Duration(seconds*float64(time.Second)), true)
}

func (a *App) seekTo(target time.Duration, startPlayback bool) {
	if startPlayback {
		a.Audio.SeekAndPlay(target)
	} else {
		a.Audio.Seek(target)
	}
	a.samplePlayback(true)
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
		a.syncPlayback()
		return
	}
	a.seekTo(time.Duration(a.playTime.Peek()*float64(time.Second)), a.ScrubWasPlaying)
	a.ScrubWasPlaying = false
}
