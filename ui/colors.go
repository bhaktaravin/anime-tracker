package ui

import (
	"fmt"
	"os"
	"strings"
	"sync"
	"time"
)

// ANSI color codes
const (
	Reset     = "\033[0m"
	Bold      = "\033[1m"
	Dim       = "\033[2m"
	Italic    = "\033[3m"
	Underline = "\033[4m"

	Red     = "\033[31m"
	Green   = "\033[32m"
	Yellow  = "\033[33m"
	Blue    = "\033[34m"
	Magenta = "\033[35m"
	Cyan    = "\033[36m"
	White   = "\033[37m"

	BrightRed     = "\033[91m"
	BrightGreen   = "\033[92m"
	BrightYellow  = "\033[93m"
	BrightBlue    = "\033[94m"
	BrightMagenta = "\033[95m"
	BrightCyan    = "\033[96m"
)

// Colored output helpers

func Title(s string) string      { return Bold + BrightCyan + s + Reset }
func Header(s string) string     { return Bold + BrightMagenta + s + Reset }
func Success(s string) string    { return BrightGreen + s + Reset }
func Error(s string) string      { return BrightRed + s + Reset }
func Warning(s string) string    { return BrightYellow + s + Reset }
func Info(s string) string       { return BrightBlue + s + Reset }
func Subtle(s string) string     { return Dim + s + Reset }
func Highlight(s string) string  { return Bold + White + s + Reset }
func AnimeTitle(s string) string { return Bold + BrightCyan + s + Reset }

// ScoreColor returns a score string colored based on value (0-10 scale).
func ScoreColor(score float64) string {
	s := fmt.Sprintf("%.1f", score)
	switch {
	case score >= 8.0:
		return BrightGreen + "★ " + s + Reset
	case score >= 6.0:
		return BrightYellow + "★ " + s + Reset
	case score >= 4.0:
		return Yellow + "★ " + s + Reset
	case score > 0:
		return BrightRed + "★ " + s + Reset
	default:
		return Dim + "★ -" + Reset
	}
}

// StatusColor returns the status string with an appropriate color.
func StatusColor(status string) string {
	switch status {
	case "Watching":
		return BrightBlue + status + Reset
	case "Completed":
		return BrightGreen + status + Reset
	case "Plan to Watch":
		return BrightCyan + status + Reset
	case "On Hold":
		return BrightYellow + status + Reset
	case "Dropped":
		return BrightRed + status + Reset
	default:
		return status
	}
}

// TypeBadge returns a colored type label.
func TypeBadge(t string) string {
	switch t {
	case "TV":
		return BrightBlue + t + Reset
	case "Movie":
		return BrightMagenta + t + Reset
	case "OVA", "ONA":
		return Cyan + t + Reset
	case "Special":
		return Yellow + t + Reset
	default:
		return t
	}
}

// Divider returns a colored horizontal line.
func Divider() string {
	return Dim + "───────────────────────────────────────" + Reset
}

// SectionHeader returns a formatted section header.
func SectionHeader(title string) string {
	padding := 37 - len(title) - 4
	if padding < 3 {
		padding = 3
	}
	return Bold + Magenta + "── " + title + " " + strings.Repeat("─", padding) + Reset
}

// Bar renders a simple bar chart given a value and max.
func Bar(value, max int, width int) string {
	if max == 0 {
		return Dim + strings.Repeat("░", width) + Reset
	}
	filled := (value * width) / max
	if filled > width {
		filled = width
	}
	return BrightCyan + strings.Repeat("█", filled) + Dim + strings.Repeat("░", width-filled) + Reset
}

// Spinner displays a loading animation and returns a stop function.
func Spinner(message string) func() {
	frames := []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}
	done := make(chan struct{})
	var once sync.Once

	go func() {
		i := 0
		for {
			select {
			case <-done:
				fmt.Fprintf(os.Stderr, "\r%s\r", strings.Repeat(" ", len(message)+4))
				return
			default:
				fmt.Fprintf(os.Stderr, "\r%s%s%s %s", BrightCyan, frames[i%len(frames)], Reset, message)
				i++
				time.Sleep(80 * time.Millisecond)
			}
		}
	}()

	return func() {
		once.Do(func() { close(done) })
		time.Sleep(100 * time.Millisecond) // let goroutine clear the line
	}
}
