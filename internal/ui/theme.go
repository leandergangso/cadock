package ui

import (
	"image/color"
	"os"

	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
)

type Theme struct {
	NoColor bool

	Pending color.Color
	Success color.Color
	Warning color.Color
	Failure color.Color
	Muted   color.Color
	Output  color.Color

	PendingStyle lipgloss.Style
	SuccessStyle lipgloss.Style
	WarningStyle lipgloss.Style
	FailureStyle lipgloss.Style
	MutedStyle   lipgloss.Style
	OutputStyle  lipgloss.Style
}

func NewTheme(noColor bool) Theme {
	noColor = noColor || os.Getenv("NO_COLOR") != ""

	t := Theme{
		NoColor: noColor,
	}

	if noColor {
		no := lipgloss.NoColor{}

		t.Pending = no
		t.Success = no
		t.Warning = no
		t.Failure = no
		t.Muted = no
		t.Output = no
	} else {
		t.Pending = lipgloss.Color("#5FAFFF")
		t.Success = lipgloss.Color("#00D787")
		t.Warning = lipgloss.Color("#D7A550")
		t.Failure = lipgloss.Color("#D75F5F")
		t.Muted = lipgloss.Color("#A0A0A0")
		t.Output = lipgloss.NoColor{}
	}

	t.PendingStyle = lipgloss.NewStyle().Foreground(t.Pending)
	t.SuccessStyle = lipgloss.NewStyle().Foreground(t.Success)
	t.WarningStyle = lipgloss.NewStyle().Foreground(t.Warning)
	t.FailureStyle = lipgloss.NewStyle().Foreground(t.Failure)
	t.MutedStyle = lipgloss.NewStyle().Foreground(t.Muted)
	t.OutputStyle = lipgloss.NewStyle().Foreground(t.Output)

	return t
}

func (t Theme) HuhTheme() huh.Theme {
	return huh.ThemeFunc(func(isDark bool) *huh.Styles {
		styles := huh.ThemeBase(isDark)

		styles.Focused.Base = styles.Focused.Base.
			BorderStyle(lipgloss.ThickBorder()).
			BorderLeft(true).
			BorderForeground(t.Pending).
			PaddingLeft(1)

		styles.Focused.Card = styles.Focused.Base

		styles.Focused.Title = styles.Focused.Title.
			Foreground(t.Pending).
			Bold(true)

		styles.Focused.Description = styles.Focused.Description.
			Foreground(t.Muted)

		styles.Focused.ErrorIndicator = styles.Focused.ErrorIndicator.
			Foreground(t.Failure)

		styles.Focused.ErrorMessage = styles.Focused.ErrorMessage.
			Foreground(t.Failure)

		styles.Focused.SelectSelector = styles.Focused.SelectSelector.
			Foreground(t.Pending)

		styles.Focused.MultiSelectSelector = styles.Focused.MultiSelectSelector.
			Foreground(t.Pending)

		styles.Focused.SelectedOption = styles.Focused.SelectedOption.
			Foreground(t.Success)

		styles.Focused.SelectedPrefix = lipgloss.NewStyle().
			Foreground(t.Success).
			SetString("✓ ")

		styles.Focused.UnselectedPrefix = lipgloss.NewStyle().
			Foreground(t.Muted).
			SetString("• ")

		styles.Focused.TextInput.Cursor = styles.Focused.TextInput.Cursor.
			Foreground(t.Pending)

		styles.Focused.TextInput.Prompt = styles.Focused.TextInput.Prompt.
			Foreground(t.Pending)

		styles.Focused.TextInput.Placeholder = styles.Focused.TextInput.Placeholder.
			Foreground(t.Muted)

		styles.Focused.FocusedButton = styles.Focused.FocusedButton.
			Foreground(t.Output).
			Background(t.Pending).
			Bold(true)

		styles.Focused.BlurredButton = styles.Focused.BlurredButton.
			Foreground(t.Muted)

		styles.Blurred = styles.Focused

		styles.Blurred.Base = styles.Blurred.Base.
			BorderStyle(lipgloss.HiddenBorder())

		styles.Blurred.Card = styles.Blurred.Base

		styles.Blurred.Title = styles.Blurred.Title.
			Foreground(t.Muted).
			Bold(false)

		styles.Group.Title = styles.Focused.Title
		styles.Group.Description = styles.Focused.Description

		return styles
	})
}
