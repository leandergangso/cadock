package run

import (
	"context"
	"fmt"
	"strings"
)

type Runner interface {
	Run(ctx context.Context, label string, script string) (Result, error)
	RunSilent(ctx context.Context, label string, script string) (Result, error)
}

type OutputFn func(line string)

func normalizeScript(script string) (string, error) {
	script = strings.TrimSpace(script)
	if script == "" {
		return "", fmt.Errorf("script is empty")
	}
	return "set -euo pipefail\n" + script + "\n", nil
}

func ShellQuote(value string) string {
	if value == "" {
		return "''"
	}
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}

func runScript(ctx context.Context, label string, target string, program string, args []string, script string, output OutputFn) (Result, error) {
	var result Result

	script, err := normalizeScript(script)
	if err != nil {
		return result, err
	}

	proc, err := StartCommand(ctx, CommandSpec{
		Program: program,
		Args:    args,
		Stdin:   strings.NewReader(script),
		Output:  output,
		Label:   label,
		Target:  target,
	})
	if err != nil {
		return result, err
	}

	return proc.Wait()
}
