package ui

import (
	"os"
)

const (
	iconPending = "→"
	iconSuccess = "✓"
	iconWarning = "!"
	iconFailure = "✗"
	iconLog     = "│"
)

type Theme struct {
	Pending Style
	Success Style
	Warning Style
	Failure Style
	Muted   Style
	Default Style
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

func NewTheme() Theme {
	noColor := os.Getenv("NO_COLOR") != ""

	t := Theme{}

	if !noColor {
		t.Pending = Style{color: "95;175;255"}
		t.Success = Style{color: "0;215;135"}
		t.Warning = Style{color: "215;165;80"}
		t.Failure = Style{color: "215;95;95"}
		t.Muted = Style{color: "160;160;160"}
	}

	return t
}
