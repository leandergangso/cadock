package ui

import (
	"fmt"
	"os"
)

func Line(message string, args ...any) {
	fmt.Fprintf(os.Stdout, message+"\n", args...)
}

func Success(message string, args ...any) {
	t := NewTheme(false)
	fmt.Fprintf(os.Stdout, t.Success.Render("✓ ")+message+"\n", args...)
}

func Info(message string, args ...any) {
	t := NewTheme(false)
	fmt.Fprintf(os.Stdout, t.Pending.Render("→ ")+message+"\n", args...)
}

func Warn(message string, args ...any) {
	t := NewTheme(false)
	fmt.Fprintf(os.Stderr, t.Warning.Render("! ")+message+"\n", args...)
}

func Error(message string, args ...any) {
	t := NewTheme(false)
	fmt.Fprintf(os.Stderr, t.Failure.Render("✗ ")+message+"\n", args...)
}

func PrintError(err error) {
	if err == nil {
		return
	}
	t := NewTheme(false)
	fmt.Fprintf(os.Stderr, t.Failure.Render("error: ")+"%v\n", err)
}
