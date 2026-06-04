package ui

import (
	"os"
)

var Theme theme

func init() {
	Theme = newTheme()
}

const (
	iconPending = "→"
	iconSuccess = "✓"
	iconWarning = "!"
	iconFailure = "✗"
	iconLog     = "│"

	colorPending = "95;175;255"
	colorSuccess = "0;215;135"
	colorWarning = "215;165;80"
	colorFailure = "215;95;95"
	colorMuted   = "160;160;160"
)

type theme struct {
	Pending Style
	Success Style
	Warning Style
	Failure Style
	Muted   Style
}

type Style struct {
	color string
}

func (s Style) Render(text string) string {
	if s.color == "" {
		return text
	}
	return "\x1b[38;2;" + s.color + "m" + text + "\x1b[0m"
}

func newTheme() theme {
	t := theme{}
	if os.Getenv("NO_COLOR") == "" {
		t.Pending = Style{color: colorPending}
		t.Success = Style{color: colorSuccess}
		t.Warning = Style{color: colorWarning}
		t.Failure = Style{color: colorFailure}
		t.Muted = Style{color: colorMuted}
	}

	return t
}
