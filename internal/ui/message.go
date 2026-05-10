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
	fmt.Fprintf(cmd.OutOrStdout(), "✓ "+message+"\n", args...)
}

func Info(cmd *cobra.Command, message string, args ...any) {
	fmt.Fprintf(cmd.OutOrStdout(), "→ "+message+"\n", args...)
}

func Warn(cmd *cobra.Command, message string, args ...any) {
	fmt.Fprintf(cmd.ErrOrStderr(), "! "+message+"\n", args...)
}

func Error(cmd *cobra.Command, message string, args ...any) {
	fmt.Fprintf(cmd.ErrOrStderr(), "✗ "+message+"\n", args...)
}

func PrintError(err error) {
	if err == nil {
		return
	}
	fmt.Fprintf(os.Stderr, "error: %v\n", err)
}
