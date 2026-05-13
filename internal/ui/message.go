package ui

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

func Line(cmd *cobra.Command, message string, args ...any) {
	fmt.Fprintf(cmd.OutOrStdout(), message+"\n", args...)
}

func Success(cmd *cobra.Command, message string, args ...any) {
	t := NewTheme(false)
	fmt.Fprintf(cmd.OutOrStdout(), t.SuccessStyle.Render("✓ ")+message+"\n", args...)
}

func Info(cmd *cobra.Command, message string, args ...any) {
	t := NewTheme(false)
	fmt.Fprintf(cmd.OutOrStdout(), t.PendingStyle.Render("→ ")+message+"\n", args...)
}

func Warn(cmd *cobra.Command, message string, args ...any) {
	t := NewTheme(false)
	fmt.Fprintf(cmd.ErrOrStderr(), t.WarningStyle.Render("! ")+message+"\n", args...)
}

func Error(cmd *cobra.Command, message string, args ...any) {
	t := NewTheme(false)
	fmt.Fprintf(cmd.ErrOrStderr(), t.FailureStyle.Render("✗ ")+message+"\n", args...)
}

func PrintError(err error) {
	if err == nil {
		return
	}
	t := NewTheme(false)
	fmt.Fprintf(os.Stderr, t.FailureStyle.Render("error: ")+"%v\n", err)
}
