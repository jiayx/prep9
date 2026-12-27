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

// transcriptHighlight derives a single line and word from the audible clock.
// It only delays transitions. Seeking, pausing and switching parts need no
// playback history, and click targets keep their original audio timestamps.
func transcriptHighlight(rows []pack.AlignedLineTiming, position, speed float64) (line, word int) {
	line, word = -1, -1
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
			showAt := max(start, min(next, start+maxWordDelay*speed))
			if showAt > position {
				break scan
			}
			line, word = li, wi
			next = showAt + minWordDisplay*speed
			clearAt = max(next, end+pauseHold*speed)
		}
	}
	if position >= clearAt {
		return -1, -1
	}
	return line, word
}
