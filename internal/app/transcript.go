package app

import "github.com/jiayx/prep9/internal/pack"

// These are display times in seconds at the listener's speed. A short word
// gets several frames even at 30 Hz. Cap the delay so a burst of short words
// cannot push the rest of the transcript out of sync.
const (
	minWordDisplay = 0.080
	maxWordDelay   = 0.100
	pauseHold      = 0.240
)

// Keep the last spoken word as a scroll target even after its highlight
// fades. This also works when seeking straight into a long pause.
type transcriptCursor struct {
	line, word int
	inGap      bool
}

func (c transcriptCursor) highlightedWord() int {
	if c.inGap {
		return -1
	}
	return c.word
}

// transcriptAt uses the audible position both while playing and paused.
// It only delays transitions. Click targets keep their original timestamps.
func (clock playbackState) transcriptAt(rows []pack.AlignedLineTiming, position float64) transcriptCursor {
	line, word := -1, -1
	speed := clock.speed
	var next, clearAt float64
scan:
	for li, row := range rows {
		if row.Start > position {
			break
		}
		if len(row.Words) == 0 {
			line, word = li, -1
			clearAt = row.End + pauseHold*speed
			next = 0
			continue
		}
		for wi, interval := range row.Words {
			start, end := interval[0], interval[1]
			// Short words need time on screen in continuous speech. Never
			// hold a word the user skipped when scrubbing or clicking.
			showAt := start
			if !clock.scrubbing && start > clock.seekStart {
				showAt = max(start, min(next, start+maxWordDelay*speed))
			}
			if showAt > position {
				break scan
			}
			line, word = li, wi
			next = showAt + minWordDisplay*speed
			clearAt = max(next, end+pauseHold*speed)
		}
	}
	return transcriptCursor{line: line, word: word, inGap: position >= clearAt}
}
