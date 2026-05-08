package ui

import "github.com/charmbracelet/huh"

// Select asks the user to select one item from a list.
func Select(title string, options []string) (string, error) {
	var value string
	items := make([]huh.Option[string], 0, len(options))

	for _, option := range options {
		items = append(items, huh.NewOption(option, option))
	}

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title(title).
				Options(items...).
				Value(&value),
		),
	)

	err := form.Run()
	if err != nil {
		return "", err
	}

	return value, nil
}

// Confirm asks the user to confirm an action.
func Confirm(title string, defaultValue bool) (bool, error) {
	value := defaultValue
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewConfirm().
				Title(title).
				Value(&value),
		),
	)

	err := form.Run()
	if err != nil {
		return false, err
	}

	return value, nil
}
