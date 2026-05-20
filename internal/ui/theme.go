package ui

import (
	"image/color"
	"os"

	"charm.land/lipgloss/v2"
)

const (
	iconPending = "→"
	iconSuccess = "✓"
	iconWarning = "!"
	iconFailure = "✗"
	iconAborted = "◌"
	//iconSkipped = "○"
	iconLog = "│"
)

type Theme struct {
	ColorPending color.Color
	ColorSuccess color.Color
	ColorWarning color.Color
	ColorFailure color.Color
	ColorMuted   color.Color
	ColorDefault color.Color

	Pending lipgloss.Style
	Success lipgloss.Style
	Warning lipgloss.Style
	Failure lipgloss.Style
	Muted   lipgloss.Style
	Default lipgloss.Style
}

func NewTheme() Theme {
	noColor := os.Getenv("NO_COLOR") != ""

	t := Theme{}

	if noColor {
		no := lipgloss.NoColor{}
		t.ColorPending = no
		t.ColorSuccess = no
		t.ColorWarning = no
		t.ColorFailure = no
		t.ColorMuted = no
	} else {
		t.ColorPending = lipgloss.Color("#5FAFFF")
		t.ColorSuccess = lipgloss.Color("#00D787")
		t.ColorWarning = lipgloss.Color("#D7A550")
		t.ColorFailure = lipgloss.Color("#D75F5F")
		t.ColorMuted = lipgloss.Color("#A0A0A0")
	}
	t.ColorDefault = lipgloss.NoColor{}

	t.Pending = lipgloss.NewStyle().Foreground(t.ColorPending)
	t.Success = lipgloss.NewStyle().Foreground(t.ColorSuccess)
	t.Warning = lipgloss.NewStyle().Foreground(t.ColorWarning)
	t.Failure = lipgloss.NewStyle().Foreground(t.ColorFailure)
	t.Muted = lipgloss.NewStyle().Foreground(t.ColorMuted)
	t.Default = lipgloss.NewStyle()

	return t
}
