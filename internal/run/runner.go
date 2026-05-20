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
