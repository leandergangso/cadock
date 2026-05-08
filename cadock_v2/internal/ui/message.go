package ui

import (
	"fmt"

	"github.com/spf13/cobra"
)

// Success prints a successful command outcome to stdout.
func Success(cmd *cobra.Command, message string, args ...any) error {
	_, err := fmt.Fprintf(cmd.OutOrStdout(), "✓ "+message, args...)
	return err
}

// Info prints neutral command information to stdout.
func Info(cmd *cobra.Command, message string, args ...any) error {
	_, err := fmt.Fprintf(cmd.OutOrStdout(), "→ "+message, args...)
	return err
}

// Warn prints a warning to stderr.
func Warn(cmd *cobra.Command, message string, args ...any) error {
	_, err := fmt.Fprintf(cmd.ErrOrStderr(), "! "+message, args...)
	return err
}

// Error prints an error message to stderr.
//
// Usually prefer returning errors and rendering them once at the root boundary.
// Use this only when a command intentionally wants to print and continue.
func Error(cmd *cobra.Command, message string, args ...any) error {
	_, err := fmt.Fprintf(cmd.ErrOrStderr(), "✗ "+message, args...)
	return err
}
