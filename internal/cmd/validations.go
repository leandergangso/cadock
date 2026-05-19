package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

func exactArgs(n int) cobra.PositionalArgs {
	return func(cmd *cobra.Command, args []string) error {
		if len(args) != n {
			return argumentError(cmd, args, n, n)
		}
		return nil
	}
}

func maximumNArgs(n int) cobra.PositionalArgs {
	return func(cmd *cobra.Command, args []string) error {
		if len(args) > n {
			return argumentError(cmd, args, 0, n)
		}
		return nil
	}
}

func argumentError(cmd *cobra.Command, args []string, minArgs int, maxArgs int) error {
	if len(args) > maxArgs {
		return fmt.Errorf("unexpected argument: %s", args[maxArgs])
	}

	names := argumentNames(cmd.Use)
	if len(names) > len(args) {
		missing := names[len(args):]
		if len(missing) == 1 {
			return fmt.Errorf("missing required argument: %s", missing[0])
		}
		return fmt.Errorf("missing required arguments: %s", strings.Join(missing, ", "))
	}

	if minArgs == maxArgs {
		return fmt.Errorf("expected %d argument(s), got %d", minArgs, len(args))
	}
	return fmt.Errorf("expected at most %d argument(s), got %d", maxArgs, len(args))
}

func argumentNames(use string) []string {
	fields := strings.Fields(use)
	names := make([]string, 0, len(fields))
	for _, field := range fields[1:] {
		field = strings.Trim(field, "[]<>")
		if field == "" || strings.HasPrefix(field, "--") {
			continue
		}
		if before, _, ok := strings.Cut(field, "|"); ok {
			field = before
		}
		names = append(names, field)
	}
	return names
}
