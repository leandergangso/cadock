package ui

import "fmt"

func ClearCurrentLine() string {
	return "\r\x1b[K"
}

func MoveCursorUp(lines int) string {
	if lines <= 0 {
		return ""
	}
	return fmt.Sprintf("\x1b[%dA", lines)
}

func MoveCursorDown(lines int) string {
	if lines <= 0 {
		return ""
	}
	return fmt.Sprintf("\x1b[%dB", lines)
}
