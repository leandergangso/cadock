package ui

import "github.com/charmbracelet/huh"

// Confirm asks the user to confirm an action unless assumeYes is true.
func Confirm(message string, assumeYes bool) (bool, error) {
	if assumeYes {
		return true, nil
	}

	value := false
	form := huh.NewConfirm().Title(message).Value(&value)
	err := form.Run()
	if err != nil {
		return false, err
	}

	return value, nil
}

// Select lets the user choose one value from a list.
func Select(title string, values []string) (string, error) {
	if len(values) == 1 {
		return values[0], nil
	}

	options := make([]huh.Option[string], 0, len(values))
	for _, value := range values {
		options = append(options, huh.NewOption(value, value))
	}

	selected := ""
	form := huh.NewSelect[string]().Title(title).Options(options...).Value(&selected)
	err := form.Run()
	if err != nil {
		return "", err
	}

	return selected, nil
}
