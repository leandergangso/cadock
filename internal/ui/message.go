package ui

import (
	"fmt"
	"os"
)

var theme = NewTheme()

func Line(message string, args ...any) {
	fmt.Fprintf(os.Stdout, message+"\n", args...)
}

func Success(message string, args ...any) {
	fmt.Fprintf(os.Stdout, theme.Success.Render("✓ ")+message+"\n", args...)
}

func Info(message string, args ...any) {
	fmt.Fprintf(os.Stdout, theme.Pending.Render("→ ")+message+"\n", args...)
}

func Warn(message string, args ...any) {
	fmt.Fprintf(os.Stderr, theme.Warning.Render("! ")+message+"\n", args...)
}

func Error(message string, args ...any) {
	fmt.Fprintf(os.Stderr, theme.Failure.Render("✗ ")+message+"\n", args...)
}

func PrintError(err error) {
	if err == nil {
		return
	}
	fmt.Fprintf(os.Stderr, theme.Failure.Render("error: ")+"%v\n", err)
}
