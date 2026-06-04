package ui

import (
	"fmt"
	"os"
)

func Line(message string, args ...any) {
	fmt.Fprintf(os.Stdout, message+"\n", args...)
}

func Success(message string, args ...any) {
	fmt.Fprintf(os.Stdout, Theme.Success.Render("✓ ")+message+"\n", args...)
}

func Info(message string, args ...any) {
	fmt.Fprintf(os.Stdout, Theme.Pending.Render("→ ")+message+"\n", args...)
}

func Warn(message string, args ...any) {
	fmt.Fprintf(os.Stderr, Theme.Warning.Render("! ")+message+"\n", args...)
}

func Error(message string, args ...any) {
	fmt.Fprintf(os.Stderr, Theme.Failure.Render("✗ ")+message+"\n", args...)
}

func PrintError(err error) {
	if err == nil {
		return
	}
	fmt.Fprintf(os.Stderr, Theme.Failure.Render("error: ")+"%v\n", err)
}
