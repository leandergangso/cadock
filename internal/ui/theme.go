package ui

import (
	"image/color"
	"os"

	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
)

type Theme struct {
	NoColor bool
	Colors  Colors
	Styles  Styles
}

type Colors struct {
	Pending color.Color
	Success color.Color
	Warning color.Color
	Failure color.Color
	Muted   color.Color
	Output  color.Color
}

type Styles struct {
	Pending lipgloss.Style
	Success lipgloss.Style
	Warning lipgloss.Style
	Failure lipgloss.Style
	Muted   lipgloss.Style
	Output  lipgloss.Style
}

func NewTheme(noColor bool) Theme {
	noColor = noColor || os.Getenv("NO_COLOR") != ""

	colors := newColors(noColor)

	return Theme{
		NoColor: noColor,
		Colors:  colors,
		Styles:  newStyles(colors),
	}
}

func newColors(noColor bool) Colors {
	if noColor {
		no := lipgloss.NoColor{}

		return Colors{
			Pending: no,
			Success: no,
			Warning: no,
			Failure: no,
			Muted:   no,
			Output:  no,
		}
	}

	return Colors{
		Pending: lipgloss.Color("#5FAFFF"),
		Success: lipgloss.Color("#00D787"),
		Warning: lipgloss.Color("#D7A550"),
		Failure: lipgloss.Color("#D75F5F"),
		Muted:   lipgloss.Color("#A0A0A0"),
		Output:  lipgloss.NoColor{},
	}
}

func newStyles(colors Colors) Styles {
	return Styles{
		Pending: lipgloss.NewStyle().Foreground(colors.Pending),
		Success: lipgloss.NewStyle().Foreground(colors.Success),
		Warning: lipgloss.NewStyle().Foreground(colors.Warning),
		Failure: lipgloss.NewStyle().Foreground(colors.Failure),
		Muted:   lipgloss.NewStyle().Foreground(colors.Muted),
		Output:  lipgloss.NewStyle().Foreground(colors.Output),
	}
}

func (t Theme) HuhTheme() huh.Theme {
	return huh.ThemeFunc(func(isDark bool) *huh.Styles {
		styles := huh.ThemeBase(isDark)

		styles.Focused.Base = styles.Focused.Base.
			BorderStyle(lipgloss.ThickBorder()).
			BorderLeft(true).
			BorderForeground(t.Colors.Pending).
			PaddingLeft(1)

		styles.Focused.Card = styles.Focused.Base

		styles.Focused.Title = styles.Focused.Title.
			Foreground(t.Colors.Pending).
			Bold(true)

		styles.Focused.Description = styles.Focused.Description.
			Foreground(t.Colors.Muted)

		styles.Focused.ErrorIndicator = styles.Focused.ErrorIndicator.
			Foreground(t.Colors.Failure)

		styles.Focused.ErrorMessage = styles.Focused.ErrorMessage.
			Foreground(t.Colors.Failure)

		styles.Focused.SelectSelector = styles.Focused.SelectSelector.
			Foreground(t.Colors.Pending)

		styles.Focused.MultiSelectSelector = styles.Focused.MultiSelectSelector.
			Foreground(t.Colors.Pending)

		styles.Focused.SelectedOption = styles.Focused.SelectedOption.
			Foreground(t.Colors.Success)

		styles.Focused.SelectedPrefix = lipgloss.NewStyle().
			Foreground(t.Colors.Success).
			SetString("✓ ")

		styles.Focused.UnselectedPrefix = lipgloss.NewStyle().
			Foreground(t.Colors.Muted).
			SetString("• ")

		styles.Focused.TextInput.Cursor = styles.Focused.TextInput.Cursor.
			Foreground(t.Colors.Pending)

		styles.Focused.TextInput.Prompt = styles.Focused.TextInput.Prompt.
			Foreground(t.Colors.Pending)

		styles.Focused.TextInput.Placeholder = styles.Focused.TextInput.Placeholder.
			Foreground(t.Colors.Muted)

		styles.Focused.FocusedButton = styles.Focused.FocusedButton.
			Foreground(t.Colors.Output).
			Background(t.Colors.Pending).
			Bold(true)

		styles.Focused.BlurredButton = styles.Focused.BlurredButton.
			Foreground(t.Colors.Muted)

		styles.Blurred = styles.Focused
		styles.Blurred.Base = styles.Blurred.Base.
			BorderStyle(lipgloss.HiddenBorder())

		styles.Blurred.Card = styles.Blurred.Base
		styles.Blurred.Title = styles.Blurred.Title.
			Foreground(t.Colors.Muted).
			Bold(false)

		styles.Group.Title = styles.Focused.Title
		styles.Group.Description = styles.Focused.Description

		return styles
	})
}
