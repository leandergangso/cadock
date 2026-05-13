package ui

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"charm.land/huh/v2"
	"golang.org/x/term"
)

var ErrNoInput = errors.New("interactive input is disabled")

type Forms struct {
	in          io.Reader
	out         io.Writer
	theme       Theme
	interactive bool
	accessible  bool
}

type FormOptions struct {
	NoInput    bool
	NoColor    bool
	Accessible bool
}

func NewForms(in io.Reader, out io.Writer, opts FormOptions) *Forms {
	if in == nil {
		in = os.Stdin
	}
	if out == nil {
		out = os.Stderr
	}

	return &Forms{
		in:          in,
		out:         out,
		theme:       NewTheme(opts.NoColor),
		interactive: detectInteractive(in, out, opts.NoInput),
		accessible:  opts.Accessible || os.Getenv("ACCESSIBLE") != "",
	}
}

func (f *Forms) Interactive() bool {
	return f.interactive
}

type ConfirmOptions struct {
	Title       string
	Description string
	Default     bool
}

func (f *Forms) Confirm(ctx context.Context, opts ConfirmOptions) (bool, error) {
	if !f.interactive {
		return opts.Default, nil
	}

	value := opts.Default

	field := huh.NewConfirm().
		Title(opts.Title).
		Value(&value)

	if opts.Description != "" {
		field = field.Description(opts.Description)
	}

	form := f.newForm(huh.NewGroup(field))

	if err := form.RunWithContext(ctx); err != nil {
		return false, err
	}

	return value, nil
}

type InputOptions struct {
	Title       string
	Description string
	Placeholder string
	Default     string
	Required    bool
	Suggestions []string
	CharLimit   int
}

func (f *Forms) Input(ctx context.Context, opts InputOptions) (string, error) {
	if !f.interactive {
		if opts.Default != "" {
			return opts.Default, nil
		}

		if opts.Required {
			return "", ErrNoInput
		}

		return "", nil
	}

	value := opts.Default

	field := huh.NewInput().
		Title(opts.Title).
		Value(&value)

	if opts.Description != "" {
		field = field.Description(opts.Description)
	}

	if opts.Placeholder != "" {
		field = field.Placeholder(opts.Placeholder)
	}

	if len(opts.Suggestions) > 0 {
		field = field.Suggestions(opts.Suggestions)
	}

	if opts.CharLimit > 0 {
		field = field.CharLimit(opts.CharLimit)
	}

	if opts.Required {
		field = field.Validate(huh.ValidateNotEmpty())
	}

	form := f.newForm(huh.NewGroup(field))

	if err := form.RunWithContext(ctx); err != nil {
		return "", err
	}

	return strings.TrimSpace(value), nil
}

type PasswordOptions struct {
	Title       string
	Description string
	Required    bool
	Hidden      bool
}

func (f *Forms) Password(ctx context.Context, opts PasswordOptions) (string, error) {
	if !f.interactive {
		return "", ErrNoInput
	}

	var value string

	echoMode := huh.EchoModePassword
	if opts.Hidden {
		echoMode = huh.EchoModeNone
	}

	field := huh.NewInput().
		Title(opts.Title).
		EchoMode(echoMode).
		Value(&value)

	if opts.Description != "" {
		field = field.Description(opts.Description)
	}

	if opts.Required {
		field = field.Validate(huh.ValidateNotEmpty())
	}

	form := f.newForm(huh.NewGroup(field))

	if err := form.RunWithContext(ctx); err != nil {
		return "", err
	}

	return value, nil
}

type TextOptions struct {
	Title       string
	Description string
	Placeholder string
	Default     string
	Required    bool
	Lines       int
	CharLimit   int
}

func (f *Forms) Text(ctx context.Context, opts TextOptions) (string, error) {
	if !f.interactive {
		if opts.Default != "" {
			return opts.Default, nil
		}

		if opts.Required {
			return "", ErrNoInput
		}

		return "", nil
	}

	value := opts.Default

	field := huh.NewText().
		Title(opts.Title).
		Value(&value)

	if opts.Description != "" {
		field = field.Description(opts.Description)
	}

	if opts.Placeholder != "" {
		field = field.Placeholder(opts.Placeholder)
	}

	if opts.Lines > 0 {
		field = field.Lines(opts.Lines)
	}

	if opts.CharLimit > 0 {
		field = field.CharLimit(opts.CharLimit)
	}

	if opts.Required {
		field = field.Validate(huh.ValidateNotEmpty())
	}

	form := f.newForm(huh.NewGroup(field))

	if err := form.RunWithContext(ctx); err != nil {
		return "", err
	}

	return strings.TrimSpace(value), nil
}

type Choice struct {
	Title    string
	Value    string
	Selected bool
}

type SelectOptions struct {
	Title       string
	Description string
	Choices     []Choice
	Default     string
	Required    bool
	Filterable  bool
	Height      int
}

func (f *Forms) Select(ctx context.Context, opts SelectOptions) (string, error) {
	if !f.interactive {
		if opts.Default != "" {
			return opts.Default, nil
		}

		if opts.Required {
			return "", ErrNoInput
		}

		return "", nil
	}

	if len(opts.Choices) == 0 {
		return "", fmt.Errorf("select %q has no choices", opts.Title)
	}

	value := opts.Default

	field := huh.NewSelect[string]().
		Title(opts.Title).
		Options(toOptions(opts.Choices)...).
		Value(&value)

	if opts.Description != "" {
		field = field.Description(opts.Description)
	}
	if opts.Filterable {
		field = field.Filtering(true)
	}
	if opts.Height > 0 {
		field = field.Height(opts.Height)
	}
	if opts.Required {
		field = field.Validate(func(value string) error {
			if value == "" {
				return fmt.Errorf("value is required")
			}

			return nil
		})
	}

	form := f.newForm(huh.NewGroup(field))

	if err := form.RunWithContext(ctx); err != nil {
		return "", err
	}

	return value, nil
}

type MultiSelectOptions struct {
	Title       string
	Description string
	Choices     []Choice
	Default     []string
	Required    bool
	Filterable  bool
	Height      int
	Limit       int
}

func (f *Forms) MultiSelect(ctx context.Context, opts MultiSelectOptions) ([]string, error) {
	if !f.interactive {
		if len(opts.Default) > 0 {
			return opts.Default, nil
		}

		if opts.Required {
			return nil, ErrNoInput
		}

		return nil, nil
	}

	if len(opts.Choices) == 0 {
		return nil, fmt.Errorf("multi-select %q has no choices", opts.Title)
	}

	values := append([]string(nil), opts.Default...)

	field := huh.NewMultiSelect[string]().
		Title(opts.Title).
		Options(toOptions(opts.Choices)...).
		Value(&values)

	if opts.Description != "" {
		field = field.Description(opts.Description)
	}

	if opts.Filterable {
		field = field.Filterable(true)
	}

	if opts.Height > 0 {
		field = field.Height(opts.Height)
	}

	if opts.Limit > 0 {
		field = field.Limit(opts.Limit)
	}

	if opts.Required {
		field = field.Validate(func(values []string) error {
			if len(values) == 0 {
				return fmt.Errorf("at least one value is required")
			}

			return nil
		})
	}

	form := f.newForm(huh.NewGroup(field))

	if err := form.RunWithContext(ctx); err != nil {
		return nil, err
	}

	return values, nil
}

func (f *Forms) newForm(groups ...*huh.Group) *huh.Form {
	form := huh.NewForm(groups...).
		WithInput(f.in).
		WithOutput(f.out).
		WithTheme(f.theme.HuhTheme()).
		WithAccessible(f.accessible)

	if f.theme.NoColor || os.Getenv("NO_COLOR") != "" {
		form = form.WithTheme(huh.ThemeFunc(huh.ThemeBase))
	}

	return form
}

func toOptions(choices []Choice) []huh.Option[string] {
	options := make([]huh.Option[string], 0, len(choices))

	for _, choice := range choices {
		option := huh.NewOption(choice.Title, choice.Value)

		if choice.Selected {
			option = option.Selected(true)
		}

		options = append(options, option)
	}

	return options
}

func Choices(values ...string) []Choice {
	choices := make([]Choice, 0, len(values))

	for _, value := range values {
		choices = append(choices, Choice{
			Title: value,
			Value: value,
		})
	}

	return choices
}

func ChoicesWithDefault(values []string, selected ...string) []Choice {
	choices := make([]Choice, 0, len(values))
	selectedSet := make(map[string]struct{}, len(selected))

	for _, value := range selected {
		selectedSet[value] = struct{}{}
	}

	for _, value := range values {
		_, isSelected := selectedSet[value]

		choices = append(choices, Choice{
			Title:    value,
			Value:    value,
			Selected: isSelected,
		})
	}

	return choices
}

func detectInteractive(in io.Reader, out io.Writer, noInput bool) bool {
	if noInput {
		return false
	}

	if os.Getenv("CI") != "" {
		return false
	}

	inFile, ok := in.(*os.File)
	if !ok {
		return false
	}

	outFile, ok := out.(*os.File)
	if !ok {
		return false
	}

	return term.IsTerminal(int(inFile.Fd())) && term.IsTerminal(int(outFile.Fd()))
}
