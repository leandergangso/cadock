package ui

import (
	"fmt"
	"io"

	"github.com/spf13/cobra"
)

// Success prints a successful command outcome to stdout.
func Success(cmd *cobra.Command, message string, args ...any) error {
	_, err := fmt.Fprintf(cmd.OutOrStdout(), "✓ "+message+"\n", args...)
	return err
}

// Info prints neutral command information to stdout.
func Info(cmd *cobra.Command, message string, args ...any) error {
	_, err := fmt.Fprintf(cmd.OutOrStdout(), "→ "+message+"\n", args...)
	return err
}

// Warn prints a warning to stderr.
func Warn(cmd *cobra.Command, message string, args ...any) error {
	_, err := fmt.Fprintf(cmd.ErrOrStderr(), "! "+message+"\n", args...)
	return err
}

// Error prints a user-facing error to stderr.
func Error(cmd *cobra.Command, message string, args ...any) error {
	_, err := fmt.Fprintf(cmd.ErrOrStderr(), "✗ "+message+"\n", args...)
	return err
}

// PrintError prints a returned error at the command boundary.
func PrintError(out io.Writer, err error) {
	if err == nil {
		return
	}
	_, _ = fmt.Fprintf(out, "✗ %v\n", err)
}
