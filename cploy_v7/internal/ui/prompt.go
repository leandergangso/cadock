package ui

import (
	"fmt"
	"os"
	"sort"

	"github.com/charmbracelet/huh"
)

func IsInteractive() bool {
	st, err := os.Stdin.Stat()
	if err != nil {
		return false
	}
	return (st.Mode() & os.ModeCharDevice) != 0
}

func Select(title string, values []string) (string, error) {
	if len(values) == 0 {
		return "", fmt.Errorf("no values available for %s", title)
	}
	sort.Strings(values)
	if len(values) == 1 {
		return values[0], nil
	}
	if !IsInteractive() {
		return "", fmt.Errorf("%s is required; pass it as an argument or flag", title)
	}
	options := make([]huh.Option[string], 0, len(values))
	for _, value := range values {
		options = append(options, huh.NewOption(value, value))
	}
	var selected string
	form := huh.NewForm(huh.NewGroup(
		huh.NewSelect[string]().Title(title).Options(options...).Value(&selected),
	))
	if err := form.Run(); err != nil {
		return "", err
	}
	return selected, nil
}
