package tui

import "fmt"

// durationHuman formats elapsed milliseconds as a human-readable duration string.
func durationHuman(millis int64) string {
	if millis < 1000 {
		return fmt.Sprintf("%dms", millis)
	}
	secs := millis / 1000
	if secs < 60 {
		return fmt.Sprintf("%ds", secs)
	}
	mins := secs / 60
	secs = secs % 60
	if secs == 0 {
		return fmt.Sprintf("%dm", mins)
	}
	return fmt.Sprintf("%dm%ds", mins, secs)
}
